# Personas: which "me" the app is (design, draft, nothing built)

Beside [vault.md](vault.md) and [vault-keys.md](vault-keys.md).

## The idea

**"Me" is whoever is using the app, and there can be several.** A persona is one of them: *work*, *home*, an association one looks after. It exists without signing in anywhere. The desktop app (deskhub), the phone app (phonehub) and the Hub's web app (webhub) each have the notion.

## Four words, kept apart

| Word | What it is |
|---|---|
| **Persona** | A "me" in the app, with its own things. Chosen by the person. |
| **Hub account** | Who a Hub says you are: an e-mail address one signs in with. |
| **Fossil user** | An account inside one project's file, with its rights. |
| **Device** | A computer or phone, with keys of its own. |

A persona may have several Hub accounts (one per Hub), or none. It is not a Fossil user: it has one in each of its projects.

## What belongs to a persona

- Its projects, among them **`me`**, its own private project.
- Its vault (`me.kdbx`, or a KeePass file it points to).
- Its Hub sign-ins and access keys.
- Its device keys, for receiving shared vaults.
- Its preferences: language, time zone, the Hub used, what is switched on.

The device itself (the program, Fossil, KeePassXC) is shared.

## `me` without a Hub

It is a local project and stays one. Signing in **attaches** an account; it does not create the persona. To have `me` on a second device, something must show that both are you: a private Hub project (it would need a name of its own there, since `me` is everybody's), or carrying the files across by hand.

Today `me.kdbx` lies **beside** `me.fossil`, not inside: copying or exporting `me.fossil` does not take the passwords.

## Local, distant, and `/u/<id>` (proposed)

| Project | Local tab | Remote tab |
|---|---|---|
| `me`, signed in nowhere | yes | off |
| `hub`, the Hub's own | off | yes |
| `me`, attached to a Hub account | yes | yes: `/u/<id>` |

**Decided:** `me.fossil` on a computer corresponds to `/hub/u/{{ user-id }}/` on the Hub, a repository `{{ user-id }}.fossil`. Not built yet.

**`/u/<id>`** is to be one repository per account on the Hub, the distant side of that person's `me`: the same "me" on their computers and phone. To hold to:

- The id is opaque, never the e-mail or the sign-in name: addresses end up in logs and histories.
- Only that account reaches it. It is never public, has no members to add, and is listed for nobody else.
- The vault in it stays encrypted; everything else in it can be read by whoever runs the Hub.
- A persona with accounts on two Hubs has two such repositories: one of them must be the one it syncs with.

### Which id, and a change of e-mail domain

Today the part of the address before `@` is unique, the Hub's sign-in is Keycloak, and the organisation will move its addresses to another domain.

- **Key `/u/<id>` on Keycloak's `sub`** (with the issuer), not on the address or the part before `@`: it says nothing about the person and does not change with the domain. If the issuer's address changes in the move, each pair must be rewritten once.
- **Today the Hub knows people by e-mail**, which the sign-in proxy passes in a header: rights by address pattern, preferences, device keys. The proxy would have to pass `sub` too.
- **The move itself** needs one step that renames a person from the old address to the new in all of those, and rights patterns naming the old domain to name both for a while. Without it, a person arrives as a stranger.

### Pairing `me.fossil` with `{{ user-id }}.fossil` (proposed)

Two repositories are the same one when they have the same Fossil project code; Fossil refuses to sync two that differ. A paired `me` also records the account it is paired with (issuer and `sub`).

| What is found | What happens |
|---|---|
| Nothing on the Hub yet | The Hub's is made from this `me.fossil` |
| `me` here is new and empty | The Hub's is cloned down in its place |
| Same project code | They sync |
| Both have content, different codes | Ask. The Hub's becomes `me`, and this one is kept whole under another name (`me-before-<date>`), to copy from; or do not pair. Never merge, never overwrite the Hub's |
| Signed in as another account than the recorded one | Do not sync. It is another persona |

The vault goes with its repository: two different `me.kdbx` are merged by hand in KeePassXC, never by the program.

## On each app

- **Desktop:** Configmagic already keeps everything under one folder (`CONFIGMAGIC_HOME`), so a persona can be a folder and a switcher. The system keyring is shared between folders today: its entries need the persona in their name, or one persona would find another's sign-ins and keys. Fossil's own settings in the person's home folder need looking at too.
- **Phone:** the app's preferences, stored files and Keystore entries would be named by persona.
- **Web:** a browser session is a Hub account. A persona there can only be a choice among what that account sees, unless the person signs in as another.

## What it is not

Not a security wall. Personas on one computer account can all be read by that account. To keep two people apart, use two accounts of the computer.

## To decide

1. Is a persona ever on several devices by itself, or only through a Hub account?
2. Does the web have personas, or only accounts?
3. How is the current one shown, so that nothing is sent as the wrong "me"? A name and colour in the bar is the obvious way.
4. Does a shared vault invite a Hub account (as vault-keys.md has it) or a persona?

## Order, if built

1. Name keyring and Keystore entries by persona (one persona: `me`, nothing moves).
2. Switcher on the desktop.
3. Phone.
