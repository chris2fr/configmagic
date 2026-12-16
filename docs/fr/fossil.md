# Pourquoi Fossil

[English](../fossil.md) · **Français**

ConfigMagic utilise [Fossil SCM](https://fossil-scm.org) pour gérer la configuration. Fossil convient bien à cet usage :

| Besoin | Ce que Fossil apporte |
|---|---|
| Un seul endroit pour tout | Gestion de versions, wiki, tickets, forum et interface web dans un seul programme et un seul fichier. |
| Facile à héberger et à sauvegarder | Un dépôt est un seul fichier SQLite. Copiez-le et vous avez une sauvegarde complète. |
| Historique fiable | Les validations sont immuables et identifiées par leur empreinte. L'historique n'est jamais réécrit en silence, ce qu'on attend pour un audit. |
| Fonctionne hors ligne, synchronise plus tard | Entièrement distribué : validez en local, puis `sync` vers un serveur quand c'est possible. |
| Documentation à côté de la configuration | Le wiki et les tickets intégrés notent *pourquoi* un changement a été fait et *où* sont les identifiants. |

## Un dépôt par projet

Chaque projet (un système, un serveur, un client) a son propre dépôt, rangé dans `~/.configmagic/repos/<projet>.fossil`. Un projet peut être partagé, sauvegardé ou retiré sans toucher aux autres.

## Politique sur les secrets

ConfigMagic documente **où** sont les mots de passe et identifiants et **comment y accéder**, jamais les secrets eux-mêmes. Écrivez `db_password = voir le coffre : kv/prod/db`, pas le mot de passe. La commande `configmagic commit` recherche les identifiants et refuse de valider tout ce qui y ressemble.

## Un format ouvert

Le dépôt est un fichier Fossil ordinaire : vous pouvez toujours l'utiliser sans ConfigMagic, voir [Utiliser Fossil sans ConfigMagic](without-configmagic.md).
