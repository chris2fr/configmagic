package adminsrv

import (
	"bytes"
	"io"
	"mime"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

// Fossil's online editor (/fileedit) commits without ConfigMagic's programs, so their secret
// check does not run. GuardSecrets runs it on the request that saves a file, before Fossil
// sees it. It guards against mistakes: someone allowed to commit can still push what they
// like with Fossil itself. Wiki pages, tickets and posts are not checked.

const guardMaxBody = 5 << 20

// GuardSecrets refuses a web edit whose text or comment looks like it holds a secret.
func GuardSecrets(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		editor, commit := false, false
		for _, p := range parts {
			editor = editor || p == "fileedit"
			commit = commit || (editor && p == "commit")
		}
		// Fossil refuses to save from anything but a POST
		if !editor || r.Method != http.MethodPost {
			next.ServeHTTP(w, r)
			return
		}
		refuse := func(code int, msg string) {
			// Fossil's own shape for an error, which the editor shows
			writeJSON(w, code, map[string]any{"error": msg})
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, guardMaxBody+1))
		if err != nil || len(body) > guardMaxBody {
			refuse(http.StatusRequestEntityTooLarge, "Not saved: too large to check for secrets. Commit it from your computer.")
			return
		}
		form, ok := formOf(r, body)
		if !ok {
			refuse(http.StatusBadRequest, "Not saved: this request could not be checked for secrets.")
			return
		}
		for _, n := range form["name"] {
			commit = commit || n == "commit"
		}
		if commit {
			var hits []string
			for _, field := range []string{"content", "comment"} {
				label := "line"
				if field == "comment" {
					label = "comment line"
				}
				for _, v := range form[field] {
					for _, h := range core.ScanText(label, v) {
						hits = append(hits, strings.Replace(h, ":", " ", 1)) // "line 2: ..."
					}
				}
			}
			if len(hits) > 0 {
				if len(hits) > 5 {
					hits = hits[:5]
				}
				refuse(http.StatusForbidden, "Not saved: this looks like a password or key ("+strings.Join(hits, "; ")+
					"). Write where the secret is kept, not the secret itself. If it is not a secret, add "+core.AllowMark+" on that line and save again.")
				return
			}
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.ContentLength = int64(len(body))
		r.TransferEncoding = nil
		next.ServeHTTP(w, r)
	})
}

// formOf gives the fields of the address and of the body, as Fossil would read them.
func formOf(r *http.Request, body []byte) (url.Values, bool) {
	c := r.Clone(r.Context())
	c.Body = io.NopCloser(bytes.NewReader(body))
	c.ContentLength = int64(len(body))
	c.Form, c.PostForm, c.MultipartForm = nil, nil, nil
	kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	var err error
	switch {
	case len(body) == 0:
		return r.URL.Query(), true
	case r.Header.Get("Content-Encoding") != "":
		return nil, false
	case kind == "multipart/form-data":
		err = c.ParseMultipartForm(guardMaxBody)
	case kind == "application/x-www-form-urlencoded":
		err = c.ParseForm()
	default:
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	return c.Form, true
}

// GuardProxy is the check in front of a Fossil web server that something else runs.
func GuardProxy(upstream *url.URL) http.Handler {
	p := httputil.NewSingleHostReverseProxy(upstream) // keeps the Host header, which Fossil needs
	return GuardSecrets(p)
}
