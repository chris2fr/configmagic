package adminsrv

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Brand is the name and looks a Hub shows in place of ConfigMagic's. The zero value changes
// nothing.
type Brand struct {
	Name  string // shown in the bar at the top of every page
	Logo  string // a data: URI, shown beside the name and in the tab
	Color string // #rrggbb, for the bars
	URL   string // where the name leads; "/" when empty

	// who hosts the Hub, named beside the product: "hosted by …"
	Host     string
	HostLogo string // a data: URI
	HostURL  string
}

var colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// NewBrand checks what was asked for and reads the logo from its file.
func NewBrand(name, logoFile, color, url string) (Brand, error) {
	b := Brand{Name: strings.TrimSpace(name), Color: color, URL: url}
	if len(b.Name) > 60 {
		return b, errors.New("--brand-name is at most 60 characters")
	}
	if color != "" && !colorRe.MatchString(color) {
		return b, errors.New("--brand-color is written #rrggbb")
	}
	if url != "" && !strings.HasPrefix(url, "https://") && (!strings.HasPrefix(url, "/") || strings.HasPrefix(url, "//")) {
		return b, errors.New("--brand-url is an https:// address or a path of this Hub")
	}
	var err error
	b.Logo, err = readLogo("--brand-logo", logoFile)
	return b, err
}

// WithHost is b with the name of who hosts the Hub.
func (b Brand) WithHost(name, logoFile, url string) (Brand, error) {
	b.Host, b.HostURL = strings.TrimSpace(name), url
	if b.Host == "" && (logoFile != "" || url != "") {
		return b, errors.New("--host-logo and --host-url need --host-name")
	}
	if len(b.Host) > 60 {
		return b, errors.New("--host-name is at most 60 characters")
	}
	if url != "" && !strings.HasPrefix(url, "https://") {
		return b, errors.New("--host-url is an https:// address")
	}
	var err error
	b.HostLogo, err = readLogo("--host-logo", logoFile)
	return b, err
}

