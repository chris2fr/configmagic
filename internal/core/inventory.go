package core

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// What is there and what is coming (design/templates.md, step 3): the files "Add…" writes,
// and any written by hand the same way, read back. The files remain the truth: nothing is
// stored, and only "- Name: value" lines are read, in the three languages.

// Item is one thing of the inventory.
type Item struct {
	Kind        string      `json:"kind"`
	Name        string      `json:"name"`
	Path        string      `json:"path"`
	Status      string      `json:"status"`
	Responsible string      `json:"responsible"`
	Due         string      `json:"due"`      // the earliest renewal or end of warranty, YYYY-MM-DD
	DueLabel    string      `json:"dueLabel"` // the line it comes from
	Days        int         `json:"days"`     // until Due; negative once it has passed
	NoOne       bool        `json:"noOne"`    // it has a line for who is responsible, left empty
	BadDate     string      `json:"badDate"`  // a date to renew by that could not be read
	Fields      [][2]string `json:"fields"`
}

var (
	dueLabels    = []string{"Renew before", "Warranty until", "Planned for", "À renouveler avant", "Garantie jusqu’au", "Prévu le", "Продлить до", "Гарантия до", "Запланировано на"}
	statusLabels = []string{"Status", "État", "Статус"}
	// a record in one of these states is over: its dates are no longer to come
	overWords  = []string{"done", "closed", "cancelled", "rejected", "fait", "terminé", "clos", "annulé", "refusé", "сделано", "готово", "закрыт", "отмен", "отклон"}
	respLabels = []string{"Responsible", "Responsable", "Ответственный"}
	itemLineRe = regexp.MustCompile(`^- ([^:\n]+?) ?:\s*(.*)$`)
)

// readDate takes 2027-03-31 and 31.03.2027; 31/03/2027 only under a French or Russian line,
// since 03/04 is not the same day for everyone.
func readDate(label, v string) (time.Time, bool) {
	word, _, _ := strings.Cut(strings.TrimSpace(v), " ")
	word = strings.TrimRight(word, ",;.")
	layouts := []string{"2006-01-02", "02.01.2006"}
	if label != "Renew before" && label != "Warranty until" && label != "Planned for" {
		layouts = append(layouts, "02/01/2006")
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, word); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func readItem(kind, path, text string, today time.Time) Item {
	it := Item{Kind: kind, Path: path, Name: strings.TrimSuffix(filepath.Base(path), ".md"), Fields: [][2]string{}}
	titled, resp := false, false
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if t, ok := strings.CutPrefix(l, "# "); ok && !titled {
			it.Name, titled = strings.TrimSpace(t), true
			continue
		}
		m := itemLineRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		label, v := strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
		if v == "…" {
			v = ""
		}
		it.Fields = append(it.Fields, [2]string{label, v})
		if slices.Contains(statusLabels, label) {
			it.Status = v
		}
		if slices.Contains(respLabels, label) {
			resp = true
			if v != "" {
				it.Responsible = v
			}
		}
		if v == "" || !slices.Contains(dueLabels, label) {
			continue
		}
		d, ok := readDate(label, v)
		if !ok {
			it.BadDate = v
			continue
		}
		if s := d.Format("2006-01-02"); it.Due == "" || s < it.Due {
			it.Due, it.DueLabel, it.Days = s, label, int(d.Sub(today).Hours()/24)
		}
	}
	it.NoOne = resp && it.Responsible == ""
	word := strings.ToLower(it.Status)
	for _, o := range overWords {
		if strings.HasPrefix(word, o) {
			it.Due, it.DueLabel, it.Days, it.NoOne = "", "", 0, false
			break
		}
	}
	return it
}

