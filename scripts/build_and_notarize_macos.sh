#!/usr/bin/env bash
set -euo pipefail

# Local macOS Universal (.app) build, inside-out Developer ID signing,
# Apple Notarization, DMG packaging, and Gatekeeper quarantine verification.
#
# Modeled on ~/projects/apple-developer/templates/build_and_notarize.sh.
# Serves both as a fast local pre-release verification tool and as a fallback
# when GitHub Actions macOS runners experience capacity timeouts.
#
# Usage (ad-hoc local build + plist/lipo/otool/codesign check, no Apple upload):
#   SIGN_ID="-" ./scripts/build_and_notarize_macos.sh
#
# Usage (full Developer ID signed, notarized, stapled Eldamo-macOS.dmg + quarantine test):
#   SIGN_ID="Developer ID Application: Hussain Chinoy (RXEF4MXK8Y)" \
#   NOTARY_PROFILE="AC_NOTARY_PROFILE" \
#     ./scripts/build_and_notarize_macos.sh

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$REPO_ROOT"

WAILS="${WAILS:-$HOME/go/bin/wails}"
if ! command -v "$WAILS" >/dev/null 2>&1; then
  WAILS="$(command -v wails || true)"
fi
if [ -z "$WAILS" ]; then
  echo "ERROR: wails CLI not found. Install with: go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4" >&2
  exit 1
fi

WAILS_PLATFORM="${WAILS_PLATFORM:-darwin/universal}"
BUILD_TAGS="${BUILD_TAGS:-}"
SIGN_ID="${SIGN_ID:--}"
NOTARY_PROFILE="${NOTARY_PROFILE:-AC_NOTARY_PROFILE}"
VERIFY_QUARANTINE="${VERIFY_QUARANTINE:-1}"

APP_PATH="$REPO_ROOT/build/bin/Mithlond Reader for Eldamo.app"
BIN_PATH="$APP_PATH/Contents/MacOS/Eldamo"
PLIST_PATH="$APP_PATH/Contents/Info.plist"
ENTITLEMENTS="$REPO_ROOT/build/darwin/app.entitlements"
DMG_PATH="$REPO_ROOT/dist/Eldamo-macOS.dmg"

TMP_WORK="$(mktemp -d /tmp/eldamo-macos-release.XXXXXX)"
trap 'rm -rf "$TMP_WORK"' EXIT

if [ -n "$BUILD_TAGS" ]; then
  echo "==> Building Mithlond Reader for Eldamo ($WAILS_PLATFORM, tags=$BUILD_TAGS)..."
  "$WAILS" build -platform "$WAILS_PLATFORM" -tags "$BUILD_TAGS"
else
  echo "==> Building Mithlond Reader for Eldamo ($WAILS_PLATFORM)..."
  "$WAILS" build -platform "$WAILS_PLATFORM"
fi

echo "==> Validating rendered Info.plist..."
plutil -lint "$PLIST_PATH"
for key in CFBundleName CFBundleDisplayName CFBundleIdentifier CFBundleShortVersionString LSMinimumSystemVersion LSApplicationCategoryType NSHumanReadableCopyright; do
  val="$(/usr/libexec/PlistBuddy -c "Print :$key" "$PLIST_PATH" 2>/dev/null || true)"
  if [ -z "$val" ] || [[ "$val" == *"{{"* ]]; then
    echo "ERROR: Info.plist key '$key' is missing or unresolved: '$val'" >&2
    exit 1
  fi
  echo "    $key = $val"
done

echo "==> Checking architectures (lipo)..."
LIPO_OUT="$(lipo -info "$BIN_PATH")"
echo "    $LIPO_OUT"
if [ "$WAILS_PLATFORM" = "darwin/universal" ]; then
  echo "$LIPO_OUT" | grep -q "x86_64" || { echo "ERROR: Missing x86_64 slice" >&2; exit 1; }
  echo "$LIPO_OUT" | grep -q "arm64"  || { echo "ERROR: Missing arm64 slice" >&2; exit 1; }
fi

echo "==> Checking dynamic library portability (otool -L)..."
OTOOL_OUT="$(otool -L "$BIN_PATH")"
BAD_LINKS="$(echo "$OTOOL_OUT" | grep -E '^[[:space:]]+' | grep -E '(/opt/homebrew/|/usr/local/|/Users/)' || true)"
if [ -n "$BAD_LINKS" ]; then
  echo "ERROR: Non-portable dynamic library link detected:" >&2
  echo "$BAD_LINKS" >&2
  exit 1
fi
echo "    All linked libraries are Apple system frameworks / /usr/lib"

echo "==> Stripping extended attributes & signing inside-out (SIGN_ID=$SIGN_ID)..."
xattr -cr "$APP_PATH"

