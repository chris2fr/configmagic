# Logos and visual language

What each drawing in Configmagic means, and how they combine.

## The logo: the cat

![The Configmagic cat in its striped hat, with its staff](img/logo.svg){ width="140" } ![The cat’s head](img/icon.svg){ width="72" }

The cat is Configmagic: the guide, in a tall striped hat, on a silver card with a pale-green line. The **full logo** (cat and staff) is for the website, the README and the About window; the **head** is the app icon, the browser extension, the VS Code extension and the browser tab. At 16 pixels the head has no card.

The originals are in `branding/`; `scripts/make-logo.py` writes the copies (see `branding/README.md`).

## The four animals

| | Animal | Its subject |
|---|---|---|
| ![Ladybug](img/ladybug.svg){ width="56" } | Ladybug | getting started; in the pictures, a change to be found |
| ![Cat](img/cat.svg){ width="56" } | Cat | a project |
| ![Mouse](img/mouse.svg){ width="56" } | Mouse | asking: for access, for a project |
| ![Dog](img/dog.svg){ width="56" } | Dog | administration; in the pictures, you at work |

Each view shows its animal, and each animal opens a short help page (**F1** or **?**).

## Project marks: where a project is

A project’s mark is read in layers: its **shape** says where it is, its **colour** and its **letter or logo** say which project it is, and the **sign beside it** says who may read it.

| Mark | Where the project is |
|---|---|
| ![A folder: only on this computer](img/mark-here.svg){ width="44" } | A folder: only on this computer |
| ![A cylinder: only on the Hub](img/mark-hub.svg){ width="44" } | A cylinder: only on the Hub |
| ![A folder standing in a cylinder: on both, synchronised](img/mark-synchronised.svg){ width="44" } | A folder standing in a cylinder: on both, synchronised |

The colour is the one the project chose; else its name gives one, the same everywhere. A project’s own logo takes the place of the letter. Outlines are dark on a light theme and light on a dark one; the top of the cylinder is a shade lighter, except behind the folder’s tab.

## Who may read it

One sign and one colour each. In the lists the sign is filled; beside an open project’s name it is drawn in lines.

| Sign | Meaning |
|---|---|
| ![Local (grey, white screen): only on this computer, no server](img/sign-local.svg){ width="28" } | Local (grey, white screen): only on this computer, no server |
| ![Public (green globe): anyone may read](img/sign-public.svg){ width="28" } | Public (green globe): anyone may read |
| ![Protected (yellow group): anyone signed in](img/sign-protected.svg){ width="28" } | Protected (yellow group): anyone signed in |
| ![Private (red lock): only the people on its list](img/sign-private.svg){ width="28" } | Private (red lock): only the people on its list |

## Places on the Welcome tab

The same shapes and colours: a folder for this computer, a cylinder for the Hub, green, yellow and red for public, protected and private.

| | Place |
|---|---|
| ![My projects: a striped cylinder, all four](img/place-mine.svg){ width="28" } | My projects: a striped cylinder, all four |
| ![Local: a white folder](img/place-local.svg){ width="28" } | Local: a white folder |
| ![Public: a green cylinder](img/place-public.svg){ width="28" } | Public: a green cylinder |
| ![Protected: a yellow cylinder](img/place-protected.svg){ width="28" } | Protected: a yellow cylinder |
| ![Private: a red cylinder](img/place-private.svg){ width="28" } | Private: a red cylinder |

## How a copy follows the Hub

| Sign | Meaning |
|---|---|
| ![Synchronises at an interval](img/sync-every.svg){ width="28" } | Synchronises at an interval |
| ![Synchronises at each commit (arrows with a dot)](img/sync-commit.svg){ width="28" } | Synchronises at each commit (arrows with a dot) |
| ![Auto-sync off](img/sync-off.svg){ width="28" } | Auto-sync off |
| ![The folder is missing](img/sync-missing.svg){ width="28" } | The folder is missing |
| ![Only on this computer](img/sign-local.svg){ width="28" } | Only on this computer |

## Toolbar

| | Button |
|---|---|
| ![New project](img/tool-new.svg){ width="24" } | New project |
| ![Open folder](img/tool-open.svg){ width="24" } | Open folder |
| ![Clone](img/tool-clone.svg){ width="24" } | Clone |
| ![Import file](img/tool-import.svg){ width="24" } | Import file |
| ![Sync](img/tool-sync.svg){ width="24" } | Sync |
| ![Commit](img/tool-commit.svg){ width="24" } | Commit |
| ![Chat](img/tool-chat.svg){ width="24" } | Chat |
| ![Fossil UI](img/tool-fossil.svg){ width="24" } | Fossil UI |
| ![Move to another window](img/tool-window.svg){ width="24" } | Move to another window |

## Other signs

- The **small fish skeleton** on a **Fossil UI** button is Fossil’s own logo: it marks the way out of Configmagic to Fossil’s pages.
- The **green line** under the menu bar is on every Configmagic site.
- On the phone, projects come from the Hub, so they carry the cylinder mark.

## Rules

- One meaning for each shape and each colour: a new drawing does not reuse green, yellow or red for something else.
- A sign is never the only way of saying something: each has a tooltip and a name for screen readers.
- The same mark for the same project everywhere: tabs, lists, the project’s title.
