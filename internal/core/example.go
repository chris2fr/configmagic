package core

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// A worked example of configuration management ("configmagic example"): an invented small
// organisation with its records, accesses, tickets and a little history. Everything in it is
// made up, addresses are those reserved for documentation, and there is no secret. Dates are
// counted from the day it is created, so that the inventory has something past and something soon.

// exampleRecord is one thing: the answers are in the order of AddFields, the same in every
// language. "{+30}" is the date in 30 days, "{-10}" ten days ago.
type exampleRecord struct {
	kind   string
	en, fr string // name, then the answers, separated by "|"
}

var exampleInventory = []exampleRecord{
	{"computer",
		"Reception laptop|Laptop|Alex, reception|Front desk|Lenovo ThinkPad T14|SN-000001 (invented)|Ubuntu 24.04|Sam|Own account|Team vault, folder Office|Home folder, every night|{-700}|{+30}|{-20}",
		"Portable de l’accueil|Portable|Alex, accueil|Accueil|Lenovo ThinkPad T14|SN-000001 (inventé)|Ubuntu 24.04|Sam|Compte personnel|Coffre d’équipe, dossier Bureau|Dossier personnel, chaque nuit|{-700}|{+30}|{-20}"},
	{"computer",
		"Accounting PC|Desktop|Kim, accounts|Office 2|Dell OptiPlex|SN-000002 (invented)|Windows 11|Sam|Own account; ask Sam|Team vault, folder Office|Documents, to the file server|{-1500}|{-60}|{-90}",
		"PC de la comptabilité|Poste fixe|Kim, comptabilité|Bureau 2|Dell OptiPlex|SN-000002 (inventé)|Windows 11|Sam|Compte personnel ; demander à Sam|Coffre d’équipe, dossier Bureau|Documents, sur le serveur de fichiers|{-1500}|{-60}|{-90}"},
	{"equipment",
		"Office router|Router and Wi-Fi|Technical cupboard|MikroTik hAP|SN-000003 (invented)|192.0.2.1|Sam|Team vault, item router|{-400}|{+330}|{-20}",
		"Routeur du bureau|Routeur et Wi-Fi|Local technique|MikroTik hAP|SN-000003 (inventé)|192.0.2.1|Sam|Coffre d’équipe, entrée routeur|{-400}|{+330}|{-20}"},
	{"subscription",
		"Domain example.org|The website and e-mail address|Example Registrar|Everyone|15 € a year|Company card|The organisation|Team vault, item registrar|Sam|{+21}|Do not renew, at the registrar",
		"Domaine example.org|L’adresse du site et des e-mails|Registrar d’exemple|Tout le monde|15 € par an|Carte de la structure|L’organisation|Coffre d’équipe, entrée registrar|Sam|{+21}|Ne pas renouveler, chez le registrar"},
	{"vault",
		"Team vault|A shared password manager|On the office server, and each phone|The passwords of this organisation|Sam, Kim|Sam|The sealed envelope in the safe, held by the director|{-45}",
		"Coffre d’équipe|Un gestionnaire de mots de passe partagé|Sur le serveur du bureau et les téléphones|Les mots de passe de l’organisation|Sam, Kim|Sam|L’enveloppe scellée au coffre, chez la direction|{-45}"},
	{"server",
		"web1|Web server|The public website|Data centre (invented)|Sam|SSH with your own key; ask Sam|Team vault, folder Production|Every night, to files1; restore tried {-40}|{+75}|{-12}",
		"web1|Serveur web|Le site public|Centre de données (inventé)|Sam|SSH avec sa propre clé ; demander à Sam|Coffre d’équipe, dossier Production|Chaque nuit, vers files1 ; restauration essayée le {-40}|{+75}|{-12}"},
	{"server",
		"files1|File server|Shared documents and backups|Technical cupboard|Sam|From the office network only|Team vault, folder Production|Every week, a disk taken home|{+200}|{-12}",
		"files1|Serveur de fichiers|Documents partagés et sauvegardes|Local technique|Sam|Depuis le réseau du bureau seulement|Coffre d’équipe, dossier Production|Chaque semaine, un disque emporté|{+200}|{-12}"},
	{"service",
		"Public website|Telling the public who we are|Visitors|https://www.example.org/|web1|Sam|config/web1/nginx.conf|Team vault, item website|With web1|{+75}|{-12}",
		"Site public|Présenter l’organisation au public|Les visiteurs|https://www.example.org/|web1|Sam|config/web1/nginx.conf|Coffre d’équipe, entrée site|Avec web1|{+75}|{-12}"},
	{"environment",
		"Production|In use|The real site and data|https://www.example.org/|web1, files1|2.3|Real data|From config/ and last night’s backup|Team vault, folder Production|Sam",
		"Production|En service|Le vrai site et les vraies données|https://www.example.org/|web1, files1|2.3|Données réelles|Depuis config/ et la sauvegarde de la nuit|Coffre d’équipe, dossier Production|Sam"},
	{"environment",
		"Test|In use|Trying changes first|https://test.example.org/|A copy of web1|2.4|Invented data only|Copy web1, then load the invented data|Team vault, folder Test|Sam",
		"Recette|En service|Essayer les changements avant|https://test.example.org/|Une copie de web1|2.4|Données inventées seulement|Copier web1, puis charger les données inventées|Coffre d’équipe, dossier Recette|Sam"},
	{"component",
		"Website|Shows pages and takes contact requests|web1; the domain example.org|Visitors|Messages sent by the form|config/web1/|web1|Sam",
		"Site web|Affiche les pages et reçoit les demandes de contact|web1 ; le domaine example.org|Les visiteurs|Les messages du formulaire|config/web1/|web1|Sam"},
	{"incident",
		"Website down|Closed|High|{-35}|The public website|Visitors|Restarted the web server; the disk was full|{-35}|Disk fills up with logs",
		"Site inaccessible|Clos|Haute|{-35}|Le site public|Les visiteurs|Serveur web redémarré ; le disque était plein|{-35}|Les journaux remplissent le disque"},
	{"problem",
		"Disk fills up with logs|Open|Website down|The web logs are never removed|Delete old logs by hand every month|Keep two weeks of logs|Sam",
		"Les journaux remplissent le disque|Ouvert|Site inaccessible|Les journaux du web ne sont jamais supprimés|Supprimer à la main chaque mois|Garder deux semaines de journaux|Sam"},
	{"change",
		"Keep two weeks of logs|Done|Sam|web1|Disk fills up with logs|Low: only old logs are removed|Restore the previous setting|Kim|{-28}|Checked a week later: the disk stays at 40 %",
		"Garder deux semaines de journaux|Fait|Sam|web1|Les journaux remplissent le disque|Faible : seuls les anciens journaux partent|Remettre le réglage précédent|Kim|{-28}|Vérifié une semaine après : disque stable à 40 %"},
	{"change",
		"New version of the website|Agreed|The director|web1, the website|A clearer contact page|Medium: the form changes|Put version 2.3 back|The director|{+9}|…",
		"Nouvelle version du site|Accepté|La direction|web1, le site|Une page de contact plus claire|Moyen : le formulaire change|Remettre la version 2.3|La direction|{+9}|…"},
	{"campaign",
		"Contact page tests|In progress|The new contact page|2.4|Test|Kim, Alex|{+4}|…|…|…",
		"Essais de la page de contact|En cours|La nouvelle page de contact|2.4|Recette|Kim, Alex|{+4}|…|…|…"},
	{"release",
		"Website 2.4|Planned|2.4|New version of the website|Production|Contact page tests|Sam|{+9}|Put version 2.3 back from config/",
		"Site 2.4|Planifiée|2.4|Nouvelle version du site|Production|Essais de la page de contact|Sam|{+9}|Remettre la version 2.3 depuis config/"},
	{"order",
		"Website refresh 2027|Approved|Example Association|A clearer contact page and its hosting for a year|New version of the website|1 200 €|{-50}|The director|{-42}|Signed offer, documents folder of the office|{+9}|…|…",
		"Refonte du site 2027|Acceptée|Association Exemple|Une page de contact plus claire et un an d’hébergement|Nouvelle version du site|1 200 €|{-50}|La direction|{-42}|Offre signée, dossier documents du bureau|{+9}|…|…"},
	{"order",
		"Two new laptops|Proposed|Example Association|Two laptops, set up and handed over|…|1 900 €|{-5}|…|…|…|…|…|…",
		"Deux nouveaux portables|Proposée|Association Exemple|Deux portables préparés et remis|…|1 900 €|{-5}|…|…|…|…|…|…"},
}

