#!/usr/bin/env python3
"""Page « demander l'accès » (hub.configmagic.com/access), derrière une connexion Keycloak (n'importe quel compte).

La personne, connectée, choisit un projet existant et peut laisser un court message; la demande est écrite dans un fichier JSON
(ACCES_DATA/demandes/*.json, statut « attente »). Rien n'est ajouté à une liste ici: un administrateur du projet valide
depuis le site d'administration. AUCUN courriel n'est envoyé.

Sécurité: l'adresse vient UNIQUEMENT de l'en-tête X-Forwarded-Email, posé par le nginx de devant (jamais lu depuis le client);
le service n'écoute que sur 127.0.0.1. Le projet doit exister (dépôts sous ACCES_DEPOTS, trois niveaux au plus);
au plus MAX_ATTENTE_PAR_PERSONNE demandes en attente par personne, MAX_ATTENTE au total; message de MAX_MSG caractères."""
import html, json, os, re, secrets, sqlite3, sys, tempfile, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, quote, urlparse

DEPOTS = os.environ["ACCES_DEPOTS"]
DATA = os.environ["ACCES_DATA"]
PUBLIC = os.environ.get("ACCES_PUBLIC", "")  # https://hub.configmagic.com/access (contrôle de l'Origin)
PORT = int(os.environ.get("ACCES_PORT", "8093"))
EMAILS = os.environ.get("ACCES_EMAILS", "")  # dossier des listes par projet (<projet avec / écrit ~>.txt), comme le site d'administration
ADMINS = [x for x in os.environ.get("ACCES_ADMINS", "").split(":") if x]  # fichiers d'adresses des administrateurs globaux (voient tous les dépôts)
NOUVEAUX = os.environ.get("ACCES_NOUVEAUX", "")  # dossier où naissent les nouveaux dépôts (<nom>.fossil); vide: création de projets désactivée
PREFIXE_LISTE = os.environ.get("ACCES_PREFIXE_LISTE", "")  # préfixe du fichier de liste d'un nouveau projet (ex. « fossil~ » pour l'hôte dossier hub.configmagic.com)
NOM_PROJET = re.compile(r"^[a-z0-9][a-z0-9-]{1,30}[a-z0-9]$")
RESERVES = {"admin", "oauth2", "ping", "static", "doc", "index", "login", "logout", "xfer", "mes-depots", "nouveau", "projets", "fossil", "robots", "favicon"}
VISIBILITES = ("private", "protected", "public")
MODELES = ("", "servers", "estate", "operations", "client", "office") if os.environ.get("ACCES_MODELES") == "1" else ("",)  # contenus de départ (templates/ dans les sources); il faut ACCES_CONFIGMAGIC au service de création
MAX_DESC, MAX_PROJETS_PAR_PERSONNE, MAX_PROJETS = 300, 3, 200
NOM = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._-]*$")
COURRIEL = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._+-]*@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$")
HOTE = re.compile(r"^[a-z0-9][a-z0-9.-]{0,253}$")
PREFIXE = re.compile(r"^[A-Za-z0-9._~/-]{1,100}$")
MAX_MSG, MAX_ATTENTE_PAR_PERSONNE, MAX_ATTENTE = 500, 5, 2000

T = {
    "fr": {"titre": "Demander l'accès", "connecte": "Connecté en tant que", "projet": "Projet", "message": "Message (facultatif, 500 caractères)",
           "envoyer": "Envoyer la demande", "ok": "Votre demande est enregistrée. Un administrateur du projet la traitera; vous n'avez rien d'autre à faire.",
           "deja": "Vous avez déjà une demande en attente pour ce projet.", "trop": "Trop de demandes en attente. Réessayez plus tard.",
           "inconnu": "Projet inconnu.", "requis": "Choisissez un projet.", "refus": "Requête refusée.", "aucun": "Aucun projet n'est disponible.",
           "sortir": "Se déconnecter", "mes": "Mes dépôts", "mes_vide": "Votre adresse n'est sur la liste d'aucun dépôt de cet hôte.",
           "mes_demande": "Demander l'accès à un dépôt", "mes_intro": "Les dépôts auxquels votre adresse donne accès:",
           "np_titre": "Nouveau projet", "np_nom": "Nom du projet (minuscules, chiffres et tirets, 3 à 32 caractères)", "np_desc": "À quoi servira-t-il ? (facultatif, 300 caractères)",
           "np_envoyer_admin": "Créer le projet", "np_envoyer": "Demander la création",
           "np_ok_admin": "Projet accepté: il sera créé dans les minutes qui viennent, et vous en serez l'administrateur.", "np_ok": "Votre demande de projet est enregistrée. Un administrateur la traitera.",
           "np_nom_mauvais": "Nom invalide: 3 à 32 caractères, minuscules, chiffres et tirets, sans tiret au début ni à la fin.", "np_reserve": "Ce nom est réservé.",
           "np_pris": "Ce nom est déjà pris ou demandé.", "np_trop": "Trop de demandes de projet en attente.", "np_off": "La création de projets n'est pas activée ici.",
           "np_mod": "Commencer avec", "np_mod_": "Rien : un projet vide", "np_mod_servers": "Serveurs et services", "np_mod_estate": "Ordinateurs et abonnements", "np_mod_operations": "Exploitation informatique", "np_mod_client": "Un client", "np_mod_office": "Une association ou un petit bureau",
           "np_lien": "Créer ou demander un projet", "np_court": "Créer un projet", "vis_public": "Public", "vis_protected": "Protégé", "vis_private": "Privé", "vis_verifier": "Droits à vérifier", "np_vis": "Visibilité", "np_vis_private": "Privé: seules les personnes de la liste du projet", "np_vis_protected": "Protégé: visible de tous, ouvert aux seules personnes de la liste", "np_vis_public": "Public: lecture ouverte (droits publics de Fossil)", "np_vis_inconnue": "Visibilité inconnue.", "pj_titre": "Demandes de projets", "pj_vide": "Aucune demande de projet en attente.",
           "pj_accepter": "Accepter", "pj_refuser": "Refuser", "pj_fait": "Décision enregistrée.", "pj_inconnue": "Demande introuvable ou déjà traitée.", "pj_interdit": "Réservé aux administrateurs."},
    "en": {"titre": "Ask for access", "connecte": "Signed in as", "projet": "Project", "message": "Message (optional, 500 characters)",
           "envoyer": "Send request", "ok": "Your request is recorded. A project administrator will handle it; nothing more is needed from you.",
           "deja": "You already have a pending request for this project.", "trop": "Too many pending requests. Try again later.",
           "inconnu": "Unknown project.", "requis": "Choose a project.", "refus": "Request refused.", "aucun": "No project is available.",
           "sortir": "Sign out", "mes": "My repositories", "mes_vide": "Your address is not on the list of any repository on this host.",
           "mes_demande": "Request access to a repository", "mes_intro": "The repositories your address gives access to:",
           "np_titre": "New project", "np_nom": "Project name (lowercase letters, digits and hyphens, 3 to 32 characters)", "np_desc": "What will it be used for? (optional, 300 characters)",
           "np_envoyer_admin": "Create the project", "np_envoyer": "Request creation",
           "np_ok_admin": "Project accepted: it will be created within minutes, and you will be its administrator.", "np_ok": "Your project request is recorded. An administrator will handle it.",
           "np_nom_mauvais": "Invalid name: 3 to 32 characters, lowercase letters, digits and hyphens, no hyphen at the start or end.", "np_reserve": "This name is reserved.",
           "np_pris": "This name is already taken or requested.", "np_trop": "Too many pending project requests.", "np_off": "Project creation is not enabled here.",
           "np_mod": "Start with", "np_mod_": "Nothing: an empty project", "np_mod_servers": "Servers and services", "np_mod_estate": "Computers and subscriptions", "np_mod_operations": "IT operations", "np_mod_client": "A client", "np_mod_office": "An association or small office",
           "np_lien": "Create or request a project", "np_court": "New project", "vis_public": "Public", "vis_protected": "Protected", "vis_private": "Private", "vis_verifier": "Rights to check", "np_vis": "Visibility", "np_vis_private": "Private: only the people on the project's list", "np_vis_protected": "Protected: everyone sees it, only the people on its list open it", "np_vis_public": "Public: open reading (Fossil's public rights)", "np_vis_inconnue": "Unknown visibility.", "pj_titre": "Project requests", "pj_vide": "No pending project requests.",
           "pj_accepter": "Accept", "pj_refuser": "Refuse", "pj_fait": "Decision recorded.", "pj_inconnue": "Request not found or already handled.", "pj_interdit": "Administrators only."},
}


