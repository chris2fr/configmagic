# Utiliser Fossil sans ConfigMagic

[English](../without-configmagic.md) · **Français**

ConfigMagic est une couche de confort. Tout ce qu'il conserve est du Fossil ordinaire, un format ouvert et documenté : vous n'êtes jamais enfermé. Si ConfigMagic disparaissait demain, votre historique, votre wiki et vos tickets resteraient à vous, lisibles avec des outils libres.

## Ce que ConfigMagic conserve réellement

| Quoi | Où | Format |
|---|---|---|
| Le dépôt d'un projet : historique, branches, wiki, tickets, utilisateurs | `~/.configmagic/repos/<projet>.fossil` | Un fichier [SQLite](https://www.sqlite.org/fileformat2.html) avec la [structure documentée](https://fossil-scm.org/home/doc/trunk/www/fileformat.wiki) de Fossil |
| Votre dossier de travail | `~/ConfigMagic/<projet>/` (ou l'endroit choisi) | Une extraction Fossil ordinaire, repérée par un fichier `.fslckout` |
| Préférences, liste des projets | `~/.configmagic/` | De petits fichiers texte |

ConfigMagic n'ajoute rien de propriétaire au dépôt. Il règle des paramètres Fossil ordinaires (par exemple `autosync`, le nom et la description du projet), et sa recherche de secrets s'exécute avant de demander à Fossil de valider : rien de spécial n'est écrit dans votre historique.

## Utiliser le même projet avec Fossil seul

Installez Fossil (un seul programme, [téléchargement](https://fossil-scm.org/home/uv/download.html)), puis :

```bash
cd ~/ConfigMagic/<projet>         # votre dossier de travail
fossil status                     # ce qui a changé
fossil diff                       # voir les différences
fossil commit -m "pourquoi"       # enregistrer une version (sans recherche de secrets)
fossil sync                       # échanger avec le serveur
fossil timeline                   # l'historique
fossil ui                         # l'interface web complète : historique, wiki, tickets, fichiers
```

ConfigMagic et Fossil peuvent servir en même temps sur le même projet ; ils voient les mêmes fichiers et le même historique.

Si vous n'avez que le fichier `.fossil` (une sauvegarde, une copie du serveur) :

```bash
mkdir travail && cd travail
fossil open /chemin/vers/projet.fossil     # crée un dossier de travail
fossil ui /chemin/vers/projet.fossil       # ou simplement le parcourir
```

Ou depuis un projet hébergé : `fossil clone https://hote/ projet.fossil`, puis `fossil open projet.fossil`.

## Emporter vos données

Rien de tout cela ne demande ConfigMagic, ni d'autre permission du serveur que l'accès que vous avez déjà.

```bash
cp projet.fossil sauvegarde.fossil                        # une sauvegarde complète : un fichier
fossil tarball trunk projet.tar.gz -R projet.fossil       # les derniers fichiers en archive
fossil zip trunk projet.zip -R projet.fossil              # la même chose en zip
fossil sql -R projet.fossil "SELECT name FROM config"     # c'est une base SQLite
```

Pour passer à Git, Fossil sait exporter tout l'historique (`git` doit être installé) :

```bash
fossil git export /chemin/vers/nouveau-depot-git -R projet.fossil
```

Les pages de wiki et les tickets s'exportent aussi : `fossil wiki export PAGE fichier.md` pour une page de wiki, et les tickets sont dans la base pour tout outil SQLite. Le manuel de Fossil détaille chaque commande.

## Ce que vous perdez sans ConfigMagic

- **La recherche de secrets.** `configmagic commit` refuse un texte qui ressemble à un mot de passe ou une clé ; `fossil commit` seul ne le fait pas. Gardez l'habitude d'écrire où se trouve un secret, jamais le secret lui-même.
- **L'authentification unique.** Les hôtes derrière un proxy de connexion (Keycloak, etc.) ne sont pas joignables avec `fossil sync` seul en HTTPS ; ConfigMagic gère la connexion. Sans lui, demandez à l'administrateur du serveur une autre voie, comme une copie du fichier `.fossil` ou un compte SSH.
- **L'interface conviviale**, les écrans en français et en anglais, et la liste des projets. L'interface web propre à Fossil (`fossil ui`) reste pleinement utilisable.

## Pourquoi c'est important

La configuration dure plus longtemps que les outils. La garder dans un format ouvert (un seul fichier SQLite, des artefacts en texte brut adressés par empreinte) permet à une équipe de quitter ConfigMagic, ou d'adopter un autre outil, sans perdre une seule version. Voir aussi [Pourquoi Fossil](fossil.md).
