package fossilbin

import "testing"

func TestOverride(t *testing.T) {
	t.Setenv("CONFIGMAGIC_FOSSIL", "/x/fossil")
	if Path(t.TempDir()) != "/x/fossil" || Bundled("") {
		t.Fatal("override ignored")
	}
}
