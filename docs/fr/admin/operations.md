# Exploitation

[English](../../admin/operations.md) · **Français**

## Sauvegardes

Sauvegardez les fichiers `.fossil`, le dossier `emails`, `admins.txt` et le journal d'audit. Un dépôt Fossil est un fichier SQLite : arrêtez les écritures ou utilisez `fossil backup` (ou `sqlite3 .backup`) pour une copie cohérente.

## Tâches courantes

| Tâche | Où |
|---|---|
| Faire entrer quelqu'un | Ajouter l'e-mail sur le site d'administration ; créer le compte là ou le laisser se créer à la première connexion |
| Quelqu'un part | Retirer l'e-mail, puis supprimer ou rétrograder le compte |
| Mot de passe perdu | « Nouveau mot de passe » ; le transmettre par un autre canal que la demande |
| Confier un projet à une équipe | Nommer l'un d'eux administrateur `a`, puis vérifier la règle du dernier administrateur |
| Rendre un projet privé | `fossil user capabilities nobody "" -R <fichier>` et de même pour `anonymous` |

## Dépannage

| Symptôme | Cause probable |
|---|---|
| 401 partout | Le proxy ne met aucun en-tête d'e-mail, ou `--user-header` en nomme un autre |
| 403 pour un administrateur de projet | Son identifiant Fossil n'est pas exactement son e-mail en minuscules, ou il n'a pas `a`/`s` |
| Projet absent de la liste | Pas de `<projet>.fossil` dans `--repos`, nom à caractères inhabituels, ou la personne ne l'administre pas |
| Erreurs « fossil: ... » | Fossil introuvable, ou l'utilisateur du service ne peut pas écrire le fichier ou son dossier |
| Impossible de rétrograder | Règle du dernier administrateur ; en nommer un autre d'abord |
| Changements non visibles aussitôt | Les lectures sont mises en cache quelques secondes |

## Limites connues

- Les mots de passe passent à Fossil en ligne de commande, brièvement visibles des autres utilisateurs de la machine. Gardez un serveur à usage unique.
- Les comptes créés ici ont un mot de passe aléatoire que la personne ne connaît pas : elle se connecte par l'authentification unique, ou demande un nouveau mot de passe.
- Pas d'historique des états passés au-delà du journal d'audit.
