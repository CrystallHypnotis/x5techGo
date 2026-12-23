#!/bin/sh
set -eu
awk '/^-- \+goose Down$/ { exit } { print }' /migrations/001_create_orders.sql | psql --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" --set ON_ERROR_STOP=1
