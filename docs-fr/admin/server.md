# configmagic-server

`configmagic-server` est le côté serveur de Configmagic en un seul programme : le site d'administration, la création des comptes Fossil à partir des listes autorisées, la page « demander l'accès » et la liste d'hôte pour une barrière de connexion. Il peut aussi connecter les gens lui-même quand aucun proxy ne le fait. C'est ce que devient `configmagic serve-admin` : l'ancienne commande continue de fonctionner sans changement.

> **Où en est-il.** Construit et testé ici (tests Go, faux fournisseur OpenID, vrai Fossil 2.28), **pas encore utilisé sur un serveur de production**. Depuis la v0.6.12 il est dans le programme unique : `configmagic hub` (et `configmagic hub <commande>` pour ce qui est écrit plus bas `configmagic-server <commande>`). Appelé `configmagic-server` ou `configmagic-hub`, par un lien ou une copie, le programme se comporte comme eux. À venir : le TLS et les noms d'hôte dans la porte d'entrée, les applications qui lisent la découverte, et des serveurs qui partagent leurs réglages. La conception, avec les raisons et les décisions ouvertes, est dans `design/configmagic-server.md` du dépôt.

## À quoi ça sert

Un serveur héberge beaucoup de projets Fossil. Autour d'eux, il y a de petites tâches que quelqu'un doit faire et qui ne doivent jamais divulguer un secret : savoir qui demande, tenir la liste de qui peut entrer, créer les comptes Fossil correspondants, recevoir les demandes d'accès, laisser la porte d'entrée lire la liste. `configmagic-server` les fait au même endroit, avec un fichier de configuration, un journal d'audit et un ensemble de règles de sécurité, pour qu'une petite équipe n'ait pas besoin d'une collection de scripts.

## Services

| Service | Ce qu'il fait | Pour l'activer |
|---|---|---|
| `admin` | Le site d'administration et son API JSON : comptes, droits, listes autorisées, thèmes, demandes d'accès, audit. Voir [Site d'administration](site.md). | Toujours (c'est le service principal) |
| `accounts` | Crée le compte Fossil de chaque personne de la liste autorisée d'un projet ; peut retirer les droits de celles qui ont quitté la liste. | `--accounts-every 5m` ou `services.accounts` |
| `hostlist` | Tient à jour la liste unique qu'une barrière de connexion peut lire (`--host-list`), aussi quand les listes sont modifiées à la main. | `--host-list-every 5m` ou `services.hostlist` |
| `requests` | La page publique « demander l'accès ». | `--request-page-listen ADRESSE` ou `services.requests` |
| `front` | La porte d'entrée : connecte les gens, vérifie la liste de chaque projet, laisse Fossil répondre en leur nom. | `--front-listen ADRESSE --state-dir DOSSIER` ou `services.front` |

Un service qui s'arrête ou échoue arrête tout le programme (le gestionnaire de services le relance) ; `SIGINT` et `SIGTERM` arrêtent tout proprement, en terminant les requêtes en cours.

## Démarrage rapide

```sh
make build                                  # construit ./configmagic et ./configmagic-server
                                            # (ou téléchargez configmagic-<système>-<architecture> et nommez-le configmagic-server)
./configmagic-server check --repos /var/fossil --emails-dir /etc/configmagic/emails \
    --admins /etc/configmagic/admins.txt
./configmagic-server run   --repos /var/fossil --emails-dir /etc/configmagic/emails \
    --admins /etc/configmagic/admins.txt --audit /var/log/configmagic-admin.log
```

