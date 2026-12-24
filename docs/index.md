# ConfigMagic.com

<img src="img/logo.svg" alt="The ConfigMagic cat, in a tall striped hat, holding a glowing staff" width="240" style="float:right;margin:0 0 1rem 1rem">

[ConfigMagic.com](https://www.configmagic.com/) is a ubiquitous web notebook based on Fossil-SCM, an industrial self-replicating computer-project-oriented management system. 

<div class="cm-get" markdown="0">
<a class="cm-dl" href="https://hub.configmagic.com/"><strong>Open the Hub: your projects online</strong><span>hub.configmagic.com: read, write and manage them in a browser</span></a>
<a class="cm-dl" href="download/"><strong>⬇ Download and install</strong><span>Linux, macOS, Windows and your phone</span></a>
</div>

**Install on Linux**, in one line:

```bash
wget -qO- https://www.configmagic.com/install.sh | sh
```

[Other systems and details](download.md)

**Industrial**: Configmagic is based on Fossil-SCM. Fossil-SCM uses SQLite and is developed for SQLite product development. SQLite is used by Airbus on the airplanes and basically everywhere on the web. The design choices are such that the notebooks are robust and accessible with basic fossil-scm. This gives some guarantee. You can always open a Configmagic notebook with basic Fossil. 

**Practical**: Configmagic uses everything Fossil-SCM: tickets, wiki, forum, chat, unversioned files, and source-code management with tags and branches. Unlike Git that only replicates the source code, Fossil synchronizes all project artifacts as a base feature of the software. This means that if you have your notebook Fossil file, you have everything locally in that file.

**Ubiquitous**: Configmagic uses the internal Fossil-SCM synchronisation mechanism. A Configmagic Fossil-SCM (.fossil) file can be on the server (for remote access from anywhere though the web) AND on your local computer for you to have and cherish. The .fossil file used by Configmagic has all you need and can be opened with the base Fossil-SCM application.

**Open-Source Free and Libre Software**: Fossil-SCM comes from SQLite and its own industrial project management in full free-and-libre open-source. There is no paid version. It is used by top actors who respect the open-source free-and-libre philosophy. You get the reassurance of being future-proof and not linked to any one vendor. Fossil-SCM will always be there even if Configmagic should not be continued.

## Architecture of Configmagic Fossil-SCM

At a most basic level, you could just download Fossil-SCM and you have everything you need. 

```bash
fossil ui -R /path/to/my_fossil_file.fossil
```

ConfigMagic is actually a more robust infrastructure for convenience of manipulating that Fossil-SCM file with the following components.

1. configmagic (or configmagic.exe): a command-line program that wraps fossil (from fossil-scm.org)
2. configmagic-server (or .exe, but probably a better name would be configmagic-hub): a server for multiple .fossil files in a folder served through a web interface with single sign-on and other features. It contains the following applications : fossil (hub or portal may be a better name) for listing all the fossil repositories (notebooks) available to the user ; admin for per-project or configmagic-wide configuration ; access to ask for or allow access to projects or even create a new project ; console for editing text files (but better in ConfigMagic, I think)
3. ConfigMagic or ConfigMagic.exe : A GUI application for Linux, Windows (alpha), and (in the future) Mac allowing users to interact with the .fossil projects.
4. ConfigMagic mobile application for Android (beta) and (in the future) iOS: Mostly distant only read-write access from a smartphone through-the-web
5. Configmagic plugins for VS-Code, Firefox and Chrome: These plugins are in beta

Both the Configmagic client application and the Configmagic Hub can be run independently without needing the other. They work together well though, and guarantee perfect duplication.

## Services provided by ConfigMagic

ConfigMagic runs a configmagic-server here:

- hub.configmagic.com
- hub.configmagic.com/admin/permissions
- hub.configmagic.com/admin
- hub.configmagic.com/console

You can run your own Configmagic Hub with the open-source software. By default, the ConfigMagic software we package points to our Configmagic Hub, but users can change that in their application parameters. 

## Uses for Configmagic Fossil-SCM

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
| Only a browser | The project's own pages on [hub.configmagic.com](https://hub.configmagic.com/), or [the public projects](https://hub.configmagic.com/public/), without signing in |
| A computer | The [desktop app](start/app.md), the [command line](cli.md), or the [VS Code extension](start/vscode.md) |
| A phone | The [Android app](start/phone.md): wiki, tickets, forum, chat, files to read, and administration |
| People to manage | The [administration site](admin/site.md) |

Get the program for Linux, macOS or Windows, and the app for your phone: see [Download and installation](download.md).

## Hosted Configurations

The sites that make up ConfigMagic (this site, the administration site, the Fossil server for a folder of repositories and the others) are described in [The ConfigMagic sites](sites.md).

These are configurations managed in some way.

- In the Fossil folder: <https://hub.configmagic.com>
    - LesGrandsVoisins: <https://hub.configmagic.com/lesgrandsvoisins>
    - Essai: <https://hub.configmagic.com/essai>
    - **To create yours**: <https://hub.configmagic.com/access/new>
- TerrAfrik: <https://terrafrik.configmagic.com>
