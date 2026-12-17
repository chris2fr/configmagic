"""Mark the French pages as French and translate the theme's own words on them.

One MkDocs build serves both languages, so the theme (which is built for a single
locale) leaves <html lang="en"> and English labels on the pages under docs/fr/.
This hook fixes both after each page is rendered, using the French messages that
ship with MkDocs itself. The navigation menu stays in one list; a real per-language
menu is the i18n-plugin item in BACKLOG.md.
"""
import gettext
import pathlib

import mkdocs

_LOCALES = pathlib.Path(mkdocs.__file__).parent / "themes" / "mkdocs" / "locales"
_FR = gettext.translation("messages", localedir=str(_LOCALES), languages=["fr"], fallback=True)

# (English text exactly as the theme prints it) -> msgid used to translate it
_WORDS = [
    ("</i> Search\n", "Search"),
    ("</i> Previous\n", "Previous"),
    ("\n                                    Next <i", "Next"),
    (">Search</h4>", "Search"),
    ("<p>From here you can search these documents. Enter your search terms below.</p>",
     "From here you can search these documents. Enter your search terms below."),
    ('placeholder="Search..."', "Search..."),
    ('title="Type search term here"', "Type search term here"),
    ('data-no-results-text="No results found"', "No results found"),
    ('title="Table of Contents"', "Table of Contents"),
    ('aria-label="Toggle navigation"', "Toggle navigation"),
    ('aria-label="Close"', "Close"),
    ('title="Permanent link"', "Permanent link"),
    (">Keyboard Shortcuts</h4>", "Keyboard Shortcuts"),
    (">Keys<", "Keys"),
    (">Next page<", "Next page"),
    (">Previous page<", "Previous page"),
    (">Search<", "Search"),
    (">Close<", "Close"),
]


def _tr(old, msgid):
    new = _FR.gettext(msgid)
    if new == msgid:
        return old
    return old.replace(msgid, new, 1)


def on_post_page(output, page, config):
    if not page.file.src_uri.startswith("fr/"):
        return output
    output = output.replace('<html lang="en"', '<html lang="fr"', 1)
    for old, msgid in _WORDS:
        output = output.replace(old, _tr(old, msgid))
    edit = _FR.gettext("Edit on %(repo_name)s")
    if edit != "Edit on %(repo_name)s":
        output = output.replace("</i> Edit on GitHub</a>", "</i> " + edit % {"repo_name": "GitHub"} + "</a>")
    output = output.replace(
        '<p>Documentation built with <a href="https://www.mkdocs.org/">MkDocs</a>.</p>',
        '<p>Documentation générée avec <a href="https://www.mkdocs.org/">MkDocs</a>.</p>',
    )
    return output
