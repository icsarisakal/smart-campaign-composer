#!/bin/sh
# Fills APP_KEY and WEBHOOK_SECRET when the environment (.env) leaves them empty, so
# `docker compose up` works on a fresh clone without committing a secret. The values are
# generated once per install and kept in the app-secrets volume that every app container
# (migrate, app, worker, scheduler) mounts; migrate starts first and writes them.
set -eu

secrets="${SECRETS_FILE:-/var/lib/scc/secrets.env}"

if [ -z "${APP_KEY:-}" ] || [ -z "${WEBHOOK_SECRET:-}" ]; then
    if [ ! -s "$secrets" ]; then
        mkdir -p "$(dirname "$secrets")"
        tmp="$secrets.$$"
        {
            echo "GENERATED_APP_KEY=base64:$(head -c 32 /dev/urandom | base64)"
            echo "GENERATED_WEBHOOK_SECRET=$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')"
        } >"$tmp"
        # Readable by the runtime image's app user and by the root-run dev image alike.
        chmod 644 "$tmp"
        mv "$tmp" "$secrets"
    fi
    . "$secrets"
    if [ -z "${APP_KEY:-}" ]; then export APP_KEY="$GENERATED_APP_KEY"; fi
    if [ -z "${WEBHOOK_SECRET:-}" ]; then export WEBHOOK_SECRET="$GENERATED_WEBHOOK_SECRET"; fi
fi

exec "$@"
