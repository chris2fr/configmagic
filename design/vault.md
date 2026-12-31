# vault: a KeePass vault as a project module (design, draft, nothing built)

Configmagic says where each secret is kept, never the secret. A project that has nowhere to keep them gets a place: one standard KeePass file, opened by KeePass programs, beside the CMDB and not inside the history.

## The line it moves

"Never the secret itself" stays true of the text: pages, tickets, wiki, versioned files, and the commit check. The vault is the one exception, and only as an encrypted file. A project that does not turn the module on holds no secret, as today.

## The file

- A standard `.kdbx` file (KDBX 4), one per project, named `vault.kdbx`, with the key derivation set to Argon2 in KeePassXC. Anything that reads KeePass files opens it, without Configmagic.
- Kept as a Fossil **unversioned file**: only the latest copy is kept and synchronised, so old encrypted copies, and old passwords, do not pile up in the history. Never committed as a versioned file: the commit refuses a `.kdbx`.
- Unlocked by the KeePass program. Configmagic never asks for, receives or stores the master password or key file.

## Built (desktop)

A checkbox in the project's **Local** settings turns it on (off by default; a project with a vault shows it anyway). Among the unversioned files on this computer: **Add a .kdbx file…**, **Open vault**, and after both sides changed, the server's copy set beside for KeePassXC to merge and **I have merged them**. The guard is in `internal/core/vault.go`. `keepassxc-cli` is not used: it would need the master password, which Configmagic never asks for.

**My vault**, in **My account**: the project `me` (made when chosen), or a `.kdbx` file of one's own that is only remembered. The working copy lies beside the repository files under the project's name (`repos/me.kdbx` beside `repos/me.fossil`), so an `AutoOpen` entry says `{DB_DIR}/work.kdbx` on every computer. Not tried in KeePassXC.

**Android, to read** (level 1): a project's Home shows **Open vault** when it has one, and hands the file to the phone's KeePass app. **My vault** (turned on by **KeePass vaults** in Settings) remembers a `.kdbx` chosen on the phone and opens it. Not tried on a phone.

## Phones (plan)

One file has one key, so the phone cannot have a second password for the same vault. Instead it gets its own way in: the master password is typed once on the phone, stored sealed by the phone's secure hardware, and released by the phone's passcode or fingerprint. Decrypting happens on the phone (Kotpass, MIT, on Android; KDBXKit, BSD, on iPhone, young). This makes Configmagic's phone app read the vault, unlike the desktop. A master password change means enrolling again; a lost phone means changing it.

## Architecture: still to be decided

What is built is a **project vault**: one file, one password, shared by those who may read the project. Beside it, a **personal vault**, one per person with their own password. A vault need not live in a `.fossil` file, though it can:

| Vault | Where |
|---|---|
| Project's | the project's `.fossil`, as built |
| Personal, synchronised | one's own project: `me.fossil` on a computer, `<user-id>.fossil` on the Hub |
| Personal, plain | any `.kdbx` of one's own, which Configmagic only remembers the path of and never sends |

- **The Hub's own vault** would be `hub.fossil`'s, but a vault needs a private project: while the Hub's project is readable without signing in, the guard refuses it. An organisation's vault then lives in a private project of the organisation.
- **`<user-id>.fossil`** is made on demand, private to that person, listed to nobody else. The id is an opaque one, not the e-mail address (a project name has no `@`, and file names get seen). The Hub's operators can reach the encrypted file.
- **Opening the shared ones:** the personal vault holds, in a group `AutoOpen`, one entry per shared vault (its path and password), which KeePassXC opens with it. This needs a working-copy path that is the same on each computer, by project name, not the one built today. Not tried.

Also open: the phone's way in (below), and whether smaller groups get projects of their own.

## Adding a member

The member holds the shared vault's password in their own vault (`AutoOpen` entry). The first time it has to reach them by another route:

- **Today:** told in person, by phone or an encrypted messenger; or a small invitation `.kdbx` with just that entry and a throwaway passphrase, sent one way with the passphrase said another, merged into theirs and deleted. Not tried.
- **Later:** each person publishes a public key and the password is encrypted to it. Configmagic would then handle the password, and keys must be checked by fingerprint.

In the project they need the right to read (`o`) to get the file and Fossil's right `y` to send changes. None of Configmagic's roles give `y`, the administrator's included.

## Reading and writing in Configmagic

**Open here** reads and changes entries in Configmagic's own window (`internal/kdbx`, on [gokeepasslib](https://github.com/tobischo/gokeepasslib), MIT). This replaces "Configmagic never asks for its password" for whoever uses it.

- The master password stays in the program's memory, is never written, and is forgotten on closing the window, on **Lock** and after five minutes.
- A change keeps the earlier entry in its history, deleting moves to the recycle bin, the file as written is read back and compared before it replaces the old one, which is kept as `name~before.kdbx`.
- A project's vault changed this way waits for **Send**, until it is sent.
- No merging, no key files, and moving an entry to another group is not there.
- Tried: files made and rewritten both ways export the same from KeePassXC 2.7.6.

**On Android** the same: **Open here** (one's own file, or a project's vault) with Kotpass 0.10.0, the copy of a project's vault kept in the app until **Send**, which takes the Hub's lock. The window is kept out of screenshots; a copied password is marked as secret and cleared after 30 seconds. Making a new vault is not there, and a changed server copy cannot be merged on the phone. The file code is tried on a computer against KeePassXC; the screens not on a phone.

