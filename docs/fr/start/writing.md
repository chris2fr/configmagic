# Quoi écrire

[English](../../start/writing.md) · **Français**

Un projet répond à une question pour la personne suivante : **« c'est quoi, c'est où, et à qui je demande ? »**

## La règle unique

Écrivez **où** un secret est rangé et **comment l'obtenir**, jamais le secret.

| À faire | À ne pas faire |
|---|---|
| `Mot de passe de la base : coffre de l'équipe, dossier Production, entrée « db-main ». Demander l'accès à Alex.` | `Mot de passe de la base : s3cret!` |
| `SSH vers le serveur : clé dans le coffre, entrée « ops-key ».` | Une clé privée collée |
| `Jeton d'API : créé dans le tableau de bord du fournisseur, Réglages → API ; responsable Sam.` | Le jeton |

ConfigMagic recherche les identifiants et refuse d'enregistrer un texte qui y ressemble. S'il se plaint d'une chose sans danger, reformulez ; ne passez outre que si vous êtes certain.

## Une organisation conseillée

Vous pouvez la changer, mais une habitude commune rend les projets lisibles par tous.

| Page ou fichier | Ce qu'il contient |
|---|---|
| **Accueil** (wiki) | Un paragraphe : ce qu'est le projet, à qui il appartient, comment les joindre. |
| **Architecture** | Ce qui tourne où, comment les éléments sont reliés (une liste simple ou un schéma). |
| **Accès** | Pour chaque système : comment entrer, **où sont rangés les identifiants**, qui peut donner l'accès. |
| **Contacts** | Responsables, fournisseurs, numéros de support, escalade. |
| **Procédures** | Comment faire les tâches régulières : renouveler un certificat, restaurer une sauvegarde, ajouter un utilisateur. |
| **Décisions** | Pourquoi les choses sont ainsi, avec les dates. |
| `config/` (fichiers) | Les vrais fichiers de configuration, version par version. |
| **Tickets** | Ce qui est à corriger ou à décider. |

## Bonnes habitudes

- Écrivez pour un collègue qui ne l'a jamais vu. Développez les sigles une fois.
- Datez ce qui se périme (« vérifié 2026-12 »).
- Validez souvent, avec un message qui dit **pourquoi**.
- Si vous changez un système, changez sa page le jour même.
- Quand quelqu'un part, relisez la page *Accès* pour voir ce qu'il pouvait atteindre.

## Démarrer un nouveau projet

1. Dans l'application : **Nouveau projet**, avec un nom court (lettres, chiffres, `.`, `_`, `-`).
2. Remplissez **Détails** (nom affiché et description) pour que les gens le reconnaissent.
3. Écrivez la page d'accueil et les pages conseillées ci-dessus.
4. Demandez à la personne qui gère le serveur de l'héberger ([Héberger un projet](hosting.md)).
