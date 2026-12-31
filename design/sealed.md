# Encrypting "me" on disk

Status: first step, for "me" on a computer. Not in the Hub.

`fossipher` is Fossil built with SQLCipher (`sh scripts/fossipher/build.sh`, tried on Linux
only). The releases for Linux amd64 carry it inside the program, built static with musl. It encrypts repositories named `*.fossipher`. The suffix differs from Fossil's
`*.efossil` because SEE files are a different format. A standard Fossil syncs with it over
HTTP, but cannot open its files.

## What happens

- A new "me" is made as `me.fossipher` when `fossipher` (CONFIGMAGIC_FOSSIPHER, or beside
  the program, or on the path) and a key are both to be had. Otherwise as before. An
  existing `me.fossil` is left as it is.
- The key is 32 random bytes kept in the keychain of the computer. `configmagic my-key`
  shows it, to keep a copy of: without it "me" is lost.
- A key file is read instead when there is one: CONFIGMAGIC_KEY_FILE, then
  `~/.config/configmagic/sqlcipher.aes256`, then `/etc/configmagic/sqlcipher.aes256`.
  64 hexadecimal digits, not readable by others.
- `configmagic fossil ...` uses `fossipher` by itself on these repositories;
  `configmagic fossipher ...` always does, and hands it the key.

- "me" is encrypted by choice: the box is ticked when `fossipher` and a key are there, and can
  be unticked. An existing "me" keeps the form it has.
  On the command line: `configmagic init me --plain`.
- The vault of an encrypted "me" lies inside the repository (table `fx_configmagic_vault`,
  which no sync carries), not beside it. While in use it is in XDG_RUNTIME_DIR, in memory,
  until sign-out. Without that folder it stays beside the repository.

## What it does not protect

- The files of the working folder, which are in the clear.
- Anything from a program running as the same person, which can ask the keychain.
- A key file on the same disk as the repositories protects copies of the repositories, not
  the whole disk.

## Still to do

Converting an existing `me.fossil`; saving a copy of an encrypted one or moving it (refused for now); building for macOS, Windows and Linux arm64;
the Hub (`/u/<id>`), which has no keychain and would use a key file; a key file per person or
one for the Hub.
