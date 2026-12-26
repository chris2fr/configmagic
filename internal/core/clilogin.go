package core

import (
	"strings"
	"time"
)

// StartAppSignIn signs in the way the apps do, when the server at address connects apps and a
// browser on this machine can answer: the person's sign-in on the hub serves, and there is no
// second one at the login service. offered is false when another way is needed. show is given
// the page to open. WaitLogin then says how it ended.
func StartAppSignIn(address string, show func(page string)) (view LoginView, offered bool, err error) {
	host, err := LoginHost(address)
	if err != nil {
		return LoginView{}, false, err
	}
	endpoint := appSignInFor(address)
	if endpoint == "" {
		return LoginView{}, false, nil
	}
	old := OpenSignInWindow
	OpenSignInWindow = show
	defer func() { OpenSignInWindow = old }()
	view, err = startAppSignIn(host, endpoint)
	return view, true, err
}

// WaitLogin waits for the sign-in under way to end and says how it did.
func WaitLogin() LoginView {
	for {
		v := LoginProgress()
		if !v.Active {
			return v
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// ServerSignIn is the login service and public client a server says its apps use, for the
// sign-in with a code; both empty when it does not say.
func ServerSignIn(address string) (issuer, clientID string) {
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	si, err := Discover(address)
	if err != nil || si.SignIn.Issuer == "" || si.SignIn.ClientID == "" {
		return "", ""
	}
	return si.SignIn.Issuer, si.SignIn.ClientID
}
