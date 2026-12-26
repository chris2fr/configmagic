package adminsrv

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestTicketAttachments(t *testing.T) {
	s := setup(t)
	w := post(s, "/api/repo/ticket/save", "boss@example.org", `{"project":"sviatlana","title":"With a photo"}`, true)
	var made struct{ ID string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &made) != nil || made.ID == "" {
		t.Fatal(w.Code, w.Body)
	}
	body := func(id, name, text string) string {
		b, _ := json.Marshal(map[string]string{"project": "sviatlana", "id": id, "name": name, "data": base64.StdEncoding.EncodeToString([]byte(text))})
		return string(b)
	}
	for _, c := range []struct {
		who, body string
		code      int
	}{
		{"reader@example.org", body(made.ID, "a.txt", "x"), 403},
		{"boss@example.org", body(made.ID, "../a.txt", "x"), 400},
		{"boss@example.org", body(made.ID, "a\".txt", "x"), 400},
		{"boss@example.org", body("0000000000000000000000000000000000000000", "a.txt", "x"), 404},
		{"boss@example.org", body(made.ID, "a.txt", "password = hunter2hunter2"), 403},
		{"boss@example.org", body(made.ID, "photo é 1.png", "first"), 200},
		{"boss@example.org", body(made.ID, "photo é 1.png", "second\x00\r\n--binary"), 200},
	} {
		if w := post(s, "/api/repo/ticket/attach", c.who, c.body, true); w.Code != c.code {
			t.Fatal(c.who, c.code, w.Code, w.Body)
		}
	}
	w = get(s, "/api/repo/ticket?project=sviatlana&id="+made.ID, "boss@example.org")
	if w.Code != 200 || strings.Count(w.Body.String(), `"name":"photo é 1.png"`) != 1 || strings.Contains(w.Body.String(), `"src"`) ||
		!strings.Contains(w.Body.String(), `"ticket_attach":true`) {
		t.Fatal(w.Code, w.Body)
	}
	w = get(s, "/api/repo/ticket/file?project=sviatlana&id="+made.ID+"&name=photo+%C3%A9+1.png", "boss@example.org")
	if w.Code != 200 || w.Body.String() != "second\x00\r\n--binary" || !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment") {
		t.Fatal(w.Code, w.Body)
	}
	if w := get(s, "/api/repo/ticket/file?project=sviatlana&id="+made.ID+"&name=other", "boss@example.org"); w.Code != 404 {
		t.Fatal(w.Code, w.Body)
	}
}
