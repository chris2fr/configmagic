package adminsrv

import (
	"bufio"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// A request is e-mailed to the project's administrators and the global ones, one message each,
// and what the person typed cannot add a header.
func TestNotifyRequest(t *testing.T) {
	s, _ := newFront(t)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	var mu sync.Mutex
	var rcpt, data []string
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				in := bufio.NewReader(c)
				say := func(s string) { _, _ = c.Write([]byte(s + "\r\n")) }
				say("220 test")
				inData, msg := false, ""
				for {
					line, err := in.ReadString('\n')
					if err != nil {
						return
					}
					switch {
					case inData && line == ".\r\n":
						mu.Lock()
						data = append(data, msg)
						mu.Unlock()
						inData = false
						say("250 ok")
					case inData:
						msg += line
					case strings.HasPrefix(line, "RCPT"):
						mu.Lock()
						rcpt = append(rcpt, line)
						mu.Unlock()
						say("250 ok")
					case strings.HasPrefix(line, "DATA"):
						inData = true
						say("354 go")
					case strings.HasPrefix(line, "QUIT"):
						say("221 bye")
						return
					default:
						say("250 ok")
					}
				}
			}()
		}
	}()
	s.cfg.RequestsDir = t.TempDir()
	s.cfg.Notify = Notify{SMTP: l.Addr().String(), From: "configmagic@example.org"}
	s.cfg.Discovery.AdminURL = "https://admin.example.org/"
	if err := s.fileRequest("stranger@example.org", "sviatlana", "", "please\nBcc: evil@example.org"); err != nil {
		t.Fatal(err)
	}
	s.mail.Wait()
	mu.Lock()
	defer mu.Unlock()
	all := strings.Join(rcpt, "")
	if !strings.Contains(all, "boss@example.org") || !strings.Contains(all, "root@example.org") || strings.Contains(all, "reader@example.org") || strings.Contains(all, "evil") {
		t.Fatalf("recipients: %q", all)
	}
	head, body, _ := strings.Cut(data[0], "\r\n\r\n")
	if strings.Contains(head, "Bcc") || !strings.Contains(body, "> Bcc: evil@example.org") || !strings.Contains(body, "sviatlana") || !strings.Contains(body, "admin.example.org") {
		t.Errorf("message: %q", data[0])
	}
}

// The person is told the answer, with the project's address when accepted.
func TestAnswerMail(t *testing.T) {
	r := accessRequest{ID: "1", Email: "new@example.org", Project: "sviatlana"}
	yes := string(answerMail("cm@example.org", r, true, "https://fossil.example.org/sviatlana", time.Now()))
	no := string(answerMail("cm@example.org", r, false, "https://fossil.example.org/sviatlana", time.Now()))
	if !strings.Contains(yes, "To: new@example.org\r\n") || !strings.Contains(yes, "fossil.example.org/sviatlana") || !strings.Contains(yes, "You now have access") {
		t.Error(yes)
	}
	if !strings.Contains(no, "was not accepted") || strings.Contains(no, "fossil.example.org") {
		t.Error(no)
	}
}
