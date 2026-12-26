# Par où commencer

ConfigMagic est un carnet que vous partagez à propos de vos systèmes : ce qui est déployé, où c’est, à qui ça appartient, et **où sont rangés les mots de passe et comment y accéder** (jamais les mots de passe eux-mêmes). Chaque système, serveur ou client est un **projet** : un seul fichier avec tout son historique, sur un serveur partagé pour que tout le monde voie la même chose, et que vous pouvez copier et garder.

Choisissez le parcours qui correspond à ce que vous faites :

| Je suis… | Je veux… | Aller à |
|---|---|---|
| Un collègue qui doit **lire et modifier des notes** | Ouvrir le projet dans un navigateur, modifier le wiki, ajouter un ticket. Rien à installer. | [Je viens d'arriver](joined.md) |
| Quelqu'un qui **travaille sur les fichiers** (configs, documents) | Installer l'application, copier un projet sur mon ordinateur, modifier des fichiers, partager mes changements. | [Travailler avec les fichiers : l'application](app.md) |
| Quelqu'un qui travaille dans **Visual Studio Code** | Voir les changements, valider et synchroniser sans quitter l'éditeur. | [VS Code](vscode.md) |
| Quelqu'un qui n'a **qu'un téléphone** | Lire, modifier le wiki, écrire des tickets. | [Sur votre téléphone](phone.md) |
| Un **membre technique de l'équipe ou administrateur** | Utiliser la ligne de commande, les branches, les fusions, l'authentification unique, réparer une erreur. | [Ligne de commande et connexion](admin.md) |
| La personne qui **gère le serveur** | Mettre un projet en ligne, donner l'accès, configurer la connexion. | [Héberger un projet](hosting.md) |
| La personne qui **démarre un projet** | Décider de ce qu'il contient et de ce qui n'y entre jamais. | [Quoi écrire](writing.md) |

Vous ne savez pas quelle partie utiliser ? Voyez [Ce que fait chaque partie](../features.md).

## L'image en une minute

1. Un projet vit sur un **serveur** (par exemple `https://hub.configmagic.com/f/sviatlana`). On s'y connecte une fois avec l'authentification unique de l'équipe.
2. Dans un **navigateur**, on peut le lire et modifier son **wiki** et ses **tickets**. C'est tout ce qu'il faut à la plupart des gens.
3. Pour avoir aussi les **fichiers** (configuration, scripts, documents), l'**application** ConfigMagic copie le projet sur votre ordinateur. Vous modifiez des fichiers, vous **validez** (Commit : enregistrer une version avec un message), puis vous **synchronisez** (Sync : échanger les changements avec le serveur).
4. L'historique n'est jamais perdu : chaque version est conservée et on peut revenir à n'importe laquelle.
5. ConfigMagic **refuse d'enregistrer ce qui ressemble à un mot de passe ou une clé**. Écrivez *où* le secret est rangé (« coffre : kv/prod/db »), pas le secret.

## Qui est qui

<table><tr>
<td style="text-align:center"><img src="../img/cat.svg" alt="Le chat" width="80"><br><b>Le chat</b><br>est un guide dont le rôle change d'une image à l'autre. Ici, il garde le projet et tout son historique.</td>
<td style="text-align:center"><img src="../img/dog.svg" alt="Le chien" width="80"><br><b>Le chien</b><br>c'est vous, l'utilisateur, et aussi ConfigMagic : le programme et le site qui gardent tout en ordre, avec une souris d'ordinateur.</td>
<td style="text-align:center"><img src="../img/ladybug.svg" alt="La coccinelle" width="80"><br><b>La coccinelle</b><br>c'est un changement, comme la correction d'un bug : une nouvelle version de quelque chose.</td>
</tr></table>

Le chien, avec ConfigMagic, garde un changement, et il est gardé pour tout le monde, avec son historique.

![L'utilisateur (chien, avec ConfigMagic) travaille sur un changement (coccinelle), gardé dans un projet Fossil que les autres peuvent lire](../img/diagram-overview.fr.svg)

## Les mots que vous croiserez

| Mot | Sens |
|---|---|
| **Projet** | Un système, un serveur ou un client : ses fichiers, son wiki, ses tickets et son historique. |
| **Commit (valider)** | Enregistrer une version de vos changements, avec un court message qui dit pourquoi. |
| **Sync (synchroniser)** | Envoyer vos validations au serveur et recevoir celles des autres. |
| **Branche** | Une ligne de travail séparée, pour essayer sans gêner la principale. |
| **Fossil** | Le programme en dessous. ConfigMagic l'encadre ; vous avez rarement besoin de le connaître. |
