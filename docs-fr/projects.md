# Local, Public, Protégé, Privé

Un projet ConfigMagic est un seul fichier de dépôt Fossil. Deux questions disent de quelle sorte il est : **où est-il**, et, s’il est sur un Hub, **qui peut le voir**.

## Où il est : Local, sur le Hub, ou les deux

- **Local :** une copie sur votre ordinateur. Il ne faut ni compte ni serveur, et personne d’autre ne la voit.
- **Sur le Hub :** un projet à `hub.configmagic.com` (ou sur votre propre serveur). Il est toujours **Public**, **Protégé** ou **Privé**.
- **Les deux :** votre copie locale est liée à un projet du Hub, et les deux échangent leurs changements :
    - **de façon lâche**, quand vous appuyez sur **Synchroniser** (synchronisation automatique désactivée), ou
    - **de façon étroite**, à chaque validation et à intervalle régulier (synchronisation automatique active).

Un projet local peut être lié au Hub plus tard (**Lier au Hub**), et un projet du Hub peut être copié sur votre ordinateur (**Cloner**). L’application de téléphone ne garde aucune copie : elle ne montre que les projets du Hub.

## Qui peut voir un projet du Hub

| | Public | Protégé | Privé |
|---|---|---|---|
| Qui sait qu’il existe | tout le monde | tout le monde | ses membres seulement |
| Lire fichiers, wiki, tickets, forum | tout le monde | ses membres | ses membres |
| Ouvrir des tickets, commenter, écrire au forum | toute personne connectée | ses membres | ses membres |
| Écrire le wiki, modifier les fichiers | ses membres | ses membres | ses membres |

*Ses membres* sont les adresses et domaines de la liste du projet ; ce que chacun peut faire dépend de ses droits dans le projet. **Privé** est le réglage par défaut. **Protégé** convient à un groupe dont le travail peut être connu sans être lu : il s’est appelé *Groupe* un court moment.

Ce sont les règles à partir de la v0.4.4. Comment les régler, et le détail : [le site d’administration](admin/site.md#prive-protege-ou-public).
