package adminsrv

// The page for an address that is not there: the animals of the opening screen are away at the
// beach. It takes the place of the bare "404 page not found" for a person in a browser; programs
// and the API get what they got before.

import (
	"bufio"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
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

var notFoundWords = map[string][7]string{ // title, sentence, home, hub, bark, play, stop
	"en": {"They have gone to the beach", "There is no such page.", "Home", "The Hub", "Woof!", "Play the music", "Stop"},
	"fr": {"Ils sont partis à la plage", "Cette page n’existe pas.", "Accueil", "Le Hub", "Ouaf !", "Écouter la musique", "Arrêter"},
	"es": {"Se fueron a la playa", "Esta página no existe.", "Inicio", "El Hub", "¡Guau!", "Escuchar la música", "Parar"},
	"ru": {"Они уехали на пляж", "Такой страницы нет.", "Главная", "Hub", "Гав!", "Включить музыку", "Стоп"},
	"ar": {"لقد ذهبوا إلى الشاطئ", "لا توجد صفحة كهذه.", "الرئيسية", "الـHub", "هَو!", "شغّل الموسيقى", "إيقاف"},
}

//go:embed beach.js
var beachTune string

// beachTuneHash lets the page run that script and no other.
var beachTuneHash = sync.OnceValue(func() string {
	sum := sha256.Sum256([]byte(beachTune))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
})

// notFound is the 404 page for whoever is asking.
func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	email, _ := s.identity(r)
	writeNotFound(w, r, pagestyle.Account{Email: email, SignIn: "/?signin=1"}, s.hubMenu(r.URL.Path, email, pagestyle.LangFor(w, r)))
}

// animals are the drawings of the web app's opening screen, by name, as data: addresses.
var animals = sync.OnceValue(func() map[string]string {
	found := map[string]string{}
	for _, m := range regexp.MustCompile(`<img class="art-(dog|cat|mouse|bug)" alt="" src="(data:image/svg\+xml;base64,[A-Za-z0-9+/=]+)"`).FindAllSubmatch(web.Index, -1) {
		found[string(m[1])] = string(m[2])
	}
	return found
})

// sunflower is in front of the sea and of whoever surfs on it: a layer of its own.
func sunflower() string {
	var b strings.Builder
	b.WriteString(`<svg viewBox="0 0 600 300" preserveAspectRatio="none">`)
	b.WriteString(`<g class="flower"><path class="stem" d="M390 266 Q382 240 390 212"/><path class="leaf" d="M388 248 q-22 -14 -30 2 q16 12 30 -2z"/>`)
	for i := 0; i < 12; i++ {
		b.WriteString(`<ellipse class="petal" cx="390" cy="190" rx="6" ry="13" transform="rotate(` + strconv.Itoa(i*30) + ` 390 208)"/>`)
	}
	b.WriteString(`<circle class="seeds" cx="390" cy="208" r="12"/></g></svg>`)
	return b.String()
}

