# Map of the desktop app

Every screen of the desktop app, and the tabs inside each. The same screens open in a browser with `configmagic webapp`. How to use them: [Work with files](start/app.md).

```text
Configmagic
│
├── Tabs: [Welcome] · [a project] · [another] …        ⧉ to a window of its own
├── Toolbar (follows the tab)
├── Menus: File · Edit · View · Admin · Help
│
├── Welcome
│   ├── ☰ Places (left side)
│   │   ├── My projects ............. those whose team you are on
│   │   ├── Local ................... this computer: New project · Open Folder · Import File
│   │   └── Hub ..................... Public · Protected · Private (once signed in)
│   ├── Recent projects
│   └── Top right: help, chat, language, ⚙ Settings, 👤 My account
│
└── A project’s tab
    ├── Views: Tickets · Wiki · Forum · Chat · Unversioned files · Files · History · Branches · Tags · CMDB (Local, alpha)
    ├── [Remote] ..................... the project on the server · Fossil UI
    ├── [Local] ...................... the copy on this computer · Fossil UI
    │   └── Files → Working folder: Files · Add · Commit · Branches & tags
    └── The gear’s window: General · Users · Access requests · Sync · Local settings
```

`[ ]` marks a tab. A view appears only if the project has it and you may see it. A project that is not on this computer shows **Remote** and **Settings** only.
