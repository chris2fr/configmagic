# Map of the desktop app

Every screen of the desktop app, and the tabs inside each. The same screens open in a browser with `configmagic gui`. How to use them: [Work with files](start/app.md).

```text
ConfigMagic
│
├── Left column
│   ├── Start screen ............... click the logo
│   ├── My account ................. sign in, sign out, another server
│   ├── Projects cloned here ....... opens a project            ↻ rereads both lists
│   ├── Available on the server .... opens a project not here yet
│   ├── ConfigMagic Settings
│   │   ├── [Local System-Wide Settings]  language, theme, folders, file manager,
│   │   │                                 sync interval, updates, CMDB, Orders, Fossil
│   │   └── [Hub-Wide Settings]           open the Hub’s administration,
│   │                                     administration site, server for clone
│   ├── Projects
│   │   ├── [Remote-Only]    on the Hub, not here: New · Set Hub · Open · Clone · by address
│   │   ├── [Local-Remote]   here, syncing: New · Set Hub · folder root · Open · Import
│   │   ├── [Local-Only]     here only: New · folder root · Open · Import
│   │   ├── [Open Folder]    server address and “Also ask to create on Hub” are optional
│   │   └── [Import File]    the same two options
│   └── Open in browser
│
├── A project
│   ├── Sync button and how it syncs by itself (top right)
│   ├── [Local] ...................... the copy on this computer
│   │   ├── Tickets · Wiki · Forum · Downloads
│   │   ├── Files
│   │   │   └── Working folder: Files · Add · Commit · Branches & tags
│   │   ├── History · Branches · Tags
│   │   ├── CMDB (alpha, if turned on)
│   │   └── Local Admin ............. repository file, default user, ignored files,
│   │                                 open folder with, save a copy, move, use another
│   ├── [Remote] ..................... the project on the server
│   │   ├── Tickets · Wiki · Forum · Downloads
│   │   ├── Versioned Files · History · Branches · Tags · Chat
│   │   └── Hub Admin
│   │       ├── Address ............. set the server, or create the project there
│   │       ├── Push-Pull
│   │       ├── Accounts
│   │       ├── Access requests
│   │       └── Open in hub.configmagic.com/admin
│   └── [Settings] ................... this project
│       ├── Project details
│       ├── Skin
│       ├── Auto-sync
│       └── This computer ............ remove from the list, delete the local copy
│
└── Menus (File, View, Sites, Help)   the same screens, plus Manage projects and About
```

`[ ]` marks a tab. A view appears only if the project has it and you may see it. A project that is not on this computer shows **Remote** and **Settings** only.
