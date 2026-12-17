#!/usr/bin/env python3
"""One-off helper used to weave diagrams and scenarios into the existing pages.

It is idempotent: a page that already has its diagram or its Scenarios section is
left alone. Run from the repository root after scripts/make-diagrams.py.
"""
import pathlib, re

D = pathlib.Path(__file__).resolve().parent.parent / "docs"

# figure(name) -> markdown for a page at a given depth
def fig(depth, name, alt, lang):
    suf = ".fr" if lang == "fr" else ""
    return f'![{alt}]({"../" * depth}img/diagram-{name}{suf}.svg)'


def after_intro(path, marker, block):
    s = path.read_text()
    if marker in s:
        return
    parts = s.split("\n\n")
    # parts[0] title, then the language line, then the intro paragraph
    for i, p in enumerate(parts[:4]):
        if "Français" in p or "English" in p:
            j = i + 1
            break
    parts.insert(j + 1, block)
    path.write_text("\n\n".join(parts))


def append(path, marker, block):
    s = path.read_text()
    if marker in s:
        return
    path.write_text(s.rstrip("\n") + "\n\n" + block.strip("\n") + "\n")


# ---------------------------------------------------------------------------- pages
PAGES = {}

# ---- start/joined.md
PAGES["en"] = {}
PAGES["fr"] = {}

PAGES["en"]["start/joined.md"] = dict(depth=1, fig=("join", "Four steps with a browser: sign in, read, edit the wiki, raise a ticket"), scen=("## Scenarios", """
## Scenarios

**"Where is the password for this server kept?"** Open the project's wiki and search for the server's name. A good page says *where* the secret lives ("vault: kv/prod/db") and *how to get to it*, never the secret itself. If the page does not say, that is a gap worth filling: edit it once you know, so the next person does not have to ask.

**"I spotted something wrong in the wiki."** Open the page, **Edit**, fix it, write in the comment *why* ("the host moved to the new rack"), **Save**. You do not need anyone's permission to improve a page, and every earlier version is kept.

**"I made a mistake."** Open the page's **History**, find the version before your change, copy its text back into the editor and save with the comment "undo my last change". Nothing is lost either way. If a whole set of changes went wrong, ask an administrator.

**"Something needs deciding or fixing, and it is not a quick edit."** Raise a ticket: a clear title ("renew the certificate for the intranet"), what you expect, who is concerned. Tickets keep the conversation and the outcome together, so the answer is still findable in a year.

**"I was told I have no access."** You are signed in but not on the project's allowed list. Ask the person who runs the server; an administrator adds your e-mail and you can try again straight away ([how that works](../admin/site.md#scenarios)).

**"I only have my phone."** Everything on this page works in a phone browser, and there is a [phone app](phone.md).
"""))
PAGES["fr"]["start/joined.md"] = dict(depth=2, fig=("join", "Quatre étapes avec un navigateur : se connecter, lire, modifier le wiki, ouvrir un ticket"), scen=("## Scénarios", """
## Scénarios

**« Où est rangé le mot de passe de ce serveur ? »** Ouvrez le wiki du projet et cherchez le nom du serveur. Une bonne page dit *où* se trouve le secret (« vault: kv/prod/db ») et *comment y accéder*, jamais le secret lui-même. Si la page ne le dit pas, c'est un trou à combler : modifiez-la quand vous savez, pour que la personne suivante n'ait pas à demander.

**« J'ai vu une erreur dans le wiki. »** Ouvrez la page, **Modifier**, corrigez, écrivez dans le commentaire *pourquoi* (« l'hôte a déménagé dans la nouvelle baie »), **Enregistrer**. Pas besoin de permission pour améliorer une page, et chaque version précédente est gardée.

**« J'ai fait une erreur. »** Ouvrez l'**Historique** de la page, trouvez la version d'avant votre changement, recopiez son texte dans l'éditeur et enregistrez avec le commentaire « annule mon dernier changement ». Rien n'est perdu. Si tout un ensemble de changements est faux, demandez à un administrateur.

**« Il y a quelque chose à décider ou à corriger, et ce n'est pas une retouche rapide. »** Ouvrez un ticket : un titre clair (« renouveler le certificat de l'intranet »), ce que vous attendez, qui est concerné. Les tickets gardent ensemble la conversation et le résultat, et la réponse reste retrouvable dans un an.

**« On m'a dit que je n'ai pas accès. »** Vous êtes connecté mais pas sur la liste autorisée du projet. Demandez à la personne qui gère le serveur ; un administrateur ajoute votre e-mail et vous pouvez réessayer aussitôt ([comment cela marche](../../admin/site.md#scenarios)).

**« Je n'ai que mon téléphone. »** Tout ce qui est sur cette page marche dans le navigateur d'un téléphone, et il existe une [appli pour téléphone](phone.md).
"""))

