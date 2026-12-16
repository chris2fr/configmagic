package core

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestProject(t *testing.T) {
	dir := setup(t)
	defer StopFossilUIs()
	p, err := GetProject(dir)
	if err != nil {
		t.Skip("fossil unavailable:", err)
	}
	if p.Name != "demo" {
		t.Errorf("new projects are named after the project, got %q", p.Name)
	}
	want := Project{Name: "Acme's \"prod\" ☃ servers", Description: "Line one; it's 100% fine\nline two with 'quotes', \"double\" and ;--"}
	if err := SetProject(dir, want); err != nil {
		t.Fatal(err)
	}
	got, err := GetProject(dir)
	if err != nil || got != want {
		t.Fatalf("round trip: %+v %v", got, err)
	}
	// Fossil itself shows it
	url, err := StartFossilUI(dir)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get(url + "home")
	if err == nil {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if !strings.Contains(string(b), "Acme") {
			t.Errorf("Fossil's page does not show the project name")
		}
	}
	// empty clears, bad input is refused
	if err := SetProject(dir, Project{}); err != nil {
		t.Fatal(err)
	}
	if g, _ := GetProject(dir); g != (Project{}) {
		t.Errorf("not cleared: %+v", g)
	}
	for _, bad := range []Project{{Name: "a\nb"}, {Name: strings.Repeat("x", 201)}, {Description: strings.Repeat("x", 5001)}, {Name: "a\x00b"}} {
		if SetProject(dir, bad) == nil {
			t.Errorf("accepted %.20q", bad.Name)
		}
	}
}
