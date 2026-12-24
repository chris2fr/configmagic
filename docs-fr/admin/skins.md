# Thèmes

Un *thème* (skin) Fossil est l'apparence des pages web d'un projet : en-tête, pied de page, style. Il est stocké **dans chaque dépôt** : chaque projet doit donc l'avoir appliqué une fois. ConfigMagic fournit un thème, `configmagic-multilingual` : français, anglais et arabe (de droite à gauche), clair et sombre, adapté aux téléphones, avec un sélecteur de langue (FR | EN | عربي) et une page d'accueil de wiki par langue.

![L'aperçu n'écrit rien ; appliquer garde l'ancien thème en sauvegarde ; rétablir échange](../img/diagram-skin.fr.svg)

## Appliquer

Sur un ordinateur qui a le projet :

```bash
configmagic skin list
configmagic skin apply sviatlana --lang fr --wiki
```

Dans le dossier d'un projet, on peut omettre le nom : `configmagic skin apply --lang fr` (et `skin status`, `skin restore`) agit sur le projet auquel appartient ce dossier. Hors de tout projet, sans nom ni `--repo`, la commande le dit et s'arrête.

Dans l'application de bureau et dans `configmagic gui`, ouvrez un projet et utilisez **Local → Administration locale → Thème** (le fichier de dépôt de cet ordinateur) ou **Distant → Administration distante → Thème** (le projet sur le serveur, pour ses administrateurs) : la ligne d'état, la langue, les pages wiki de départ, la page d'accueil, **Aperçu**, **Appliquer le thème** et **Rétablir le thème précédent**, comme les commandes.

Sur un serveur, sur un fichier de dépôt :

```bash
configmagic skin apply --repo /var/fossil/sviatlana.fossil --lang fr --sso-logout /logout --wiki
```

Ou sur le site d'administration : choisir le projet, **Apparence**, choisir la langue, **Appliquer le thème multilingue**. Le champ **Page d'accueil** est `--index-page` (il propose l'accueil du wiki de départ, `/doc/trunk/README.md` et `/home` ; laissez-le vide pour ne pas changer l'adresse racine du projet), et la ligne d'état montre où mène `/`. Lancez `serve-admin` avec `--skin-sso-logout /logout` (l'adresse qui déconnecte de toute la chaîne, voir plus bas) pour que le thème affiche un lien Déconnexion qui fonctionne.

