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

ARCHIVE_PATH="build/Reclaim.xcarchive"
EXPORT_PATH="build/export"

# buildNumber is Apple's per-upload counter, unrelated to semver `version`
# (which you bump by hand). It must never repeat for this bundle ID, so we
# derive it from the UTC clock: strictly increasing, and no state to keep.
#
# It is deliberately NOT committed. The value in app.json is a placeholder —
# release metadata, not source. Committing it here created a local-only
# commit on main, which never gets pushed (pushing main deploys to prod), so
# the next `git pull`/reset flattened it back into an uncommitted app.json.
BUILD_NUMBER="$(date -u +%y%m%d%H%M)"

# Captured before the build rather than read back at upload time, so the
# revision reported at the end is the one that was actually built even if HEAD
# moves during the archive.
SOURCE_REVISION="$(git rev-parse --short HEAD)"

# prebuild bakes CFBundleVersion into ios/Reclaim/Info.plist as a literal, so
# the value has to be in app.json before prebuild runs — an xcodebuild-level
# CURRENT_PROJECT_VERSION override is ignored (nothing references it). We
# restore app.json from a copy rather than `git checkout`, so a working tree
# that was already dirty comes back as it was.
APP_JSON_BACKUP_PATH="$(mktemp)"
cp app.json "$APP_JSON_BACKUP_PATH"
restore_app_json() {
  if [[ -f "$APP_JSON_BACKUP_PATH" ]]; then
    cp "$APP_JSON_BACKUP_PATH" app.json
    rm -f "$APP_JSON_BACKUP_PATH"
  fi
}
trap restore_app_json EXIT INT TERM HUP

node -e "
const fs = require('fs');
const config = JSON.parse(fs.readFileSync('app.json', 'utf8'));
config.expo.ios.buildNumber = process.argv[1];
fs.writeFileSync('app.json', JSON.stringify(config, null, 2) + '\n');
" "$BUILD_NUMBER"
echo "Building ios.buildNumber $BUILD_NUMBER (app.json is restored on exit)"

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

echo "Uploaded build $BUILD_NUMBER (source $SOURCE_REVISION) to App Store Connect."
echo "Check TestFlight processing status there."
