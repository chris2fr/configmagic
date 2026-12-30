# Exports

Aujourd’hui, un ticket, une page wiki ou un fil du forum s’enregistre en **Markdown** (avec le lien vers l’original) ou s’imprime, sur papier ou en **PDF**, depuis les applications. Aucun export ne contient de formulaire.

## Formats prévus

Le bouton d’export devient une liste de formats. Ceux qui ne sont pas encore disponibles sont grisés.

| Format | Ce qu’il demande au Hub | Pour |
|---|---|---|
| Markdown | rien | ticket, page, fil (aujourd’hui) |
| Markdown avec en-tête (front matter) | rien | les mêmes, avec identifiant, état et dates en données |
| Quarto (`.qmd`) | rien : c’est le fichier source | continuer ailleurs avec Quarto |
| TXT, HTML, JSON | rien | lire, publier, programmes |
| ODT, DOCX | Pandoc, facultatif | suites bureautiques |
| Typst | Pandoc, facultatif | composition |
| PDF | l’impression de l’application aujourd’hui ; sur le Hub, Pandoc et Typst, facultatifs | envoyer et classer |
| XLSX, CSV | aucun programme de plus | les **listes** seulement : tickets, inventaire |

Un format dont le programme n’est pas installé sur le Hub reste grisé.

## Règles

- Ce qui est écrit dans un projet n’est pas fiable. Pandoc tourne avec `--sandbox`, pour qu’un texte ne puisse pas aller chercher des fichiers du serveur.
- Le Hub n’exécute jamais un fichier Quarto : Quarto exécute le code contenu dans un document.
- Un export n’ajoute aucun secret, et les messages supprimés ou en attente restent dehors.
