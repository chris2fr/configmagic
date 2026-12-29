package adminsrv

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

// A public project takes tickets, forum posts and chat messages from anyone who signs in, under
// their own name: a visitor. The files and the wiki stay with the people on its list. Who has
// not signed in ("nobody") only reads, and has no chat: Fossil's one chat right also posts.
const (
	// open a ticket (n), comment on one (c), read the forum (2), post there with approval (3),
	// read and write the chat (C)
	visitorCaps = "23ncC"
	// 4: a moderator said this person's posts no longer wait for approval
	visitorMayHold = visitorCaps + "4"
)

// visitor gives the login a signed-in person who is not on the list writes under in a project
// somebody published, making the account the first time; "" when they may only read. An
// account that holds anything more (a former member's) is not used, and rights an
// administrator took away are not given back.
func (s *Server) visitor(project, email string) string {
	email = strings.ToLower(email)
	// a plain address, which Fossil cannot take for an option or for one of its own accounts
	if !emailRe.MatchString(email) || len(email) > 254 || strings.HasPrefix(email, "-") || !s.published(project) {
		return ""
	}
	writeMu.Lock()
	defer writeMu.Unlock()
	us, err := s.users(project)
	if err != nil {
		return ""
	}
	for _, u := range us {
		if strings.ToLower(u.Login) == email {
			if strings.Trim(u.Caps, visitorMayHold) != "" {
				return ""
			}
			return u.Login
		}
	}
	pw := make([]byte, 24) // nobody ever signs in with it
	if _, err := rand.Read(pw); err != nil {
		return ""
	}
	if _, _, err := s.createAccount(project, email, visitorCaps, hex.EncodeToString(pw)); err != nil {
		return ""
	}
	s.mu.Lock()
	delete(s.cache, project) // or their first write would not find the account
	s.mu.Unlock()
	s.audit(email, project, "visitor-create", "")
	return email
}
