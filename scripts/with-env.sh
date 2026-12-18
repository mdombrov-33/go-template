#!/bin/sh
set -e

# A database URL explicitly supplied by the shell or make takes precedence.
saved_database_url=${DATABASE_URL-}
if [ -f .env ]; then
    set -a
    . ./.env
    set +a
fi
if [ -n "$saved_database_url" ]; then
    DATABASE_URL=$saved_database_url
    export DATABASE_URL
fi
exec "$@"
