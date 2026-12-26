# Start here

ConfigMagic is a notebook you share about your systems: what is deployed, where it lives, who owns it, and **where the passwords are kept and how to get to them** (never the passwords themselves). Each system, server or client is a **project**: one file with its whole history, on a shared server so everyone sees the same thing, and yours to copy and keep.

Pick the path that matches what you do:

| I am… | I want to… | Go to |
|---|---|---|
| A colleague who needs to **read and edit notes** | Open the project in a browser, edit the wiki, add a ticket. No installation. | [I just joined](joined.md) |
| Someone who **works with the files** (configs, documents) | Install the app, copy a project to my computer, change files, share my changes. | [Work with files: the app](app.md) |
| Someone who works in **Visual Studio Code** | See changes, commit and sync without leaving the editor. | [VS Code](vscode.md) |
| Someone with **only a phone** | Read, edit the wiki, write tickets. | [On your phone](phone.md) |
| A **technical team member or admin** | Use the command line, branches, merges, single sign-on, recover from mistakes. | [Command line and sign-in](admin.md) |
| The person who **runs the server** | Put a project online, give people access, set up sign-in. | [Hosting a project](hosting.md) |
| The person who **starts a project** | Decide what goes in it and what never does. | [What to write](writing.md) |

Not sure which part to use? See [What each part can do](../features.md).

## The picture in one minute

1. A project lives on a **server** (for example `https://hub.configmagic.com/f/sviatlana`). People sign in once with the team's single sign-on.
2. In a **browser** you can read it and edit its **wiki** and **tickets**. That is all most people need.
3. If you also want the **files** (configuration, scripts, documents), the ConfigMagic **app** copies the project to your computer. You change files, **Commit** (save a version with a message), then **Sync** (exchange changes with the server).
4. History is never lost: every version is kept, and you can go back to any of them.
5. ConfigMagic **refuses to save anything that looks like a password or key**. Write *where* the secret is kept ("vault: kv/prod/db"), not the secret.

## Who is who

<table><tr>
<td style="text-align:center"><img src="../img/cat.svg" alt="The cat" width="80"><br><b>The cat</b><br>is a guide with a different job in each picture. Here it keeps the project and its whole history.</td>
<td style="text-align:center"><img src="../img/dog.svg" alt="The dog" width="80"><br><b>The dog</b><br>is you, the user, and ConfigMagic too: the program and the site that keep everything in order, working with a computer mouse.</td>
<td style="text-align:center"><img src="../img/ladybug.svg" alt="The ladybug" width="80"><br><b>The ladybug</b><br>is a change, like a bug fix: a new version of something.</td>
</tr></table>

The dog, with ConfigMagic, keeps a change, and it is kept for everyone, with its history.

![The user (dog, with ConfigMagic) works on a change (ladybug), kept in a Fossil project that others can read](../img/diagram-overview.svg)

## Words you will meet

| Word | Meaning |
|---|---|
| **Project** | One system, server or client: its files, wiki, tickets and history. |
| **Commit** | Save a version of your changes, with a short message saying why. |
| **Sync** | Send your commits to the server and receive other people's. |
| **Branch** | A separate line of work, for trying something without disturbing the main one. |
| **Fossil** | The program underneath. ConfigMagic wraps it; you rarely need to know it. |
