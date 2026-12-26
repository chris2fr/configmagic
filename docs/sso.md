# Hosts behind single sign-on

Some Fossil hosts, such as `terrafrik.configmagic.com`, sit behind a login proxy (oauth2-proxy with Keycloak). Plain `fossil clone` cannot pass it, because Fossil cannot do an OpenID Connect login. `configmagic` can: it logs in for you, then talks to the host through a small local proxy that adds your login token.

![Signing in once: you approve a code in the browser, ConfigMagic keeps the token and adds it to requests](img/diagram-sso.svg)

## Use

Log in once per host (the first time you must say where the login service is):

```bash
configmagic login --issuer https://keycloak.example/realms/main --client-id configmagic-cli \
                  --fossil-user alice https://terrafrik.configmagic.com/
```

It prints a code and a web address (and opens it). Approve the login in the browser. With `--fossil-user` it also asks for your Fossil password for that host, with no echo; set `CONFIGMAGIC_FOSSIL_PASSWORD` to give it without a prompt.

While it waits, it repeats the address and code every minute, with the time left. On a server with no browser (SSH, a container), use `--no-browser` and open the address on any other device.

If the page says **"You are already authenticated as different user … Please sign out first"**, your browser is signed in to the login service as someone else. Sign out there (for Keycloak, the account page of that realm) or open the address in a private window. The command prints this hint together with the first address, and again with every reminder.

### From the app

The desktop app and the browser interface have a large **Log in to Hub** button on the start screen. Press it: the app opens the approval page in your browser, shows the code, the time left and the same sign-out hint, and **Cancel sign-in** stops it. For another server, open **Another server** and give its address, login service (issuer) and client name; the other servers are listed there, with **Sign out**. If a server asks for a Fossil password of its own, enter it on a project's **Remote** tab, under **This project needs its own password** (the same as `--fossil-user` and the password prompt). A login made in the app and one made with `configmagic login` are the same login.

If `clone` or `sync` ends with **"502 Bad Gateway"**, the request never reached the server: ConfigMagic's local relay could not connect. It now prints the real reason on your terminal first, for example "could not reach host: … (the server answered the secure handshake badly: it may have no site or certificate for this name)". Check the address; a project that does not exist on that server gives this kind of error.

After that, nothing changes in how you work:

```bash
configmagic clone https://terrafrik.configmagic.com/ terrafrik
cd terrafrik && configmagic commit -m "..." && configmagic sync
```

`configmagic sso` lists your logins and `configmagic logout <host>` removes one. The browser GUI and the desktop app use the same stored login for clone and sync, but the login itself is done from the command line for now.

## One sign-in { #one-sign-in }

With a hub, one sign-in in the browser serves the web pages, the desktop app, `configmagic login` (one click: the hub’s page asks to approve the program), the Android app and, through the command line, the VS Code extension.

A code to type at the login service is used only where no browser on the same machine can answer (over SSH, in a container), or for a server that is not a hub. To have **one Keycloak client** for that too, set up a single *public* client, for example `configmagic`:

- **Standard flow** on, with PKCE `S256`, redirect address `https://<hub>/auth/callback`;
- **OAuth 2.0 Device Authorization Grant** on;
- an **audience mapper** adding `configmagic` to the access token;
- on the hub, `client_id: "configmagic"` for the `oidc` backend, and the same name as the `audience` of the `bearer` backend and as `discovery.client_id`.

A public client has no secret: the web sign-in is then protected by PKCE alone.

## How it works

1. `login` runs the OAuth **device authorization grant**: you approve a short code in your browser, so no redirect address needs registering.
2. `clone` and `sync` start a proxy on `127.0.0.1` for the length of the command. It adds `Authorization: Bearer <token>` to each request and pulls any redirect back through itself. Tokens are refreshed automatically.
3. Fossil's own account still applies. Fossil checks the password inside its sync messages, so the wrapper passes your Fossil user and password to Fossil for that command only.
4. The remote is remembered as the real address (with no credentials) and autosync is turned off for the clone, because plain Fossil could not get through the gate.