def langue(h):
    return "en" if h.headers.get("Accept-Language", "").lower().startswith("en") else "fr"


def projets():
    """Noms des projets: chemins relatifs sans .fossil, trois niveaux au plus, parties simples, liens symboliques ignorés."""
    out = []

    def parcours(dossier, prefixe, niveau):
        try:
            entrees = sorted(os.scandir(dossier), key=lambda e: e.name)
        except OSError:
            return
        for e in entrees:
            if e.is_symlink() or not NOM.match(e.name.removesuffix(".fossil") if e.name.endswith(".fossil") else e.name):
                continue
            if e.is_file(follow_symlinks=False) and e.name.endswith(".fossil"):
                out.append(prefixe + e.name[: -len(".fossil")])
            elif e.is_dir(follow_symlinks=False) and niveau < 2:
                parcours(e.path, prefixe + e.name + "/", niveau + 1)

    parcours(DEPOTS, "", 0)
    return out[:5000]


def _lignes(chemin):
    try:
        with open(chemin, encoding="utf-8", errors="replace") as f:
            return [l.strip().lower() for l in f if l.strip() and not l.lstrip().startswith("#")]
    except OSError:
        return []


def mes_depots(courriel, prefixe):
    """Projets de l'hôte (nom commençant par prefixe) dont la liste contient l'adresse; tous pour un administrateur global."""
    admin = any(courriel in _lignes(f) for f in ADMINS)
    res = []
    for p in projets():
        if not p.startswith(prefixe):
            continue
        if admin or (EMAILS and courriel in _lignes(os.path.join(EMAILS, p.replace("/", "~") + ".txt"))):
            res.append(p)
    return res


def visibilite(p):
    """public / protected / private / verifier (None si le dépôt est illisible), lu dans le dépôt Fossil et sa liste.
    public = `nobody` a exactement gjhorz et `anonymous` rien; sinon, si nobody ou anonymous a des droits: « verifier »;
    sinon protégé si la liste du projet contient `*@*`, privé sinon (définitions convenues)."""
    try:
        con = sqlite3.connect("file:" + quote(os.path.join(DEPOTS, p + ".fossil")) + "?mode=ro&immutable=1", uri=True, timeout=1)
        try:
            caps = dict(con.execute("SELECT login, cap FROM user WHERE login IN ('nobody','anonymous')").fetchall())
        finally:
            con.close()
    except (sqlite3.Error, OSError):
        return None
    nobody, anon = caps.get("nobody") or "", caps.get("anonymous") or ""
    if nobody in ("gjhorz", "gjhorz2") and not anon:
        return "public"
    if nobody or anon:
        return "verifier"
    if EMAILS and "*@*" in _lignes(os.path.join(EMAILS, p.replace("/", "~") + ".txt")):
        return "protected"
    return "private"


def en_attente():
    d = os.path.join(DATA, "demandes")
    res = []
    try:
        for n in os.listdir(d):
            if n.endswith(".json"):
                try:
                    with open(os.path.join(d, n), encoding="utf-8") as f:
                        j = json.load(f)
                    if j.get("statut") == "attente":
                        res.append(j)
                except (OSError, ValueError):
                    pass
    except OSError:
        pass
    return res


def est_admin(courriel):
    return any(courriel in _lignes(f) for f in ADMINS)


def dossier_projets():
    return os.path.join(DATA, "projets")


def demandes_projets():
    """Toutes les demandes de projet (JSON dans DATA/projets), la plus ancienne d'abord."""
    res = []
    try:
        for n in sorted(os.listdir(dossier_projets())):
            if n.endswith(".json"):
                try:
                    with open(os.path.join(dossier_projets(), n), encoding="utf-8") as f:
                        j = json.load(f)
                    j["_fichier"] = n
                    res.append(j)
                except (OSError, ValueError):
                    pass
    except OSError:
        pass
    return res


def nom_pris(nom):
    if os.path.exists(os.path.join(NOUVEAUX, nom + ".fossil")):
        return True
    return any(j.get("nom") == nom and j.get("statut") in ("attente", "accepte", "cree") for j in demandes_projets())


def nom_pris_hors(rec):
    """Au moment d'accepter une demande: le dépôt existe-t-il déjà, ou une AUTRE demande acceptée/créée porte-t-elle ce nom ?"""
    nom = rec.get("nom", "")
    if os.path.exists(os.path.join(NOUVEAUX, nom + ".fossil")):
        return True
    return any(j.get("nom") == nom and j.get("id") != rec.get("id") and j.get("statut") in ("accepte", "cree") for j in demandes_projets())


def ecrire_json(dossier, fichier, rec):
    os.makedirs(dossier, exist_ok=True)
    fd, tmp = tempfile.mkstemp(dir=dossier, prefix=".tmp-")
    with os.fdopen(fd, "w", encoding="utf-8") as fh:
        json.dump(rec, fh, ensure_ascii=False)
    os.chmod(tmp, 0o660)
    os.rename(tmp, os.path.join(dossier, fichier))


