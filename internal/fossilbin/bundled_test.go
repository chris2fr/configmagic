//go:build bundled

package fossilbin

import (
	"os"
	"testing"
)

func TestExtract(t *testing.T) {
	home := t.TempDir()
	p, err := extract(home)
	if err != nil || p == "" {
		t.Fatalf("extract: %q %v", p, err)
	}
	st, err := os.Stat(p)
	if err != nil || st.Mode()&0o100 == 0 {
		t.Fatalf("not executable: %v %v", st, err)
	}
	p2, _ := extract(home)
	if p != p2 {
		t.Fatalf("not stable: %s vs %s", p, p2)
	}
}

// A build that carries a Fossil is not talked into another one.
func TestOnlyTheCarried(t *testing.T) {
	t.Setenv("CONFIGMAGIC_FOSSIL", "/x/fossil")
	if p := Path(t.TempDir()); !Carried() || p == "" || p == "/x/fossil" {
		t.Fatalf("ran %q", p)
	}
}
