# Un exemple : où est-ce que j’ai mis ça ?

Où est-ce que j’ai mis ça ? C’était quoi, ce mot de passe ? C’est moi qui ai fait ça ? ConfigMagic aide à répondre : notez comment vos systèmes sont configurés, et où sont les mots de passe (jamais les mots de passe eux-mêmes), projet par projet.

## Un projet pour un serveur

1. **Créez le projet** « serveur-web » (bouton **Nouveau projet** de l’[application](app.md)).
2. **Wiki :** une page pour le serveur : à quoi il sert, où il est, ce qui y est installé, comment le redémarrer.
3. **Mots de passe :** notez *où* ils se trouvent (« coffre de l’équipe, entrée serveur-web »), jamais les mots de passe eux-mêmes.
4. **Tickets :** un ticket pour chaque changement ou panne : ce qui a été demandé, fait, et par qui.
5. **Fichiers :** les fichiers de configuration, avec un message à chaque enregistrement.
6. **Synchronisez :** vos collègues ont la même chose, avec tout l’historique.

Six mois plus tard, « c’est moi qui ai fait ça ? » se répond dans l’historique. [Quoi écrire](writing.md) et [les pages prêtes à remplir](templates.md) vont plus loin.

L’idée : tout mettre au même endroit, avec une même façon de faire partagée par au moins trois personnes.

## Qui est qui

<table><tr>
<td style="text-align:center"><img src="../../img/cat.svg" alt="Le chat" width="80"><br><b>Le chat</b><br>est un guide dont le rôle change d'une image à l'autre. Ici, il garde le projet et tout son historique.</td>
<td style="text-align:center"><img src="../../img/dog.svg" alt="Le chien" width="80"><br><b>Le chien</b><br>c'est vous, l'utilisateur, et aussi ConfigMagic : le programme et le site qui gardent tout en ordre, avec une souris d'ordinateur.</td>
<td style="text-align:center"><img src="../../img/ladybug.svg" alt="La coccinelle" width="80"><br><b>La coccinelle</b><br>c'est un changement, comme la correction d'un bug : une nouvelle version de quelque chose.</td>
</tr></table>

![L'utilisateur (chien, avec ConfigMagic) travaille sur un changement (coccinelle), gardé dans un projet Fossil que les autres peuvent lire](../img/diagram-overview.fr.svg)
