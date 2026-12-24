# Skins

A Fossil *skin* is the look of a project's web pages: header, footer, style. It is stored **inside each repository**, so every project needs it applied once. ConfigMagic ships one skin, `configmagic-multilingual`: French, English and Arabic (right-to-left), light and dark, phone-friendly, with a language switch (FR | EN | عربي) and a starter wiki index per language.

![Preview writes nothing; apply keeps the previous skin as a backup; restore swaps back](../img/diagram-skin.svg)

## Apply

On a computer with the project:

```bash
configmagic skin list
configmagic skin apply sviatlana --lang fr --wiki
```

Inside a project's folder you can leave the name out: `configmagic skin apply --lang fr` (and `skin status`, `skin restore`) works on the project that folder belongs to. Outside any project, with no name and no `--repo`, it says so and stops.

In the desktop app and in `configmagic gui`, open a project and use **Local → Local Admin → Skin** (the repository file on this computer) or **Remote → Remote Admin → Skin** (the project on the server, for its administrators): the status line, language, starter wiki pages, home page, **Preview**, **Apply skin** and **Restore previous skin**, the same as the commands.

On a server, on a repository file:

```bash
configmagic skin apply --repo /var/fossil/sviatlana.fossil --lang fr --sso-logout /logout --wiki
```

Or on the administration site: pick the project, **Appearance**, choose the language, **Apply the multilingual skin**. The **Home page** field is `--index-page` (it suggests the starter wiki home, `/doc/trunk/README.md` and `/home`; leave it empty to leave the project's root address unchanged), and the status line shows where `/` goes. Start `serve-admin` with `--skin-sso-logout /logout` (the address that signs people out of the whole chain, see below) so the skin shows a working Logout link.

| Option | Meaning |
|---|---|
| `--lang fr\|en\|ar` | Default language (visitors can switch; the choice is remembered) |
| `--sso-logout URL` | Behind single sign-on, where people are signed out. Use `/logout` on the project host if your web server maps it to the full chain (proxy sign-out, then Keycloak logout). The proxy's own `/oauth2/sign_out` alone only clears its cookie, and the still-open Keycloak session signs the person straight back in. The skin then hides Fossil's own Login link. Must start with `/` or `https://` |
| `--wiki` | Also create `fr/Index`, `en/Index`, `ar/Index` when they do not exist. Existing pages are never changed |
| `--index-page PATH` | Also set what the project's root address `/` shows, for example `/wiki?name=en/Index` (the starter wiki's home) or `/doc/trunk/README.md`. A path on the project, starting with a single `/`. This is Fossil's `index-page` value, which is a row in the repository's config table, not a `fossil settings` name (Admin → Configuration → Home page sets the same row). Without the option it is left alone. `skin restore` puts back the previous value, or removes it, only if this apply set it |
| `--skin NAME`, `--dir FOLDER` | Another built-in skin, or a folder with `header.txt`, `footer.txt`, `css.txt`, `details.txt` |
| `--repo FILE` | A repository file instead of a project |

Applying again replaces the skin (header, footer, style) with the shipped one. Local edits made through Fossil's Admin → Skins pages are overwritten; keep your own variant with `--dir`.

## Keeping track: status, preview, backup

A skin lives inside each project, in the project's Fossil settings, so ConfigMagic keeps a small record there.

```
configmagic skin status <project>              # what is applied, and is it current
configmagic skin apply <project> --dry-run     # what would change; nothing is written
configmagic skin restore <project>             # put back the skin that was there before
```

- **Stamp.** Every `skin apply` records the skin's name, its version (the `VERSION` file in the skin folder; `custom` for a folder you give with `--dir`), a fingerprint of its files and the language. `skin status` compares that with the skin inside your ConfigMagic program, so after you upgrade ConfigMagic you can see which projects are *update available*. The administration site shows the same line in **Appearance**.
- **Edited by hand.** If someone changed the skin in Fossil's own editor after it was applied, `skin status` says so (the administration site too), because applying again replaces those edits.
- **Backup.** Before it changes anything, `skin apply` keeps the skin that was in place as Fossil's own `fossil configuration export skin` writes it (so not only header, footer, CSS and details but also JavaScript, logo, background and icon a hand-made skin may have), plus the previous stamp. One backup is kept; applying a skin identical to the current one does not replace it. `skin restore` puts it back (with `fossil configuration reset skin` then `import`) and keeps the skin it replaced as the new backup, so running it twice goes back and forth. The administration site has **Restore the previous skin**.
- **Preview.** `--dry-run` (the **Preview the changes** button) lists, for the header, footer, CSS and details, whether each is new, changed or unchanged, which skin and version are there now and which would follow, and which starter wiki pages would be created. Nothing is written.

The record is two extra rows in the project's Fossil `config` table (`configmagic-skin` and `configmagic-skin-backup`). Fossil ignores them. Restoring a project that had no skin of its own returns it to Fossil's default look. Wiki pages created by `--wiki` are never removed by a restore.

## Content conventions

- Wiki pages in a language are named `fr/…`, `en/…`, `ar/…`; the wiki list shows the visitor's language and offers "show all languages".
- The Home menu entry opens `docs/<lang>/home.md` on trunk when the project has it, otherwise Fossil's home page.

Fossil has no translations of its own. The skin replaces the words of the **forum, ticket and wiki** pages in French and Arabic, only where they match exactly and never in what people wrote; anything it does not know stays in English, as do the other screens (timeline, files, settings). A project keeps its old skin until you apply the new one (**Appearance** on the administration site).

## Scenarios

**First time on a project.** `configmagic skin apply --dry-run <project>` lists what would change and writes nothing. If it looks right, `configmagic skin apply --lang fr --wiki <project>`. The previous look is kept as a backup.

**A new ConfigMagic release has a newer skin.** `configmagic skin status <project>` says the project is out of date. Apply again; the backup is refreshed, so you can still go back.

**It does not look right.** `configmagic skin restore <project>` puts the previous skin back. Run it again and you are back on the new one: restore swaps, nothing is lost either way.

**Someone edited the skin by hand.** `skin status` says "edited by hand since". Applying overwrites those edits (the backup keeps them), so look first with `--dry-run`.

**I want people to land on a specific page.** `--index-page /wiki?name=en/Index` also sets what `/` shows. It is optional; without it the home page is left alone, and restore only undoes it if that apply set it.

**I would rather click.** The same four steps (status, preview, apply, restore) are in the administration site under **Appearance** and in the **Skin** section of the app.
