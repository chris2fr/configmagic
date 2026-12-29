package core

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// On Windows a Fossil started without hideWindow opens a console window over the desktop app.
func TestFossilRunsWithoutAWindow(t *testing.T) {
	start := regexp.MustCompile(`exec\.Command(Context)?\((ctx, )?(bin|path|p\.FossilPath)\b`)
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
			continue
		}
		src, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(src), "\n")
		for i, l := range lines {
			if !start.MatchString(l) {
				continue
			}
			found++
			if i+1 >= len(lines) || !strings.Contains(lines[i+1], "hideWindow(") {
				t.Errorf("%s:%d starts Fossil without hideWindow on the next line", f.Name(), i+1)
			}
		}
	}
	if found < 4 {
		t.Fatalf("only %d Fossil starts found: has the way they are written changed?", found)
	}
}
