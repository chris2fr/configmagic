#!/usr/bin/env python3
"""Write site/index.html (the language landing page), site/404.html (a bilingual not-found page for the server root) and small redirect pages at the
old English addresses (www.configmagic.com/cli/ -> /en/cli/). Run after both MkDocs
builds; see scripts/build-site.sh."""
import html
import os
import pathlib

site = pathlib.Path(__file__).resolve().parent.parent / "site"

LANDING = """<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ConfigMagic.com</title>
<link rel="icon" href="en/img/favicon.ico">
<link rel="alternate" hreflang="en" href="en/">
<link rel="alternate" hreflang="fr" href="fr/">
<link rel="alternate" hreflang="x-default" href="en/">
<noscript><meta http-equiv="refresh" content="8;url=en/"></noscript>
<style>
body{margin:0;min-height:100vh;display:grid;place-items:center;font:1.1rem/1.5 system-ui,sans-serif;color:#1b1f24;background:#f6f7f9;text-align:center}
main{padding:2rem;max-width:34rem}
img{width:160px;height:auto}
h1{font-size:1.8rem;margin:.5rem 0 1.5rem}
.go{display:flex;gap:1rem;justify-content:center;flex-wrap:wrap}
.go a{display:block;min-width:9rem;padding:.9rem 1.4rem;border-radius:8px;background:#5b3fd1;color:#fff;text-decoration:none;font-weight:600}
.go a:focus,.go a:hover{background:#4a32b0}
:focus-visible{outline:3px solid #f5b400;outline-offset:2px}
.sites{margin-top:2rem;font-size:.9rem}.sites a{margin:0 .4rem;color:#5b3fd1}
p{color:#667085}
@media (prefers-color-scheme:dark){body{background:#14161a;color:#e8eaed}p{color:#9aa3b2}.go a{background:#7357e4}.go a:focus,.go a:hover{background:#5b3fd1}.sites a{color:#b9aef7}}
</style>
</head>
<body>
<main>
<img src="en/img/logo.svg" alt="">
<h1>ConfigMagic.com</h1>
<p>Choose your language · Choisissez votre langue</p>
<div class="go"><a href="en/" lang="en" hreflang="en">English</a><a href="fr/" lang="fr" hreflang="fr">Français</a></div>
<p class="sites"><strong aria-current="page">www</strong> | <a href="https://public.configmagic.com/">Public</a> | <a href="https://fossil.configmagic.com/">Fossil</a> | <a href="https://www.configmagic.com/en/download/">App</a> | <a href="https://acces.configmagic.com/">Accès · Access</a> | <a href="https://admin.configmagic.com/">Admin</a> | <a href="https://resdigita.org/">resdigita.org</a></p>
<p><small>__VERSION__</small></p>
</main>
<script>
// Go to the language the browser prefers (first of its list that we have; English if none).
// "?choose" or "#choose" shows this page without redirecting.
(function(){
  if(/choose/.test(location.search+location.hash))return;
  var l=(navigator.languages&&navigator.languages.length?navigator.languages:[navigator.language||"en"]);
  for(var i=0;i<l.length;i++){var c=String(l[i]).toLowerCase().slice(0,2);
    if(c==="fr"||c==="en"){location.replace(c+"/");return}}
  location.replace("en/");
})();
</script>
</body>
</html>
"""

STUB = """<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>ConfigMagic.com</title>
<link rel="canonical" href="/en/{u}"><meta http-equiv="refresh" content="0;url=/en/{u}">
<script>location.replace("/en/{u}"+location.hash)</script></head>
<body><p><a href="/en/{u}">Moved to /en/{u}</a></p></body></html>
"""

NOT_FOUND = """<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>404 · ConfigMagic.com</title>
<style>body{margin:0;min-height:100vh;display:grid;place-items:center;font:1.1rem/1.5 system-ui,sans-serif;color:#1b1f24;background:#f6f7f9;text-align:center}main{padding:2rem;max-width:34rem}a{color:#5b3fd1;font-weight:600}@media (prefers-color-scheme:dark){body{background:#14161a;color:#e8eaed}a{color:#b9aef7}}</style></head>
<body><main>
<img src="/en/img/logo.svg" alt="" width="96" height="96">
<h1>404</h1>
<p lang="en">This page does not exist. <a href="/en/">Go to the English site</a>.</p>
<p lang="fr">Cette page n'existe pas. <a href="/fr/">Aller au site français</a>.</p>
<p><small><strong><a href="https://www.configmagic.com/">www</a></strong> | <a href="https://public.configmagic.com/">Public</a> | <a href="https://fossil.configmagic.com/">Fossil</a> | <a href="https://www.configmagic.com/en/download/">App</a> | <a href="https://acces.configmagic.com/">Accès · Access</a> | <a href="https://admin.configmagic.com/">Admin</a> | <a href="https://resdigita.org/">resdigita.org</a></small></p>
</main></body></html>
"""

(site / "index.html").write_text(LANDING.replace("__VERSION__", html.escape(os.environ.get("SITE_VERSION_LINE", ""))), encoding="utf-8")
(site / "404.html").write_text(NOT_FOUND, encoding="utf-8")
n = 0
for f in sorted((site / "en").rglob("index.html")):
    u = f.parent.relative_to(site / "en").as_posix()
    if u == ".":
        continue
    dest = site / u
    if dest.exists():          # /fr/ and /en/ themselves, or anything real
        continue
    dest.mkdir(parents=True)
    (dest / "index.html").write_text(STUB.format(u=u + "/"), encoding="utf-8")
    n += 1
print("landing page and", n, "redirect pages written in", site)
