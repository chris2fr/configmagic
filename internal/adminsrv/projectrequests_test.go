package adminsrv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectRequests(t *testing.T) {
	s := setup(t)
	data := t.TempDir()
	s.cfg.RequestsDir = filepath.Join(data, "demandes")
	dir := filepath.Join(data, "projets")

	// no folder of project requests: the site says so
	if w := get(s, "/api/project-requests", "root@example.org"); w.Code != 200 || !strings.Contains(w.Body.String(), `"configured":false`) {
		t.Fatal(w.Code, w.Body)
	}
	os.MkdirAll(dir, 0o770)
	write := func(file, id, name, status string) {
		body := `{"id":"` + id + `","date":"2027-01-02T10:00:00Z","courriel":"Ann@Example.org","nom":"` + name + `","description":"d","visibilite":"private","modele":"","langue":"fr","statut":"` + status + `"}`
		if err := os.WriteFile(filepath.Join(dir, file), []byte(body), 0o660); err != nil {
			t.Fatal(err)
		}
	}
	write("a.json", "aaaa", "arezki", "attente")
	write("b.json", "bbbb", "done", "cree")
	write("c.json", "cccc", "arezki", "attente")
	write("d.json", "dddd", "../x", "attente")

	// only an administrator of ConfigMagic, not of a project
	for _, who := range []string{"boss@example.org", "new@example.org"} {
		if w := get(s, "/api/project-requests", who); w.Code != 403 {
			t.Error(who, w.Code)
		}
		if w := post(s, "/api/project-requests/accept", who, `{"id":"aaaa"}`, true); w.Code != 403 {
			t.Error(who, w.Code)
		}
	}
	w := get(s, "/api/project-requests", "root@example.org")
	body := w.Body.String()
	if w.Code != 200 || !strings.Contains(body, `"email":"ann@example.org"`) || strings.Contains(body, `"done"`) || strings.Contains(body, "../x") {
		t.Fatal(w.Code, body)
	}
	if w := post(s, "/api/project-requests/accept", "root@example.org", `{"id":"aaaa"}`, false); w.Code != 400 {
		t.Error("without the header", w.Code)
	}
	if w := post(s, "/api/project-requests/accept", "root@example.org", `{"id":"aaaa"}`, true); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "a.json"))
	for _, want := range []string{`"statut":"accepte"`, `"decide_par":"root@example.org"`, `"langue":"fr"`, `"nom":"arezki"`} {
		if !strings.Contains(string(b), want) {
			t.Error("missing", want, string(b))
		}
	}
	// answered once; and the same name is not accepted twice
	if w := post(s, "/api/project-requests/refuse", "root@example.org", `{"id":"aaaa"}`, true); w.Code != 409 {
		t.Error("twice", w.Code)
	}
	if w := post(s, "/api/project-requests/accept", "root@example.org", `{"id":"cccc"}`, true); w.Code != 409 {
		t.Error("taken", w.Code)
	}
	if w := post(s, "/api/project-requests/refuse", "root@example.org", `{"id":"cccc"}`, true); w.Code != 200 {
		t.Error(w.Code, w.Body)
	}
}

// A request that could not be made can be tried again or cleared away, and only such a one.
func TestProjectRequestRetryAndDismiss(t *testing.T) {
	s := setup(t)
	data := t.TempDir()
	s.cfg.RequestsDir = filepath.Join(data, "demandes")
	dir := filepath.Join(data, "projets")
	os.MkdirAll(dir, 0o770)
	for id, status := range map[string]string{"aaaa": "erreur", "bbbb": "erreur", "cccc": "attente"} {
		body := `{"id":"` + id + `","date":"2027-01-02T10:00:00Z","courriel":"ann@example.org","nom":"n-` + id + `","statut":"` + status + `"}`
		if err := os.WriteFile(filepath.Join(dir, id+".json"), []byte(body), 0o660); err != nil {
			t.Fatal(err)
		}
	}
	if w := post(s, "/api/project-requests/dismiss", "boss@example.org", `{"id":"aaaa"}`, true); w.Code != 403 {
		t.Error("an administrator of one project cleared it", w.Code)
	}
	if w := post(s, "/api/project-requests/dismiss", "root@example.org", `{"id":"cccc"}`, true); w.Code != 409 {
		t.Error("a waiting request was cleared", w.Code)
	}
	for path, id := range map[string]string{"dismiss": "aaaa", "retry": "bbbb"} {
		if w := post(s, "/api/project-requests/"+path, "root@example.org", `{"id":"`+id+`"}`, true); w.Code != 200 {
			t.Fatal(path, w.Code, w.Body)
		}
	}
	w := get(s, "/api/project-requests", "root@example.org")
	if b := w.Body.String(); strings.Contains(b, "n-aaaa") || !strings.Contains(b, `"status":"accepte"`) {
		t.Error(b)
	}
}