# Même habillage que le site d'administration et les pages de la porte (session ConfigMagic): une seule feuille, sans script, rien de téléchargé.
CSS = (":root{--bg:#f6f7f9;--fg:#1b1f24;--muted:#667085;--card:#fff;--line:#dde1e7;--accent:#5b3fd1;--bad:#b42318;color-scheme:light dark;font:16px/1.45 system-ui,sans-serif}"
       "@media (prefers-color-scheme:dark){:root{--bg:#14161a;--fg:#e8eaed;--muted:#9aa3b2;--card:#1e2127;--line:#2f343c;--accent:#7357e4;--bad:#f97066}}"
       "*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--fg)}main{max-width:72rem;margin:0 auto;padding:1rem}main>*{max-width:40rem}"
       "h1{font-size:1.25rem;margin:.5rem 0}a{color:var(--accent)}"
       "@media (prefers-color-scheme:dark){a,a:visited{color:#b9aef7}}"
       ":focus-visible{outline:3px solid #f5b400;outline-offset:2px}.muted{color:var(--muted)}"
       "ul,ul.list{list-style:none;padding:0;margin:1rem 0;display:flex;flex-direction:column;gap:8px}"
       "ul li{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:10px 12px}"
       ".m{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:10px 12px}"
       "label{display:block;margin:1rem 0 .25rem;color:var(--muted);font-size:.9rem}"
       "input,select,textarea,button{font:inherit;min-height:44px;padding:8px 12px;border:1px solid var(--line);border-radius:8px;background:var(--card);color:var(--fg);width:100%}"
       "button{background:var(--accent);border-color:var(--accent);color:#fff;margin-top:1rem;cursor:pointer}"
       ".haut{font-size:.9rem;color:var(--muted)}.haut a{margin-right:.6rem}")
# Page de départ « Mes dépôts »
MES_DEPOTS_URL = "https://hub.configmagic.com/"


