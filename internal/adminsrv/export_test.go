package adminsrv

import (
	"strings"
	"testing"
)

func TestMarkdownOf(t *testing.T) {
	name, md := markdownOf("ticket", "0123456789abcdef", "fr", "", map[string]any{
		"ticket":  map[string]any{"title": "Porte: cassée / bis", "status": "Open", "comment": "Le gond.\r\nIl grince."},
		"remarks": []map[string]any{{"user": "ana", "date": "2026-01-02 03:04:05", "text": "Vu."}},
		"files":   []ticketFile{{Name: "gond.jpg"}},
		"choices": map[string]any{"status": []string{"Open", "Closed"}},
	})
	if name != "Porte- cassée - bis.md" {
		t.Error("name:", name)
	}
	for _, want := range []string{"# Porte: cassée / bis", "- ID: 0123456789", "- État: Open", "## Description\n\nLe gond.\nIl grince.", "### ana · 2026-01-02 03:04:05 UTC", "- gond.jpg"} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in:\n%s", want, md)
		}
	}
	if strings.Contains(md, "Closed") {
		t.Error("the form's choices are in the export:\n" + md)
	}
	_, md = markdownOf("thread", "x", "en", "", map[string]any{"title": "Hello", "posts": []map[string]any{
		{"user": "a", "date": "d", "text": "kept"}, {"user": "b", "date": "d", "text": "held", "waiting": true}, {"user": "c", "date": "d", "text": "", "deleted": true}}})
	if !strings.Contains(md, "kept") || strings.Contains(md, "held") || strings.Contains(md, "## c") {
		t.Error("thread:\n" + md)
	}
	if name, _ = markdownOf("page", "", "en", "", map[string]any{"name": "..", "text": "t"}); name != "export.md" {
		t.Error("a name of dots:", name)
	}
}

// The exported ticket says where it is, after its date.
func TestExportLink(t *testing.T) {
	out := map[string]any{"ticket": map[string]any{"id": "0123456789abcdef", "title": "T", "date": "2026-01-01", "comment": "c"}}
	link := shareLink("https://hub.example.org/f/x", "ticket", "0123456789", out)
	_, text := markdownOf("ticket", "0123456789", "fr", link, out)
	if !strings.Contains(text, "- Modifié le: 2026-01-01\n- Lien: https://hub.example.org/f/x/tktview/0123456789abcdef\n") {
		t.Fatal(text)
	}
	if shareLink("", "ticket", "1", out) != "" {
		t.Fatal("a link from no address")
	}
}
