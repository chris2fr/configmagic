package adminsrv

// The page for an address that is not there: the animals of the opening screen run off into the
// forest. It takes the place of the bare "404 page not found" for a person in a browser; programs
// and the API get what they got before.

import (
	"bufio"
	"errors"
	"html"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/chris2fr/configmagic/internal/pagestyle"
	"github.com/chris2fr/configmagic/web"
)

var notFoundWords = map[string][4]string{ // title, sentence, home, hub
	"en": {"They ran off into the forest", "There is no such page.", "Home", "The Hub"},
	"fr": {"Ils ont filé dans la forêt", "Cette page n’existe pas.", "Accueil", "Le Hub"},
	"es": {"Se escaparon al bosque", "Esta página no existe.", "Inicio", "El Hub"},
	"ru": {"Они убежали в лес", "Такой страницы нет.", "Главная", "Hub"},
	"ar": {"لقد هربوا إلى الغابة", "لا توجد صفحة كهذه.", "الرئيسية", "الـHub"},
}

// animals are the drawings of the web app's opening screen, by name, as data: addresses.
var animals = sync.OnceValue(func() map[string]string {
	found := map[string]string{}
	for _, m := range regexp.MustCompile(`<img class="art-(dog|cat|mouse|bug)" alt="" src="(data:image/svg\+xml;base64,[A-Za-z0-9+/=]+)"`).FindAllSubmatch(web.Index, -1) {
		found[string(m[1])] = string(m[2])
	}
	return found
})

// forest is two rows of fir trees with their trunks, the far ones paler.
var forest = sync.OnceValue(func() [2]string {
	var b, front strings.Builder
	tree := func(b *strings.Builder, class string, x, ground, h int) {
		w, at := h*2/5, func(x, y int) string { return strconv.Itoa(x) + " " + strconv.Itoa(y) }
		b.WriteString(`<rect class="trunk" x="` + strconv.Itoa(x-4) + `" y="` + strconv.Itoa(ground-12) + `" width="8" height="14"/><path class="` + class + `" d="M` + at(x, ground-h))
		for i := 1; i <= 3; i++ {
			y := ground - 10 - h*(3-i)/4
			b.WriteString(` L` + at(x+w*(i+1)/4, y))
			if i < 3 {
				b.WriteString(` L` + at(x+w*i/8, y-4))
			}
		}
		for i := 3; i >= 1; i-- {
			y := ground - 10 - h*(3-i)/4
			b.WriteString(` L` + at(x-w*(i+1)/4, y))
			if i > 1 {
				b.WriteString(` L` + at(x-w*(i-1)/8, y-h/4-4))
			}
		}
		b.WriteString(`z"/>`)
	}
	for i, h := range []int{96, 130, 110, 150, 122, 140} {
		tree(&b, "far", 380+i*36, 218, h)
	}
	for i, h := range []int{120, 165, 135, 180} {
		tree(&b, "near", 430+i*48, 250+i%2*8, h)
	}
	for i, h := range []int{92, 66} { // a few at the other edge, where they came from
		tree(&b, "far", 18+i*30, 222, h)
	}
	// in front of the animals: the first of them are already behind these
	tree(&front, "near", 556, 292, 190)
	tree(&front, "near", 596, 300, 150)
	return [2]string{b.String(), front.String()}
})

const notFoundCSS = `*{box-sizing:border-box}body{margin:0;min-height:100vh;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:.4rem;padding:1.25rem;background:#f6f7f9;color:#1d2433;font:1rem/1.5 system-ui,sans-serif;text-align:center}
.scene{position:relative;width:100%;max-width:640px;aspect-ratio:600/300;border-radius:20px;overflow:hidden;direction:ltr}.scene>*{position:absolute;display:block}.scene>svg{inset:0;width:100%;height:100%}
.sky{fill:#dcefff}.sun{fill:#ffd54a}.hill{fill:#cfe8b8}.ground{fill:#b5da94}.path{fill:none;stroke:#8a6d3b;stroke-width:5;stroke-linecap:round;stroke-dasharray:2 16;opacity:.55}.far{fill:#6fa673}.near{fill:#2f6b45}.trunk{fill:#6b4a2b}.eye{fill:none}
.dog{left:24%;bottom:6%;width:23%;transform:rotate(9deg)}.cat{left:49%;top:24%;width:27%;transform:rotate(8deg)}.mouse{left:81%;bottom:8%;width:10%}.bug{left:83%;top:19%;width:6%;transform:rotate(65deg)}
h1{margin:.6rem 0 0;font-size:clamp(1.3rem,5vw,2rem);color:#4a32b0}p{margin:0}b{font-size:.85rem;opacity:.6;letter-spacing:.3em}
nav{display:flex;gap:.6rem;flex-wrap:wrap;justify-content:center;margin-top:.8rem}nav a{padding:.6rem 1.3rem;border-radius:999px;border:1px solid #5b3fd1;color:#4a32b0;text-decoration:none;font-weight:600}nav a:first-child{background:#5b3fd1;color:#fff}
@media (prefers-color-scheme:dark){body{background:#14161a;color:#e6e8ee}.sky{fill:#1b2440}.sun{fill:#e8ecf8}.hill{fill:#24402f}.ground{fill:#1f3628}.far{fill:#1c3b2a}.near{fill:#10261b}.path{stroke:#c9b27a}.eye{fill:#ffe27a}h1,nav a{color:#b4a5f5}nav a:first-child{color:#fff}}
@media (prefers-reduced-motion:no-preference){.dog{animation:dog 3.2s ease-in-out .3s 1 both}.cat{animation:cat 3s ease-in-out .2s 1 both}.mouse{animation:mouse 2.4s ease-in-out .1s 1 both}.bug{animation:bug 3.6s ease-in-out 1 both}.eye{animation:peek .3s linear 3.6s 1 both}}
@keyframes dog{0%{transform:translate(-100%,0)}20%{transform:translate(-75%,-12%) rotate(12deg)}40%{transform:translate(-50%,0)}60%{transform:translate(-25%,-10%) rotate(12deg)}80%,100%{transform:translate(0,0) rotate(9deg)}}
@keyframes cat{0%{transform:translate(-150%,18%) scale(1.15)}55%{transform:translate(-55%,-18%) rotate(-6deg)}100%{transform:translate(0,0) rotate(8deg)}}
@keyframes mouse{0%{transform:translate(-400%,0)}15%,45%{transform:translate(-250%,0)}30%{transform:translate(-255%,-8%)}100%{transform:none}}
@keyframes bug{0%{transform:translate(-320%,120%) rotate(65deg)}30%{transform:translate(-200%,-60%) rotate(90deg)}65%{transform:translate(-90%,50%) rotate(45deg)}100%{transform:rotate(65deg)}}
@keyframes peek{from{opacity:0}to{opacity:1}}`

