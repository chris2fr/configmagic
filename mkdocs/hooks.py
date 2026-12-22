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


def _sites_line(output, french):
    """The ConfigMagic sites, in the footer of every page."""
    en = [("fossil.configmagic.com", "https://fossil.configmagic.com/", "Fossil"), ("admin.configmagic.com", "https://admin.configmagic.com/", "Admin"),
          ("acces.configmagic.com", "https://acces.configmagic.com/", "Accès" if french else "Access")]
    app = "/fr/download/" if french else "/en/download/"
    links = " · ".join('<a href="%s">%s</a>' % (u, n) for _, u, n in en)
    links += ' · <a href="https://www.configmagic.com%s">%s</a>' % (app, "Application" if french else "App")
    line = '<p class="cm-sites">%s : %s</p>' % ("Les sites de ConfigMagic" if french else "The ConfigMagic sites", links)
    line += '\n    <p class="cm-sites">%s <a href="https://resdigita.org/">resdigita.org</a></p>' % ("Édité par" if french else "Edited by")
    return output.replace("</footer>", "    " + line + "\n</footer>", 1)


def on_post_page(output, page, config):
    french = _is_french(config)
    output = _sites_line(output, french)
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
