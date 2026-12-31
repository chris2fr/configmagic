package adminsrv

// The Hub's own project, built in: /f/hub. The website (/www/) is made from its files, and its
// wiki, tickets, forum and chat are the Hub's (/wiki/, /tickets/, /forum/, /chat/). Hub Admins
// have Fossil's Setup of it (/hub/setup/). It is not one of the projects of the lists. A mark
// in the repository says the Hub made it: a project someone else had called "hub" is left alone.

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/pagestyle"
)

// HubProject is the name of the Hub's own project.
const HubProject = "hub"

const hubMark = "configmagic-hub-project"

// hubProject is the Hub's own project; "" when this server has none.
func (s *Server) hubProject() string {
	if !s.hubOwn {
		return ""
	}
	if _, err := s.repoFile(HubProject); err != nil {
		return ""
	}
	return HubProject
}

// ensureHubProject makes the project the first time, and gives the Hub Admins their rights.
func (s *Server) ensureHubProject() error {
	dir := s.cfg.ReposDir
	repo := filepath.Join(dir, HubProject+".fossil")
	writeMu.Lock()
	defer writeMu.Unlock()
	if _, err := os.Lstat(repo); errors.Is(err, os.ErrNotExist) {
		if err := s.makeHubProject(dir, repo); err != nil {
			return err
		}
		s.audit("hub", HubProject, "hub-project-made", "")
	} else {
		out, err := core.RunFossil(dir, "sql", "--readonly", "-R", repo, "SELECT count(*) FROM config WHERE name='"+hubMark+"'")
		if err != nil {
			return err
		}
		if strings.TrimSpace(out) != "1" {
			return errors.New("there is already a project called \"" + HubProject + "\" that the Hub did not make: rename it to give the Hub its own")
		}
	}
	s.hubOwn = true
	s.hubSkin(dir, repo)
	if err := s.hubAccounts(repo); err != nil {
		return err
	}
	return s.hubPublic()
}

// hubPublic keeps the Hub's project open to read, and listed with the public projects. Its
// fx_ tables, what people chose for themselves, are not carried by a clone.
func (s *Server) hubPublic() error {
	forget := func() {
		s.mu.Lock()
		delete(s.cache, HubProject)
		s.mu.Unlock()
	}
	forget()
	if s.published(HubProject) {
		return nil
	}
	if err := s.setVisibility(HubProject, Public); err != nil {
		return err
	}
	forget()
	s.audit("hub", HubProject, "visibility", Public)
	return nil
}

// hubSkin gives the Hub's project the skin this program carries, since the project is the
// Hub's to look after. A skin somebody changed by hand, or a newer one, is left alone.
func (s *Server) hubSkin(dir, repo string) {
	st, err := core.SkinStatus(dir, repo, s.skinOpts(HubProject, core.SkinOptions{}))
	if err != nil {
		s.failed(HubProject, "read the skin of the Hub’s project", err, "")
		return
	}
	if !st.Applied || st.Skin != core.DefaultSkin || st.UpToDate || st.Newer || st.Edited {
		return
	}
	lang := st.Lang
	if lang == "-" {
		lang = ""
	}
	if _, err := core.ApplySkin(dir, repo, s.skinOpts(HubProject, core.SkinOptions{Lang: lang, SSOLogout: s.cfg.SkinSSOLogout})); err != nil {
		s.failed(HubProject, "update the skin of the Hub’s project", err, "")
		return
	}
	s.audit("hub", HubProject, "skin-apply", lang)
}

func (s *Server) makeHubProject(dir, repo string) error {
	admin := "hub-admin"
	if a := s.globalAdmins(); len(a) > 0 && emailRe.MatchString(a[0]) {
		admin = a[0]
	}
	if _, err := core.RunFossil(dir, "new", "--admin-user", admin, repo); err != nil {
		return errors.New("fossil new failed")
	}
	if err := os.Chmod(repo, 0o660); err != nil {
		return err
	}
	// Its wiki, which lists the projects, is there to be read: by any signed-in account, since the
	// hub lets nobody else into these pages. The rest is for its Setup to open.
	for u, caps := range map[string]string{"nobody": "j", "anonymous": ""} {
		if _, err := core.RunFossil(dir, "user", "capabilities", u, caps, "-R", repo); err != nil {
			return err
		}
	}
	if _, err := core.RunFossil(dir, "sql", "-R", repo, "INSERT OR REPLACE INTO config(name,value,mtime) VALUES('"+hubMark+"','1',now())"); err != nil {
		return err
	}
	_, _ = core.RunFossil(dir, "fts-config", "enable", "check-in", "document", "ticket", "wiki", "technote", "forum", "-R", repo)
	address := ""
	if s.cfg.PublicURL != "" {
		address = s.cfg.PublicURL + FossilPrefix + "/" + HubProject
	}
	// no title here: DressProject would write the starter page of an ordinary project
	if err := core.DressProject("", repo, core.NewProject{Lang: "en", URL: address, User: admin,
		Skin: core.SkinOptions{Lang: core.SkinLang("en"), SSOLogout: s.cfg.SkinSSOLogout}}); err != nil {
		s.failed(HubProject, "name the Hub’s project and apply the skin", err, "")
	}
	if _, err := core.RunFossil(dir, "sql", "-R", repo, "INSERT OR REPLACE INTO config(name,value,mtime) VALUES('project-name','Configmagic Hub',now()),('project-description','The Hub’s own project',now()),('index-page','/wiki?name="+hubStartPage+"',now())"); err != nil {
		return err
	}
	if err := hubWelcomePage(dir, repo, admin); err != nil {
		s.failed(HubProject, "write the Hub’s welcome page", err, "")
	}
	if s.cfg.FileeditGlob != "" {
		if _, err := core.RunFossil(dir, "settings", "fileedit-glob", s.cfg.FileeditGlob, "-R", repo); err != nil {
			s.failed(HubProject, "set fileedit-glob", err, "")
		}
	}
	return nil
}