// beach is the scene behind the animals: sea to one side, jungle to the other, a sunflower that
// comes up out of the sand and a snake waiting where the jungle begins. It is drawn as it ends;
// the style sheet plays how it came to that.
var beach = sync.OnceValue(func() string {
	var b strings.Builder
	b.WriteString(`<svg viewBox="0 0 600 300" preserveAspectRatio="none"><rect class="sky" width="600" height="300"/><circle class="sun" cx="318" cy="52" r="22"/>` +
		`<rect class="sea" y="138" width="600" height="162"/><path class="foam" d="M250 160 q12 -7 24 0 t24 0 M430 154 q12 -7 24 0 t24 0 M530 172 q12 -7 24 0 t24 0 M380 182 q12 -7 24 0 t24 0"/>` +
		// the wave the cat is on
		`<path class="wave" d="M384 300 Q410 236 470 236 Q520 236 548 208 Q575 188 600 196 V300z"/><path class="foam" d="M470 238 Q520 238 548 210 Q566 196 584 200 q-18 2 -18 16 q12 -8 20 2"/>` +
		`<path class="sand" d="M0 196 Q140 178 250 204 Q410 238 428 300 H0z"/><path class="foam" d="M250 204 Q410 238 428 300"/>`)
	// the jungle: thick green behind, two palms, broad leaves in front
	for _, c := range [][3]int{{6, 120, 46}, {50, 150, 40}, {4, 190, 52}, {62, 196, 34}} {
		b.WriteString(`<circle class="deep" cx="` + strconv.Itoa(c[0]) + `" cy="` + strconv.Itoa(c[1]) + `" r="` + strconv.Itoa(c[2]) + `"/>`)
	}
	palm := func(x, y int) {
		at := func(dx, dy int) string { return strconv.Itoa(x+dx) + " " + strconv.Itoa(y+dy) }
		b.WriteString(`<path class="trunk" d="M` + at(-22, 150) + ` Q` + at(-4, 80) + ` ` + at(0, 0) + `"/>`)
		for _, l := range [][4]int{{-52, -14, -30, -34}, {-44, 26, -40, -4}, {50, -16, 28, -36}, {48, 24, 40, -6}, {4, -46, -10, -26}} {
			b.WriteString(`<path class="frond" d="M` + at(0, 0) + ` Q` + at(l[2], l[3]) + ` ` + at(l[0], l[1]) + ` Q` + at(l[2]*2/3, l[3]+22) + ` ` + at(0, 0) + `z"/>`)
		}
	}
	palm(56, 82)
	palm(14, 130)
	for _, l := range []string{"M0 262 q52 -62 92 -40 q-28 46 -92 40z", "M0 232 q18 -64 64 -68 q0 52 -64 68z", "M0 284 q44 -28 86 -6 q-38 30 -86 6z"} {
		b.WriteString(`<path class="leaf" d="` + l + `"/>`)
	}
	b.WriteString( // the snake: its body with what it has just had for lunch, then its head
		`<path class="snake" d="M10 250 q20 -18 40 0 t40 0 q14 8 24 -8"/><ellipse class="meal" cx="70" cy="259" rx="17" ry="14"/>` +
			`<ellipse class="head" cx="118" cy="236" rx="15" ry="11"/>` +
			`<g class="open"><path class="mouth" d="M122 236 l18 -10 l-3 11 l3 11z"/><path class="tongue" d="M134 238 h13 l5 -3 m-5 3 l5 3"/></g>` +
			`<path class="shut" d="M122 240 q6 5 11 -1"/><circle class="white" cx="117" cy="230" r="4"/><circle class="pupil" cx="118" cy="230" r="2"/></svg>`)
	return b.String()
})

