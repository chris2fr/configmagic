# Glossary

The words ConfigMagic uses for a project.

| Term | Also written | What it is |
|---|---|---|
| **Project ID** | `project-id` | The short name people read and type, 3 to 32 characters (lowercase letters, numbers, `-` `_` `.`). It is part of the project’s addresses, such as `/f/<project-id>`, so it is chosen once. |
| **Project Hash** | Fossil’s *project code* | The identifier Fossil-SCM gives the repository. Copies with the same hash are the same project. Technical: rarely or never shown. |
| **Project Name** | Fossil’s `project-name` | The long, human title of the project. Kept in Fossil, and shown by the Hub. |
| **Project Description** | Fossil’s `project-description` | What the project is about. Kept in Fossil, and shown by the Hub. Required when a project is asked for. |

## Who administers what

| Name | What it covers | Where |
|---|---|---|
| **Fossil Setup** | The repository’s own users, rights and configuration | Fossil’s pages under `/f/<project-id>/setup/` |
| **Project Admin** | One project’s accounts, access lists and visibility | `/app/<project-id>/admin/` |
| **Hub Admin** | ConfigMagic as a whole: who the administrators are, new projects | `/hub-admin/` |

Today a person is a Project Admin of a project when they have Fossil’s Admin or Setup right in it, or are a Hub Admin. The machine the Hub runs on and the single sign-on accounts are looked after outside ConfigMagic.

Project Admin has a view for each part, `users/`, `access/`, `downloads/` and `general/` after its address; Hub Admin has `requests/`, `access/` and `settings/`.
