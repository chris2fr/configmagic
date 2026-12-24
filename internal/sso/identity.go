package sso

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

// Identity says who a stored login is, for showing in a message ("you are signed
// in as ..."). It reads the e-mail address and user name from the claims of the
// id token, or the access token. The token is not verified: this is for display
// only, never for deciding what anyone may do.
func Identity(e Entry) (email, username string) {
	if e.Email != "" {
		return e.Email, ""
	}
	for _, tok := range []string{e.IDToken, e.AccessToken} {
		parts := strings.Split(tok, ".")
		if len(parts) != 3 {
			continue
		}
		b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
		if err != nil {
			continue
		}
		var c struct {
			Email    string `json:"email"`
			Username string `json:"preferred_username"`
		}
		if json.Unmarshal(b, &c) != nil {
			continue
		}
		if email == "" {
			email = c.Email
		}
		if username == "" {
			username = c.Username
		}
	}
	return email, username
}