# Haut de page commun à tous les sites (barre violette et titre): le MÊME texte que `Bar` dans internal/pagestyle/pagestyle.go (un test le vérifie).
BARRE_CSS = ":root{--bar:#2e1f7a;--head:#4a32b0;--green:#2ea043}@media (prefers-color-scheme:dark){:root{--bar:#1d1350;--head:#2e1f7a}}.cm-bar,.cm-head{color:#fff;padding:.4rem max(1rem,calc(50% - 35rem));display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:.2rem 1rem;line-height:1.4}.cm-bar{background:var(--bar);font-size:.9rem;padding-top:max(.4rem,env(safe-area-inset-top))}.cm-bar a,.cm-bar b,.cm-bar a:visited{color:#e0d9ff;text-decoration:none;font-weight:400}.cm-bar a:hover{color:#fff;text-decoration:underline}.cm-bar a.cm-brand,.cm-bar a.cm-brand:visited{display:flex;align-items:center;gap:.5rem;color:#fff;font-size:1.05rem;font-weight:700}.cm-brand img{display:block;width:38px;height:30px;filter:none}.cm-bar nav{display:flex;flex-wrap:wrap;margin:0 -.6rem;min-height:0;overflow:hidden}.cm-bar nav>*{padding:.3rem .6rem;margin-inline-start:-1px}.cm-bar nav a:focus-visible{outline-offset:-3px}.cm-bar nav>*+*{border-inline-start:1px solid #6a5bb5}.cm-bar nav b,.cm-bar nav b a,.cm-bar nav b a:visited{color:#fff;font-weight:700}.cm-head{background:var(--head);padding-top:.8rem;padding-bottom:.8rem}.cm-head,.cm-line{border-bottom:3px solid var(--green)}.cm-head h1{margin:0;font-size:1.4rem;font-weight:600;line-height:1.3;color:#fff}.cm-head button{background:transparent;color:#fff;border-color:#9d8fe6}.cm-head button.on{background:#fff;color:#2e1f7a;border-color:#fff}.cm-bar.cm-foot{justify-content:center;margin-top:1.5rem;padding-bottom:max(.4rem,env(safe-area-inset-bottom))}"
CSS += BARRE_CSS
LOGO = "data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9Ii0xOCAxNTQgMzQxIDI3MCIgcm9sZT0iaW1nIiBhcmlhLWxhYmVsbGVkYnk9InQiPjx0aXRsZSBpZD0idCI+VGhlIGNhdDwvdGl0bGU+PGRlZnM+CiAgICA8bGluZWFyR3JhZGllbnQgaWQ9InNreSIgeDE9IjAiIHkxPSIwIiB4Mj0iMCIgeTI9IjEiPgogICAgICA8c3RvcCBvZmZzZXQ9IjAiIHN0b3AtY29sb3I9IiM4ZmQzZmYiPjwvc3RvcD48c3RvcCBvZmZzZXQ9IjAuNyIgc3RvcC1jb2xvcj0iI2Q2ZjBmZiI+PC9zdG9wPjxzdG9wIG9mZnNldD0iMSIgc3RvcC1jb2xvcj0iI2ZmZjRjZiI+PC9zdG9wPgogICAgPC9saW5lYXJHcmFkaWVudD4KICAgIDxyYWRpYWxHcmFkaWVudCBpZD0iZ2xvdyIgY3g9IjAuNSIgY3k9IjAuNSIgcj0iMC41Ij4KICAgICAgPHN0b3Agb2Zmc2V0PSIwIiBzdG9wLWNvbG9yPSIjZmZmNmMyIiBzdG9wLW9wYWNpdHk9Ii45NSI+PC9zdG9wPjxzdG9wIG9mZnNldD0iMSIgc3RvcC1jb2xvcj0iI2ZmZDU0YSIgc3RvcC1vcGFjaXR5PSIwIj48L3N0b3A+CiAgICA8L3JhZGlhbEdyYWRpZW50PgogICAgPGNsaXBQYXRoIGlkPSJjYXJkIj48cmVjdCB3aWR0aD0iNTEyIiBoZWlnaHQ9IjUxMiIgcng9IjEwNCI+PC9yZWN0PjwvY2xpcFBhdGg+CiAgPC9kZWZzPjxnIHRyYW5zZm9ybT0idHJhbnNsYXRlKDEyMCAzMzApIj4KICAgICAgPCEtLSBmbG93aW5nIGdyZXkgY2xvYWsgLS0+CiAgICAgIDxwYXRoIGQ9Ik0tMzQgLTMwIFEtOTYgLTM2IC0xMjggLTQgUS0xMDAgMCAtMTEyIDI2IFEtNzggMTQgLTY0IDM0IFEtNDAgMjQgLTIyIDM2IFEtNiAtMiAtMzQgLTMweiIgZmlsbD0iIzZkNzU5MCIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiPjwvcGF0aD4KICAgICAgPCEtLSB0YWlsIC0tPgogICAgICA8cGF0aCBkPSJNLTcwIDIwIFEtMTEyIDEwIC0xMDQgLTM4IFEtMTAwIC02MiAtNzYgLTY0IiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMTYiIGZpbGw9Im5vbmUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCI+PC9wYXRoPgogICAgICA8cGF0aCBkPSJNLTcwIDIwIFEtMTEyIDEwIC0xMDQgLTM4IFEtMTAwIC02MiAtNzYgLTY0IiBzdHJva2U9IiNhZWI1YzYiIHN0cm9rZS13aWR0aD0iMTAiIGZpbGw9Im5vbmUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCI+PC9wYXRoPgogICAgICA8cGF0aCBkPSJNLTcwIC03NiBsNCAxMiAxMiA0IC0xMiA0IC00IDEyIC00IC0xMiAtMTIgLTQgMTIgLTR6IiBmaWxsPSIjZmZlMjdhIj48L3BhdGg+CiAgICAgIDwhLS0gYmFjayBsZWdzIC0tPgogICAgICA8ZyBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMTUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCIgZmlsbD0ibm9uZSI+PHBhdGggZD0iTS00NCAyOCBsLTM0IDMwIj48L3BhdGg+PHBhdGggZD0iTS0yMCAzNCBsLTIwIDM2Ij48L3BhdGg+PC9nPgogICAgICA8ZyBzdHJva2U9IiNhZWI1YzYiIHN0cm9rZS13aWR0aD0iOSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIiBmaWxsPSJub25lIj48cGF0aCBkPSJNLTQ0IDI4IGwtMzQgMzAiPjwvcGF0aD48cGF0aCBkPSJNLTIwIDM0IGwtMjAgMzYiPjwvcGF0aD48L2c+CiAgICAgIDwhLS0gYm9keSAtLT4KICAgICAgPHBhdGggZD0iTS03NiA4IFEtNzAgLTM0IC0xMCAtMzQgUTUwIC0zNiA2MiA0IFE2NiA0MCAyMCA0NiBRLTQwIDU0IC03NiA4eiIgZmlsbD0iI2FlYjVjNiIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiPjwvcGF0aD4KICAgICAgPHBhdGggZD0iTS0zMCAtMzAgcTYgMTAgMCAyMiBNLTggLTM0IHE2IDEwIDAgMjIgTTE0IC0zNCBxNiAxMCAwIDIyIiBzdHJva2U9IiM4YTkyYTgiIHN0cm9rZS13aWR0aD0iNSIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgIDxwYXRoIGQ9Ik0tOCAzMCBRMzAgMzggNTYgMTQgUTUwIDQ0IDE0IDQ2IFEtMTQgNDYgLTggMzB6IiBmaWxsPSIjZWVmMGY3Ij48L3BhdGg+CiAgICAgIDwhLS0gZnJvbnQgbGVncyAtLT4KICAgICAgPGcgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjE2IiBzdHJva2UtbGluZWNhcD0icm91bmQiIGZpbGw9Im5vbmUiPjxwYXRoIGQ9Ik00MCAyOCBsMzQgMjIiPjwvcGF0aD48cGF0aCBkPSJNMjYgMzQgbDE0IDQwIj48L3BhdGg+PC9nPgogICAgICA8ZyBzdHJva2U9IiNhZWI1YzYiIHN0cm9rZS13aWR0aD0iOSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIiBmaWxsPSJub25lIj48cGF0aCBkPSJNNDAgMjggbDM0IDIyIj48L3BhdGg+PHBhdGggZD0iTTI2IDM0IGwxNCA0MCI+PC9wYXRoPjwvZz4KICAgICAgPGNpcmNsZSBjeD0iNzYiIGN5PSI1MiIgcj0iOCIgZmlsbD0iI2VlZjBmNyIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjMiPjwvY2lyY2xlPgogICAgICA8Y2lyY2xlIGN4PSI0MCIgY3k9Ijc2IiByPSI4IiBmaWxsPSIjZWVmMGY3IiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMyI+PC9jaXJjbGU+CiAgICAgIDxnIHRyYW5zZm9ybT0idHJhbnNsYXRlKDQ4IC00NCkiPgogICAgICAgIDwhLS0gZWFycyAtLT4KICAgICAgICA8cGF0aCBkPSJNLTQyIC0yIEwtNDAgLTQ2IEwtMTQgLTI0eiIgZmlsbD0iI2FlYjVjNiIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiPjwvcGF0aD4KICAgICAgICA8cGF0aCBkPSJNNDIgLTIgTDQwIC00NiBMMTQgLTI0eiIgZmlsbD0iI2FlYjVjNiIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiPjwvcGF0aD4KICAgICAgICA8cGF0aCBkPSJNLTM3IC0xMiBMLTM2IC0zNiBMLTIyIC0yNHogTTM3IC0xMiBMMzYgLTM2IEwyMiAtMjR6IiBmaWxsPSIjZjJhNmJkIj48L3BhdGg+CiAgICAgICAgPGVsbGlwc2UgY3g9IjAiIGN5PSI4IiByeD0iNDAiIHJ5PSIzNCIgZmlsbD0iI2FlYjVjNiIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiPjwvZWxsaXBzZT4KICAgICAgICA8cGF0aCBkPSJNLTEyIC0yMCBxNCA4IDAgMTQgTTAgLTIyIHE0IDggMCAxNCBNMTIgLTIwIHE0IDggMCAxNCIgc3Ryb2tlPSIjOGE5MmE4IiBzdHJva2Utd2lkdGg9IjQiIGZpbGw9Im5vbmUiIHN0cm9rZS1saW5lY2FwPSJyb3VuZCI+PC9wYXRoPgogICAgICAgIDxlbGxpcHNlIGN4PSIwIiBjeT0iMjAiIHJ4PSIyMiIgcnk9IjE1IiBmaWxsPSIjZWVmMGY3Ij48L2VsbGlwc2U+CiAgICAgICAgPCEtLSBleWVzIC0tPgogICAgICAgIDxlbGxpcHNlIGN4PSItMTYiIGN5PSI2IiByeD0iOSIgcnk9IjEwIiBmaWxsPSIjZThmZjdhIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMi42Ij48L2VsbGlwc2U+CiAgICAgICAgPGVsbGlwc2UgY3g9IjE2IiBjeT0iNiIgcng9IjkiIHJ5PSIxMCIgZmlsbD0iI2U4ZmY3YSIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjIuNiI+PC9lbGxpcHNlPgogICAgICAgIDxlbGxpcHNlIGN4PSItMTMiIGN5PSI2IiByeD0iMyIgcnk9IjgiIGZpbGw9IiMxYjEwMzAiPjwvZWxsaXBzZT48ZWxsaXBzZSBjeD0iMTkiIGN5PSI2IiByeD0iMyIgcnk9IjgiIGZpbGw9IiMxYjEwMzAiPjwvZWxsaXBzZT4KICAgICAgICA8IS0tIGJ1c2h5IHdoaXRlIGV5ZWJyb3dzIC0tPgogICAgICAgIDxwYXRoIGQ9Ik0tMzIgLTYgUS0yMiAtMjIgLTQgLTggUS0xNiAtMTIgLTMyIC02eiBNMzIgLTYgUTIyIC0yMiA0IC04IFExNiAtMTIgMzIgLTZ6IiBmaWxsPSIjZmZmIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMi42IiBzdHJva2UtbGluZWpvaW49InJvdW5kIj48L3BhdGg+CiAgICAgICAgPHBhdGggZD0iTS00IDE2IGg4IGwtNCA1eiIgZmlsbD0iI2ZmN2FhMiI+PC9wYXRoPgogICAgICAgIDwhLS0gbG9uZyB3aGl0ZSB3aGlza2VycyB0aGF0IEFSRSB0aGUgYmVhcmQgLS0+CiAgICAgICAgPGcgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIiB0cmFuc2Zvcm09InRyYW5zbGF0ZSgwIDE4KSBzY2FsZSguODYgLjY2KSB0cmFuc2xhdGUoMCAtMTgpIj4KICAgICAgICAgIDxnIHN0cm9rZT0iIzJmMzM1MCIgc3Ryb2tlLXdpZHRoPSI3LjUiPjxwYXRoIGQ9Ik0tMjQgMTggQy01MiAzMCAtNDYgNjIgLTM0IDc4IEMtMzAgODQgLTI2IDg4IC0yOCA5NCI+PC9wYXRoPjxwYXRoIGQ9Ik0tMTggMjAgQy00MCA0MCAtMzAgNzAgLTIwIDg0IEMtMTYgOTIgLTE4IDk4IC0xNCAxMDQiPjwvcGF0aD48cGF0aCBkPSJNMTggMjAgQzM4IDQwIDMwIDcwIDIyIDg0IEMxOCA5MiAyMiA5OCAxOCAxMDQiPjwvcGF0aD48cGF0aCBkPSJNMjQgMTggQzUyIDMwIDQ2IDYyIDM0IDc4IEMzMCA4NCAzNCA4OCAzMCA5NCI+PC9wYXRoPjxwYXRoIGQ9Ik0tMjIgMTQgQy01MCAxMiAtNjAgMjIgLTY2IDQwIj48L3BhdGg+PHBhdGggZD0iTTIyIDE0IEM1MCAxMiA2MCAyMiA2NiA0MCI+PC9wYXRoPjxwYXRoIGQ9Ik0tMjIgMTkgQy01MiAyNCAtNjIgMzggLTY2IDU2Ij48L3BhdGg+PHBhdGggZD0iTTIyIDE5IEM1MiAyNCA2MiAzOCA2NiA1NiI+PC9wYXRoPjwvZz4KICAgICAgICAgIDxnIHN0cm9rZT0iI2ZiZmNmZiIgc3Ryb2tlLXdpZHRoPSI0Ij48cGF0aCBkPSJNLTI0IDE4IEMtNTIgMzAgLTQ2IDYyIC0zNCA3OCBDLTMwIDg0IC0yNiA4OCAtMjggOTQiPjwvcGF0aD48cGF0aCBkPSJNLTE4IDIwIEMtNDAgNDAgLTMwIDcwIC0yMCA4NCBDLTE2IDkyIC0xOCA5OCAtMTQgMTA0Ij48L3BhdGg+PHBhdGggZD0iTTE4IDIwIEMzOCA0MCAzMCA3MCAyMiA4NCBDMTggOTIgMjIgOTggMTggMTA0Ij48L3BhdGg+PHBhdGggZD0iTTI0IDE4IEM1MiAzMCA0NiA2MiAzNCA3OCBDMzAgODQgMzQgODggMzAgOTQiPjwvcGF0aD48cGF0aCBkPSJNLTIyIDE0IEMtNTAgMTIgLTYwIDIyIC02NiA0MCI+PC9wYXRoPjxwYXRoIGQ9Ik0yMiAxNCBDNTAgMTIgNjAgMjIgNjYgNDAiPjwvcGF0aD48cGF0aCBkPSJNLTIyIDE5IEMtNTIgMjQgLTYyIDM4IC02NiA1NiI+PC9wYXRoPjxwYXRoIGQ9Ik0yMiAxOSBDNTIgMjQgNjIgMzggNjYgNTYiPjwvcGF0aD48L2c+CiAgICAgICAgICAgICAgICAgIDwvZz4KICAgICAgICA8cGF0aCBkPSJNLTEyIDI4IHE2IDYgMTIgMCBxNiA2IDEyIDAiIHN0cm9rZT0iIzJmMzM1MCIgc3Ryb2tlLXdpZHRoPSIzIiBmaWxsPSJub25lIiBzdHJva2UtbGluZWNhcD0icm91bmQiPjwvcGF0aD4KICAgICAgICA8IS0tIHRhbGwgcmVkLWFuZC13aGl0ZSBzdHJpcGVkIGhhdCwgd2l0aCBhIGJyaW0gLS0+CiAgICAgICAgPGNsaXBQYXRoIGlkPSJoYXRib2R5Ij48cGF0aCBkPSJNLTMxIC0yMCBDLTM3IC01MCAtMzAgLTg4IC0yNSAtMTIwIEwyNSAtMTIwIEMzMSAtODggMzcgLTUwIDMxIC0yMHoiPjwvcGF0aD48L2NsaXBQYXRoPgogICAgICAgIDxnIGNsaXAtcGF0aD0idXJsKCNoYXRib2R5KSI+PHJlY3QgeD0iLTQ0IiB5PSItMTI0IiB3aWR0aD0iODgiIGhlaWdodD0iMTA2IiBmaWxsPSIjZmZmZGY2Ij48L3JlY3Q+CiAgICAgICAgICA8cmVjdCB4PSItNDQiIHk9Ii00MCIgd2lkdGg9Ijg4IiBoZWlnaHQ9IjE3IiBmaWxsPSIjZDYzYjNiIj48L3JlY3Q+PHJlY3QgeD0iLTQ0IiB5PSItNzQiIHdpZHRoPSI4OCIgaGVpZ2h0PSIxNyIgZmlsbD0iI2Q2M2IzYiI+PC9yZWN0PjxyZWN0IHg9Ii00NCIgeT0iLTEwOCIgd2lkdGg9Ijg4IiBoZWlnaHQ9IjE3IiBmaWxsPSIjZDYzYjNiIj48L3JlY3Q+PC9nPgogICAgICAgIDxwYXRoIGQ9Ik0tMzEgLTIwIEMtMzcgLTUwIC0zMCAtODggLTI1IC0xMjAgTDI1IC0xMjAgQzMxIC04OCAzNyAtNTAgMzEgLTIwIiBmaWxsPSJub25lIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iNCIgc3Ryb2tlLWxpbmVqb2luPSJyb3VuZCI+PC9wYXRoPgogICAgICAgIDxlbGxpcHNlIGN4PSIwIiBjeT0iLTEyMCIgcng9IjI1IiByeT0iNiIgZmlsbD0iI2IzMmQyZCIgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjQiPjwvZWxsaXBzZT4KICAgICAgICA8ZWxsaXBzZSBjeD0iMCIgY3k9Ii0xNyIgcng9IjU1IiByeT0iMTAiIGZpbGw9IiNkNjNiM2IiIHN0cm9rZT0iIzJmMzM1MCIgc3Ryb2tlLXdpZHRoPSI0Ij48L2VsbGlwc2U+CiAgICAgICAgPHBhdGggZD0iTS00MCAtMTUgUTAgLTggNDAgLTE1IiBzdHJva2U9IiM5YzI2MjYiIHN0cm9rZS13aWR0aD0iMyIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgIDwvZz4KICAgICAgPCEtLSBzdGFmZiB3aXRoIGEgZ2xvd2luZyBzdG9uZSAtLT4KICAgICAgPGc+CiAgICAgICAgPHBhdGggZD0iTTgwIDU2IFExMDQgMTAgMTMwIC0zNCBRMTQyIC01MiAxNTAgLTcwIiBzdHJva2U9IiMyYTE2MGEiIHN0cm9rZS13aWR0aD0iOSIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgICAgPHBhdGggZD0iTTgwIDU2IFExMDQgMTAgMTMwIC0zNCBRMTQyIC01MiAxNTAgLTcwIiBzdHJva2U9IiM4YTVhMmIiIHN0cm9rZS13aWR0aD0iNSIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgICAgPHBhdGggZD0iTTE0MiAtNTYgcS0xNCAtMTAgLTggLTI0IHE4IC0xNCAyMiAtOCBxOCA2IDIgMTQiIHN0cm9rZT0iIzJhMTYwYSIgc3Ryb2tlLXdpZHRoPSI3IiBmaWxsPSJub25lIiBzdHJva2UtbGluZWNhcD0icm91bmQiPjwvcGF0aD4KICAgICAgICA8cGF0aCBkPSJNMTQyIC01NiBxLTE0IC0xMCAtOCAtMjQgcTggLTE0IDIyIC04IHE4IDYgMiAxNCIgc3Ryb2tlPSIjOGE1YTJiIiBzdHJva2Utd2lkdGg9IjMuNCIgZmlsbD0ibm9uZSIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48L3BhdGg+CiAgICAgICAgPGNpcmNsZSBjeD0iMTUwIiBjeT0iLTg4IiByPSIzNCIgZmlsbD0idXJsKCNnbG93KSI+PC9jaXJjbGU+CiAgICAgICAgPHBhdGggZD0iTTE1MCAtMTA2IGw3IDEyIC03IDE4IC03IC0xOHoiIGZpbGw9IiNmZmY2YzIiIHN0cm9rZT0iI2ZmZDU0YSIgc3Ryb2tlLXdpZHRoPSIyLjIiIHN0cm9rZS1saW5lam9pbj0icm91bmQiPjwvcGF0aD4KICAgICAgICA8ZyBmaWxsPSIjZmZlMjdhIj48Y2lyY2xlIGN4PSIxODIiIGN5PSItMTAwIiByPSIzLjQiPjwvY2lyY2xlPjxjaXJjbGUgY3g9IjE5MCIgY3k9Ii03NiIgcj0iMi42Ij48L2NpcmNsZT48Y2lyY2xlIGN4PSIxNzQiIGN5PSItMTIyIiByPSIyLjQiPjwvY2lyY2xlPjxjaXJjbGUgY3g9IjExOCIgY3k9Ii0xMTAiIHI9IjIuNiI+PC9jaXJjbGU+PC9nPgogICAgICA8L2c+CiAgICA8L2c+PC9zdmc+Cg=="