| Option | Sens |
|---|---|
| `--lang fr\|en\|ar` | Langue par défaut (les visiteurs peuvent changer ; le choix est mémorisé) |
| `--sso-logout URL` | Derrière l'authentification unique, adresse où l'on se déconnecte. Utilisez `/logout` sur l'hôte du projet si votre serveur web l'associe à toute la chaîne (déconnexion du proxy, puis de Keycloak). Le `/oauth2/sign_out` du proxy seul n'efface que son cookie, et la session Keycloak encore ouverte reconnecte aussitôt la personne. Le thème masque alors le lien Connexion de Fossil. Doit commencer par `/` ou `https://` |
| `--wiki` | Crée aussi `fr/Index`, `en/Index`, `ar/Index` si elles n'existent pas. Les pages existantes ne sont jamais modifiées |
| `--index-page CHEMIN` | Règle aussi ce qu'affiche l'adresse racine `/` du projet, par exemple `/wiki?name=fr/Index` (l'accueil du wiki de départ) ou `/doc/trunk/README.md`. Un chemin du projet, commençant par un seul `/`. C'est la valeur `index-page` de Fossil, une ligne de la table config du dépôt et non un nom de `fossil settings` (Admin → Configuration → Page d'accueil règle la même ligne). Sans l'option, elle n'est pas touchée. `skin restore` remet l'ancienne valeur, ou la supprime, seulement si cette application l'avait réglée |
| `--skin NOM`, `--dir DOSSIER` | Un autre thème intégré, ou un dossier avec `header.txt`, `footer.txt`, `css.txt`, `details.txt` |
| `--repo FICHIER` | Un fichier de dépôt au lieu d'un projet |

Appliquer de nouveau remplace le thème (en-tête, pied de page, style) par celui fourni. Les modifications faites dans Admin → Skins de Fossil sont écrasées ; gardez votre variante avec `--dir`.

## Suivi : état, aperçu, sauvegarde

Un thème vit dans chaque projet, dans les réglages Fossil du projet ; ConfigMagic y garde donc une petite trace.

```
configmagic skin status <projet>              # ce qui est appliqué, et est-ce à jour
configmagic skin apply <projet> --dry-run     # ce qui changerait ; rien n'est écrit
configmagic skin restore <projet>             # remet le thème qui était là avant
```

- **Tampon.** Chaque `skin apply` enregistre le nom du thème, sa version (le fichier `VERSION` du dossier du thème ; `custom` pour un dossier donné avec `--dir`), une empreinte de ses fichiers et la langue. `skin status` compare avec le thème contenu dans votre programme ConfigMagic : après une mise à jour de ConfigMagic, on voit quels projets sont en *mise à jour disponible*. Le site d'administration affiche la même ligne dans **Apparence**.
- **Modifié à la main.** Si quelqu'un a changé le thème dans l'éditeur de Fossil après son application, `skin status` le dit (le site d'administration aussi), car appliquer à nouveau remplace ces modifications.
- **Sauvegarde.** Avant de rien changer, `skin apply` garde le thème en place tel que l'écrit `fossil configuration export skin` (donc pas seulement l'en-tête, le pied de page, le CSS et les détails, mais aussi le JavaScript, le logo, le fond et l'icône d'un thème fait main), plus l'ancien tampon. Une seule sauvegarde est conservée ; appliquer un thème identique à l'actuel ne la remplace pas. `skin restore` la remet (par `fossil configuration reset skin` puis `import`) et garde le thème remplacé comme nouvelle sauvegarde : deux fois de suite, on revient en arrière puis en avant. Le site d'administration a **Rétablir le thème précédent**.
- **Aperçu.** `--dry-run` (le bouton **Aperçu des changements**) indique, pour l'en-tête, le pied de page, le CSS et les détails, s'ils sont nouveaux, modifiés ou inchangés, quel thème et quelle version sont là et lesquels suivraient, et quelles pages wiki de départ seraient créées. Rien n'est écrit.

La trace tient en deux lignes de plus dans la table `config` de Fossil du projet (`configmagic-skin` et `configmagic-skin-backup`). Fossil les ignore. Rétablir un projet qui n'avait pas de thème à lui le ramène à l'apparence par défaut de Fossil. Les pages wiki créées par `--wiki` ne sont jamais supprimées par un rétablissement.

## Conventions de contenu

- Les pages wiki d'une langue s'appellent `fr/…`, `en/…`, `ar/…` ; la liste du wiki montre la langue du visiteur et propose « afficher toutes les langues ».
- L'entrée Accueil du menu ouvre `docs/<lang>/home.md` sur trunk si le projet l'a, sinon la page d'accueil de Fossil.

Fossil n’a pas de traductions. Le thème remplace les mots des pages du **forum, des tickets et du wiki** en français et en arabe, seulement là où ils correspondent exactement et jamais dans ce que les personnes ont écrit ; ce qu’il ne connaît pas reste en anglais, comme les autres écrans (historique, fichiers, réglages). Un projet garde son ancien thème tant que le nouveau n’est pas appliqué (**Apparence** sur le site d’administration).

## Scénarios

**Première fois sur un projet.** `configmagic skin apply --dry-run <projet>` liste ce qui changerait et n'écrit rien. Si cela convient, `configmagic skin apply --lang fr --wiki <projet>`. L'ancien aspect est gardé en sauvegarde.

**Une nouvelle version de ConfigMagic a un thème plus récent.** `configmagic skin status <projet>` dit que le projet n'est pas à jour. Appliquez à nouveau ; la sauvegarde est rafraîchie, on peut donc toujours revenir.

**Ce n'est pas bien.** `configmagic skin restore <projet>` remet l'ancien thème. Relancez et vous êtes de retour sur le nouveau : rétablir échange, rien n'est perdu dans les deux sens.

**Quelqu'un a modifié le thème à la main.** `skin status` dit « modifié à la main depuis ». Appliquer écrase ces modifications (la sauvegarde les garde), regardez donc d'abord avec `--dry-run`.

**Je veux que les gens arrivent sur une page précise.** `--index-page /wiki?name=fr/Index` règle aussi ce que `/` affiche. C'est facultatif ; sans l'option la page d'accueil n'est pas touchée, et le rétablissement ne l'annule que si cette application l'avait réglée.

**Je préfère cliquer.** Les mêmes quatre étapes (état, aperçu, appliquer, rétablir) sont dans le site d'administration sous **Apparence** et dans la section **Thème** de l'application.
