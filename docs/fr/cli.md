# Guide de la ligne de commande

[English](../cli.md) · **Français**

`configmagic` est un unique programme Go statique (Linux, macOS, Windows ; amd64 et arm64) qui encadre Fossil. Les versions téléchargeables incluent Fossil : rien d'autre à installer ; seule la version arm64 pour Linux et les compilations maison utilisent le `fossil` de votre `PATH` (voir [Ce qu'il vous faut](index.md#ce-quil-vous-faut)). Téléchargez-le sur la [page des versions](https://github.com/chris2fr/configmagic/releases), ou compilez avec `make build`.

## Interface graphique

```bash
configmagic gui
```

Ouvre une interface web locale dans votre navigateur : lister et créer des projets, voir les modifications en attente et les différences, valider (avec la recherche de secrets), parcourir l'historique, revenir à une version antérieure, créer, changer et fusionner des branches. **Ouvrir le dossier** ouvre le dossier de travail d'un projet dans votre gestionnaire de fichiers ; saisissez un autre programme (par exemple `thunar` ou `nautilus --new-window`) dans le champ voisin pour l'utiliser à la place de celui du système. L'interface n'écoute que sur `127.0.0.1`, avec un jeton à usage unique dans l'adresse affichée au démarrage. Elle est en anglais ou en français, selon la langue de votre navigateur ; les liens EN | FR en haut du menu latéral permettent de changer. Les messages issus de Fossil restent en anglais.

## Application de bureau

Une fenêtre native (construite avec [Wails](https://wails.io)) avec la même interface que `configmagic gui`, plus un sélecteur de dossier natif. Téléchargez `ConfigMagic-macos-universal.zip`, `ConfigMagic-windows-amd64.zip` ou `ConfigMagic-linux-amd64.tar.gz` sur la page des versions. Les applications ne sont pas signées : sous macOS, faites un clic droit puis Ouvrir la première fois ; Windows affiche un avertissement SmartScreen. L'application suit la langue du système (anglais ou français).

**Entrée de menu sous Linux :** décompressez le `.tar.gz` et lancez `./install.sh`. Il installe le programme, un lanceur et une icône sous `~/.local`, et ConfigMagic apparaît dans votre menu d'applications (Manjaro/Arch : faites d'abord `sudo pacman -S webkit2gtk-4.1`).

**Ouvrir un existant :** la zone *Ouvrir un existant* du menu latéral ajoute comme projet un dossier qui est déjà un dossier de travail Fossil (par exemple créé avec `fossil open`). Rien n'est copié ni modifié.

L'application Linux a besoin de WebKitGTK 4.1 (Ubuntu 24.04 ou plus récent, Fedora, Arch). Pour la compiler vous-même, voir [Compiler et publier](build.md).

## Où sont rangées les choses

| Quoi | Où |
|---|---|
| Le dépôt Fossil (historique, branches, utilisateurs) | `~/.configmagic/repos/<projet>.fossil` |
| Le dossier de travail (les fichiers que vous modifiez) | `~/ConfigMagic/<projet>/` par défaut, ou le dossier choisi à la création ou au clonage |
| Quel projet est dans quel dossier, connexions SSO, choix du gestionnaire de fichiers | `~/.configmagic/` |

Définissez `CONFIGMAGIC_HOME` pour déplacer `~/.configmagic`. Sauvegardez à la fois le fichier `.fossil` et votre dossier de travail : l'historique est dans le premier, les modifications non validées dans le second.

## Installer Fossil

**Seulement si** vous utilisez la version arm64 pour Linux, ou compilez ConfigMagic vous-même, Fossil doit être installé (le programme vous indique la commande pour votre système s'il manque) :

| Système | Commande |
|---|---|
| Debian, Ubuntu | `sudo apt install fossil` |
| Fedora, RHEL | `sudo dnf install fossil` |
| Arch, Manjaro | `sudo pacman -S fossil` |
| macOS | `brew install fossil` |
| Windows | `scoop install fossil` ou `choco install fossil` |
| Autre | [téléchargements prêts à l'emploi](https://fossil-scm.org/home/uv/download.html) |

Pour utiliser votre propre Fossil plutôt que celui inclus, définissez `CONFIGMAGIC_FOSSIL=/chemin/vers/fossil` ou choisissez-le dans les Paramètres. Un serveur qui héberge des projets fait tourner Fossil comme serveur web et doit l'avoir installé ; voir [Héberger un projet](start/hosting.md).

## Démarrage rapide

```bash
configmagic init acme              # nouveau projet, dossier de travail ./acme
cd acme
cp /etc/nginx/nginx.conf .
configmagic commit -m "Import de la config nginx"
configmagic diff                   # après modification
configmagic log                    # historique
configmagic rollback <version>     # revenir à une version antérieure
configmagic update                 # retour à la dernière
configmagic ui                     # historique, wiki et tickets
```

## Commandes

| Commande | Rôle |
|---|---|
| `gui [--no-open] [--port N]` | Ouvre l'interface graphique |
| `clone <url> [projet] [dossier]` | Clone un dépôt Fossil distant dans un nouveau projet |
| `login`, `logout`, `sso` | Connexion aux serveurs derrière SSO, voir [SSO](sso.md) |
| `init <projet> [dossier]` | Crée un dépôt et un dossier de travail pour un projet |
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