# Barre de liens commune à tous les sites de la famille (même ordre partout): le site courant est en gras, avec un lien seulement hors de son accueil.
def barre(lang, ici="", accueil=False):
    l = "en" if lang == "en" else "fr"
    liens = (("www", f"https://www.configmagic.com/{l}/"), ("Hub", "https://hub.configmagic.com/"),
             ("Admin", "https://hub.configmagic.com/admin/"), ("Console", "https://hub.configmagic.com/console/"), ("resdigita.com", "https://resdigita.com/"))
    items = []
    for nom, url in liens:
        a = f'<a href="{html.escape(url)}">{html.escape(nom)}</a>'
        if nom == ici or (ici in ("Remote", "Public") and nom == "Hub"):
            a = f"<b>{html.escape(nom)}</b>" if accueil else f"<b>{a}</b>"
        items.append(a)
    return (f'<div class="cm-bar"><a class="cm-brand" href="https://www.configmagic.com/"><img src="{LOGO}" alt="" width="38" height="30">ConfigMagic</a>'
            f'<nav aria-label="ConfigMagic">{"".join(items)}</nav></div>')


# the version these pages belong to (the same number as internal/release/version.go: a test says so)
VERSION = "0.4.10"


def page(lang, courriel, corps, projet_choisi="", service="", titre=None, ici="Admin", accueil=True):
    t = T[lang]
    titre = titre or t["titre"]
    haut = [(t["mes"], MES_DEPOTS_URL)]
    if PUBLIC:
        haut.append((t["titre"], PUBLIC + "/"))
        if NOUVEAUX:
            haut.append((t["np_court"], PUBLIC + "/nouveau"))
    nav_haut = "".join(f'<a href="{html.escape(u)}">{html.escape(n)}</a>' for n, u in haut)
    return f"""<!doctype html><html lang="{lang}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{html.escape(titre)}</title>
<style>{CSS}</style></head>
<body>{barre(lang, ici, accueil)}<header class="cm-head"><h1>{html.escape(titre)}</h1></header><main><p class="muted">{html.escape(t['connecte'])} <b>{html.escape(courriel)}</b> · <a href="/logout">{html.escape(t['sortir'])}</a></p>
<p class="haut">{nav_haut}</p>{corps}<p class="muted"><small>ConfigMagic {VERSION}</small></p></main></body></html>"""


