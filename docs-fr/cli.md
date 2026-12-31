# Guide de la ligne de commande

`configmagic` est un unique programme Go statique (Linux, macOS, Windows ; amd64 et arm64) qui encadre Fossil. Les versions téléchargeables incluent Fossil : rien d'autre à installer ; seule la version arm64 pour Linux et les compilations maison utilisent le `fossil` de votre `PATH` (voir [Installer Fossil](fossil.md#installer-fossil)). Pour le télécharger et l'installer, voir [Télécharger et installer](download.md) ; ou compilez avec `make build`.

## Un seul programme

| Commande | Ce qu’elle fait |
|---|---|
| `configmagic` | ouvre l’application de bureau là où elle est installée et où il y a un écran |
| `configmagic cli …` ou `cmcli …` | la ligne de commande, sans jamais ouvrir de fenêtre |
| `configmagic webapp` | l’interface graphique dans votre navigateur (`gui` est la même) |
| `configmagic desktop` | l’application de bureau |
| `configmagic hub` | le [serveur](admin/server.md) |
| `man configmagic` | la page de manuel (installée sous Linux) |

## Interface graphique

Ce que fait `configmagic` sans argument dépend de la façon dont il est lancé. Avec un double-clic (sous Windows, ou depuis un bureau Linux), il ouvre cette interface et s’arrête quand vous fermez la page. Tapé dans un terminal, il affiche l’aide ; `configmagic help` aussi. Sous macOS, le double-clic ouvre un Terminal, c’est donc l’aide qui s’y affiche : tapez `configmagic gui`, ou utilisez l’application Configmagic.

```bash
configmagic gui
```

Ouvre une interface web locale dans votre navigateur : lister et créer des projets, voir les modifications en attente et les différences, valider (avec la recherche de secrets), parcourir l'historique, revenir à une version antérieure, créer, changer et fusionner des branches. **Ouvrir le dossier** ouvre le dossier de travail d'un projet dans votre gestionnaire de fichiers ; saisissez un autre programme (par exemple `thunar` ou `nautilus --new-window`) dans le champ voisin pour l'utiliser à la place de celui du système. L'interface n'écoute que sur `127.0.0.1`, avec un jeton à usage unique dans l'adresse affichée au démarrage. Elle est en anglais ou en français, selon la langue de votre navigateur ; les liens EN | FR en haut du menu latéral permettent de changer. Les messages issus de Fossil restent en anglais.

## Application de bureau

