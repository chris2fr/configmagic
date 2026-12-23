# Quoi écrire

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

À copier : des [pages prêtes à remplir](templates.md) pour l'accueil, un serveur, les accès, une procédure, une panne, un fournisseur, une personne qui arrive ou qui part.

## Bonnes habitudes

- Écrivez pour un collègue qui ne l'a jamais vu. Développez les sigles une fois.
- Datez ce qui se périme (« vérifié 2026-12 »).
- Validez souvent, avec un message qui dit **pourquoi**.
- Si vous changez un système, changez sa page le jour même.
- Quand quelqu'un part, relisez la page *Accès* pour voir ce qu'il pouvait atteindre.

## Démarrer un nouveau projet

1. Dans l'application : **Nouveau projet**, avec un nom court (lettres minuscules, chiffres, `.`, `_`, `-`). À partir de v0.2.7, **Commencer avec** peut le remplir : serveurs et services, un client, une association ou un petit bureau. Vous obtenez une page d'accueil, des pages à compléter là où vous voyez `…`, des fichiers d'exemple et des types de tickets adaptés. Tout peut être changé ou supprimé.

À partir de v0.2.7, **Ajouter…**, sur l’écran **CMDB** du projet (**Base → Local → CMDB**, à partir de v0.3.1), écrit un nouveau serveur, service ou accès à partir d'un court formulaire. Un serveur ou un service devient un fichier, à valider avec le reste ; un accès devient une ligne de la page Accès.

2. Remplissez **Détails** (nom affiché et description) pour que les gens le reconnaissent.
3. Écrivez la page d'accueil et les pages conseillées ci-dessus.
4. Demandez à la personne qui gère le serveur de l'héberger ([Héberger un projet](hosting.md)).

## Scénarios

**J'ai trouvé un mot de passe dans un fichier.** Ne le laissez pas là et ne le validez pas. Changez d'abord le mot de passe (considérez-le comme exposé), puis remplacez-le dans le fichier par l'endroit où le nouveau est gardé : « vault: kv/prod/db, demander l'accès à l'équipe plateforme ». ConfigMagic refuse les validations qui ressemblent à des secrets, vous serez donc arrêté avant l'enregistrement.

**Où va un mode opératoire ?** Dans le wiki, une page par tâche (« renouveler le certificat TLS »), avec le *pourquoi* avant le *comment*. Faites un lien depuis la page du serveur pour que la personne qui arrive sur le serveur trouve le mode opératoire.

**À qui est-ce ?** Chaque page qui décrit un système dit à qui demander et comment le joindre. Une page sans responsable est la première chose à corriger.

**Je démarre un nouveau projet.** Faites d'abord une page sur ce que c'est, où ça tourne, à qui c'est, et où sont gardés ses secrets. Tout le reste est plus facile à ajouter à un projet déjà décrit.

## Ordinateurs, abonnements et le reste

Pour vos ordinateurs, ceux d’une famille ou d’une petite organisation : commencez le projet avec **Ordinateurs et abonnements**, ou prenez n’importe quel projet.

1. **Base → Local → CMDB**, **Ajouter…** : un ordinateur, un matériel, un abonnement, un gestionnaire de mots de passe ou un coffre, un serveur, un service ou un accès. Chaque réponse est une ligne d’un petit fichier texte, modifiable ensuite.
2. Le même écran **CMDB** les liste tous, le renouvellement ou la fin de garantie la plus proche en premier. Les dates dépassées sont en rouge. Écrivez les dates ainsi : `2027-03-31`.
3. Pour un tableur, dans le dossier du projet : `configmagic inventory --csv > inventaire.csv`.

**Les mots de passe restent dans votre gestionnaire.** Écrivez seulement où chacun est gardé : l’outil, le coffre ou le dossier, qui y a accès, et quoi faire si l’accès est perdu. ConfigMagic refuse ce qu’il reconnaît comme un mot de passe ou une clé, pas tout.

Rien ne vous envoie de rappel : ouvrez l’écran CMDB, ou la liste, une fois par mois.

## Exploiter l’informatique : changements, incidents, mises en production

Commencez un projet avec **Exploitation informatique**. Son wiki dit comment chaque chose se traite, et **Ajouter…** écrit une fiche pour chacune : un changement, un incident, un problème, une mise en production, une campagne de recette, un environnement, un serveur ou un service, un composant de l’architecture. L’écran **CMDB** les liste ; choisissez une sorte sous **Afficher**.

- La date **Prévu le** d’une fiche reste dans la liste tant que son **État** ne commence pas par Fait, Terminé, Clos, Annulé ou Refusé.
- Les tickets servent au travail du jour et à la discussion ; la fiche, à ce que vous voudrez relire.
- Ce sont des pages et des fichiers à remplir. ConfigMagic n’impose pas d’accord, n’envoie pas d’alerte et ne mesure pas les délais.

## Commandes

Un client accepte un lot, souvent avec un prix : c’est une **commande**. **Ajouter…**, une commande : le client, ce qu’elle comprend, les changements compris (par leurs noms), le montant et la date de l’offre. Quand le client dit oui, ouvrez **CMDB**, cliquez sur le nom de la commande, mettez **État** à Acceptée et remplissez **Accepté par**, **Accepté le** et **Preuve de l’accord** (où est gardée l’offre signée ou l’e-mail). Validez : l’historique montre alors qui l’a noté et quand.

Ceci note un accord, ne le recueille pas : le client signe ou répond comme aujourd’hui. Il n’y a ni factures, ni paiements, ni totaux ; `configmagic inventory --csv` donne les montants à un tableur.

Le guide complet : [Gestion de configuration (CMDB)](../cmdb/index.md).
