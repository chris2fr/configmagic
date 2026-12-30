# Pourquoi Fossil

Configmagic garde chaque carnet dans [Fossil SCM](https://fossil-scm.org), et c’est ce qui le rend robuste et simple : un programme, et un fichier qui est à vous. Fossil convient bien à cet usage :

| Besoin | Ce que Fossil apporte |
|---|---|
| Un seul endroit pour tout | Gestion de versions, wiki, tickets, forum et interface web dans un seul programme et un seul fichier. |
| Facile à héberger et à sauvegarder | Un dépôt est un seul fichier SQLite. Copiez-le et vous avez une sauvegarde complète. |
| Historique fiable | Les validations sont immuables et identifiées par leur empreinte. L'historique n'est jamais réécrit en silence, ce qu'on attend pour un audit. |
| Fonctionne hors ligne, synchronise plus tard | Entièrement distribué : validez en local, puis `sync` vers un serveur quand c'est possible. |
| Documentation à côté de la configuration | Le wiki et les tickets intégrés notent *pourquoi* un changement a été fait et *où* sont les identifiants. |

## Une base d'information qu'on maîtrise vite

Le savoir sur la configuration n'aide que s'il est tenu à jour, et cela dépend de la rapidité avec laquelle une nouvelle personne se sent à l'aise avec l'outil. Fossil est exceptionnellement petit à apprendre, et c'est la principale raison pour laquelle Configmagic s'appuie sur lui.

- **Un programme, un fichier.** Fossil est un seul exécutable et chaque projet est un seul fichier. Pas de serveur de base de données, pas de modules, pas de service d'hébergement à configurer. Ce que vous apprenez sur votre portable est ce qui tourne sur le serveur.
- **Une poignée de mots.** Cloner, modifier, valider, synchroniser, mettre à jour. Le [tableau des mots](start/index.md#les-mots-que-vous-croiserez) est court, et l'application les transforme en boutons.
- **Tout au même endroit.** Historique, wiki, tickets, forum et chronologie sont le même outil, avec la même connexion et la même recherche. Inutile d'apprendre lequel de quatre systèmes contient la réponse.
- **Apprendre en regardant.** Fossil a une interface web intégrée (`configmagic ui`) qui montre chaque version, qui l'a faite et pourquoi. Un débutant peut lire l'histoire d'un projet avant d'écrire quoi que ce soit.
- **Difficile à casser.** L'historique est immuable et adressé par empreinte : une erreur est une nouvelle version, pas une perte. Les branches permettent d'essayer à part, et `undo` annule une fusion.
- **Fonctionne hors ligne.** Votre copie est complète. Validez dans le train ; synchronisez à l'arrivée.
- **Facile à exploiter.** Un projet est un fichier : copiez-le pour sauvegarder, déplacez-le vers un autre serveur, ou gardez-le non servi pour le retirer. Une sauvegarde n'exige aucun outil spécial, et un lecteur n'a pas besoin de Configmagic ([Utiliser Fossil sans Configmagic](without-configmagic.md)).
- **Un format stable et documenté.** Le fichier est du SQLite, l'un des formats les plus répandus et les plus durables, le savoir reste donc lisible pendant des décennies.
- **Pas seulement pour les développeurs.** Un collègue qui n'installe rien peut lire et améliorer le wiki dans un navigateur ([Je viens d'arriver](start/joined.md)).

![Les erreurs coûtent peu : un changement erroné est suivi d'une nouvelle version, jamais d'une perte](img/diagram-recover.fr.svg)

### Un parcours d'apprentissage

