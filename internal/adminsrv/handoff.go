package adminsrv

// Opening the Hub's pages from an app without signing in again. The app, signed in with its own
// token, asks for a link to one page of this Hub. The link works once, for a minute. A browser
// that is not already signed in as that person is asked first, by name, so that a link somebody
// else sends cannot quietly sign a person in as them.

import (
	"encoding/json"
	"html"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/pagestyle"
)

const handoffLife = time.Minute

// herePath says whether p is a page of this server and nothing else.
func herePath(p string) bool {
	if len(p) < 1 || len(p) > 1024 || p[0] != '/' || strings.HasPrefix(p, "//") || strings.ContainsAny(p, "\\\r\n\t\x00") {
		return false
	}
	u, err := url.Parse(p)
	return err == nil && u.Scheme == "" && u.Host == "" && u.User == nil
}

// handoffRoutes: POST /api/browser makes a link.
func (s *Server) handoffRoutes(mux *http.ServeMux) {
	if !s.hub || auth.Sessions(s.cfg.Auth) == nil {
		return
	}
	mux.HandleFunc("/api/browser", func(w http.ResponseWriter, r *http.Request) {
		// an app's own sign-in, sent as such: never a browser's cookie, never an access key
		id, err := s.cfg.Auth.Identity(r)
		_, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if err != nil || id == nil || id.Email == "" || !bearer {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "sign in with your account"})
			return
		}
		var c struct {
			Next string `json:"next"`
		}
		if r.Method != http.MethodPost || r.Header.Get("X-Requested-With") != "configmagic" ||
			json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&c) != nil || !herePath(c.Next) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
			return
		}
		code, ok := s.handoffs.add(connectCode{email: strings.ToLower(id.Email), name: c.Next, expires: time.Now().Add(handoffLife)})
		if !ok {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "busy, try again in a moment"})
			return
		}
		s.audit(id.Email, "", "browser-link", "")
		writeJSON(w, http.StatusOK, map[string]any{"path": "/auth/handoff?code=" + code})
	})
}

var handoffWords = map[string][3]string{ // question, continue, used or too old
	"ar": {"تسجيل دخول هذا المتصفّح باسم %s؟", "متابعة", "هذا الرابط مستعمل أو منتهٍ: افتحه من التطبيق مرة أخرى."},
	"en": {"Sign this browser in as %s?", "Continue", "This link was used or is too old: open it again from the app."},
	"fr": {"Connecter ce navigateur au nom de %s ?", "Continuer", "Ce lien a déjà servi ou a expiré : rouvrez-le depuis l’application."},
	"ru": {"Войти в этом браузере как %s?", "Продолжить", "Ссылка уже использована или устарела: откройте её снова из приложения."},
	"es": {"¿Iniciar sesión en este navegador como %s?", "Continuar", "Este enlace ya se usó o ha caducado: ábralo otra vez desde la aplicación."},
}

// handoffPage is /auth/handoff. Looking at it uses nothing up: only pressing the button, or a
// browser already signed in as that person, takes the link.
func (s *Server) handoffPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "form-action 'self'; frame-ancestors 'none'")
	lang := pagestyle.LangFor(w, r)
	t, ok := handoffWords[lang]
	if !ok {
		t = handoffWords["en"]
	}
	sessions := auth.Sessions(s.cfg.Auth)
	code := r.FormValue("code")
	v, found := s.handoffs.peek(code)
	if found && sessions != nil {
		who, in := s.identity(r)
		switch {
		case r.Method == http.MethodPost:
			// the button is only for this site's own page
			o, err := url.Parse(r.Header.Get("Origin"))
			if err != nil || o.Host == "" || o.Host != r.Host {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			if v, found = s.handoffs.take(code); found {
				sessions.StartSession(w, v.email)
				http.Redirect(w, r, v.name, http.StatusSeeOther)
				return
			}
		case in && who == v.email:
			if v, found = s.handoffs.take(code); found {
				http.Redirect(w, r, v.name, http.StatusSeeOther)
				return
			}
		}
	}
	body := "<p>" + t[2] + "</p>"
	status := http.StatusGone
	if found {
		status = http.StatusOK
		body = "<p>" + strings.Replace(t[0], "%s", "<b>"+html.EscapeString(v.email)+"</b>", 1) + "</p>" +
			`<form method="post" action="/auth/handoff"><input type="hidden" name="code" value="` + html.EscapeString(code) + `"><button type="submit">` + t[1] + `</button></form>`
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(pagestyle.Page(r.Host, r.URL.Path, lang, "Configmagic", body)))
}
