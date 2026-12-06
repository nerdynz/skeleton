#!/usr/bin/env bash
# runs a command under the node version from the nearest .nvmrc (searching up from cwd),
# installing that version first if nvm doesn't have it yet.
#   usage: scripts/with-node.sh pnpm dev
set -o pipefail

export NVM_DIR="${NVM_DIR:-$HOME/.nvm}"
if [ ! -s "$NVM_DIR/nvm.sh" ]; then
  echo "with-node: nvm not found at $NVM_DIR" >&2
  exit 1
fi
. "$NVM_DIR/nvm.sh" --no-use

nvm use --silent >/dev/null 2>&1 || nvm install >&2 || exit 1

exec "$@"
