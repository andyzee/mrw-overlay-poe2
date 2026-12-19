#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
if [ "$(uname -sm)" != 'Darwin arm64' ]; then
    echo "Build on an Apple Silicon Mac with Go, Node.js and Xcode Command Line Tools installed." >&2
    exit 1
fi
(cd frontend && npm ci --no-audit && npm run build)
bundle="bin/MrW Overlay.app"
mkdir -p "$bundle/Contents/MacOS"
cp build/darwin/Info.plist "$bundle/Contents/Info.plist"
MACOSX_DEPLOYMENT_TARGET=13.0 CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 go build -trimpath -tags production -o "$bundle/Contents/MacOS/poe2filter" .
codesign --force --sign - "$bundle"