const notFoundCSS = `.nf{width:100%;margin-inline:auto;display:flex;flex-direction:column;align-items:center;gap:.4rem;text-align:center}.nf *{box-sizing:border-box}
.scene{position:relative;width:100%;max-width:640px;aspect-ratio:600/300;border-radius:20px;overflow:hidden;direction:ltr}.scene>*{position:absolute;display:block}.scene>svg{inset:0;width:100%;height:100%}.scene img,.scene .in>svg{display:block;width:100%}
.sky{fill:#cdebff}.sun{fill:#ffd54a}.sea{fill:#2f9fd0}.wave{fill:#1f86bd}.foam{fill:none;stroke:#fff;stroke-width:3;stroke-linecap:round;opacity:.85}.sand{fill:#f2d79a}.deep{fill:#2f6b45}.trunk{fill:none;stroke:#8a5a33;stroke-width:9;stroke-linecap:round}.frond{fill:#3f9a55}.leaf{fill:#57b368}
.stem{fill:none;stroke:#3f8f45;stroke-width:5;stroke-linecap:round}.petal{fill:#ffc81f}.seeds{fill:#6b4423}.flower{transform-origin:390px 266px}
.snake{fill:none;stroke:#8bbf2f;stroke-width:14;stroke-linecap:round}.meal,.head{fill:#8bbf2f}.mouth{fill:#c0392b}.tongue{fill:none;stroke:#e0334c;stroke-width:2}.shut{fill:none;stroke:#2c4a12;stroke-width:2.5;stroke-linecap:round}.white{fill:#fff}.pupil{fill:#14210a}.open{opacity:0}
.dog{left:28%;bottom:9%;width:23%}.dog .in{position:relative}.dog .in>svg{position:absolute;inset:0;height:100%}.glasses{fill:none;stroke:#4a3b2a;stroke-width:2.2}.brow{fill:#fff;stroke:#0d2b1a;stroke-width:1.6}
.woof{left:45%;top:36%;padding:.1em .6em;border:2px solid #0d2b1a;border-radius:999px;background:#fff;color:#0d2b1a;font-weight:700;font-size:clamp(.7rem,2.6vw,1rem);opacity:0}
.surfer{left:69%;top:39%;width:27%;transform:scale(.65)}.surfer img{transform-origin:50% 100%}.splash{position:absolute;bottom:-6%;width:22%;height:22%;border-top:2px solid #fff;border-radius:50%;opacity:0}.splash.l{left:-10%}.splash.r{right:-10%}.surfer .in{position:relative;transform:rotate(-8deg)}.surfer .board{position:absolute;left:-2%;bottom:-4%;width:108%;height:17%;border-radius:50%;background:linear-gradient(#ff7a59 0 45%,#fff 45% 60%,#ff7a59 60%);border:2px solid #7a2e1d}.surfer img{position:relative}
.mouse{left:22%;bottom:10%;width:9%;opacity:0;transform:scaleX(-1)}.bug{left:62%;top:58%;width:6%}
.nf p{margin:.4rem 0 0;font-size:1.1rem}.nf b{font-size:.85rem;opacity:.6;letter-spacing:.3em}
.nf .ways{display:flex;gap:.6rem;flex-wrap:wrap;justify-content:center;margin-top:.8rem}.nf .ways a{padding:.6rem 1.3rem;border-radius:999px;border:1px solid #5b3fd1;color:#4a32b0;text-decoration:none;font-weight:600}.nf .ways a:first-child{background:#5b3fd1;color:#fff}
#music{margin-top:.7rem;padding:.4rem 1rem;border:0;border-radius:999px;background:transparent;color:inherit;opacity:.75;font:inherit;font-size:.9rem;cursor:pointer}#music:hover,#music:focus-visible{opacity:1;text-decoration:underline}
@media (prefers-color-scheme:dark){.sky{fill:#1b2440}.sun{fill:#e8ecf8}.sea{fill:#17466b}.wave{fill:#1c5a86}.sand{fill:#8d7a52}.deep{fill:#123022}.frond{fill:#24603a}.leaf{fill:#2f7143}.nf .ways a{color:#b4a5f5}.nf .ways a:first-child{color:#fff}}
@media (prefers-reduced-motion:no-preference){.woof{animation:woof 1.5s ease-out .3s 2}.dog{animation:bark .5s ease-in-out .3s 4}
.mouse{animation:scurry 2.6s linear .9s 1 both}.open{animation:gape 2.7s linear 1.1s 1 both}.shut{animation:after .1s linear 3.5s 1 both}.meal{animation:swallow 1s ease-out 3.6s 1 both;transform-origin:70px 259px}
.flower{animation:sprout 1.6s cubic-bezier(.3,1.5,.5,1) 2.4s 1 both}.bug{animation:flit 5.4s ease-in-out .2s 1 both}.surfer{animation:surf 14s ease-in-out .2s 1 both}.surfer img{animation:lie 14s linear .2s 1}.splash.l{animation:stroke .6s ease-in-out 4.6s 7}.splash.r{animation:stroke .6s ease-in-out 4.9s 7}}
@keyframes woof{0%,100%{opacity:0;transform:scale(.6)}15%,70%{opacity:1;transform:scale(1)}}
@keyframes bark{40%{transform:translateY(-4%) rotate(2deg)}}
@keyframes scurry{0%{opacity:1;transform:translate(190%,0) scaleX(-1)}25%{opacity:1;transform:translate(190%,-14%) scaleX(-1)}35%{opacity:1;transform:translate(180%,0) scaleX(-1)}92%{opacity:1;transform:translate(0,0) scaleX(-1)}100%{opacity:0;transform:translate(-30%,-10%) scaleX(-1) scale(.4)}}
@keyframes gape{0%,100%{opacity:0}10%,92%{opacity:1}}@keyframes after{from{opacity:0}to{opacity:1}}
@keyframes swallow{0%{transform:translateX(34px) scale(0)}35%{transform:translateX(30px) scale(1.2)}100%{transform:none}}
@keyframes sprout{from{transform:scale(0)}to{transform:none}}
@keyframes flit{0%{transform:translate(-500%,-250%) rotate(40deg)}20%{transform:translate(120%,-380%) rotate(100deg)}40%{transform:translate(420%,-160%) rotate(190deg)}58%{transform:translate(-60%,-90%) rotate(280deg)}76%{transform:translate(-260%,-300%) rotate(330deg)}90%{transform:translate(20%,-90%) rotate(370deg)}100%{transform:rotate(360deg)}}
@keyframes surf{0%{transform:translate(-30%,-26%) scale(0.16,0.16) rotate(-6deg)}6%{transform:translate(-12%,-20%) scale(0.27,0.27) rotate(8deg)}12%{transform:translate(-42%,-12%) scale(0.38,0.38) rotate(-10deg)}12.01%{transform:translate(-42%,-12%) scale(-0.38,0.38) rotate(-10deg)}18%{transform:translate(-8%,-5%) scale(-0.49,0.49) rotate(9deg)}24%{transform:translate(-45%,2%) scale(-0.6,0.6) rotate(-7deg)}24.01%{transform:translate(-45%,2%) scale(0.6,0.6) rotate(-7deg)}30%{transform:translate(-25%,4%) scale(0.65,0.65) rotate(5deg)}32%{transform:translate(-25%,2%) scale(-0.63,0.63) rotate(0deg)}38%{transform:translate(-32%,-4%) scale(-0.54,0.54) rotate(-4deg)}44%{transform:translate(-24%,-10%) scale(-0.43,0.43) rotate(4deg)}50%{transform:translate(-32%,-16%) scale(-0.33,0.33) rotate(-4deg)}56%{transform:translate(-26%,-21%) scale(-0.24,0.24) rotate(4deg)}62%{transform:translate(-30%,-26%) scale(-0.16,0.16) rotate(0deg)}64%{transform:translate(-30%,-26%) scale(0.16,0.16) rotate(-6deg)}70%{transform:translate(-8%,-19%) scale(0.29,0.29) rotate(9deg)}76%{transform:translate(-42%,-11%) scale(0.4,0.4) rotate(-10deg)}76.01%{transform:translate(-42%,-11%) scale(-0.4,0.4) rotate(-10deg)}84%{transform:translate(-5%,-4%) scale(-0.51,0.51) rotate(8deg)}90%{transform:translate(-30%,3%) scale(-0.6,0.6) rotate(-8deg)}90.01%{transform:translate(-30%,3%) scale(0.6,0.6) rotate(-8deg)}100%{transform:translate(0%,0%) scale(0.65,0.65) rotate(0deg)}}
@keyframes lie{0%,30.9%{transform:none}31%,63%{transform:translateY(20%) scale(1.12,.6)}63.1%,100%{transform:none}}
@keyframes stroke{0%,100%{opacity:0;transform:scale(.4)}50%{opacity:1;transform:scale(1.1)}}`

