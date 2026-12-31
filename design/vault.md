# vault: a KeePass vault as a project module (design, draft, nothing built)

Configmagic says where each secret is kept, never the secret. A project that has nowhere to keep them gets a place: one standard KeePass file, opened by KeePass programs, beside the CMDB and not inside the history.

## The line it moves

"Never the secret itself" stays true of the text: pages, tickets, wiki, versioned files, and the commit check. The vault is the one exception, and only as an encrypted file. A project that does not turn the module on holds no secret, as today.

## The file

- A standard `.kdbx` file (KDBX 4), one per project, named `vault.kdbx`. Anything that reads KeePass files opens it, without Configmagic.
- Kept as a Fossil **unversioned file**: only the latest copy is kept and synchronised, so old encrypted copies, and old passwords, do not pile up in the history. Never committed as a versioned file: the commit refuses a `.kdbx`.
- Unlocked by the KeePass program. Configmagic never asks for, receives or stores the master password or key file.

## Who gets it

- The module is offered only for **private** projects. Making a project public with a vault in it is refused until the vault is removed.
- Whoever may read the project can download the file and try passwords against it offline, for as long as they like. So: a long master passphrase, and preferably a key file that is **not** in the project.
- Removing a person does not take back the copy they have. The passwords inside are then changed, one by one; the program says so when an account is removed.
- Writing it needs Fossil's right to write unversioned files (`y`).

## Where it is opened

| | |
|---|---|
| Desktop | **Open vault** starts an installed KeePassXC on the file. Without one, a link to get it; downloading it from the app is a later step. It is not put in the installer, so that its security updates stay with its authors. |
| Android, iPhone | The file is handed to the phone's KeePass app (KeePassDX, Strongbox). |
| Web | Later, and only if the web client passes the check below: KeeWeb, served on its own address (`vault.` before the Hub's name), allowed by cross-origin rules to read and write that project's vault and nothing else. |

A separate address keeps the master password away from the Hub's other pages and from anything injected into them. It does not protect against whoever controls the server, who can serve a changed page: the web way is weaker than the desktop way, and the page says so.

## Two people editing

Synchronising unversioned files keeps the newest copy and forgets the other. Unchecked, one person's new password silently replaces another's.

- Configmagic remembers which copy it last synchronised. If both the local file and the server's have changed since, it does not synchronise: it keeps both and merges them with `keepassxc-cli merge`, which asks for the master password itself, then sends the result.
- Without `keepassxc-cli`, the person is shown both files and chooses; nothing is overwritten by itself.
- The general unversioned sync must leave the vault out and let the module handle it.
- Web saving sends the version it started from; the server refuses if the file has changed since.

## First version

In: turning the module on (an empty vault is made by KeePassXC, not by Configmagic), **Open vault** on the desktop, hand-off on phones, the guarded sync, the private-only rule, the CMDB record "A password manager or vault" pointing at it.

Out: the web client, filling passwords anywhere, reading entries from Configmagic, sharing with people who cannot read the project.

## To check before building

1. That reading an unversioned file really needs the read right in every way the server serves it, including the Hub's own pages and `/uv/` addresses, and for anonymous visitors.
2. That every place Configmagic synchronises unversioned files can leave one file out.
3. KeeWeb: whether it is still maintained (releases, open security reports) and whether it can load and save from an address we give it.
4. How each phone app gets the file back to us after a change.
5. Hub copies and backups: what they keep of replaced unversioned files.
