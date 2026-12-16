# configmagic-multilingual

A multilingual (French, English, Arabic) skin for Fossil projects, with a starter wiki index in each language. Added as received; not yet changed.

| File | Fossil setting |
|---|---|
| `header.txt` | `header` |
| `footer.txt` | `footer` |
| `css.txt` | `css` |
| `details.txt` | `details` (timeline options) |
| `wiki/<lang>/Index` | wiki pages `fr/Index`, `en/Index`, `ar/Index` |

Tested on a blank repository with Fossil 2.23: all three languages render, Arabic switches to right-to-left. The language comes from `?lang=` or a cookie, French by default.

Apply by hand with `fossil configuration` or the repository's *Admin → Skins* pages (paste each file), then create the wiki pages. Planned: a `configmagic skin apply` command and an admin-site button.

Known to fix: Login/Logout links point at Fossil's own `/login` (wrong behind single sign-on); the home link assumes `docs/<lang>/home.md` on trunk; the content wrapper is doubled; colours differ from ConfigMagic's; no dark mode; French is hard-coded as the default.
