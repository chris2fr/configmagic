# `/u/<id>`: a person's `me` on the Hub (design, nothing built)

Follows [personas.md](personas.md) (which id, pairing) and [sealed.md](sealed.md)
(encryption).

## What it is for

One `me` on all of a person's computers, a copy that survives a lost one, and `me.kdbx`
reachable from the phone.

## Where it is

- A folder of its own, **outside the repositories folder**: `<users>/<id>.fossipher`
  (server option `--users`; with none, the Hub has no `/u/`).
- So it is never walked, listed, searched, put in the directory, given an address by project
  rules, made public or moved to the trash by what handles projects. Only the `/u/` route
  opens it.
- The address is `/u/<id>`, under the same prefix as projects, if any. `u` becomes a name no
  project may take; the Hub refuses to start with `--users` if one already has it.

## Who

`<id>` is made by the Hub (random, opaque), and a table maps it to the account: issuer and
`sub`, with the e-mail of the day beside it. `sub` itself is not put in addresses or file
names.

| Asking | Answer |
|---|---|
| The account itself, signed in | Served, as the only user of the repository |
| An access key of that account that names `u` | Served |
| Anyone else, a Hub administrator too | "Not found", whether or not it exists |

An access key "for all my projects" does **not** include `u`: it has to be asked for.

The sign-in proxy must pass `sub` as well as the e-mail. Until it does, there is no `/u/`:
keying on the e-mail would have to be undone at the change of domain.

## Encryption

- The Hub runs `fossipher` for these files, with the key from the key file (`sealed.md`),
  readable by the service and not by everyone. No key or no program: `/u/` answers that it
  is unavailable, and nothing is ever made unencrypted in its place.
- One key for the Hub. A key per person would sit on the same disk, readable by the same
  service, and protect nothing more.
- What this protects: a copy or a backup of the files without the key. It does not protect
  from who runs the server. The passwords in `me.kdbx` stay under the master password.
- The key file must be backed up, **apart from** the repositories.

Everything of a person's on the Hub is in their `<id>.fossipher`, `me.kdbx` included: nothing
of theirs lies beside it in the clear.

## Sync

Ordinary Fossil sync over HTTPS, started by the computer. Each side encrypts its own file
with its own key; neither learns the other's. The computer's file may still be a plain
`me.fossil`: pairing does not wait for conversion.

Pairing is as the table in `personas.md` says. The computer records issuer and `sub` with
the address, and stops syncing if the Hub says another account.

**`me.kdbx`** travels as an unversioned file. Ordinary sync only receives it; sending is the
person's own act, under the Hub's lock, and refused when the Hub's has changed since it was
fetched: the rule project vaults already follow. Never `fossil uv sync` on its own, where
the newer file wins and the other is lost.

**Tried** (2.28, standard Fossil and `fossipher`, the Hub's side encrypted): unversioned
files go both ways and arrive byte for byte, with a different key on each side.

- Fossil has `uv sync` and `uv revert`; there is no pull or push alone.
- `uv sync` replaces the older side without asking, which is why it is never run on its own.
  `uv revert` takes the Hub's copy even when the local one is newer.
- The person's user in `/u/<id>` needs the right `y`. Without it `uv sync` sends nothing and
  still ends as if all was well.
- An ordinary `sync` leaves unversioned files alone.

## Leaving

The person can download their repository, and delete it from the Hub after confirming; the
computers keep theirs. An account removed from the sign-in leaves its file behind: an
administrator may delete it, by `<id>`, without opening it.

## Order

1. `sub` from the sign-in proxy to the Hub (with the deployment).
2. The route and the folder, `fossipher` and key file, one repository per account, tested
   with two accounts that must not see each other.
3. Pairing on the desktop.
4. `me.kdbx` receive and send; then the phone.

## Decided

1. **Made when?** Only when the person asks ("keep my `me` on this Hub"), not at first
   sign-in.
2. **Web pages of `/u/<id>`:** none at first: sync only.
3. **Recovery:** the person's computer is enough; no download on a schedule.
