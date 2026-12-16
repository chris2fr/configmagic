# Skins

**English** · [Français](../fr/admin/skins.md)

A Fossil *skin* is the look of a project's web pages: header, footer, style. It is stored **inside each repository**, so every project needs it applied once. ConfigMagic ships one skin, `configmagic-multilingual`: French, English and Arabic (right-to-left), light and dark, phone-friendly, with a language switch (FR | EN | عربي) and a starter wiki index per language.

## Apply

On a computer with the project:

```bash
configmagic skin list
configmagic skin apply sviatlana --lang fr --wiki
```

On a server, on a repository file:

```bash
configmagic skin apply --repo /var/fossil/sviatlana.fossil --lang fr --sso-logout /logout --wiki
```

Or on the administration site: pick the project, **Appearance**, choose the language, **Apply the multilingual skin**. Start `serve-admin` with `--skin-sso-logout /logout` (the address that signs people out of the whole chain, see below) so the skin shows a working Logout link.

| Option | Meaning |
|---|---|
| `--lang fr\|en\|ar` | Default language (visitors can switch; the choice is remembered) |
| `--sso-logout URL` | Behind single sign-on, where people are signed out. Use `/logout` on the project host if your web server maps it to the full chain (proxy sign-out, then Keycloak logout). The proxy's own `/oauth2/sign_out` alone only clears its cookie, and the still-open Keycloak session signs the person straight back in. The skin then hides Fossil's own Login link. Must start with `/` or `https://` |
| `--wiki` | Also create `fr/Index`, `en/Index`, `ar/Index` when they do not exist. Existing pages are never changed |
| `--skin NAME`, `--dir FOLDER` | Another built-in skin, or a folder with `header.txt`, `footer.txt`, `css.txt`, `details.txt` |
| `--repo FILE` | A repository file instead of a project |

Applying again replaces the skin (header, footer, style) with the shipped one. Local edits made through Fossil's Admin → Skins pages are overwritten; keep your own variant with `--dir`.

## Content conventions

- Wiki pages in a language are named `fr/…`, `en/…`, `ar/…`; the wiki list shows the visitor's language and offers "show all languages".
- The Home menu entry opens `docs/<lang>/home.md` on trunk when the project has it, otherwise Fossil's home page.

Fossil's own screens (timeline, ticket forms) stay in English; only the skin's header, menu and footer are translated.
