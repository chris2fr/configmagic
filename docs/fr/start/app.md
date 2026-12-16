# Travailler avec les fichiers : l'application

[English](../../start/app.md) · **Français**

Utilisez l'application quand vous voulez les **fichiers** du projet sur votre ordinateur : configuration, scripts, documents. Vous les modifiez avec vos outils habituels, puis vous partagez vos changements.

## 1. Installer

Téléchargez depuis la [page des versions](https://github.com/chris2fr/configmagic/releases).

| Système | Téléchargement | Ensuite |
|---|---|---|
| Windows | `ConfigMagic-windows-amd64.zip` | Décompressez et ouvrez `ConfigMagic.exe`. Windows peut signaler un éditeur inconnu : *Informations complémentaires → Exécuter quand même*. |
| Windows sur Arm (PC Snapdragon, Windows sur Mac avec Parallels) | `ConfigMagic-windows-arm64.zip` | Mêmes étapes. Version native avec Fossil inclus ; l'auteur ne l'a pas encore lancée sur du vrai matériel Arm. La version amd64 fonctionne aussi, par l'émulation de Windows. |
| macOS | `ConfigMagic-macos-universal.zip` | Décompressez, puis **clic droit sur l'application → Ouvrir** la première fois. |
| Linux | `ConfigMagic-linux-amd64.tar.gz` | Décompressez et lancez `./install.sh`. ConfigMagic apparaît dans votre menu. Sous Manjaro/Arch, faites d'abord `sudo pacman -S webkit2gtk-4.1`. |

Les applications ne sont pas encore signées, d'où ces avertissements. Le téléchargement inclut le programme Fossil dont elle a besoin sous Linux, Windows et macOS.

## 2. Copier un projet sur votre ordinateur

Si le projet est derrière la connexion de l'équipe, **connectez-vous d'abord une fois** (voir [Ligne de commande et connexion](admin.md#se-connecter-aux-serveurs-derriere-lauthentification-unique)). L'application peut utiliser cette connexion, mais l'étape de connexion elle-même se fait pour l'instant en ligne de commande.

Dans le menu latéral, sous **Cloner**, saisissez l'adresse du projet (par exemple `https://sviatlana.configmagic.com/`) et un nom, puis **Cloner**. Le projet apparaît dans la liste.

Si vous avez déjà un projet sur votre ordinateur (un dossier ou un fichier `.fossil`), utilisez plutôt **Ouvrir un existant**.

## 3. Modifier des fichiers

Cliquez sur **Ouvrir le dossier** pour ouvrir le dossier de travail du projet dans votre gestionnaire de fichiers. Modifiez les fichiers comme d'habitude. De retour dans ConfigMagic, **Modifications en attente** liste ce que vous avez changé ; **Voir les différences** montre précisément quoi.

## 4. Enregistrer une version (Valider)

Saisissez un court message qui dit **pourquoi** (« ajout du serveur de sauvegarde à l'inventaire ») et appuyez sur **Valider**.

ConfigMagic vérifie d'abord l'absence de mots de passe et de clés. S'il vous arrête, il nomme le fichier : remplacez le secret par une note disant *où il est rangé*, puis validez de nouveau.

## 5. Partager (Synchroniser)

Appuyez sur **Synchroniser** pour envoyer vos versions au serveur et recevoir celles des autres. Avec **Synchroniser automatiquement à la validation** cochée, cela se fait à chaque validation.

S'il dit que votre copie est en retard, appuyez sur **Revenir à la dernière**, vérifiez le résultat, validez si besoin, et synchronisez de nouveau.

## 6. Regarder, annuler, revenir en arrière

- **Historique** liste toutes les versions. **Aller à une version** revient à une version antérieure ; **Revenir à la dernière** y retourne.
- Les **Branches** permettent d'essayer à part. **Fusionner** les ramène ; le résultat reste non enregistré pour que vous le vérifiiez, et **Annuler la dernière fusion** l'abandonne.
- **Ouvrir l'interface Fossil** ouvre l'interface web complète de Fossil pour votre copie (chronologie, wiki, tickets, navigateur de fichiers).

## Paramètres et menus

**Fichier → Paramètres** (Ctrl+,) règle la langue, le thème, le dossier où les nouveaux projets sont copiés, votre gestionnaire de fichiers et le Fossil à utiliser. Le menu propose aussi **Ouvrir dans le navigateur** (la même interface dans un onglet).

## Langue

L'interface existe en anglais et en français (EN | FR en haut du menu latéral).
