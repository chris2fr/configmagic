package core

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

// latestReleaseURL is where the newest release is asked for (a variable for the tests).
var latestReleaseURL = "https://api.github.com/repos/chris2fr/configmagic/releases/latest"

var releaseRe = regexp.MustCompile(`^v(\d{1,4})\.(\d{1,4})\.(\d{1,4})$`)

// newerRelease says whether release tag a is newer than b; false unless both are plain releases.
func newerRelease(a, b string) bool {
	x, y := releaseRe.FindStringSubmatch(a), releaseRe.FindStringSubmatch(b)
	if x == nil || y == nil {
		return false
	}
	for i := 1; i <= 3; i++ {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m > n
		}
	}
	return false
}

// NewerVersion returns the tag of a release newer than current, or "". It asks GitHub at most
// once a day, sends nothing about the person or their projects, and stays quiet on any trouble.
// Builds that are not a release, and people who turned it off, are not looked up at all.
func NewerVersion(current string) string {
	if !releaseRe.MatchString(current) || LoadPrefs().NoUpdateCheck {
		return ""
	}
	file := filepath.Join(HomeDir(), "update.json")
	var c struct {
		Checked time.Time `json:"checked"`
		Latest  string    `json:"latest"`
	}
	if b, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	if time.Since(c.Checked) > 24*time.Hour {
		c.Checked = time.Now().UTC()
		if resp, err := (&http.Client{Timeout: 10 * time.Second}).Get(latestReleaseURL); err == nil {
			var r struct {
				Tag string `json:"tag_name"`
			}
			if resp.StatusCode == http.StatusOK && json.NewDecoder(resp.Body).Decode(&r) == nil && releaseRe.MatchString(r.Tag) {
				c.Latest = r.Tag
			}
			resp.Body.Close()
		}
		b, _ := json.Marshal(c)
		if os.MkdirAll(HomeDir(), 0o755) == nil {
			_ = os.WriteFile(file, b, 0o644)
		}
	}
	if newerRelease(c.Latest, current) {
		return c.Latest
	}
	return ""
}
