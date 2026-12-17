#!/usr/bin/env python3
"""Draws the diagrams in docs/img/diagram-*.svg (English) and diagram-*.fr.svg.

The characters come from the logo: the dog is you
(the user), the ladybug is a change. Their art is read from docs/img/{dog,ladybug}.svg.
ConfigMagic itself is a drawn badge (a wand and sparkles), see MAGIC below.
Run from the repository root:  python3 scripts/make-diagrams.py
"""
import re, pathlib, html

ROOT = pathlib.Path(__file__).resolve().parent.parent
IMG = ROOT / "docs" / "img"

INK, LINE, ACCENT, SOFT, PAPER = "#1b1f24", "#5b3fd1", "#5b3fd1", "#ece8ff", "#fbfaff"
OK, WARN = "#067647", "#b42318"


# ConfigMagic: a badge with a wand and sparkles (no animal)
MAGIC = (
    '<rect x="4" y="4" width="192" height="142" rx="26" fill="#ece8ff" stroke="#5b3fd1" stroke-width="5"/>'
    '<path d="M54 118 L128 52" stroke="#2a160a" stroke-width="11" stroke-linecap="round"/>'
    '<path d="M54 118 L128 52" stroke="#8a5a2b" stroke-width="6" stroke-linecap="round"/>'
    '<path d="M138 18 l9 26 26 9 -26 9 -9 26 -9 -26 -26 -9 26 -9z" fill="#ffd54a" stroke="#c98a00" stroke-width="3" stroke-linejoin="round"/>'
    '<path d="M50 40 l4 11 11 4 -11 4 -4 11 -4 -11 -11 -4 11 -4z" fill="#ffe27a"/>'
    '<path d="M164 100 l3 8 8 3 -8 3 -3 8 -3 -8 -8 -3 8 -3z" fill="#ffe27a"/>'
)


def load_chars():
    chars, defs = {}, ""
    for n in ("dog", "ladybug"):
        s = (IMG / f"{n}.svg").read_text()
        vb = [float(v) for v in re.search(r'viewBox="([^"]+)"', s).group(1).split()]
        inner = s.split("</title>", 1)[1].rsplit("</svg>", 1)[0]
        m = re.search(r"<defs>.*?</defs>", inner, re.S)
        d = m.group(0) if m else ""
        defs = defs or d
        chars[n] = (vb, inner.replace(d, "") if d else inner)
    chars["magic"] = ([-40.0, -30.0, 280.0, 210.0], MAGIC)
    return chars, defs


CHARS, DEFS = load_chars()


