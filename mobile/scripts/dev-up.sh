#!/bin/sh
# One-command FRONTEND cold start for THIS worktree: Metro + build (if needed)
# + launch, held in the foreground. Ctrl-C tears Metro (and its `wt step
# tether` child) down.
#
# Deliberately does NOT start the backend API - run `make ai-dev` yourself in a
# separate shell. Keeping the backend out means this script owns a single
# long-running service (Metro), so its logs stand alone instead of interleaving
# with the API's.
#
# Ports and sim come from mobile/.env.development (RCT_METRO_PORT,
# SIMULATOR_UDID).
set -eu
cd "$(dirname "$0")/.."
set -a
. ./.env.development
set +a

# SIGINT/SIGTERM (Ctrl-C) and any exit kill the whole process group, stopping
# Metro along with the script.
trap 'kill 0' INT TERM EXIT

echo "Starting Metro (ai-start on $RCT_METRO_PORT)..."
npm run ai-start &

# The dev client can only connect once Metro is actually serving, so gate the
# launch on its /status endpoint rather than a fixed sleep. Give up gating
# after ~90s and launch anyway - Metro may just be slow on a cold module graph.
echo "Waiting for Metro on port $RCT_METRO_PORT..."
i=0
until curl -fsS "http://localhost:$RCT_METRO_PORT/status" 2>/dev/null | grep -q "packager-status:running"; do
  i=$((i + 1))
  if [ "$i" -ge 90 ]; then
    echo "Metro not confirmed after ${i}s; launching anyway."
    break
  fi
  sleep 1
done

# Build only when the app isn't already installed on this worktree's sim - a
# native rebuild is minutes; a warm install is instant.
if xcrun simctl listapps "$SIMULATOR_UDID" 2>/dev/null | grep -q "construction.reclaim"; then
  echo "App already installed on $SIMULATOR_UDID; skipping build."
else
  echo "App not installed on $SIMULATOR_UDID; building (npm run ai-build)..."
  npm run ai-build
fi

npm run ai-launch

echo "Metro is up and the app is launched. Metro logs stream below; Ctrl-C stops it."
echo "Backend: run 'make ai-dev' in a separate shell if you haven't already."
wait
