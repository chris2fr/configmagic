package core

import (
	"os"
	"path/filepath"
	"strings"
)

// The first page of a new project: a wiki page named "index", in the language it was made in.

// StartPage is the name of that page.
const StartPage = "index"

var startPages = map[string]string{
	"en": `# {{TITLE}}

{{DESCRIPTION}}

## Where to start

- **Write it down once:** servers, settings, who does what. One wiki page per subject.
- **Never write a secret here.** Note where it is kept (which vault, who holds it).
- **Changes are remembered:** the history shows who changed what, and you can go back.
- **To do, incidents, changes:** open a ticket. **Questions and decisions:** use the forum.
`,
	"fr": `# {{TITLE}}

{{DESCRIPTION}}

## Par où commencer

- **Écrivez-le une fois :** serveurs, réglages, qui fait quoi. Une page de wiki par sujet.
- **N’écrivez jamais un secret ici.** Notez où il est conservé (quel coffre, qui le détient).
- **Les changements sont conservés :** l’historique dit qui a changé quoi, et l’on peut revenir en arrière.
- **À faire, incidents, changements :** ouvrez un ticket. **Questions et décisions :** utilisez le forum.
`,
	"ru": `# {{TITLE}}

{{DESCRIPTION}}

## С чего начать

- **Запишите один раз:** серверы, настройки, кто за что отвечает. Одна вики-страница на тему.
- **Никогда не записывайте здесь секреты.** Укажите, где они хранятся (какое хранилище, у кого).
- **Изменения сохраняются:** история показывает, кто что изменил, и всё можно вернуть.
- **Задачи, инциденты, изменения:** заведите тикет. **Вопросы и решения:** пишите на форуме.
`,
	"ar": `# {{TITLE}}

{{DESCRIPTION}}

## من أين تبدأ

- **اكتب الأمر مرة واحدة:** الخوادم والإعدادات ومن يفعل ماذا. صفحة ويكي لكل موضوع.
- **لا تكتب أي سرّ هنا أبدًا.** دوّن أين يُحفظ (في أي خزنة، ومن يملكه).
- **التغييرات محفوظة:** يبيّن السجل من غيّر ماذا، ويمكنك الرجوع.
- **المهام والحوادث والتغييرات:** افتح تذكرة. **الأسئلة والقرارات:** استخدم المنتدى.
`,
}

// startPage writes the page and makes it what the project opens on, unless the project already
// has such a page, or one chosen to open on. It is written last, so that it is the newest entry.
func startPage(run func(args ...string) (string, error), title, description, lang, user string) error {
	list, err := run("wiki", "list")
	if err != nil {
		return err
	}
	for _, l := range strings.Split(list, "\n") {
		if strings.EqualFold(strings.TrimSpace(l), StartPage) {
			return nil
		}
	}
	text, ok := startPages[lang]
	if !ok {
		text = startPages["en"]
	}
	// one pass: what the person typed is not filled in again
	text = strings.NewReplacer("{{TITLE}}", title, "{{DESCRIPTION}}", description).Replace(text)
	text = strings.Replace(text, "\n\n\n\n", "\n\n", 1) // no description
	tmp, err := os.MkdirTemp("", "configmagic-start-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	file := filepath.Join(tmp, "index.md")
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		return err
	}
	args := []string{"wiki", "create", StartPage, file, "-M", "text/x-markdown"}
	if user != "" {
		args = append(args, "--user", user)
	}
	if _, err := run(args...); err != nil {
		return err
	}
	_, err = run("sql", "INSERT OR IGNORE INTO config(name,value,mtime) VALUES('index-page','/wiki?name="+StartPage+"',strftime('%s','now'));")
	return err
}
