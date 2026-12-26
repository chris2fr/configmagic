# Glossaire

Les mots de ConfigMagic pour un projet.

| Terme | Aussi écrit | Ce que c’est |
|---|---|---|
| **Identifiant du projet** (Project ID) | `project-id` | Le nom court qu’on lit et qu’on tape, de 3 à 32 caractères (minuscules, chiffres, `-` `_` `.`). Il fait partie des adresses du projet, comme `/f/<project-id>` : on le choisit une fois. |
| **Empreinte du projet** (Project Hash) | le *project code* de Fossil | L’identifiant que Fossil-SCM donne au dépôt. Deux copies de même empreinte sont le même projet. Technique : rarement ou jamais montré. |
| **Nom du projet** (Project Name) | `project-name` dans Fossil | Le titre long du projet, pour les personnes. Gardé dans Fossil et affiché par le Hub. |
| **Description du projet** (Project Description) | `project-description` dans Fossil | Ce dont il s’agit. Gardée dans Fossil et affichée par le Hub. Obligatoire quand on demande un projet. |

## Qui administre quoi

| Nom | Ce qu’il couvre | Où |
|---|---|---|
| **Fossil Setup** | Les utilisateurs, droits et réglages du dépôt lui-même | Les pages de Fossil sous `/f/<project-id>/setup/` |
| **Project Admin** | Les comptes, listes d’accès et la visibilité d’un projet | `/app/<project-id>/admin/` |
| **Hub Admin** | ConfigMagic dans son ensemble : qui administre, les nouveaux projets | `/hub/admin/` |

Aujourd’hui, on est Project Admin d’un projet quand on y a le droit Admin ou Setup de Fossil, ou quand on est Hub Admin. La machine qui héberge le Hub et les comptes de l’authentification unique sont gérés en dehors de ConfigMagic.

Project Admin a une vue par partie, `users/`, `access/`, `downloads/` et `general/` après son adresse ; Hub Admin a `requests/`, `access/` et `settings/`.
