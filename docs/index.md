# ConfigMagic.com

<img src="img/logo.svg" alt="The ConfigMagic cat, in a tall striped hat, holding a glowing staff" width="240" style="float:right;margin:0 0 1rem 1rem">

[ConfigMagic.com](https://www.configmagic.com/) is a web notebook for your computers and projects, built on [Fossil-SCM](https://fossil-scm.org): wiki, tickets, forum, chat, files and their whole history, in one file per project.

<div class="cm-get" markdown="0">
<a class="cm-dl" href="https://hub.configmagic.com/"><strong>Open the Hub: your projects online</strong><span>hub.configmagic.com: read, write and manage them in a browser</span></a>
<a class="cm-dl" href="download/"><strong>⬇ Download and install</strong><span>Linux, macOS, Windows and your phone</span></a>
</div>

**Install on Linux**, in one line:

```bash
wget -qO- https://www.configmagic.com/install.sh | sh
```

[Other systems and details](download.md) · **New here?** [Start here](start/index.md)

## Why

Now where did I put that? What was that password again? Did I do that? ConfigMagic helps answer: write down how your systems are set up, and where the passwords are (never the passwords themselves), one project at a time.

- **Yours:** a project is one `.fossil` file, on the server and on your computer, kept in step. Plain Fossil opens it, with or without ConfigMagic.
- **Robust:** Fossil stores it in SQLite and is what SQLite itself is developed with.
- **Free:** free and open-source software, with no paid version ([source](https://github.com/chris2fr/configmagic/)).

## Ways to use it

| You have… | Use |
|---|---|
| Only a browser | [The Hub](https://hub.configmagic.com/), or [the public projects](https://hub.configmagic.com/public/) without signing in |
| A computer | The [desktop app](start/app.md), the [command line](cli.md), or the [VS Code extension](start/vscode.md) |
| A phone | The [Android app](start/phone.md) |
| People to manage | The [administration pages](admin/site.md) |
| Your own server | [ConfigMagic Hub](start/hosting.md) |

## Projects on our Hub

- [LesGrandsVoisins](https://hub.configmagic.com/lesgrandsvoisins) and [Essai](https://hub.configmagic.com/essai)
- [TerrAfrik](https://terrafrik.configmagic.com)
- [Ask for your own](https://hub.configmagic.com/admin/permissions/new)

## Who is who

<table><tr>
<td style="text-align:center"><img src="img/cat.svg" alt="The cat" width="80"><br><b>The cat</b><br>is a guide with a different job in each picture. Here it keeps the project and its whole history.</td>
<td style="text-align:center"><img src="img/dog.svg" alt="The dog" width="80"><br><b>The dog</b><br>is you, the user, and ConfigMagic too: the program and the site that keep everything in order, working with a computer mouse.</td>
<td style="text-align:center"><img src="img/ladybug.svg" alt="The ladybug" width="80"><br><b>The ladybug</b><br>is a change, like a bug fix: a new version of something.</td>
</tr></table>

![The user (dog, with ConfigMagic) works on a change (ladybug), kept in a Fossil project that others can read](img/diagram-overview.svg)