# ---- start/app.md
PAGES["en"]["start/app.md"] = dict(depth=1, fig=("files", "The loop: clone, edit, commit (secrets are refused), sync, repeat"), scen=("## Scenarios", """
## Scenarios

**First day.** Install, sign in once if the project needs it, **Clone** the project, **Open folder**, look around. You have changed nothing yet and nothing can go wrong.

**Every day.** Edit files with your usual tools, then in the app: **Pending changes** shows what you changed, **Commit** with a message saying *why*, **Sync**. Three clicks, and a colleague has your change.

**I am offline.** Everything except **Sync** works: edit, commit, look at the history. Commits are saved on your computer; the next **Sync** sends them all. With **Auto-sync on commit** ticked, it happens by itself whenever you are online.

**Commit was refused.** The file looks like it contains a password or key. Replace it with a note of where it is kept, commit again. If the secret was real, treat it as exposed and change it ([why](admin.md#if-a-secret-was-committed-by-mistake)).

**Sync says I am behind.** Someone else saved a change first. **Back to latest**, check the result, commit if needed, and sync again. Nothing of yours is lost.

**I want to try something risky.** Make a **branch** ("try-new-layout"), work there; if it is good, **Merge** it (the result is left unsaved so you can check it), if not, **Undo last merge** or just switch back.

**I need an older version.** **History** lists every version; **Go to version** returns to one; **Back to latest** returns.

**The project's look.** The **Skin** section applies the ConfigMagic skin to a project (preview first, restore any time): see [Skins](../admin/skins.md).
"""))
PAGES["fr"]["start/app.md"] = dict(depth=2, fig=("files", "La boucle : cloner, modifier, valider (les secrets sont refusés), synchroniser, recommencer"), scen=("## Scénarios", """
## Scénarios

**Premier jour.** Installez, connectez-vous une fois si le projet l'exige, **Clonez** le projet, **Ouvrez le dossier**, regardez autour de vous. Vous n'avez encore rien changé et rien ne peut mal tourner.

**Tous les jours.** Modifiez les fichiers avec vos outils habituels, puis dans l'application : **Changements en attente** montre ce que vous avez changé, **Valider** avec un message disant *pourquoi*, **Synchroniser**. Trois clics, et un collègue a votre changement.

**Je suis hors ligne.** Tout marche sauf **Synchroniser** : modifier, valider, regarder l'historique. Les validations sont gardées sur votre ordinateur ; la **Synchronisation** suivante les envoie toutes. Avec **Synchroniser automatiquement à la validation** cochée, cela se fait tout seul dès que vous êtes en ligne.

**La validation a été refusée.** Le fichier semble contenir un mot de passe ou une clé. Remplacez-le par une note de l'endroit où il est gardé, validez à nouveau. Si le secret était réel, considérez-le comme exposé et changez-le ([pourquoi](admin.md#si-un-secret-a-ete-valide-par-erreur)).

**La synchro dit que je suis en retard.** Quelqu'un a enregistré un changement avant vous. **Revenir à la dernière**, vérifiez le résultat, validez si besoin, synchronisez à nouveau. Rien de vous n'est perdu.

**Je veux essayer quelque chose de risqué.** Créez une **branche** (« essai-nouvelle-structure »), travaillez dessus ; si c'est bien, **Fusionnez** (le résultat est laissé non validé pour que vous le vérifiiez), sinon **Annuler la dernière fusion** ou revenez simplement.

**J'ai besoin d'une version plus ancienne.** **Historique** liste toutes les versions ; **Aller à une version** y retourne ; **Revenir à la dernière** revient.

**L'aspect du projet.** La section **Thème** applique le thème ConfigMagic à un projet (aperçu d'abord, rétablissement à tout moment) : voir [Thèmes](../../admin/skins.md).
"""))