class Scene:
    def __init__(self, w, h, title, desc):
        self.w, self.h, self.title, self.desc = w, h, title, desc
        self.body, self.used = [], set()

    def text(self, x, y, lines, size=15, bold=False, anchor="middle", fill=INK, gap=1.25):
        if isinstance(lines, str):
            lines = [lines]
        t = [f'<text x="{x}" y="{y}" text-anchor="{anchor}" font-size="{size}" fill="{fill}"'
             + (' font-weight="700"' if bold else "") + ">"]
        for i, l in enumerate(lines):
            t.append(f'<tspan x="{x}" dy="{0 if i == 0 else size * gap:.0f}">{html.escape(l)}</tspan>')
        t.append("</text>")
        self.body.append("".join(t))

    def box(self, x, y, w, h, lines, fill="#fff", stroke=LINE, size=15, bold=False, dash=False, top=None):
        self.body.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="12" fill="{fill}" stroke="{stroke}" stroke-width="2"'
                         + (' stroke-dasharray="7 5"' if dash else "") + "/>")
        n = len(lines) if not isinstance(lines, str) else 1
        ty = y + h / 2 - (n - 1) * size * 0.625 + size * 0.35
        if top is not None:
            ty = y + top
        self.text(x + w / 2, ty, lines, size=size, bold=bold)

    def arrow(self, x1, y1, x2, y2, label=None, color=ACCENT, both=False, lx=None, ly=None, dash=False, size=13):
        self.used.add(color)
        mid = f"url(#ah{color[1:]})"
        self.body.append(f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="{color}" stroke-width="2.5"'
                         + (' stroke-dasharray="6 5"' if dash else "") + f' marker-end="{mid}"'
                         + (f' marker-start="url(#ahs{color[1:]})"' if both else "") + "/>")
        if label:
            self.text(lx if lx is not None else (x1 + x2) / 2, ly if ly is not None else (y1 + y2) / 2 - 8,
                      label, size=size, fill=color)

    def path_arrow(self, d, label=None, lx=0, ly=0, color=ACCENT, size=13):
        self.used.add(color)
        self.body.append(f'<path d="{d}" fill="none" stroke="{color}" stroke-width="2.5" marker-end="url(#ah{color[1:]})"/>')
        if label:
            self.text(lx, ly, label, size=size, fill=color)

    def char(self, name, x, y, h):
        """place a character with its top-left at (x, y) and height h; returns its width"""
        vb, inner = CHARS[name]
        s = h / vb[3]
        self.used.add("c" + name)
        self.body.append(f'<g transform="translate({x - vb[0] * s:.1f} {y - vb[1] * s:.1f}) scale({s:.4f})">{inner}</g>')
        return vb[2] * s

    def num(self, x, y, n, color=ACCENT):
        self.body.append(f'<circle cx="{x}" cy="{y}" r="13" fill="{color}"/>')
        self.text(x, y + 5, str(n), size=14, bold=True, fill="#fff")

    def svg(self):
        marks = ""
        for c in sorted(x for x in self.used if x.startswith("#")):
            marks += (f'<marker id="ah{c[1:]}" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="7" markerHeight="7" orient="auto">'
                      f'<path d="M0 0L10 5L0 10z" fill="{c}"/></marker>'
                      f'<marker id="ahs{c[1:]}" viewBox="0 0 10 10" refX="2" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">'
                      f'<path d="M0 0L10 5L0 10z" fill="{c}"/></marker>')
        return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {self.w} {self.h}" role="img" aria-labelledby="t d" '
                f'font-family="system-ui, -apple-system, Segoe UI, Roboto, sans-serif">'
                f'<title id="t">{html.escape(self.title)}</title><desc id="d">{html.escape(self.desc)}</desc>'
                f'{DEFS}<defs>{marks}</defs>'
                f'<rect width="{self.w}" height="{self.h}" rx="16" fill="{PAPER}" stroke="#d9d4f5"/>'
                + "".join(self.body) + "</svg>\n")


def server(sc, x, y, w=150, h=70, lines=("Project", "one Fossil file")):
    sc.box(x, y, w, h, list(lines), fill=SOFT, bold=True)


# ---------------------------------------------------------------- the diagrams
def overview(T):
    s = Scene(820, 330, T["ov_t"], T["ov_d"])
    s.char("dog", 30, 105, 100)
    s.text(100, 235, T["ov_you"], bold=True)
    s.text(100, 255, T["ov_you2"], size=13)
    s.char("magic", 296, 80, 125)
    s.text(380, 235, T["ov_cat"], bold=True)
    s.text(380, 255, T["ov_cat2"], size=13)
    server(s, 630, 110, 170, 90, T["ov_srv"])
    s.arrow(190, 165, 290, 165, T["ov_ask"], ly=150)
    s.arrow(455, 165, 625, 165, T["ov_keep"], ly=150, both=True)
    s.char("ladybug", 520, 178, 52)
    s.text(546, 252, T["ov_bug"], size=13)
    s.text(410, 300, T["ov_note"], size=14, fill="#444")
    return s


