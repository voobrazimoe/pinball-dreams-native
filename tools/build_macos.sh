#!/bin/bash
# Private build of Pinball Dreams for macOS from your own copy of the game:
# the game code is translated into Go (docs/recomp.md), so the app must not
# be shared. Usage: tools/build_macos.sh GAME_DIR [universal|arm64|x86_64]
# The default, universal, runs natively on Apple Silicon and Intel Macs.
# GAME_DIR holds DREAMS1 and DREAMS2. Needs Xcode command line tools, Go,
# python3 with capstone (pip3 install capstone).
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(uname -s)" = Darwin
game=${1:?Usage: tools/build_macos.sh GAME_DIR [universal|arm64|x86_64]}
target=${2:-universal}
case "$target" in
    universal) archs=(arm64 x86_64) ;;
    arm64|x86_64) archs=("$target") ;;
    *) echo 'target: universal, arm64 or x86_64' >&2; exit 2 ;;
esac
find_ci() { find "$1" -maxdepth 1 -iname "$2" | head -1; }
d1=$(find_ci "$game" DREAMS1); d2=$(find_ci "$game" DREAMS2)
python3 tools/x86go.py "$(find_ci "$d1" PD.EXE)" pd build/gen/pd --hook wait_vsync,wait_vsync+13
python3 tools/x86go.py "$(find_ci "$d2" PD2.EXE)" pd2 build/gen/pd2 --hook wait_vsync,wait_vsync+13
dx=$(find_ci "$game" DELUXE)
python3 tools/x86go.py "$(find_ci "$dx" DDPCMAIN.EXE)" menu build/gen/menu --hook wait_frame,wait_frame+14,wait_keys_released+B,wait_key_down+B
python3 tools/x86go.py "$(find_ci "$dx" DDPCINTR.EXE)" intro build/gen/intro --hook wait_retrace+22
gofmt -w build/gen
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
        go build -tags recomp -trimpath -buildmode=c-archive -o "$build/libpdengine-$arch.a" ./cmd/pdengine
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
lipo -create "${binaries[@]}" -output "$app/Contents/MacOS/pinballdreams"
codesign --force --sign - "$app"
# ditto keeps the bundle intact (no ._ files) for copying to another Mac.
zip="$build/Pinball Dreams.zip"
rm -f "$zip"
ditto -c -k --keepParent "$app" "$zip"
echo "built $app and $zip (private: they hold the translated game code)"
