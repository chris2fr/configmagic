#!/usr/bin/env python3
"""Copy the small drawings out of web/index.html into docs/img/, for the page that explains
them (docs/brand.md). Run again when one of them changes."""
import pathlib
import re
import shutil
import urllib.parse

ROOT = pathlib.Path(__file__).resolve().parent.parent
page = (ROOT / "web/index.html").read_text(encoding="utf-8")
img = ROOT / "docs/img"


def block(name):
    i = page.index("const %s = " % name)
    return page[i:page.index("\n};", i)]


def line(name, paths, colour):
    (img / name).write_text(
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none" '
        'stroke="%s" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">%s</svg>\n'
        % (colour, paths.replace("currentColor", colour)), encoding="utf-8")


def entries(name):
    return dict(re.findall(r"(\w+): (?:ARROWS \+ )?'([^']*)'", block(name)))


# who may read, beside a project's name: the colours of the light theme
for kind, colour in (("local", "#5f6673"), ("public", "#1b7a43"), ("protected", "#8a6100"), ("private", "#c62828")):
    line("sign-%s.svg" % kind, entries("VIS_ICONS")[kind], colour)
arrows = re.search(r"const ARROWS = '([^']*)'", page).group(1)
sync = entries("SYNC_ICONS")
for kind, paths in (("every", arrows), ("commit", arrows + sync["commit"]), ("off", sync["off"]), ("missing", sync["missing"])):
    line("sync-%s.svg" % kind, paths, "#5f6673")
tools = block("TOOL_ICONS")
for kind, paths in re.findall(r"(\w+): '([^']*)'", tools):
    line("tool-%s.svg" % kind, paths, "#1c1e26")
# the places on the Welcome tab: the pictures in the style sheet, as drawn on a light page
for kind, data in re.findall(r'^  html\.places #hubtabs \[role=tab\]\[data-vis="(\w+)"\]::before \{[^}]*url\("data:image/svg\+xml,([^"]+)"', page, re.M):
    (img / ("place-%s.svg" % kind)).write_text(urllib.parse.unquote(data) + "\n", encoding="utf-8")
for n in ("here", "hub", "synchronised"):
    shutil.copy(ROOT / "branding/marks" / ("%s-light.svg" % n), img / ("mark-%s.svg" % n))
