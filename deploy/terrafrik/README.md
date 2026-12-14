# terrafrik.configmagic.com

Serves `/var/fossil/terrafrik.fossil` with `fossil server`, bound to `127.0.0.1:8081`, behind a reverse proxy that handles TLS.

| File | Purpose |
|---|---|
| `fossil-terrafrik.service` | systemd unit running Fossil as the unprivileged `fossil` user |
| `Caddyfile.terrafrik` | Caddy site block (automatic HTTPS) |
| `terrafrik.configmagic.com.nginx`, `install.sh` | Alternative for nginx + certbot on Debian/Ubuntu |

## Steps (Caddy)

1. DNS: an A/AAAA record for `terrafrik.configmagic.com` pointing at the server.
2. Put the repository at `/var/fossil/terrafrik.fossil`.
3. Create the user and fix ownership (SQLite needs the directory writable too):
   ```bash
   id fossil || useradd --system --home /var/fossil --shell /usr/sbin/nologin fossil
   chown -R fossil:fossil /var/fossil && chmod 750 /var/fossil && chmod 640 /var/fossil/terrafrik.fossil
   ```
4. Install the service: `install -m 644 fossil-terrafrik.service /etc/systemd/system/ && systemctl daemon-reload && systemctl enable --now fossil-terrafrik`
5. Add `Caddyfile.terrafrik` to the Caddyfile, then `caddy validate` and `systemctl reload caddy`.
6. Check: `curl -I https://terrafrik.configmagic.com/`

## Who can see it?

A new Fossil repository is world-readable by default: `nobody` gets `gjorz` (clone, read, wiki, zip). Review before opening it to the internet:

```bash
sudo -u fossil fossil user capabilities nobody -R /var/fossil/terrafrik.fossil
sudo -u fossil fossil user capabilities anonymous -R /var/fossil/terrafrik.fossil
# to require login for everything:
sudo -u fossil fossil user capabilities nobody "" -R /var/fossil/terrafrik.fossil
```
Per ConfigMagic's policy the repository should hold pointers to secrets, never secrets themselves.