def join(T):
    s = Scene(820, 300, T["jn_t"], T["jn_d"])
    xs = [20, 215, 410, 605]
    names = [T["jn_1"], T["jn_2"], T["jn_3"], T["jn_4"]]
    subs = [T["jn_1b"], T["jn_2b"], T["jn_3b"], T["jn_4b"]]
    for i, x in enumerate(xs):
        s.box(x, 110, 180, 110, [], fill="#fff")
        s.num(x + 22, 132, i + 1)
        s.text(x + 90, 160, names[i], bold=True)
        s.text(x + 90, 184, subs[i], size=13, gap=1.3)
        if i < 3:
            s.arrow(x + 182, 165, xs[i + 1] - 2, 165)
    s.char("dog", 20, 28, 62)
    s.text(150, 62, T["jn_you"], size=13, anchor="start")
    s.char("ladybug", 540, 44, 46)
    s.text(600, 62, T["jn_bug"], size=13, anchor="start")
    s.text(410, 262, T["jn_note"], size=14, fill="#444")
    return s


def files(T):
    s = Scene(820, 420, T["fl_t"], T["fl_d"])
    xs = [20, 215, 410, 605]
    for i, x in enumerate(xs):
        s.box(x, 100, 180, 100, [], fill="#fff")
        s.num(x + 22, 122, i + 1)
        s.text(x + 90, 152, T[f"fl_{i + 1}"], bold=True)
        s.text(x + 90, 176, T[f"fl_{i + 1}b"], size=13, gap=1.3)
        if i < 3:
            s.arrow(x + 182, 150, xs[i + 1] - 2, 150)
    s.char("dog", 60, 20, 62)
    s.char("ladybug", 270, 26, 52)
    s.char("magic", 440, 6, 82)
    server(s, 630, 26, 150, 58, T["fl_srv"])
    s.path_arrow("M695 202 C695 256 305 256 305 204", T["fl_again"], 560, 282)
    s.box(20, 300, 410, 90, T["fl_refused"], fill="#fff5f3", stroke=WARN, size=13)
    s.arrow(470, 202, 330, 304, None, color=WARN, dash=True)
    s.box(450, 320, 350, 70, T["fl_behind"], fill="#fff", stroke=LINE, size=13)
    return s


def access(T):
    s = Scene(820, 400, T["ac_t"], T["ac_d"])
    s.char("dog", 24, 90, 90)
    s.text(90, 215, T["ac_admin"], bold=True)
    s.box(190, 100, 130, 90, T["ac_gate"], fill="#fff", size=14)
    s.char("magic", 350, 70, 120)
    s.text(430, 215, T["ac_site"], bold=True)
    s.text(430, 235, T["ac_site2"], size=13)
    server(s, 630, 100, 180, 100, T["ac_srv"])
    s.arrow(158, 145, 186, 145)
    s.arrow(322, 145, 350, 145)
    s.arrow(520, 145, 626, 145, T["ac_api"], ly=128)
    s.num(60, 280, 1)
    s.text(84, 285, T["ac_s1"], size=14, anchor="start")
    s.num(60, 312, 2)
    s.text(84, 317, T["ac_s2"], size=14, anchor="start")
    s.num(60, 344, 3)
    s.text(84, 349, T["ac_s3"], size=14, anchor="start")
    s.num(60, 376, 4)
    s.text(84, 381, T["ac_s4"], size=14, anchor="start")
    s.char("ladybug", 560, 232, 46)
    s.text(612, 262, T["ac_log"], size=13, anchor="start")
    return s


