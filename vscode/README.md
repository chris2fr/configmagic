# Configmagic for VS Code

[Configmagic](https://www.configmagic.com/) projects in VS Code's Source Control view: see what changed, compare, commit and synchronise. A commit that looks like it holds a password or key is refused: write down where the secret is kept, not the secret.

## What you need

The `configmagic` program ([download](https://www.configmagic.com/en/download/)), in your `PATH`, or its location in the setting **configmagic.path**.

## What it does

- **Source Control:** changed, added, deleted and not yet tracked files of each open checkout; click one to compare it with the last committed version.
- **Commit:** write a message and press Ctrl+Enter. It commits **everything** shown, including new and deleted files: Configmagic has no staging area.
- **Synchronise**, or only **Push** or **Pull**, turn **auto-sync** on each commit on or off and check it (from v0.3.1), update, switch or create a branch, discard the changes of a file, set the server address.
- With the **Fossil** extension also installed, a project is listed twice in Source Control. Configmagic says so once and offers to leave the list to Fossil; the setting `configmagic.sourceControl` changes it later.
- **Clone** a project from a server, or create a **new** one.
- **Open the Configmagic interface** in a tab of VS Code (from v0.3.1), or in your browser, where Fossil's own pages (history, wiki, tickets) open too.

To sign in to a server that asks for it, use the Configmagic app or `configmagic login` first.

In English, French and Russian, following VS Code's language.
