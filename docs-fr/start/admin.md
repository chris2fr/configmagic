# Ligne de commande et connexion

Pour les membres techniques de l'équipe et les administrateurs. Tout ce que fait l'application existe aussi en commandes `configmagic`. Voir le [guide de la ligne de commande](../cli.md) pour la liste complète.

![Se connecter une fois : vous approuvez un code dans le navigateur, ConfigMagic garde le jeton et l'ajoute aux requêtes](../img/diagram-sso.fr.svg)

## Aide-mémoire

```bash
configmagic clone https://sviatlana.configmagic.com/ sviatlana   # copier un projet ici
cd sviatlana
configmagic status                  # ce qui a changé
configmagic diff                    # voir les changements
configmagic commit -m "pourquoi"    # enregistrer une version (recherche de secrets)
configmagic sync                    # échanger avec le serveur
configmagic log                     # historique
configmagic gui                     # l'interface dans le navigateur
configmagic ui                      # l'interface web propre à Fossil
```

## Se connecter aux serveurs derrière l'authentification unique

Certains serveurs (par exemple TerrAfrik) sont derrière la connexion de l'équipe. Fossil seul ne peut pas la franchir ; ConfigMagic le peut. Connectez-vous une fois par serveur :

```bash
configmagic login --issuer https://<keycloak>/realms/<realm> --client-id <client> \
                  --fossil-user <votre-nom> https://<hôte>/
```

Il affiche un code et une adresse web et l'ouvre. Approuvez la connexion dans le navigateur. Ensuite `clone` et `sync` marchent comme d'habitude, et l'application utilise la même connexion. Détails, prérequis et risques : [Authentification unique](../sso.md).

Demandez à la personne qui gère le serveur l'adresse de l'émetteur et le nom du client. **Attention :** ce chemin de connexion n'a été testé que sur des serveurs de test ; signalez tout problème avec un vrai serveur.

## Branches, fusions, erreurs

| Je veux… | Faire |
|---|---|
| Essayer à part | `configmagic branch new <nom>` |
| Revenir à la ligne principale | `configmagic switch trunk` |
| Ramener une branche | `configmagic merge <nom>`, vérifier, puis `configmagic commit -m "..."` |
| Abandonner une fusion | `configmagic undo` |
| Voir une version plus ancienne | `configmagic rollback <version>`, puis `configmagic update` pour revenir |
| Jeter mes modifications d'un fichier | `configmagic revert <fichier>` |
| La validation est refusée (secret) | Remplacez le secret par une note disant où il est rangé, validez de nouveau. Seulement si vous êtes sûr : `CONFIGMAGIC_ALLOW_SECRETS=1` pour cette seule validation |
| La synchronisation dit que je suis en retard | `configmagic update`, vérifier, valider si besoin, `configmagic sync` |

## Si un secret a été validé par erreur

Considérez le secret comme exposé : **changez-le d'abord**. Demandez ensuite à la personne qui gère le serveur comment retirer la version (l'historique est conservé exprès : c'est une action délibérée d'administrateur).

## Où sont les choses

Dépôt : `~/.configmagic/repos/<projet>.fossil`. Dossier de travail : `~/ConfigMagic/<projet>/` par défaut. Paramètres : `~/.configmagic/`. Sauvegardez à la fois le fichier `.fossil` et votre dossier de travail.

## Vous faites tourner un serveur ?

Administration des utilisateurs et des e-mails, déploiement et sauvegardes : [Administration technique](../admin/index.md).

## Scénarios

**Une nouvelle machine.** Installez le programme, `configmagic login …` une fois par serveur (il affiche une adresse et un code, et les répète chaque minute pendant qu'il attend ; une seule connexion couvre tous les sites de configmagic.com), puis `configmagic clone`. Si la page dit que vous êtes déjà connecté sous un autre nom, déconnectez-vous du service de connexion ou utilisez une fenêtre privée ([détails](../sso.md)).

**Le jeton a expiré.** Les jetons durent quelques minutes mais sont renouvelés pour vous. Si la connexion elle-même a expiré, la commande le dit et vous demande de relancer `configmagic login`.

**`clone` se termine par « 502 Bad Gateway ».** La requête n'a jamais atteint le serveur. ConfigMagic affiche maintenant d'abord la vraie raison : un nom qui ne se résout pas, rien qui écoute, ou un serveur sans certificat pour ce nom (souvent un projet qui n'existe pas encore sur ce serveur).

**Scripts et vérifications.** `configmagic status` et `configmagic diff` ne changent rien et peuvent être lancés n'importe où. `configmagic log` montre qui a changé quoi, et quand.

**Je travaille seulement en SSH.** Utilisez `configmagic ui` pour les pages web de Fossil sur votre propre copie, ou la ligne de commande partout ; voir [Héberger un projet](hosting.md#synchroniser-par-ssh) pour les serveurs qui acceptent SSH.

**J'ai changé d'avis sur une fusion ou une mise à jour.** `configmagic undo`, puis vérifiez avec `configmagic status`.

**La commande se termine par « Access denied: … may not … ».** Elle nomme la personne que le serveur a vue, par exemple `alice@example.org, Fossil account alice`, ce qui a été refusé, et affiche une ligne commençant par `>` à envoyer à la personne qui gère le serveur, comme « Please give alice@example.org access to the project "sviatlana" on example.org ». Si le message dit plutôt que la connexion n'a pas été acceptée, relancez `configmagic login`. (Ce message de la ligne de commande est en anglais ; l'application le formule en français.)
