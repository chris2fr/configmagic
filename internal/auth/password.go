package auth

import (
	"bufio"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/chris2fr/configmagic/internal/pagestyle"
	"html"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
)

// MinPasswordLength is the shortest password `users add` accepts.
const MinPasswordLength = 12

// argon2id parameters for new hashes (the RFC 9106 "second recommended" choice: 64 MiB, 3
// passes, 1 lane). A stored hash carries its own, so they can be raised later.
const (
	argonMemory  = 64 * 1024
	argonTime    = 3
	argonThreads = 1
	argonKeyLen  = 32
)

// HashPassword returns "argon2id$v=19$m=…,t=…,p=…$salt$hash" for a password.
func HashPassword(pw string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(pw), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

// CheckPassword compares a password with a stored hash in constant time. A hash it cannot
// read never matches.
func CheckPassword(pw, stored string) bool {
	p := strings.Split(stored, "$")
	if len(p) != 5 || p[0] != "argon2id" || p[1] != "v=19" {
		return false
	}
	var m, t uint32
	var th uint8
	if _, err := fmt.Sscanf(p[2], "m=%d,t=%d,p=%d", &m, &t, &th); err != nil || m == 0 || m > 1<<20 || t == 0 || t > 20 || th == 0 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(p[3])
	want, err2 := base64.RawStdEncoding.DecodeString(p[4])
	if err1 != nil || err2 != nil || len(want) < 16 {
		return false
	}
	got := argon2.IDKey([]byte(pw), salt, t, m, th, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// ---- the users file ----

// Users is a file of "e-mail:hash" lines (blank lines and # comments allowed). Only
// hashes are stored. It is re-read when it changes, so `users add` needs no restart.
type Users struct {
	Path string

	mu    sync.Mutex
	mtime time.Time
	size  int64
	m     map[string]string
}

func parseUsers(f *os.File) (map[string]string, error) {
	m := map[string]string{}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		l := strings.TrimSpace(sc.Text())
		if l == "" || l[0] == '#' {
			continue
		}
		e, h, ok := strings.Cut(l, ":")
		e = strings.ToLower(strings.TrimSpace(e))
		if !ok || !validEmail(e) || !strings.HasPrefix(h, "argon2id$") {
			return nil, fmt.Errorf("line %d: expected e-mail:argon2id$… (use \"configmagic-server users add\")", n)
		}
		m[e] = h
	}
	return m, sc.Err()
}

func validEmail(e string) bool {
	return e != "" && len(e) <= 254 && strings.Count(e, "@") == 1 && !strings.HasPrefix(e, "@") && !strings.HasSuffix(e, "@") && !strings.ContainsAny(e, " \t\r\n,;:<>\"'")
}

func (u *Users) load() (map[string]string, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	f, err := os.Open(u.Path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if u.m != nil && st.ModTime().Equal(u.mtime) && st.Size() == u.size {
		return u.m, nil
	}
	m, err := parseUsers(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", u.Path, err)
	}
	u.m, u.mtime, u.size = m, st.ModTime(), st.Size()
	return m, nil
}

// Lookup returns the stored hash of e-mail.
func (u *Users) Lookup(email string) (string, bool, error) {
	m, err := u.load()
	if err != nil {
		return "", false, err
	}
	h, ok := m[strings.ToLower(email)]
	return h, ok, nil
}

// List returns the e-mail addresses, sorted.
func (u *Users) List() ([]string, error) {
	m, err := u.load()
	if err != nil {
		return nil, err
	}
	var out []string
	for e := range m {
		out = append(out, e)
	}
	sort.Strings(out)
	return out, nil
}

// Set adds a user or replaces the password; Remove deletes one. The file is rewritten
// whole, next to itself, with mode 0600, then renamed over the old one.
func (u *Users) Set(email, pw string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if !validEmail(email) {
		return errors.New("that is not an e-mail address")
	}
	if len(pw) < MinPasswordLength {
		return fmt.Errorf("the password must have at least %d characters", MinPasswordLength)
	}
	h, err := HashPassword(pw)
	if err != nil {
		return err
	}
	return u.edit(func(m map[string]string) error { m[email] = h; return nil })
}

// Remove deletes a user.
func (u *Users) Remove(email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	return u.edit(func(m map[string]string) error {
		if _, ok := m[email]; !ok {
			return fmt.Errorf("%s is not in %s", email, u.Path)
		}
		delete(m, email)
		return nil
	})
}

func (u *Users) edit(change func(map[string]string) error) error {
	m := map[string]string{}
	if f, err := os.Open(u.Path); err == nil {
		m, err = parseUsers(f)
		f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", u.Path, err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := change(m); err != nil {
		return err
	}
	var keys []string
	for e := range m {
		keys = append(keys, e)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("# configmagic-server users: e-mail:argon2id hash. Edit with \"configmagic-server users\".\n")
	for _, e := range keys {
		b.WriteString(e + ":" + m[e] + "\n")
	}
	tmp := u.Path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, u.Path); err != nil {
		os.Remove(tmp)
		return err
	}
	u.mu.Lock()
	u.m = nil
	u.mu.Unlock()
	return nil
}

// ---- the backend ----

// Password knows people by a local users file: a sign-in form for browsers (then a signed
// session cookie), and HTTP Basic ("e-mail:password") for programs. For a small server
// that has no identity provider. Accounts are made by an administrator, never by the page.
type Password struct {
	Users      *Users
	SessionKey []byte        // at least 32 bytes
	SessionTTL time.Duration // default 12 hours
	Secure     bool          // https: the cookie gets the __Host- prefix and Secure
	Now        func() time.Time
	// MaxFailures within Window lock an e-mail address and, separately, a client address,
	// for Window. Defaults 5 and 15 minutes.
	MaxFailures int
	Window      time.Duration

	mu    sync.Mutex
	fails map[string][]time.Time
	dummy string
}

// NewPassword checks the settings and prepares the backend.
func NewPassword(p *Password) (*Password, error) {
	if p.Users == nil || p.Users.Path == "" {
		return nil, errors.New("password needs a users file")
	}
	if len(p.SessionKey) < 32 {
		return nil, errors.New("password needs a session key of at least 32 bytes")
	}
	if p.SessionTTL <= 0 {
		p.SessionTTL = 12 * time.Hour
	}
	if p.MaxFailures <= 0 {
		p.MaxFailures = 5
	}
	if p.Window <= 0 {
		p.Window = 15 * time.Minute
	}
	p.fails = map[string][]time.Time{}
	var err error
	// An unknown e-mail address costs as much time as a wrong password.
	if p.dummy, err = HashPassword(randomString()); err != nil {
		return nil, err
	}
	return p, nil
}

// Name implements Authenticator.
func (p *Password) Name() string { return "password" }

func (p *Password) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

func (p *Password) cookieName() string {
	if p.Secure {
		return "__Host-" + sessionCookie
	}
	return sessionCookie
}

type pwSession struct {
	Email string `json:"e"`
	Exp   int64  `json:"x"`
	Kind  string `json:"k"`
}

// ErrLocked is returned when too many attempts failed.
var ErrLocked = errors.New("too many failed attempts; try again later")

// Identity implements Authenticator: a session cookie, else HTTP Basic. A wrong Basic
// credential is an error (and counts); a missing one is "nothing here".
func (p *Password) Identity(r *http.Request) (*Identity, error) {
	if c, err := r.Cookie(p.cookieName()); err == nil {
		var s pwSession
		if (signer{p.SessionKey}).open("session", c.Value, &s) && s.Kind == "password" && p.now().Unix() <= s.Exp && s.Email != "" {
			return &Identity{Email: s.Email, Subject: s.Email, Source: "password"}, nil
		}
	}
	email, pw, ok := r.BasicAuth()
	if !ok {
		return nil, nil
	}
	if err := p.verify(email, pw, clientAddr(r)); err != nil {
		return nil, err
	}
	return &Identity{Email: strings.ToLower(strings.TrimSpace(email)), Subject: strings.ToLower(strings.TrimSpace(email)), Source: "password"}, nil
}

var errBadLogin = errors.New("wrong e-mail address or password")

func clientAddr(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

func (p *Password) locked(key string) bool {
	now := p.now()
	var keep []time.Time
	for _, t := range p.fails[key] {
		if now.Sub(t) < p.Window {
			keep = append(keep, t)
		}
	}
	if len(keep) == 0 {
		delete(p.fails, key)
	} else {
		p.fails[key] = keep
	}
	return len(keep) >= p.MaxFailures
}

// verify checks one attempt, counting failures per e-mail address and per client address.
func (p *Password) verify(email, pw, addr string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	ek, ak := "e:"+email, "a:"+addr
	p.mu.Lock()
	if len(p.fails) > 10000 {
		p.fails = map[string][]time.Time{} // an attacker with many addresses must not grow memory
	}
	locked := p.locked(ek) || p.locked(ak)
	p.mu.Unlock()
	if locked {
		return ErrLocked
	}
	stored, found, err := p.Users.Lookup(email)
	if err != nil {
		return fmt.Errorf("users file: %w", err)
	}
	if !found {
		stored = p.dummy
	}
	ok := CheckPassword(pw, stored) && found
	if ok {
		return nil
	}
	p.mu.Lock()
	t := p.now()
	p.fails[ek] = append(p.fails[ek], t)
	p.fails[ak] = append(p.fails[ak], t)
	p.mu.Unlock()
	return errBadLogin
}

// ---- endpoints ----

// Mount adds /auth/login (form and POST) and /auth/logout.
func (p *Password) Mount(mux *http.ServeMux) {
	mux.HandleFunc(loginPath, p.login)
	mux.HandleFunc(logoutPath, p.logout)
}

// Challenge implements Challenger, like OIDC: a browser asking for a page goes to the form.
func (p *Password) Challenge(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet || !strings.Contains(r.Header.Get("Accept"), "text/html") {
		return false
	}
	http.Redirect(w, r, loginPath+"?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
	return true
}

func (p *Password) setCookie(w http.ResponseWriter, value string, ttl time.Duration) {
	c := &http.Cookie{Name: p.cookieName(), Value: value, Path: "/", HttpOnly: true, Secure: p.Secure, SameSite: http.SameSiteLaxMode}
	if ttl > 0 {
		c.MaxAge = int(ttl.Seconds())
	} else {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func (p *Password) login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; form-action 'self'; frame-ancestors 'none'")
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		p.form(w, r, safeNext(r.URL.Query().Get("next")), "")
	case http.MethodPost:
		// A form posted from another site is refused: the page is only for this one.
		if o := r.Header.Get("Origin"); o != "" {
			if u, err := url.Parse(o); err != nil || u.Host != r.Host {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		next := safeNext(r.PostForm.Get("next"))
		email := strings.ToLower(strings.TrimSpace(r.PostForm.Get("email")))
		if err := p.verify(email, r.PostForm.Get("password"), clientAddr(r)); err != nil {
			status := http.StatusUnauthorized
			msg := "Wrong e-mail address or password."
			if errors.Is(err, ErrLocked) {
				status, msg = http.StatusTooManyRequests, "Too many failed attempts. Try again in a few minutes."
			} else if err != errBadLogin {
				status, msg = http.StatusInternalServerError, "The sign-in is not available."
			}
			w.WriteHeader(status)
			p.form(w, r, next, msg)
			return
		}
		s := pwSession{Email: email, Exp: p.now().Add(p.SessionTTL).Unix(), Kind: "password"}
		p.setCookie(w, (signer{p.SessionKey}).sign("session", s), p.SessionTTL)
		http.Redirect(w, r, next, http.StatusSeeOther)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (p *Password) logout(w http.ResponseWriter, r *http.Request) {
	p.setCookie(w, "", 0)
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, "/", http.StatusFound)
}

func (p *Password) form(w http.ResponseWriter, r *http.Request, next, msg string) {
	lang := pagestyle.Lang(r.Header.Get("Accept-Language"))
	t := map[string]string{"title": "Sign in", "email": "E-mail address", "pw": "Password", "go": "Sign in"}
	if lang == "ru" {
		t = map[string]string{"title": "Вход", "email": "Адрес e-mail", "pw": "Пароль", "go": "Войти"}
		switch msg {
		case "Wrong e-mail address or password.":
			msg = "Неверный адрес e-mail или пароль."
		case "Too many failed attempts. Try again in a few minutes.":
			msg = "Слишком много неудачных попыток. Повторите через несколько минут."
		case "The sign-in is not available.":
			msg = "Вход недоступен."
		}
	}
	if lang == "fr" {
		t = map[string]string{"title": "Connexion", "email": "Adresse e-mail", "pw": "Mot de passe", "go": "Se connecter"}
		switch msg {
		case "Wrong e-mail address or password.":
			msg = "Adresse e-mail ou mot de passe incorrect."
		case "Too many failed attempts. Try again in a few minutes.":
			msg = "Trop d'échecs. Réessayez dans quelques minutes."
		case "The sign-in is not available.":
			msg = "La connexion n'est pas disponible."
		}
	}
	if lang == "es" {
		t = map[string]string{"title": "Iniciar sesión", "email": "Dirección de correo", "pw": "Contraseña", "go": "Entrar"}
		switch msg {
		case "Wrong e-mail address or password.":
			msg = "Dirección de correo o contraseña incorrecta."
		case "Too many failed attempts. Try again in a few minutes.":
			msg = "Demasiados intentos fallidos. Vuelva a probar dentro de unos minutos."
		case "The sign-in is not available.":
			msg = "El inicio de sesión no está disponible."
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	e := html.EscapeString
	var body strings.Builder
	if msg != "" {
		fmt.Fprintf(&body, `<p class="err" role="alert">%s</p>`, e(msg))
	}
	fmt.Fprintf(&body, `<form method="post" action="%s"><input type="hidden" name="next" value="%s">
<label for="email">%s</label><input id="email" name="email" type="email" autocomplete="username" required autofocus>
<label for="password">%s</label><input id="password" name="password" type="password" autocomplete="current-password" required>
<button type="submit">%s</button></form>`, loginPath, e(next), e(t["email"]), e(t["pw"]), e(t["go"]))
	_, _ = w.Write([]byte(pagestyle.Page(r.Host, r.URL.Path, lang, t["title"], body.String())))
}
