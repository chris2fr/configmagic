#!/bin/sh
# Serve /var/fossil/terrafrik.fossil at https://terrafrik.configmagic.com
# Debian/Ubuntu, run as root:  sh install.sh you@example.com
# Prerequisite: a DNS A/AAAA record for terrafrik.configmagic.com pointing at this server.
set -eu

EMAIL="${1:-}"
DOMAIN="terrafrik.configmagic.com"
REPO="/var/fossil/terrafrik.fossil"
HERE="$(cd "$(dirname "$0")" && pwd)"

[ "$(id -u)" = 0 ] || { echo "run as root" >&2; exit 1; }
[ -n "$EMAIL" ] || { echo "usage: sh install.sh <email for Let's Encrypt notices>" >&2; exit 1; }
[ -f "$REPO" ] || { echo "missing $REPO: copy your Fossil file there first" >&2; exit 1; }

apt-get update
apt-get install -y fossil nginx certbot python3-certbot-nginx

id fossil >/dev/null 2>&1 || useradd --system --home /var/fossil --shell /usr/sbin/nologin fossil
# SQLite needs write access to the directory as well as the file.
chown -R fossil:fossil /var/fossil
chmod 750 /var/fossil
chmod 640 "$REPO"

# Sanity check the repository and show who can do what.
su -s /bin/sh fossil -c "fossil test-integrity '$REPO'" || { echo "repository failed integrity check" >&2; exit 1; }
echo "--- capabilities of 'anonymous' and 'nobody' (anyone on the internet) ---"
su -s /bin/sh fossil -c "fossil user capabilities anonymous -R '$REPO'; fossil user capabilities nobody -R '$REPO'" || true

install -m 644 "$HERE/fossil-terrafrik.service" /etc/systemd/system/fossil-terrafrik.service
systemctl daemon-reload
systemctl enable --now fossil-terrafrik

install -m 644 "$HERE/$DOMAIN.nginx" "/etc/nginx/sites-available/$DOMAIN"
ln -sf "/etc/nginx/sites-available/$DOMAIN" "/etc/nginx/sites-enabled/$DOMAIN"
nginx -t
systemctl reload nginx

certbot --nginx -d "$DOMAIN" -m "$EMAIL" --agree-tos --no-eff-email --redirect -n

echo "Done: https://$DOMAIN"
