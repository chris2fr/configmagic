# Services of the ConfigMagic sites

Three small programs behind `acces.configmagic.com`, `fossil.configmagic.com` and the public
repositories page. Python 3 standard library only. The deployment (units, users, ports and
sign-in gates) lives elsewhere and runs these files at a tagged version.

| File | What it does | Settings (environment variables) |
|---|---|---|
| `acces-demandes.py` | "Ask for access", "My repositories" and "New project" pages | `ACCES_DEPOTS`, `ACCES_DATA` (required), `ACCES_PUBLIC`, `ACCES_PORT` (8093), `ACCES_EMAILS`, `ACCES_ADMINS`, `ACCES_NOUVEAUX`, `ACCES_PREFIXE_LISTE` |
| `acces-projets-creer.py` | Creates the accepted projects (run by a timer) | `ACCES_DATA`, `ACCES_NOUVEAUX`, `ACCES_EMAILS` (required), `ACCES_PREFIXE_LISTE`, `ACCES_HOTES`, `ACCES_FOSSIL`, `ACCES_FILEEDIT_GLOB` (empty: no editing in the browser) |
| `fossil-public.py` | Copies the public repositories aside and writes their index page | `PUBLIC_SRC`, `PUBLIC_DEST`, `PUBLIC_WWW` (required), `PUBLIC_ECRITURE` |

`acces-demandes.py` listens on 127.0.0.1 only and takes the person's address from the
`X-Forwarded-Email` header alone. **It must sit behind a sign-in gate that sets that header and
removes any sent by the client.**

The `barre()` function is the row of links between the sites; keep it in step with
`internal/pagestyle` (`Sites`).

Tests: `python3 -m unittest discover -s services`.

## NixOS

The flake at the root of this repository exposes `nixosModules.acces`, which runs the two access services behind nginx, oauth2-proxy and Caddy. Its options are `services.configmagic.access.*` (see `nix/acces.nix`); host names, ports, paths and the identity provider have no default. It needs a `fossil` group, shared with the administration site.

`nixosModules.doors` puts Fossil itself behind sign-in (nginx, oauth2-proxy, `fossil server --scgi`, accounts from e-mail lists), one entry of `services.configmagic.projects.<name>` per host (see `nix/doors.nix`; `services.configmagic.repositoriesDir` is required). With `projects.<name>.garde.enable`, off by default, web edits are checked for secrets between nginx and Fossil. The check needs `configmagic-server`, built by `nix/package.nix`, which needs Go 1.26 or later in the system's nixpkgs.

`nixosModules.admin` is the administration site (`configmagic serve-admin` behind nginx and oauth2-proxy), under `services.configmagic.admin` (see `nix/admin.nix`). Its `version` is the flake's commit unless set. After switching to it, `services/verifier-admin.sh <host> <portAdmin> <portFront>` checks on the server that a forged identity header opens nothing.

`nixosModules.public` (`services.configmagic.public`) serves read-only copies of the public repositories without sign-in, through `services/fossil-public.py`. `nixosModules.site` (`services.configmagic.site`) serves the website and can rebuild it on a timer from this repository.
