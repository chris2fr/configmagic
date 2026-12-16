# configmagic-multilingual

A multilingual (French, English, Arabic) skin for Fossil projects, with a starter wiki index in each language. Built into the `configmagic` program.

| File | Fossil setting |
|---|---|
| `header.txt` | `header` |
| `footer.txt` | `footer` |
| `css.txt` | `css` |
| `details.txt` | `details` (timeline options) |
| `wiki/<lang>/Index` | wiki pages `fr/Index`, `en/Index`, `ar/Index` |

Apply it with `configmagic skin apply <project> --lang fr --wiki`, or from the administration site (Appearance). See docs/admin/skins.md.

Changes from the version received: sign-in aware logout link (`sso_logout`), home link falls back to `/home` when the project has no `docs/<lang>/home.md`, no doubled content wrapper, ConfigMagic colours, dark mode, phone layout, default language set at apply time.
