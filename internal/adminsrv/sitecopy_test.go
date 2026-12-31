package adminsrv

import (
	"strings"
	"testing"
)

// Only a page with a listing gets the script, and the header names exactly that script.
func TestCopyButtons(t *testing.T) {
	if copyButtons("<p>no listing</p>") != "" {
		t.Fatal("a script for nothing")
	}
	got := copyButtons("<pre><code>ls</code></pre>")
	if !strings.Contains(got, "<script>"+copyScript+"</script>") || !strings.HasPrefix(copyHash, "'sha256-") {
		t.Fatal(got)
	}
}
