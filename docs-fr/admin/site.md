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
- Crée un compte : identifiant = e-mail, droits par défaut `ghijkmnoprwc` (lecture, dépôt de fichiers, wiki, tickets, changer son mot de passe ; pas d'administration), mot de passe aléatoire affiché **une seule fois**.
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

**Qui a fait ça ?** Le journal d'audit enregistre qui a changé quel compte ou quel thème, et quand. Les droits sont journalisés, jamais les mots de passe.


**La création d'un compte a échoué à mi-chemin.** Le site réessaie l'étape des droits une fois et, si cela échoue encore, supprime le compte et le dit : vous pouvez simplement recommencer ; dans le cas rare où la suppression échoue aussi, le journal d'audit écrit `user-create-incomplete` et le compte est à supprimer ou à réparer depuis la liste.

**Je veux faire cela depuis l'application, pas depuis le site.** Réglez une fois l'adresse du site d'administration dans **Réglages**, connectez-vous avec le bouton **Se connecter…** (ou `configmagic login`), ouvrez le projet et utilisez sa section **Comptes** : liste, création, droits, nouveau mot de passe, suppression, comme sur le site et dans le même journal d'audit ([détails](#depuis-lapplication-de-bureau-et-linterface-web)). Si elle dit que le site « n'a pas accepté le jeton de connexion », la passerelle devant le site n'est pas encore réglée pour accepter les jetons : utilisez le site web et prévenez la personne qui gère le serveur.

## Dire aux personnes refusées où demander

Quand la passerelle de connexion refuse quelqu'un, ConfigMagic peut proposer un bouton **Demander l'accès…** (et afficher l'adresse en ligne de commande) si le refus indique où demander. Il ne lit cela que si le serveur le fournit, et ne garde qu'une adresse `https` simple, sans nom d'utilisateur ni mot de passe :

- un en-tête `Link` : `Link: <https://exemple.org/demande?service=hote&projet=nom>; rel="https://configmagic.com/rel/request-access"` (le court `rel="request-access"` est accepté aussi), ou
- pour les programmes, un corps JSON sur le 403 : `{"error":"access_denied","cause":"gate","request_url":"https://exemple.org/demande?…"}`.

Ne mettez dans l'adresse que l'hôte du service et le nom du projet, jamais un jeton ni l'adresse e-mail de la personne. Un refus qui n'indique rien garde le comportement actuel : la personne reçoit un texte de demande à envoyer à qui gère le serveur. L'adresse n'est pas utilisée pour les problèmes de connexion, seulement pour « non autorisé ».

## Un dépôt ouvert à tout le monde

Une liste peut contenir un seul joker, `*@*`, qui veut dire « toute personne que la connexion laisse passer ». C'est pour un dépôt commun que peut utiliser toute personne ayant un compte chez votre fournisseur d'identité. Seul un **administrateur général** peut l'ajouter, avec **Autoriser toute personne connectée** sur la page d'administration (un administrateur de projet reçoit un refus) ; les autres motifs, comme `*@example.org`, ne sont pas acceptés. Il s'écrit dans la liste du projet comme une adresse ordinaire et, pour un projet en sous-dossier, dans le fichier `--host-list`.

Deux choses à savoir. D'abord, le joker n'est que le souhait de la liste : une barrière qui lit des adresses exactes (comme le fichier d'e-mails authentifiés d'oauth2-proxy) ne le comprend pas. Quand la liste de l'hôte contient `*@*`, réglez la barrière pour laisser passer toute personne connectée (pour oauth2-proxy, `--email-domain='*'`) et retirez le fichier pour cet hôte. Ensuite, la liste de l'hôte est une seule liste pour tout l'hôte : ouvrir la barrière laisse tout le monde atteindre la porte de **tous** les dépôts ; les dépôts qui doivent rester privés restent donc protégés par leurs propres comptes Fossil (un compte n'est créé que pour les personnes de la liste de ce dépôt).

## Demandes d'accès

Une personne refusée par la barrière peut demander l'accès sur une page de demande. Cette page écrit un fichier JSON par demande dans le dossier donné à `--requests-dir` (modifiable par le groupe qui exécute `serve-admin`, mode 0660 sur les fichiers) :

```json
{"id":"2026-12-01-ab12","date":"2026-12-01T09:30:00Z","courriel":"alex@example.org","projet":"team/beta","service":"fossil.example.org","message":"texte libre, 500 caractères au plus","statut":"attente"}
```

Les administrateurs du projet voient les demandes dont le `statut` est `attente` sous **Demandes d'accès**, dans l'application (Comptes) et dans la page d'administration du navigateur. **Accepter** ajoute le courriel à la liste autorisée du projet (et au fichier `--host-list`) et passe le statut à `acceptee` ; **Refuser** le passe à `refusee`. Les deux sont journalisés, réécrivent le fichier d'un seul coup et refusent une demande déjà traitée. Le message s'affiche en texte brut, jamais en balisage. Rien n'est envoyé par courriel : prévenez la personne vous-même, ou laissez votre page de demande le faire. Accepter ne crée pas de compte Fossil ; faites-le sous Utilisateurs.


## Ouvrir un projet depuis la page d'administration

Indiquez au site où chaque projet est servi : la page affiche alors deux liens à côté de la liste des projets.

```sh
configmagic-server admin --repos /var/fossil \
  --project-url 'fossil/*=https://fossil.configmagic.com/*' \
  --project-url 'terrafrik=https://terrafrik.configmagic.com/'
```

`--project-url MOTIF=URL` peut être répété ; la première règle qui correspond l'emporte. Un `*` dans le motif représente la fin du nom ; dans l'adresse, il représente ce qu'il a reconnu (dans un nom d'hôte il prend un seul libellé, dans un chemin il peut contenir des barres obliques). Seules les adresses `https` sont acceptées (`http` sur `localhost`), sans nom d'utilisateur ni mot de passe. `/api/whoami` donne les `urls` des projets que la personne administre.

- **Ouvrir l'interface Fossil** ouvre l'adresse du projet dans un nouvel onglet.
- **Ouvrir dans l'application ConfigMagic** suit `configmagic://clone?url=<adresse>&name=<nom>`. L'application de bureau s'ouvre (ou passe au premier plan) avec le formulaire de clonage rempli ; elle ne clone jamais toute seule, la personne vérifie l'adresse et appuie sur **Cloner**. Le paquet Linux enregistre le schéma `configmagic://`. Sous Windows et macOS, les installateurs ne l'enregistrent pas encore, et un deuxième lancement ouvre une deuxième fenêtre. `configmagic gui configmagic://…` fait de même dans l'interface web.


## Fichier de configuration et `check` (configmagic-server)

`configmagic-server run --config /etc/configmagic/server.json` lit les mêmes réglages dans un fichier JSON ; chaque chemin y est un pointeur vers un fichier ou un dossier :

```json
{
  "listen": "127.0.0.1:8099",
  "repos": "/var/fossil",
  "emails_dir": "/etc/configmagic/emails",
  "admins": "/etc/configmagic/admins.txt",
  "audit": "/var/log/configmagic/audit.log",
  "project_urls": ["fossil/*=https://fossil.configmagic.com/*"],
  "auth": [
    { "type": "header", "header": "X-Forwarded-Email", "trusted_proxies": ["127.0.0.1"] }
  ],
  "services": { "admin": { "enabled": true } }
}
```

Les clés sont `listen`, `repos`, `emails_dir`, `admins`, `host_list`, `requests_dir`, `audit`, `skin_sso_logout`, `project_urls`, `auth`, `services`. Une clé inconnue est refusée (une faute de frappe ne doit pas désactiver une protection), de même que toute clé dont le nom contient `secret`, `password` ou `token` et qui n'est pas un pointeur (`…_file` ou `…_env`) : les secrets ne vont jamais dans le fichier. Avec un fichier, une liste `auth` absente est une erreur : le serveur ne démarre pas sans moyen de connexion. Trois moyens existent pour l'instant, `header`, `bearer` et `oidc` ; les autres du plan (`password`, `mtls`…) sont refusés avec « not available yet ». Ils sont essayés dans l'ordre de la liste, le premier qui reconnaît la requête l'emporte, et un identifiant invalide arrête la requête (jamais de repli vers un moyen plus faible).

**`bearer`** accepte un jeton d'accès OpenID Connect dans `Authorization: Bearer …`, ce que détiennent les applications après **Se connecter…**. Aucun proxy n'est nécessaire pour ces requêtes.

```json
{ "type": "bearer", "issuer": "https://sso.example.org/realms/team", "audience": "configmagic", "require_email_verified": true }
```

Le serveur va chercher le document de découverte du fournisseur et ses clés de signature (ou `jwks_url`, si vous l'indiquez) et rien d'autre ; les adresses doivent être en `https` (`http` seulement sur cette machine). Les clés sont gardées dix minutes, et un identifiant de clé inconnu provoque au plus une nouvelle lecture toutes les trente secondes. Un jeton n'est accepté que s'il est signé en RS256 ou ES256 (jamais `none` ni un secret partagé), émis par exactement cet `issuer`, destiné à cette `audience`, non expiré, et porteur d'une revendication `email` ; avec `require_email_verified`, le fournisseur doit aussi dire que l'adresse est vérifiée. L'`audience` est obligatoire : configurez votre fournisseur pour que les jetons destinés à ConfigMagic la portent. Un serveur qui n'a que `bearer` ou `oidc` ne fait confiance à aucun en-tête : il peut écouter sur une adresse publique sans `--trusted-proxy`.

**`oidc`** connecte les personnes lui-même, sans proxy devant (Keycloak, Authentik, Entra, Google…) : un navigateur qui demande la page est envoyé chez le fournisseur, revient avec un code, et reçoit une session.

```json
{ "type": "oidc", "issuer": "https://sso.example.org/realms/team", "client_id": "configmagic",
  "redirect_url": "https://admin.example.org/auth/callback",
  "client_secret_file": "/run/credentials/configmagic.service/oidc",
  "session_key_file": "/run/credentials/configmagic.service/session-key",
  "session_hours": 8, "require_email_verified": true }
```

Déclarez `redirect_url` (elle doit finir par `/auth/callback`) chez le fournisseur. Le déroulement est le code d'autorisation avec PKCE (S256), un `state` aléatoire et un `nonce` ; le jeton d'identité est vérifié comme un jeton bearer (signature, émetteur, audience = `client_id`, dates) et son nonce doit correspondre. `client_secret_file` (ou `client_secret_env`) est facultatif : omettez-le pour un client public. `session_key_file` (ou `session_key_env`) est obligatoire : au moins 32 octets que seul le serveur connaît, par exemple `openssl rand -base64 48 > session-key` en mode 0600 ; le changer déconnecte tout le monde. La session est un cookie qui ne contient que l'e-mail et quelques faits, signé avec cette clé, `HttpOnly`, `SameSite=Lax`, `Secure` (et préfixé `__Host-`) en https, valable `session_hours` (8 par défaut). Une personne dont la session manque, est altérée ou a expiré est simplement renvoyée se connecter ; les appels d'API reçoivent 401 au lieu d'une redirection. `/auth/logout` ne termine que la session de ConfigMagic : celle du fournisseur reste, donc se reconnecter est silencieux jusqu'à sa fin. Derrière un proxy qui termine le TLS, `redirect_url` reste l'adresse https publique. Un seul moyen `oidc` est accepté.

**Changement de comportement.** L'en-tête d'identité était cru de quiconque atteignait le port. Il n'est plus cru que des adresses de `trusted_proxies` (`--trusted-proxy`), par défaut cette machine (`127.0.0.1`, `::1`). Un proxy sur la même machine n'a rien à faire ; un proxy ailleurs ou dans un conteneur doit être nommé, sinon toutes les requêtes reçoivent 401.

`configmagic-server check [mêmes drapeaux]` lit la configuration exactement comme `run`, signale ce qu'elle désigne (`ok`, `FAIL`, `skip`) et sort avec 1 en cas de problème. Il ne démarre rien et n'écrit rien.


## Comptes à partir des listes (le service `accounts`)

Une personne qui figure sur la liste autorisée d'un projet a besoin d'un compte Fossil pour agir dans le dépôt. Le service des comptes le crée pour vous : plus besoin d'ajouter deux fois la même adresse.

```sh
configmagic-server run --repos /var/fossil --emails-dir /etc/configmagic/emails --accounts-every 5m
configmagic-server accounts sync --repos /var/fossil --emails-dir /etc/configmagic/emails --dry-run
```

Dans le fichier de configuration : `"services": { "accounts": { "enabled": true, "every": "5m", "revoke_strays": false } }`. `accounts sync` fait un passage tout de suite (pour cron ou la CI), affiche ce qu'il a fait et sort avec 1 si quelque chose a échoué ; `--dry-run` ne change rien et dit seulement ce qui se passerait.

- Une personne sur la liste qui n'a pas de compte en reçoit un : identifiant = son e-mail, les droits par défaut (`ghijkmnoprwc` : cloner, déposer, wiki, tickets, son mot de passe ; aucune administration) et un **mot de passe aléatoire que personne ne voit ni ne conserve**. Elle se connecte par votre barrière ou par `oidc`, pas avec ce mot de passe. Un compte qui existe déjà n'est jamais modifié, renommé ni supprimé.
- `*@*` ne crée rien (il n'y a personne à nommer), et une adresse qui n'est pas un simple e-mail est ignorée.
- Un projet **sans fichier de liste est laissé tranquille** : une liste absente n'est pas une liste vide.
- Avec `--accounts-revoke` (`revoke_strays`), un compte dont l'identifiant est une adresse e-mail, qui est sur aucune liste et n'est pas administrateur général **perd tous ses droits** (le compte reste pour que l'historique garde son auteur, et un administrateur peut rendre les droits). Les comptes qui ont le droit d'administration (`a`) ou de configuration (`s`) sont seulement signalés, jamais touchés, de même que les identifiants qui ne sont pas des e-mails (`anonymous`, `developer`…). Laissez cette option éteinte tant que vous n'avez pas lu un `--dry-run`.
- Chaque création et chaque retrait de droits va au journal d'audit avec l'acteur `accounts`. Le passage peut être répété sans risque ; un compte qui échoue est signalé et le passage continue avec les autres.


## La page de demande et la liste d'hôte comme services

**La page de demande.** `--request-page-listen 127.0.0.1:8100` (ou `"services": { "requests": { "enabled": true, "listen": "127.0.0.1:8100" } }`, avec `--requests-dir`) sert la page publique « demander l'accès » qui écrit les fichiers de demande décrits plus haut : aucun programme séparé n'est nécessaire. Placez-la derrière votre porte d'entrée sur son propre nom d'hôte (par exemple `acces.example.org`) et donnez cette adresse dans le lien `request-access` que renvoie votre page de refus. Le lien peut porter `?project=nom&service=hôte`, qui préremplissent le formulaire.

- La personne doit être connectée par les mêmes moyens que le site d'administration : l'e-mail est celui que le moyen de connexion a prouvé, **jamais un e-mail saisi dans le formulaire**.
- Le fichier est celui que le site d'administration lit déjà (`courriel`, `projet`, `service`, `message`, `statut`), écrit en une fois en mode 0660 : une page de demande que vous faites déjà tourner continue de fonctionner à côté.
- Elle ne dit jamais si un projet existe ni si la personne est déjà sur sa liste : ces cas répondent « envoyée » et n'écrivent rien. Il en va de même d'une deuxième demande pour le même projet tant que la première attend.
- Limites : cinq envois par heure et dix demandes en attente par personne, un message de 500 caractères au plus en texte brut (les caractères de contrôle sont retirés), et le dossier cesse d'accepter des demandes cent fichiers avant la limite du site d'administration.
- Rien n'est envoyé par e-mail. La personne est invitée à attendre la réponse des administrateurs du projet.

**La liste d'hôte.** Le fichier est déjà réécrit au démarrage et après chaque changement fait par le site. `--host-list-every 5m` (ou `"services": { "hostlist": { "enabled": true, "every": "5m" } }`) le réécrit aussi périodiquement, pour des listes modifiées à la main ou par un autre outil ; le fichier n'est touché que si son contenu diffère. `configmagic-server hostlist write --repos … --emails-dir … --admins … --host-list FICHIER` le fait une fois et s'arrête, pour cron ou la CI.
