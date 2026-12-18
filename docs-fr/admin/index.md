# Administration technique

Pour les personnes qui font tourner les serveurs ConfigMagic. Rien ici n'est nécessaire pour *utiliser* un projet ; voir [Par où commencer](../start/index.md).

## Les éléments

| Élément | Ce que c'est | Page |
|---|---|---|
| Dépôt Fossil | Un fichier `<projet>.fossil` par projet. Utilisateurs et droits y sont stockés. | [Héberger un projet](../start/hosting.md) |
| Authentification unique | Keycloak et oauth2-proxy devant Fossil. | [Authentification unique](../sso.md) |
| Site d'administration | `configmagic serve-admin` : une page web pour tous les projets d'un serveur. | [Site d'administration](site.md) |
| Programme serveur | `configmagic-server` : le site d'administration plus les comptes à partir des listes, la page de demande, la liste d'hôte et la connexion (`header`, `bearer`, `oidc`) en un programme avec un fichier de configuration. | [configmagic-server](server.md) |
| Thèmes | L'apparence des pages des projets hébergés, en trois langues. | [Thèmes](skins.md) |
| Déploiement | Derrière le proxy, avec un gestionnaire de services. | [Déployer](deploy.md) |
| Exploitation | Sauvegardes, journal d'audit, dépannage. | [Exploitation](operations.md) |

## Qui administre quoi

| Rôle | Défini par | Peut |
|---|---|---|
| **Administrateur général** | Un e-mail dans le fichier `--admins` | Voir et modifier tous les projets ; accorder le droit setup (`s`) |
| **Administrateur de projet** | Un utilisateur Fossil du projet, identifiant = son e-mail, avec le droit `a` ou `s` | Voir et modifier ce projet seulement |
| **Tous les autres** | | Rien sur ce site (403) |

Un seul site sert tous les projets d'un serveur. Chaque projet garde ses propres administrateurs : on peut confier un projet à son équipe sans ouvrir les autres.

## Principes

- **Des pointeurs, jamais de secrets.** Aucun mot de passe, jeton ou clé dans la documentation, les listes ou le journal. Un mot de passe généré est affiché une fois, à l'administrateur qui l'a demandé.
- **La liste autorisée est la liste d'accès.** Quand les comptes sont créés à la première connexion, les e-mails autorisés décident qui entre. Gardez-la courte et relisez-la.
- **Le proxy est la frontière de confiance.** Avec la connexion par en-tête, le site croit l'en-tête d'e-mail reçu, mais seulement des proxys que vous nommez (par défaut cette machine) ; il ne doit donc être joignable que par le proxy. `bearer` et `oidc` n'ont pas besoin de proxy ; voir [configmagic-server](server.md).
