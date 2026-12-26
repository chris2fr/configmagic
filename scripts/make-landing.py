#!/usr/bin/env python3
"""Write site/index.html (the language landing page), site/404.html (a bilingual not-found page for the server root) and small redirect pages at the
old English addresses (www.configmagic.com/cli/ -> /en/cli/). Run after both MkDocs
builds; see scripts/build-site.sh."""
import html
import os
import pathlib

site = pathlib.Path(__file__).resolve().parent.parent / "site"

# the top of every ConfigMagic site: the same line as Bar in internal/pagestyle/pagestyle.go (a test compares them)
BAR = ":root{--bar:#2e1f7a;--head:#4a32b0;--green:#2ea043}@media (prefers-color-scheme:dark){:root{--bar:#1d1350;--head:#2e1f7a}}.cm-bar,.cm-head{color:#fff;padding:.4rem max(1rem,calc(50% - 35rem));display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.2rem 1rem;line-height:1.4}.cm-bar{background:var(--bar);font-size:.9rem;padding-top:max(.4rem,env(safe-area-inset-top))}.cm-bar a,.cm-bar b,.cm-bar a:visited{color:#e0d9ff;text-decoration:none;font-weight:400}.cm-bar a:hover{color:#fff;text-decoration:underline}.cm-bar a.cm-brand,.cm-bar a.cm-brand:visited{display:flex;align-items:center;gap:.5rem;color:#fff;font-size:1.05rem;font-weight:700}.cm-brand img{display:block;width:38px;height:30px;filter:none}.cm-bar nav{display:flex;flex-wrap:wrap;margin:0 -.6rem;min-height:0;overflow:hidden}.cm-bar nav>*{padding:.3rem .6rem;margin-inline-start:-1px}.cm-bar nav a:focus-visible{outline-offset:-3px}.cm-bar nav>*+*{border-inline-start:1px solid #6a5bb5}.cm-bar nav b,.cm-bar nav b a,.cm-bar nav b a:visited{color:#fff;font-weight:700}.cm-head{background:var(--head);padding-top:.8rem;padding-bottom:.8rem}.cm-head,.cm-line{border-bottom:3px solid var(--green)}.cm-head h1{margin:0;font-size:1.4rem;font-weight:600;line-height:1.3;color:#fff}.cm-head button{background:transparent;color:#fff;border-color:#9d8fe6}.cm-head button.on{background:#fff;color:#2e1f7a;border-color:#fff}.cm-bar.cm-foot{justify-content:center;margin-top:1.5rem;padding-bottom:max(.4rem,env(safe-area-inset-bottom))}"

LANDING = """<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ConfigMagic.com</title>
<link rel="icon" href="en/img/favicon.ico">
<link rel="alternate" hreflang="en" href="en/">
<link rel="alternate" hreflang="fr" href="fr/">
<link rel="alternate" hreflang="es" href="es/">
<link rel="alternate" hreflang="x-default" href="en/">
<noscript><meta http-equiv="refresh" content="8;url=en/"></noscript>
<style>
body{margin:0;min-height:100vh;display:grid;grid-template-rows:auto 1fr auto;font:1.1rem/1.5 system-ui,sans-serif;color:#1b1f24;background:#f6f7f9;text-align:center}
main{padding:2rem;max-width:34rem;margin:auto}
img{width:160px;height:auto}
h1{font-size:1.8rem;margin:.5rem 0 1.5rem}
.go{display:flex;gap:1rem;justify-content:center;flex-wrap:wrap}
.go a{display:block;min-width:9rem;padding:.9rem 1.4rem;border-radius:8px;background:#5b3fd1;color:#fff;text-decoration:none;font-weight:600}
.go a:focus,.go a:hover{background:#4a32b0}
:focus-visible{outline:3px solid #f5b400;outline-offset:2px}
p{color:#667085}
@media (prefers-color-scheme:dark){body{background:#14161a;color:#e8eaed}p{color:#9aa3b2}.go a{background:#7357e4}.go a:focus,.go a:hover{background:#5b3fd1}}

__BAR__</style>
</head>
<body>
<div class="cm-bar cm-line"><a class="cm-brand" href="https://www.configmagic.com/"><img src="en/img/cat.svg" alt="" width="38" height="30">ConfigMagic</a></div>
<main>
<img src="en/img/logo.svg" alt="">
<h1>ConfigMagic.com</h1>
<p lang="en">A shareable notebook for your projects.<br><span lang="fr">Un carnet partageable pour vos projets.</span><br><span lang="es">Un cuaderno para compartir sobre sus proyectos.</span></p>
<p>Choose your language · Choisissez votre langue · Elija su idioma</p>
<div class="go"><a href="en/" lang="en" hreflang="en">English</a><a href="fr/" lang="fr" hreflang="fr">Français</a><a href="es/" lang="es" hreflang="es">Español</a></div>
<p><small>__VERSION__</small></p>
</main><footer class="cm-bar cm-foot cm-line"><nav aria-label="ConfigMagic"><b aria-current="page">www</b><a href="https://hub.configmagic.com/hub/">Hub</a><a href="https://hub.configmagic.com/hub/admin/">Hub Admin</a><a href="https://hub.configmagic.com/console/">Console</a><a href="https://resdigita.com/">resdigita.com</a></nav></footer>
<link rel="stylesheet" href="en/css/custom.css">
<script defer src="en/js/account.js"></script>
<script>
// Go to the language the browser prefers (first of its list that we have; English if none).
// "?choose" or "#choose" shows this page without redirecting.
(function(){
  if(/choose/.test(location.search+location.hash))return;
  var l=(navigator.languages&&navigator.languages.length?navigator.languages:[navigator.language||"en"]);
  for(var i=0;i<l.length;i++){var c=String(l[i]).toLowerCase().slice(0,2);
    if(c==="fr"||c==="en"||c==="es"){location.replace(c+"/");return}}
  location.replace("en/");
})();
</script>
</body>
</html>
"""

