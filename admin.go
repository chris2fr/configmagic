package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
)

// runServeAdmin starts the server-side administration site. It must listen on
// localhost behind the single sign-on proxy, which sets the e-mail header.
func runServeAdmin(args []string) {
	fs := flag.NewFlagSet("serve-admin", flag.ExitOnError)
	repos := fs.String("repos", "", "folder holding the .fossil files, subfolders included up to three levels (required)")
	emails := fs.String("emails-dir", "", "folder holding <project>.txt, the allowed e-mails")
	admins := fs.String("admins", "", "file with global administrators' e-mails, one per line")
	hostList := fs.String("host-list", "", "file for a sign-in gate that reads one list: the union of the lists of projects in subfolders and the administrators (rewritten on every change and at start)")
	requests := fs.String("requests-dir", "", "folder of access requests (JSON files left by the request page) that project administrators accept or refuse")
	audit := fs.String("audit", "", "file where every change is logged")
	logout := fs.String("skin-sso-logout", "", "sign-out address of the projects' sign-in proxy, used by applied skins")
	listen := fs.String("listen", "127.0.0.1:8099", "address; keep it on 127.0.0.1")
	header := fs.String("user-header", "X-Forwarded-Email", "header the proxy sets with the signed-in e-mail")
	_ = fs.Parse(args)
	if *repos == "" {
		die(fmt.Errorf("serve-admin: --repos is required"))
	}
	if st, err := os.Stat(*repos); err != nil || !st.IsDir() {
		die(fmt.Errorf("serve-admin: %s is not a folder", *repos))
	}
	s := adminsrv.New(adminsrv.Config{ReposDir: *repos, EmailsDir: *emails, AdminsFile: *admins, HostList: *hostList, RequestsDir: *requests, AuditFile: *audit, SkinSSOLogout: *logout, UserHeader: *header})
	if err := s.SyncHostList(); err != nil {
		fmt.Fprintln(os.Stderr, "serve-admin: could not write the host list:", err)
	}
	fmt.Println("configmagic admin on http://" + *listen)
	srv := &http.Server{Addr: *listen, Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	die(srv.ListenAndServe())
}
