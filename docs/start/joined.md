# I just joined

**English** · [Français](../fr/start/joined.md)

You do not need to install anything to read and improve a project. You need only a browser and the project's address, which the person who runs it gives you (for example `https://sviatlana.configmagic.com/`).

![Four steps with a browser: sign in, read, edit the wiki, raise a ticket](../img/diagram-join.svg)

## 1. Sign in

Open the address. You are sent to the team's sign-in page (single sign-on). Sign in with your usual account. The first time, an account is created for you on the project automatically, so there is no separate password to choose.

If you are told you have no access, ask the person who runs the server to add you to the allowed people.

## 2. Read

The project's home page links to its **wiki** (notes, how things are put together) and **timeline** (what changed, and who changed it).

## 3. Edit the wiki

1. Open a wiki page and choose **Edit**.
2. Change the text. Short, plain sentences are best.
3. Add a short *edit comment* saying why you changed it, and **Save**.

Every version is kept, so a mistake can always be undone by an administrator or by restoring the earlier version.

## 4. Raise a ticket

Use **Tickets → New ticket** for something to be fixed or decided ("renew the certificate for…", "who owns this server?"). Give it a clear title and say what you expect.

## What to put in, and what to leave out

- Put in: what exists, where it runs, who owns it, how to reach the right person, **where** a password is kept ("in the team vault, folder *Production*").
- Never put in: a password, a key, a token, a recovery code. If you see one in a page, tell an administrator so it can be removed **and changed**.

See [What to write](writing.md) for a suggested layout.

## If something does not work

| What you see | What to do |
|---|---|
| No access, or a sign-in loop | Ask the person who runs the server. |
| You can read but not edit | Your account may not have edit rights yet. Ask the project owner. |
| You want the actual files, not just the wiki | See [Work with files: the app](app.md). |

## Scenarios

**"Where is the password for this server kept?"** Open the project's wiki and search for the server's name. A good page says *where* the secret lives ("vault: kv/prod/db") and *how to get to it*, never the secret itself. If the page does not say, that is a gap worth filling: edit it once you know, so the next person does not have to ask.

**"I spotted something wrong in the wiki."** Open the page, **Edit**, fix it, write in the comment *why* ("the host moved to the new rack"), **Save**. You do not need anyone's permission to improve a page, and every earlier version is kept.

**"I made a mistake."** Open the page's **History**, find the version before your change, copy its text back into the editor and save with the comment "undo my last change". Nothing is lost either way. If a whole set of changes went wrong, ask an administrator.

**"Something needs deciding or fixing, and it is not a quick edit."** Raise a ticket: a clear title ("renew the certificate for the intranet"), what you expect, who is concerned. Tickets keep the conversation and the outcome together, so the answer is still findable in a year.

**"I was told I have no access."** You are signed in but not on the project's allowed list. Ask the person who runs the server; an administrator adds your e-mail and you can try again straight away ([how that works](../admin/site.md#scenarios)).

**"I only have my phone."** Everything on this page works in a phone browser, and there is a [phone app](phone.md).

**Fossil's own "not authorized" page.** In the browser, Fossil shows its own page, and it shows only the name you are signed in with (in the page's header). Send that name, with the project's address, to the person who runs the server. The app and the command line explain this in more detail when you clone or sync.
