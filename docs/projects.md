# Local, Public, Protected, Private

A ConfigMagic project is one Fossil repository file. Two questions say what kind it is: **where is it**, and, when it is on a Hub, **who may see it**.

## Where it is: Local, on the Hub, or both

- **Local:** a copy on your computer. It needs no account and no server, and nobody else sees it.
- **On the Hub:** a project at `hub.configmagic.com` (or your own server). It is always **Public**, **Protected** or **Private**.
- **Both:** your Local copy is linked to a Hub project, and the two exchange changes:
    - **loosely**, when you press **Sync** (auto-sync off), or
    - **tightly**, on each commit and at an interval (auto-sync on).

A Local project can be linked to the Hub later (**Link with Hub**), and a Hub project can be copied to your computer (**Clone**). The phone app keeps no copy: it shows Hub projects only.

## Who may see a Hub project

| | Public | Protected | Private |
|---|---|---|---|
| Who knows it exists | anyone | anyone | only its people |
| Read files, wiki, tickets, forum | anyone | its people | its people |
| Open tickets, comment, post in the forum | anyone signed in | its people | its people |
| Write wiki pages, change files | its people | its people | its people |

*Its people* are the addresses and domains on the project’s list; what each may do is decided by their rights in the project. **Private** is the default. **Protected** is for a group whose work may be known about but not read: it was called *Group* for a short time.

These are the rules from v0.4.4. How to set them, and the details: [the administration site](admin/site.md#private-protected-or-public).
