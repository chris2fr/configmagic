# Map of the desktop app

Every screen of the desktop app, and the tabs inside each. The same screens open in a browser with `configmagic gui`. How to use them: [Work with files](start/app.md).

```text
ConfigMagic
│
├── Start screen (buttons)
│   ├── Start screen ............... click the logo, recent projects
│   ├── Projects
│   │   ├── [Remote]         the Hub’s projects, each with or without a copy here: a list; clone by address
│   │   ├── [Local]          this computer’s: New · Set Hub · folder root · Open · Import
│   │   ├── [Open Folder]    server address and “Also ask to create on Hub” are optional
│   │   └── [Import File]    the same two options
│   ├── Projects cloned here ....... opens a project            ↻ rereads both lists
│   ├── Available on the server .... opens a project not here yet
│   ├── Log in to Hub ................ only while not signed in
│   ├── ⚙ (top right) ConfigMagic Settings
│   │   ├── [Local System-Wide Settings]  language, theme, folders, file manager,
│   │   │                                 sync interval, updates, CMDB, Orders, Fossil
│   │   └── [Hub-Wide Settings]           open the Hub’s administration,
│   │                                     administration site, server for clone
│   ├── 👤 (top right) My account .... your projects, useful links, sign in and out
│   └── Open in browser
│
├── An open project
│   │
│   ├── Project start screen, top bar
│   │   ├── ← ConfigMagic
│   │   ├── Tickets · Wiki · Forum · Downloads · Files · History · Branches · Tags
│   │   ├── Chat (Remote only) · CMDB (Local only, alpha)
│   │   ├── Local Admin (Local) or Hub Admin (Remote)
│   │   └── Project Settings
│   ├── Sync button and how it syncs by itself (top right)
│   ├── [Remote] ..................... the project on the server (Link with Hub, if none)
│   ├── [Local] ...................... the copy on this computer (Clone, if not here)
│   │   ├── Files → Working folder: Files · Add · Commit · Branches & tags
│   │   └── Local Admin → repository file, default user, ignored files,
│   │                     open folder with, save a copy, move, use another
│   └── Window of the project
│       ├── [Project Settings] ....... details, skin, auto-sync, this computer
│       └── [Hub Admin] .............. Address · Push-Pull · Accounts ·
│                                      Access requests · Open in hub.configmagic.com/admin
│
└── Menus (File, View, Sites, Help)   the same screens, plus Manage projects and About
```

`[ ]` marks a tab. A view appears only if the project has it and you may see it. A project that is not on this computer shows **Remote** and **Settings** only.
