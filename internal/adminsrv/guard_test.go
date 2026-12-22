package adminsrv

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGuardSecrets(t *testing.T) {
	var reached string
	g := GuardSecrets(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		reached = "yes:" + string(b)
	}))
	send := func(method, path, kind, body string) (int, string) {
		reached = ""
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if kind != "" {
			req.Header.Set("Content-Type", kind)
		}
		w := httptest.NewRecorder()
		g.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}
	const form = "application/x-www-form-urlencoded"
	bad := url.Values{"content": {"a\npassword = hunter2hunter2\n"}, "comment": {"x"}}.Encode()
	good := url.Values{"content": {"password: vault:prod/db\ntoken = abcdef123456 configmagic:allow\n"}}.Encode()
	var multi bytes.Buffer
	m := multipart.NewWriter(&multi)
	_ = m.WriteField("content", "api_key: 0123456789abcdef")
	_ = m.Close()

	for _, c := range []struct{ path, kind, body string }{
		{"/essai/fileedit/commit", form, bad},
		{"/essai/fileedit?name=commit", form, bad},
		{"/essai//fileedit/commit", form, bad},
		{"/fileedit", form, bad + "&name=commit"},
		{"/fileedit/commit", m.FormDataContentType(), multi.String()},
		{"/fileedit/commit", form, url.Values{"content": {"ok"}, "comment": {"password=hunter2hunter2"}}.Encode()},
		{"/fileedit/commit?content=password%3Dhunter2hunter2", "", ""},
		{"/fileedit/commit", "text/plain", "password=hunter2hunter2"},
	} {
		code, answer := send("POST", c.path, c.kind, c.body)
		if reached != "" || code < 400 || !strings.Contains(answer, `"error"`) {
			t.Fatalf("%s should be refused: %d %s", c.path, code, answer)
		}
		if strings.Contains(answer, "hunter2") {
			t.Fatal("the answer repeats the secret")
		}
	}
	for _, c := range []struct{ method, path, body string }{
		{"POST", "/essai/fileedit/commit", good},
		{"POST", "/essai/fileedit/diff", bad}, // a preview saves nothing
		{"POST", "/essai/wikisave", bad},
		{"GET", "/essai/fileedit?filename=a.md", ""},
	} {
		if code, answer := send(c.method, c.path, form, c.body); reached != "yes:"+c.body {
			t.Fatalf("%s should pass unchanged: %d %s %q", c.path, code, answer, reached)
		}
	}
}
