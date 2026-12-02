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

# Validate private sign-in configuration before starting any services.
if [ "${SKIP_SIGN_IN:-}" != "1" ] && [ "${SKIP_SIGN_IN:-}" != "true" ] && command -v maestro >/dev/null 2>&1; then
  : "${EMAIL:?Set EMAIL in mobile/.env.development or SKIP_SIGN_IN=1}"
  : "${PASSWORD:?Set PASSWORD in mobile/.env.development or SKIP_SIGN_IN=1}"
fi

# If Metro is already serving on this worktree's port, reuse it instead of
# starting a second instance that would fail to bind or fight for the port.
if curl -fsS "http://localhost:$RCT_METRO_PORT/status" 2>/dev/null | grep -q "packager-status:running"; then
  METRO_ALREADY_RUNNING=1
  echo "Metro already running on port $RCT_METRO_PORT; reusing it."
else
  METRO_ALREADY_RUNNING=0

  # SIGINT/SIGTERM (Ctrl-C) and any exit kill the whole process group, stopping
  # Metro along with the script. Only install this trap when we started Metro;
  # if we're reusing an existing Metro we must not tear it down on exit.
  trap 'kill 0' INT TERM EXIT

  echo "Starting Metro (ai-start on $RCT_METRO_PORT)..."
  npm run ai-start &
fi

# The dev client can only connect once Metro is actually serving, so gate the
# launch on its /status endpoint rather than a fixed sleep. Give up gating
# after ~90s and launch anyway - Metro may just be slow on a cold module graph.
if [ "$METRO_ALREADY_RUNNING" -eq 0 ]; then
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
fi

# Build only when the app isn't already installed on this worktree's sim - a
# native rebuild is minutes; a warm install is instant.
if xcrun simctl listapps "$SIMULATOR_UDID" 2>/dev/null | grep -q "construction.reclaim"; then
  echo "App already installed on $SIMULATOR_UDID; skipping build."
else
  echo "App not installed on $SIMULATOR_UDID; building (npm run ai-build)..."
  npm run ai-build
fi

npm run ai-launch

# Run the Maestro sign-in flow so the app ends the cold start signed in.
# The flow assumes a signed-out state (fresh install or after sign-out); if the
# app is already signed in, Maestro fails at the Email tap. Set SKIP_SIGN_IN=1
# to skip this step. Supply EMAIL/PASSWORD in the ignored .env.development file.
if [ "${SKIP_SIGN_IN:-}" != "1" ] && [ "${SKIP_SIGN_IN:-}" != "true" ]; then
  if command -v maestro >/dev/null 2>&1; then
    echo "Running Maestro sign-in flow..."
    maestro --device "$SIMULATOR_UDID" test maestro/sign-in.yaml \
      -e "EMAIL=$EMAIL" -e "PASSWORD=$PASSWORD"
  else
    echo "Maestro not found; skipping automated sign-in."
    echo "Install Maestro or sign in manually. Set SKIP_SIGN_IN=1 to suppress this message."
  fi
fi

if [ "$METRO_ALREADY_RUNNING" -eq 1 ]; then
  echo "Metro was already running on port $RCT_METRO_PORT; launch and sign-in complete."
else
  echo "Metro is up and the app is launched. Metro logs stream below; Ctrl-C stops it."
  echo "Backend: run 'make ai-dev' in a separate shell if you haven't already."
  wait
fi