def skin(T):
    s = Scene(820, 380, T["sk_t"], T["sk_d"])
    s.box(20, 90, 190, 90, T["sk_cur"], fill="#fff", bold=True)
    s.box(315, 40, 190, 80, T["sk_prev"], fill="#fff", dash=True)
    s.box(610, 90, 190, 90, T["sk_new"], fill=SOFT, bold=True)
    s.box(315, 240, 190, 80, T["sk_bak"], fill="#fff")
    s.arrow(212, 120, 312, 85, T["sk_a1"], ly=88, lx=262, color=ACCENT)
    s.arrow(212, 150, 606, 150, T["sk_a2"], ly=140)
    s.path_arrow("M705 182 C705 260 560 280 508 280", T["sk_a3"], 650, 275)
    s.path_arrow("M312 280 C150 280 115 240 115 184", T["sk_a4"], 160, 278)
    s.char("ladybug", 664, 20, 52)
    s.text(740, 52, T["sk_bug"], size=13, anchor="start")
    s.char("magic", 30, 235, 86)
    s.text(60, 345, T["sk_cat"], size=13, anchor="start")
    s.text(560, 345, T["sk_note"], size=13, anchor="start")
    return s


def recover(T):
    s = Scene(820, 360, T["rc_t"], T["rc_d"])
    y = 120
    s.body.append(f'<line x1="40" y1="{y}" x2="780" y2="{y}" stroke="{LINE}" stroke-width="4"/>')
    xs = [70, 170, 270, 370, 470, 570, 690]
    for i, x in enumerate(xs):
        s.body.append(f'<circle cx="{x}" cy="{y}" r="11" fill="{"#fff" if i < 6 else ACCENT}" stroke="{LINE}" stroke-width="3"/>')
    s.text(70, 98, T["rc_old"], size=13)
    s.text(690, 150, T["rc_now"], size=13, bold=True)
    # branch
    s.path_arrow("M270 131 C300 190 330 200 370 200 L470 200 C520 200 540 160 570 134", None, color=OK)
    s.body.append(f'<circle cx="370" cy="200" r="10" fill="#fff" stroke="{OK}" stroke-width="3"/><circle cx="470" cy="200" r="10" fill="#fff" stroke="{OK}" stroke-width="3"/>')
    s.text(420, 230, T["rc_branch"], size=13, fill=OK)
    s.text(600, 172, T["rc_merge"], size=13, fill=OK, anchor="start")
    s.char("ladybug", 744, 146, 46)
    s.text(756, 212, T["rc_mine"], size=13)
    s.path_arrow("M690 94 C690 40 170 40 170 96", T["rc_back"], 430, 36, color=WARN)
    s.char("dog", 24, 250, 70)
    s.box(130, 268, 300, 70, T["rc_undo"], fill="#fff", size=13)
    s.box(450, 268, 340, 70, T["rc_secret"], fill="#fff5f3", stroke=WARN, size=13)
    return s


def ways(T):
    s = Scene(820, 440, T["wy_t"], T["wy_d"])
    s.box(300, 160, 220, 120, [], fill=SOFT)
    s.char("magic", 330, 165, 82)
    s.text(410, 268, T["wy_proj"], bold=True, size=14)
    cells = [(30, 20, "wy_f"), (570, 20, "wy_d2"), (30, 320, "wy_a"), (570, 320, "wy_m")]
    for x, y, k in cells:
        s.box(x, y, 220, 100, T[k], fill="#fff", size=14)
    s.arrow(250, 90, 330, 175, None, both=True)
    s.arrow(570, 90, 495, 175, None, both=True)
    s.arrow(250, 350, 330, 270, None, both=True)
    s.arrow(570, 350, 495, 270, None, both=True)
    s.char("dog", 340, 20, 52)
    s.char("dog", 340, 350, 52)
    s.text(480, 55, T["wy_you"], size=13, anchor="start")
    s.text(480, 385, T["wy_you"], size=13, anchor="start")
    return s


