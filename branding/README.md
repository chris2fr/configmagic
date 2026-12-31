# Logo

- `logo.svg`: the cat (the guide) in a tall striped hat, with its staff, on a silver card with a pale-green line; made from `docs/img/cat.svg` by `scripts/make-logo.py`, which also writes `favicon.svg`, `favicon-small.svg` and the cat in `logo-title.svg`. For the website, the README and the About dialog (inlined in `web/index.html`: re-inline it when this file changes).
- `icon.svg`: the cat's head in its striped hat on the card, for small sizes (app icons, home-screen icon); the same drawing as `favicon.svg`. Written by `scripts/make-logo.py`.

Copies of these are used by the Linux launcher (`desktop/packaging/linux/configmagic.svg`), the administration site (`web/admin-icon.svg`), the website (`docs/img/`) and the desktop app (`desktop/build/appicon.png`, 1024 px, rendered from `icon.svg`; also `desktop/build/windows/icon.ico`, the iOS `icon.png` and the Android `ic_launcher.png` sizes). `scripts/make-logo.py` writes the SVG copies; render the PNGs from `icon.svg` on a white background (the corners are the card's), then `python3 mobile/build-chooser.py`.
- `favicon.svg` (32 px and up) and `favicon-small.svg` (16 px: no card): the cat's head in its striped hat, for the browser tab (the 16 px one has no card). `docs/img/favicon.ico` holds 16, 32, 48 and 64 px, each rendered from these at its own size.
- `marks/`: the project marks (folder, cylinder, synchronised pair), light and dark, in a sample colour. What every drawing means is in [docs/brand.md](../docs/brand.md); `scripts/make-brand-images.py` copies the small ones from `web/index.html` into `docs/img/`.
