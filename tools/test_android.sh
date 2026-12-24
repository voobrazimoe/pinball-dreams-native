#!/bin/sh
# Tests of the Android app that need neither a device nor the game.
set -eu
cd "$(dirname "$0")/.."
trilogy=github.com/voobrazimoe/pinball-fantasies-native/trilogy
test "$(go env GOWORK)" != "" && test "$(go env GOWORK)" != off || go mod download "$trilogy"
shared=$(go list -m -f '{{.Dir}}' "$trilogy")/hosts/android/java/io/github/voobrazimoe/trilogy
own=hosts/android/app/src/main/java/io/github/voobrazimoe/trilogy
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT HUP INT TERM
javac -d "$scratch" "$shared/Game.java" "$shared/SemanticUi.java" "$shared/Controls.java" "$shared/InteractionGeometry.java" \
    "$own/DreamsGame.java" "$own/PickedGame.java" hosts/android/tests/PickedGameTest.java
java -cp "$scratch" io.github.voobrazimoe.trilogy.PickedGameTest