type exampleText struct {
	accesses []string    // name|answers
	tickets  [][4]string // type, status, title, comment
	config   string
	later    string // the message of the second commit
}

var exampleTexts = map[string]exampleText{
	"en": {
		accesses: []string{"web1|SSH with your own key|Team vault, folder Production|Sam", "Registrar|The registrar’s website|Team vault, item registrar|Sam, the director"},
		tickets: [][4]string{
			{"Incident", "Closed", "The website does not answer", "See the record incidents/website-down.md."},
			{"Question", "Open", "Who can receive the new contact requests?", "To decide before the release."},
			{"Change", "Open", "Prepare the two new laptops", "Once the order is approved."},
		},
		config: "# invented example: the web server of example.org\nserver {\n    listen 80;\n    server_name www.example.org;\n    root /srv/www;\n}\n",
		later:  "Website: copy of the web server's configuration",
	},
	"fr": {
		accesses: []string{"web1|SSH avec sa propre clé|Coffre d’équipe, dossier Production|Sam", "Registrar|Le site du registrar|Coffre d’équipe, entrée registrar|Sam, la direction"},
		tickets: [][4]string{
			{"Incident", "Closed", "Le site ne répond pas", "Voir la fiche incidents/site-inaccessible.md."},
			{"Question", "Open", "Qui reçoit les nouvelles demandes de contact ?", "À décider avant la mise en production."},
			{"Changement", "Open", "Préparer les deux nouveaux portables", "Une fois la commande acceptée."},
		},
		config: "# exemple inventé : le serveur web d'example.org\nserver {\n    listen 80;\n    server_name www.example.org;\n    root /srv/www;\n}\n",
		later:  "Site : copie de la configuration du serveur web",
	},
}

