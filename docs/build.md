# Building and releasing

## Build from source

You need Go (the version in `go.mod`). `just` lists the tasks; the `Makefile` does the same for the ones CI uses.

```bash
just build         # the configmagic program
just test          # needs fossil installed
just dist          # command line and server program for Linux, macOS and Windows, amd64 and arm64, into dist/
just desktop       # desktop app for this machine (installs the pinned Wails)
just mkdocs        # build this website into site/ (en/, fr/, a landing page) and copy it to the web root
just site          # the same build into site/ only
just docs-serve fr # preview one language while editing (en or fr)
just check         # format check, vet and tests: run it before pushing
just check-all     # the same plus the desktop module and a strict build of the website
just fmt           # gofmt both Go modules
just tidy          # go mod tidy for both modules
just version       # the version a build would carry
just clean         # remove built programs, dist/, site/, desktop/build/bin and Python caches
just clean-all     # clean, plus .venv and the downloaded Fossil programs
just release-check v0.1.16   # on master, clean, up to date, notes written, tag unused
just release v0.1.16         # release-check, check, then tag and push the tag
```

On Ubuntu 22.04 the desktop app needs `just webkit_tags= desktop`, because it only has WebKitGTK 4.0.

## Cross-compiling

| Target | From Linux |
|---|---|
| Command line, any platform | Yes, `just dist`. It is pure Go. |
| Desktop app for Windows | Yes (`wails build -platform windows/amd64`, built on the release's Windows runner; on Windows on Arm it runs by emulation) |
| Android app | Yes, with the Android SDK: `cd mobile/android && gradle assembleRelease` (see `mobile/README.md`). |
| iOS app | No. It needs Xcode, so build it on a Mac or the CI macOS runner. |
| Desktop app for macOS | No. It needs Apple's frameworks, so build it on a Mac or the CI macOS runner. |

## Bundling Fossil

By default the program uses the `fossil` on your `PATH`. A build made with `-tags bundled` embeds Fossil instead, unpacks it to `~/.configmagic/bin/` on first use, and needs nothing installed.

1. Put the official Fossil executable for each target in `fossil-bin/` (not committed), named `fossil-<os>-<arch>` (`.exe` on Windows), for example `fossil-linux-amd64`. An optional `fossil-bin/SHA256SUMS` is checked.
2. Run `just dist-bundled`. Targets without a file are built without Fossil.
3. For the desktop app, copy the file to `internal/fossilbin/blobs/` and add `bundled` to the Wails `-tags`.

`scripts/fetch-fossil.sh VERSION` does step 1 for the releases: it downloads the official archives and verifies them against the hashes in `scripts/fossil-sha256.txt`. A platform with no hash listed there is skipped. Fill the file with `scripts/fetch-fossil.sh --print-hashes VERSION`, compare with the [Fossil download page](https://fossil-scm.org/home/uv/download.html), and commit.

Fossil is 2-clause BSD licensed, which requires its licence text to travel with the binaries: `licenses/FOSSIL-LICENSE.txt` is attached to every release as `FOSSIL-LICENSE.txt`. The Windows arm64 build bundles the official `fossil-win-arm` archive; it is built but has never been run by the author on a Windows arm64 machine.

## Releasing

1. Write the notes in `.github/release-notes/<tag>.md`, in English and French.
2. Tag and push: `git tag -a v0.1.2 -m "ConfigMagic v0.1.2"` then `git push origin v0.1.2`.
3. The `release` workflow tests, builds the command line for six platforms and the desktop apps for Windows, Linux and macOS, adds `SHA256SUMS.txt`, and publishes one GitHub release with those notes. Run it by hand from the Actions tab (with a tag name) to rebuild an existing tag.

The desktop apps are not code-signed, and the macOS app is signed ad hoc only.

## The macOS desktop app is optional

Tag builds make the command line programs and the Windows and Linux desktop apps. GitHub's macOS runners are often short, so the macOS app is built only on request and never blocks a release: *Actions → release → Run workflow*, give the existing tag and tick **macos**. The list of desktop apps is in `.github/desktop-matrix.json`. Without the macOS app, the release notes say that macOS users run `configmagic gui`.

## Translating the app

The app's translations live in one file per language, `web/i18n/fr.json` and `web/i18n/ru.json`: English text on the left (the text is the key), the translation on the right. To add a language, add `<code>.json`, list the code in `Languages` in `web/web.go` and in `LANGS` in `web/index.html`, and add its name to the language menus. The page and the desktop's native menu both read it, and English is the fallback. `go test ./web` fails, naming the text, when a label, a placeholder, a `t('…')` or `toast('…')` message, or a menu entry has no translation in any language. A text that reads the same in French (a name) goes in `notTranslated` in `web/i18n_test.go`. Messages assembled from pieces (`${…}`) are not checked: translate their fixed parts.

Error messages have their own files, `web/i18n/errors.<lang>.json`: the key is the Go format string of the error, the value the translation with `%s` for each value. `go test ./web` fails when an error in `internal/core` or `internal/sso` has none.
