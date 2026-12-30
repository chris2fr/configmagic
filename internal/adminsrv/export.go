package adminsrv

// A ticket, a wiki page or a forum thread as a Markdown file: what was written and nothing
// else, no form and no button. Every app and the Fossil UI skin ask for the same file.

import (
	"fmt"
	"mime"
	"net/http"
	"sort"
	"strings"
)

// exportWords are the headings of an exported ticket: status, type, importance, urgency,
// category, resolution, changed, description, remarks, attachments.
var exportWords = map[string][10]string{
	"en": {"Status", "Type", "Importance", "Urgency", "Category", "Resolution", "Changed", "Description", "Remarks", "Attachments"},
	"fr": {"État", "Type", "Importance", "Urgence", "Catégorie", "Résolution", "Modifié le", "Description", "Remarques", "Pièces jointes"},
	"es": {"Estado", "Tipo", "Importancia", "Urgencia", "Categoría", "Resolución", "Modificado", "Descripción", "Observaciones", "Adjuntos"},
	"ru": {"Состояние", "Тип", "Важность", "Срочность", "Категория", "Решение", "Изменено", "Описание", "Замечания", "Вложения"},
	"ar": {"الحالة", "النوع", "الأهمية", "الاستعجال", "الفئة", "الحل", "آخر تعديل", "الوصف", "ملاحظات", "المرفقات"},
}

// exportable are the reads that can be had as Markdown.
var exportable = map[string]bool{"ticket": true, "page": true, "thread": true}

// markdownOf turns the answer to a read into a file's name and text.
func markdownOf(what, id, lang string, out any) (name, text string) {
	m, _ := out.(map[string]any)
	str := func(m map[string]any, k string) string {
		s, _ := m[k].(string)
		return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	}
	var b strings.Builder
	block := func(s string) {
		if s != "" {
			b.WriteString("\n" + s + "\n")
		}
	}
	short := id
	if len(short) > 10 {
		short = short[:10]
	}
	switch what {
	case "page":
		title := str(m, "name")
		b.WriteString("# " + title + "\n")
		block(str(m, "text"))
		name = title
	case "thread":
		title := str(m, "title")
		b.WriteString("# " + title + "\n")
		posts, _ := m["posts"].([]map[string]any)
		for _, p := range posts {
			// what was deleted or still waits for approval is not part of the record
			if p["deleted"] == true || p["waiting"] == true {
				continue
			}
			b.WriteString("\n## " + signed(str(p, "user"), p["date"]) + "\n")
			block(str(p, "text"))
		}
		name = title
	case "ticket":
		w, ok := exportWords[lang]
		if !ok {
			w = exportWords["en"]
		}
		k, _ := m["ticket"].(map[string]any)
		title := str(k, "title")
		if title == "" {
			title = short
		}
		b.WriteString("# " + title + "\n\n- ID: " + short + "\n")
		for i, c := range []string{"status", "type", "severity", "priority", "subsystem", "resolution", "date"} {
			if v := str(k, c); v != "" {
				b.WriteString("- " + w[i] + ": " + v + "\n")
			}
		}
		if c := str(k, "comment"); c != "" {
			b.WriteString("\n## " + w[7] + "\n")
			block(c)
		}
		if remarks, _ := m["remarks"].([]map[string]any); len(remarks) > 0 {
			b.WriteString("\n## " + w[8] + "\n")
			for _, r := range remarks {
				b.WriteString("\n### " + signed(str(r, "user"), r["date"]) + "\n")
				block(str(r, "text"))
			}
		}
		if files, _ := m["files"].([]ticketFile); len(files) > 0 {
			names := []string{}
			for _, f := range files {
				names = append(names, "- "+f.Name)
			}
			sort.Strings(names)
			b.WriteString("\n## " + w[9] + "\n\n" + strings.Join(names, "\n") + "\n")
		}
		name = title
	}
	return exportName(name, short), b.String()
}

// signed heads a post or a remark: who, when known, and when.
func signed(user string, date any) string {
	if user == "" {
		return fmt.Sprintf("%v UTC", date)
	}
	return fmt.Sprintf("%s · %v UTC", user, date)
}

// exportName makes a title into the name of a file, on any system.
func exportName(title, fallback string) string {
	clean := strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '-'
		}
		return r
	}, title)
	if runes := []rune(clean); len(runes) > 80 {
		clean = string(runes[:80])
	}
	if clean = strings.Trim(clean, " .-"); clean == "" {
		clean = fallback
	}
	if clean == "" {
		clean = "export"
	}
	return clean + ".md"
}

// sendMarkdown is the file itself, to be saved: what the Fossil UI's link asks for.
func sendMarkdown(w http.ResponseWriter, name, text string) {
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write([]byte(text))
}