Sans connexion configurée, il se comporte comme `serve-admin` l'a toujours fait : il écoute sur `127.0.0.1:8099` et croit l'en-tête `X-Forwarded-Email`, **mais seulement depuis cette machine** (voir [le changement qui compte à la mise à jour](#passer-de-serve-admin)). Derrière un proxy situé sur une autre machine, nommez-le avec `--trusted-proxy`.

## Commandes

| Commande | Ce qu'elle fait |
|---|---|
| `run [options]` | Démarre les services activés (`admin` en est toujours un). `admin` et `serve-admin` sont d'autres noms pour la même chose. |
| `check [options]` | Lit la configuration exactement comme `run`, regarde chaque chemin, affiche `ok`, `FAIL` ou `skip` par élément et sort avec 1 en cas de problème. Ne démarre ni n'écrit rien. |
| `accounts sync [--dry-run] [--revoke] [options]` | Un passage du service `accounts`, pour cron ou la CI. |
| `hostlist write [options]` | Écrit une fois le fichier `--host-list`, seulement s'il diffère. |
| `users add\|passwd FICHIER COURRIEL`, `users remove FICHIER COURRIEL`, `users list FICHIER` | Gère le fichier des utilisateurs de la connexion `password`. Le mot de passe est lu au terminal (deux fois) ou sur l'entrée standard, jamais sur la ligne de commande. |
| `version`, `help` | |

## Réglages, en ligne de commande ou dans le fichier

Chaque réglage est une option ou une clé du fichier de configuration ; **une option l'emporte sur le fichier**, et le fichier sur la valeur par défaut. Le fichier est du JSON et chaque chemin y est un pointeur vers un fichier ou un dossier, jamais un secret.

| Option | Clé du fichier | Sens |
|---|---|---|
| `--config FICHIER` | | Le fichier de configuration |
| `--repos DOSSIER` | `repos` | Dossier des fichiers `<projet>.fossil`, sous-dossiers compris (obligatoire) |
| `--emails-dir DOSSIER` | `emails_dir` | Les listes autorisées, `<projet>.txt` |
| `--admins FICHIER` | `admins` | Administrateurs généraux, un e-mail par ligne |
| `--audit FICHIER` | `audit` | Où chaque changement est consigné |
| `--host-list FICHIER` | `host_list` | La liste unique pour une barrière de connexion |
| `--requests-dir DOSSIER` | `requests_dir` | Où sont gardées les demandes d'accès |
| `--skin-sso-logout URL` | `skin_sso_logout` | Adresse de déconnexion écrite dans les thèmes appliqués |
| `--project-url MOTIF=URL` (répétable) | `project_urls` | Adresse publique de chaque projet, pour les liens de la page d'administration |
| `--console-url MOTIF=URL` (répétable, v0.2.7) | `console_urls` | Page de chaque projet dans la console, montrée à qui peut y écrire |
| `--listen ADRESSE` | `listen` | Adresse du site d'administration (par défaut `127.0.0.1:8099`) |
| `--user-header NOM`, `--trusted-proxy ADRESSE` (répétable) | `auth` | Le moyen de connexion `header` |
| `--accounts-every D`, `--accounts-revoke` | `services.accounts` | Le service des comptes |
| `--host-list-every D` | `services.hostlist` | Le service de la liste d'hôte |
| `--request-page-listen ADRESSE` | `services.requests` | La page de demande |
| `--front-listen ADRESSE`, `--front-https`, `--front-max-procs N`, `--state-dir DOSSIER` | `services.front`, `state_dir` | La porte d'entrée |
| | `auth` | Les moyens de connexion, dans l'ordre (plus bas) |

Les durées comme `5m` doivent être d'au moins une minute. Une configuration que le programme ne comprend pas est refusée plutôt qu'à moitié utilisée.

## Moyens de connexion et fichier de configuration

`configmagic-server run --config /etc/configmagic/server.json` lit les mêmes réglages dans un fichier JSON ; chaque chemin y est un pointeur vers un fichier ou un dossier :

```json
{
  "listen": "127.0.0.1:8099",
  "repos": "/var/fossil",
  "emails_dir": "/etc/configmagic/emails",
  "admins": "/etc/configmagic/admins.txt",
  "audit": "/var/log/configmagic/audit.log",
  "project_urls": ["fossil/*=https://configmagic.com/*"],
  "auth": [
    { "type": "header", "header": "X-Forwarded-Email", "trusted_proxies": ["127.0.0.1"] }
  ],
  "services": { "admin": { "enabled": true } }
}
```

Les clés sont `listen`, `repos`, `emails_dir`, `admins`, `host_list`, `requests_dir`, `audit`, `skin_sso_logout`, `project_urls`, `console_urls`, `auth`, `services`. Une clé inconnue est refusée (une faute de frappe ne doit pas désactiver une protection), de même que toute clé dont le nom contient `secret`, `password` ou `token` et qui n'est pas un pointeur (`…_file` ou `…_env`) : les secrets ne vont jamais dans le fichier. Avec un fichier, une liste `auth` absente est une erreur : le serveur ne démarre pas sans moyen de connexion. Quatre moyens existent pour l'instant, `header`, `bearer`, `oidc` et `password` ; les autres du plan (`mtls`, `oauth2`, `fossil`) sont refusés avec « not available yet ». Ils sont essayés dans l'ordre de la liste, le premier qui reconnaît la requête l'emporte, et un identifiant invalide arrête la requête (jamais de repli vers un moyen plus faible).

**`bearer`** accepte un jeton d'accès OpenID Connect dans `Authorization: Bearer …`, ce que détiennent les applications après **Mon compte**. Aucun proxy n'est nécessaire pour ces requêtes.

```json
{ "type": "bearer", "issuer": "https://sso.example.org/realms/team", "audience": "configmagic", "require_email_verified": true }
```

Le serveur va chercher le document de découverte du fournisseur et ses clés de signature (ou `jwks_url`, si vous l'indiquez) et rien d'autre ; les adresses doivent être en `https` (`http` seulement sur cette machine). Les clés sont gardées dix minutes, et un identifiant de clé inconnu provoque au plus une nouvelle lecture toutes les trente secondes. Un jeton n'est accepté que s'il est signé en RS256 ou ES256 (jamais `none` ni un secret partagé), émis par exactement cet `issuer`, destiné à cette `audience`, non expiré, et porteur d'une revendication `email` ; avec `require_email_verified`, le fournisseur doit aussi dire que l'adresse est vérifiée. L'`audience` est obligatoire : configurez votre fournisseur pour que les jetons destinés à Configmagic la portent. Un serveur qui n'a que `bearer` ou `oidc` ne fait confiance à aucun en-tête : il peut écouter sur une adresse publique sans `--trusted-proxy`.

**`oidc`** connecte les personnes lui-même, sans proxy devant (Keycloak, Authentik, Entra, Google…) : un navigateur qui demande la page est envoyé chez le fournisseur, revient avec un code, et reçoit une session.

```json
{ "type": "oidc", "issuer": "https://sso.example.org/realms/team", "client_id": "configmagic",
  "redirect_url": "https://admin.example.org/auth/callback",
  "client_secret_file": "/run/credentials/configmagic.service/oidc",
  "session_key_file": "/run/credentials/configmagic.service/session-key",
  "session_hours": 8, "require_email_verified": true }
```

Déclarez `redirect_url` (elle doit finir par `/auth/callback`) chez le fournisseur. Le déroulement est le code d'autorisation avec PKCE (S256), un `state` aléatoire et un `nonce` ; le jeton d'identité est vérifié comme un jeton bearer (signature, émetteur, audience = `client_id`, dates) et son nonce doit correspondre. `client_secret_file` (ou `client_secret_env`) est facultatif : omettez-le pour un client public. `session_key_file` (ou `session_key_env`) est obligatoire : au moins 32 octets que seul le serveur connaît, par exemple `openssl rand -base64 48 > session-key` en mode 0600 ; le changer déconnecte tout le monde. La session est un cookie qui ne contient que l'e-mail et quelques faits, signé avec cette clé, `HttpOnly`, `SameSite=Lax`, `Secure` (et préfixé `__Host-`) en https, valable `session_hours` (8 par défaut). Une personne dont la session manque, est altérée ou a expiré est simplement renvoyée se connecter ; les appels d'API reçoivent 401 au lieu d'une redirection. `/auth/logout` met fin à la session Configmagic, puis à celle du fournisseur s’il dit où (`end_session_endpoint`) ; déclarez-y `https://<hostname>/` comme adresse de retour après déconnexion. Derrière un proxy qui termine le TLS, `redirect_url` reste l'adresse https publique. Un seul moyen `oidc` est accepté.

**Changement de comportement.** L'en-tête d'identité était cru de quiconque atteignait le port. Il n'est plus cru que des adresses de `trusted_proxies` (`--trusted-proxy`), par défaut cette machine (`127.0.0.1`, `::1`). Un proxy sur la même machine n'a rien à faire ; un proxy ailleurs ou dans un conteneur doit être nommé, sinon toutes les requêtes reçoivent 401.

`configmagic-server check [mêmes drapeaux]` lit la configuration exactement comme `run`, signale ce qu'elle désigne (`ok`, `FAIL`, `skip`) et sort avec 1 en cas de problème. Il ne démarre rien et n'écrit rien.


**`password`** convient à un petit serveur sans fournisseur d'identité : les gens se connectent avec une adresse e-mail et un mot de passe gardé dans un fichier local, sur un formulaire (puis un cookie de session) ou en HTTP Basic (ce qu'envoient `fossil clone --httpauth` et les scripts). Un administrateur crée les comptes ; il n'y a pas de page d'inscription.

```json
{ "type": "password", "users_file": "/var/lib/configmagic/users", "session_key_file": "/run/credentials/configmagic.service/session-key", "https": true }
```

```bash
configmagic-server users add /var/lib/configmagic/users ann@example.org   # demande le mot de passe deux fois
configmagic-server users passwd /var/lib/configmagic/users ann@example.org
configmagic-server users remove /var/lib/configmagic/users ann@example.org
configmagic-server users list /var/lib/configmagic/users
```

Le fichier contient des lignes `courriel:empreinte`, en mode 0600, avec uniquement des empreintes **argon2id** (jamais le mot de passe) ; il est relu quand il change, donc aucun redémarrage après `users add`. Les mots de passe ont au moins 12 caractères. Après 5 échecs en 15 minutes, l'adresse e-mail est bloquée 15 minutes, ainsi que l'adresse du client ; une adresse inconnue coûte autant de temps qu'un mauvais mot de passe et reçoit la même réponse. Le formulaire est sur `/auth/login` (`/auth/logout` déconnecte), refuse les envois venant d'autres sites et s'affiche en français pour les navigateurs qui le demandent. Mettez `"https": true` quand le site est servi en https (le cookie reçoit alors `Secure` et le préfixe `__Host-`) ; `session_key_file` et `session_hours` fonctionnent comme pour `oidc`. `oidc` et `password` possèdent tous deux `/auth/login` : un serveur n'en utilise qu'un. **Servez-le en https**, directement ou derrière un proxy qui termine le TLS : sinon les identifiants Basic et le formulaire circulent en clair. `configmagic-server check` compte les utilisateurs trouvés.

## Comptes à partir des listes (le service `accounts`)

Une personne qui figure sur la liste autorisée d'un projet a besoin d'un compte Fossil pour agir dans le dépôt. Le service des comptes le crée pour vous : plus besoin d'ajouter deux fois la même adresse.

```sh
configmagic-server run --repos /var/fossil --emails-dir /etc/configmagic/emails --accounts-every 5m
configmagic-server accounts sync --repos /var/fossil --emails-dir /etc/configmagic/emails --dry-run
```

Dans le fichier de configuration : `"services": { "accounts": { "enabled": true, "every": "5m", "revoke_strays": false } }`. `accounts sync` fait un passage tout de suite (pour cron ou la CI), affiche ce qu'il a fait et sort avec 1 si quelque chose a échoué ; `--dry-run` ne change rien et dit seulement ce qui se passerait.

- Une personne sur la liste qui n'a pas de compte en reçoit un : identifiant = son e-mail, la catégorie développeur de Fossil (`v` : ses droits sont réglés sur le compte `developer` du projet ; aucune administration) et un **mot de passe aléatoire que personne ne voit ni ne conserve**. Elle se connecte par votre barrière ou par `oidc`, pas avec ce mot de passe. Un compte qui existe déjà n'est jamais modifié, renommé ni supprimé.
- `*@*` ne crée rien (il n'y a personne à nommer), et une adresse qui n'est pas un simple e-mail est ignorée.
- Un projet **sans fichier de liste est laissé tranquille** : une liste absente n'est pas une liste vide.
- Avec `--accounts-revoke` (`revoke_strays`), un compte dont l'identifiant est une adresse e-mail, qui est sur aucune liste et n'est pas administrateur général **perd tous ses droits** (le compte reste pour que l'historique garde son auteur, et un administrateur peut rendre les droits). Les comptes qui ont le droit d'administration (`a`) ou de configuration (`s`) sont seulement signalés, jamais touchés, de même que les identifiants qui ne sont pas des e-mails (`anonymous`, `developer`…). Laissez cette option éteinte tant que vous n'avez pas lu un `--dry-run`.
- Chaque création et chaque retrait de droits va au journal d'audit avec l'acteur `accounts`. Le passage peut être répété sans risque ; un compte qui échoue est signalé et le passage continue avec les autres.


## La page de demande et la liste d'hôte comme services

**La page de demande.** `--request-page-listen 127.0.0.1:8100` (ou `"services": { "requests": { "enabled": true, "listen": "127.0.0.1:8100" } }`, avec `--requests-dir`) sert la page publique « demander l'accès » qui écrit les fichiers de demande décrits dans [Demandes d'accès](site.md#demandes-dacces) : aucun programme séparé n'est nécessaire. Placez-la derrière votre porte d'entrée sur son propre nom d'hôte (par exemple `acces.example.org`) et donnez cette adresse dans le lien `request-access` que renvoie votre page de refus. Le lien peut porter `?project=nom&service=hôte`, qui préremplissent le formulaire.

- La personne doit être connectée par les mêmes moyens que le site d'administration : l'e-mail est celui que le moyen de connexion a prouvé, **jamais un e-mail saisi dans le formulaire**.
- Le fichier est celui que le site d'administration lit déjà (`courriel`, `projet`, `service`, `message`, `statut`), écrit en une fois en mode 0660 : une page de demande que vous faites déjà tourner continue de fonctionner à côté.
- Elle ne dit jamais si un projet existe ni si la personne est déjà sur sa liste : ces cas répondent « envoyée » et n'écrivent rien. Il en va de même d'une deuxième demande pour le même projet tant que la première attend.
- Limites : cinq envois par heure et dix demandes en attente par personne, un message de 500 caractères au plus en texte brut (les caractères de contrôle sont retirés), et le dossier cesse d'accepter des demandes cent fichiers avant la limite du site d'administration.
- Rien n'est envoyé par e-mail. La personne est invitée à attendre la réponse des administrateurs du projet.

**Prévenir les administrateurs.** Avec un bloc `notify` dans le fichier de configuration, chaque nouvelle demande est envoyée par e-mail aux personnes qui administrent le projet (comptes avec les droits `a` ou `s` dont le login est une adresse e-mail) et aux administrateurs généraux, un message chacun :

```json
"notify": { "smtp": "smtp.example.org:587", "from": "configmagic@example.org",
            "user": "configmagic@example.org", "password_file": "/run/secrets/smtp-password" }
```

Le port 465 est en TLS dès le départ ; tout autre port doit proposer STARTTLS, sauf si le serveur de messagerie est cette machine. Omettez `user` et `password_file` pour un relais sans authentification. Le mot de passe est lu dans son fichier et n’est jamais dans la configuration. Un message qui ne part pas est noté dans le journal du serveur ; la demande est conservée dans tous les cas.

**La liste d'hôte.** Le fichier est déjà réécrit au démarrage et après chaque changement fait par le site. `--host-list-every 5m` (ou `"services": { "hostlist": { "enabled": true, "every": "5m" } }`) le réécrit aussi périodiquement, pour des listes modifiées à la main ou par un autre outil ; le fichier n'est touché que si son contenu diffère. `configmagic-server hostlist write --repos … --emails-dir … --admins … --host-list FICHIER` le fait une fois et s'arrête, pour cron ou la CI.

## Dire aux applications qui est le serveur (découverte et annuaire des projets)

Une application à qui l'on ne donne que l'adresse d'un serveur peut trouver le reste. `GET /.well-known/configmagic` est public et répond par un petit document JSON :

```json
{ "name": "Team", "server": "configmagic-server", "version": "0.2.0", "api": ["1"],
  "signin": { "type": "oidc", "issuer": "https://sso.example.org/realms/team", "client_id": "configmagic-cli" },
  "admin": "https://admin.example.org/", "request_access": "https://acces.example.org/", "projects": "/api/projects" }
```

Il est servi par le site d'administration et par la page de demande. Remplissez-le depuis le fichier de configuration ; tout ce qu'il contient est public par nature (des adresses et un identifiant de client public), jamais un secret :

```json
"discovery": { "name": "Team", "admin_url": "https://admin.example.org/",
               "request_url": "https://acces.example.org/", "client_id": "configmagic-cli" }
```

`signin.type` et `issuer` viennent de votre liste `auth` (`oidc` d'abord, sinon `bearer`, sinon `password`, sinon `none`) ; `client_id` est le client public que les applications utilisent pour la connexion par appareil. Les adresses doivent être en `https`. `api` liste les versions de l'interface que le serveur parle ; un programme qui n'en parle aucune le dit au lieu de deviner.

`GET /api/projects` (connecté) liste **les projets que cette personne peut atteindre** : tous pour un administrateur général, pour les autres ceux dont la liste autorisée les nomme ou contient `*@*`. Chaque entrée a `name`, `description` (la description de projet de Fossil), `role` (`administrator`, `contributor` ou `reader`, d'après les droits de leur compte Fossil), `account` (s'ils en ont déjà un), `clone_url` (d'après `--project-url`) et `secondary`. Un projet que la personne ne peut pas atteindre n'est pas mentionné.

Depuis un terminal, `configmagic discover https://admin.example.org/` affiche ce qu'un serveur dit de lui-même, ou dit que le site n'est pas un serveur Configmagic (il reste utilisable par son adresse). Les applications de bureau et de téléphone ne lisent pas encore ceci.

## La porte d'entrée (le service `front`)

`--front-listen 127.0.0.1:8140 --state-dir /var/lib/configmagic` (ou `"services": { "front": { "enabled": true, "listen": "127.0.0.1:8140", "https": true } }` avec `"state_dir"`) sert lui-même tous les projets Fossil de `--repos`, **à la place du proxy, de la barrière de connexion et du fichier de liste**. Une requête passe par quatre étapes :

1. **Qui demande ?** Les moyens de connexion `auth` décident, exactement comme pour le site d'administration. Une personne non connectée reçoit 401 (un navigateur est envoyé se connecter quand `oidc` est configuré).
2. **A-t-elle le droit d'entrer ?** Elle doit figurer sur la liste autorisée du projet (ou la liste contient `*@*`), ou être administratrice générale. Toute autre personne reçoit **403**, avec une page qui propose « Demander l'accès » (quand `discovery.request_url` est défini) et, pour les programmes, `{"error":"access_denied","cause":"rights","request_url":…}` et un en-tête `Link: <…>; rel="https://configmagic.com/rel/request-access"` que les applications comprennent déjà. Un projet qui n'existe pas reçoit exactement la même réponse : une personne connectée ne peut donc pas découvrir quels projets existent.
3. **Fossil répond en tant que cette personne.** Fossil tourne comme programme CGI pour la requête, avec `REMOTE_USER` égal à son e-mail : elle est connectée à son propre compte Fossil **sans mot de passe**, avec les droits de ce compte et son nom dans la chronologie. Si elle est sur la liste mais n'a pas encore de compte, Fossil voit le public (ce que `nobody` peut faire) jusqu'à ce que le [service des comptes](#comptes-a-partir-des-listes-le-service-accounts) l'ait créé.
4. **Ce que la porte ne transmet pas :** l'en-tête `Authorization` et ses propres cookies de session n'atteignent jamais Fossil, et un en-tête comme `Remote-User` envoyé par un client reste un en-tête ordinaire : seule la porte peut définir le `REMOTE_USER` que Fossil lit.

Les chemins sont les noms des projets : `https://fossil.example.org/team/beta/timeline` est le projet `team/beta` (le nom le plus long, jusqu'à trois parties, qui est un vrai dépôt). `/` liste les projets que la personne peut atteindre, `/api/projects` et `/.well-known/configmagic` sont les mêmes que sur le site d'administration, et `/logout` va vers `/auth/logout` avec `oidc`, sinon vers `--skin-sso-logout`.

À savoir :

- **La première requête vers un projet active `remote_user_ok` de Fossil** dans ce dépôt (une ligne de sa table `config` ; elle est inscrite au journal d'audit comme `remote-user-enable` par l'acteur `front`). Sans cela, Fossil ne croit pas `REMOTE_USER`. Si vous cessez d'utiliser la porte, vous pouvez le désactiver dans la page Admin → Access du dépôt.
- Les comptes doivent avoir un mot de passe et des droits pour que Fossil accepte `REMOTE_USER` ; le service des comptes les crée ainsi, et un compte sans droits (ce que laisse `--accounts-revoke`) ne peut pas se connecter de cette façon.
- `--front-https` (ou `"https": true`) dit à Fossil qu'il est servi en https, pour que ses liens le disent ; utilisez-le quand le TLS se termine sur un proxy devant la porte.
- `--front-max-procs` (16 par défaut) est le nombre maximal de processus Fossil simultanés ; au-delà, une requête reçoit 503 avec `Retry-After`. Chaque requête lance un processus Fossil, arrêté quand le client est parti et que Fossil écrit à nouveau ; il n'y a pas encore de limite de durée globale, c'est pourquoi le nombre est borné.
- `--state-dir` contient les scripts d'une ligne donnés à Fossil (`cgi/<projet>.cgi`, mode 0600) et le dossier personnel de Fossil. Le dossier doit être accessible en écriture à l'utilisateur du service.
- **Le client de Fossil** (`fossil clone`, `configmagic clone`) atteint un projet par la porte quand la requête porte une connexion que les moyens acceptent, comme un jeton `bearer` (les applications de Configmagic en envoient un). Un simple `fossil clone` avec un mot de passe Fossil, non : la porte est la barrière, et le mot de passe n'est pas ce qu'elle vérifie. Avec le moyen `password`, en revanche, `fossil clone --httpauth COURRIEL:MOT_DE_PASSE https://…/projet` fonctionne : la porte vérifie ce mot de passe dans le fichier des utilisateurs, puis donne l'identité à Fossil. Son 401 porte un défi `Basic` quand ce moyen est actif. Il a été testé avec un vrai `fossil clone` qui s'identifie par HTTP Basic.
- Elle ne fait pas encore le TLS, les noms d'hôte ni les sites statiques : placez-la derrière votre serveur web habituel, ou Caddy, pour cela, et ne supprimez que la barrière de connexion et le fichier de liste.

**Un dépôt créé avec Fossil seul est public.** `fossil new` laisse tout le monde lire : un tel fichier, déposé dans le dossier, s'ouvre aux visiteurs même s'il a une liste de personnes autorisées. `configmagic-server check` les nomme avec `WARN`. Voir [Privé, protégé ou public](site.md#prive-protege-ou-public).

## Passer de `serve-admin`

`configmagic serve-admin` et `configmagic-server run` prennent les mêmes options et se comportent de la même façon, avec **un changement voulu** : l'en-tête d'identité (`X-Forwarded-Email` ou celui que nomme `--user-header`) était cru de quiconque atteignait le port ; il n'est plus cru que des proxys que vous nommez avec `--trusted-proxy`, et par défaut seulement de cette machine (`127.0.0.1`, `::1`).

- Un proxy sur la même machine (Caddy ou nginx en boucle locale) : rien à changer.
- Un proxy sur une autre machine, ou dans un conteneur : ajoutez `--trusted-proxy ADRESSE_OU_PLAGE`, sinon toutes les requêtes reçoivent 401.
- Écouter sur une adresse qui n'est pas de boucle locale exige `--trusted-proxy` quand l'en-tête est la seule connexion, et une plage qui couvre toutes les adresses (`0.0.0.0/0`) est toujours refusée.

Pour comparer avant de basculer, lancez `configmagic-server check` avec les options de votre service actuel, et `accounts sync --dry-run` avant de laisser le service des comptes remplacer un script à vous.

## Quelle version un serveur exécute { #server-version }

Exécutez des versions publiées. Par exception, pour un correctif ou un essai, un commit de `master` peut être déployé une fois ses tests réussis. Sa version est alors la dernière publiée suivie de dix caractères du commit, sous la forme `vX.Y.Z-patchHASH` (`v0.6.16-patch45653c3f9f`) : ici `-patch` veut dire après cette version, pas avant. La recherche de mises à jour des applications ne regarde que les numéros publiés simples. Publiez une version peu après.

La version est fixée à la construction du programme : `-X main.version=...`, ou sur NixOS `services.configmagic.hub.version`, écrite sans le `v`.

## Règles de sécurité qu'il respecte

- Il écoute en boucle locale sauf demande contraire ; chaque moyen de connexion est nommé explicitement, et aucun n'est actif par défaut quand on utilise un fichier de configuration.
- Un en-tête n'est cru que de proxys nommés ; un mauvais jeton ou cookie ne se replie jamais sur un moyen plus faible.
- Les secrets ne sont que des pointeurs (`_file`, `_env`) ; un secret écrit dans le fichier est refusé, et aucun message d'erreur n'en montre un.
- Chaque POST exige l'en-tête `X-Requested-With`, les corps ont une taille limite et les changements sont écrits un à la fois.
- Le texte libre des personnes (messages de demande) est conservé et affiché en texte brut.
- Il ne contacte que les adresses de découverte et de clés de votre fournisseur d'identité (et aucune avec le seul moyen `header`).
- Chaque changement est dans le journal d'audit avec qui, quoi et quel projet ; l'acteur `accounts` et l'e-mail connecté sont distincts.

## Ce qui n'existe pas encore

- La déconnexion côté fournisseur, les jetons de rafraîchissement et l'association des groupes du fournisseur aux rôles de projet pour `oidc` ; un lien de déconnexion sur la page d'administration.
- Les applications qui envoient leur jeton de connexion au site d'administration (aujourd'hui, cela passe par la barrière ou par des jetons `bearer` que vous vérifiez vous-même).
- Le TLS, les noms d'hôte et les sites statiques dans la porte d'entrée ; les applications qui lisent la découverte et l'annuaire des projets (seul `configmagic discover` le fait aujourd'hui) ; les moyens `mtls` et `oauth2` ; et des serveurs qui se copient leurs réglages. Voir la conception.

## Jetons de synchronisation (auto-sync pour Fossil seul)

L'auto-sync de Fossil (une validation qui envoie et reçoit toute seule) demande que Fossil se connecte de lui-même. Une porte de connexion qui attend un navigateur, ou un jeton porteur qui expire en quelques minutes, ne le permettent pas. Un **jeton de synchronisation** le permet : un long secret (`cmt_…`) qui appartient à une personne, vit de 1 à 365 jours (90 par défaut), peut être révoqué, et que Fossil envoie comme mot de passe d'une connexion HTTP Basic (le nom d'utilisateur est l'adresse e-mail de la personne).

Activez le moteur en l'ajoutant à `auth`, **avant** `password` si vous avez les deux (un mot de passe Basic qui ne commence pas par `cmt_` est laissé au moteur suivant) :

```json
{ "type": "token", "tokens_file": "/var/lib/configmagic/tokens.json" }
```

Seule une empreinte de chaque jeton est conservée, dans un fichier lisible par le serveur seul. Le jeton n'est montré qu'une fois. Un jeton ne peut ni en créer ni en lister d'autres ; la personne se connecte avec son compte pour cela :

| Point d'accès | Ce qu'il fait |
|---|---|
| `POST /api/tokens/new` `{"label","days"}` | Crée un jeton pour la personne connectée et le renvoie une seule fois |
| `GET /api/tokens` | Liste les jetons valides de la personne (nom, identifiant, échéance ; jamais le jeton) |
| `POST /api/tokens/revoke` `{"id"}` | Révoque l'un de ses jetons |
| `GET /auth/check` | Pour une porte devant Fossil (nginx `auth_request`, Caddy `forward_auth`) : `204` et `X-Auth-Request-Email` quand la requête porte un identifiant valide connu de ce serveur et, si `X-Original-URI` désigne un projet, que la personne peut l'atteindre ; `401` avec un défi Basic sinon ; `403` quand elle ne peut pas atteindre le projet |

Dans les applications, tout choix autre que Désactivée sous **Synchronisation automatique** (ou `configmagic autosync on` dans un dossier de projet) demande un jeton, le donne à Fossil (`fossil remote scrub`, puis `fossil sync --httpauth e-mail:jeton`, qui le retient pour ce dossier) et active l'auto-sync. La désactiver ne supprime pas le jeton : révoquez-le avec `/api/tokens/revoke`. Pour remplacer un jeton, réactivez l'auto-sync.

**La porte doit laisser passer Basic.** Une porte comme oauth2-proxy accepte un jeton porteur ou une session de navigateur, pas Basic. Quand Fossil est derrière l'une d'elles, ajoutez un second chemin à côté : les requêtes qui portent `Authorization: Basic` sont vérifiées avec `GET /auth/check` sur ce serveur, tout le reste passe par la porte existante. C'est un changement de la configuration du proxy, pas de Configmagic, et il n'a été essayé ici qu'avec un Fossil servi par la porte d'entrée du serveur lui-même.

## Configmagic Hub : une seule adresse

`configmagic-hub` (ou `configmagic-server hub`) sert tout sur un seul hôte : la liste des projets à `/`, chaque projet à `/f/<nom>/` avec la connexion de la personne, l’administration à `/admin/` (un projet : `/admin/p/<nom>`), les demandes d’accès à `/admin/permissions` et les nouveaux projets à `/admin/app/new` (un identifiant, un nom et une description ; le nouveau projet reçoit l’habillage actuel, une page de wiki `index` dans la langue de la personne et son URL canonique). Il prend les options de `run`, plus : Les permissions d’un projet sont à `/admin/p/<nom>/permissions` : ses administrateurs les y gèrent, les autres les y demandent.

| Option | Ce qu’elle fait |
|---|---|
| `--public-url` | L’adresse à laquelle on joint le hub |
| `--root-folder fossil` | Sert `<repos>/fossil/<nom>.fossil` à `/f/<nom>/` |
| `--www-dir` | Sert ce dossier, un site déjà construit, à `/www/` |
| `--new-projects` | Permet de demander un projet, et crée ceux qui sont acceptés (`--requests-dir` doit être un dossier nommé `demandes`) |
| `--new-projects-fileedit-glob` | Les fichiers d’un nouveau projet modifiables dans le navigateur |
| `--alpha-websocket` | Alpha, désactivé par défaut : propose aux applications un WebSocket pour les mises à jour en direct et le chat. Un serveur web placé devant doit laisser passer le changement de protocole ; chaque personne l’active ensuite dans les réglages de l’application |

```bash
configmagic-hub --config hub.json --public-url https://hub.example.org --root-folder fossil --new-projects
```

Sans connexion, `/hub/public/` montre les projets publiés en lecture seule, et `/www/` sert un site déjà construit (`--www-dir`). Un projet est **publié** quand `nobody` a exactement `gjhorz2` (`gjhorz` avant la v0.4.4) et `anonymous` rien : un dépôt laissé aux réglages de Fossil n’y figure pas.

La console, si on l’active (`--console-state-dir`), est à `/console/<nom>` ; elle peut écrire dans tous les dépôts, comme le hub lui-même. Une page d’administration ouverte par quelqu’un qui n’administre rien là mène à la demande d’accès. Un projet nommé `f` ne serait pas accessible sous l’ancien nom du serveur.

### Connecter l’application en un clic

Sur un hub qui a `--public-url` et des jetons de synchronisation, l’application de bureau (et `configmagic gui`) se connecte sans code : elle ouvre le hub dans le navigateur, la personne clique sur **Autoriser**, et l’application reçoit son propre jeton de synchronisation, valable 90 jours, listé avec les autres et supprimé quand l’application se déconnecte. La page d’accueil du hub, et un lien `configmagic://connect?server=https%3A%2F%2Fhub.example.org`, ouvrent l’application pour cela ; elle demande confirmation. Aucun client n’est à déclarer chez le service de connexion pour cela. Quand le navigateur n’est pas sur la même machine que l’application (en SSH, dans un conteneur, sans écran), l’application utilise à la place un code à saisir, qui demande le client public de `configmagic login`.

### NixOS

Le flake a un module, `nixosModules.hub`, qui fait tourner le hub, avec devant lui un hôte virtuel Caddy pour le HTTPS. Le hub connecte les personnes lui-même (le backend `oidc` plus haut) : pas de relais de connexion. Il peut cohabiter avec les modules `admin`, `acces` et `doors`.

```nix
services.configmagic.hub = {
  enable = true;
  hostname = "hub.example.org";
  issuerUrl = "https://id.example.org/realms/x";
  clientId = "configmagic-hub";
  audiencesJetons = ["configmagic-cli"];   # pour `configmagic login`
  dossierConfig = "/etc/configmagic";
  depots = "/srv/fossil";
  rootFolder = "fossil";
  nouveauxProjets = true;
  www = "/var/www/site";   # le site construit, pour /www/
  portHub = 8301;
};
```

Avant de l’activer :

- chez le service de connexion, un client confidentiel avec l’adresse de retour `https://<hostname>/auth/callback`, et `https://<hostname>/` comme adresse après déconnexion ;
- `<dossierConfig>/hub-oidc-secret` (root, 0600) : le secret de ce client. La clé qui signe les sessions est faite au premier démarrage ;
- le fichier des administrateurs, et un groupe `fossil` qui peut écrire les dépôts.

Les jetons de synchronisation et les clés d’accès faits sur un autre site d’administration ne sont pas repris : le hub a les siens.

**Un seul client, et une ancienne adresse du hub.** Un seul client public peut servir au hub et aux programmes : on ne se connecte qu’une fois. `anciensNoms.hub` garde une ancienne adresse du hub en service : Fossil et l’API y répondent, tandis que les pages et la connexion du navigateur vont à la nouvelle adresse.

```nix
services.configmagic.hub = {
  # …
  clientId = "configmagic";
  clientSecret = false;               # client public (PKCE) : pas de fichier secret
  audiencesJetons = ["configmagic"];  # le même pour `configmagic login`
  anciensNoms.hub = ["hub.example.org"];
};
```

Le flake prend `nixpkgs` en entrée ; dans votre flake, `inputs.configmagic.inputs.nixpkgs.follows = "nixpkgs";` garde le vôtre.

### Faire tourner les deux un temps

Le hub peut tourner à côté des sites séparés, sur les mêmes dépôts, listes et fichier des administrateurs, sous son seul nom (sans `anciensNoms` ni `reprendre`).

```nix
services.configmagic.jetonsPartages = true;   # les mêmes jetons de synchronisation et clés temporaires
services.configmagic.hub.demandes = "/var/lib/configmagic-acces/demandes";   # la même liste de demandes en attente
```

Avec `jetonsPartages`, un jeton ou une clé faits sur l’un valent sur les deux : ils sont gardés dans `/var/lib/configmagic-jetons`, et ce que chacun avait fait est réuni une fois. Les deux doivent être construits avec une version qui a l’option. Ne laisser qu’un des deux créer les comptes d’après les listes (`comptes` vide tant que les portes le font) et les nouveaux projets. Garder l’option après la bascule.

### Passer des sites séparés au hub

Les personnes gardent ce qu’elles ont : leurs clones, leurs jetons de synchronisation et clés temporaires, les applications installées. Cela se fait en une bascule, une fois le hub essayé :

```nix
services.configmagic.hub = {
  # …
  anciensNoms = {
    depots = ["fossil.example.org"];
    admin = ["admin.example.org"];
    acces = ["acces.example.org"];
    console = ["console.example.org"];
    publics = ["public.example.org"];
    # l’adresse d’un seul projet (sa porte désactivée)
    projets."essai.example.org" = "essai";
  };
  reprendre = {
    # jetons = "/var/lib/configmagic-admin/jetons.json";   # sans jetonsPartages
    demandes = "/var/lib/configmagic-acces/demandes";
    console = "/var/lib/configmagic-console";   # le travail non validé
  };
  console = true;
  comptes = "5m";   # les comptes d’après les listes, que les portes créaient jusqu’ici
};
```

Dans le même changement, désactiver ce qui servait ces noms (les modules `admin`, `acces`, `console` et `public`, l’entrée `projects` de `doors`) ; le module refuse un nom qu’un autre sert encore. Garder le dossier des listes et le fichier des administrateurs où ils sont, ou pointer `listes` et `administrateurs` dessus.

- **Les projets :** `fossil.example.org/<nom>` reçoit la réponse de `/f/<nom>`, si bien qu’un clone existant n’a rien à changer.
- **Les navigateurs** sont envoyés des anciennes adresses vers les nouvelles, et se connectent une fois.
- **Les programmes** qui interrogent les anciennes adresses reçoivent leur réponse là, avec leur jeton.
- **Jetons, clés, demandes en attente et copies de la console** sont repris une fois, au premier démarrage du hub avec `reprendre` : le poser à la bascule, pas avant.

Pour revenir en arrière, réactiver les anciens modules et retirer ces lignes ; l’ancien état n’a pas été touché. Les jetons faits entre-temps sur le hub ne valent pas sur l’ancien site.

### Sur votre propre machine { #localhost }

Pour essayer ou déboguer un hub, sans domaine, certificat ni service de connexion :

```bash
configmagic-hub --localhost
```

- HTTPS sur `127.0.0.1:8443` seulement, avec un certificat que le hub signe lui-même et conserve. Le navigateur le signale une fois.
- Le programme affiche un lien. Le suivre permet à ce navigateur de se connecter sous **n’importe quelle** adresse : `admin@example.test` est l’administrateur ; saisissez-en une autre pour voir ce que voit un membre ou un inconnu. Traitez ce lien comme un mot de passe.
- Tout (projets, listes, certificat) est dans `configmagic-hub-localhost`, dans votre dossier de configuration, ou dans `--localhost-dir`.
- Il faut indiquer le certificat à la ligne de commande, sous Linux : `SSL_CERT_FILE=<dossier>/localhost.crt configmagic login https://localhost:8443/`.

C’est pour le débogage, pas pour faire tourner un hub pour d’autres.

### Le projet propre au Hub { #site-project }

À partir de la v0.5.0, le hub a un projet à lui, `hub`, qu’il crée à son premier démarrage. Il ne figure pas dans la liste des projets. Les administrateurs du Hub y ont le Setup de Fossil ; et tout compte connecté peut lire son wiki, dont l’accueil liste les projets qu’il peut voir. Le reste, ce sont eux qui l’accordent.

| Adresse | Ce que c’est |
|---|---|
| `/www/` | le site web, fait des fichiers du projet |
| `/hub/` | la liste des projets |
| `/hub/app/` | comment utiliser les applications, et vos projets à ouvrir dans le navigateur (ou la console) |
| `/hub/fossil/` | les pages Fossil du projet ; son accueil liste les projets que vous pouvez voir |
| `/hub/wiki`, `/hub/tickets`, `/hub/forum`, `/hub/chat`, `/hub/uv`, `/hub/files` | son wiki, ses tickets, son forum et son chat, sous le menu du Hub (`/wiki`, `/tickets`, `/forum`, `/chat` y mènent) |
| `/hub/setup` | son Setup Fossil |
| `/hub/admin/` | Hub Admin (de Configmagic, pas de Fossil) |

Tout projet a les mêmes vues à `/app/<projet>/wiki`, `/tickets`, `/forum`, `/chat`, `/uv` et `/files`.

Une copie du projet propre au Hub porte le nom du Hub, comme `configmagic.com_hub` : chaque Hub en a un appelé `hub`.

Vues par le Hub, les pages Fossil de ce projet portent le menu du Hub, et le Hub met son habillage à jour tout seul lors d’une mise à niveau, sauf s’il a été modifié à la main.

Ces pages ont le même menu, qui montre ce que vous pouvez ouvrir. Le projet se synchronise à `/f/hub` comme les autres. Un de vos projets déjà nommé `hub` est laissé tel quel, et le hub n’a alors pas le sien : renommez-le et redémarrez.

#### Le site web

`/www/` est fait des fichiers Markdown et des images **validés sur trunk**, dès qu’il y a un `README.md` ou un `index.md` : une validation, ou une synchronisation, les met aussitôt en ligne. Le wiki ne fait pas partie du site.

| Dans le projet | Sur le site |
|---|---|
| `index.md`, sinon `README.md` | la page d’accueil de son dossier |
| `services.md` | `/www/services` |
| `menu.md` | une liste de liens sur chaque page, dans votre ordre |
| `en/`, `fr/`, `es/` | les langues, à `/www/en/`, `/www/fr/`, `/www/es/` ; une page absente dans l’une est prise dans `en/` |
| `.png`, `.jpg`, `.gif`, `.webp`, `.avif`, `.svg`, `.ico` | les images, communes à toutes les langues hors de ces dossiers |

Ce que le projet n’a pas reste servi depuis `--www-dir` : les fichiers qui s’y trouvent gardent leur adresse.

**Qui peut écrire.** Ces pages portent l’adresse du hub : tant qu’un compte qui n’est pas celui d’un administrateur du Hub peut valider dans le projet ou l’administrer, le hub ne l’utilise pas pour `/www/`, et Hub Admin → Réglages cite ces comptes. Les autres peuvent avoir les droits de wiki, tickets, forum et chat (pas le `developer` de Fossil, qui comprend la validation). Rien du projet n’est exécuté : le HTML écrit dans une page et les liens à script sont écartés, et les scripts des images SVG sont désactivés.

Le site web est compilé à partir du projet du Hub à chaque changement du tronc. Écrivez-le dans `src/hub/www/` (`menu.md`, `en/`, `fr/`, `es/`) ; sans ce dossier, un `README.md` à la racine suffit. Images, polices et feuilles de style vont dans `src/hub/static/` (au Hub) ou `src/static/` (partagé), servies à `/static/…`, et dans `src/app/static/` (aux projets), servies à `/static/app/…`. Un `site.css` dans les deux premiers habille les pages. La page d’accueil liste aussi les projets que le lecteur peut voir, et Hub Admin montre les liens qui ne mènent nulle part.

Les thèmes sont construits à la demande. Placez les fichiers à remplacer (`header.txt`, `footer.txt`, `css.txt`, `details.txt`), ou un `extra.css` ajouté à la feuille de style fournie, dans `src/hub/skin/` (le projet du Hub) ou `src/app/skin/` (les autres projets), puis appuyez sur **Construire à partir des sources** dans Hub Admin. Le projet du Hub change aussitôt ; les autres sont proposés dans la mise à jour de tous les habillages. Un thème exécute du code sur les projets qui le portent : rien n’est construit tant que d’autres qu’un Hub Admin peuvent modifier les fichiers.

Une page est en Markdown (`.md`) ou un gabarit Go (`.tmpl`). Un gabarit reçoit `.Lang`, `.Email` et `.Projects` (chacun avec `.Name`, `.Description`, `.Visibility`, `.Role`, `.URL`), selon ce que le lecteur peut voir, et `{{define "title"}}…{{end}}` nomme la page. Une page d’accueil en gabarit liste elle-même les projets ; à une page en Markdown, le Hub ajoute la liste. Les scripts ne s’exécutent pas sur ces pages.

Un fichier de thème peut aussi être un gabarit Go (`header.txt.tmpl`), transformé en TH1 ou en CSS à la construction. Ses délimiteurs sont `<% %>`, il reçoit `.HubName`, `.HubURL` et `.Target` (`hub` ou `app`), et `<% th1 .HubName %>` écrit une valeur comme un seul mot TH1. À utiliser avec mesure : le TH1 seul se suit mieux.

## Hébergé par

Quand vous hébergez Configmagic pour d’autres, le produit garde son nom et vous êtes nommé à côté, sur les pages du Hub, l’application web et les pages Fossil des projets :

```bash
configmagic-hub --host-name "Les Grands Voisins" --host-logo /etc/host/logo.svg --host-url https://www.example.org …
```

`--host-logo` et `--host-url` sont facultatifs. Les applications de bureau et de téléphone ne l’affichent pas.

## Fichiers de réglages

`configmagic-hub` lit `/etc/configmagic/hub.json` quand il existe et qu’aucun `--config` n’est donné. Une option de la ligne de commande l’emporte, et une clé mal écrite est refusée. Les réglages propres au Hub sont sous `"hub"` :

```json
{
  "repos": "/var/fossil",
  "emails_dir": "/etc/configmagic/emails",
  "admins": "/etc/configmagic/admins.txt",
  "state_dir": "/var/lib/configmagic-hub",
  "hub": {
    "public_url": "https://hub.example.org",
    "new_projects": false,
    "host": { "name": "Les Grands Voisins", "url": "https://www.example.org" }
  }
}
```

Ses clés : `public_url`, `root_folder`, `www_dir`, `console_state_dir`, `website_origins`, `new_projects`, `project_templates`, `alpha_websocket`, `new_projects_fileedit_glob`, `brand` (`name`, `logo`, `color`, `url`), `host` (`name`, `logo`, `url`). Aucun secret n’y est écrit : seulement les chemins des fichiers qui les contiennent.

La console lancée seule lit de même `/etc/configmagic/console.json` (dans le Hub, la console se règle dans `hub.json`) :

```json
{ "repos": "/var/fossil", "emails_dir": "/etc/configmagic/emails", "state_dir": "/var/lib/configmagic-console", "listen": "unix:/run/configmagic-console/console.sock" }
```

Sous NixOS, les modules écrivent les deux fichiers ; ils se changent par les options du module.

## Marque blanche

Un Hub peut porter votre nom et vos couleurs :

```bash
configmagic-hub --brand-name "Acme Notes" --brand-logo /etc/acme/logo.svg --brand-color "#0a5c36" …
```

| Option | Ce qu’elle change |
|---|---|
| `--brand-name` | le nom dans la barre en haut de chaque page |
| `--brand-logo` | l’image à côté et dans l’onglet du navigateur (.svg, .png, .jpg ou .webp, 200 Ko au plus) |
| `--brand-color` | la couleur des barres, `#rrggbb` |
| `--brand-url` | où mène le nom (par défaut : l’accueil du Hub) |

Elles couvrent les pages du Hub, l’administration, l’application web et les pages Fossil des projets qui portent le thème Configmagic. Les applications de bureau et de téléphone, les courriels, le site web et le mot « Configmagic » dans les textes restent tels quels.
