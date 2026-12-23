# ConfigMagic.com

<img src="img/logo.svg" alt="The ConfigMagic cat, in a tall striped hat, holding a glowing staff" width="240" style="float:right;margin:0 0 1rem 1rem">

[ConfigMagic.com](https://www.configmagic.com/) is a website for configuration management of all kinds!

Now where did I put that? What was that password again? Did I do that? ConfigMagic tries to answer these questions we ask ourselves, our providers, our coworkers and more. Ambitions of this website are to :

1. Document the architecture of deployed computer software and systems
2. Document where the passwords are and how to get to them (without storing the passwords or credentials themselves)
3. Isolate configuration information specific to each project

I personally am not exactly sure how to do this, but my feeling is that as long as we put everything in one place, with one general approach shared by at least three people, we have something really powerful. 

## Who is who

<table><tr>
<td style="text-align:center"><img src="img/cat.svg" alt="The cat" width="80"><br><b>The cat</b><br>is a guide with a different job in each picture. Here it keeps the project and its whole history.</td>
<td style="text-align:center"><img src="img/dog.svg" alt="The dog" width="80"><br><b>The dog</b><br>is you, the user, and ConfigMagic too: the program and the site that keep everything in order, working with a computer mouse.</td>
<td style="text-align:center"><img src="img/ladybug.svg" alt="The ladybug" width="80"><br><b>The ladybug</b><br>is a change, like a bug fix: a new version of something.</td>
</tr></table>

The dog, with ConfigMagic, keeps a change, and it is kept for everyone, with its history.

![The user (dog, with ConfigMagic) works on a change (ladybug), kept in a Fossil project that others can read](img/diagram-overview.svg)

## Current Approach

ConfigMagic manages configuration with [Fossil SCM](https://fossil-scm.org). Each *project* gets its own self-contained Fossil repository, and the `configmagic` program wraps the everyday workflow, from the command line, a browser interface or a desktop app. See [Why Fossil](fossil.md), the [CLI guide](cli.md) and [Building and releasing](build.md).

On the server, the companion program `configmagic-server` runs the administration site, makes the Fossil accounts from the allowed lists, takes access requests and can sign people in itself: see [configmagic-server](admin/server.md).

The ConfigMagic repository (site, docs and tool) is here:  
[https://github.com/chris2fr/configmagic/](https://github.com/chris2fr/configmagic/)

The site is built with MkDocs.

A **project** (Fossil's own word) is a store of configuration with its history, like a database but for configs: one Fossil repository and one working folder, for one system, server or client. The program, the interface and the commands all work on projects.

**New here?** Start with [Start here](start/index.md): a short guide for each kind of user.

## Ways to use it

| You have… | Use |
|---|---|
| Only a browser | The project's own pages on [fossil.configmagic.com](https://fossil.configmagic.com/), or [the public projects](https://public.configmagic.com/), without signing in |
| A computer | The [desktop app](start/app.md), the [command line](cli.md), or the [VS Code extension](start/vscode.md) |
| A phone | The [Android app](start/phone.md): wiki, tickets, forum, chat, files to read, and administration |
| People to manage | The [administration site](admin/site.md) |

## Download

Get the program for Linux, macOS or Windows, and the app for your phone: see [Download and installation](download.md).

## Hosted Configurations

The sites that make up ConfigMagic (this site, the administration site, the Fossil server for a folder of repositories and the others) are described in [The ConfigMagic sites](sites.md).

These are configurations managed in some way.

- In the Fossil folder: <https://fossil.configmagic.com>
    - LesGrandsVoisins: <https://fossil.configmagic.com/lesgrandsvoisins>
    - Essai: <https://fossil.configmagic.com/essai>
    - **To create yours**: <https://acces.configmagic.com/nouveau>
- TerrAfrik: <https://terrafrik.configmagic.com>
