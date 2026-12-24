# Android

`hosts/android` is the app: Android 8.1 or later, arm64-v8a and x86_64. The
activity, OpenGL and audio host, touch controls, settings and import are
shared with the other games and come from `trilogy/hosts/android` of the
pinned `trilogy` module. The app's own files are Dreams' names and colors
(`DreamsGame`), the names of its files (`DreamsHost`), the icon and the
manifest.

## Import

The first screen takes a folder or a GOG installer. Java copies the files that
can belong to the game to private storage and calls `pf_import`, the importer
of the desktop versions, which finds the game and checks its data. The copy is
then removed. One edition is imported at a time.

## Picture and controls

- Portrait shows the whole table, 320x536 with the panel on top. The game
  still runs its own scrolling; only the picture differs. Landscape shows the
  original's scrolled part.
- The Deluxe menu takes a tap as a click and a drag as scrolling. The DOS
  editions have a keyboard selector, so the app puts cards over it.
- The plunger strip pulls while a finger holds it.
- With a gamepad the D-pad moves and A selects. In the DOS selector A, B, X
  and Y start the four tables and Start opens the settings.

## Building

With JDK 17, Go, Gradle 9.6, the Android SDK (platform 36, CMake 3.22.1) and
NDK 28.2.13676358:

    ANDROID_NDK_HOME=... tools/build_android_engine.sh
    gradle -p hosts/android :app:assembleDebug

`tools/test_android.sh` runs the tests that need no device and
`tools/smoke_android.sh APK` starts the app without a game on a connected
device. `.github/workflows/android.yml` does all of it. It signs a release
build when the repository has the secrets `ANDROID_KEYSTORE_BASE64`,
`ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS` and `ANDROID_KEY_PASSWORD`;
otherwise the APK is the debug build, whose key changes with every run, so one
build does not install over another.
