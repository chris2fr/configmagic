# Thèmes

[English](../../admin/skins.md) · **Français**

Un *thème* (skin) Fossil est l'apparence des pages web d'un projet : en-tête, pied de page, style. Il est stocké **dans chaque dépôt** : chaque projet doit donc l'avoir appliqué une fois. ConfigMagic fournit un thème, `configmagic-multilingual` : français, anglais et arabe (de droite à gauche), clair et sombre, adapté aux téléphones, avec un sélecteur de langue (FR | EN | عربي) et une page d'accueil de wiki par langue.

## Appliquer

Sur un ordinateur qui a le projet :

```bash
configmagic skin list
configmagic skin apply sviatlana --lang fr --wiki
```

Sur un serveur, sur un fichier de dépôt :

```bash
configmagic skin apply --repo /var/fossil/sviatlana.fossil --lang fr --sso-logout /logout --wiki
```

Ou sur le site d'administration : choisir le projet, **Apparence**, choisir la langue, **Appliquer le thème multilingue**. Lancez `serve-admin` avec `--skin-sso-logout /logout` (l'adresse qui déconnecte de toute la chaîne, voir plus bas) pour que le thème affiche un lien Déconnexion qui fonctionne.

| Option | Sens |
|---|---|
| `--lang fr\|en\|ar` | Langue par défaut (les visiteurs peuvent changer ; le choix est mémorisé) |
| `--sso-logout URL` | Derrière l'authentification unique, adresse où l'on se déconnecte. Utilisez `/logout` sur l'hôte du projet si votre serveur web l'associe à toute la chaîne (déconnexion du proxy, puis de Keycloak). Le `/oauth2/sign_out` du proxy seul n'efface que son cookie, et la session Keycloak encore ouverte reconnecte aussitôt la personne. Le thème masque alors le lien Connexion de Fossil. Doit commencer par `/` ou `https://` |
| `--wiki` | Crée aussi `fr/Index`, `en/Index`, `ar/Index` si elles n'existent pas. Les pages existantes ne sont jamais modifiées |
| `--skin NOM`, `--dir DOSSIER` | Un autre thème intégré, ou un dossier avec `header.txt`, `footer.txt`, `css.txt`, `details.txt` |
| `--repo FICHIER` | Un fichier de dépôt au lieu d'un projet |

Appliquer de nouveau remplace le thème (en-tête, pied de page, style) par celui fourni. Les modifications faites dans Admin → Skins de Fossil sont écrasées ; gardez votre variante avec `--dir`.

## Conventions de contenu

- Les pages wiki d'une langue s'appellent `fr/…`, `en/…`, `ar/…` ; la liste du wiki montre la langue du visiteur et propose « afficher toutes les langues ».
- L'entrée Accueil du menu ouvre `docs/<lang>/home.md` sur trunk si le projet l'a, sinon la page d'accueil de Fossil.

Les écrans propres à Fossil (chronologie, formulaires de tickets) restent en anglais ; seuls l'en-tête, le menu et le pied de page du thème sont traduits.
