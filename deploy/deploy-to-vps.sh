#!/usr/bin/env bash
# Build Linux binary and publish Lekoteka to slyk VPS as lekoteka.slyk.pl
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
HOST="${DEPLOY_HOST:-91.205.75.145}"
SSH_KEY="${SSH_KEY:-$HOME/.ssh/id_ed25519}"
SSH=(ssh -i "$SSH_KEY" -o BatchMode=yes "root@$HOST")
SCP=(scp -i "$SSH_KEY" -o BatchMode=yes)
REMOTE_DIR=/opt/lekoteka
NGINX_NAME=nginx-lekoteka.slyk.pl
DOMAIN=lekoteka.slyk.pl

cd "$ROOT"

echo "==> Build linux/amd64"
mkdir -p "$ROOT/bin"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o "$ROOT/bin/lekoteka-linux" ./cmd/lekoteka

echo "==> Prepare remote $HOST:$REMOTE_DIR"
"${SSH[@]}" "id lekoteka >/dev/null 2>&1 || useradd --system --home '$REMOTE_DIR' --shell /usr/sbin/nologin lekoteka
mkdir -p '$REMOTE_DIR'
systemctl stop lekoteka 2>/dev/null || true
chown -R lekoteka:lekoteka '$REMOTE_DIR'"

echo "==> Upload binary"
"${SCP[@]}" "$ROOT/bin/lekoteka-linux" "root@$HOST:$REMOTE_DIR/lekoteka.new"
"${SSH[@]}" "mv -f '$REMOTE_DIR/lekoteka.new' '$REMOTE_DIR/lekoteka'
chmod 755 '$REMOTE_DIR/lekoteka'
chown -R lekoteka:lekoteka '$REMOTE_DIR'"

echo "==> Env + systemd"
"${SSH[@]}" "if [ ! -f '$REMOTE_DIR/lekoteka.env' ]; then
  umask 077
  cat > '$REMOTE_DIR/lekoteka.env' <<EOF
ADDR=127.0.0.1:8092
EOF
  chown lekoteka:lekoteka '$REMOTE_DIR/lekoteka.env'
  chmod 600 '$REMOTE_DIR/lekoteka.env'
fi"
"${SCP[@]}" "$ROOT/deploy/lekoteka.service" "root@$HOST:/etc/systemd/system/lekoteka.service"
"${SSH[@]}" "systemctl daemon-reload && systemctl enable --now lekoteka && systemctl restart lekoteka && systemctl --no-pager --full status lekoteka | head -20"

echo "==> nginx vhost"
"${SCP[@]}" "$ROOT/deploy/nginx-lekoteka.slyk.pl.conf" \
  "root@$HOST:/etc/nginx/sites-available/$NGINX_NAME"
"${SSH[@]}" "ln -sfn /etc/nginx/sites-available/$NGINX_NAME /etc/nginx/sites-enabled/$NGINX_NAME && nginx -t && systemctl reload nginx"

if ! "${SSH[@]}" "test -f /etc/letsencrypt/live/$DOMAIN/fullchain.pem"; then
  echo "==> certbot TLS for $DOMAIN"
  if ! "${SSH[@]}" "certbot --nginx -d '$DOMAIN' --non-interactive --agree-tos -m admin@slyk.pl --redirect"; then
    echo "WARN: certbot failed (często NXDOMAIN zanim DNS się rozpropaguje)."
    echo "Po A → 91.205.75.145:"
    echo "  ssh root@$HOST \"certbot --nginx -d $DOMAIN --non-interactive --agree-tos -m admin@slyk.pl --redirect\""
  fi
else
  echo "==> TLS already present for $DOMAIN"
  "${SSH[@]}" "nginx -t && systemctl reload nginx"
fi

echo "Gotowe: https://$DOMAIN/"
