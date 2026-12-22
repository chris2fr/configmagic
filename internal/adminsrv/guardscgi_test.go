package adminsrv

import (
	"bufio"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestGuardSCGI(t *testing.T) {
	listen := func() net.Listener {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = l.Close() })
		return l
	}
	fossil := listen()
	got := make(chan string, 10)
	go func() {
		for {
			c, err := fossil.Accept()
			if err != nil {
				return
			}
			br := bufio.NewReader(c)
			vars, raw, err := scgiHead(br)
			if err == nil {
				n, _ := strconv.Atoi(vars["CONTENT_LENGTH"])
				body := make([]byte, n)
				_, _ = io.ReadFull(br, body)
				got <- string(raw) + string(body)
				_, _ = io.WriteString(c, "Status: 200 OK\r\n\r\nfrom fossil")
			}
			_ = c.Close()
		}
	}()
	guard := listen()
	go func() { _ = GuardSCGI(guard, fossil.Addr().String()) }()

	request := func(path, body string) (string, string) {
		h := ""
		for _, kv := range [][2]string{{"CONTENT_LENGTH", strconv.Itoa(len(body))}, {"SCGI", "1"}, {"REQUEST_METHOD", "POST"},
			{"REQUEST_URI", path}, {"CONTENT_TYPE", "application/x-www-form-urlencoded"}, {"REMOTE_USER", "a@example.org"}} {
			h += kv[0] + "\x00" + kv[1] + "\x00"
		}
		sent := strconv.Itoa(len(h)) + ":" + h + "," + body
		c, err := net.Dial("tcp", guard.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		if _, err := io.WriteString(c, sent); err != nil {
			t.Fatal(err)
		}
		answer, _ := io.ReadAll(c)
		return sent, string(answer)
	}
	_, answer := request("/essai/fileedit/commit", url.Values{"content": {"password=hunter2hunter2"}}.Encode())
	if !strings.HasPrefix(answer, "Status: 403") || !strings.Contains(answer, `"error"`) || len(got) != 0 {
		t.Fatal("should be refused:", answer)
	}
	for _, c := range [][2]string{
		{"/essai/fileedit/commit", url.Values{"content": {"nothing to hide"}}.Encode()},
		{"/essai/xfer", strings.Repeat("password=hunter2hunter2\n", 400000)}, // a sync is not an edit, whatever its size
	} {
		sent, answer := request(c[0], c[1])
		if !strings.HasSuffix(answer, "from fossil") {
			t.Fatal(c[0], answer)
		}
		if received := <-got; received != sent {
			t.Fatal(c[0], "was not passed on unchanged")
		}
	}
}
