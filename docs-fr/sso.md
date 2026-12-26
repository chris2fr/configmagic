# Serveurs derrière une authentification unique (SSO)

Certains serveurs Fossil, comme `terrafrik.configmagic.com`, sont placés derrière un proxy d'authentification (oauth2-proxy avec Keycloak). Un simple `fossil clone` ne peut pas le franchir, car Fossil ne sait pas faire une connexion OpenID Connect. `configmagic` le sait : il se connecte pour vous, puis parle au serveur par un petit proxy local qui ajoute votre jeton de connexion.

![Se connecter une fois : vous approuvez un code dans le navigateur, ConfigMagic garde le jeton et l'ajoute aux requêtes](img/diagram-sso.fr.svg)

## Utilisation

Connectez-vous une fois par serveur (la première fois, indiquez où se trouve le service de connexion) :

```bash
configmagic login --issuer https://keycloak.example/realms/main --client-id configmagic-cli \
                  --fossil-user alice https://terrafrik.configmagic.com/
```

Il affiche un code et une adresse web (et l'ouvre). Approuvez la connexion dans le navigateur. Avec `--fossil-user`, il demande aussi votre mot de passe Fossil pour ce serveur, sans l'afficher ; définissez `CONFIGMAGIC_FOSSIL_PASSWORD` pour le fournir sans question.

Pendant l'attente, la commande répète l'adresse et le code chaque minute, avec le temps restant. Sur un serveur sans navigateur (SSH, conteneur), utilisez `--no-browser` et ouvrez l'adresse sur un autre appareil.

Si la page dit **« You are already authenticated as different user … Please sign out first »**, votre navigateur est connecté au service de connexion sous un autre nom. Déconnectez-vous là-bas (pour Keycloak, la page de compte de ce domaine) ou ouvrez l'adresse dans une fenêtre privée. La commande affiche cette aide avec la première adresse, puis à chaque rappel.

### Depuis l'application

L’application de bureau et l’interface web ont un grand bouton **Se connecter au Hub** sur l’écran d’accueil. Appuyez dessus : l’application ouvre la page d’approbation dans votre navigateur, montre le code, le temps restant et le même conseil de déconnexion, et **Annuler la connexion** l’arrête. Pour un autre serveur, ouvrez **Un autre serveur** et donnez son adresse, son service de connexion (émetteur) et le nom du client ; les autres serveurs y sont listés, avec **Se déconnecter**. Si un serveur demande son propre mot de passe Fossil, saisissez-le dans l’onglet **Distant** d’un projet, sous **Ce projet demande son propre mot de passe** (comme `--fossil-user` et la demande de mot de passe). Une connexion faite dans l’application et une faite avec `configmagic login` sont la même connexion.

Si `clone` ou `sync` se termine par **« 502 Bad Gateway »**, la requête n'a jamais atteint le serveur : le relais local de ConfigMagic n'a pas pu s'y connecter. Il affiche maintenant la vraie raison dans votre terminal (en anglais) avant, par exemple « could not reach hôte: … (the server answered the secure handshake badly: it may have no site or certificate for this name) ». Vérifiez l'adresse ; un projet qui n'existe pas sur ce serveur donne ce genre d'erreur.

Ensuite, rien ne change dans votre façon de travailler :

```bash
configmagic clone https://terrafrik.configmagic.com/ terrafrik
cd terrafrik && configmagic commit -m "..." && configmagic sync
```

`configmagic sso` liste vos connexions et `configmagic logout <hôte>` en supprime une. L'interface web et l'application de bureau utilisent la même connexion enregistrée pour cloner et synchroniser, mais la connexion elle-même se fait pour l'instant en ligne de commande.

## Une seule connexion { #one-sign-in }

Avec un hub, une seule connexion dans le navigateur sert aux pages web, à l’application de bureau, à `configmagic login` (en un clic : la page du hub demande d’approuver le programme), à l’application Android et, par la ligne de commande, à l’extension VS Code.

Un code à saisir auprès du service de connexion ne sert que là où aucun navigateur de la même machine ne peut répondre (SSH, conteneur), ou pour un serveur qui n’est pas un hub. Pour n’avoir qu’**un seul client Keycloak**, là aussi, créez un unique client *public*, par exemple `configmagic` :

- **Standard flow** activé, avec PKCE `S256`, adresse de retour `https://<hub>/auth/callback` ;
- **OAuth 2.0 Device Authorization Grant** activé ;
- un **mappeur d’audience** qui ajoute `configmagic` au jeton d’accès ;
- sur le hub, `client_id: "configmagic"` pour le moyen `oidc`, et le même nom comme `audience` du moyen `bearer` et comme `discovery.client_id`.

Un client public n’a pas de secret : la connexion web n’est alors protégée que par PKCE.

## Fonctionnement

1. `login` exécute le **flux d'autorisation d'appareil** OAuth : vous approuvez un code court dans votre navigateur, donc aucune adresse de redirection n'est à déclarer.
2. `clone` et `sync` démarrent un proxy sur `127.0.0.1` pendant la durée de la commande. Il ajoute `Authorization: Bearer <jeton>` à chaque requête et fait revenir par lui les redirections. Les jetons sont renouvelés automatiquement.
3. Le compte Fossil s'applique toujours. Fossil vérifie le mot de passe dans ses propres messages de synchronisation ; le programme transmet donc votre utilisateur et mot de passe Fossil à Fossil pour cette seule commande.
4. Le serveur est mémorisé sous son adresse réelle (sans identifiants) et la synchronisation automatique est désactivée pour ce clone, car Fossil seul ne pourrait pas franchir la barrière.

## Ce que le serveur doit accepter

J'ai testé tout le côté programme face à un faux Keycloak et une fausse barrière. Je n'ai **pas** pu tester votre vrai Keycloak ni votre oauth2-proxy ; vérifiez donc ces points côté serveur :

- **Un client Keycloak** pour le programme : public (sans secret), avec le *flux d'autorisation d'appareil OAuth 2.0* activé. Nommez-le comme vous voulez et passez-le avec `--client-id`.
- **Des jetons que le proxy accepte.** L'audience du jeton doit inclure ce qu'attend oauth2-proxy, et il doit porter l'adresse e-mail, car l'accès se fait par liste d'adresses autorisées. Dans Keycloak, cela passe en général par un mappeur d'audience et le scope `email` (utilisez `--scopes "openid email"`).
- **oauth2-proxy doit accepter les jetons porteurs.** À ma connaissance, c'est l'option `--skip-jwt-bearer-tokens` plus `--oidc-extra-audience` pour le nouveau client. Vérifiez les noms exacts dans la documentation de votre version. S'il refuse un jeton d'accès, essayez `--bearer id_token`.
- Dans l'installation `flakeops`, les emplacements sont le module `fossil-terrafrik-sso` et le client Keycloak « terrafrik ».

## Ce qui est stocké, et les risques

- **Les jetons et votre mot de passe Fossil sont gardés dans le trousseau du système** quand il y en a un : le Trousseau de macOS, le Gestionnaire d'identifiants de Windows, ou un Secret Service sous Linux (GNOME Keyring, KWallet, KeePassXC ; cela demande le programme `secret-tool` du paquet `libsecret-tools` et une session de bureau). `~/.configmagic/sso.json` ne garde alors que ce qui n'est pas secret : l'émetteur, le nom du client, l'expiration et votre nom d'utilisateur Fossil.
- **Sans trousseau** (un serveur, un conteneur, une session SSH, ou un trousseau verrouillé ou qui refuse), tout reste dans `~/.configmagic/sso.json`, lisible par vous seul, avec les jetons et le mot de passe en clair, comme dans les versions précédentes. `configmagic sso` et la fin de `configmagic login` disent lequel est utilisé. Une connexion n'est jamais perdue parce qu'un trousseau l'a refusée, et un ancien `sso.json` est déplacé dans le trousseau à sa prochaine lecture.
- `CONFIGMAGIC_KEYRING=off` n'utilise jamais le trousseau. `CONFIGMAGIC_KEYRING=require` refuse de garder une connexion ailleurs : l'absence de trousseau est alors une erreur, pas un repli silencieux vers le fichier.
- Une connexion très longue (plus d'environ 8 Ko de jetons) ne tient pas dans le trousseau Linux et reste dans le fichier.
- Un trousseau protège d'un dossier personnel copié, d'une sauvegarde, d'un disque volé et des autres comptes de la machine. Il ne protège pas d'un programme qui tourne sous votre compte et interroge le trousseau ; sous Linux, tout programme de votre session le peut.
- Pendant une synchronisation, le proxy local n'accepte de requêtes que sur `127.0.0.1`, et seulement sous un préfixe de chemin aléatoire ; un autre programme de la machine ne peut donc pas simplement emprunter le jeton.
- Les erreurs et les sorties masquent tout mot de passe présent dans une URL.

## Scénarios

**Valeurs par défaut.** La fenêtre de connexion et `configmagic login` commencent avec un serveur, un service de connexion et un nom de client portés par la compilation : `https://hub.configmagic.com/`, `https://key.resdigita.org/realms/master` et `configmagic-cli`. Ce sont des suggestions : changez-en n'importe laquelle, et un serveur déjà utilisé garde les siennes. `configmagic login` sans adresse se connecte au serveur par défaut. Une compilation peut les remplacer, ou les vider pour n'avoir aucune suggestion, avec `-ldflags "-X github.com/chris2fr/configmagic/internal/core.DefaultServer=https://… -X github.com/chris2fr/configmagic/internal/core.DefaultIssuer=https://… -X github.com/chris2fr/configmagic/internal/core.DefaultClientID=…"` (pour l'application de bureau : `wails build -ldflags "…"`). Ce sont des adresses publiques et un nom de client public, jamais des secrets.

**Première connexion à un hôte.** `configmagic login --issuer … --client-id … https://hôte/` : il affiche l'adresse et le code, ouvre la page, et les répète chaque minute avec le temps restant. Approuvez dans le navigateur, et il se termine tout seul.

**Sur un serveur sans navigateur.** Ajoutez `--no-browser`, puis ouvrez l'adresse sur un autre appareil.

**La page dit « already authenticated as different user ».** Votre navigateur est connecté au service de connexion sous un autre nom. Déconnectez-vous là-bas, ou utilisez une fenêtre privée.

**Le clone échoue avec un 502.** Le relais n'a pas pu joindre le serveur ; il dit pourquoi (voir [Ligne de commande et connexion](start/admin.md)). Un hôte dont vous n'avez pas configuré la connexion renvoie une redirection, que le programme signale au lieu de la suivre.

**Avec l'application.** Après une connexion en ligne de commande, l'application clone et synchronise avec le même jeton.

**Quitter une machine.** `configmagic logout <hôte>` supprime le jeton et le mot de passe Fossil gardé.

**Utiliser le site d'administration depuis l'application.** La section **Comptes** de l'application appelle le site d'administration avec le même jeton. Cela ne marche que si la passerelle devant ce site accepte les jetons ; sinon elle signale que le jeton n'a pas été accepté.
