#!/bin/bash
# Usage: tools/build_macos.sh [universal|arm64|x86_64]
# Only Xcode command line tools, Go and Python 3 are needed.
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(uname -s)" = Darwin
# Older invocations supplied a game directory first. Never read it.
case "${1:-}" in
    ""|universal|arm64|x86_64) target=${1:-universal} ;;
    */*|.|..) target=${2:-universal} ;;
    *) if [[ $# -eq 2 || -d "$1" ]]; then target=${2:-universal}; else target=$1; fi ;;
esac
case "$target" in
    universal) archs=(arm64 x86_64) ;;
    arm64|x86_64) archs=("$target") ;;
    *) echo 'target: universal, arm64 or x86_64' >&2; exit 2 ;;
esac
ports=$(go run tools/listports.go)
for pkg in pd pd2; do
    python3 tools/x86go.py --bindings "$pkg" "build/gen/$pkg" "$ports"
done
gofmt -w build/gen/{pd,pd2}/native.go
build=build/macos-$target
mkdir -p "$build"
# The host, like the engine ABI, is shared with Pinball Fantasies (trilogy module).
trilogy=github.com/voobrazimoe/pinball-fantasies-native/trilogy
go mod download "$trilogy"
shared=$(go list -m -f '{{.Dir}}' "$trilogy")
test -n "$shared" || { echo "trilogy module not found" >&2; exit 1; }
shared=$shared/hosts/macos
export CC="$(xcrun --find clang)"
export MACOSX_DEPLOYMENT_TARGET=13.0
sdk=$(xcrun --sdk macosx --show-sdk-path)
export SDKROOT="$sdk"
objc=(-fobjc-arc -fblocks -framework AppKit -framework AudioToolbox -framework CoreAudio -framework IOKit -framework Security -framework CoreFoundation -framework CoreGraphics -framework QuartzCore -framework Metal -framework CoreVideo -framework GameController)
binaries=()
for arch in "${archs[@]}"; do
    case "$arch" in arm64) goarch=arm64 ;; x86_64) goarch=amd64 ;; esac
    flags="-isysroot $sdk -arch $arch -mmacosx-version-min=13.0"
    GOOS=darwin GOARCH="$goarch" CGO_ENABLED=1 CGO_CFLAGS="$flags" CGO_LDFLAGS="$flags" \
        go build -tags recomp,pdnative -trimpath -buildmode=c-archive -o "$build/libpdengine-$arch.a" ./cmd/pdengine
    "$CC" -arch "$arch" -isysroot "$sdk" -mmacosx-version-min=13.0 -Wall -Wextra -O2 "${objc[@]}" \
        -Ihosts/macos -I"$shared" "$shared/main.m" "$shared/gamepad.m" "$shared/frame_view.m" hosts/macos/storage.m \
        "$shared/audio_host.m" "$shared/native_input.m" "$shared/host_logic.c" "$build/libpdengine-$arch.a" \
        -o "$build/pinballdreams-$arch"
    binaries+=("$build/pinballdreams-$arch")
done
app="$build/Pinball Dreams.app"
rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp hosts/macos/Info.plist "$app/Contents/Info.plist"
/usr/libexec/PlistBuddy -c "Add :PFHostBuild string $(git rev-parse --short HEAD)" "$app/Contents/Info.plist"
/usr/libexec/PlistBuddy -c "Add :PFHostArchitecture string $target" "$app/Contents/Info.plist"
cp art/app-icon/pd-icon.icns "$app/Contents/Resources/"
cp LICENSE "$app/Contents/Resources/LICENSE.txt"
cp packaging/notices/Go-modules.txt "$app/Contents/Resources/"
cp "$(go env GOROOT)/LICENSE" "$app/Contents/Resources/Go-LICENSE.txt"
lipo -create "${binaries[@]}" -output "$app/Contents/MacOS/pinballdreams"
codesign --force --sign - "$app"
# ditto keeps the bundle intact (no ._ files) for copying to another Mac.
zip="$build/Pinball Dreams.zip"
rm -f "$zip"
ditto -c -k --keepParent "$app" "$zip"
echo "built $app and $zip"
