# Gestion de configuration (CMDB)

**Alpha.** Une fonction particulière, encore en cours de mise au point : ce qu’elle garde, et comment, peut changer.

Une CMDB répond à quatre questions : **qu’avons-nous, qui s’en occupe, comment les choses sont-elles liées, et qu’est-ce qui arrive ?** ConfigMagic y répond pour les particuliers, les professionnels et les petites organisations, avec des fichiers texte gardés dans un projet, avec leur historique.

Il faut la version 0.2.8 ou plus récente.

## Comment c’est rangé

| Quoi | Où c’est gardé |
|---|---|
| Chaque ordinateur, serveur, abonnement, changement, incident… | un fichier chacun, dans le dossier de son genre |
| Le comment et le pourquoi : procédures, contacts, décisions, accès | le wiki |
| Le travail du jour et la conversation | les tickets |
| La discussion | le forum |

L’**Inventaire** est une liste lue dans les fichiers. Il n’y a pas de base à part : ce que dit le fichier fait foi, et l’historique dit qui l’a changé et quand.

## Ce que ce n’est pas

- Il ne découvre pas les machines : vous, ou vos scripts, écrivez les fiches.
- Il n’envoie pas de rappels : regardez l’Inventaire.
- Il n’impose pas de validations et ne mesure pas les délais.
- Il ne garde jamais de mots de passe : seulement **où** ils sont.

## La suite

- [Créer un projet](setup.md)
- [Inventaire : ajouter, lister, modifier](inventory.md)
- [Changements, incidents, mises en production](operations.md)
- [Commandes](orders.md)
- [Qui peut quoi](people.md)
- [Tous les genres de fiches](records.md)