// hubStartPage is the wiki page the Hub's project opens on.
const hubStartPage = "Welcome"

const hubWelcome = `# Welcome

The projects you may open are listed above. Open one to read its wiki, tickets and forum.

**Français** : les projets que vous pouvez ouvrir sont listés ci-dessus.

**Español**: arriba están los proyectos que usted puede abrir.
`

func hubWelcomePage(dir, repo, user string) error {
	f, err := os.CreateTemp("", "configmagic-hub-*.md")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(hubWelcome)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	_, err = core.RunFossil(dir, "wiki", "create", hubStartPage, f.Name(), "-M", "text/x-markdown", "-R", repo, "--user", user)
	return err
}

// mayView says whether a signed-in person may look into a project's pages: its members, and,
// for the Hub's own project, anyone signed in. What they may do there is still Fossil's to say.
func (s *Server) mayView(email, project string) bool {
	return s.mayReach(email, project) || email != "" && project != "" && project == s.hubProject()
}

// What every signed-in account may do in the Hub's project: read its wiki and use its chat.
const hubVisitorCaps, hubVisitorOld = "jC", "j"

// hubCaps sets an account's rights in the Hub's project. The caller holds writeMu.
func (s *Server) hubCaps(login, caps string) bool {
	repo, err := s.repoFile(HubProject)
	if err != nil {
		return false
	}
	if _, err := core.RunFossil(s.cfg.ReposDir, "user", "capabilities", login, caps, "-R", repo); err != nil {
		return false
	}
	s.mu.Lock()
	delete(s.cache, HubProject)
	s.mu.Unlock()
	return true
}

// hubLogin is the name a signed-in person has in the Hub's project, so that Fossil knows them.
// The account made the first time may read the wiki and use the chat: Setup gives the others.
func (s *Server) hubLogin(email string) string {
	email = strings.ToLower(email)
	if !emailRe.MatchString(email) || len(email) > 254 || strings.HasPrefix(email, "-") {
		return ""
	}
	writeMu.Lock()
	defer writeMu.Unlock()
	us, err := s.users(HubProject)
	if err != nil {
		return ""
	}
	for _, u := range us {
		if strings.ToLower(u.Login) == email {
			// an account made before the chat was everyone's gets it now
			if u.Caps == hubVisitorOld && s.hubCaps(u.Login, hubVisitorCaps) {
				s.audit(email, HubProject, "visitor-chat", "")
			}
			return u.Login
		}
	}
	if _, _, err := s.createAccount(HubProject, email, hubVisitorCaps, randomPassword()); err != nil {
		return ""
	}
	s.mu.Lock()
	delete(s.cache, HubProject)
	s.mu.Unlock()
	s.audit(email, HubProject, "visitor-create", "")
	return email
}

// hubAccounts gives every Hub Admin an account with Setup, and takes Setup and Admin away from
// accounts whose person is no longer one. The caller holds writeMu.
func (s *Server) hubAccounts(repo string) error {
	admins := s.globalAdmins()
	if len(admins) == 0 {
		return nil
	}
	dir := s.cfg.ReposDir
	s.mu.Lock()
	delete(s.cache, HubProject)
	s.mu.Unlock()
	us, err := s.users(HubProject)
	if err != nil {
		return err
	}
	caps := map[string]string{}
	for _, u := range us {
		caps[strings.ToLower(u.Login)] = u.Caps
		if strings.ContainsAny(u.Caps, "as") && !slices.Contains(admins, strings.ToLower(u.Login)) && u.Login != "developer" && u.Login != "reader" {
			if _, err := core.RunFossil(dir, "user", "capabilities", u.Login, "", "-R", repo); err != nil {
				return err
			}
		}
	}
	for _, a := range admins {
		if !emailRe.MatchString(a) || caps[a] == "s" {
			continue
		}
		if _, have := caps[a]; !have {
			pw := make([]byte, 24) // people come in through the sign-in, not with this
			if _, err := rand.Read(pw); err != nil {
				return err
			}
			if _, err := core.RunFossil(dir, "user", "new", a, "Hub Admin", hex.EncodeToString(pw), "-R", repo); err != nil {
				return errors.New("could not make an administrator’s account")
			}
		}
		if _, err := core.RunFossil(dir, "user", "capabilities", a, "s", "-R", repo); err != nil {
			return err
		}
	}
	s.mu.Lock()
	delete(s.cache, HubProject)
	s.mu.Unlock()
	return nil
}