// wise is what the dog puts on for the beach: spectacles and white brows.
const wise = `<svg viewBox="0 0 124 116"><path class="brow" d="M39 29 q9 -10 19 -2 q-10 -2 -19 2z M62 27 q10 -8 19 2 q-9 -4 -19 -2z"/><circle class="glasses" cx="49" cy="39" r="9.5"/><circle class="glasses" cx="71" cy="39" r="9.5"/><path class="glasses" d="M58.5 38 q1.5 -3 3 0 M39.5 37 l-8 -4 M80.5 37 l8 -4"/></svg>`

// writeNotFound answers with the beach page, status 404, under the usual header and footer for
// the reader, and above them the Hub's menu as that person may use it.
func writeNotFound(w http.ResponseWriter, r *http.Request, who pagestyle.Account, menu string) {
	lang := pagestyle.LangFor(w, r)
	t := notFoundWords[lang]
	a := animals()
	img := func(name string) string {
		if a[name] == "" {
			return ""
		}
		return `<img alt="" src="` + a[name] + `">`
	}
	art := `<div class="dog"><div class="in">` + img("dog") + wise + `</div></div><div class="woof" dir="` + map[bool]string{true: "rtl", false: "ltr"}[lang == "ar"] + `">` + html.EscapeString(t[4]) + `</div>` +
		`<div class="surfer"><div class="in"><div class="board"></div>` + img("cat") + `<span class="splash l"></span><span class="splash r"></span></div></div>` + sunflower() + `<div class="mouse">` + img("mouse") + `</div><div class="bug">` + img("bug") + `</div>`
	links := `<a href="/">` + html.EscapeString(t[2]) + `</a>`
	if pagestyle.OnHub {
		links = `<a href="/www/">` + html.EscapeString(t[2]) + `</a><a href="/hub/">` + html.EscapeString(t[3]) + `</a>`
	}
	body := menu + `<style>` + notFoundCSS + `</style><div class="nf"><div class="scene" aria-hidden="true">` + beach() + art + `</div>` +
		`<p>` + html.EscapeString(t[1]) + `</p><b>404</b><div class="ways">` + links + `</div>` +
		`<button type="button" id="music" hidden data-play="` + html.EscapeString(t[5]) + `" data-stop="` + html.EscapeString(t[6]) + `"></button></div><script>` + beachTune + `</script>`
	// the Hub's usual top and foot, with whoever is reading
	page := pagestyle.PageFor(r, lang, t[0], body, who)
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; script-src "+beachTuneHash())
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Del("Content-Length")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(page))
}

// friendly404 puts the beach page in place of a plain-text 404 for a page a browser asked for.
func friendly404(show func(http.ResponseWriter, *http.Request), next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Upgrade") != "" || !strings.Contains(r.Header.Get("Accept"), "text/html") || strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(&notFoundWriter{ResponseWriter: w, r: r, show: show}, r)
	})
}

type notFoundWriter struct {
	http.ResponseWriter
	r              *http.Request
	show           func(http.ResponseWriter, *http.Request)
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
		n.show(n.ResponseWriter, n.r)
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
