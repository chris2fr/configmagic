package release

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The desktop app's own file, used when it is built by hand, says the same number.
func TestDesktopFileAgrees(t *testing.T) {
	b, err := os.ReadFile("../../desktop/wails.json")
	if err != nil {
		t.Fatal(err)
	}
	var w struct {
		Info struct {
			ProductVersion string `json:"productVersion"`
		} `json:"info"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		t.Fatal(err)
	}
	if w.Info.ProductVersion != Number {
		t.Fatalf("desktop/wails.json says %s, version.go says %s", w.Info.ProductVersion, Number)
	}
}

// The server's Python pages show the same number.
func TestServicePagesAgree(t *testing.T) {
	for _, f := range []string{"../../services/acces-demandes.py", "../../services/fossil-public.py"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "\nVERSION = \""+Number+"\"\n") {
			t.Errorf("%s does not say %s", f, Number)
		}
	}
}
