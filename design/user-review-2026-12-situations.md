# ConfigMagic in eight situations (December 2026)

The [first report](user-review-2026-12.md) went screen by screen, person by person. This one follows a whole situation from its beginning to its end, because most of what goes wrong is *between* two screens. Test machine, test projects, code of 22 December 2026.

"Fixed" means done the same day, to be released with v0.2.6.

## 1. Zoé takes over a colleague's work and asks for access

She opens the project and is refused, asks for access, the administrator accepts, she comes back… and gets **Fossil's sign-in page**, asking for a password she does not have. She was on the list, but her account in the project did not exist yet: it was made by a separate task, some minutes later. **Fixed:** accepting a request makes the account at once.

When a request was refused, the page simply offered "Ask" again, as if nothing had happened. **Fixed:** it says "Request not accepted". She still has to come back to look: no message is sent to her. *Suggested:* an e-mail, by the same means that already tell the administrators.

## 2. Two in the morning, the site is down, only a phone

Somebody wrote the procedure. Which project, which page? One types a word in the search, and the answer is **"Search is disabled"**. Fossil leaves its search off in every new repository, so this was true of every project made so far. For a tool whose promise is "where did I put that?", this is the most important finding of this round. **Fixed:** on in new projects, and a button **Turn search on** on the administration page for the others.

Still missing: search in the Android app, and one search across all the projects a person may read. *Suggested, large.*

## 3. A freelancer documents a new client

"New project" gives a page of two lines. Nothing says what to write first. The advice exists on the website, but not at the moment one needs it. **Partly fixed:** [pages ready to copy](../docs/start/templates.md), in English and French. *Suggested:* templates chosen at creation; see [the proposal](templates.md).

A new ticket asks for a "Subsystem" and whether it is a "Code Defect". The client's printer is neither.

## 4. Marie and Zoé change the same line

Nothing is lost, and a file with conflict marks in it cannot be committed by mistake: good. But the explanation was *"Would fork. 'update' first or use --branch or --allow-fork"*, between two lines about round-trips. **Fixed:** the app, the command line and VS Code now say what happened and what to do next.

*Suggested, medium:* a screen that shows the two versions side by side and lets the person choose. Today they edit a file full of `<<<<<<<`.

## 5. Alex leaves the team

The administrator must open each project, one after the other, find Alex in two lists, and remove them from both. Nothing answers "what can Alex still reach?", nor "which passwords did Alex know?". *Suggested, large, and important for safety:* a page **People** for global administrators: one person, all their projects, their last visit, and **Remove from everything**. The departure list in the ready-to-copy pages helps meanwhile.

## 6. The yearly check

"Who has access to what?" "What was not looked at this year?" Neither has an answer without opening everything. The first would come with the page People, the second with the lists proposed for templates.

## 7. The administrator who administers nothing

Reported last time: an empty form. **Fixed:** the page says so, and where to ask. Fossil's own accounts (`nobody`, `anonymous`…) are now folded away, apart from the people.

## 8. The command line, on a bad day

- `sync` without a server address, `remote`, `revert` and `undo` with nothing to do, `status` with new files, and commands outside a project: each now says in a sentence what is the matter. **Fixed.**
- `help merge` shows the line about merge. **Fixed.**
- Still in English only.

## On the phone: tidying the wiki

One can create and edit a page, but not rename or delete it, so a typing mistake in a title stays for ever. Fossil itself has no "rename": the new page starts a new history, and links to the old name break. *Suggested, medium:* **Rename** and **Delete** in the page's menu.

- *Rename* copies the text to the new name, corrects the links in the other pages of the project after showing which, and leaves "This page is now called…" at the old name if the person wants it. "Moving" is the same thing: a page is in a folder only because its name says `Servers/web1`.
- *Delete* empties the page: it leaves the list, its history stays, and it can be brought back.
- Both for people who may already edit the page, with a question first, and noted in the audit log.

## The big ones, in the order we would do them

| | What | Size | Why now |
|---|---|---|---|
| 1 | **Templates** at creation, with useful ticket types | Small to medium | Every new project profits, and the two below need its regular lines |
| 2 | **People**: one person, all projects, remove from everything | Medium | Safety; grows with each new project |
| 3 | **Search everywhere**: all my projects, and in the Android app | Medium | "Where did I put that?" is the promise |
| 4 | **Rename and delete wiki pages**, in Android first | Medium | Asked for; notes need tidying |
| 5 | **What is coming, what is missing**: renewals, no one responsible | Large | Turns notes into a service that warns |
| 6 | **Side-by-side choice** when two people changed the same lines | Medium | Rare, but frightening |

## Not tried

A real phone, Windows and macOS, the real server, screen readers, and people who are not us. The last matters most: an hour watching one real newcomer would teach more than both reports.
