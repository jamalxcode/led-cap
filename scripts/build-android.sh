#!/bin/sh
# Builds the Android app: dist/LEDCap.apk (debug-signed, for installing on your own phone).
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
(cd android && gradle --quiet assembleDebug)
cp android/app/build/outputs/apk/debug/app-debug.apk dist/LEDCap.apk
echo "Built dist/LEDCap.apk"
