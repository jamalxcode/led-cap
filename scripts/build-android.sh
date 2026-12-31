#!/bin/sh
# Builds the Android app: dist/LEDCap.apk (release build, signed with the key kept outside the repo).
# Needs: Go, gomobile (go install golang.org/x/mobile/cmd/gomobile@latest), JDK 17,
# Android SDK (platform 35) and NDK, Gradle.
set -eu
cd "$(dirname "$0")/.."
export ANDROID_HOME="${ANDROID_HOME:-$HOME/Library/Android/sdk}"
if [ -z "${ANDROID_NDK_HOME:-}" ]; then
  ANDROID_NDK_HOME="$(ls -d "$ANDROID_HOME"/ndk/* | sort -V | tail -1)"
  export ANDROID_NDK_HOME
fi
if [ -z "${JAVA_HOME:-}" ] && [ -d /opt/homebrew/opt/openjdk@17 ]; then
  export JAVA_HOME=/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home
fi
export PATH="$(go env GOPATH)/bin:$PATH"

mkdir -p android/app/libs dist
echo "Building the Go core (gomobile)…"
gomobile bind -target=android/arm64,android/arm,android/amd64 -androidapi 31 \
  -javapkg com.jamalxcode.ledcap.core -o android/app/libs/ledcap.aar ./mobile
[ -f android/local.properties ] || printf 'sdk.dir=%s\n' "$ANDROID_HOME" > android/local.properties
echo "Building the app (Gradle)…"
# Phones only accept an update signed with the key of the version they have. That
# key began as this Mac's debug key; keep our own copy, because Android's tools
# may replace theirs. BACK THIS FILE UP: without it, nobody can update.
KEYDIR="$HOME/Library/Application Support/LED Cap signing"
KEY="$KEYDIR/ledcap.keystore"
CERT=03ac022184cb2df4e5378bcf87d9bf58ab5d57a86dfd980e575ec7c819954098 # SHA-256 of the published certificate
if [ ! -f "$KEY" ]; then
  mkdir -p "$KEYDIR"
  chmod 700 "$KEYDIR"
  cp "$HOME/.android/debug.keystore" "$KEY"
  chmod 600 "$KEY"
  echo "Kept a copy of the signing key in $KEY"
fi
(cd android && gradle --quiet assembleRelease "-PledcapKeystore=$KEY" ${LEDCAP_VERSION:+-PledcapVersion=$LEDCAP_VERSION})
APK=android/app/build/outputs/apk/release/app-release.apk
APKSIGNER="$(ls -d "$ANDROID_HOME"/build-tools/* | sort -V | tail -1)/apksigner"
if ! "$APKSIGNER" verify --print-certs "$APK" | grep -q "SHA-256 digest: $CERT"; then
  echo "The APK isn't signed with the published key, so phones would refuse to update. Not copied to dist/." >&2
  exit 1
fi
cp "$APK" dist/LEDCap.apk
# The checksum is what "Check for updates" verifies the download against.
(cd dist && shasum -a 256 LEDCap.apk > LEDCap.apk.sha256)
echo "Built dist/LEDCap.apk $(tr -d ' \n' < VERSION) and its .sha256"
