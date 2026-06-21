#!/usr/bin/env bash
set -euo pipefail

# CocoaPods (invoked by `expo prebuild`) crashes under Ruby's Unicode
# normalization if it doesn't see a UTF-8 locale. An interactive shell
# usually has this via .profile/.zprofile, but this script doesn't inherit
# that when run non-interactively (e.g. via `make`).
export LANG=en_US.UTF-8
export LC_ALL=en_US.UTF-8

MOBILE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$MOBILE_DIR"

ENV_FILE=".env.release.local"
if [[ ! -f "$ENV_FILE" ]]; then
  echo "Missing $ENV_FILE. Copy .env.release.local.example, fill in ASC_KEY_ID and ASC_ISSUER_ID, and try again." >&2
  exit 1
fi
# shellcheck disable=SC1090
source "$ENV_FILE"

if [[ -z "${ASC_KEY_ID:-}" || -z "${ASC_ISSUER_ID:-}" ]]; then
  echo "ASC_KEY_ID and ASC_ISSUER_ID must both be set in $ENV_FILE." >&2
  exit 1
fi

KEY_PATH="$HOME/.appstoreconnect/private_keys/AuthKey_${ASC_KEY_ID}.p8"
if [[ ! -f "$KEY_PATH" ]]; then
  echo "App Store Connect API key not found at $KEY_PATH." >&2
  exit 1
fi

# .env.local (gitignored dev overrides) takes precedence over .env.production
# in Expo's env loading regardless of NODE_ENV, so it must be out of the way
# for the entire prebuild+archive window or the build will embed dev config.
DEV_ENV_FILE=".env.local"
DEV_ENV_BACKUP=".env.release-bak.local"
restore_dev_env() {
  if [[ -f "$DEV_ENV_BACKUP" ]]; then
    mv "$DEV_ENV_BACKUP" "$DEV_ENV_FILE"
  fi
}
trap restore_dev_env EXIT INT TERM HUP

if [[ -f "$DEV_ENV_FILE" ]]; then
  mv "$DEV_ENV_FILE" "$DEV_ENV_BACKUP"
fi

ARCHIVE_PATH="build/Reclaim.xcarchive"
EXPORT_PATH="build/export"

# buildNumber is Apple's per-upload counter, unrelated to semver `version`
# (which you bump by hand). It must never repeat for this bundle ID, so we
# auto-increment it here and commit it immediately, rather than relying on
# someone to remember to commit it before the next release.
NEXT_BUILD="$(node -e "
const fs = require('fs');
const config = JSON.parse(fs.readFileSync('app.json', 'utf8'));
const next = parseInt(config.expo.ios.buildNumber, 10) + 1;
config.expo.ios.buildNumber = String(next);
fs.writeFileSync('app.json', JSON.stringify(config, null, 2) + '\n');
console.log(next);
")"
echo "Bumped ios.buildNumber to $NEXT_BUILD"
git commit -m "Bump iOS build number to $NEXT_BUILD" -- app.json

npx expo prebuild --clean

# Expo's generated project hardcodes CODE_SIGN_IDENTITY[sdk=iphoneos*] to
# "iPhone Developer" regardless of configuration, which forces a Development
# profile even for an Archive build. Stripped every run since prebuild
# --clean regenerates it. We then sign manually below rather than relying on
# Automatic signing's auto-provisioning, which has proven unreliable here:
# it kept trying to create a Development profile via the Apple API even with
# a valid App Store distribution profile already cached locally.
sed -i '' '/CODE_SIGN_IDENTITY\[sdk=iphoneos\*\]/d' ios/Reclaim.xcodeproj/project.pbxproj

xcodebuild archive \
  -workspace ios/Reclaim.xcworkspace \
  -scheme Reclaim \
  -configuration Release \
  -destination "generic/platform=iOS" \
  -archivePath "$ARCHIVE_PATH" \
  CODE_SIGN_STYLE=Manual \
  CODE_SIGN_IDENTITY="Apple Distribution" \
  "PROVISIONING_PROFILE_SPECIFIER=Reclaim Distribution" \
  DEVELOPMENT_TEAM=7W856YN646

xcodebuild -exportArchive \
  -archivePath "$ARCHIVE_PATH" \
  -exportPath "$EXPORT_PATH" \
  -exportOptionsPlist scripts/ExportOptions.plist \
  -authenticationKeyPath "$KEY_PATH" \
  -authenticationKeyID "$ASC_KEY_ID" \
  -authenticationKeyIssuerID "$ASC_ISSUER_ID"

echo "Uploaded to App Store Connect. Check TestFlight processing status there."
