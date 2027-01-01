# Deploying

The administration site must sit behind the same sign-in as the projects. With the header sign-in it trusts one header, and only from the proxies you name (by default this machine), so nothing but the proxy may reach it. The same command line works with `configmagic-server run` (see [configmagic-server](server.md)), which can also sign people in itself with `oidc` and run the accounts, request-page and host-list services; if your proxy is on another machine, add `--trusted-proxy`.

## Shape

```
browser ── HTTPS ── Caddy ── nginx (auth_request) ── configmagic serve-admin  (127.0.0.1:8099)
                                     │
                                     └─ oauth2-proxy ── Keycloak
```

1. The proxy authenticates the person with Keycloak.
2. The proxy sets `X-Forwarded-Email` to the verified e-mail, **replacing** anything the client sent.
3. `serve-admin` reads that header and checks the e-mail against `--admins` and the project's Fossil users.

## nginx fragment (illustration)

```nginx
location / {
    auth_request /oauth2/auth;
    auth_request_set $email $upstream_http_x_auth_request_email;
    proxy_set_header X-Forwarded-Email $email;   # overwrites a client-supplied value
    proxy_pass http://127.0.0.1:8099;
}
```

Safer than a port that every account of the machine can reach: `--listen unix:/run/configmagic/admin.sock` and `proxy_pass http://unix:/run/configmagic/admin.sock;` ([details](server.md#socket)).

Run oauth2-proxy with `--set-xauthrequest` so it returns the e-mail. Use a client dedicated to the administration site and an allow-list narrower than the project one.

## Service

A dedicated system user that can read and write the repositories and the lists, nothing else:

```ini
[Service]
User=configmagic
ExecStart=/usr/local/bin/configmagic serve-admin --repos /var/fossil --emails-dir /etc/configmagic/emails --admins /etc/configmagic/admins.txt --audit /var/log/configmagic-admin.log
Restart=on-failure
```

The program uses Fossil: the bundled copy, `CONFIGMAGIC_FOSSIL`, or `fossil` on the path.

**The service user needs a writable home.** Fossil refuses to run with an unwritable `HOME` ("home directory ... must be writeable"), as with the `/var/empty` of a system user. Set `HOME` to the service state folder, for example `Environment=HOME=/var/lib/configmagic-admin` with `StateDirectory=configmagic-admin`. The Fossil program extracted from the bundle is also kept under that home.

## Checklist before opening it

- [ ] The repositories **folder** is writable by the service group (mode `2770`): SQLite needs it for its journal file.
- [ ] `HOME` is writable by the service user (see above).
- [ ] Listens on 127.0.0.1 only; nothing but the proxy can connect.
- [ ] The proxy overwrites `X-Forwarded-Email`. Test: send the header yourself from outside; it must have no effect.
- [ ] `admins.txt` lists only people who should see every project.
- [ ] Every project has at least one administrator with `a` or `s`.
- [ ] The audit file is writable by the service and backed up.
- [ ] Repository files and the lists are in the backup.

## Verified on a real server, and what is not

Verified (December 2026 deployment): sign-in through Keycloak and oauth2-proxy, the e-mail header reaching the site, forged-header test (a header sent from outside has no effect), changing rights, adding an allowed e-mail (the oauth2-proxy restarts and the Fossil account is created within seconds), and a complete sign-out with a `/logout` that goes through the proxy to Keycloak.

Not yet verified: applying a skin to a live project, and Fossil 2.28 with the skin (tested on 2.23).