def sso(T):
    s = Scene(820, 500, T["so_t"], T["so_d"])
    cols = [(70, T["so_you"], "dog"), (290, T["so_cm"], "magic"), (520, T["so_kc"], None), (730, T["so_srv"], None)]
    for x, label, ch in cols:
        s.body.append(f'<line x1="{x}" y1="120" x2="{x}" y2="480" stroke="#cfc8f0" stroke-width="2" stroke-dasharray="5 6"/>')
        if ch:
            w = s.char(ch, x - 36, 18, 70 if ch == "dog" else 76)
        else:
            s.box(x - 78, 26, 156, 56, label if isinstance(label, list) else [label], fill=SOFT, bold=True, size=13)
        if ch:
            s.text(x, 104, label, bold=True, size=14)
    steps = [
        (290, 520, 155, "so_1"), (70, 520, 215, "so_2"), (520, 290, 275, "so_3"),
        (290, 730, 335, "so_4"), (730, 290, 395, "so_5"), (290, 70, 455, "so_6"),
    ]
    for i, (a, b, y, k) in enumerate(steps):
        s.arrow(a + (4 if b > a else -4), y, b - (4 if b > a else -4), y, None)
        s.num(a + (b - a) / 2, y - 14, i + 1)
        s.text((a + b) / 2, y + 18, T[k], size=12.5)
    return s