STUB = """<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>ConfigMagic.com</title>
<link rel="canonical" href="{up}en/{u}"><meta http-equiv="refresh" content="0;url={up}en/{u}">
<script>location.replace("{up}en/{u}"+location.hash)</script></head>
<body><p><a href="{up}en/{u}">Moved to /en/{u}</a></p></body></html>
"""

NOT_FOUND = """<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>404 · ConfigMagic.com</title>
<style>body{margin:0;min-height:100vh;display:grid;grid-template-rows:auto 1fr auto;font:1.1rem/1.5 system-ui,sans-serif;color:#1b1f24;background:#f6f7f9;text-align:center}main{padding:2rem;max-width:34rem;margin:auto}a{color:#5b3fd1;font-weight:600}@media (prefers-color-scheme:dark){body{background:#14161a;color:#e8eaed}a{color:#b9aef7}}
__BAR__</style></head>
<body><div class="cm-bar cm-line"><a class="cm-brand" href="https://www.configmagic.com/"><img src="/en/img/cat.svg" alt="" width="38" height="30">ConfigMagic</a></div><main>
<img src="/en/img/logo.svg" alt="" width="96" height="96">
<h1>404</h1>
<p lang="en">This page does not exist. <a href="/en/">Go to the English site</a>.</p>
<p lang="fr">Cette page n'existe pas. <a href="/fr/">Aller au site français</a>.</p>
<p lang="es">Esta página no existe. <a href="/es/">Ir al sitio en español</a>.</p>
</main><footer class="cm-bar cm-foot cm-line"><nav aria-label="ConfigMagic"><b><a href="https://www.configmagic.com/">www</a></b><a href="https://hub.configmagic.com/hub/">Hub</a><a href="https://hub.configmagic.com/hub/admin/">Hub Admin</a><a href="https://hub.configmagic.com/console/">Console</a><a href="https://resdigita.com/">resdigita.com</a></nav></footer></body></html>
"""

(site / "index.html").write_text(LANDING.replace("__BAR__", BAR).replace("__VERSION__", html.escape(os.environ.get("SITE_VERSION_LINE", ""))), encoding="utf-8")
(site / "404.html").write_text(NOT_FOUND.replace("__BAR__", BAR), encoding="utf-8")
n = 0
for f in sorted((site / "en").rglob("index.html")):
    u = f.parent.relative_to(site / "en").as_posix()
    if u == ".":
        continue
    dest = site / u
    if dest.exists():          # /es/, /fr/ and /en/ themselves, or anything real
        continue
    dest.mkdir(parents=True)
    (dest / "index.html").write_text(STUB.format(u=u + "/", up="../" * (u.count("/") + 1)), encoding="utf-8")
    n += 1
print("landing page and", n, "redirect pages written in", site)
