package adminsrv

// Connecting an app in one click (RFC 8252's loopback redirect, with PKCE). The app opens
// /auth/connect in the person's browser, where the single sign-on has usually already signed
// them in. They press Allow; the page sends a one-time code to a port of their own machine;
// the app trades it, with the secret only it holds, for a token of its own. Nothing else can
// use the code, and the token is one of the person's sync tokens: listed and revocable.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/pagestyle"
)

const (
	appTokenDays    = 90
	connectCodeLife = 2 * time.Minute
	maxConnectCodes = 200
)

var connectParamRe = regexp.MustCompile(`^[A-Za-z0-9_-]{32,128}$`) // state, challenge, code, verifier

type connectCode struct {
	email, challenge, name string
	sub                    string // of who allowed it
	expires                time.Time
}

type connectCodes struct {
	mu sync.Mutex
	m  map[string]connectCode
}

func (c *connectCodes) add(v connectCode) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string]connectCode{}
	}
	for k, x := range c.m {
		if time.Now().After(x.expires) {
			delete(c.m, k)
		}
	}
	if len(c.m) >= maxConnectCodes {
		return "", false
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", false
	}
	code := base64.RawURLEncoding.EncodeToString(b)
	c.m[code] = v
	return code, true
}

// take gives a code's meaning once: a second try, right or wrong, finds nothing.
func (c *connectCodes) take(code string) (connectCode, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.m[code]
	delete(c.m, code)
	return v, ok && time.Now().Before(v.expires)
}

// peek says what a code means without using it up.
func (c *connectCodes) peek(code string) (connectCode, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.m[code]
	return v, ok && time.Now().Before(v.expires)
}

func appName(n string) string {
	r := []rune(strings.Join(strings.Fields(cleanMessage(n)), " "))
	if len(r) > 40 {
		r = r[:40]
	}
	return string(r)
}

// appSignIn is where an app sends the person to connect, or "".
func (s *Server) appSignIn() string {
	if !s.hub || s.cfg.PublicURL == "" || auth.FindTokens(s.cfg.Auth) == nil {
		return ""
	}
	return s.cfg.PublicURL + "/auth/connect"
}

func (s *Server) connectRoutes(mux *http.ServeMux) {
	store := auth.FindTokens(s.cfg.Auth)
	if !s.hub || store == nil {
		return
	}
	codes := &connectCodes{}
	in := func(w http.ResponseWriter, r *http.Request, v any) bool {
		if r.Method != http.MethodPost || r.Header.Get("X-Requested-With") != "configmagic" ||
			json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(v) != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
			return false
		}
		return true
	}
	mux.HandleFunc("/api/connect/allow", func(w http.ResponseWriter, r *http.Request) {
		// a person signed in as themselves: a token cannot make another
		id, err := s.cfg.Auth.Identity(r)
		if err != nil || id == nil || id.Email == "" || id.Source == "token" {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "sign in with your account"})
			return
		}
		var c struct{ State, Challenge, Name string }
		if !in(w, r, &c) {
			return
		}
		if !connectParamRe.MatchString(c.Challenge) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
			return
		}
		code, ok := codes.add(connectCode{email: id.Email, sub: id.Sub, challenge: c.Challenge, name: appName(c.Name), expires: time.Now().Add(connectCodeLife)})
		if !ok {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "busy, try again in a moment"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"code": code})
	})
	mux.HandleFunc("/api/connect/token", func(w http.ResponseWriter, r *http.Request) {
		var c struct{ Code, Verifier string }
		if !in(w, r, &c) {
			return
		}
		v, ok := codes.take(c.Code)
		sum := sha256.Sum256([]byte(c.Verifier))
		if !ok || !connectParamRe.MatchString(c.Verifier) || base64.RawURLEncoding.EncodeToString(sum[:]) != v.challenge {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "this sign-in is unknown, used or too old: start again"})
			return
		}
		label := appTokenLabel
		if v.name != "" {
			label += " on " + v.name
		}
		writeMu.Lock()
		defer writeMu.Unlock()
		tok, rec, err := store.MintFor(v.email, v.sub, label, appTokenDays)
		if err != nil {
			s.failed("", "make the app's token", err, "")
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not sign the app in"})
			return
		}
		s.audit(v.email, "", "app-connect", rec.ID+" "+rec.Label)
		writeJSON(w, http.StatusOK, map[string]any{"token": tok, "user": v.email, "expires": rec.Expires})
	})
	// signing out of the app ends its token, and only its own
	mux.HandleFunc("/api/connect/revoke", func(w http.ResponseWriter, r *http.Request) {
		tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if r.Method != http.MethodPost || !ok {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
			return
		}
		rec, found := store.Lookup(tok)
		if found {
			if _, err := store.Revoke(rec.Email, rec.ID); err != nil {
				s.failed("", "revoke the app's token", err, "")
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not revoke the token"})
				return
			}
			s.audit(rec.Email, "", "app-disconnect", rec.ID)
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})
}

