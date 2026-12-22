#!/usr/bin/env python3
"""Crée les projets acceptés (DATA/projets/*.json, statut « accepte »): dépôt Fossil, liste d'adresses, entrée dans le fichier de la porte.

Lancé par systemd (unité d'activation sur le dossier + minuterie), sous l'utilisateur du service d'accès, groupe fossil. Pour chaque demande acceptée:
  1. `fossil new --admin-user <adresse> <ACCES_NOUVEAUX>/<nom>.fossil` (puis chmod 0660: lisible et modifiable par le groupe fossil; SQLite ignore l'umask), jamais par un shell;
  2. la liste <ACCES_EMAILS>/<préfixe><nom>.txt contient l'adresse du demandeur (créée seulement si elle n'existe pas);
  3. l'adresse est ajoutée au fichier de la porte ACCES_HOTES (si fourni; le site d'administration le recalcule ensuite depuis les listes);
  4. la demande passe à « cree » (ou « erreur » avec la raison, sans réessai automatique).
Le nom et l'adresse sont revalidés ici (le fichier JSON est inscriptible par le groupe fossil: on ne lui fait pas confiance)."""
import json, os, re, subprocess, sys, tempfile, time

DATA = os.environ["ACCES_DATA"]
NOUVEAUX = os.environ["ACCES_NOUVEAUX"]
EMAILS = os.environ["ACCES_EMAILS"]
PREFIXE = os.environ.get("ACCES_PREFIXE_LISTE", "")
HOTES = os.environ.get("ACCES_HOTES", "")
FOSSIL = os.environ.get("ACCES_FOSSIL", "fossil")
CONFIGMAGIC = os.environ.get("ACCES_CONFIGMAGIC", "")  # programme configmagic-server (v0.2.7 ou plus récent), pour les modèles de projet; vide: projets vides
# fichiers modifiables dans le navigateur (/fileedit), p. ex. «*.md,*.wiki,*.txt». Vide (défaut) = édition en ligne désactivée.
# À ne renseigner que si les requêtes passent par la vérification des secrets (`configmagic-server guard` ou sa porte d'entrée).
FILEEDIT = os.environ.get("ACCES_FILEEDIT_GLOB", "").strip()
NOM = re.compile(r"^[a-z0-9][a-z0-9-]{1,30}[a-z0-9]$")
COURRIEL = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._+-]*@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$")
RESERVES = {"admin", "oauth2", "ping", "static", "doc", "index", "login", "logout", "xfer", "mes-depots", "nouveau", "projets", "fossil", "robots", "favicon"}


def ecrire(chemin, texte):
    d = os.path.dirname(chemin)
    fd, tmp = tempfile.mkstemp(dir=d, prefix=".tmp-")
    with os.fdopen(fd, "w", encoding="utf-8") as fh:
        fh.write(texte)
    os.chmod(tmp, 0o660)
    os.rename(tmp, chemin)


def ajouter_a_la_porte(courriel):
    if not HOTES:
        return
    try:
        with open(HOTES, encoding="utf-8") as f:
            actuel = f.read()
    except FileNotFoundError:
        actuel = ""
    if courriel in (l.strip().lower() for l in actuel.splitlines()):
        return
    if actuel and not actuel.endswith("\n"):
        actuel += "\n"
    ecrire(HOTES, actuel + courriel + "\n")