# ---- start/admin.md (command line and sign-in)
PAGES["en"]["start/admin.md"] = dict(depth=1, fig=("sso", "Signing in once: you approve a code in the browser, ConfigMagic keeps the token and adds it to requests"), scen=("## Scenarios", """
## Scenarios

**A new machine.** Install the program, `configmagic login …` once per host (it prints an address and a code, and repeats them every minute while it waits), then `configmagic clone`. If the page says you are already signed in as someone else, sign out of the login service or use a private window ([details](../sso.md)).

**The token ran out.** Tokens last minutes but are refreshed for you. If the login itself has expired, the command says so and tells you to run `configmagic login` again.

**`clone` ends with "502 Bad Gateway".** The request never reached the server. ConfigMagic now prints the real reason first: a name that does not resolve, nothing listening, or a server with no certificate for that name (often a project that does not exist on that server yet).

**Scripts and checks.** `configmagic status` and `configmagic diff` change nothing and are safe to run anywhere. `configmagic log` shows who changed what, and when.

**I work only over SSH.** Use `configmagic ui` for Fossil's web pages on your own copy, or the command line throughout; see [Hosting a project](hosting.md#syncing-over-ssh) for servers that take SSH.

**I changed my mind about a merge or an update.** `configmagic undo`, then check with `configmagic status`.
"""))
PAGES["fr"]["start/admin.md"] = dict(depth=2, fig=("sso", "Se connecter une fois : vous approuvez un code dans le navigateur, ConfigMagic garde le jeton et l'ajoute aux requêtes"), scen=("## Scénarios", """
## Scénarios

**Une nouvelle machine.** Installez le programme, `configmagic login …` une fois par hôte (il affiche une adresse et un code, et les répète chaque minute pendant qu'il attend), puis `configmagic clone`. Si la page dit que vous êtes déjà connecté sous un autre nom, déconnectez-vous du service de connexion ou utilisez une fenêtre privée ([détails](../../sso.md)).

**Le jeton a expiré.** Les jetons durent quelques minutes mais sont renouvelés pour vous. Si la connexion elle-même a expiré, la commande le dit et vous demande de relancer `configmagic login`.

**`clone` se termine par « 502 Bad Gateway ».** La requête n'a jamais atteint le serveur. ConfigMagic affiche maintenant d'abord la vraie raison : un nom qui ne se résout pas, rien qui écoute, ou un serveur sans certificat pour ce nom (souvent un projet qui n'existe pas encore sur ce serveur).

**Scripts et vérifications.** `configmagic status` et `configmagic diff` ne changent rien et peuvent être lancés n'importe où. `configmagic log` montre qui a changé quoi, et quand.

**Je travaille seulement en SSH.** Utilisez `configmagic ui` pour les pages web de Fossil sur votre propre copie, ou la ligne de commande partout ; voir [Héberger un projet](hosting.md#synchroniser-par-ssh) pour les serveurs qui acceptent SSH.

**J'ai changé d'avis sur une fusion ou une mise à jour.** `configmagic undo`, puis vérifiez avec `configmagic status`.
"""))

