# Carte de l’application de bureau

Tous les écrans de l’application de bureau, et les onglets de chacun. Les mêmes écrans s’ouvrent dans un navigateur avec `configmagic webapp`. Comment s’en servir : [Travailler avec les fichiers](start/app.md).

```text
Configmagic
│
├── Onglets : [Bienvenue] · [un projet] · [un autre] …     ⧉ vers une fenêtre à part
├── Barre d’outils (suit l’onglet)
├── Menus : Projet · Hub · Administration · Édition · Affichage · Fenêtre · Aide
│
├── Bienvenue
│   ├── ☰ Emplacements (à gauche)
│   │   ├── Mes projets ............. ceux dont vous êtes de l’équipe
│   │   ├── Local ................... cet ordinateur : Nouveau projet · Ouvrir un dossier · Importer
│   │   └── Hub ..................... Publics · Protégés · Privés (une fois connecté)
│   ├── Projets récents
│   └── En haut à droite : aide, chat, langue, ⚙ Réglages, 👤 Mon compte
│
└── L’onglet d’un projet
    ├── Vues : Tickets · Wiki · Forum · Chat · Téléchargements · Fichiers · Historique · Branches · Étiquettes · CMDB (Local, alpha)
    ├── [Distant] .................... le projet sur le serveur · Interface Fossil
    ├── [Local] ...................... la copie de cet ordinateur · Interface Fossil
    │   └── Fichiers → Dossier de travail : Fichiers · Ajouter · Valider · Branches et étiquettes
    └── La fenêtre de l’engrenage : Général · Administration du projet · Synchronisation · Réglages locaux
```

`[ ]` désigne un onglet. Une vue n’apparaît que si le projet la contient et que vous avez le droit de la voir. Un projet absent de cet ordinateur ne montre que **Distant** et **Réglages**.