class H(BaseHTTPRequestHandler):
    server_version = "acces"
    sys_version = ""

    def log_message(self, fmt, *a):  # ni adresses ni requêtes dans le journal
        pass

    def _courriel(self):
        c = (self.headers.get("X-Forwarded-Email") or "").strip().lower()
        return c if COURRIEL.match(c) else None

    def _envoi(self, code, corps, ctype="text/html; charset=utf-8"):
        b = corps.encode("utf-8")
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(b)))
        self.send_header("Cache-Control", "no-store")
        self.send_header("X-Content-Type-Options", "nosniff")
        self.send_header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; form-action 'self'; frame-ancestors 'none'")
        self.send_header("Referrer-Policy", "same-origin")
        self.end_headers()
        self.wfile.write(b)

    def _formulaire(self, lang, courriel, choisi="", service="", message_ok=None, erreur=None, fixe=False, prefixe=""):
        t = T[lang]
        ps = projets()
        if prefixe:  # lien depuis la page 403 d'un hôte: seuls les projets de cet hôte
            ps = [p for p in ps if p.startswith(prefixe)]
        # a private project is named only to someone already sent to it
        ps = [p for p in ps if p == choisi or visibilite(p) != "private"]
        if fixe and choisi not in ps:
            fixe = False
        # for an administrator: the new projects waiting to be accepted
        admin = f'<p><a href="/projets">{html.escape(t["pj_titre"])}</a></p>' if NOUVEAUX and est_admin(courriel) else ""
        if not ps:
            return page(lang, courriel, f'<p class="m">{html.escape(t["aucun"])}</p>' + admin)
        opts = "".join(f'<option value="{html.escape(p)}"{" selected" if p == choisi else ""}>{html.escape(p)}</option>' for p in ps)
        etat = ""
        if message_ok:
            etat = f'<p class="m" role="status">{html.escape(message_ok)}</p>'
        elif erreur:
            etat = f'<p class="m" role="alert">{html.escape(erreur)}</p>'
        if fixe:  # lien depuis la page 403 d'UN projet: pas de liste, seulement ce projet (le serveur revérifie à l'envoi)
            champ = (f'<p><strong>{html.escape(t["projet"])}:</strong> {html.escape(choisi)}</p>'
                     f'<input type="hidden" name="projet" value="{html.escape(choisi)}"><input type="hidden" name="fixe" value="1">')
        else:
            champ = (f'<label for="p">{html.escape(t["projet"])}</label><select id="p" name="projet" required>'
                     f'<option value=""></option>{opts}</select>')
            if prefixe:
                champ += f'<input type="hidden" name="prefixe" value="{html.escape(prefixe)}">'
        corps = (f'{etat}<form method="post" action="/demander">{champ}<label for="m">{html.escape(t["message"])}</label>'
                 f'<textarea id="m" name="message" rows="4" maxlength="{MAX_MSG}"></textarea>'
                 f'<input type="hidden" name="service" value="{html.escape(service)}"><button type="submit">{html.escape(t["envoyer"])}</button></form>')
        return page(lang, courriel, corps + admin)

    def _formulaire_projet(self, lang, c, erreur=None, message_ok=None, nom="", desc="", vis="private"):
        t = T[lang]
        if not NOUVEAUX:
            return page(lang, c, f'<p class="m">{html.escape(t["np_off"])}</p>', titre=t["np_titre"], accueil=False)
        etat = ""
        if message_ok:
            etat = f'<p class="m" role="status">{html.escape(message_ok)}</p>'
        elif erreur:
            etat = f'<p class="m" role="alert">{html.escape(erreur)}</p>'
        bouton = t["np_envoyer_admin"] if est_admin(c) else t["np_envoyer"]
        corps = (f'{etat}<form method="post" action="/nouveau"><label for="n">{html.escape(t["np_nom"])}</label>'
                 f'<input id="n" name="nom" required minlength="3" maxlength="32" pattern="[a-z0-9][a-z0-9-]{{1,30}}[a-z0-9]" value="{html.escape(nom)}" style="font:inherit;width:100%;box-sizing:border-box;padding:.5rem">'
                 f'<label for="v">{html.escape(t["np_vis"])}</label><select id="v" name="visibilite">'
                 + "".join(f'<option value="{v}"{" selected" if v == vis else ""}>{html.escape(t["np_vis_" + v])}</option>' for v in VISIBILITES) + '</select>'
                 + (f'<label for="m">{html.escape(t["np_mod"])}</label><select id="m" name="modele">' + "".join(f'<option value="{m}">{html.escape(t["np_mod_" + m])}</option>' for m in MODELES) + '</select>' if len(MODELES) > 1 else '') +
                 f'<label for="d">{html.escape(t["np_desc"])}</label><textarea id="d" name="description" rows="3" maxlength="{MAX_DESC}">{html.escape(desc)}</textarea>'
                 f'<button type="submit">{html.escape(bouton)}</button></form>')
        if est_admin(c):
            corps += f'<p><a href="/projets">{html.escape(t["pj_titre"])}</a></p>'
        return page(lang, c, corps, titre=t["np_titre"], accueil=False)

    def _liste_projets(self, lang, c, message_ok=None):
        t = T[lang]
        if not NOUVEAUX or not est_admin(c):
            return page(lang, c, f'<p class="m">{html.escape(t["pj_interdit"] if NOUVEAUX else t["np_off"])}</p>', titre=t["pj_titre"], accueil=False)
        att = [j for j in demandes_projets() if j.get("statut") == "attente"]
        etat = f'<p class="m" role="status">{html.escape(message_ok)}</p>' if message_ok else ""
        if not att:
            return page(lang, c, etat + f'<p>{html.escape(t["pj_vide"])}</p>', titre=t["pj_titre"], accueil=False)
        lignes = ""
        for j in att:
            lignes += (f'<li><strong>{html.escape(str(j.get("nom", "")))}</strong> · {html.escape(str(j.get("courriel", "")))}<br>{html.escape(t.get("np_vis_" + str(j.get("visibilite", "private")), ""))}<br>{html.escape(str(j.get("description", "")))}'
                       f'<form method="post" action="/projets/decider" style="display:flex;gap:.5rem"><input type="hidden" name="id" value="{html.escape(str(j.get("id", "")))}">'
                       f'<button name="action" value="accepte">{html.escape(t["pj_accepter"])}</button><button name="action" value="refuse">{html.escape(t["pj_refuser"])}</button></form></li>')
        return page(lang, c, etat + f"<ul>{lignes}</ul>", titre=t["pj_titre"], accueil=False)

    def _post_nouveau(self, lang, c, f):
        t = T[lang]
        if not NOUVEAUX:
            return self._envoi(404, self._formulaire_projet(lang, c))
        nom = (f.get("nom", [""])[0]).strip().lower()
        desc = " ".join((f.get("description", [""])[0]).split())[:MAX_DESC]
        vis = (f.get("visibilite", ["private"])[0]).strip()
        modele = (f.get("modele", [""])[0]).strip()
        if modele not in MODELES:
            modele = ""
        if vis not in VISIBILITES:
            return self._envoi(400, self._formulaire_projet(lang, c, erreur=t["np_vis_inconnue"], nom=nom, desc=desc))
        if not NOM_PROJET.match(nom):
            return self._envoi(400, self._formulaire_projet(lang, c, erreur=t["np_nom_mauvais"], nom=nom, desc=desc))
        if nom in RESERVES:
            return self._envoi(400, self._formulaire_projet(lang, c, erreur=t["np_reserve"], nom=nom, desc=desc))
        if nom_pris(nom):
            return self._envoi(409, self._formulaire_projet(lang, c, erreur=t["np_pris"], nom=nom, desc=desc))
        admin = est_admin(c)
        recs = demandes_projets()
        att = [j for j in recs if j.get("statut") == "attente"]
        if not admin and (sum(1 for j in att if j.get("courriel") == c) >= MAX_PROJETS_PAR_PERSONNE or len(att) >= MAX_PROJETS):
            return self._envoi(429, self._formulaire_projet(lang, c, erreur=t["np_trop"], nom=nom, desc=desc))
        ident = secrets.token_hex(8)
        rec = {"id": ident, "date": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "courriel": c, "nom": nom, "description": desc, "visibilite": vis, "modele": modele, "langue": lang,
               "statut": "accepte" if admin else "attente"}  # un administrateur global crée directement; les autres demandent
        ecrire_json(dossier_projets(), f"{rec['date'].replace(':', '')}-{ident}.json", rec)
        return self._envoi(200, self._formulaire_projet(lang, c, message_ok=t["np_ok_admin"] if admin else t["np_ok"]))

    def _post_decider(self, lang, c, f):
        t = T[lang]
        if not NOUVEAUX or not est_admin(c):
            return self._envoi(403, self._liste_projets(lang, c))
        ident = (f.get("id", [""])[0]).strip()
        action = (f.get("action", [""])[0]).strip()
        if action not in ("accepte", "refuse") or not re.fullmatch(r"[0-9a-f]{16}", ident):
            return self._envoi(400, self._liste_projets(lang, c))
        for j in demandes_projets():
            if j.get("id") == ident and j.get("statut") == "attente":
                fichier = j.pop("_fichier")
                if action == "accepte" and nom_pris_hors(j):
                    return self._envoi(409, self._liste_projets(lang, c, message_ok=t["np_pris"]))
                j["statut"] = action
                j["decide_par"] = c
                j["decide_le"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
                ecrire_json(dossier_projets(), fichier, j)
                return self._envoi(200, self._liste_projets(lang, c, message_ok=t["pj_fait"]))
        return self._envoi(404, self._liste_projets(lang, c, message_ok=t["pj_inconnue"]))

    def do_GET(self):
        lang = langue(self)
        c = self._courriel()
        if not c:
            return self._envoi(401, "unauthorized", "text/plain; charset=utf-8")
        u = urlparse(self.path)
        if u.path == "/mes-depots":
            # appelé par le nginx d'un hôte de dossier (racine de hub.configmagic.com): hôte et préfixe viennent d'en-têtes posés par CE nginx
            hote = (self.headers.get("X-Accueil-Hote") or "").lower()
            prefixe = self.headers.get("X-Accueil-Prefixe") or ""
            if not HOTE.match(hote) or not PREFIXE.match(prefixe):
                return self._envoi(400, "bad request", "text/plain; charset=utf-8")
            t = T[lang]
            ds = mes_depots(c, prefixe)
            if ds:
                li = "".join(f'<li><a href="https://{html.escape(hote)}/{html.escape(d[len(prefixe):])}/">{html.escape(d[len(prefixe):])}</a>' + (f' <span class="muted">· {html.escape(t["vis_" + v])}</span>' if (v := visibilite(d)) else "") + '</li>' for d in ds)
                corps = f'<p>{html.escape(t["mes_intro"])}</p><ul class="list">{li}</ul>'
            else:
                corps = f'<p class="m">{html.escape(t["mes_vide"])}</p>'
            if PUBLIC:
                corps += f'<p><a href="{html.escape(PUBLIC)}/?prefixe={html.escape(prefixe)}">{html.escape(t["mes_demande"])}</a></p>'
            if PUBLIC and NOUVEAUX:
                corps += f'<p><a href="{html.escape(PUBLIC)}/nouveau">{html.escape(t["np_lien"])}</a></p>'
            return self._envoi(200, page(lang, c, corps, titre=t["mes"], ici="Remote"))
        if u.path == "/nouveau":
            return self._envoi(200, self._formulaire_projet(lang, c))
        if u.path == "/projets":
            return self._envoi(200, self._liste_projets(lang, c))
        if u.path != "/":
            return self._envoi(404, "not found", "text/plain; charset=utf-8")
        q = parse_qs(u.query)
        projet = (q.get("projet", [""])[0])[:200]
        service = (q.get("service", [""])[0]).lower()[:253]
        if not HOTE.match(service):
            service = ""
        prefixe = (q.get("prefixe", [""])[0])[:100]
        if not PREFIXE.match(prefixe):
            prefixe = ""
        fixe = q.get("fixe", [""])[0] == "1"
        return self._envoi(200, self._formulaire(lang, c, projet if projet in projets() else "", service, fixe=fixe, prefixe=prefixe))

    def do_POST(self):
        lang = langue(self)
        t = T[lang]
        c = self._courriel()
        if not c:
            return self._envoi(401, "unauthorized", "text/plain; charset=utf-8")
        chemin = urlparse(self.path).path
        if chemin not in ("/demander", "/nouveau", "/projets/decider"):
            return self._envoi(404, "not found", "text/plain; charset=utf-8")
        origine = self.headers.get("Origin", "")
        if PUBLIC and origine and origine != PUBLIC:  # contre un envoi depuis un autre site (le cookie est SameSite=lax)
            return self._envoi(403, page(lang, c, f'<p class="m">{html.escape(t["refus"])}</p>'))
        try:
            n = int(self.headers.get("Content-Length", "0"))
        except ValueError:
            n = 0
        if n < 0 or n > 4096:
            return self._envoi(413, "too large", "text/plain; charset=utf-8")
        f = parse_qs(self.rfile.read(n).decode("utf-8", "replace"), keep_blank_values=True)
        if chemin == "/nouveau":
            return self._post_nouveau(lang, c, f)
        if chemin == "/projets/decider":
            return self._post_decider(lang, c, f)
        projet = (f.get("projet", [""])[0]).strip()
        message = " ".join((f.get("message", [""])[0]).split())[:MAX_MSG]
        service = (f.get("service", [""])[0]).lower()[:253]
        if not HOTE.match(service):
            service = ""
        prefixe = (f.get("prefixe", [""])[0])[:100]
        if not PREFIXE.match(prefixe):
            prefixe = ""
        fixe = f.get("fixe", [""])[0] == "1"
        if not projet:
            return self._envoi(400, self._formulaire(lang, c, erreur=t["requis"], prefixe=prefixe))
        if projet not in projets():
            return self._envoi(400, self._formulaire(lang, c, erreur=t["inconnu"], prefixe=prefixe))
        att = en_attente()
        if any(j.get("courriel") == c and j.get("projet") == projet for j in att):
            return self._envoi(200, self._formulaire(lang, c, projet, service, erreur=t["deja"], fixe=fixe, prefixe=prefixe))
        if sum(1 for j in att if j.get("courriel") == c) >= MAX_ATTENTE_PAR_PERSONNE or len(att) >= MAX_ATTENTE:
            return self._envoi(429, self._formulaire(lang, c, projet, service, erreur=t["trop"], fixe=fixe, prefixe=prefixe))
        ident = secrets.token_hex(8)
        rec = {"id": ident, "date": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "courriel": c, "projet": projet,
               "service": service, "message": message, "statut": "attente"}
        d = os.path.join(DATA, "demandes")
        os.makedirs(d, exist_ok=True)
        fd, tmp = tempfile.mkstemp(dir=d, prefix=".tmp-")
        with os.fdopen(fd, "w", encoding="utf-8") as fh:
            json.dump(rec, fh, ensure_ascii=False)
        os.chmod(tmp, 0o660)
        os.rename(tmp, os.path.join(d, f"{rec['date'].replace(':', '')}-{ident}.json"))
        return self._envoi(200, page(lang, c, f'<p class="m" role="status">{html.escape(t["ok"])}</p>'))


if __name__ == "__main__":
    ThreadingHTTPServer(("127.0.0.1", PORT), H).serve_forever()
