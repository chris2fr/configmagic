#!/usr/bin/env python3
"""Choisit les dépôts PUBLICS pour public.configmagic.com (nix/public.nix).

Public = dans le dépôt Fossil, l'utilisateur `nobody` a EXACTEMENT « gjhorz » (lecture seule) et `anonymous` n'a aucun droit
(définition convenue). Tout autre cas (privé, protégé, droits particuliers) n'est PAS publié.
Ce script ne fait que (1) copier les dépôts publics dans le dossier servi par la seconde instance Fossil (qui ne voit jamais les vrais dépôts) et (2) écrire la page d'accueil
statique avec, pour chaque dépôt, le lien de lecture ici et le lien vers la source (écriture, avec connexion).
Une copie de dépôt devenu privé disparaît au passage suivant (et Fossil, qui relit les droits de la copie, la sert encore jusque-là).
Environnement: PUBLIC_SRC (dossier des dépôts, lecture seule), PUBLIC_DEST (dossier servi), PUBLIC_WWW (page d'accueil), PUBLIC_ECRITURE (https://fossil.configmagic.com)."""
import html, os, re, sqlite3, sys, tempfile
from urllib.parse import quote

SRC, DEST, WWW = os.environ["PUBLIC_SRC"], os.environ["PUBLIC_DEST"], os.environ["PUBLIC_WWW"]
ECRITURE = os.environ.get("PUBLIC_ECRITURE", "").rstrip("/")
NOM = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._-]*$")
CSS = (":root{--bg:#f6f7f9;--fg:#1b1f24;--muted:#667085;--card:#fff;--line:#dde1e7;--accent:#5b3fd1;color-scheme:light dark;font:16px/1.45 system-ui,sans-serif}"
       "@media (prefers-color-scheme:dark){:root{--bg:#14161a;--fg:#e8eaed;--muted:#9aa3b2;--card:#1e2127;--line:#2f343c;--accent:#7357e4}}"
       "*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--fg);padding:12px}main{max-width:40rem;margin:0 auto}"
       "h1{font-size:1.25rem;margin:.5rem 0}a{color:#5b3fd1}@media (prefers-color-scheme:dark){a,a:visited{color:#b9aef7}}"
       ":focus-visible{outline:3px solid #f5b400;outline-offset:2px}.muted{color:var(--muted)}"
       "ul{list-style:none;padding:0;margin:1rem 0;display:flex;flex-direction:column;gap:8px}"
       "li{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:10px 12px}li a+a{margin-left:.8rem}"
       ".sites{margin:0 0 1rem;font-size:.85rem;color:var(--muted)}.sites a{color:inherit}")

# Barre de liens commune à tous les sites de la famille (même ordre partout): le site courant est en gras, avec un lien seulement hors de son accueil.
def barre(lang, ici="", accueil=False):
    l = "en" if lang == "en" else "fr"
    liens = (("www", f"https://www.configmagic.com/{l}/"), ("Public", "https://public.configmagic.com/"), ("Fossil", "https://fossil.configmagic.com/"),
             ("Application" if l == "fr" else "App", f"https://www.configmagic.com/{l}/download/"),
             ("Accès" if l == "fr" else "Access", "https://acces.configmagic.com/"), ("Admin", "https://admin.configmagic.com/"), ("resdigita.org", "https://resdigita.org/"))
    items = []
    for nom, url in liens:
        a = f'<a href="{html.escape(url)}">{html.escape(nom)}</a>'
        if nom == ici or (ici == "Accès" and nom == "Access"):
            a = f"<b>{html.escape(nom)}</b>" if accueil else f"<b>{a}</b>"
        items.append(a)
    return f'<nav class="sites" aria-label="ConfigMagic">{" | ".join(items)}</nav>'


def est_public(chemin):
    try:
        con = sqlite3.connect("file:" + quote(chemin) + "?mode=ro&immutable=1", uri=True, timeout=1)
        try:
            caps = dict(con.execute("SELECT login, cap FROM user WHERE login IN ('nobody','anonymous')").fetchall())
        finally:
            con.close()
    except (sqlite3.Error, OSError):
        return False
    return (caps.get("nobody") or "") == "gjhorz" and not (caps.get("anonymous") or "")


