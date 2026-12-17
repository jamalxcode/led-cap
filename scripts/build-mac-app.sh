#!/bin/sh
# Builds "LED Cap.app" for this Mac. Usage: scripts/build-mac-app.sh [--install]
#   --install  also copies it to ~/Applications
set -eu
cd "$(dirname "$0")/.."
APP="dist/LED Cap.app"
VERSION=$(tr -d ' \n' < VERSION)
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
CGO_ENABLED=1 go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "$APP/Contents/MacOS/ledcap" ./cmd/ledcap
cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>LED Cap</string>
  <key>CFBundleDisplayName</key><string>LED Cap</string>
  <key>CFBundleIdentifier</key><string>com.jamalxcode.ledcap</string>
  <key>CFBundleExecutable</key><string>ledcap</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>$VERSION</string>
  <key>CFBundleVersion</key><string>$VERSION</string>
  <key>LSMinimumSystemVersion</key><string>12.0</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>NSBluetoothAlwaysUsageDescription</key><string>LED Cap uses Bluetooth to send your text to your LED cap. Nothing is sent anywhere else.</string>
</dict>
</plist>
PLIST
codesign --force --deep --sign - "$APP"
# The zip and its checksum are what Help > Check for Updates downloads.
rm -f dist/LEDCap-mac.zip dist/LEDCap-mac.zip.sha256
ditto -c -k --keepParent "$APP" dist/LEDCap-mac.zip
(cd dist && shasum -a 256 LEDCap-mac.zip > LEDCap-mac.zip.sha256)
echo "Built $APP $VERSION, dist/LEDCap-mac.zip and its .sha256"
if [ "${1:-}" = "--install" ]; then
  mkdir -p "$HOME/Applications"
  rm -rf "$HOME/Applications/LED Cap.app"
  cp -R "$APP" "$HOME/Applications/"
  echo "Installed to ~/Applications/LED Cap.app"
fi
