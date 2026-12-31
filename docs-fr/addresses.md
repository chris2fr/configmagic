# Les adresses

Chaque adresse du Hub dit d’abord **où** (le Hub lui-même, ou un projet), puis **ce qu’on y fait**.

```text
/                         → /hub/
/www/                     le site web : présente Configmagic
/hub/                     l’accueil du Hub
/hub/app/                 la liste des projets, la seule
/hub/app/public/          … protected/  private/
/hub/app/new/             demander un nouveau projet
/hub/app/access/          demander l’accès à un projet
/hub/app/requests/        ce que vous avez demandé, et où cela en est
/hub/admin/               administrer le Hub
/hub/{wiki,tickets,forum,chat,uv,files,history,branches,tags}
/hub/fossil/…             les pages de Fossil du projet du Hub
/hub/console/…            modifier les fichiers sur la copie du serveur
/app/<id>/                travailler dans un projet
/app/<id>/{wiki,tickets,forum,chat,uv,files,history,branches,tags}
/app/<id>/admin/          administrer ce projet
/app/<id>/console/…       modifier les fichiers sur la copie du serveur
/f/<id>/…                 les pages de Fossil ; aussi l’adresse à cloner et synchroniser
/api/…                    JSON, pour les programmes
/auth/…                   connexion
/admin/                   raccourci : vos projets, ou /hub/admin/
/static/  /.well-known/  /logout  /llms.txt
```

Sous `/f/` et `/hub/fossil/`, les noms de pages sont ceux de Fossil (`wiki`, `timeline`, `brlist`, `uvlist`, `setup`…).

## Ce qui mène à quoi

| Page | Son seul rôle | Elle mène à |
|---|---|---|
| `/www/` | présenter | `/hub/app/` |
| `/hub/` | l’entrée | `/hub/app/`, et par son menu les pages du Hub |
| `/hub/app/` | lister les projets | chaque projet, son administration et sa console, et les deux demandes |
| `/app/<id>/` | travailler dans un projet | ses vues, `/f/<id>/` |
| `/app/<id>/admin/` | administrer un projet | le projet |
| `/hub/admin/` | administrer le Hub | l’administration de chaque projet |

Depuis `/hub/`, la liste est à un clic ; un projet, son administration et les deux demandes sont à deux.

## Les fichiers qui ne se synchronisent pas comme le reste

| | Vient avec un clone et une synchronisation ? |
|---|---|
| Fichiers versionnés, wiki, tickets, forum | Oui |
| Fichiers joints à un ticket ou à une page wiki | Oui : ils font partie de l’historique. En retirer un le masque ; son contenu reste dans le dépôt |
| Fichiers non versionnés (`uv`) | **Non.** Ils ne s’échangent que sur demande (**Envoyer** ou **Récupérer** pour chaque fichier dans la vue Fichiers non versionnés, ou `fossil sync --unversioned`). Les envoyer demande le droit `y` de Fossil, et pour chaque nom le côté le plus récent l’emporte, suppression comprise. Seul le dernier contenu est gardé |

## Les anciennes adresses

Elles répondent toujours, et seront retirées à la version 0.7 ou 1.0, la première des deux : `/public/`, `/console/`, `/app/`, `/permissions`, `/access`, `/admin/permissions`, `/admin/api/`, `/api/site`, `/hub-admin/`, `/wiki`, `/tickets`, `/forum`, `/chat`, `/install`.
