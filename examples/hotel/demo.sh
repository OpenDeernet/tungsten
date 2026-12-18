#!/bin/sh
# The hosted demo's entrypoint (see Dockerfile). Every start makes a new key
# and a freshly seeded database, a year of stays around today, then serves
# for an hour and exits; the platform starts it again, so whatever visitors
# changed is gone within the hour. Settings come from the platform's
# variables (APP_URL, APP_ENV...), which take precedence over .env.
set -e
cd /app
cp .env.example .env
mkdir -p storage
./hotel key:generate
./hotel migrate:fresh --seed --force
export SERVER_HOST=0.0.0.0 DEMO=true
export SERVER_PORT="${PORT:-8030}"
# Visitors share the disk: a small daily quota of uploads each.
export ADMIN_UPLOAD_QUOTA_MB="${ADMIN_UPLOAD_QUOTA_MB:-25}"
exec timeout -s TERM "${DEMO_RESET_SECONDS:-3600}" ./hotel
