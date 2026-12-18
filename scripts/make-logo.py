#!/usr/bin/env python3
"""Regenerate the cat logo files from docs/img/cat.svg:
branding/logo.svg, docs/img/logo.svg, branding/favicon.svg, branding/favicon-small.svg,
the app icon (branding/icon.svg and its copies) and the cat in branding/logo-title.svg. Then rebuild docs/img/favicon.ico and the
logo inlined in web/index.html by hand (see branding/README.md)."""
import pathlib
import re

ROOT = pathlib.Path(__file__).resolve().parent.parent
cat = (ROOT / "docs/img/cat.svg").read_text()
inner = cat.split("</defs>", 1)[1].rsplit("</svg>", 1)[0]
inner = inner.replace('id="hatbody"', 'id="hatbody"')

SKY = '<radialGradient id="sky" cx="0.35" cy="0.3" r="0.9"><stop offset="0" stop-color="#e8eaea"/><stop offset="0.6" stop-color="#b3b7b7"/><stop offset="1" stop-color="#868a8a"/></radialGradient>'
GLOW = '<radialGradient id="glow" cx="0.5" cy="0.5" r="0.5"><stop offset="0" stop-color="#fff6c2" stop-opacity=".95"/><stop offset="1" stop-color="#ffd54a" stop-opacity="0"/></radialGradient>'
CARDCLIP = '<clipPath id="card"><rect width="512" height="512" rx="104"/></clipPath>'
BORDER = ('<rect x="14" y="14" width="484" height="484" rx="92" fill="none" stroke="#b5e3b0" stroke-width="7"/>'
          '<rect x="30" y="30" width="452" height="452" rx="78" fill="none" stroke="#b5e3b0" stroke-width="2.5" opacity=".7"/>')

# the cat (viewBox -18 154 341 270) centred on the 512 card, a little larger than 1:1
S = 1.3
TX, TY = 256 - S * 152.5, 256 - S * 289
logo_group = (
    '<g clip-path="url(#card)">\n    <rect width="512" height="512" fill="url(#sky)"/>\n    %s\n'
    '    <g transform="translate(%.1f %.1f) scale(%s)">%s</g>\n    %s\n  </g>' % ("", TX, TY, S, inner, BORDER)
)
# border under the art, like before: draw it first, then the cat
logo_group = (
    '<g clip-path="url(#card)">\n    <rect width="512" height="512" fill="url(#sky)"/>\n    %s\n'
    '    <g transform="translate(%.1f %.1f) scale(%s)">%s</g>\n  </g>' % (BORDER, TX, TY, S, inner)
)
logo = ('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" role="img" aria-labelledby="t d">\n'
        '  <title id="t">ConfigMagic</title>\n  <desc id="d">A cat in a tall striped hat, with a staff: the guide.</desc>\n'
        '  <defs>\n    %s\n    %s\n    %s\n  </defs>\n  %s\n</svg>\n' % (SKY, GLOW, CARDCLIP, logo_group))
(ROOT / "branding/logo.svg").write_text(logo)
(ROOT / "docs/img/logo.svg").write_text(logo)

# lockup: replace the old logo group (up to the title text group)
p = ROOT / "branding/logo-title.svg"
s = p.read_text()
i = s.index('<g transform="translate(10 22) scale(0.5156)">')
j = s.index('<g transform="translate(310', i)
s = s[:i] + '<g transform="translate(10 22) scale(0.5156)">\n  ' + logo_group + '\n</g>\n' + s[j:]
if 'id="glow"' not in s:
    s = s.replace("</defs>", "    " + GLOW + "\n  </defs>", 1)
p.write_text(s)

# favicon: the head and the striped hat, big and simple
def face(card):
    bg = ('<rect width="64" height="64" rx="14" fill="url(#sv)"/><rect x="2" y="2" width="60" height="60" rx="12" fill="none" stroke="#b5e3b0" stroke-width="3"/>' if card else "")
    return ('<g stroke="#2f3350" stroke-width="3.4" stroke-linejoin="round" stroke-linecap="round">'
            '<path d="M11 38 L13 24 L23 32z M53 38 L51 24 L41 32z" fill="#aeb5c6"/>'
            '<ellipse cx="32" cy="43" rx="21" ry="15" fill="#aeb5c6"/>'
            '<path d="M22 32 L24 6 H40 L42 32z" fill="#fffdf6"/></g>'
            '<path d="M23.4 14 H40.6 L41.2 21 H22.8z M22.6 26 H41.4 L41.8 32 H22.2z" fill="#d63b3b"/>'
            '<path d="M22 32 L24 6 H40 L42 32z" fill="none" stroke="#2f3350" stroke-width="3.4" stroke-linejoin="round"/>'
            '<ellipse cx="32" cy="32" rx="25" ry="4.5" fill="#d63b3b" stroke="#2f3350" stroke-width="3.4"/>'
            '<circle cx="24" cy="43" r="4.6" fill="#e8ff7a" stroke="#2f3350" stroke-width="2.4"/><circle cx="40" cy="43" r="4.6" fill="#e8ff7a" stroke="#2f3350" stroke-width="2.4"/>'
            '<ellipse cx="24" cy="43" rx="1.5" ry="3.6" fill="#1b1030"/><ellipse cx="40" cy="43" rx="1.5" ry="3.6" fill="#1b1030"/>'
            '<path d="M29.5 49 h5 l-2.5 3z" fill="#ff7aa2"/>'), bg

g, bg = face(True)
fav = ('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" role="img" aria-labelledby="t">\n  <title id="t">ConfigMagic</title>\n'
       '  <defs><radialGradient id="sv" cx="0.35" cy="0.3" r="0.9"><stop offset="0" stop-color="#eef0f0"/><stop offset="0.6" stop-color="#bcc0c0"/><stop offset="1" stop-color="#8f9393"/></radialGradient></defs>\n'
       '  %s%s\n</svg>\n' % (bg, g))
(ROOT / "branding/favicon.svg").write_text(fav)
# the app icon is the same cat head on the card; copies are used by the website, the
# administration site and the Linux launcher
for rel in ("branding/icon.svg", "docs/img/icon.svg", "web/admin-icon.svg", "desktop/packaging/linux/configmagic.svg"):
    (ROOT / rel).write_text(fav)
g2, _ = face(False)
small = ('<svg xmlns="http://www.w3.org/2000/svg" viewBox="2 2 60 56" role="img" aria-labelledby="t">\n  <title id="t">ConfigMagic</title>\n  %s\n</svg>\n' % g2)
(ROOT / "branding/favicon-small.svg").write_text(small)
print("logo, favicon and lockup written")
