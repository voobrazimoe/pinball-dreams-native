#!/bin/sh
# Starts the app without a game on the connected device or emulator: the first
# screen comes up, survives rotation, input and the home key, and nothing crashes.
set -eu
apk=$1
package=io.github.voobrazimoe.pinballdreams
adb install -r "$apk"
adb shell settings put system accelerometer_rotation 0
adb shell settings put global hide_error_dialogs 1
adb shell settings put secure immersive_mode_confirmations confirmed
adb shell wm user-rotation lock 0
adb shell input keyevent KEYCODE_WAKEUP
adb shell wm dismiss-keyguard

log() { adb logcat -d -v brief -s PinballDreams:I AndroidRuntime:E libc:F DEBUG:F '*:S'; }
wait_for() {
    n=0
    until log | grep -q "$1"; do
        n=$((n + 1))
        if [ "$n" -ge 60 ]; then
            echo "timed out waiting for: $1" >&2
            log >&2
            adb logcat -d | tail -150 >&2
            exit 1
        fi
        sleep 1
    done
    echo "ok: $1"
}

adb logcat -c
adb shell am start -W -n "$package/.PinballActivity" --ez PF_DIAGNOSTICS true
wait_for A1_FRAME_PRESENTED
wait_for A2_SHELL_NO_DATA
wait_for 'A3_INPUT_STATE resumed=1 focused=1'
pid=$(adb shell pidof "$package" | tr -d '\r')
test -n "$pid"
adb logcat -c
adb shell wm user-rotation lock 1
wait_for 'A1_VIEWPORT.*orientation=landscape'
adb shell wm user-rotation lock 0
wait_for 'A1_VIEWPORT.*orientation=portrait'
adb shell input keyevent KEYCODE_F1 KEYCODE_ENTER KEYCODE_SHIFT_LEFT KEYCODE_SPACE
adb shell input swipe 500 1200 500 600 200
adb logcat -c
adb shell input keyevent KEYCODE_HOME
wait_for A1_ACTIVITY_PAUSED
adb logcat -c
adb shell am start -W -n "$package/.PinballActivity" --ez PF_DIAGNOSTICS true
wait_for 'A3_INPUT_STATE resumed=1 focused=1'
test "$pid" = "$(adb shell pidof "$package" | tr -d '\r')"
if log | grep -E 'ERROR|FATAL|Fatal signal|UnsatisfiedLinkError'; then exit 1; fi
echo 'OK: first screen, rotation, input and background'
