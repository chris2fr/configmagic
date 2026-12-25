# Carte de l’application de bureau

Tous les écrans de l’application de bureau, et les onglets de chacun. Les mêmes écrans s’ouvrent dans un navigateur avec `configmagic gui`. Comment s’en servir : [Travailler avec les fichiers](start/app.md).

```text
ConfigMagic
│
├── Écran d’accueil (boutons)
│   ├── Écran d’accueil ............ cliquer sur le logo, projets récents
│   ├── Projets
│   │   ├── [Distant]        les projets du Hub, avec ou sans copie ici : une liste ; cloner par adresse
│   │   ├── [Local]          ceux de cet ordinateur : Nouveau · Choisir le Hub · dossier par défaut ·
│   │   │                    Ouvrir · Importer
│   │   ├── [Ouvrir un dossier]     adresse serveur et demande au Hub facultatives
│   │   └── [Importer un fichier]   les deux mêmes options
│   ├── Projets clonés ici ......... ouvre un projet            ↻ relit les deux listes
│   ├── Disponibles sur le serveur . ouvre un projet pas encore ici
│   ├── Se connecter au Hub ......... seulement tant qu’on n’est pas connecté
│   ├── ⚙ (en haut à droite) Réglages de ConfigMagic
│   │   ├── [Réglages locaux]          langue, thème, dossiers, gestionnaire de fichiers,
│   │   │                              intervalle de synchronisation, mises à jour,
│   │   │                              CMDB, Commandes, Fossil
│   │   └── [Réglages de tout le Hub]  ouvrir l’administration du Hub,
│   │                                  site d’administration, serveur pour cloner
│   ├── 👤 (en haut à droite) Mon compte .... vos projets, liens utiles, se connecter, se déconnecter
│   └── Ouvrir dans le navigateur
│
├── Un projet ouvert
│   │
│   ├── Accueil du projet et barre du haut
│   │   ├── ← ConfigMagic
│   │   ├── Tickets · Wiki · Forum · Téléchargements · Fichiers · Historique · Branches · Étiquettes
│   │   ├── Chat (Distant seulement) · CMDB (Local seulement, alpha)
│   │   ├── Administration locale (Local) ou Administration du Hub (Distant)
│   │   └── Réglages du projet
│   ├── Bouton Synchroniser et mode automatique (en haut à droite)
│   ├── [Distant] .................... le projet sur le serveur (Relier au Hub, s’il n’y en a pas)
│   ├── [Local] ...................... la copie de cet ordinateur (Cloner, si elle manque)
│   │   ├── Fichiers → Répertoire de travail : Fichiers · Ajouter · Valider · Branches et étiquettes
│   │   └── Administration locale → fichier de dépôt, utilisateur par défaut, fichiers
│   │                               ignorés, ouvrir le dossier avec, copier, déplacer
│   └── Fenêtre du projet
│       ├── [Réglages du projet] ..... détails, thème, synchronisation, cet ordinateur
│       └── [Administration du Hub] .. Adresse · Envoi-réception · Comptes ·
│                                      Demandes d’accès · Ouvrir dans hub.configmagic.com/admin
│
└── Menus (Fichier, Affichage, Sites, Aide)   les mêmes écrans, plus Gérer les projets et À propos
```

`[ ]` désigne un onglet. Une vue n’apparaît que si le projet la contient et que vous avez le droit de la voir. Un projet absent de cet ordinateur ne montre que **Distant** et **Réglages**.
