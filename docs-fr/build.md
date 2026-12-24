# Compiler et publier

## Compiler depuis les sources

Il faut Go (la version indiquée dans `go.mod`). `just` liste les tâches ; le `Makefile` fait la même chose pour celles que la CI utilise.

```bash
just build         # le programme configmagic
just test          # Fossil doit être installé
just dist          # ligne de commande et programme serveur pour Linux, macOS et Windows, amd64 et arm64, dans dist/
just desktop       # application de bureau pour cette machine (installe Wails à la version fixée)
just mkdocs        # construit ce site dans site/
just check         # contrôle du format, vet et tests : à lancer avant de pousser
just check-all     # idem, plus le module de bureau et une construction stricte du site
just fmt           # gofmt des deux modules Go
just tidy          # go mod tidy des deux modules
just version       # la version qu'une compilation porterait
just clean         # supprime les programmes compilés, dist/, site/, desktop/build/bin et les caches Python
just clean-all     # clean, plus .venv et les programmes Fossil téléchargés
just release-check v0.1.16   # sur master, propre, à jour, notes écrites, étiquette libre
just release v0.1.16         # release-check, check, puis crée l'étiquette et la pousse
```

Sous Ubuntu 22.04, l'application de bureau demande `just webkit_tags= desktop`, car cette version n'a que WebKitGTK 4.0.

## Compilation croisée

| Cible | Depuis Linux |
|---|---|
| Ligne de commande, toute plateforme | Oui, `just dist`. C'est du Go pur. |
| Application de bureau pour Windows | Oui (`wails build -platform windows/amd64`, construite sur la machine Windows de la version ; sur Windows sur Arm elle tourne par émulation) |
| Application Android | Oui, avec le SDK Android : `cd mobile/android && gradle assembleRelease` (voir `mobile/README.md`). |
| Application iOS | Non. Il faut Xcode : compilez-la sur un Mac ou la machine macOS de la CI. |
| Application de bureau pour macOS | Non. Elle a besoin des bibliothèques d'Apple : compilez sur un Mac ou sur l'exécuteur macOS de la CI. |

## Inclure Fossil

Par défaut, le programme utilise le `fossil` de votre `PATH`. Une compilation avec `-tags bundled` embarque Fossil, le décompresse dans `~/.configmagic/bin/` au premier usage, et n'a besoin de rien d'installé.

1. Placez l'exécutable officiel de Fossil de chaque cible dans `fossil-bin/` (non versionné), nommé `fossil-<os>-<arch>` (`.exe` sous Windows), par exemple `fossil-linux-amd64`. Un fichier `fossil-bin/SHA256SUMS` facultatif est vérifié.
2. Lancez `just dist-bundled`. Les cibles sans fichier sont compilées sans Fossil.
3. Pour l'application de bureau, copiez le fichier dans `internal/fossilbin/blobs/` et ajoutez `bundled` aux `-tags` de Wails.

`scripts/fetch-fossil.sh VERSION` réalise l'étape 1 pour les versions publiées : il télécharge les archives officielles et les vérifie avec les empreintes de `scripts/fossil-sha256.txt`. Une plateforme sans empreinte listée est ignorée. Remplissez le fichier avec `scripts/fetch-fossil.sh --print-hashes VERSION`, comparez avec la [page de téléchargement de Fossil](https://fossil-scm.org/home/uv/download.html), puis validez.

Fossil est sous licence BSD à 2 clauses ; fournissez le texte de la licence avec le programme.

## Publier une version

1. Rédigez les notes dans `.github/release-notes/<étiquette>.md`, en anglais et en français.
2. Étiquetez et poussez : `git tag -a v0.1.2 -m "ConfigMagic v0.1.2"` puis `git push origin v0.1.2`.
3. Le workflow `release` teste, compile la ligne de commande pour six plateformes et les applications de bureau pour Windows, Linux et macOS, ajoute `SHA256SUMS.txt`, et publie une seule version GitHub avec ces notes. Lancez-le à la main depuis l'onglet Actions (avec un nom d'étiquette) pour reconstruire une étiquette existante.

Les applications de bureau ne sont pas signées, et l'application macOS n'est signée qu'« ad hoc ».

## L'application macOS est facultative

Les builds de tag produisent les programmes en ligne de commande et les applications Windows et Linux. Les machines macOS de GitHub manquent souvent : l'application macOS n'est construite que sur demande et ne bloque jamais une version : *Actions → release → Run workflow*, indiquez le tag existant et cochez **macos**. La liste des applications est dans `.github/desktop-matrix.json`. Sans l'application macOS, les notes de version disent aux utilisateurs de macOS de lancer `configmagic gui`.