EN = dict(
    ov_t="You, ConfigMagic and the project", ov_d="A dog (you) asks a ConfigMagic to keep and share your changes, shown as a ladybug, in the project: one Fossil file with its whole history.",
    ov_you="You", ov_you2="the dog", ov_cat="ConfigMagic", ov_cat2="the program", ov_srv=["The project", "one Fossil file,", "all its history"],
    ov_ask="you ask", ov_keep="saves and shares", ov_bug="a change", ov_note="Every change you make is kept, with who made it and why.",
    jn_t="I just joined", jn_d="Four steps with a browser only: sign in, read, edit the wiki, raise a ticket.",
    jn_1="Sign in", jn_1b=["with your usual", "account"], jn_2="Read", jn_2b=["wiki and", "timeline"], jn_3="Edit the wiki", jn_3b=["short text,", "say why, Save"], jn_4="Raise a ticket", jn_4b=["something to fix", "or decide"],
    jn_you="you, with only a browser", jn_bug="your change is kept", jn_note="Nothing to install. A mistake can always be undone.",
    fl_t="Working with files: the loop", fl_d="Clone the project, edit files, commit (ConfigMagic checks for secrets), then sync with the server. Repeat.",
    fl_1="Clone", fl_1b=["copy the project", "to your computer"], fl_2="Edit", fl_2b=["change files with", "your own tools"], fl_3="Commit", fl_3b=["save a version", "with a message"], fl_4="Sync", fl_4b=["send yours,", "get theirs"],
    fl_srv=["Server", "the shared project"], fl_again="next change: repeat 2, 3, 4",
    fl_refused=["Commit refused? It looks like a password or key.", "Write where it is kept (\"vault: kv/prod/db\"),", "not the secret, and commit again."],
    fl_behind=["Sync says you are behind?", "Update, check, commit if needed, sync again."],
    ac_t="Giving someone access", ac_d="An administrator signs in through the gate to the administration site, which adds the person's e-mail, creates the account and writes every change to an audit log.",
    ac_admin="Administrator", ac_gate=["Sign-in", "gate"], ac_site="Administration site", ac_site2="the site at work", ac_srv=["The project", "accounts and rights", "(its Fossil file)"], ac_api="changes",
    ac_s1="Add the person's e-mail to the allowed list", ac_s2="Create the account (password shown once) or let it be made at first sign-in", ac_s3="Set the rights, or reset a password later", ac_s4="When someone leaves: remove the e-mail and delete the account",
    ac_log="every change is logged",
    sk_t="Applying a skin, safely", sk_d="Preview writes nothing. Apply keeps the previous skin as a backup. Restore swaps back; run twice it goes back and forth.",
    sk_cur="Current look", sk_prev=["Preview", "writes nothing"], sk_new=["ConfigMagic skin", "French, English, Arabic"], sk_bak=["Backup", "the previous skin"],
    sk_a1="preview", sk_a2="apply", sk_a3="old look kept", sk_a4="restore", sk_bug="the change", sk_cat="ConfigMagic applies it", sk_note="skin status tells you if it is up to date",
    rc_t="Going back, trying things, undoing", rc_d="History is a line of versions. You can return to an older one, try something on a branch, merge it back, or undo the merge.",
    rc_old="older", rc_now="latest", rc_branch="a branch: try something separately", rc_merge=["merge: left unsaved", "so you can check"], rc_mine="your change",
    rc_back="Go to version: look at an older one, then Back to latest",
    rc_undo=["Undo last merge", "abandon it and nothing is lost"], rc_secret=["Secret committed by mistake?", "Change it first. Removing a version is a deliberate", "administrator action."],
    wy_t="Four ways in", wy_d="Native Fossil in a browser, the desktop app, the administration site and the phone app all reach the same project.",
    wy_proj="The project", wy_f=["Native Fossil", "wiki, tickets, timeline", "in a browser"], wy_d2=["Desktop", "files, versions, skin", "on your computer"], wy_a=["Admin", "people, access, skin", "in a browser or phone"], wy_m=["Mobile app", "the web pages,", "on your phone"], wy_you="you",
    so_t="Signing in once for command-line and app", so_d="You approve a code in the browser; ConfigMagic keeps the token and adds it to requests to the server, which sits behind a sign-in gate.",
    so_you="You", so_cm="ConfigMagic", so_kc=["Login", "service"], so_srv=["Server", "gate + Fossil"],
    so_1="asks for a code", so_2="you approve the code in the browser", so_3="token issued", so_4="clone and sync, token added", so_5="the gate checks the token", so_6="your files arrive",
)
FR = dict(
    ov_t="Vous, ConfigMagic et le projet", ov_d="Un chien (vous) demande à ConfigMagic de garder et partager vos changements, figurés par une coccinelle, dans le projet : un seul fichier Fossil avec tout son historique.",
    ov_you="Vous", ov_you2="le chien", ov_cat="ConfigMagic", ov_cat2="le programme", ov_srv=["Le projet", "un fichier Fossil,", "tout son historique"],
    ov_ask="vous demandez", ov_keep="enregistre et partage", ov_bug="un changement", ov_note="Chaque changement est gardé, avec qui l'a fait et pourquoi.",
    jn_t="Je viens d'arriver", jn_d="Quatre étapes avec un simple navigateur : se connecter, lire, modifier le wiki, ouvrir un ticket.",
    jn_1="Se connecter", jn_1b=["avec votre", "compte habituel"], jn_2="Lire", jn_2b=["wiki et", "chronologie"], jn_3="Modifier le wiki", jn_3b=["texte court,", "dire pourquoi"], jn_4="Ouvrir un ticket", jn_4b=["quelque chose à", "corriger ou décider"],
    jn_you="vous, avec un simple navigateur", jn_bug="votre changement est gardé", jn_note="Rien à installer. Une erreur peut toujours être annulée.",
    fl_t="Travailler avec les fichiers : la boucle", fl_d="Cloner le projet, modifier les fichiers, valider (ConfigMagic cherche les secrets), puis synchroniser avec le serveur. Recommencer.",
    fl_1="Cloner", fl_1b=["copier le projet", "sur votre ordinateur"], fl_2="Modifier", fl_2b=["changer les fichiers", "avec vos outils"], fl_3="Valider", fl_3b=["enregistrer une", "version + message"], fl_4="Synchroniser", fl_4b=["envoyer les vôtres,", "recevoir les leurs"],
    fl_srv=["Serveur", "le projet partagé"], fl_again="changement suivant : 2, 3, 4",
    fl_refused=["Validation refusée ? On dirait un mot de passe ou une clé.", "Écrivez où il est gardé (« vault: kv/prod/db »),", "pas le secret, puis revalidez."],
    fl_behind=["La synchro dit que vous êtes en retard ?", "Mettez à jour, vérifiez, validez, synchronisez."],
    ac_t="Donner un accès", ac_d="Un administrateur passe la passerelle de connexion jusqu'au site d'administration, qui ajoute l'e-mail, crée le compte et écrit chaque changement dans un journal d'audit.",
    ac_admin="Administrateur", ac_gate=["Passerelle", "de connexion"], ac_site="Site d'administration", ac_site2="le site au travail", ac_srv=["Le projet", "comptes et droits", "(fichier Fossil)"], ac_api="changements",
    ac_s1="Ajouter l'e-mail de la personne à la liste autorisée", ac_s2="Créer le compte (mot de passe affiché une fois) ou le laisser se créer à la première connexion", ac_s3="Régler les droits, ou réinitialiser un mot de passe plus tard", ac_s4="Quand quelqu'un part : retirer l'e-mail et supprimer le compte",
    ac_log="tout est journalisé",
    sk_t="Appliquer un thème sans risque", sk_d="L'aperçu n'écrit rien. Appliquer garde l'ancien thème en sauvegarde. Rétablir échange ; deux fois de suite, on va et vient.",
    sk_cur="Aspect actuel", sk_prev=["Aperçu", "n'écrit rien"], sk_new=["Thème ConfigMagic", "français, anglais, arabe"], sk_bak=["Sauvegarde", "l'ancien thème"],
    sk_a1="aperçu", sk_a2="appliquer", sk_a3="ancien aspect gardé", sk_a4="rétablir", sk_bug="le changement", sk_cat="ConfigMagic l'applique", sk_note="skin status dit si le thème est à jour",
    rc_t="Revenir en arrière, essayer, annuler", rc_d="L'historique est une ligne de versions. On peut revenir à une version plus ancienne, essayer sur une branche, fusionner, ou annuler la fusion.",
    rc_old="ancien", rc_now="dernier", rc_branch="une branche : essayer à part", rc_merge=["fusion : laissée non", "validée pour vérifier"], rc_mine="votre changement",
    rc_back="Aller à une version : regarder une ancienne, puis Revenir à la dernière",
    rc_undo=["Annuler la dernière fusion", "on l'abandonne, rien n'est perdu"], rc_secret=["Secret validé par erreur ?", "Changez-le d'abord. Retirer une version est une", "action volontaire d'administrateur."],
    wy_t="Quatre façons d'entrer", wy_d="Fossil natif dans un navigateur, l'application de bureau, le site d'administration et l'appli mobile atteignent le même projet.",
    wy_proj="Le projet", wy_f=["Fossil natif", "wiki, tickets, chronologie", "dans un navigateur"], wy_d2=["Bureau", "fichiers, versions, thème", "sur votre ordinateur"], wy_a=["Admin", "personnes, accès, thème", "navigateur ou téléphone"], wy_m=["Appli mobile", "les pages web,", "sur votre téléphone"], wy_you="vous",
    so_t="Se connecter une fois pour la ligne de commande et l'application", so_d="Vous approuvez un code dans le navigateur ; ConfigMagic garde le jeton et l'ajoute aux requêtes vers le serveur, derrière une passerelle de connexion.",
    so_you="Vous", so_cm="ConfigMagic", so_kc=["Service de", "connexion"], so_srv=["Serveur", "passerelle + Fossil"],
    so_1="demande un code", so_2="vous approuvez le code dans le navigateur", so_3="jeton délivré", so_4="clone et synchro, jeton ajouté", so_5="la passerelle vérifie le jeton", so_6="vos fichiers arrivent",
)

if __name__ == "__main__":
    for lang, T in (("", EN), (".fr", FR)):
        for name, fn in (("overview", overview), ("join", join), ("files", files), ("access", access), ("skin", skin),
                         ("recover", recover), ("ways", ways), ("sso", sso)):
            (IMG / f"diagram-{name}{lang}.svg").write_text(fn(T).svg())
    print("diagrams written to", IMG)