## What the server must accept

I tested all of the program side against a mock Keycloak and a mock gate. I could **not** test your real Keycloak or oauth2-proxy, so check these on the server:

- **A Keycloak client** for the program: public (no secret), with *OAuth 2.0 Device Authorization Grant* enabled. Name it as you like and pass it as `--client-id`.
- **Tokens the proxy trusts.** The token's audience must include what oauth2-proxy expects, and it must carry the email claim, because access is by email allow-list. In Keycloak that usually means an audience mapper and the `email` scope (pass `--scopes "openid email"`).
- **oauth2-proxy must accept bearer tokens.** As far as I know this is the `--skip-jwt-bearer-tokens` option plus `--oidc-extra-audience` for the new client. Check the version's documentation for the exact names. If it refuses an access token, try `--bearer id_token`.
- In the `flakeops` setup, the paths are the `fossil-terrafrik-sso` module and the Keycloak client "terrafrik".

## What is stored, and the risks

- **The tokens and your Fossil password are kept in the operating system's keychain** when there is one: the macOS Keychain, the Windows Credential Manager, or a Secret Service on Linux (GNOME Keyring, KWallet, KeePassXC; this needs the `secret-tool` program from `libsecret-tools` and a desktop session). `~/.configmagic/sso.json` then keeps only what is not secret: the issuer, client name, expiry and your Fossil user name.
- **With no keychain** (a server, a container, an SSH session, or a keychain that is locked or refuses), everything stays in `~/.configmagic/sso.json`, readable by you only, with the tokens and the password in plain text, as in earlier versions. `configmagic sso` and the end of `configmagic login` say which one is in use. A login is never lost because a keychain refused it, and an old `sso.json` is moved to the keychain the next time it is read.
- `CONFIGMAGIC_KEYRING=off` never uses the keychain. `CONFIGMAGIC_KEYRING=require` refuses to store a login anywhere else, so a missing keychain is an error and not a silent fall back to the file.
- A very long login (more than about 8 KB of tokens) does not fit in the Linux keychain and stays in the file.
- A keychain protects against a copied home folder, a backup, a stolen disk and other accounts on the machine. It does not protect against a program that runs as you and asks the keychain; on Linux any program in your session can.
- While a sync runs, the local proxy accepts requests on `127.0.0.1` only, and only on a random path prefix, so another program on the machine cannot simply borrow the token.
- Errors and output have any password in a URL hidden.

## Scenarios

**Defaults.** The sign-in window and `configmagic login` start with a server, a login service and a client name that the build carries: `https://hub.configmagic.com/`, `https://key.resdigita.org/realms/master` and `configmagic-cli`. They are suggestions: change any of them, and a server you signed in to before keeps its own. `configmagic login` with no address signs in to the default server. A build can replace them, or empty them for no suggestion, with `-ldflags "-X github.com/chris2fr/configmagic/internal/core.DefaultServer=https://… -X github.com/chris2fr/configmagic/internal/core.DefaultIssuer=https://… -X github.com/chris2fr/configmagic/internal/core.DefaultClientID=…"` (for the desktop app: `wails build -ldflags "…"`). They are public addresses and a public client name, never secrets.

**First login to a host.** `configmagic login --issuer … --client-id … https://host/`: it prints the address and the code, opens the page, and repeats them every minute with the time left. Approve in the browser, and it finishes by itself.

**On a server with no browser.** Add `--no-browser`, then open the address on any other device.

**The page says "already authenticated as different user".** Your browser is signed in to the login service as someone else. Sign out there, or use a private window.

**Clone fails with 502.** The relay could not reach the server; it prints why (see [Command line and sign-in](start/admin.md)). A host with a login you have not set up gets a redirect, which the program reports instead of following.

**Using the app.** After one command-line login the app clones and syncs through the same token.

**Leaving a machine.** `configmagic logout <host>` removes the token and the stored Fossil password.

**Using the administration site from the app.** The app's **Accounts** section calls the administration site with the same token. It works only if the gate in front of that site accepts bearer tokens; otherwise it reports that the token was not accepted.