// hubAdminsChanged brings the accounts of the Hub's project up to date.
func (s *Server) hubAdminsChanged() {
	p := s.hubProject()
	if p == "" {
		return
	}
	repo, err := s.repoFile(p)
	if err == nil {
		err = s.hubAccounts(repo)
	}
	if err != nil {
		log.Printf("hub: the accounts of its project were not brought up to date: %v", err)
	}
}

// HubUI is where the Hub's own project shows Fossil's pages; it syncs at /f/hub like any other.
const HubUI = "/hub/fossil"

// hubUI lets every signed-in account into those pages, and anyone once the project is public.
// What each may do there is Fossil's to say; syncing at /f/hub stays with the members.
func (s *Server) hubUI(bin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := s.hubProject()
		if p == "" {
			http.NotFound(w, r)
			return
		}
		email, signed := s.identity(r)
		public := s.visibility(p) == Public
		switch {
		case signed:
			email = s.hubLogin(email)
		case public:
			email = ""
		default:
			if ch, ok := s.cfg.Auth.(auth.Challenger); ok && ch.Challenge(w, r) {
				return
			}
			http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
			return
		}
		s.serveFossilAt(w, r, bin, p, email, HubUI)
	})
}

// hubPages are the Hub's own wiki, tickets, forum, chat, downloads and files, at /hub/<view>: the app's views of
// its project under the Hub's menu. The value is Fossil's page, for a visitor who is not signed in.
var hubPages = map[string]string{"wiki": "/wcontent", "tickets": "/reportlist", "forum": "/forum", "chat": "/chat", "uv": "/uvlist", "files": "/dir", "history": "/timeline", "branches": "/brlist", "tags": "/taglist"}

// hubOwnPage serves /hub/<view>.
func (s *Server) hubOwnPage(view string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := s.hubProject()
		if p == "" {
			http.NotFound(w, r)
			return
		}
		email, signed := s.identity(r)
		if !signed {
			// the app needs to know who one is: a public project's pages are still to be read
			if s.visibility(p) == Public {
				forward(w, r, HubUI+hubPages[view])
				return
			}
			if ch, ok := s.cfg.Auth.(auth.Challenger); ok && ch.Challenge(w, r) {
				return
			}
			http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
			return
		}
		s.hubLogin(email) // so that what they write is under their name
		// the same frame as the Hub's other pages, around the app's view
		lang := pagestyle.LangFor(w, r)
		style, top := pagestyle.Frame(r, lang, map[string]string{"wiki": "Hub Wiki", "tickets": "Hub Tickets", "forum": "Hub Forum",
			"chat": "Hub Chat", "uv": "Hub Unversioned files", "files": "Hub Files", "history": "Hub History", "branches": "Hub Branches", "tags": "Hub Tags"}[view], pagestyle.Account{Email: email, SignIn: "/?signin=1"})
		bar := top + `<div id="cm-hubbar" translate="no">` + s.hubMenu("/hub/"+view, email, lang) + `</div>`
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		page := bytes.Replace(appIndex, []byte("</head>"), []byte(style+"</head>"), 1)
		_, _ = w.Write([]byte(pagestyle.ToFooter(string(bytes.Replace(page, []byte("<body>\n"), []byte("<body>\n"+bar+"\n"), 1)))))
	}
}

// hubShortcuts are short addresses of the Hub's own pages.
var hubShortcuts = map[string]string{"/wiki": "/hub/wiki", "/tickets": "/hub/tickets", "/forum": "/hub/forum", "/chat": "/hub/chat", "/hub/setup": HubUI + "/setup"}

func (s *Server) hubProjectRoutes(mux *http.ServeMux, bin string) {
	mux.Handle(HubUI+"/", s.hubUI(bin))
	mux.HandleFunc(HubUI, func(w http.ResponseWriter, r *http.Request) { forward(w, r, HubUI+"/") })
	for from, page := range hubShortcuts {
		h := func(w http.ResponseWriter, r *http.Request) {
			p := s.hubProject()
			if p == "" {
				http.NotFound(w, r)
				return
			}
			forward(w, r, page)
		}
		mux.HandleFunc(from, h)
		mux.HandleFunc(from+"/{$}", h)
	}
	for view := range hubPages {
		mux.HandleFunc("/hub/"+view, s.hubOwnPage(view))
		mux.HandleFunc("/hub/"+view+"/{$}", s.hubOwnPage(view))
	}
	install := func(w http.ResponseWriter, r *http.Request) { forward(w, r, "/hub/p/#install") }
	mux.HandleFunc("/install", install)
	mux.HandleFunc("/install/{$}", install)
}
