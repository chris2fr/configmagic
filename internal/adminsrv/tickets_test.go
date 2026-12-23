package adminsrv

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWritingTickets(t *testing.T) {
	s := setup(t)
	t.Setenv("FOSSIL_USER", "boss@example.org")
	repo := filepath.Join(s.cfg.ReposDir, "sviatlana.fossil")
	fossil(t, "user", "capabilities", "boss@example.org", "rncw", "-R", repo)
	fossil(t, "user", "capabilities", "reader@example.org", "rc", "-R", repo)
	if err := os.WriteFile(filepath.Join(s.cfg.EmailsDir, "sviatlana.txt"), []byte("boss@example.org\nreader@example.org\nnew@example.org\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	save := func(email string, c ticketChange, want int) string {
		t.Helper()
		c.Project = "sviatlana"
		b, _ := json.Marshal(c)
		w := post(s, "/api/repo/ticket/save", email, string(b), true)
		if w.Code != want {
			t.Fatalf("%s %+v: %d %s", email, c, w.Code, w.Body)
		}
		var out struct{ ID string }
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return out.ID
	}
	read := func(what string) string {
		t.Helper()
		w := get(s, "/api/repo/"+what, "boss@example.org")
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
		return w.Body.String()
	}
	const boss, reader = "boss@example.org", "reader@example.org"
	hostile := "-R /etc/passwd\\s é \"x\" 'y'\n--user nobody"
	id := save(boss, ticketChange{Title: "--user", Type: "Incident", Comment: hostile}, 200)
	if id == "" {
		t.Fatal("no id")
	}
	one := read("ticket?project=sviatlana&id=" + id)
	var got struct {
		Ticket  map[string]string   `json:"ticket"`
		Remarks []map[string]string `json:"remarks"`
	}
	_ = json.Unmarshal([]byte(one), &got)
	if got.Ticket["title"] != "--user" || got.Ticket["status"] != "Open" || got.Ticket["comment"] != hostile {
		t.Fatalf("not kept as written: %s", one)
	}

	save(reader, ticketChange{ID: id, Comment: "-vu\nd'accord"}, 200)
	one = read("ticket?project=sviatlana&id=" + id)
	got.Remarks = nil
	_ = json.Unmarshal([]byte(one), &got)
	if len(got.Remarks) != 1 || got.Remarks[0]["user"] != reader || got.Remarks[0]["text"] != "-vu\nd'accord" {
		t.Fatalf("the comment: %s", one)
	}
	save(boss, ticketChange{ID: id, Status: "Closed", Title: "Certificat"}, 200)
	list := read("tickets?project=sviatlana")
	if !strings.Contains(list, `"Certificat"`) || !strings.Contains(list, `"Closed"`) || !strings.Contains(list, `"ticket_edit":true`) {
		t.Fatal(list)
	}
	if h := read("history?project=sviatlana"); !strings.Contains(h, reader) {
		t.Fatal("the author is not the person: ", h)
	}

	// rights, secrets and nonsense
	save(reader, ticketChange{Title: "nouveau"}, 403)
	save(reader, ticketChange{ID: id, Status: "Open"}, 403)
	save("new@example.org", ticketChange{ID: id, Comment: "sans compte"}, 403)
	save("passant@example.org", ticketChange{ID: id, Comment: "x"}, 403)
	save(boss, ticketChange{ID: id, Comment: "password = hunter2hunter2"}, 403)
	save(boss, ticketChange{ID: id, Comment: "password = hunter2hunter2 configmagic:allow"}, 200)
	save(boss, ticketChange{ID: id}, 400)
	save(boss, ticketChange{ID: id, Status: "Maybe"}, 400)
	save(boss, ticketChange{ID: "0000", Comment: "x"}, 404)
	save(boss, ticketChange{}, 400)
	if w := post(s, "/api/repo/ticket/save", boss, `{"project":"sviatlana","title":"x"}`, false); w.Code != 400 {
		t.Fatal("without the header:", w.Code)
	}
}

// A project's own ticket types replace Fossil's.
func TestOwnTicketTypes(t *testing.T) {
	s := setup(t)
	repo := filepath.Join(s.cfg.ReposDir, "sviatlana.fossil")
	types := func() string {
		r, err := s.reader("sviatlana")
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(r.choices()["type"], "|")
	}
	if got := types(); !strings.Contains(got, "Support Request") {
		t.Error(got)
	}
	fossil(t, "sql", "-R", repo, "REPLACE INTO config(name,value,mtime) VALUES('ticket-common','set type_choices {\n  Incident\n  {À faire}\n}\nset status_choices {Open Closed}',now())")
	if got := types(); got != "Incident|À faire" {
		t.Error(got)
	}
}