# ---- start/hosting.md
PAGES["en"]["start/hosting.md"] = dict(depth=1, fig=("access", "An administrator signs in through the gate to the administration site, which adds e-mails, creates accounts and logs every change"), scen=("## Scenarios", """
## Scenarios

**Put a new project online.** Create the repository file (`configmagic init` then copy the `.fossil` file, or `fossil new`), give it a host name and a DNS record, point the web front end at it, then apply the skin ([Skins](../admin/skins.md)). The checklist above covers each step; a project that is not set up on the server answers with an error (such as a 502 from the local relay), not with an empty page.

**Give someone access.** Add their e-mail to the allowed list on the [administration site](../admin/site.md). They sign in with their usual account and an account is made for them on first sign-in; you can also create it yourself and set its rights.

**Someone leaves.** Remove the e-mail from the allowed list and delete the account. The history stays: the work they did is still attributed to them.

**Back up, move, or retire a project.** The repository is one file. Copy it for a backup; put it on another server to move; keep it, unserved, to retire. Nothing else needs to travel with it.

**Check what is hosted.** The administration site lists the projects you administer. The audit log records every change to accounts and skins.
"""))
PAGES["fr"]["start/hosting.md"] = dict(depth=2, fig=("access", "Un administrateur passe la passerelle jusqu'au site d'administration, qui ajoute les e-mails, crée les comptes et journalise chaque changement"), scen=("## Scénarios", """
## Scénarios

**Mettre un nouveau projet en ligne.** Créez le fichier de dépôt (`configmagic init` puis copiez le fichier `.fossil`, ou `fossil new`), donnez-lui un nom d'hôte et un enregistrement DNS, pointez le frontal web dessus, puis appliquez le thème ([Thèmes](../../admin/skins.md)). La liste de contrôle ci-dessus couvre chaque étape ; un projet qui n'est pas installé sur le serveur répond par une erreur (comme un 502 du relais local), pas par une page vide.

**Donner accès à quelqu'un.** Ajoutez son e-mail à la liste autorisée sur le [site d'administration](../../admin/site.md). La personne se connecte avec son compte habituel et un compte est créé à la première connexion ; vous pouvez aussi le créer vous-même et régler ses droits.

**Quelqu'un part.** Retirez l'e-mail de la liste autorisée et supprimez le compte. L'historique reste : le travail qu'il ou elle a fait lui est toujours attribué.

**Sauvegarder, déplacer ou retirer un projet.** Le dépôt est un seul fichier. Copiez-le pour sauvegarder ; mettez-le sur un autre serveur pour déplacer ; gardez-le, non servi, pour retirer. Rien d'autre n'a besoin de voyager avec.

**Voir ce qui est hébergé.** Le site d'administration liste les projets que vous administrez. Le journal d'audit enregistre chaque changement de comptes et de thèmes.
"""))

# ---- start/writing.md
PAGES["en"]["start/writing.md"] = dict(depth=1, fig=None, scen=("## Scenarios", """
## Scenarios

**I found a password in a file.** Do not leave it there and do not commit it. Change the password first (treat it as exposed), then replace it in the file with where the new one is kept: "vault: kv/prod/db, ask the platform team for access". ConfigMagic refuses commits that look like secrets, so you will be stopped before it is saved.

**Where does a runbook go?** In the wiki, one page per task ("renew the TLS certificate"), with the *why* before the *how*. Link it from the server's page so a person who lands on the server finds the runbook.

**Who owns this?** Every page that describes a system says who to ask and how to reach them. A page with no owner is the first thing to fix.

**I am starting a new project.** Make a page for what it is, where it runs, who owns it, and where its secrets are kept, before anything else. Everything after is easier to add to a project that is already described.
"""))
PAGES["fr"]["start/writing.md"] = dict(depth=2, fig=None, scen=("## Scénarios", """
## Scénarios

**J'ai trouvé un mot de passe dans un fichier.** Ne le laissez pas là et ne le validez pas. Changez d'abord le mot de passe (considérez-le comme exposé), puis remplacez-le dans le fichier par l'endroit où le nouveau est gardé : « vault: kv/prod/db, demander l'accès à l'équipe plateforme ». ConfigMagic refuse les validations qui ressemblent à des secrets, vous serez donc arrêté avant l'enregistrement.

**Où va un mode opératoire ?** Dans le wiki, une page par tâche (« renouveler le certificat TLS »), avec le *pourquoi* avant le *comment*. Faites un lien depuis la page du serveur pour que la personne qui arrive sur le serveur trouve le mode opératoire.

**À qui est-ce ?** Chaque page qui décrit un système dit à qui demander et comment le joindre. Une page sans responsable est la première chose à corriger.

**Je démarre un nouveau projet.** Faites d'abord une page sur ce que c'est, où ça tourne, à qui c'est, et où sont gardés ses secrets. Tout le reste est plus facile à ajouter à un projet déjà décrit.
"""))