Une fenêtre native (construite avec [Wails](https://wails.io)) avec la même interface que `configmagic gui`, plus un sélecteur de dossier natif. Téléchargez-la et installez-la depuis [Télécharger et installer](download.md) (Linux, Windows ; macOS sur demande). L'application suit la langue du système (anglais ou français).

**Ouvrir un existant :** l’écran d’accueil de l’application (**Ouvrir un existant**) ajoute comme projet un dossier qui est déjà un dossier de travail Fossil (par exemple créé avec `fossil open`). Rien n'est copié ni modifié.

## Où sont rangées les choses

| Quoi | Où |
|---|---|
| Le dépôt Fossil (historique, branches, utilisateurs) | `~/.configmagic/repos/<projet>.fossil` |
| Le dossier de travail (les fichiers que vous modifiez) | `~/ConfigMagic/<projet>/` par défaut, ou le dossier choisi à la création ou au clonage |
| Quel projet est dans quel dossier, connexions SSO, choix du gestionnaire de fichiers | `~/.configmagic/` |

Définissez `CONFIGMAGIC_HOME` pour déplacer `~/.configmagic`. Sauvegardez à la fois le fichier `.fossil` et votre dossier de travail : l'historique est dans le premier, les modifications non validées dans le second.

## Démarrage rapide

```bash
configmagic init acme              # nouveau projet, dossier de travail ./acme
configmagic init acme --template servers --lang fr   # avec des pages et des fichiers à remplir (v0.2.7)
cd acme
cp /etc/nginx/nginx.conf .
configmagic commit -m "Import de la config nginx"
configmagic diff                   # après modification
configmagic log                    # historique
configmagic rollback <version>     # revenir à une version antérieure
configmagic update                 # retour à la dernière
configmagic ui                     # historique, wiki et tickets
```

Le nom d’un nouveau projet ne contient que des minuscules, des chiffres, `.`, `_` et `-`, et commence par une lettre ou un chiffre : il nomme le projet, son fichier de dépôt et son adresse sur le serveur. Les projets créés avant gardent leur nom.

## Commandes

| Commande | Rôle |
|---|---|
| `gui [--no-open] [--port N]` | Ouvre l'interface graphique |
| `autosync on\|off\|check` | Active ou désactive l’auto-sync ; `check` essaie une à une les étapes nécessaires et dit laquelle échoue |
| `clone <url> [projet] [dossier]` | Clone un dépôt Fossil distant dans un nouveau projet |
| `login`, `logout`, `sso` | Connexion aux serveurs derrière SSO, voir [SSO](sso.md) |
| `init <projet> [dossier]` | Crée un dépôt et un dossier de travail pour un projet. `--template servers`, `estate`, `operations`, `client` ou `office` le commence avec des pages, des fichiers et des types de tickets, dans la langue de `--lang` (`en`, `fr`, `ru`) |
| `example [projet] [dossier]` | Un projet rempli d’un exemple inventé de gestion de configuration (`--lang en\|fr`) |
| `inventory [--csv]` | Liste ce qui a été ajouté à ce projet (ordinateurs, matériel, abonnements, gestionnaires de mots de passe, serveurs, services), les échéances d’abord. `--csv` pour un tableur. |
| `list` | Liste les projets de cette machine |
| `add`, `status`, `diff` | Suivre des fichiers, voir les changements |
| `commit -m <msg>` / `snapshot` | Ajoute et retire des fichiers, recherche des secrets, valide |
| `log` | Chronologie des changements |
| `branch` / `branch new <nom>` | Liste les branches, ou en crée une et s'y place |
| `switch <branche>` | Passe sur une autre branche (arbre propre requis) |
| `merge [--integrate] <branche>` | Fusionne une branche dans la courante ; le résultat reste non validé. `--integrate` ferme la branche fusionnée à la validation |
| `undo` | Annule la dernière fusion, mise à jour ou restauration |
| `rollback <version>` / `update` / `revert` | Parcourt l'historique, abandonne les modifications |
| `ui` | Interface web de Fossil |
| `remote [url]` | Affiche ou définit le serveur distant |
| `sync` | Envoie et reçoit les changements avec le serveur distant |
| `settings [nom [valeur]]` | Affiche ou modifie les réglages Fossil (l'interface édite `autosync` et les motifs ignore/binary/clean) |
| `fossil <args>` | Accès direct à Fossil |

Définissez `CONFIGMAGIC_HOME` pour changer l'emplacement des dépôts (par défaut `~/.configmagic`). Définissez `CONFIGMAGIC_ALLOW_SECRETS=1` pour passer outre la recherche de secrets le temps d'une validation.

## Branches et fusions

```bash
configmagic branch new tuning      # crée et bascule
# modifier, puis
configmagic commit -m "plus de workers"
configmagic switch trunk
configmagic merge tuning           # préparé, non validé
configmagic commit -m "fusion de tuning"
```

Une fusion avec conflits laisse des marqueurs de conflit dans les fichiers. `commit` refuse de les enregistrer : corrigez les fichiers puis validez, ou lancez `configmagic undo` pour abandonner la fusion. Les noms de branche peuvent contenir lettres, chiffres, `.`, `_`, `/` et `-`.

## Tests

```bash
make test    # go test ./... (Fossil doit être installé)
make dist    # compile toutes les plateformes dans dist/
```

Voir [Compiler et publier](build.md) pour inclure Fossil et publier une version.
