#!/bin/sh
# Example deploy script for docker/hooks.json.tmpl. Replace the body with your
# deployment commands. The version comes from the X-Deploy-Sha header.
set -eu

sha="${1:?missing version}"

# Allow only one deployment at a time.
exec 9>/tmp/deploy.lock
flock 9

echo "deploying $sha"
