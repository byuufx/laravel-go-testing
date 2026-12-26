#!/bin/sh
set -e

# Local demo only: a key generated at each start logs everyone out on restart.
# Set APP_KEY yourself anywhere that matters.
if [ -z "$APP_KEY" ]; then
    APP_KEY="$(./app key:generate --show)"
    export APP_KEY
fi

./app migrate --force

exec ./app
