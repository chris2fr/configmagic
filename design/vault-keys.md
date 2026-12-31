# vault keys: giving a shared vault to a member without telling them a secret (design; part 1 built)

Beside [vault.md](vault.md). A shared vault has one password. This gets that password to each member, encrypted so that only they can read it.

## Keys

- **One key pair per device**, not per person: an X25519 key to receive (the `age` format) and an Ed25519 key to sign. Made on the device; the private half never leaves it (system keyring on a computer, Keystore or Keychain on a phone).
- A person is the set of their devices' public keys. A new computer adds its own; a lost one is removed, and the vault passwords it could read are changed.

## Where public keys are published

On the Hub, under the account: only the person, signed in, adds or removes theirs. **Not** in the project's files, where whoever may write could put their own key under another's name.

The Hub, or whoever runs it, could still substitute a key. So the first time you invite somebody, both compare a short fingerprint by another route. The app remembers it and refuses, out loud, if it changes.

## The envelope

One per member device: an `age` file holding the vault's password, the vault's identity and a number that rises at each change, **signed** by the inviter. Without the signature, whoever may write could hand a member a false password and a false vault, and collect what they put in it.

Kept with the project's unversioned files, named by the receiving key's fingerprint, never by e-mail address.

## Flows

1. **Invite.** The inviter picks a member of the project, checks the fingerprint the first time, and gives the vault's password to Configmagic, which encrypts, signs, stores and forgets it.
2. **Accept.** The member's app finds an envelope for its key, checks the signature, decrypts, and shows the password once, to copy into an `AutoOpen` entry of their own vault (clipboard cleared after a while).
3. **Remove.** The member loses their project rights and their envelope. A remaining person changes the vault's password in KeePassXC, and Configmagic wraps the new one for those who stay. The secrets inside are changed too: the removed person keeps their old copy.

## What changes

- Configmagic handles the shared vault's password for a moment, at both ends. Today it never does.
- Writing an envelope needs Fossil's `y` (or the Hub vault store of vault.md).
- A member never accepted by fingerprint is trusted on the Hub's word.

## The other way: a key file instead of a password

The shared vault could be locked by a random key file, which Configmagic wraps and writes on the member's disk; nothing to copy, and the `AutoOpen` entry names the file. But vault and key then lie side by side, open to whoever has the account or the disk. Not proposed.

## Built: device keys (part 1)

Two options of the computer, both off by default, on "My account" of the desktop app: **KeePass** (one's own vault) and **Shared KeePass**. With the second on, the computer makes its keys and publishes the public halves to the Hub (`/api/me/keys`, table `fx_configmagic_hub_userkeys` in hub.fossil). A person signed in may do this, and so may the app they connected (its token is named "Configmagic app"); a sync token may not. The fingerprint is worked out from the keys, never taken on the Hub's word.

Not yet: inviting, accepting, reading another member's keys, the phones.

## Parts and order

`filippo.io/age` (Go, BSD) on the computer and the Hub, Ed25519 from Go's library. For Android and iPhone, an `age` implementation is to be chosen and checked.

1. Device keys and their publication on the Hub.
2. Invite and accept on the desktop.
3. Phones.
