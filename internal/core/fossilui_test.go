package core

import (
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestFossilUI(t *testing.T) {
	dir := setup(t)
	defer StopFossilUIs()
	url, err := StartFossilUI(dir)
	if err != nil {
		t.Skip("fossil unavailable: ", err)
	}
	if !strings.HasPrefix(url, "http://127.0.0.1:") {
		t.Fatalf("url %s", url)
	}
	resp, err := http.Get(url + "timeline")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("timeline: %v %v", resp, err)
	}
	resp.Body.Close()
	again, _ := StartFossilUI(dir)
	if again != url {
		t.Errorf("not reused: %s vs %s", again, url)
	}
	StopFossilUIs()
	time.Sleep(300 * time.Millisecond)
	addr := strings.TrimSuffix(strings.TrimPrefix(url, "http://"), "/")
	if c, err := net.DialTimeout("tcp", addr, 300*time.Millisecond); err == nil {
		c.Close()
		t.Error("still listening after stop")
	}
	// a fresh start works after a stop
	if u2, err := StartFossilUI(dir); err != nil || u2 == "" {
		t.Errorf("restart: %q %v", u2, err)
	}
}
