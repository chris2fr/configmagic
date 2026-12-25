# Carte de l’application de bureau

Tous les écrans de l’application de bureau, et les onglets de chacun. Les mêmes écrans s’ouvrent dans un navigateur avec `configmagic gui`. Comment s’en servir : [Travailler avec les fichiers](start/app.md).

```text
ConfigMagic
│
├── Colonne de gauche
│   ├── Écran d’accueil ............ cliquer sur le logo
│   ├── Mon compte ................. se connecter, se déconnecter, autre serveur
│   ├── Projets clonés ici ......... ouvre un projet            ↻ relit les deux listes
│   ├── Disponibles sur le serveur . ouvre un projet pas encore ici
│   ├── Réglages de ConfigMagic
│   │   ├── [Réglages locaux]          langue, thème, dossiers, gestionnaire de fichiers,
│   │   │                              intervalle de synchronisation, mises à jour,
│   │   │                              CMDB, Commandes, Fossil
│   │   └── [Réglages de tout le Hub]  ouvrir l’administration du Hub,
│   │                                  site d’administration, serveur pour cloner
│   ├── Projets
│   │   ├── [Sur le Hub seulement]  Nouveau · Choisir le Hub · Ouvrir · Cloner · par adresse
│   │   ├── [Ici et sur le serveur] Nouveau · Choisir le Hub · dossier par défaut · Ouvrir · Importer
│   │   ├── [Ici seulement]         Nouveau · dossier par défaut · Ouvrir · Importer
│   │   ├── [Ouvrir un dossier]     adresse serveur et demande au Hub facultatives
│   │   └── [Importer un fichier]   les deux mêmes options
│   └── Ouvrir dans le navigateur
│
├── Un projet
│   ├── Bouton Synchroniser et mode automatique (en haut à droite)
│   ├── [Local] ...................... la copie de cet ordinateur
│   │   ├── Tickets · Wiki · Forum · Téléchargements
│   │   ├── Fichiers
│   │   │   └── Répertoire de travail : Fichiers · Ajouter · Valider · Branches et étiquettes
│   │   ├── Historique · Branches · Étiquettes
│   │   ├── CMDB (alpha, si activée)
│   │   └── Administration locale ... fichier de dépôt, utilisateur par défaut, fichiers
│   │                                 ignorés, ouvrir le dossier avec, copier, déplacer
│   ├── [Distant] .................... le projet sur le serveur
│   │   ├── Tickets · Wiki · Forum · Téléchargements
│   │   ├── Fichiers versionnés · Historique · Branches · Étiquettes · Chat
│   │   └── Administration du Hub
│   │       ├── Adresse ............. choisir le serveur, ou y créer le projet
│   │       ├── Envoi-réception
│   │       ├── Comptes
│   │       ├── Demandes d’accès
│   │       └── Ouvrir dans hub.configmagic.com/admin
│   └── [Réglages] ................... ce projet
│       ├── Détails du projet
│       ├── Thème
│       ├── Synchronisation automatique
│       └── Cet ordinateur ........... retirer de la liste, supprimer la copie locale
│
└── Menus (Fichier, Affichage, Sites, Aide)   les mêmes écrans, plus Gérer les projets et À propos
```

`[ ]` désigne un onglet. Une vue n’apparaît que si le projet la contient et que vous avez le droit de la voir. Un projet absent de cet ordinateur ne montre que **Distant** et **Réglages**.
