# Site d'administration

`configmagic serve-admin` est un petit serveur web, un mode du même programme que l'application. Il liste et modifie les utilisateurs Fossil et les e-mails autorisés de chaque projet d'un serveur. La page existe en français et en anglais.

![Un administrateur passe la passerelle jusqu'au site d'administration, qui ajoute les e-mails, crée les comptes et journalise chaque changement](../img/diagram-access.fr.svg)

```bash
configmagic serve-admin --repos /var/fossil \
    --emails-dir /etc/configmagic/emails \
    --admins /etc/configmagic/admins.txt \
    --audit /var/log/configmagic-admin.log \
    --listen 127.0.0.1:8099
```

| Option | Sens | Défaut |
|---|---|---|
| `--repos` | Dossier des fichiers `.fossil`, aussi dans des sous-dossiers, jusqu'à trois niveaux (obligatoire) | |
| `--emails-dir` | Dossier des `<projet>.txt` (`team~beta.txt` pour le projet `team/beta`) : e-mails autorisés, un par ligne, `#` pour les commentaires | aucun (liste désactivée) |
| `--admins` | Fichier des administrateurs généraux, un e-mail par ligne | aucun |
| `--host-list` | Un seul fichier pour une passerelle qui ne sait lire qu'une liste : l'union des listes des projets en sous-dossiers et des administrateurs. Réécrit au démarrage et après chaque changement d'une telle liste (et seulement s'il diffère) | aucun |
| `--requests-dir` | Dossier où la page de demande dépose un fichier JSON par demande. S'il est défini, les administrateurs voient les demandes en attente et les acceptent ou les refusent | aucun |
| `--audit` | Fichier où chaque modification est ajoutée | aucun |
| `--listen` | Adresse. **Gardez 127.0.0.1.** | `127.0.0.1:8099` |
| `--user-header` | En-tête portant l'e-mail connecté | `X-Forwarded-Email` |
| `--trusted-proxy` | Adresse ou plage (`10.0.0.0/8`) autorisée à poser cet en-tête ; répétable. **Depuis toute autre adresse l'en-tête est ignoré** et la requête refusée (401). Obligatoire quand `--listen` n'est pas une adresse de boucle locale ; une plage couvrant toutes les adresses est refusée | cette machine seulement |
| `--config` | Un fichier de configuration JSON, voir plus bas ; un drapeau de la ligne de commande l'emporte sur le fichier | aucun |

**Projets dans des sous-dossiers.** Un dépôt `<repos>/team/beta.fossil` est le projet `team/beta` (jusqu'à trois niveaux, comme un serveur Fossil lancé sur un dossier : il est servi sur `/team/beta`). Chaque partie du nom doit être un nom simple : pas de point au début, pas de `..`, pas de dossier atteint par un lien. Sa liste d'e-mails autorisés est `team~beta.txt`, avec `/` écrit `~`. Une passerelle ne sait lire qu'un fichier : pour un hôte qui sert tout un dossier, pointez-la sur `--host-list` : ce fichier est tenu à jour pour vous, union triée des administrateurs et des listes de chaque projet en sous-dossier (les projets plats gardent leurs passerelles et listes, et n'y sont pas). Les listes par projet restent la source de vérité : ne créez le compte Fossil d'une personne dans un dépôt que si elle figure sur la liste de ce dépôt, pour qu'être admis par la passerelle ne donne pas accès à tous les dépôts.

## Ce qu'il fait

