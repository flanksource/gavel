#!/usr/bin/env bash
# Runs one Go test binary with its own shadow database: GOFLAGS=-exec=<this script>.
#
# A migration rebuilds the declared functions, views and triggers in a shadow
# PostgreSQL. Test packages run in parallel and cannot share a shadow database,
# so each binary gets a new one on the server SHADOW_SERVER_URL names, a
# postgres:// URL without a database. The databases go when the server does.
set -euo pipefail

name="shadow_${$}_${RANDOM}${RANDOM}"
psql --quiet --no-psqlrc -v ON_ERROR_STOP=1 "$SHADOW_SERVER_URL/postgres" -c "CREATE DATABASE $name" >/dev/null
export SQLGLOT_SHADOW_DATABASE_URL="$SHADOW_SERVER_URL/$name?sslmode=disable"

# Tests that run go themselves must not inherit -exec: it turns off go's test cache.
unset GOFLAGS

# exec, so the signal go test sends on a timeout reaches the test binary.
exec "$@"