| Quand | Ce que vous faites | Ce qu'il faut savoir |
|---|---|---|
| Jour 1 | Lire et modifier le wiki dans un navigateur | Rien à installer |
| Jour 2 | Utiliser l'application pour cloner, modifier, synchroniser | Valider et Synchroniser |
| Semaine 1 | Utiliser la ligne de commande, les branches et `undo` | Six commandes ([aide-mémoire](start/admin.md#aide-memoire)) |
| Plus tard | Thèmes, comptes et hébergement | Seulement si vous gérez le serveur |

### Des compromis assumés

Fossil est moins répandu que Git : moins de gens le connaissent déjà, moins d'outils le comprennent, et il n'a pas de flux de demandes de fusion comme les grands services d'hébergement. Pour la *carte des systèmes* d'une équipe, où l'essentiel est que chacun puisse la lire, la mettre à jour et lui faire confiance, ces pertes comptent peu, et la simplicité compte beaucoup. Si un projet a un jour besoin de Git, Fossil peut exporter son historique.

## Un dépôt par projet

Chaque projet (un système, un serveur, un client) a son propre dépôt, rangé dans `~/.configmagic/repos/<projet>.fossil`. Un projet peut être partagé, sauvegardé ou retiré sans toucher aux autres.

## Installer Fossil

**En général, inutile.** Les téléchargements pour Linux (amd64), macOS et Windows incluent [Fossil](https://fossil-scm.org) 2.28 et le décompressent au premier lancement. **Seulement si** vous utilisez la version arm64 pour Linux, ou compilez Configmagic vous-même, Fossil doit être installé (le programme vous indique la commande pour votre système s'il manque) :

| Système | Commande |
|---|---|
| Debian, Ubuntu | `sudo apt install fossil` |
| Fedora, RHEL | `sudo dnf install fossil` |
| Arch, Manjaro | `sudo pacman -S fossil` |
| macOS | `brew install fossil` |
| Windows | `scoop install fossil` ou `choco install fossil` |
| Autre | [téléchargements prêts à l'emploi](https://fossil-scm.org/home/uv/download.html) |

Les programmes publiés contiennent Fossil 2.28 et n’utilisent que celui-là. Une version qui ne le contient pas (le paquet Nix, Linux sur ARM, `go build` sans `-tags bundled`) utilise `CONFIGMAGIC_FOSSIL=/chemin/vers/fossil`, celui choisi dans les Paramètres, ou celui du PATH. Un serveur qui héberge des projets fait tourner Fossil comme serveur web et doit l'avoir installé ; voir [Héberger un projet](start/hosting.md).

## Politique sur les secrets

Configmagic documente **où** sont les mots de passe et identifiants et **comment y accéder**, jamais les secrets eux-mêmes. Écrivez `db_password = voir le coffre : kv/prod/db`, pas le mot de passe. La commande `configmagic commit` recherche les identifiants et refuse de valider tout ce qui y ressemble : une clé privée ; un nom de mot de passe suivi d'une valeur, en anglais, français ou russe (`password`, `secret`, `token`, `api_key`, `passphrase`, `mot de passe`, `mdp`, `jeton`, `пароль`…) ; un mot de passe dans une adresse (`postgres://user:…@host`) ; un en-tête d'autorisation ; et les clés habituelles d'AWS, GitHub, GitLab, Slack, Google et d'autres. Le site d'administration, le serveur de l'application Android et l'extension VS Code font la même vérification. Elle ne reconnaît pas tous les secrets : un mot de passe seul sur une ligne, par exemple, passe. Une valeur qui **désigne** le secret est acceptée : un chemin (`/run/credentials/db`, `~/.config/app/token`), une variable (`$DB_PASSWORD`, `${TOKEN}`, `VAULT_TOKEN`), une référence (`vault:…`, `file:…`, `op://…`), un appel (`os.Getenv("X")`), un masque (`********`), un mot comme `none` ou `required`, ou une valeur qui commence par `example`, `your` ou `<`. Si une vraie ligne est signalée à tort, écrivez-la sous l'une de ces formes, ou donnez-nous la ligne pour que le contrôle l'apprenne.

## Un format ouvert

Le dépôt est un fichier Fossil ordinaire : vous pouvez toujours l'utiliser sans Configmagic, voir [Utiliser Fossil sans Configmagic](without-configmagic.md).