// writeNotFound answers with the forest page, status 404.
func writeNotFound(w http.ResponseWriter, r *http.Request) {
	lang := pagestyle.LangFor(w, r)
	t := notFoundWords[lang]
	dir := ""
	if lang == "ar" {
		dir = ` dir="rtl"`
	}
	a := animals()
	var art strings.Builder
	for _, name := range []string{"dog", "cat", "mouse", "bug"} {
		if a[name] != "" {
			art.WriteString(`<img class="` + name + `" alt="" src="` + a[name] + `">`)
		}
	}
	links := `<a href="/">` + html.EscapeString(t[2]) + `</a>`
	if pagestyle.OnHub {
		links = `<a href="/www/">` + html.EscapeString(t[2]) + `</a><a href="/hub/">` + html.EscapeString(t[3]) + `</a>`
	}
	page := `<!doctype html><html lang="` + lang + `"` + dir + `><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>404 · ` + html.EscapeString(t[0]) + `</title><style>` + notFoundCSS + `</style></head><body>` +
		`<div class="scene" aria-hidden="true"><svg viewBox="0 0 600 300" preserveAspectRatio="none"><rect class="sky" width="600" height="300"/><circle class="sun" cx="86" cy="62" r="24"/><path class="hill" d="M0 214 Q130 166 280 208 T600 190 V300 H0z"/>` +
		forest()[0] + `<path class="ground" d="M0 268 Q170 250 320 268 T600 262 V300 H0z"/><path class="path" d="M14 286 Q170 262 300 278 T520 252"/>` +
		// someone in the dark of the trees is waiting for them
		`<g class="eye"><circle cx="470" cy="190" r="3"/><circle cx="482" cy="190" r="3"/></g></svg>` + art.String() + `<svg viewBox="0 0 600 300" preserveAspectRatio="none">` + forest()[1] + `</svg></div>` +
		`<h1>` + html.EscapeString(t[0]) + `</h1><p>` + html.EscapeString(t[1]) + `</p><b>404</b><nav>` + links + `</nav></body></html>`
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Del("Content-Length")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(page))
}

// friendly404 puts the forest page in place of a plain-text 404 for a page a browser asked for.
func friendly404(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Upgrade") != "" || !strings.Contains(r.Header.Get("Accept"), "text/html") || strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(&notFoundWriter{ResponseWriter: w, r: r}, r)
	})
}

type notFoundWriter struct {
	http.ResponseWriter
	r              *http.Request
	wrote, swapped bool
}

func (n *notFoundWriter) WriteHeader(code int) {
	if n.wrote {
		return
	}
	n.wrote = code >= 200
	// what http.NotFound and http.Error write; a page with its own words stays as it is
	if code == http.StatusNotFound && strings.HasPrefix(n.Header().Get("Content-Type"), "text/plain") {
		n.swapped = true
		writeNotFound(n.ResponseWriter, n.r)
		return
	}
	n.ResponseWriter.WriteHeader(code)
}

func (n *notFoundWriter) Write(b []byte) (int, error) {
	if !n.wrote {
		n.WriteHeader(http.StatusOK)
	}
	if n.swapped {
		return len(b), nil
	}
	return n.ResponseWriter.Write(b)
}

func (n *notFoundWriter) Flush() {
	if f, ok := n.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (n *notFoundWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := n.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, errors.New("not supported")
}

func (n *notFoundWriter) Unwrap() http.ResponseWriter { return n.ResponseWriter }
