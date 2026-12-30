package pagestyle

import (
	"html"
	"strings"
)

// The brand in the dark bar leads home. Where a page is further in, the bar is a trail instead,
// since "home" depends on where one is; and the light band under it says what the page is.

const trailCSS = `.cm-bar .cm-trail{display:flex;flex-wrap:wrap;align-items:center;gap:.5rem}.cm-trail a:not(.cm-brand){color:#fff;font-weight:600;text-decoration:none}.cm-trail a:hover{text-decoration:underline}.cm-head .cm-lede{flex-basis:100%;margin:0 0 .3rem;opacity:.9}`

// Crumb is one step of the trail after the brand.
type Crumb struct{ Label, To string }

// Trail puts the steps after the brand in the dark bar of a page made by Page or PageFor.
func Trail(page string, crumbs ...Crumb) string {
	start := strings.Index(page, `<a class="cm-brand"`)
	if start < 0 {
		return page
	}
	end := strings.Index(page[start:], "</a>")
	if end < 0 {
		return page
	}
	end += start + len("</a>")
	trail := `<span class="cm-trail">` + page[start:end]
	for i, c := range crumbs {
		current := ""
		if i == len(crumbs)-1 {
			current = ` aria-current="location"`
		}
		trail += `<span aria-hidden="true">›</span><a href="` + html.EscapeString(c.To) + `"` + current + `>` + html.EscapeString(c.Label) + `</a>`
	}
	return strings.Replace(page[:start]+trail+"</span>"+page[end:], "</style>", trailCSS+"</style>", 1)
}

// Heading replaces the title in the light band, with a line under it.
func Heading(page, title, lede string) string {
	start, end := band(page)
	if start < 0 {
		return page
	}
	head := `<header class="cm-head"><h1>` + html.EscapeString(title) + `</h1><p class="cm-lede">` + html.EscapeString(lede) + `</p></header>`
	return strings.Replace(page[:start]+head+page[end:], "</style>", trailCSS+"</style>", 1)
}

// InBand puts markup, such as a site's menu, in the light band under its title.
func InBand(page, markup string) string {
	_, end := band(page)
	if end < 0 {
		return page
	}
	at := end - len("</header>")
	return page[:at] + markup + page[at:]
}

// NoBand takes the light band off a page whose own text opens with its title.
func NoBand(page string) string {
	start, end := band(page)
	if start < 0 {
		return page
	}
	return page[:start] + page[end:]
}

// band is where the light band of a page begins and ends.
func band(page string) (int, int) {
	start := strings.Index(page, `<header class="cm-head">`)
	if start < 0 {
		return -1, -1
	}
	end := strings.Index(page[start:], "</header>")
	if end < 0 {
		return -1, -1
	}
	return start, start + end + len("</header>")
}