**A project's secrets are read-only.** A project administrator changes them in write mode: the master password, a tick that a copy is kept, ten minutes. Saving, sending, opening in KeePassXC and merging wait for it. The Hub lets only an administrator upload, delete or lock `vault.kdbx`. One's own vault is always writable. Two limits: a person with Fossil's `y` right can still push the file with `fossil` itself, and a key file beside the master password is not supported yet (to come, on desktop and phone). A new vault asks for a master password of 12 characters or more.

**KeePassXC is no longer called.** Configmagic opens vaults itself; **Export** writes a copy, **Import** replaces the vault with a file and sets the earlier one aside. When a vault was changed both here and on the server, one copy is kept and the other set aside; nothing is merged. The sections above that say a merge is done in KeePassXC describe what was built first: a person can still do that with an exported copy, then import the result.

## Changing the vault on a server

A sync **never sends** a vault; it only receives one. A change made on a computer stays in the working copy (no Fossil store holds it) until the person presses **Send my changes to the server** and confirms, having read the project, the server, that everyone who reads the project gets this copy and that no earlier one is kept. The same is asked before the file screen changes `vault.kdbx` on a server.

Sending: the Hub's lock is taken; the server's copy is read again (both changed: nothing is sent, merge first); the vault alone is sent, from a copy of the repository that otherwise matches the server; the server is read once more and must hold what was sent.

**The lock** (`/api/vault/lock`, `/api/vault/unlock`) is one per project, for those who may change its files, in the Hub's memory, and ends after two minutes by itself. A server with no lock (plain Fossil, an older Hub) is sent to without one, and the person is told. It is agreed between Configmagic's apps: `fossil uv sync` by hand, or an upload on the file screen, does not ask for it. A Hub that refuses out-of-date copies itself would (the vault store below).

## Fossil is one carrier

A vault is a file and needs no Fossil. Possible homes: a plain file (built, for one's own), a project's unversioned files (built), and later a vault store on the Hub over HTTPS, with its own member list and a refusal when the file changed since it was read. That last would spare the `y` right, the newest-wins overwrite and most of the guard.

## Who gets it

- The module is offered only for **private** projects. Making a project public with a vault in it is refused until the vault is removed.
- Whoever may read the project can download the file and try passwords against it offline, for as long as they like. So: a long master passphrase, and preferably a key file that is **not** in the project.
- Removing a person does not take back the copy they have. The passwords inside are then changed, one by one; the program says so when an account is removed.
- Writing it needs Fossil's right to write unversioned files (`y`).

## Where it is opened

| | |
|---|---|
| Desktop | **Open vault** starts an installed KeePassXC on the file. Without one, a link to get it; downloading it from the app is a later step. It is not put in the installer, so that its security updates stay with its authors. |
| Android, iPhone | The file is handed to the phone's KeePass app (KeePassDX, Strongbox), **to read**. Saving back comes later. |
| Web | Not in the first version. Kept as a later option: KeeWeb, served on its own address (`vault.` before the Hub's name), allowed by cross-origin rules to read and write that project's vault and nothing else. |

A separate address keeps the master password away from the Hub's other pages and from anything injected into them. It does not protect against whoever controls the server, who can serve a changed page: the web way is weaker than the desktop way, and the page says so.

## Two people editing

Synchronising unversioned files keeps the newest copy and forgets the other, and Fossil cannot leave one file out of that. Unchecked, one person's new password silently replaces another's.

- Before any synchronisation of unversioned files, Configmagic reads the server's list (`/juvlist`). If the server's vault and the local one have both changed since the last time, it first downloads the server's copy (`/uv/vault.kdbx`), merges it into the local one with `keepassxc-cli merge`, which asks for the master password itself, and only then synchronises.
- Without `keepassxc-cli`, the person is shown both files and chooses; nothing is overwritten by itself.
- A small window remains (someone saves between the check and the synchronisation), and `fossil sync -u` typed by hand passes all of this by.
- **A merge can bring back a deleted entry** (KeePassXC 2.7.6, below). The module says so after a merge. A password that must go is changed at its source, not only deleted from the vault.

## First version

In: turning the module on (an empty vault is made by KeePassXC, not by Configmagic), **Open vault** on the desktop, hand-off on phones, the guarded sync, the private-only rule, the CMDB record "A password manager or vault" pointing at it.

Out: the web client, filling passwords anywhere, reading entries from Configmagic, sharing with people who cannot read the project.

## Checked on 2026-12-31

- **Read rights.** On a local Fossil server, only accounts with `o` got the file, by clone or by `/uv/`; anonymous visitors and accounts with `g`, `gj` or `gy` did not. The Hub's own download (`repo/uv/file`) asks for the same `o`.
- **Synchronising.** Configmagic exchanges unversioned files in one place (`core.SyncDownloads`, the person's **Sync** on that page). Fossil has no way to leave a file out, hence the check before it.
- **Merge** (`keepassxc-cli` 2.7.6): additions from both copies are kept; for an entry changed in both, the newer wins and the other stays in its history; an entry deleted for good in one copy **came back**, merging either way. To try again with the current KeePassXC.
- **Old copies.** After replacing the file, none of the sampled old bytes remained in the repository file. Server backups keep whatever they took.
- **KeeWeb.** Sources disagree on whether its 2026 releases are final ones; the one before them is from 2021. A fork, KeeWebX, exists since April 2026 and is active, but young. Neither has been tried or reviewed here.
- **Phones.** Not tried. Android would need write permission on the file handed over, and reports say iPhone apps may get a copy, so saving back is left out.

## Still open

1. The merge with the current KeePassXC, deletions above all.
2. Opening and saving back on a real Android phone and iPhone.
3. Whether a web client is wanted at all, and which.
