#!/bin/sh
# Installs node_modules inside the container volume only when package-lock.json changed.
set -eu

stamp=node_modules/.package-lock.sha
want="$(sha1sum package-lock.json | cut -d' ' -f1)"

if [ "$(cat "$stamp" 2>/dev/null)" != "$want" ]; then
    npm ci --no-audit --no-fund
    echo "$want" > "$stamp"
fi
