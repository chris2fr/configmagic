# Modifier le site web

Le site web du Hub, à `/www/`, est fait de fichiers gardés dans le projet propre au Hub. Vous modifiez un fichier, vous l’enregistrez, vous synchronisez, et le site est à jour. Il n’y a rien d’autre à compiler ni à envoyer.

## Qui le peut

Une personne administratrice du Hub. Ces pages portent l’adresse même du Hub : tant qu’un autre compte peut enregistrer dans le projet du Hub, ou l’administrer, le Hub cesse d’utiliser ce projet pour `/www/`. **Hub Admin → Settings** liste ces comptes.

## Obtenir les fichiers

Le projet du Hub est à `https://<votre hub>/f/hub`.

1. Dans l’application de bureau, choisissez **Cloner par adresse** et donnez cette adresse.
2. Ou avec Fossil seul, avec un jeton de synchronisation du Hub :

```bash
fossil clone https://<votre e-mail>@<votre hub>/f/hub hub.fossil
```

## Modifier une page

1. Ouvrez le dossier du projet et modifiez un fichier sous `src/hub/www/`.
2. Enregistrez-le, dans l’onglet **Local** de l’application ou avec `fossil commit`. Un nouveau fichier doit d’abord être ajouté (**Ajouter des fichiers**, ou `fossil add <fichier>`).
3. Synchronisez. Le site change aussitôt.

## Où vont les choses

| Dans le projet | Sur le site |
|---|---|
| `src/hub/www/en/`, `fr/`, `es/` | chaque langue, à `/www/fr/` et ainsi de suite ; une page absente d’une langue est prise dans `en/` |
| `src/hub/www/fr/services.md` | `/www/fr/services` |
| `index.md` ou `index.tmpl` | la page d’accueil de son dossier |
| `menu.md` | les liens en haut de chaque page, dans votre ordre |
| `src/hub/static/` | images, polices et feuilles de style, à `/static/…` ; `site.css` habille les pages |

Sans dossier `src/hub/www/`, un `README.md` à la racine du projet suffit pour un site d’une page.

## Les pages

Une page est en **Markdown** (`.md`) : son premier titre la nomme. On renvoie à une autre page par son nom sans `.md`, par exemple `[Services](services)`.

Une page peut aussi être un **gabarit Go** (`.tmpl`), quand elle doit tenir compte de la personne qui lit. Elle reçoit `.Lang`, `.Email` et `.Projects` (chacun avec `.Name`, `.Description`, `.Visibility`, `.Role`, `.URL`), et `{{define "title"}}…{{end}}` donne son titre.

Les scripts ne s’exécutent pas sur ces pages, et le HTML écrit dans une page Markdown est laissé de côté. On peut animer avec du CSS ou une image SVG animée.

## Vérifier

**Hub Admin** liste les liens qui ne mènent nulle part. Pour essayer une modification avant que quiconque la voie, faites tourner un Hub sur votre ordinateur avec `configmagic-hub --localhost`.

## L’apparence

Pour changer les couleurs et les en-têtes, voyez les thèmes dans [le programme serveur](server.md) : des fichiers dans `src/hub/skin/`, puis **Construire à partir des sources** dans Hub Admin.