- Liste les utilisateurs Fossil d'un projet (identifiant, droits, contact). Les empreintes de mots de passe ne sont jamais lues.
- Crée un compte : identifiant = e-mail, droit par défaut `v`, la catégorie développeur de Fossil (voir les rôles plus bas ; pas d'administration), mot de passe aléatoire affiché **une seule fois**.
- Change les droits, réinitialise un mot de passe (affiché une fois), supprime un compte.
- Ajoute ou retire un e-mail autorisé. Le fichier est réécrit d'un coup. À côté de chaque e-mail, on voit s'il a déjà un compte.

## Règles de sécurité

- Le dernier administrateur d'un projet ne peut être ni rétrogradé ni supprimé.
- Seuls les administrateurs généraux accordent le droit setup (`s`) ou touchent un compte qui l'a. Le premier compte Fossil l'a souvent.
- `anonymous`, `nobody`, `reader` et `developer` ne se suppriment pas.
- Toute modification exige `POST`, un projet que l'appelant administre et l'en-tête `X-Requested-With: configmagic` (les navigateurs ne l'ajoutent pas sur les requêtes inter-sites, ce qui bloque les formulaires forgés).
- Les noms de projet suivent `[A-Za-z0-9._-]+` et un fichier `<nom>.fossil` ; `../x` donne 404.
- Une seule modification à la fois.

## Interface programmable

Lecture : `GET /api/whoami`, `/api/users?project=P`, `/api/emails?project=P`.
Modification (`POST`, corps JSON `{"project","email","caps"}`) : `/api/users/create`, `/api/users/caps`, `/api/users/password`, `/api/users/delete`, `/api/emails/add`, `/api/emails/remove`.

Réponses : 401 non connecté, 403 pas administrateur de ce projet, 404 projet ou compte inconnu, 409 conflit (compte existant, dernier administrateur).

## Depuis l'application de bureau et l'interface web

La section **Comptes** d'un projet, dans l'application, fait la même chose que la page des comptes du site : lister les comptes, en créer un (le mot de passe est affiché une seule fois), changer les droits, donner un nouveau mot de passe et supprimer. Elle parle au site d'administration, pas à votre copie locale, car les comptes sont sur le serveur.

1. Dans les **Réglages**, saisissez l'adresse du site d'administration (`https://admin.example.org/`).
2. Connectez-vous-y une fois en ligne de commande, avec le même service de connexion que pour `clone` : `configmagic login --issuer … --client-id configmagic-cli https://admin.example.org/`.

Les mêmes règles s'appliquent que sur le site : vous ne voyez que les projets que vous administrez, et tout est écrit dans le journal d'audit. La passerelle de connexion devant le site doit accepter le jeton de la connexion en ligne de commande (pour oauth2-proxy : `--skip-jwt-bearer-tokens` avec la bonne audience, et un 401 au lieu d'une redirection quand un jeton est envoyé) ; sinon l'application dit que le site « did not accept the sign-in token ».

## Journal d'audit

Une ligne par modification : heure UTC, qui, projet, action, cible (séparés par des tabulations). Les droits sont journalisés, jamais les mots de passe.

La création d'un compte se fait en tout ou rien. Fossil ne donne à un nouveau compte que ses droits par défaut ; le site règle ensuite les droits, avec deux essais. Si cela échoue encore, il supprime le compte et écrit `user-create-failed` (la vraie raison est dans le journal du service) : vous pouvez simplement réessayer. Dans le cas rare où le compte ne peut pas non plus être supprimé, il écrit `user-create-incomplete` : le compte existe avec des droits minimaux, et vous le supprimez ou réglez ses droits depuis la liste.

## Scénarios

**Un nouveau collègue arrive.** Choisissez le projet, ajoutez son e-mail à la liste autorisée, puis créez le compte tout de suite (le mot de passe généré est affiché une fois : transmettez-le, ou laissez la personne utiliser la connexion unique) ou laissez-le se créer à sa première connexion. Vérifiez les droits : par défaut, la personne peut lire, modifier et valider, mais pas administrer.

**Quelqu'un a oublié son mot de passe.** Ouvrez son compte et donnez un nouveau mot de passe. Il est affiché une fois sur la page. Si les gens se connectent par connexion unique, il se peut qu'ils n'aient aucun mot de passe Fossil.

**Quelqu'un a besoin de plus (ou moins) de droits.** Changez les droits de son compte. Vous ne pouvez pas retirer le dernier administrateur d'un projet, et seuls les administrateurs globaux touchent aux comptes de configuration.

**Quelqu'un part.** Retirez son e-mail de la liste autorisée (il ou elle ne peut plus se connecter) et supprimez le compte. Ses changements passés restent dans l'historique, toujours à son nom.

**Je veux le nouveau thème sur tous les projets.** À partir de v0.2.6 : sous **Apparence**, appuyez sur **Mettre à jour tous les thèmes…**. La liste montre les projets que vous administrez dont le thème est ancien ; confirmez, et chacun garde sa langue et sa page d'accueil. Un thème modifié à la main n'est remplacé que si vous le cochez.

**La recherche ne trouve rien.** Fossil laisse la recherche désactivée dans un nouveau dépôt. Sous **Recherche**, appuyez sur **Activer la recherche**. Elle est active dans les projets créés avec Configmagic à partir de v0.2.6. Chacun ne trouve que ce qu'il a le droit de lire.

**Qui a fait ça ?** Le journal d'audit enregistre qui a changé quel compte ou quel thème, et quand. Les droits sont journalisés, jamais les mots de passe.


**La création d'un compte a échoué à mi-chemin.** Le site réessaie l'étape des droits une fois et, si cela échoue encore, supprime le compte et le dit : vous pouvez simplement recommencer ; dans le cas rare où la suppression échoue aussi, le journal d'audit écrit `user-create-incomplete` et le compte est à supprimer ou à réparer depuis la liste.

**Je veux faire cela depuis l'application, pas depuis le site.** Réglez une fois l'adresse du site d'administration dans **Réglages**, connectez-vous avec le bouton **Mon compte** (ou `configmagic login`), ouvrez le projet et utilisez sa section **Comptes** : liste, création, droits, nouveau mot de passe, suppression, comme sur le site et dans le même journal d'audit ([détails](#depuis-lapplication-de-bureau-et-linterface-web)). Si elle dit que le site « n'a pas accepté le jeton de connexion », la passerelle devant le site n'est pas encore réglée pour accepter les jetons : utilisez le site web et prévenez la personne qui gère le serveur.

## Dire aux personnes refusées où demander

Quand la passerelle de connexion refuse quelqu'un, Configmagic peut proposer un bouton **Demander l'accès…** (et afficher l'adresse en ligne de commande) si le refus indique où demander. Il ne lit cela que si le serveur le fournit, et ne garde qu'une adresse `https` simple, sans nom d'utilisateur ni mot de passe :

- un en-tête `Link` : `Link: <https://exemple.org/demande?service=hote&projet=nom>; rel="https://configmagic.com/rel/request-access"` (le court `rel="request-access"` est accepté aussi), ou
- pour les programmes, un corps JSON sur le 403 : `{"error":"access_denied","cause":"gate","request_url":"https://exemple.org/demande?…"}`.

Ne mettez dans l'adresse que l'hôte du service et le nom du projet, jamais un jeton ni l'adresse e-mail de la personne. Un refus qui n'indique rien garde le comportement actuel : la personne reçoit un texte de demande à envoyer à qui gère le serveur. L'adresse n'est pas utilisée pour les problèmes de connexion, seulement pour « non autorisé ».

La page de demande d’accès liste aussi **le nom de tous les projets** à toute personne connectée, avec un bouton **Demander** pour ceux dont elle n’est pas sur la liste. Le nom d’un projet privé y apparaît donc ; ni sa description ni son contenu.

## Privé, Protégé ou Public { #prive-protege-ou-public }

Chaque projet a l’un de trois réglages, « Qui peut voir ce projet » sur la page d’administration (et `POST /api/visibility/set`, `GET /api/visibility`). Les pages du Hub, l’application de bureau et l’application Android emploient les mêmes trois mots.

| | Public | Protégé | Privé |
|---|---|---|---|
| Qui sait qu’il existe | tout le monde | tout le monde | ses membres seulement |
| Nom et description | tout le monde | tout le monde | ses membres seulement |
| Lire fichiers, wiki, tickets, forum | tout le monde | ses membres | ses membres |
| Ouvrir des tickets, commenter, écrire au forum | toute personne connectée | ses membres | ses membres |
| Écrire les pages du wiki | ses membres | ses membres | ses membres |
| Modifier les fichiers | ses membres qui en ont le droit | de même | de même |

*Ses membres* sont les adresses et domaines de la liste du projet ; ce que chacun peut y faire dépend des droits de son compte Fossil. **Privé** est le réglage par défaut.

**Les visiteurs d’un projet public.** Une personne connectée qui n’est pas sur la liste reçoit, à sa première visite, un compte Fossil à son adresse avec les seuls droits d’ouvrir un ticket, d’en commenter un, et de lire et écrire au forum. Ses messages au forum attendent une modération tant qu’on ne lui a pas fait confiance. Ce compte ne l’inscrit pas sur la liste. Pour écarter quelqu’un, retirez les droits de son compte (supprimer le compte le laisserait être recréé). Personne n’écrit sans se connecter.

Le dépôt lui-même porte le réglage, qui suit donc le fichier : *public* est l’utilisateur Fossil `nobody` avec les droits de lecture (`gjhorz2`), *protégé* est le paramètre de dépôt `configmagic-listed`, et *privé* n’est ni l’un ni l’autre (`nobody` et `anonymous` sans aucun droit). Un projet rendu public avant la v0.4.4 a `gjhorz`, qui laisse le forum illisible sans connexion : repassez-le en public pour l’ouvrir. Une personne qui administre un projet peut passer de privé à protégé et inversement ; **rendre un projet public, ou le reprendre au public, demande une personne administratrice générale**. Le changement est écrit dans le journal d’audit.

Un dépôt créé avec Fossil seul est lisible par tout le monde sans que personne ne l’ait choisi. La page affiche alors un avertissement : la personne qui administre le projet peut appuyer sur **Le rendre privé**, et une personne administratrice générale peut aussi appuyer sur **Le laisser public**, ce qui met fin à l’avertissement.

Sur la porte d’entrée, `/` liste ce que la personne peut voir : pour qui n’est pas connecté, les projets protégés et publics, avec un lien « Se connecter » (s’il n’y en a aucun, la personne est envoyée se connecter comme avant). `/api/projects` ajoute les projets protégés et publics où la personne n’a pas de place, avec `"role": "visitor"` et un champ `"visibility"`.

**Créer un projet** avec l’un des trois donne la même chose que le régler ensuite : un projet protégé commence avec la seule personne qui le crée sur sa liste. (Avant la v0.4.4 il recevait aussi `*@*`, qui laissait toute personne connectée l’ouvrir : retirez cette ligne de sa liste pour le fermer.)

**Où chacun paraît dans les applications.** L’écran d’accueil du bureau a les onglets **Publics**, **Protégés** et **Privés** (les deux derniers une fois connecté), l’application Android les mêmes sans **Locaux**, et un projet ouvert dit ce qu’il est sous son nom. Un projet protégé dont vous n’êtes pas paraît dans **Protégés** avec un bouton pour demander à y entrer.

**Lire sans se connecter.** `/hub/public/` et `/api/public` listent les projets que quelqu’un a *publiés* : `nobody` a exactement ces droits de lecture et `anonymous` rien. Un dépôt lisible seulement parce que Fossil seul l’a fait ainsi n’y est pas listé, bien que Fossil laisse tout le monde le lire tant qu’il n’est pas rendu privé ou laissé public sur la page d’administration.

## Un dépôt ouvert à tout le monde

Une liste peut contenir un seul joker, `*@*`, qui veut dire « toute personne que la connexion laisse passer ». C'est pour un dépôt commun que peut utiliser toute personne ayant un compte chez votre fournisseur d'identité. Seul un **administrateur général** peut l'ajouter, avec **Autoriser toute personne connectée** sur la page d'administration (un administrateur de projet reçoit un refus) ; c'est le seul joker, avec les motifs de domaine ci-dessous. Il s'écrit dans la liste du projet comme une adresse ordinaire et, pour un projet en sous-dossier, dans le fichier `--host-list`.

Deux choses à savoir. D'abord, le joker n'est que le souhait de la liste : une barrière qui lit des adresses exactes (comme le fichier d'e-mails authentifiés d'oauth2-proxy) ne le comprend pas. Quand la liste de l'hôte contient `*@*`, réglez la barrière pour laisser passer toute personne connectée (pour oauth2-proxy, `--email-domain='*'`) et retirez le fichier pour cet hôte. Ensuite, la liste de l'hôte est une seule liste pour tout l'hôte : ouvrir la barrière laisse tout le monde atteindre la porte de **tous** les dépôts ; les dépôts qui doivent rester privés restent donc protégés par leurs propres comptes Fossil (un compte n'est créé que pour les personnes de la liste de ce dépôt).

### Tout un domaine, ou plusieurs

Une liste peut aussi contenir des **motifs de domaine** : `*@resdigita.org` laisse entrer toute personne que la connexion admet avec une adresse exactement à ce domaine (pas ses sous-domaines). Mettez un motif par ligne, pour autant de domaines que les mêmes personnes en utilisent : si tout le monde chez resdigita.com a aussi une adresse gv.je, listez `*@resdigita.org` et `*@gv.je`. Comme `*@*`, seul un **administrateur général** peut en ajouter un (à saisir dans la zone « E-mails autorisés », sous la forme `*@domaine`). Un motif ne crée aucun compte Fossil (la personne doit encore en avoir un, créé à sa demande ou par un administrateur), et la porte d'entrée, le répertoire des projets et la page de demande d'accès le respectent. Il est aussi écrit dans le fichier `--host-list`, avec la même réserve que pour `*@*` : une barrière qui lit des adresses exactes ne comprend pas les motifs.

## Demandes d'accès

Une personne refusée par la barrière peut demander l'accès sur une page de demande. Cette page écrit un fichier JSON par demande dans le dossier donné à `--requests-dir` (modifiable par le groupe qui exécute `serve-admin`, mode 0660 sur les fichiers) :

```json
{"id":"2026-12-01-ab12","date":"2026-12-01T09:30:00Z","courriel":"alex@example.org","projet":"team/beta","service":"fossil.example.org","message":"texte libre, 500 caractères au plus","statut":"attente"}
```

Les administrateurs du projet voient les demandes dont le `statut` est `attente` sous **Demandes d'accès**, dans l'application (Comptes) et dans la page d'administration du navigateur. **Accepter** ajoute le courriel à la liste autorisée du projet (et au fichier `--host-list`) passe le statut à `acceptee`, et crée aussitôt le compte Fossil de la personne, avec les droits par défaut, si elle n'en a pas ; **Refuser** le passe à `refusee`. Les deux sont journalisés, réécrivent le fichier d'un seul coup et refusent une demande déjà traitée. Le message s'affiche en texte brut, jamais en balisage. Rien n'est envoyé par courriel : prévenez la personne vous-même, ou laissez votre page de demande le faire. Accepter ne crée pas de compte Fossil par lui-même ; faites-le sous Utilisateurs, ou laissez le [service des comptes](server.md) le faire.


## Demandes de projets

À partir de v0.3.1, les administrateurs de Configmagic (pas d’un seul projet) voient **Demandes de projets** en haut de la page d’administration : ce qui a été demandé sur la page **Nouveau projet** et attend une réponse. **Accepter** : le projet est créé dans les minutes qui viennent, avec la personne qui l’a demandé pour administrateur ; **Refuser** clôt la demande. Une création qui a échoué est signalée avec la raison.

La page lit le dossier `projets`, voisin du dossier `demandes` des demandes d’accès, tous deux écrits par les [services d’accès](https://github.com/chris2fr/configmagic/tree/master/services) ; le site doit pouvoir y écrire. Aucun e-mail n’est encore envoyé pour une demande de projet.

## Ouvrir un projet depuis la page d'administration

Indiquez au site où chaque projet est servi : la page affiche alors deux liens à côté de la liste des projets.

```sh
configmagic-server admin --repos /var/fossil \
  --project-url 'fossil/*=https://configmagic.com/*' \
  --project-url 'terrafrik=https://terrafrik.configmagic.com/'
```

`--project-url MOTIF=URL` peut être répété ; la première règle qui correspond l'emporte. Un `*` dans le motif représente la fin du nom ; dans l'adresse, il représente ce qu'il a reconnu (dans un nom d'hôte il prend un seul libellé, dans un chemin il peut contenir des barres obliques). Seules les adresses `https` sont acceptées (`http` sur `localhost`), sans nom d'utilisateur ni mot de passe. `/api/whoami` donne les `urls` des projets que la personne administre.

- **Ouvrir l'interface Fossil** ouvre l'adresse du projet dans un nouvel onglet.
- **Ouvrir dans l'application Configmagic** suit `configmagic://clone?url=<adresse>&name=<nom>`. L'application de bureau s'ouvre (ou passe au premier plan) avec le formulaire de clonage rempli ; elle ne clone jamais toute seule, la personne vérifie l'adresse et appuie sur **Cloner**. La forme courte `configmagic://hôte/projet` veut dire la même chose, et ouvre directement le projet si vous l’avez déjà. Le script d’installation Linux et l’installateur Windows enregistrent le schéma `configmagic://` ; sous macOS, et avec le zip Windows, il ne l’est pas. Un lien ouvre une nouvelle fenêtre. `configmagic gui configmagic://…` fait de même dans l'interface web.

## Pour aller plus loin : le programme serveur

Le fichier de configuration, les moyens de connexion (`header`, `bearer`, `oidc`), le service des comptes, la page de demande et le service de la liste d'hôte relèvent de `configmagic-server` : voir [configmagic-server](server.md).

## Les administrateurs de Configmagic

Deux niveaux, séparés. Les **administrateurs d’un projet** sont des comptes de ce projet (le rôle Administrateur ci-dessous). Les **administrateurs de Configmagic** administrent tous les projets, et gèrent leur propre liste en bas du site :

- ceux désignés dans le fichier du serveur (`--admins`) restent : seul qui gère le serveur peut les retirer ;
- les autres s’ajoutent et se retirent sur la page. Chaque changement est journalisé et, là où l’envoi d’e-mails est réglé, les autres administrateurs sont prévenus.

Un nouvel administrateur doit aussi être admis par la porte de connexion du site. L’être ne crée aucun compte dans les projets.

## Les rôles

Le site donne à chaque compte l’un des noms de Fossil ; les lettres de Fossil sont sous **Détails**.

| Rôle | Lettres | En gestion de configuration |
|---|---|---|
| Développeur (par défaut) | `v` | tient les fiches et fait les changements |
| Lecteur | `u` | les consulte : client, direction, audit |
| Modérateur | `v5lq` | un développeur qui approuve aussi les messages du forum, les changements du wiki et des tickets en attente |
| Abonné | `7p` | peut seulement s’inscrire aux avis par e-mail, là où le projet en envoie |
| Anonyme | `p` | aucun droit propre : seulement ce que le projet donne à toute personne connectée |
| Administrateur | `a` | gère aussi les comptes du projet |

Ce que peuvent les développeurs et les lecteurs se règle **dans chaque projet**, sur ses comptes `developer` et `reader`, et change d’un coup pour tout le monde. Quand l’un a encore sa valeur de départ de Fossil, Configmagic le remplit à sa première utilisation, car sinon un projet privé ne donne rien à lire :

- `reader` : `ghjorzpC23`, lire et copier le projet, changer son mot de passe, discuter, lire le forum et y publier (les messages sont d’abord vérifiés) ;
- `developer` : `fghijkmnoprwc234ubCy`, tout ce que peut un lecteur, et aussi déposer des fichiers, écrire des pages de wiki et des tickets, publier sur le forum sans modération, joindre des fichiers et discuter. Retirez `4` pour que les messages soient d’abord vérifiés. `y` permet aux développeurs de modifier les fichiers non versionnés, qui ne gardent pas d’historique.

Un développeur comprend donc le lecteur, et un modérateur est un développeur qui modère le forum.

Pour vérifier tous les projets d’un coup, et mettre à jour ceux qui ont encore une valeur antérieure, lancez sur le Hub, sous l’utilisateur qui possède les projets (la commande lit `/etc/configmagic/hub.json` ; sinon donnez `--repos`) :

```bash
configmagic-server rights
```

```bash
configmagic-server rights --fix
```

Les tickets ont une catégorie : `app`, `www`, `com`, `admin`, `sysadmin`, `net`, `org`, `info`, `gov`, `misc`. Pour donner cette liste à tous les projets existants, à la place de la leur, ajoutez `--categories` à la seconde commande. Un projet choisit sa propre liste dans les réglages des tickets de Fossil (`ticket-common`, `subsystem_choices`).

Une valeur que vous avez réglée n’est jamais modifiée. Les comptes qui ont leurs propres lettres les gardent : choisissez à nouveau le rôle pour les mettre à jour.

Quand l'envoi d'e-mails est réglé (`notify`), la personne qui a demandé l'accès est informée de la réponse, favorable ou non.

## Clés d’accès

Pour laisser un script ou un assistant entrer dans **un seul projet**, pour peu de temps, sans lui donner votre mot de passe ni un jeton de synchronisation : choisissez le projet, puis sous **Clés d’accès** prenez **Lecture seule** ou **Lecture et écriture**, la durée (1 heure, 1 jour, 7 jours), dites à quoi elle sert, et **Créer une clé**. Elle n’est affichée qu’une fois. Le nom d’utilisateur qui va avec est `key` :

```sh
fossil clone --httpauth key:cmk_… https://votre.serveur/projet projet.fossil
```

- Une clé de lecture permet de copier et de lire ; Fossil refuse ses modifications. Une clé d’écriture modifie pages, fichiers et tickets, jamais l’administration.
- Elle n’ouvre rien d’autre : ni le site d’administration, ni un autre projet.
- **Révoquer** l’arrête aussitôt. Elle s’arrête aussi quand la personne qui l’a créée n’administre plus le projet.
- Les changements faits avec une clé d’écriture portent le nom inscrit dans la copie, et arrivent au serveur sous `cm-key-write`.

Les clés apparaissent là où le serveur accepte les jetons de synchronisation, et la porte devant Fossil doit interroger `/auth/check` (le module NixOS le fait). Les comptes `cm-key-read` et `cm-key-write` sont créés dans le projet la première fois.

Pas à pas, pour un assistant IA : [Assistants IA et scripts](../start/agents.md).

## Corbeille

Une personne administratrice de Configmagic peut mettre un projet à la corbeille depuis **Hub Admin → Settings**, en tapant son nom pour confirmer. Il n’est alors plus listé, ouvert ni synchronisé, et son nom reste pris. Rien n’y est perdu : **Remettre en place** le restaure. Son fichier est gardé dans le dossier `.trash` du dossier des dépôts ; le supprimer pour de bon se fait à la main sur le serveur.
