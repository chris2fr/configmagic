//go:build !bundled

package fossilbin

import "testing"

func TestOverride(t *testing.T) {
	t.Setenv("CONFIGMAGIC_FOSSIL", "/x/fossil")
	if Path(t.TempDir()) != "/x/fossil" || Carried() {
		t.Fatal("override ignored")
	}
}
