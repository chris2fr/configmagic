# Addresses

Every address on the Hub says **where** first (the Hub itself, or one project), then **what** you do there.

```text
/                         → /hub/
/www/                     the website: presents Configmagic
/hub/                     the Hub’s home
/hub/p/                 the list of projects, the only one
/hub/p/public/          … protected/  private/
/hub/p/new/             ask for a new project
/hub/p/access/          ask for access to one
/hub/p/requests/        what you have asked for, and where it stands
/hub/admin/               run the Hub
/hub/{wiki,tickets,forum,chat,uv,files,history,branches,tags}
/hub/fossil/…             Fossil’s own pages for the Hub’s project
/hub/console/…            change files on the server’s copy
/p/<id>/                work in a project
/p/<id>/{wiki,tickets,forum,chat,uv,files,history,branches,tags}
/p/<id>/admin/          run that project
/p/<id>/console/…     (beta) change files on the server’s copy
/f/<id>/…                 Fossil’s own pages; also the address to clone and sync
/api/…                    JSON, for programs
/auth/…                   signing in
/admin/                   shorthand: your projects, or /hub/admin/
/static/  /.well-known/  /logout  /llms.txt
```

Under `/f/` and `/hub/fossil/` the page names are Fossil’s own (`wiki`, `timeline`, `brlist`, `uvlist`, `setup`…).

## What links to what

| Page | Its one role | It leads to |
|---|---|---|
| `/www/` | presents | `/hub/p/` |
| `/hub/` | the way in | `/hub/p/`, and by its menu the Hub’s own pages |
| `/hub/p/` | lists projects | each project, its administration and console, and the two requests |
| `/p/<id>/` | work in a project | its views, `/f/<id>/` |
| `/p/<id>/admin/` | run a project | the project |
| `/hub/admin/` | run the Hub | the administration of each project |

From `/hub/`, the list is one click away; a project, its administration and the two requests are two.

## Files that do not synchronize like the rest

| | Comes with a clone and a sync? |
|---|---|
| Versioned files, wiki, tickets, forum | Yes |
| Files attached to a ticket or a wiki page | Yes: they are part of the history. Removing one hides it; its content stays in the repository |
| Unversioned files (`uv`) | **No.** They are exchanged only when asked (**Send** or **Get** on each file in the Unversioned files view, or `fossil sync --unversioned`). Sending them needs Fossil’s right `y`, and for each name the newer side wins, a deletion included. Only the latest content is kept |

## Earlier addresses

They still answer, and will be removed at version 0.7 or 1.0, whichever comes first: `/public/`, `/console/`, `/app/`, `/hub/app/`, `/permissions`, `/access`, `/admin/permissions`, `/admin/api/`, `/api/site`, `/hub-admin/`, `/wiki`, `/tickets`, `/forum`, `/chat`, `/install`.