# ---- start/phone.md
PAGES["en"]["start/phone.md"] = dict(depth=1, fig=None, scen=("## Scenarios", """
## Scenarios

**On the train, someone asks "what is the address of the backup server?"** Open the app (or the project's address in the browser), search the wiki, read. Nothing to download.

**A new colleague needs access, and you are away from your desk.** Open the administration site, pick the project, add their e-mail; reset a password if they are locked out. The password is shown once on the page: pass it on straight away.

**You spot a mistake in a page.** Edit it from the phone like on a computer: short text, a comment saying why, Save.

**You need the files.** The phone is for reading, writing wiki pages and tickets, and administration. Files and syncing are done on a computer.
"""))
PAGES["fr"]["start/phone.md"] = dict(depth=2, fig=None, scen=("## Scénarios", """
## Scénarios

**Dans le train, quelqu'un demande « c'est quoi l'adresse du serveur de sauvegarde ? »** Ouvrez l'appli (ou l'adresse du projet dans le navigateur), cherchez dans le wiki, lisez. Rien à télécharger.

**Un nouveau collègue a besoin d'un accès, et vous n'êtes pas à votre bureau.** Ouvrez le site d'administration, choisissez le projet, ajoutez son e-mail ; réinitialisez un mot de passe s'il est bloqué. Le mot de passe est affiché une seule fois sur la page : transmettez-le tout de suite.

**Vous repérez une erreur dans une page.** Modifiez-la depuis le téléphone comme sur un ordinateur : texte court, un commentaire disant pourquoi, Enregistrer.

**Vous avez besoin des fichiers.** Le téléphone sert à lire, écrire des pages de wiki et des tickets, et administrer. Les fichiers et la synchronisation se font sur un ordinateur.
"""))

