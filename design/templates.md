# Templates: starting from something

A proposal (December 2026). The pages to copy exist ([docs/start/templates.md](../docs/start/templates.md)); nothing else here is built.

## Why

An empty project is the hardest moment. The person has just decided to write things down, and gets a README of two lines. A template gives them the first ten questions, and gives everyone the same names for the same things. That second effect is worth more in the long run: when every server page has a line "Renew before", a list of what is about to expire can be made by a program.

## Three steps, each useful alone

### 1. Choose a template when starting a project (small)

"New project" offers: **Empty**, **Servers and services**, **A client**, **An association or small office**.

| | Pages (wiki) | Folders (files) | Ticket types |
|---|---|---|---|
| **Servers and services** | Home, Access, Procedures, Contacts, Decisions | `servers/`, `services/`, `config/` | Incident, Change, Question |
| **A client** | Home, Access, Contacts, Contract, Handover | `systems/`, `documents/` | Request, Incident, Billing |
| **An association or small office** | Home, Who does what, Access, Suppliers, Calendar | `documents/` | To do, Incident |

- A template is an ordinary folder in the program: pages, files, and one short text for the name, the description and the ticket types. French, English and Russian.
- The project is filled once, at its creation. No link is kept, so nothing changes under people's feet later.
- Ticket types replace Fossil's own ("Code Defect", "Build Problem", "Subsystem"), which mean nothing to someone whose printer has stopped.
- The same for a project created on the server, from the request page.
- Our own templates must pass our own secret check: a test makes sure of it.

### 2. Add an item to a project (medium)

A button **Add…** (server, service, access, supplier, procedure, person) asks for the few lines and writes the file or page, in the app, on Android and in the console. A project can have its own forms: files in `.configmagic/templates/`, which travel with it. A project started from a template already has some.

### 3. Lists, dates and gaps (larger, and the real reward)

From the regular lines of those files, the server makes, for each project and for all the projects a person can read:

- **what is there**: servers, services, suppliers, with who is responsible;
- **what is coming**: certificates, domains and contracts to renew, in order of date;
- **what is missing**: no one responsible, nowhere said where the credentials are, not checked for a year.

No database: the files remain the truth, and the lists are made again from them. They only read `- Name: value` lines, in the three languages, so a page written by hand works too.

## What we would not do

- No required fields that block saving. People then write anything to get past. Missing lines are shown, gently, in the list.
- No general designer of forms. Copying a text file is enough.
- No templates taken from the internet. A project's text can hold links and code, so templates come from ConfigMagic or from the team's own projects.

## To decide

1. Are the three templates the right ones? The best would be taken from a project that is already kept well.
2. The names of the lines: fixed in three languages, or each project its own?
3. Wiki or files for servers and services? We suggest files: they are compared, checked and moved together with the configuration. On a phone they can only be read today.