def creer(rec):
    nom = str(rec.get("nom", ""))
    courriel = str(rec.get("courriel", "")).strip().lower()
    if not NOM.match(nom) or nom in RESERVES:
        return "nom invalide"
    if not COURRIEL.match(courriel):
        return "adresse invalide"
    depot = os.path.join(NOUVEAUX, nom + ".fossil")
    if os.path.lexists(depot):
        return "le dépôt existe déjà"
    os.umask(0o002)
    r = subprocess.run([FOSSIL, "new", "--admin-user", courriel, depot], stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=120)
    if r.returncode != 0 or not os.path.isfile(depot):
        detail = " ".join((r.stderr or r.stdout or "").split())[:200]  # court, pour le diagnostic (le fichier est lisible par les administrateurs seulement)
        return "fossil new a échoué (code %s): %s" % (r.returncode, detail)
    os.chmod(depot, 0o660)  # SQLite crée le fichier en 0644 quelle que soit l'umask: le serveur Fossil (utilisateur fossil, même groupe) doit pouvoir y écrire
    # visibilité (même modèle que la session ConfigMagic, internal/adminsrv/visibility.go): « private » = ni nobody ni anonymous n'ont de droits (un nouveau dépôt leur donne
    # la lecture par défaut); « protected » = idem + la liste est ouverte à toute personne identifiée (`*@*`); « public » = nobody lit (gjhorz), anonymous sans droits.
    vis = str(rec.get("visibilite", "private"))
    if vis not in ("private", "protected", "public"):
        vis = "private"
    droits = {"nobody": "gjhorz" if vis == "public" else "", "anonymous": ""}
    for u, caps in droits.items():
        r2 = subprocess.run([FOSSIL, "user", "capabilities", u, caps, "-R", depot], stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=60)
        if r2.returncode != 0:
            return "droits de %s: échec (code %s)" % (u, r2.returncode)
    # la recherche de Fossil est désactivée dans un nouveau dépôt; sans elle on ne retrouve rien (Fossil ne montre que ce que la personne a le droit de lire)
    subprocess.run([FOSSIL, "fts-config", "enable", "check-in", "document", "ticket", "wiki", "technote", "forum", "-R", depot], stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=60)
    # contenu de départ (facultatif): un échec ici ne défait pas le projet, il reste seulement vide
    modele = str(rec.get("modele", ""))
    if CONFIGMAGIC and re.match(r"^[a-z]{1,20}$", modele):
        langue = str(rec.get("langue", "fr"))
        r4 = subprocess.run([CONFIGMAGIC, "template", "--repo", depot, "--user=" + courriel, "--name=" + nom, "--description=" + str(rec.get("description", ""))[:300],
                             "--lang", langue if langue in ("en", "fr", "ru") else "fr", "--template", modele],
                            stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=120, env={**os.environ, "CONFIGMAGIC_FOSSIL": FOSSIL})
        if r4.returncode != 0:
            print("modèle %s pour %s: %s" % (modele, nom, " ".join(r4.stderr.split())[:200]), file=sys.stderr)
    if FILEEDIT:  # réglage local au serveur, non synchronisé
        r3 = subprocess.run([FOSSIL, "settings", "fileedit-glob", FILEEDIT, "-R", depot], stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=60)
        if r3.returncode != 0:
            return "fileedit-glob: échec (code %s)" % r3.returncode
    liste = os.path.join(EMAILS, PREFIXE + nom + ".txt")
    if not os.path.lexists(liste):
        ecrire(liste, courriel + "\n" + ("*@*\n" if vis == "protected" else ""))
    ajouter_a_la_porte(courriel)
    return None


def main():
    d = os.path.join(DATA, "projets")
    try:
        noms = sorted(n for n in os.listdir(d) if n.endswith(".json"))
    except OSError:
        return 0
    echecs = 0
    for n in noms:
        chemin = os.path.join(d, n)
        try:
            with open(chemin, encoding="utf-8") as f:
                rec = json.load(f)
        except (OSError, ValueError):
            continue
        if rec.get("statut") != "accepte":
            continue
        try:
            erreur = creer(rec)
        except Exception as e:  # une demande en échec ne bloque pas les suivantes
            erreur = "exception: %s" % type(e).__name__
        rec["statut"] = "erreur" if erreur else "cree"
        rec["traite_le"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        if erreur:
            rec["erreur"] = erreur
            echecs += 1
        ecrire(chemin, json.dumps(rec, ensure_ascii=False))
        print("projet %s: %s" % (rec.get("nom", "?"), erreur or "créé"), flush=True)
    return 1 if echecs else 0


if __name__ == "__main__":
    sys.exit(main())
