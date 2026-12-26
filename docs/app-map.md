# Map of the desktop app

Every screen of the desktop app, and the tabs inside each. The same screens open in a browser with `configmagic gui`. How to use them: [Work with files](start/app.md).

```text
ConfigMagic
│
├── Start screen (buttons)
│   ├── Start screen ............... click the logo, recent projects
│   ├── Projects, in folder tabs
│   │   ├── [Local]          this computer’s · New project · Open Folder · Import File · folder root
│   │   ├── [Public]         the Hub’s · Clone by address
│   │   ├── [Protected]      once signed in · Ask for a new project · Clone by address
│   │   └── [Private]        once signed in · Ask for a new project · Clone by address
│   ├── Log in to Hub ................ only while not signed in
│   ├── ⚙ (top right) ConfigMagic Settings
│   │   ├── [Local System-Wide Settings]  language, theme, folders, file manager,
│   │   │                                 sync interval, updates, CMDB, Orders, Fossil
│   │   └── [Hub-Wide Settings]           open the Hub’s administration,
│   │                                     Hub domain name (optional)
│   ├── 👤 (top right) My account .... your projects, useful links, sign in and out
│   └── Open in browser
│
├── An open project
│   │
│   ├── Project start screen, top bar
│   │   ├── ← ConfigMagic
│   │   ├── Tickets · Wiki · Forum · Chat · Downloads · Files · History · Branches · Tags
│   │   ├── Chat (Remote only) · CMDB (Local only, alpha)
│   │   └── Top right: gear, Sync icon (then asks about auto-sync)
│   ├── [Remote] ..................... the project on the server (Link with Hub, if none) · Fossil UI
│   ├── [Local] ...................... the copy on this computer (Clone, if not here) · Fossil UI
│   │   └── Files → Working folder: Files · Add · Commit · Branches & tags
│   └── The gear’s window
│       ├── [General] ................ details, skin, this computer
│       ├── [Project Admin] .......... Accounts · Access requests · Open in hub.configmagic.com/admin
│       ├── [Sync] ................... auto-sync and its check, server address, Push · Pull
│       └── [Local settings] ......... repository file, default user, ignored files,
│                                      open folder with, save a copy, move, use another
│
└── Menus (File, View, Sites, Help)   the same screens, plus Manage projects and About
```

`[ ]` marks a tab. A view appears only if the project has it and you may see it. A project that is not on this computer shows **Remote** and **Settings** only.
