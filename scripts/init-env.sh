#!/bin/sh
set -eu
umask 077
set -C
for key in SECRET_KEY AUTH_POSTGRES_PASSWORD FEED_POSTGRES_PASSWORD REDIS_PASSWORD; do
  secret=$(openssl rand -hex 32)
  printf '%s=%s\n' "$key" "$secret"
done > .env
