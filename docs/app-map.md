# Map of the desktop app

Every screen of the desktop app, and the tabs inside each. The same screens open in a browser with `configmagic gui`. How to use them: [Work with files](start/app.md).

```text
ConfigMagic
│
├── Left column
│   ├── Start screen ............... click the logo, recent projects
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
├── An open project
│   │
│   ├── Left column (replaces ConfigMagic’s)
│   │   ├── ← ConfigMagic
│   │   ├── Tickets · Wiki · Forum · Downloads · Files · History · Branches · Tags
│   │   ├── Chat (Remote only) · CMDB (Local only, alpha)
│   │   ├── Local Admin (Local) or Hub Admin (Remote)
│   │   └── Project Settings
│   ├── Sync button and how it syncs by itself (top right)
│   ├── [Local] ...................... the copy on this computer
│   │   ├── Files → Working folder: Files · Add · Commit · Branches & tags
│   │   └── Local Admin → repository file, default user, ignored files,
│   │                     open folder with, save a copy, move, use another
│   ├── [Remote] ..................... the project on the server
│   └── Window of the project
│       ├── [Project Settings] ....... details, skin, auto-sync, this computer
│       └── [Hub Admin] .............. Address · Push-Pull · Accounts ·
│                                      Access requests · Open in hub.configmagic.com/admin
│
└── Menus (File, View, Sites, Help)   the same screens, plus Manage projects and About
```

`[ ]` marks a tab. A view appears only if the project has it and you may see it. A project that is not on this computer shows **Remote** and **Settings** only.