// appTokenLabel starts the name of the token a connected app is given.
const appTokenLabel = "Configmagic app"

var connectWords = map[string][5]string{ // title, question, note, allow, refused or finished
	"ar": {"ربط التطبيق", "هل تسمح لـ Configmagic على %s بأن يتصرّف باسم %s؟", "لا تضغط «سماح» إلا إذا طلبت للتو من التطبيق أن يتصل. يمكنك إلغاؤه لاحقًا مع رموز المزامنة.", "سماح", "هذا الرابط ناقص: ابدأ من جديد من التطبيق."},
	"en": {"Connect the app", "Allow Configmagic on %s to act as %s?", "Only press Allow if you just asked the app to connect. You can revoke it later with your sync tokens.", "Allow", "This link is incomplete: start again from the app."},
	"fr": {"Connecter l’application", "Autoriser Configmagic sur %s à agir au nom de %s ?", "N’autorisez que si vous venez de demander à l’application de se connecter. Vous pourrez la révoquer plus tard avec vos jetons de synchronisation.", "Autoriser", "Ce lien est incomplet : recommencez depuis l’application."},
	"ru": {"Подключить приложение", "Разрешить Configmagic на %s действовать от имени %s?", "Нажимайте «Разрешить», только если вы сами только что просили приложение подключиться. Позже его можно отозвать вместе с токенами синхронизации.", "Разрешить", "Ссылка неполная: начните снова из приложения."},
	"es": {"Conectar la aplicación", "¿Permitir que Configmagic en %s actúe como %s?", "Pulse Permitir solo si acaba de pedir a la aplicación que se conecte. Podrá revocarlo más tarde junto con sus tokens de sincronización.", "Permitir", "Este enlace está incompleto: empiece de nuevo desde la aplicación."},
}

// connectPage is /auth/connect, and /admin/connect before it. email is signed in.
func (s *Server) connectPage(w http.ResponseWriter, r *http.Request, email string) {
	q := r.URL.Query()
	lang := pagestyle.LangFor(w, r)
	t, ok := connectWords[lang]
	if !ok {
		t = connectWords["en"]
	}
	port, _ := strconv.Atoi(q.Get("port"))
	state, challenge := q.Get("state"), q.Get("challenge")
	body := `<p>` + t[4] + `</p>`
	if port >= 1024 && port <= 65535 && connectParamRe.MatchString(state) && connectParamRe.MatchString(challenge) {
		name := appName(q.Get("name"))
		if name == "" {
			name = "?"
		}
		ask := strings.Replace(strings.Replace(t[1], "%s", "<b>"+html.EscapeString(name)+"</b>", 1), "%s", "<b>"+html.EscapeString(email)+"</b>", 1)
		data, _ := json.Marshal(map[string]any{"port": port, "state": state, "challenge": challenge, "name": name})
		body = `<p>` + ask + `</p><p class="muted">` + t[2] + `</p><p><button type="button" id="allow">` + t[3] + `</button></p><p id="out" role="alert"></p>
<script>(function(){var d=` + string(data) + `,b=document.getElementById("allow");b.onclick=function(){b.disabled=true;
fetch("/api/connect/allow",{method:"POST",headers:{"Content-Type":"application/json","X-Requested-With":"configmagic"},body:JSON.stringify(d)}).then(function(r){return r.json()}).then(function(a){if(!a.code)throw new Error(a.error);
location.replace("http://127.0.0.1:"+d.port+"/callback?code="+encodeURIComponent(a.code)+"&state="+encodeURIComponent(d.state))}).catch(function(e){b.disabled=false;document.getElementById("out").textContent=e.message})}})()</script>`
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY") // nobody presses Allow through another page
	h.Set("Content-Security-Policy", "frame-ancestors 'none'")
	_, _ = w.Write([]byte(pagestyle.Page(r.Host, r.URL.Path, lang, t[0], body)))
}
