package core

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/chris2fr/configmagic/internal/sso"
)

// adminSite is where ConfigMagic's projects are administered.
const adminSite = "https://hub.configmagic.com/admin/"

// adminPage is the administration page of the project served at remote, or "" when it is not
// on one of ConfigMagic's sites.
func adminPage(remote string) string {
	u, err := url.Parse(remote)
	if err != nil || !teamHost(u.Host) {
		return ""
	}
	// a hub serves its projects at /f/<name>; the administration goes by the name alone
	name := strings.TrimPrefix(strings.Trim(u.EscapedPath(), "/"), "f/")
	if name == "" {
		return ""
	}
	// Project Admin's page on the hub: /app/<project>/admin/
	return strings.TrimSuffix(adminSite, "/admin/") + "/app/" + name + "/admin/"
}

// AdminUIURL is the administration page of the project in dir.
func AdminUIURL(dir string) (string, error) {
	remote, err := RemoteUIURL(dir)
	if err != nil {
		return "", err
	}
	if page := adminPage(remote); page != "" {
		return page, nil
	}
	return "", errors.New("this project is not on a ConfigMagic server")
}

// AccountFor says where the project in dir is served and who is signed in there.
func AccountFor(dir string) ServerAccount {
	remote, err := RemoteUIURL(dir)
	if err != nil {
		return ServerAccount{}
	}
	u, err := url.Parse(remote)
	if err != nil {
		return ServerAccount{}
	}
	a := ServerAccount{Address: u.Scheme + "://" + u.Host + "/", Host: u.Host, Admin: adminPage(remote)}
	if e, ok := SSOStore().Get(u.Host); ok {
		a.FossilUser = e.FossilUser
	}
	_, from, err := TokenFor(context.Background(), u.Host)
	if err != nil {
		return a
	}
	a.SignedIn = true
	if e, ok := SSOStore().Get(from); ok {
		email, user := sso.Identity(e)
		a.Who = firstNonEmpty(email, user)
	}
	return a
}