// Inventory lists what the project in dir has, what comes first first.
func Inventory(dir string, now time.Time) ([]Item, error) {
	if _, err := os.Stat(dir); err != nil {
		return nil, err
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	out, seen := []Item{}, map[string]bool{}
	// an example in any language: two languages may share a folder ("incidents")
	examples := map[string]bool{}
	for _, lang := range []string{"en", "fr", "ru"} {
		for _, kind := range AddKinds {
			if s, ok := section(lang, "file", kind); ok {
				examples[filepath.Base(filepath.FromSlash(s.title))] = true
			}
		}
	}
	for _, kind := range AddKinds {
		if kind == "access" {
			continue
		}
		for _, lang := range []string{"en", "fr", "ru"} {
			s, ok := section(lang, "file", kind)
			if !ok {
				continue
			}
			folder := filepath.Dir(filepath.FromSlash(s.title))
			// a folder that is a link could lead out of the project
			if st, err := os.Lstat(filepath.Join(dir, folder)); err != nil || !st.IsDir() {
				continue
			}
			entries, err := os.ReadDir(filepath.Join(dir, folder))
			if err != nil {
				return nil, err
			}
			for _, e := range entries {
				rel := filepath.ToSlash(filepath.Join(folder, e.Name()))
				if seen[rel] || !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), ".md") || examples[e.Name()] || strings.EqualFold(e.Name(), "README.md") {
					continue
				}
				seen[rel] = true
				f, err := os.Open(filepath.Join(dir, folder, e.Name()))
				if err != nil {
					return nil, err
				}
				b, err := io.ReadAll(io.LimitReader(f, 1<<16))
				f.Close()
				if err != nil {
					return nil, err
				}
				out = append(out, readItem(kind, rel, string(b), today))
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if (a.Due == "") != (b.Due == "") {
			return a.Due != ""
		}
		if a.Due != b.Due {
			return a.Due < b.Due
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	return out, nil
}

// EditEntry changes the answers of one record of the inventory. The values are in the order of
// its lines; an empty one stays to be filled in.
func EditEntry(dir, path string, values []string) error {
	items, err := Inventory(dir, time.Now())
	if err != nil {
		return err
	}
	// only a file the inventory itself lists: never a path as a person wrote it
	i := slices.IndexFunc(items, func(it Item) bool { return it.Path == path })
	if i < 0 {
		return errors.New("unknown record")
	}
	fields := items[i].Fields
	if len(values) != len(fields) {
		return errors.New("the record changed meanwhile: open it again")
	}
	all := ""
	for n := range values {
		values[n] = strings.Join(strings.Fields(values[n]), " ")
		if len([]rune(values[n])) > 300 && values[n] != fields[n][1] {
			return errors.New("each answer is 300 characters at most")
		}
		if values[n] != fields[n][1] {
			all += fields[n][0] + ": " + values[n] + "\n"
		}
	}
	if len(ScanText("entry", all)) > 0 {
		return errors.New("this looks like a password or key: write where it is kept, not the secret itself")
	}
	full := filepath.Join(dir, filepath.FromSlash(items[i].Path))
	b, err := os.ReadFile(full)
	if err != nil {
		return err
	}
	lines, n := strings.Split(string(b), "\n"), 0
	for k, l := range lines {
		text := strings.TrimSuffix(l, "\r")
		m := itemLineRe.FindStringSubmatchIndex(text)
		if m == nil || n >= len(values) {
			continue
		}
		// an answer left as it was keeps its line to the letter
		if v := values[n]; v != fields[n][1] {
			if v == "" {
				v = "…"
			}
			colon := m[3] + strings.Index(text[m[3]:], ":") + 1
			lines[k] = text[:colon] + " " + v + l[len(text):]
		}
		n++
	}
	return os.WriteFile(full, []byte(strings.Join(lines, "\n")), 0o644)
}

// InventoryCSV is the inventory for a spreadsheet: one column for each kind of line.
func InventoryCSV(items []Item) string {
	labels, at := []string{}, map[string]int{}
	for _, it := range items {
		for _, f := range it.Fields {
			if _, ok := at[f[0]]; !ok {
				at[f[0]] = len(labels)
				labels = append(labels, f[0])
			}
		}
	}
	// a spreadsheet runs a cell that begins like a formula
	cell := func(s string) string {
		if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
			return "'" + s
		}
		return s
	}
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	head := []string{"kind", "name", "file", "next date", "days left"} // the status is one of the lines
	for _, l := range labels {
		head = append(head, cell(l))
	}
	_ = w.Write(head)
	for _, it := range items {
		days := ""
		if it.Due != "" {
			days = strconv.Itoa(it.Days)
		}
		row := []string{it.Kind, cell(it.Name), cell(it.Path), it.Due, days}
		values := make([]string, len(labels))
		for _, f := range it.Fields {
			values[at[f[0]]] = cell(f[1])
		}
		_ = w.Write(append(row, values...))
	}
	w.Flush()
	return b.String()
}