def depots_publics():
    out = []

    def parcours(dossier, prefixe, niveau):
        try:
            entrees = sorted(os.scandir(dossier), key=lambda e: e.name)
        except OSError:
            return
        for e in entrees:
            nom = e.name[:-len(".fossil")] if e.name.endswith(".fossil") else e.name
            if e.is_symlink() or not NOM.match(nom):
                continue
            if e.is_file(follow_symlinks=False) and e.name.endswith(".fossil"):
                if est_public(e.path):
                    out.append(prefixe + nom)
            elif e.is_dir(follow_symlinks=False) and niveau < 2:
                parcours(e.path, prefixe + e.name + "/", niveau + 1)

    parcours(SRC, "", 0)
    return out[:2000]


def copier(source, cible):
    """Copie COHÉRENTE (API de sauvegarde de SQLite, sous le verrou de lecture normal) du dépôt vers `cible`, écrite à côté puis renommée."""
    tmp = cible + ".tmp"
    for suffixe in ("", "-journal", "-wal", "-shm"):
        if os.path.lexists(tmp + suffixe):
            os.unlink(tmp + suffixe)
    src = sqlite3.connect("file:" + quote(source) + "?mode=ro", uri=True, timeout=10)
    try:
        dst = sqlite3.connect(tmp)
        try:
            src.backup(dst)
            # la copie publique n'a aucun compte utilisable: ni droits, ni mot de passe valide, ni coordonnées (nobody garde ses droits de lecture)
            dst.execute("UPDATE user SET cap='', pw='*', info='' WHERE login NOT IN ('nobody')")
            dst.commit()
        finally:
            dst.close()
    finally:
        src.close()
    os.chmod(tmp, 0o640)
    st = os.stat(source)
    os.utime(tmp, ns=(st.st_atime_ns, st.st_mtime_ns))
    os.replace(tmp, cible)


def synchroniser(noms):
    """L'instance publique ne voit PAS les vrais dépôts: elle sert des COPIES des seuls dépôts publics (instantanés refaits quand la source change).
    (Les liens symboliques ne marchent pas avec `fossil server <dossier>` — 404 essayé avec Fossil 2.28 —, et un lien dur fait lire un fichier SQLite
    par deux chemins, donc sans voir le journal de l'autre: copies plutôt.) Retard maximum: l'intervalle du minuteur."""
    src, dest = os.path.realpath(SRC), os.path.realpath(DEST)
    if dest == src or dest.startswith(src + os.sep) or src.startswith(dest + os.sep):
        sys.exit("PUBLIC_DEST ne doit être ni dans PUBLIC_SRC ni le contenir")
    os.makedirs(DEST, exist_ok=True)
    voulus = {n + ".fossil": os.path.join(SRC, n + ".fossil") for n in noms}
    for racine, dossiers, fichiers in os.walk(DEST):
        for f in fichiers:
            rel = os.path.relpath(os.path.join(racine, f), DEST)
            if rel not in voulus and (f.endswith(".fossil") or f.endswith(".tmp")):
                os.unlink(os.path.join(racine, f))
    for rel, source in voulus.items():
        p = os.path.join(DEST, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        try:
            if os.stat(p).st_mtime_ns == os.stat(source).st_mtime_ns:
                continue
        except OSError:
            pass
        try:
            copier(source, p)
        except (sqlite3.Error, OSError) as e:
            print(f"copie de {rel} impossible: {e}", file=sys.stderr)
    for racine, dossiers, fichiers in os.walk(DEST, topdown=False):  # dossiers vides
        if racine != DEST and not os.listdir(racine):
            os.rmdir(racine)


def page(noms):
    li = ""
    for n in noms:
        q = quote(n)
        src = f' <a href="{html.escape(ECRITURE)}/{q}/">Source (écrire)</a>' if ECRITURE else ""
        li += f'<li><strong>{html.escape(n)}</strong><br><a href="/{q}/">Lire</a>{src}</li>'
    if not li:
        li = '<li class="muted">Aucun dépôt public pour le moment.</li>'
    return (f'<!doctype html><html lang="fr"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">'
            f'<title>Dépôts publics</title><style>{CSS}</style></head><body><main>{barre("fr", "Public", True)}<h1>Dépôts publics</h1>'
            f'<p class="muted">Lecture seule, sans connexion. Pour modifier un dépôt, utilisez le lien « Source » (connexion requise).</p>'
            f'<ul>{li}</ul></main></body></html>')


def main():
    noms = depots_publics()
    synchroniser(noms)
    os.makedirs(WWW, exist_ok=True)
    fd, tmp = tempfile.mkstemp(dir=WWW, prefix=".index-")
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        f.write(page(noms))
    os.chmod(tmp, 0o644)
    os.replace(tmp, os.path.join(WWW, "index.html"))
    print(f"{len(noms)} dépôt(s) public(s)")


if __name__ == "__main__":
    sys.exit(main())