sign_item() {
  local item="$1"
  local ent="${2:-}"
  if [ "$SIGN_ID" = "-" ]; then
    if [ -n "$ent" ]; then
      codesign --force --options runtime --entitlements "$ent" --sign - "$item"
    else
      codesign --force --options runtime --sign - "$item"
    fi
  else
    if [ -n "$ent" ]; then
      codesign --force --options runtime --timestamp --entitlements "$ent" --sign "$SIGN_ID" "$item"
    else
      codesign --force --options runtime --timestamp --sign "$SIGN_ID" "$item"
    fi
  fi
}

if [ -d "$APP_PATH/Contents/Frameworks" ]; then
  find "$APP_PATH/Contents/Frameworks" -type f \( -name "*.dylib" -o -perm -111 \) | while IFS= read -r item; do
    sign_item "$item"
  done
fi
if [ -d "$APP_PATH/Contents/Helpers" ]; then
  find "$APP_PATH/Contents/Helpers" -type f -perm -111 | while IFS= read -r helper; do
    sign_item "$helper"
  done
fi
sign_item "$APP_PATH" "$ENTITLEMENTS"

echo "==> Verifying .app signature & entitlements..."
codesign --verify --deep --strict --verbose=2 "$APP_PATH"
codesign -d --entitlements - --xml "$APP_PATH"

if [ "$SIGN_ID" = "-" ]; then
  echo ""
  echo "✓ Ad-hoc local verification complete: $APP_PATH"
  echo "  For full Developer ID signing, notarization, and DMG packaging, run:"
  echo "    make release-macos"
  exit 0
fi

echo "==> Notarizing & stapling .app bundle (profile=$NOTARY_PROFILE)..."
APP_ZIP="$TMP_WORK/EldamoApp.zip"
ditto -c -k --keepParent "$APP_PATH" "$APP_ZIP"
xcrun notarytool submit "$APP_ZIP" --keychain-profile "$NOTARY_PROFILE" --wait
xcrun stapler staple "$APP_PATH"
xcrun stapler validate "$APP_PATH"
spctl --assess --type execute --verbose=4 "$APP_PATH"

echo "==> Packaging DMG -> $DMG_PATH..."
mkdir -p "$REPO_ROOT/dist"
rm -f "$DMG_PATH"
if command -v create-dmg >/dev/null 2>&1; then
  create-dmg \
    --volname "Mithlond Reader for Eldamo" \
    --volicon "$REPO_ROOT/build/appicon.png" \
    --window-pos 200 120 \
    --window-size 600 400 \
    --icon-size 100 \
    --icon "Mithlond Reader for Eldamo.app" 175 120 \
    --hide-extension "Mithlond Reader for Eldamo.app" \
    --app-drop-link 425 120 \
    "$DMG_PATH" \
    "$APP_PATH"
else
  echo "    create-dmg not found; falling back to hdiutil UDZO layout..."
  DMG_STAGE="$TMP_WORK/dmg-stage"
  mkdir -p "$DMG_STAGE"
  cp -R "$APP_PATH" "$DMG_STAGE/Mithlond Reader for Eldamo.app"
  ln -s /Applications "$DMG_STAGE/Applications"
  hdiutil create -volname "Mithlond Reader for Eldamo" -srcfolder "$DMG_STAGE" -ov -format UDZO "$DMG_PATH"
fi

echo "==> Signing, notarizing & stapling DMG..."
xattr -cr "$DMG_PATH"
codesign --force --timestamp --sign "$SIGN_ID" "$DMG_PATH"
codesign --verify --strict --verbose=2 "$DMG_PATH"
xcrun notarytool submit "$DMG_PATH" --keychain-profile "$NOTARY_PROFILE" --wait
xcrun stapler staple "$DMG_PATH"
xcrun stapler validate "$DMG_PATH"
spctl --assess --type open --context context:primary-signature --verbose=4 "$DMG_PATH"

if [ "$VERIFY_QUARANTINE" = "1" ]; then
  echo "==> Simulating Gatekeeper quarantine check on extracted .app..."
  QUAR_DIR="$TMP_WORK/quarantine-test"
  mkdir -p "$QUAR_DIR"
  cp -R "$APP_PATH" "$QUAR_DIR/Mithlond Reader for Eldamo.app"
  xattr -w com.apple.quarantine "0081;$(printf '%x' "$(date +%s)");Safari;" "$QUAR_DIR/Mithlond Reader for Eldamo.app"
  xcrun stapler validate "$QUAR_DIR/Mithlond Reader for Eldamo.app"
  spctl --assess --type execute --verbose=4 "$QUAR_DIR/Mithlond Reader for Eldamo.app"
  echo "    ✓ Quarantined .app accepted by Gatekeeper"
fi

echo ""
echo "✓ Signed, notarized & stapled macOS release ready:"
echo "    App: $APP_PATH"
echo "    DMG: $DMG_PATH ($(du -h "$DMG_PATH" | cut -f1))"
echo ""
echo "To upload to a GitHub release (fallback if CI macOS runner times out):"
echo "    gh release upload v<VERSION> dist/Eldamo-macOS.dmg --clobber"
