#!/bin/sh
# Launch the dev-client app on this worktree's simulator, pinned to this
# worktree's Metro. Replaces `expo run:ios`'s built-in launch step, which can
# open the deep link on the wrong booted simulator and then exit 0 — taking
# its embedded Metro down with it. Reads SIMULATOR_UDID and RCT_METRO_PORT
# from .env.development so every worktree launches its own pairing.
#
# Prereqs: app built/installed on the sim (npm run ai-build) and Metro running
# on RCT_METRO_PORT (npm run ai-start).
set -eu
cd "$(dirname "$0")/.."
set -a; . ./.env.development; set +a

xcrun simctl bootstatus "$SIMULATOR_UDID" -b
xcrun simctl launch "$SIMULATOR_UDID" construction.reclaim
sleep 1
xcrun simctl openurl "$SIMULATOR_UDID" \
  "exp+reclaim://expo-development-client/?url=http%3A%2F%2Flocalhost%3A${RCT_METRO_PORT}"
echo "Launched on $SIMULATOR_UDID -> Metro localhost:${RCT_METRO_PORT}"
echo "If the sim shows an 'Open in Reclaim?' dialog, confirm it (first launch only)."
