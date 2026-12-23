package adminsrv

// The same reading and writing as the server's apps use, for one repository on this computer:
// the desktop app's "Base" views. Nothing listens on the network: the app hands requests to the
// handler directly. The person owns the file, so they may do everything in it, and what they
// write is recorded under the repository's default user.

import (
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/chris2fr/configmagic/internal/auth"
)

type localRepo struct{ file, login string }

func (l localRepo) Name() string { return "local" }

func (l localRepo) Identity(*http.Request) (*auth.Identity, error) {
	return &auth.Identity{Email: strings.ToLower(l.login), Source: "local"}, nil
}

// LocalUser is who writes in the repository on this computer: the first of names that is one
// of its users, else whoever administers it.
func LocalUser(file string, names ...string) (string, error) {
	r := &repoReader{dir: filepath.Dir(file), file: file}
	var users []User
	if err := r.rows("SELECT json_object('login',login,'caps',cap) AS j FROM user ORDER BY uid", &users); err != nil {
		return "", err
	}
	for _, n := range names {
		for _, u := range users {
			if n != "" && u.Login == n {
				return n, nil
			}
		}
	}
	for _, u := range users {
		if strings.ContainsAny(u.Caps, "as") {
			return u.Login, nil
		}
	}
	return "", errors.New("this project has no default user: set one with fossil user default")
}

// Local serves /api/repo/ for the repository file, as its user login. The project name in a
// request is not looked at.
func Local(file, login string) http.Handler {
	l := localRepo{file: file, login: login}
	s := New(Config{ReposDir: filepath.Dir(file), Auth: l})
	s.local = &l
	mux := http.NewServeMux()
	s.readRoutes(mux)
	s.ticketRoutes(mux)
	s.wikiRoutes(mux)
	s.forumRoutes(mux)
	s.wikiMoveRoutes(mux)
	return mux
}
