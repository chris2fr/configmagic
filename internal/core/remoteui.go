package core

import (
	"errors"
	"net/url"
	"strings"
)

// RemoteUIURL is the address of the project's Fossil on its server, as it should be opened in
// a browser: the remote of the checkout in dir, without any credentials. It is read from the
// repository, never taken from the page.
func RemoteUIURL(dir string) (string, error) {
	out, err := RunFossil(dir, "remote")
	if err != nil {
		return "", errors.New(maskURL(err.Error()))
	}
	return remoteWebURL(out)
}

func remoteWebURL(out string) (string, error) {
	raw := strings.TrimSpace(out)
	if i := strings.IndexAny(raw, "\r\n"); i >= 0 {
		raw = strings.TrimSpace(raw[:i])
	}
	if raw == "" || raw == "off" {
		return "", errors.New("this project has no server yet: clone it from one, or set its remote address first")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "", errors.New("the server address is not a web address, so there is no Fossil page to open")
	}
	u.User = nil
	u.RawQuery, u.Fragment = "", ""
	return u.String(), nil
}