# ---- admin/site.md
PAGES["en"]["admin/site.md"] = dict(depth=1, fig=("access", "An administrator signs in through the gate to the administration site, which adds e-mails, creates accounts and logs every change"), scen=("## Scenarios", """
## Scenarios

**A new colleague joins.** Choose the project, add their e-mail to the allowed list, then either create the account now (the generated password is shown once: pass it on, or let them use single sign-on) or let it be made at their first sign-in. Check the rights: the default lets them read, edit and commit, but not administer.

**Someone forgot their password.** Open their account and give a new password. It is shown once on the page. If people sign in through single sign-on, they may not need a Fossil password at all.

**Someone needs more (or fewer) rights.** Change the rights on their account. You cannot remove the last administrator of a project, and only global administrators touch setup accounts.

**Someone leaves.** Remove their e-mail from the allowed list (so they cannot sign in) and delete the account. Their past changes stay in the history, still under their name.

**Who did that?** The audit log records who changed which account or skin, and when. Rights are logged, passwords never.


**Creating an account failed half way.** The site retries the rights step once and, if that still fails, removes the account again and says so, so you can simply retry; in the rare case where removal fails too, the audit log says `user-create-incomplete` and the account needs deleting or fixing from the list.
"""))
PAGES["fr"]["admin/site.md"] = dict(depth=2, fig=("access", "Un administrateur passe la passerelle jusqu'au site d'administration, qui ajoute les e-mails, crée les comptes et journalise chaque changement"), scen=("## Scénarios", """
## Scénarios

**Un nouveau collègue arrive.** Choisissez le projet, ajoutez son e-mail à la liste autorisée, puis créez le compte tout de suite (le mot de passe généré est affiché une fois : transmettez-le, ou laissez la personne utiliser la connexion unique) ou laissez-le se créer à sa première connexion. Vérifiez les droits : par défaut, la personne peut lire, modifier et valider, mais pas administrer.

**Quelqu'un a oublié son mot de passe.** Ouvrez son compte et donnez un nouveau mot de passe. Il est affiché une fois sur la page. Si les gens se connectent par connexion unique, il se peut qu'ils n'aient aucun mot de passe Fossil.

**Quelqu'un a besoin de plus (ou moins) de droits.** Changez les droits de son compte. Vous ne pouvez pas retirer le dernier administrateur d'un projet, et seuls les administrateurs globaux touchent aux comptes de configuration.

**Quelqu'un part.** Retirez son e-mail de la liste autorisée (il ou elle ne peut plus se connecter) et supprimez le compte. Ses changements passés restent dans l'historique, toujours à son nom.

**Qui a fait ça ?** Le journal d'audit enregistre qui a changé quel compte ou quel thème, et quand. Les droits sont journalisés, jamais les mots de passe.


**La création d'un compte a échoué à mi-chemin.** Le site réessaie l'étape des droits une fois et, si cela échoue encore, supprime le compte et le dit : vous pouvez simplement recommencer ; dans le cas rare où la suppression échoue aussi, le journal d'audit écrit `user-create-incomplete` et le compte est à supprimer ou à réparer depuis la liste.
"""))

# ---- admin/skins.md
PAGES["en"]["admin/skins.md"] = dict(depth=1, fig=("skin", "Preview writes nothing; apply keeps the previous skin as a backup; restore swaps back"), scen=("## Scenarios", """
## Scenarios

**First time on a project.** `configmagic skin apply --dry-run <project>` lists what would change and writes nothing. If it looks right, `configmagic skin apply --lang fr --wiki <project>`. The previous look is kept as a backup.

**A new ConfigMagic release has a newer skin.** `configmagic skin status <project>` says the project is out of date. Apply again; the backup is refreshed, so you can still go back.

**It does not look right.** `configmagic skin restore <project>` puts the previous skin back. Run it again and you are back on the new one: restore swaps, nothing is lost either way.

**Someone edited the skin by hand.** `skin status` says "edited by hand since". Applying overwrites those edits (the backup keeps them), so look first with `--dry-run`.

**I want people to land on a specific page.** `--index-page /wiki?name=en/Index` also sets what `/` shows. It is optional; without it the home page is left alone, and restore only undoes it if that apply set it.

**I would rather click.** The same four steps (status, preview, apply, restore) are in the administration site under **Appearance** and in the **Skin** section of the app.
"""))
PAGES["fr"]["admin/skins.md"] = dict(depth=2, fig=("skin", "L'aperçu n'écrit rien ; appliquer garde l'ancien thème en sauvegarde ; rétablir échange"), scen=("## Scénarios", """
## Scénarios

**Première fois sur un projet.** `configmagic skin apply --dry-run <projet>` liste ce qui changerait et n'écrit rien. Si cela convient, `configmagic skin apply --lang fr --wiki <projet>`. L'ancien aspect est gardé en sauvegarde.

**Une nouvelle version de ConfigMagic a un thème plus récent.** `configmagic skin status <projet>` dit que le projet n'est pas à jour. Appliquez à nouveau ; la sauvegarde est rafraîchie, on peut donc toujours revenir.

**Ce n'est pas bien.** `configmagic skin restore <projet>` remet l'ancien thème. Relancez et vous êtes de retour sur le nouveau : rétablir échange, rien n'est perdu dans les deux sens.

**Quelqu'un a modifié le thème à la main.** `skin status` dit « modifié à la main depuis ». Appliquer écrase ces modifications (la sauvegarde les garde), regardez donc d'abord avec `--dry-run`.

**Je veux que les gens arrivent sur une page précise.** `--index-page /wiki?name=fr/Index` règle aussi ce que `/` affiche. C'est facultatif ; sans l'option la page d'accueil n'est pas touchée, et le rétablissement ne l'annule que si cette application l'avait réglée.

**Je préfère cliquer.** Les mêmes quatre étapes (état, aperçu, appliquer, rétablir) sont dans le site d'administration sous **Apparence** et dans la section **Thème** de l'application.
"""))

