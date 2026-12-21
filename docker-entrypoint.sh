#!/bin/sh
set -e

cd /app

if [ "$#" -eq 0 ]; then
    ./resume-builder-api migrate --force
    SERVER_PORT="${PORT:-$SERVER_PORT}" exec ./resume-builder-api
fi

exec "$@"
