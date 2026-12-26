# Changing the website

The Hub’s website, at `/www/`, is made from files kept in the Hub’s own project. You change a file, check it in, sync, and the site is up to date. There is nothing else to build or upload.

## Who can

A Hub Admin. These pages carry the Hub’s own address, so while anyone else may check in to the Hub’s project, or administer it, the Hub stops using that project for `/www/`. **Hub Admin → Settings** lists such accounts.

## Get the files

The Hub’s project is at `https://<your hub>/f/hub`.

1. In the desktop app, choose **Clone by address** and give that address.
2. Or with Fossil alone, using a sync token from the Hub:

```bash
fossil clone https://<your e-mail>@<your hub>/f/hub hub.fossil
```

## Change a page

1. Open the project’s folder and edit a file under `src/hub/www/`.
2. Check it in, in the desktop app’s **Local** tab or with `fossil commit`. Add a new file first (**Add files**, or `fossil add <file>`).
3. Sync. The site changes at once.

## Where things go

| In the project | On the website |
|---|---|
| `src/hub/www/en/`, `fr/`, `es/` | each language, at `/www/en/` and so on; a page missing in one is shown from `en/` |
| `src/hub/www/en/services.md` | `/www/en/services` |
| `index.md` or `index.tmpl` | the front page of its folder |
| `menu.md` | the links at the top of every page, in your order |
| `src/hub/static/` | pictures, fonts and stylesheets, at `/static/…`; `site.css` styles the pages |

Without a `src/hub/www/` folder, a `README.md` at the top of the project is enough for a one-page site.

## Pages

A page is **Markdown** (`.md`): the first heading is its title. Link to another page by its name without `.md`, for example `[Services](services)`.

A page can also be a **Go template** (`.tmpl`), when it has to show who is reading. It gets `.Lang`, `.Email` and `.Projects` (each with `.Name`, `.Description`, `.Visibility`, `.Role`, `.URL`), and `{{define "title"}}…{{end}}` names the page.

Scripts do not run on these pages, and HTML written in a Markdown page is left out. Movement is possible with CSS or an animated SVG picture.

## Check your work

**Hub Admin** lists the links that lead nowhere. To try a change before anyone sees it, run a Hub on your own computer with `configmagic-hub --localhost`.

## The look

To change colours and headers, see **Themes** in [the server program](server.md): files in `src/hub/skin/`, then **Build from the sources** in Hub Admin.
