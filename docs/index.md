# ConfigMagic.com

<img src="img/logo.svg" alt="A dog resting a paw on a computer mouse" width="240" style="float:right;margin:0 0 1rem 1rem">

**English** · [Français](fr/index.md)

[ConfigMagic.com](https://www.configmagic.com/) is a website for configuration management of all kinds!

Now where did I put that? What was that password again? Did I do that? ConfigMagic tries to answer these questions we ask ourselves, our providers, our coworkers and more. Ambitions of this website are to :

1. Document the architecture of deployed computer software and systems
2. Document where the passwords are and how to get to them (without storing the passwords or credentials themselves)
3. Isolate configuration information specific to each project

I personally am not exactly sure how to o this, but my feeling is that as long as we put everything in one place, with one general approach shared by at least three people, we have something really powerful. 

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

The ConfigMagic repository (site, docs and tool) is here:  
[https://github.com/chris2fr/configmagic/](https://github.com/chris2fr/configmagic/)

The site is built with MkDocs and deployed to an roses.gv.je server.

A **project** (Fossil's own word) is a store of configuration with its history, like a database but for configs: one Fossil repository and one working folder, for one system, server or client. The program, the interface and the commands all work on projects.

**New here?** Start with [Start here](start/index.md): a short guide for each kind of user.

## Download

Get the program for Linux, macOS or Windows from the [releases page](https://github.com/chris2fr/configmagic/releases): the command line tool (which also contains the browser interface) and the desktop apps.

## What you need

**Nothing to install.** The downloads for Linux (amd64), macOS (Intel and Apple silicon) and Windows (amd64 and arm64; the arm64 build is untested on real hardware), command line and desktop apps, include [Fossil](https://fossil-scm.org) 2.28 and unpack it the first time you run them. You do not need to know Fossil: ConfigMagic drives it for you.

**Only if** you use a Linux arm64 build, or build ConfigMagic from source, Fossil must be installed (the program tells you the command for your system if it is missing):

| System | Command |
|---|---|
| Debian, Ubuntu | `sudo apt install fossil` |
| Fedora, RHEL | `sudo dnf install fossil` |
| Arch | `sudo pacman -S fossil` |
| macOS | `brew install fossil` |
| Windows | `scoop install fossil` or `choco install fossil` |
| Other | [ready-made downloads](https://fossil-scm.org/home/uv/download.html) |

To use your own Fossil instead of the bundled one, set `CONFIGMAGIC_FOSSIL=/path/to/fossil` or choose it in Settings. A server that hosts projects runs Fossil as its web server and needs it installed there; see [Hosting a project](start/hosting.md).

## Hosted Configurations

These are configurations managed in some way.

### TerrAfrik

<https://terrafrik.configmagic.com>
