package core

import (
	"context"
	"net/url"

	"github.com/chris2fr/configmagic/internal/sso"
)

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
	a := ServerAccount{Address: u.Scheme + "://" + u.Host + "/", Host: u.Host}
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
