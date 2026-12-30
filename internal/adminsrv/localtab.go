package adminsrv

import (
	"html"
	"net/url"
	"strings"
)

// The "Local" tab of the Hub's front page: to have projects on one's own device one needs the
// app, so the tab gives the download for the system asking, the others, how to install, and,
// once that is done, the way to connect the app to this Hub.

const releaseFiles = "https://github.com/chris2fr/configmagic/releases/latest/download/"

// appFiles are the apps one downloads, under the name each system knows.
var appFiles = []struct{ system, label, file string }{
	{"windows", "Windows", "ConfigMagic-windows-amd64-setup.exe"},
	{"linux", "Linux", "ConfigMagic-linux-amd64.tar.gz"},
	{"android", "Android", "ConfigMagic-android.apk"},
}

// systemOf is the system a browser says it is on, "" where there is no app to hand it.
func systemOf(agent string) string {
	switch {
	case strings.Contains(agent, "Android"):
		return "android"
	case strings.Contains(agent, "Windows"):
		return "windows"
	case strings.Contains(agent, "Linux") || strings.Contains(agent, "X11"):
		return "linux"
	case strings.Contains(agent, "Macintosh"):
		return "mac"
	}
	return ""
}

func (s *Server) localTab(lang, agent string) string {
	words, t := homeWords[lang], appWords[lang]
	if words == nil || t == nil {
		words, t = homeWords["en"], appWords["en"]
	}
	site := lang
	if site != "fr" && site != "es" {
		site = "en"
	}
	page := "https://www.configmagic.com/" + site + "/download/"
	mine := systemOf(agent)
	var b strings.Builder
	var others []string
	for _, f := range appFiles {
		if f.system == mine {
			b.WriteString(`<p><a class="big" href="` + releaseFiles + f.file + `">⬇ ` + words["get"] + ` · ` + f.label + `</a></p>`)
			continue
		}
		others = append(others, `<a href="`+releaseFiles+f.file+`">`+f.label+`</a>`)
	}
	others = append(others, `<a href="`+page+`">`+t["download"]+`</a>`)
	b.WriteString(`<p>` + strings.Join(others, " · ") + `</p>`)
	b.WriteString(`<h3>` + t["install"] + `</h3><ul><li>` + t["windows"] + `</li><li>` + t["android"] + `</li><li>` + t["mac"] + `</li></ul>`)
	if s.appSignIn() != "" {
		b.WriteString(`<p>` + words["then"] + `</p><p><a class="big" href="configmagic://connect?server=` + html.EscapeString(url.QueryEscape(s.cfg.PublicURL)) + `">` + words["app"] + `</a></p>`)
	}
	return b.String()
}
