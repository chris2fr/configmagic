package core

import (
	"net/url"
	"path"
	"strings"
)

// CloneName is the name a copy of the project at address takes when none is given: the last part
// of the address. Every hub has a project of its own called "hub", so that one is named after
// its hub as well, such as configmagic.com_hub (a domain name cannot hold "_").
func CloneName(address string) string {
	address = strings.TrimRight(strings.TrimSpace(address), "/")
	name := strings.TrimSuffix(path.Base(address), ".fossil")
	u, err := url.Parse(address)
	if err != nil || u.Host == "" {
		return name
	}
	if at := strings.TrimSuffix(u.Path, ".fossil"); at == "/f/hub" || strings.HasSuffix(at, "/f/hub") {
		host := strings.ToLower(u.Hostname())
		if now := oldServers[host]; now != "" {
			host = now
		}
		return host + "_hub"
	}
	return name
}
