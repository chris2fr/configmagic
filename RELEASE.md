# Releasing

## A release

1. Check `internal/release/version.go` (with `productVersion` in `desktop/wails.json` and `VERSION` in `services/*.py`: tests compare them) say X.Y.Z, and
   write `.github/release-notes/vX.Y.Z.md`. Raise the number after the release.
2. Merge into `master`, then tag `vX.Y.Z` on a commit without `[skip ci]` and push the tag.
3. The `release` workflow tests, builds, signs (when set up, below) and publishes, with `SHA256SUMS.txt`.

## A pre-release

For trying a release on a server or a few machines, without offering it to anyone: set the number to
`X.Y.Z-rc1` (the same files as above) and tag `vX.Y.Z-rc1` on the working branch, without merging. GitHub
marks it as a pre-release, so the website's downloads and the update notices keep to the last release.
Firefox is not signed for it. A program built from it looks for no update: install the release by hand
afterwards.

## Between releases

Servers run releases. As an exception, for a fix or to try something, a commit of `master` may be
deployed once its tests pass. Its version is then `vX.Y.Z-patchHASH`: the last release, and ten
characters of the commit (`v0.6.16-patch45653c3a1b`). Set it where the server is built (on NixOS,
`services.configmagic.hub.version`, without the `v`). Release soon after.

# Signing the Firefox extension

Firefox installs for good only what Mozilla signed. Signing is free and does not list the extension
in Mozilla's store (the "unlisted" channel). It is off until the two secrets exist.

1. Sign in on [addons.mozilla.org](https://addons.mozilla.org) and create
   [API credentials](https://addons.mozilla.org/developers/addon/api/key/).
2. In GitHub (repository → Settings → Secrets and variables → Actions) save the *JWT issuer* as
   `AMO_API_KEY` and the *JWT secret* as `AMO_API_SECRET`. Never anywhere else.

The next release then also carries `ConfigMagic-firefox.xpi`. Mozilla signs each version number
once: running a released tag again cannot sign it a second time. If Mozilla refuses or is slow, the
release is published without the `.xpi`; the `browser` job's log says why. The extension keeps its
identifier, `browser@configmagic.com`, for good. Firefox does not update it by itself.

# Signing the Windows programs

Windows 11 with **Smart App Control** on refuses unsigned programs, with no "Run anyway". Signing is
therefore needed, not optional, for those computers.

Off until the repository variable `WINDOWS_SIGNING` is set; until then releases are built unsigned,
as before. Only releases are signed (a `v*` tag, or a run by hand for a tag), never a branch build.

## What gets signed

| File | Where |
|---|---|
| Fossil (`fossil-windows-*.exe`), carried inside Configmagic and unpacked at first use | job `sign-fossil`, before anything is built around it |
| `ConfigMagic.exe` (in the zip and the installer) | job `desktop`, before packaging |
| `configmagic.exe` inside the installer | job `desktop`, before packaging |
| `path.ps1` and NSIS's helper libraries (`System`, `nsExec`, `LangDLL`, `nsDialogs`), run by the installer | job `desktop`, before packaging |
| `uninstall.exe` and `…-setup.exe` | by NSIS, through `!uninstfinalize` and `!finalize` |
| `configmagic-windows-*.exe` and `configmagic-server-windows-*.exe` downloads | job `sign-windows` |

There is no other `.exe` or `.dll` in the Windows packages (WebView2 is Microsoft's, part of Windows).
None of this has run with a real certificate yet: try it on a test tag first, and install the result
on a computer with Smart App Control on.

## Azure Artifact Signing

Who may use it is limited (at the time of writing: organisations in the USA, Canada, the EU and the
UK; individuals in the USA and Canada) and needs a paid Azure subscription. Check Microsoft's current
conditions first.

1. In Azure, create an Artifact Signing account, have the identity validated, and create a
   **Public Trust** certificate profile.
2. Create an app registration with a client secret and give it the role
   **Artifact Signing Certificate Profile Signer** on the account.
3. In GitHub, create an environment named `release` (add yourself as required reviewer), and put there:

| Kind | Name | Value |
|---|---|---|
| Repository variable | `WINDOWS_SIGNING` | `azure` |
| Secret | `AZURE_TENANT_ID` | the directory (tenant) id |
| Secret | `AZURE_CLIENT_ID` | the application id |
| Secret | `AZURE_CLIENT_SECRET` | the client secret (it expires: note the date) |
| Secret | `AZURE_SIGNING_ENDPOINT` | the account's region address, such as `https://weu.codesigning.azure.net/` |
| Secret | `AZURE_SIGNING_ACCOUNT` | the signing account's name |
| Secret | `AZURE_SIGNING_PROFILE` | the certificate profile's name |

## SignPath Foundation (free for open source)

Not wired in. It asks for an OSI-approved licence (**this repository has no LICENSE file yet**), an
application, and a manual approval of each signing. It signs files sent to it from the workflow, so
the uninstaller needs NSIS run twice. See <https://signpath.org/terms>.

## A certificate file

`WINDOWS_SIGNING=pfx` with `WINDOWS_CERT_PFX_BASE64` and `WINDOWS_CERT_PASSWORD`. A self-signed
certificate tries the pipeline but removes no warning.

## What signing does not do

A new certificate and a new file have no reputation: SmartScreen may still warn for a while, also
with an Extended Validation certificate. Sign every release with the same identity so reputation can
build. If a file is wrongly blocked, send it to Microsoft:
<https://www.microsoft.com/wdsi/filesubmission>.

## While releases are not signed

See the note for Windows 11 in the release notes and on the download page. `winget`, the zip and a
build from the sources do **not** get past Smart App Control: the program is just as unsigned.
