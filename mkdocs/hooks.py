"""Two websites, one per language: /en/ (docs/) and /fr/ (docs-fr/).

- The French site shares pictures, style sheet and fonts with the English one: they
  live in docs/ and are added to the French build here.
- Each page gets a link to the same page in the other language, in the navigation bar
  and as <link rel="alternate" hreflang>, only when that page exists there.
"""
import pathlib

from mkdocs.structure.files import File

_ROOT = pathlib.Path(__file__).resolve().parent.parent
_SHARED = ("img", "css", "js", "fonts")


def _is_french(config):
    return pathlib.Path(config["docs_dir"]).name == "docs-fr"


def on_files(files, config):
    if not _is_french(config):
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


def _sites_line(output, french, page):
    """The ConfigMagic sites in the bar at the top of every page; the one we are on is bold (the
    download page counts as the app), and a link only away from its own page."""
    home = "https://www.configmagic.com/%s/" % ("fr" if french else "en")
    here = "app" if page.file.src_uri == "download.md" else "www"
    items = [("www", "www", home), ("public", "Public", "https://public.configmagic.com/"),
             ("fossil", "Fossil", "https://fossil.configmagic.com/"),
             ("app", "Application" if french else "App", home + "download/"),
             ("acces", "Accès" if french else "Access", "https://acces.configmagic.com/"),
             ("admin", "Admin", "https://admin.configmagic.com/"),
             ("console", "Console", "https://console.configmagic.com/"),
             ("resdigita", "resdigita.org", "https://resdigita.org/")]
    links = []
    for key, name, url in items:
        link = '<a href="%s">%s</a>' % (url, name)
        if key == here:
            own = key == "app" or page.file.src_uri == "index.md"
            link = '<b aria-current="page">%s</b>' % name if own else "<b>%s</b>" % link
        links.append(link)
    logo = "../" * (len([p for p in page.url.split("/") if p])) + "img/cat.svg"
    top = ('<div class="cm-bar"><a class="cm-brand" href="%s"><img src="%s" alt="" width="38" height="30">ConfigMagic</a>'
           '<nav aria-label="ConfigMagic">%s</nav></div>') % (home, logo, "".join(links))
    mark = '<div class="navbar fixed-top'  # the theme's menu: the bar goes above it
    assert mark in output, "the theme's page has changed: no place for the site links"
    return output.replace(mark, top + "\n        " + mark, 1)


def on_post_page(output, page, config):
    french = _is_french(config)
    output = _sites_line(output, french, page)
    # follow the system colour scheme, like the apps and the Fossil skin (the theme is light only)
    output = output.replace("</head>", "    " + _DARK + "\n</head>", 1)
    other_dir = _ROOT / ("docs" if french else "docs-fr")
    if not (other_dir / page.file.src_uri).exists():
        return output
    # the same page on the other site, as a path from this page (works on any host)
    depth = len([p for p in page.url.split("/") if p])
    href = "../" * (depth + 1) + ("en/" if french else "fr/") + page.url
    code, name = ("en", "English") if french else ("fr", "Français")
    link = '<li class="nav-item"><a href="%s" class="nav-link" hreflang="%s" lang="%s">%s</a></li>' % (href, code, code, name)
    marker = '<ul class="nav navbar-nav ms-md-auto">'
    output = output.replace(marker, marker + "\n                        " + link, 1)
    alt = '<link rel="alternate" hreflang="%s" href="%s">' % (code, href)
    return output.replace("</head>", "    " + alt + "\n</head>", 1)
