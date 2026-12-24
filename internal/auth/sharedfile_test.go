//go:build unix

package auth

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// Two servers with the same file lose nothing, and in a shared folder each can read it.
func TestTwoServersShareOneTokenFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, os.ModeSetgid|0o770); err != nil {
		t.Skip("no setgid here")
	}
	path := filepath.Join(dir, "jetons.json")
	a, b := &TokenStore{Path: path}, &TokenStore{Path: path}
	var wg sync.WaitGroup
	for i := range 20 {
		s := a
		if i%2 == 1 {
			s = b
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := s.Mint("ana@example.org", "t", 1); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	l, err := a.List("ana@example.org")
	if err != nil || len(l) != 20 {
		t.Fatalf("%d tokens, %v", len(l), err)
	}
	st, err := os.Stat(path)
	if err != nil || st.Mode().Perm() != 0o660 {
		t.Fatalf("shared file: %v %v", st.Mode(), err)
	}
	own := filepath.Join(t.TempDir(), "jetons.json")
	if _, _, err := (&TokenStore{Path: own}).Mint("ana@example.org", "t", 1); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(own); st.Mode().Perm() != 0o600 {
		t.Fatalf("private file: %v", st.Mode())
	}
}
