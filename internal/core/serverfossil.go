package core

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Versions is the Fossil a server runs beside the one used here. A server says its version at
// the start of a sync; here it is asked for that alone, which reads and changes nothing.
type Versions struct {
	Server string `json:"server"` // "" when the server did not say (offline, refused, not Fossil)
	Mine   string `json:"mine"`
	Differ bool   `json:"differ"` // both known, and not the same major and minor number
}

var (
	serverVersionRe = regexp.MustCompile(`(?m)^pragma server-version (\d+)`)
	myVersionRe     = regexp.MustCompile(`version (\d+)\.(\d+)`)
	versionsMu      sync.Mutex
	versionsSeen    = map[string]seenVersion{}
)

type seenVersion struct {
	number int // as Fossil counts: 22800 is 2.28
	at     time.Time
}

// askVersion sends the one line a sync begins with and reads the server's answer to it.
func askVersion(address string) int {
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return 0
	}
	u.User, u.RawQuery, u.Fragment = nil, "", ""
	u.Path = strings.TrimRight(u.Path, "/") + "/xfer"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), strings.NewReader("pragma client-version 22800 20260311 113146\n"))
	if err != nil {
		return 0
	}
	req.Header.Set("Content-Type", "application/x-fossil-debug")
	req.Header.Set("User-Agent", "Fossil/2.28")
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := c.Do(req)
	if err != nil {
		return 0
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
	m := serverVersionRe.FindSubmatch(body)
	if res.StatusCode != http.StatusOK || m == nil {
		return 0
	}
	n, _ := strconv.Atoi(string(m[1]))
	return n
}

// ServerFossil compares the Fossil behind address with the one used here. What a server said
// is kept for ten minutes.
func ServerFossil(address string) Versions {
	v := Versions{}
	mine := 0
	if m := myVersionRe.FindStringSubmatch(WhichFossil().Version); m != nil {
		v.Mine = m[1] + "." + m[2]
		major, _ := strconv.Atoi(m[1])
		minor, _ := strconv.Atoi(m[2])
		mine = major*100 + minor
	}
	address = strings.TrimSpace(address)
	versionsMu.Lock()
	seen, ok := versionsSeen[address]
	versionsMu.Unlock()
	if !ok || time.Since(seen.at) > 10*time.Minute {
		seen = seenVersion{at: time.Now()}
		if route, gated := sharedRoute(address); gated { // behind the sign-in, as a sync goes
			_, _ = route.withProxy(func(effective string) (string, error) {
				seen.number = askVersion(effective)
				return "", nil
			})
		} else {
			seen.number = askVersion(address)
		}
		if seen.number > 0 { // no answer is asked again next time
			versionsMu.Lock()
			versionsSeen[address] = seen
			versionsMu.Unlock()
		}
	}
	if n := seen.number; n > 0 {
		v.Server = fmt.Sprintf("%d.%d", n/10000, n/100%100)
		v.Differ = mine > 0 && n/100 != mine
	}
	return v
}

// ProjectFossil is ServerFossil for a project: the server its copy here syncs with, or, for one
// that is only on the Hub, its place there.
func ProjectFossil(group, path string) (Versions, error) {
	if group != "" {
		d, err := GroupDir(group)
		if err != nil {
			return Versions{}, err
		}
		out, err := RunFossil(d, "remote")
		if err != nil {
			return Versions{}, nil
		}
		return ServerFossil(out), nil
	}
	for _, part := range strings.Split(path, "/") {
		if !projectKeyRe.MatchString(part) || part == ".." {
			return Versions{}, errKey
		}
	}
	return ServerFossil(CloneBase() + path), nil
}