// exampleDates replaces "{+30}" and the like by the date that far from now.
func exampleDates(s string, now time.Time) string {
	for {
		i := strings.IndexByte(s, '{')
		j := strings.IndexByte(s, '}')
		if i < 0 || j < i {
			return s
		}
		n, _ := strconv.Atoi(s[i+1 : j])
		s = s[:i] + now.AddDate(0, 0, n).Format("2006-01-02") + s[j+1:]
	}
}

// Example makes the project name, filled with the worked example, in English or French.
func Example(name, dir, lang string, now time.Time) (string, error) {
	text, ok := exampleTexts[lang]
	if !ok {
		return "", errors.New("the example exists in English and French only")
	}
	dir, err := InitFrom(name, dir, "operations", lang)
	if err != nil {
		return "", err
	}
	for _, r := range exampleInventory {
		line := r.en
		if lang == "fr" {
			line = r.fr
		}
		v := strings.Split(exampleDates(line, now), "|")
		for i := range v {
			if v[i] == "…" {
				v[i] = ""
			}
		}
		if _, err := AddEntry(dir, r.kind, lang, v[0], v[1:]); err != nil {
			return "", err
		}
	}
	for _, a := range text.accesses {
		v := strings.Split(a, "|")
		if _, err := AddEntry(dir, "access", lang, v[0], v[1:]); err != nil {
			return "", err
		}
	}
	// the templates' empty forms give way to the records
	for _, k := range AddKinds {
		if s, ok := section(lang, "file", k); ok && k != "access" {
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(s.title))); err == nil {
				if _, err := RunFossil(dir, "rm", "--hard", s.title); err != nil {
					return "", err
				}
			}
		}
	}
	msg := "Example: the inventory and the first records"
	if lang == "fr" {
		msg = "Exemple : l’inventaire et les premières fiches"
	}
	if _, err := Snapshot(dir, msg); err != nil {
		return "", err
	}
	conf := filepath.Join(dir, "config", "web1")
	if err := os.MkdirAll(conf, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(conf, "nginx.conf"), []byte(text.config), 0o644); err != nil {
		return "", err
	}
	if _, err := Snapshot(dir, text.later); err != nil {
		return "", err
	}
	for _, t := range text.tickets {
		if _, err := RunFossil(dir, "ticket", "add", "type", t[0], "status", t[1], "title", t[2], "comment", t[3]); err != nil {
			return "", err
		}
	}
	return dir, nil
}
