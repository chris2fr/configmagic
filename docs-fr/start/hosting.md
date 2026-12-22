# Héberger un projet

Pour la personne qui gère le serveur. Un projet hébergé est un fichier de dépôt Fossil servi à sa propre adresse, par exemple `https://sviatlana.configmagic.com/`. On l'ouvre dans un navigateur et on synchronise avec l'application ConfigMagic.

![Un administrateur passe la passerelle jusqu'au site d'administration, qui ajoute les e-mails, crée les comptes et journalise chaque changement](../img/diagram-access.fr.svg)

## Ce qu'il faut

- Un serveur avec Fossil installé (le dépôt est un seul fichier `.fossil`). Installez-le depuis les paquets du système ; le programme porte aussi sa propre copie, mais un serveur web devrait utiliser un Fossil que vous gérez.
- Un frontal web qui termine le HTTPS et passe les requêtes à Fossil (Caddy ou nginx).
- Un nom d'hôte et un enregistrement DNS par projet.
- Une méthode de connexion (ci-dessous).

## Organisation

Rangez chaque dépôt dans un dossier (par exemple `/var/fossil/<projet>.fossil`), lisible et modifiable par un groupe dédié, pour que les personnes qui poussent par SSH puissent aussi y écrire (dossier en mode `2770`, fichier `0660`, `umask 002` dans le shell).

Faites tourner Fossil sur l'adresse locale seulement, un service par projet sur son propre port, avec le frontal web devant :

```bash
fossil server /var/fossil/<projet>.fossil --localhost --port <port>
```

## Connexion

Deux modes sont utilisés :

1. **Authentification unique** (recommandée pour une équipe). Le frontal web envoie les gens vers votre fournisseur d'identité (par exemple Keycloak avec oauth2-proxy) avant qu'ils atteignent Fossil. Il n'y a alors pas de mot de passe Fossil distinct. Chaque personne a besoin d'un utilisateur Fossil dans le dépôt ; le plan est de le créer **automatiquement à la première connexion**, avec des droits minimaux (lecture, wiki et tickets, pas d'administration). Comme cela transforme la liste des personnes autorisées en liste d'accès, gardez cette liste stricte.
2. **Comptes Fossil seulement.** Les utilisateurs et mots de passe propres à Fossil, gérés avec les commandes `fossil user`. Simple, mais quelqu'un doit créer chaque compte.

Pour que l'application fonctionne avec un serveur protégé par SSO, le fournisseur d'identité a besoin d'un client public avec le *flux d'autorisation d'appareil* activé et de jetons que le proxy accepte. Les réglages exacts sont sur [Authentification unique](../sso.md).

## Synchroniser par SSH

En plus du HTTPS, on peut envoyer et recevoir par SSH, que Fossil sert avec `fossil test-http` derrière `ssh`. Cela demande un compte SSH pour chaque personne ayant accès au fichier de dépôt.

## Droits dans Fossil

Un nouveau dépôt laisse tout le monde le lire. Pour un projet privé, retirez les droits de `nobody` et `anonymous` :

```bash
fossil user capabilities nobody "" -R /var/fossil/<projet>.fossil
fossil user capabilities anonymous "" -R /var/fossil/<projet>.fossil
```

Donnez aux membres ordinaires les droits de lecture, de wiki et de tickets, et réservez les droits d'administrateur à très peu de personnes.

## Modifier des fichiers dans le navigateur

La page `/fileedit` de Fossil permet à qui peut valider de modifier un fichier texte dans le navigateur. Elle reste désactivée tant que le réglage `fileedit-glob` du projet ne désigne pas les fichiers (le réglage reste sur le serveur) :

```bash
fossil settings fileedit-glob '*.md,*.wiki,*.txt' -R /var/fossil/<projet>.fossil
```

Une modification web ne passe pas par l’application ConfigMagic : placez la vérification des secrets devant Fossil **avant** d’activer ceci. La porte d’entrée de ConfigMagic l’a déjà ; devant votre propre serveur Fossil, lancez :

```bash
configmagic-server guard --upstream http://127.0.0.1:<port> --listen 127.0.0.1:8096
```

et faites pointer le frontal web vers `127.0.0.1:8096` au lieu de Fossil. Si Fossil est lancé avec `--scgi` (`scgi_pass` de nginx), ajoutez `--scgi` et donnez `--upstream 127.0.0.1:<port>`. L’enregistrement est refusé si le texte ou le commentaire ressemble à un mot de passe ou à une clé. En cas de faux positif, écrivez `configmagic:allow` sur la ligne. Cela ne protège que des erreurs : le wiki, les tickets et le forum ne sont pas vérifiés, et qui peut valider peut toujours pousser ce qu’il veut avec Fossil.

## Liste de sécurité

- Le projet ne contient jamais de secrets ; l'application refuse les validations qui y ressemblent.
- Sauvegardez les fichiers `.fossil` (copier le fichier est une sauvegarde complète).
- Gardez la liste d'autorisation SSO et les utilisateurs Fossil à jour quand des gens arrivent ou partent.
- Ne mettez jamais de mots de passe ou de clés de serveur dans cette documentation : écrivez **où** ils sont rangés.

## Actuellement hébergés

| Projet | Adresse | Connexion |
|---|---|---|
| TerrAfrik | `https://terrafrik.configmagic.com/` | Authentification unique |
| Sviatlana | `https://sviatlana.configmagic.com/` (en préparation) | Authentification unique, utilisateur créé à la première connexion |

## Scénarios

**Mettre un nouveau projet en ligne.** Créez le fichier de dépôt (`configmagic init` puis copiez le fichier `.fossil`, ou `fossil new`), donnez-lui un nom d'hôte et un enregistrement DNS, pointez le frontal web dessus, puis appliquez le thème ([Thèmes](../admin/skins.md)). La liste de contrôle ci-dessus couvre chaque étape ; un projet qui n'est pas installé sur le serveur répond par une erreur (comme un 502 du relais local), pas par une page vide.

**Donner accès à quelqu'un.** Ajoutez son e-mail à la liste autorisée sur le [site d'administration](../admin/site.md). La personne se connecte avec son compte habituel et un compte est créé à la première connexion ; vous pouvez aussi le créer vous-même et régler ses droits.

**Quelqu'un part.** Retirez l'e-mail de la liste autorisée et supprimez le compte. L'historique reste : le travail qu'il ou elle a fait lui est toujours attribué.

**Sauvegarder, déplacer ou retirer un projet.** Le dépôt est un seul fichier. Copiez-le pour sauvegarder ; mettez-le sur un autre serveur pour déplacer ; gardez-le, non servi, pour retirer. Rien d'autre n'a besoin de voyager avec.

**Voir ce qui est hébergé.** Le site d'administration liste les projets que vous administrez. Le journal d'audit enregistre chaque changement de comptes et de thèmes.