# ---- sso.md
PAGES["en"]["sso.md"] = dict(depth=0, fig=("sso", "Signing in once: you approve a code in the browser, ConfigMagic keeps the token and adds it to requests"), scen=("## Scenarios", """
## Scenarios

**First login to a host.** `configmagic login --issuer … --client-id … https://host/`: it prints the address and the code, opens the page, and repeats them every minute with the time left. Approve in the browser, and it finishes by itself.

**On a server with no browser.** Add `--no-browser`, then open the address on any other device.

**The page says "already authenticated as different user".** Your browser is signed in to the login service as someone else. Sign out there, or use a private window.

**Clone fails with 502.** The relay could not reach the server; it prints why (see [Command line and sign-in](start/admin.md)). A host with a login you have not set up gets a redirect, which the program reports instead of following.

**Using the app.** After one command-line login the app clones and syncs through the same token.

**Leaving a machine.** `configmagic logout <host>` removes the token and the stored Fossil password.
"""))
PAGES["fr"]["sso.md"] = dict(depth=1, fig=("sso", "Se connecter une fois : vous approuvez un code dans le navigateur, ConfigMagic garde le jeton et l'ajoute aux requêtes"), scen=("## Scénarios", """
## Scénarios

**Première connexion à un hôte.** `configmagic login --issuer … --client-id … https://hôte/` : il affiche l'adresse et le code, ouvre la page, et les répète chaque minute avec le temps restant. Approuvez dans le navigateur, et il se termine tout seul.

**Sur un serveur sans navigateur.** Ajoutez `--no-browser`, puis ouvrez l'adresse sur un autre appareil.

**La page dit « already authenticated as different user ».** Votre navigateur est connecté au service de connexion sous un autre nom. Déconnectez-vous là-bas, ou utilisez une fenêtre privée.

**Le clone échoue avec un 502.** Le relais n'a pas pu joindre le serveur ; il dit pourquoi (voir [Ligne de commande et connexion](start/admin.md)). Un hôte dont vous n'avez pas configuré la connexion renvoie une redirection, que le programme signale au lieu de la suivre.

**Avec l'application.** Après une connexion en ligne de commande, l'application clone et synchronise avec le même jeton.

**Quitter une machine.** `configmagic logout <hôte>` supprime le jeton et le mot de passe Fossil gardé.
"""))

# ---- features.md
PAGES["en"]["features.md"] = dict(depth=0, fig=("ways", "Four ways in: native Fossil, the desktop app, the administration site and the phone app all reach the same project"), scen=None)
PAGES["fr"]["features.md"] = dict(depth=1, fig=("ways", "Quatre façons d'entrer : Fossil natif, l'application de bureau, le site d'administration et l'appli mobile atteignent le même projet"), scen=None)

# ---- recover diagram goes into admin.md (CLI) next to the branches section: handled below

if __name__ == "__main__":
    for lang in ("en", "fr"):
        base = D if lang == "en" else D / "fr"
        for rel, spec in PAGES[lang].items():
            path = base / rel
            if spec["fig"]:
                name, alt = spec["fig"]
                f = fig(spec["depth"], name, alt, lang)
                after_intro(path, f"diagram-{name}", f)
            if spec["scen"]:
                head, body = spec["scen"]
                append(path, head, body)
    print("done")
