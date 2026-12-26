"""One website per language: /en/ (docs/), /fr/ (docs-fr/) and /es/ (docs-es/).

- The French and Spanish sites share pictures, style sheet and fonts with the English
  one: they live in docs/ and are added to those builds here.
- Each page gets a link to the same page in each other language, in the navigation bar
  and as <link rel="alternate" hreflang>, only when that page exists there.
"""
import pathlib

from mkdocs.structure.files import File

_ROOT = pathlib.Path(__file__).resolve().parent.parent
_SHARED = ("img", "css", "js", "fonts")


_LANGS = {"en": ("docs", "English"), "fr": ("docs-fr", "Français"), "es": ("docs-es", "Español")}


def _lang(config):
    folder = pathlib.Path(config["docs_dir"]).name
    return next(code for code, (name, _) in _LANGS.items() if name == folder)


def on_files(files, config):
    if _lang(config) == "en":
        return files
    base = _ROOT / "docs"
    for d in _SHARED:
        for f in sorted((base / d).rglob("*")):
            if f.is_file():
                rel = f.relative_to(base).as_posix()
                old = files.get_file_from_path(rel)
                if old is not None:      # e.g. the theme's own favicon: ours replaces it
                    files.remove(old)
                files.append(File(rel, str(base), config["site_dir"], config["use_directory_urls"]))
    return files


_DARK = ("<script>if (window.matchMedia && matchMedia('(prefers-color-scheme: dark)').matches) "
         "document.documentElement.setAttribute('data-bs-theme', 'dark');</script>")


def _sites_line(output, lang, page):
    """ConfigMagic's name at the top of every page and the sites at its foot; the one we are on is bold, and a link only away from its own page."""
    home = "https://www.configmagic.com/%s/" % lang
    here = "www"
    items = [("www", "www", home), ("hub", "Hub", "https://hub.configmagic.com/hub/"),
             ("admin", "Hub Admin", "https://hub.configmagic.com/hub-admin/"),
             ("console", "Console", "https://hub.configmagic.com/console/"),
             ("resdigita", "resdigita.com", "https://resdigita.com/")]
    links = []
    for key, name, url in items:
        link = '<a href="%s">%s</a>' % (url, name)
        if key == here:
            own = key == "app" or page.file.src_uri == "index.md"
            link = '<b aria-current="page">%s</b>' % name if own else "<b>%s</b>" % link
        links.append(link)
    logo = "../" * (len([p for p in page.url.split("/") if p])) + "img/cat.svg"
    top = ('<div class="cm-bar"><a class="cm-brand" href="%s"><img src="%s" alt="" width="38" height="30">ConfigMagic</a>'
           '</div>') % (home, logo)
    foot = '<footer class="cm-bar cm-foot"><nav aria-label="ConfigMagic">%s</nav></footer>\n' % "".join(links)
    mark = '<div class="navbar fixed-top'  # the theme's menu: the bar goes above it
    assert mark in output, "the theme's page has changed: no place for the site links"
    output = output.replace(mark, top + "\n        " + mark, 1)
    return output.replace("</body>", foot + "</body>", 1)


def on_post_page(output, page, config):
    lang = _lang(config)
    output = _sites_line(output, lang, page)
    # follow the system colour scheme, like the apps and the Fossil skin (the theme is light only)
    output = output.replace("</head>", "    " + _DARK + "\n</head>", 1)
    depth = len([p for p in page.url.split("/") if p])
    links, alts = [], []
    for code, (folder, name) in _LANGS.items():
        if code == lang or not (_ROOT / folder / page.file.src_uri).exists():
            continue
        # the same page on the other site, as a path from this page (works on any host)
        href = "../" * (depth + 1) + code + "/" + page.url
        links.append('<li class="nav-item"><a href="%s" class="nav-link" hreflang="%s" lang="%s">%s</a></li>' % (href, code, code, name))
        alts.append('<link rel="alternate" hreflang="%s" href="%s">' % (code, href))
    if not links:
        return output
    marker = '<ul class="nav navbar-nav ms-md-auto">'
    output = output.replace(marker, marker + "\n                        " + "".join(links), 1)
    return output.replace("</head>", "    " + "".join(alts) + "\n</head>", 1)