// readLogo is the picture of a file as a data: URI, "" without a file.
func readLogo(flag, file string) (string, error) {
	if file == "" {
		return "", nil
	}
	kind := map[string]string{".svg": "image/svg+xml", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".webp": "image/webp"}[strings.ToLower(filepath.Ext(file))]
	if kind == "" {
		return "", errors.New(flag + " is an .svg, .png, .jpg or .webp picture")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("%s: %w", flag, err)
	}
	if len(data) > 200<<10 {
		return "", errors.New(flag + " is at most 200 KB")
	}
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

var hostedBy = map[string]string{"en": "hosted by", "fr": "hébergé par", "es": "alojado por", "ru": "хостинг:", "ar": "باستضافة"}

var pageLangRe = regexp.MustCompile(`<html[^>]*\slang="([a-z]{2})`)

// hostLine says who hosts the Hub, in the page's language, or failing that the reader's.
func (b Brand) hostLine(page []byte, accept string) string {
	lang := ""
	if m := pageLangRe.FindSubmatch(page); m != nil {
		lang = string(m[1])
	} else if len(accept) >= 2 {
		lang = strings.ToLower(accept[:2])
	}
	words, ok := hostedBy[lang]
	if !ok {
		words = hostedBy["en"]
	}
	who := html.EscapeString(b.Host)
	if b.HostLogo != "" {
		who = `<img src="` + b.HostLogo + `" alt="">` + who
	}
	if b.HostURL != "" {
		who = `<a href="` + html.EscapeString(b.HostURL) + `">` + who + `</a>`
	} else {
		who = `<b>` + who + `</b>`
	}
	return `<span class="cm-host">` + words + ` ` + who + `</span>`
}

// in the bar at the top the line is white; in the app's side column it takes the text's colour
const hostCSS = `<style>.cm-host{display:inline-flex;align-items:center;gap:.35em;font-size:.85rem;font-weight:400;opacity:.92}.cm-host a,.cm-host a:visited,.cm-host b{display:inline-flex;align-items:center;gap:.35em;color:inherit;font-weight:700}.cm-host img{display:inline-block;height:20px;width:auto;filter:none}.cm-bar .cm-host{color:#fff;margin-inline-start:.9rem}p.cm-host{display:flex;justify-content:center;margin:.2rem 0}</style></head>`

func (b Brand) set() bool { return b != Brand{} }

var (
	brandLinkRe = regexp.MustCompile(`(?s)<a class="cm-brand" href="[^"]*">(.*?)</a>`)
	brandImgRe  = regexp.MustCompile(`(<img[^>]*src=")(data:[^"]*)(")`)
	iconRe      = regexp.MustCompile(`(<link rel="icon"[^>]*href=")[^"]*(")`)
	appMarkRe   = regexp.MustCompile(`(<img class="brand"[^>]*src=")[^"]*(")`)
	appTitleRe  = regexp.MustCompile(`(?s)<button type="button" id="gohome".*?</h1>`)
)

// rewrite puts the brand on a page of ConfigMagic's.
func (b Brand) rewrite(page []byte, accept string) []byte {
	line := ""
	if b.Host != "" {
		line = b.hostLine(page, accept)
	}
	page = brandLinkRe.ReplaceAllFunc(page, func(m []byte) []byte {
		inside := brandLinkRe.FindSubmatch(m)[1]
		picture, name := []byte(nil), inside
		if i := bytes.LastIndexByte(inside, '>'); i >= 0 {
			picture, name = inside[:i+1], inside[i+1:]
		}
		if b.Logo != "" {
			picture = brandImgRe.ReplaceAll(picture, []byte("${1}"+b.Logo+"${3}"))
		}
		if b.Name != "" {
			name = []byte(html.EscapeString(b.Name))
		}
		to := b.URL
		if to == "" && (b.Name != "" || b.Logo != "") {
			to = "/"
		}
		link := m
		if to != "" {
			link = []byte(`<a class="cm-brand" href="` + html.EscapeString(to) + `">` + string(picture) + string(name) + `</a>`)
		}
		return append(append([]byte{}, link...), line...)
	})
	if b.Logo != "" {
		page = iconRe.ReplaceAll(page, []byte("${1}"+b.Logo+"${2}"))
		page = appMarkRe.ReplaceAll(page, []byte("${1}"+b.Logo+"${2}"))
	}
	if b.Name != "" {
		page = bytes.Replace(page, []byte("<title>ConfigMagic</title>"), []byte("<title>"+html.EscapeString(b.Name)+"</title>"), 1)
	}
	if line != "" {
		// the app has no bar at the top: the line goes under the name in its side column
		page = appTitleRe.ReplaceAllFunc(page, func(m []byte) []byte {
			return append(append([]byte{}, m...), strings.Replace(strings.Replace(line, "<span ", "<p ", 1), "</span>", "</p>", 1)...)
		})
		page = bytes.Replace(page, []byte("</head>"), []byte(hostCSS), 1)
	}
	if b.Color != "" {
		style := "<style>html body{--bar:" + b.Color + "!important;--head:" + b.Color + "!important}</style></head>"
		page = bytes.Replace(page, []byte("</head>"), []byte(style), 1)
	}
	return page
}

// brandWriter holds an HTML answer back until it is whole; everything else goes through.
type brandWriter struct {
	http.ResponseWriter
	code    int
	decided bool
	holding bool
	held    bytes.Buffer
}

func (w *brandWriter) WriteHeader(code int) {
	if w.decided {
		return
	}
	w.decided, w.code = true, code
	h := w.Header()
	w.holding = strings.HasPrefix(h.Get("Content-Type"), "text/html") && h.Get("Content-Encoding") == ""
	if !w.holding {
		w.ResponseWriter.WriteHeader(code)
	}
}

func (w *brandWriter) Write(p []byte) (int, error) {
	if !w.decided {
		if w.Header().Get("Content-Type") == "" {
			w.Header().Set("Content-Type", http.DetectContentType(p))
		}
		w.WriteHeader(http.StatusOK)
	}
	if w.holding {
		return w.held.Write(p)
	}
	return w.ResponseWriter.Write(p)
}

func (w *brandWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok && !w.holding {
		f.Flush()
	}
}

// branded shows the Hub's own brand on the pages next serves.
func branded(b Brand, next http.Handler) http.Handler {
	if !b.set() {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") != "" || r.Method == http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		r.Header.Del("Accept-Encoding") // a compressed page could not be read
		bw := &brandWriter{ResponseWriter: w}
		next.ServeHTTP(bw, r)
		if !bw.holding {
			return
		}
		page := b.rewrite(bw.held.Bytes(), r.Header.Get("Accept-Language"))
		w.Header().Set("Content-Length", strconv.Itoa(len(page)))
		w.WriteHeader(bw.code)
		_, _ = w.Write(page)
	})
}
