# Logo

- `logo.svg`: the cat (the guide) in a tall striped hat, with its staff, on a silver card with a pale-green line; made from `docs/img/cat.svg` by `scripts/make-logo.py`, which also writes `favicon.svg`, `favicon-small.svg` and the cat in `logo-title.svg`. For the website, the README and the About dialog (inlined in `web/index.html`: re-inline it when this file changes).
- `icon.svg`: the dog's head alone, for small sizes (app icon, favicon, home-screen icon).

Copies of these are used by the Linux launcher (`desktop/packaging/linux/configmagic.svg`), the administration site (`web/admin-icon.svg`), the website (`docs/img/`) and the desktop app (`desktop/build/appicon.png`, 1024 px, rendered from `icon.svg`). Edit the files here, then copy.
- `favicon.svg` (32 px and up) and `favicon-small.svg` (16 px: no card): the cat's head in its striped hat, for the browser tab (the 16 px one has no card). `docs/img/favicon.ico` holds 16, 32, 48 and 64 px, each rendered from these at its own size.
