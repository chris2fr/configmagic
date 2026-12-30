package adminsrv

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLook(t *testing.T) {
	s := setup(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 2 2"/>`)
	if got := s.lookOf("sviatlana"); got != (look{}) {
		t.Fatal(got)
	}
	if err := s.setLook("sviatlana", "boss@example.org", "#12ab34", svg); err != nil {
		t.Fatal(err)
	}
	got := s.lookOf("sviatlana")
	if got.Color != "#12ab34" || got.Logo[:26] != "data:image/svg+xml;base64," {
		t.Fatal(got)
	}
	for _, bad := range [][]byte{[]byte("<html><svg>"), []byte("MZ program")} {
		if s.setLook("sviatlana", "boss@example.org", "", bad) == nil {
			t.Error("taken", string(bad))
		}
	}
	if s.setLook("sviatlana", "boss@example.org", "red", nil) == nil {
		t.Error("a colour by name")
	}
	if err := s.setLook("sviatlana", "boss@example.org", "-", []byte{}); err != nil {
		t.Fatal(err)
	}
	if got := s.lookOf("sviatlana"); got != (look{}) {
		t.Fatal(got)
	}
	// a page written by hand: its other keys are kept, a secret stops the rewrite
	repo, _ := s.repoFile("sviatlana")
	page := filepath.Join(t.TempDir(), "page")
	write := func(text string) {
		if err := os.WriteFile(page, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		fossil(t, "wiki", "commit", lookPage, page, "-M", "text/plain", "-R", repo, "--user", "boss@example.org")
	}
	write(`{"color":"#000000","note":"kept"}`)
	if err := s.setLook("sviatlana", "boss@example.org", "#ffffff", nil); err != nil {
		t.Fatal(err)
	}
	if set, ok := lookSettings(repo); !ok || set["note"] != "kept" || set["color"] != "#ffffff" {
		t.Fatal(set, ok)
	}
	for _, bad := range []string{"not JSON", `{"note":"password: hunter22secret"}`} {
		write(bad)
		if s.setLook("sviatlana", "boss@example.org", "#111111", nil) == nil {
			t.Error("rewritten", bad)
		}
	}
	// they are not offered among the project's downloads
	r, err := s.reader("sviatlana")
	if err != nil {
		t.Fatal(err)
	}
	if list, err := r.downloads(); err != nil || len(list) != 0 {
		t.Fatal(list, err)
	}
}
