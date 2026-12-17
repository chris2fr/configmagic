# Site d'administration

[English](../../admin/site.md) · **Français**

`configmagic serve-admin` est un petit serveur web, un mode du même programme que l'application. Il liste et modifie les utilisateurs Fossil et les e-mails autorisés de chaque projet d'un serveur. La page existe en français et en anglais.

```bash
configmagic serve-admin --repos /var/fossil \
    --emails-dir /etc/configmagic/emails \
    --admins /etc/configmagic/admins.txt \
    --audit /var/log/configmagic-admin.log \
    --listen 127.0.0.1:8099
```

| Option | Sens | Défaut |
|---|---|---|
| `--repos` | Dossier des `<projet>.fossil` (obligatoire) | |
| `--emails-dir` | Dossier des `<projet>.txt` : e-mails autorisés, un par ligne, `#` pour les commentaires | aucun (liste désactivée) |
| `--admins` | Fichier des administrateurs généraux, un e-mail par ligne | aucun |
| `--audit` | Fichier où chaque modification est ajoutée | aucun |
| `--listen` | Adresse. **Gardez 127.0.0.1.** | `127.0.0.1:8099` |
| `--user-header` | En-tête portant l'e-mail connecté | `X-Forwarded-Email` |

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
