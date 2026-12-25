# Pinball Dreams v0.1.1

Second beta of the native port of the DOS versions of Pinball Dreams.

- **Android.** Touch controls, gamepads and import of your own copy, the GOG
  installer included. Android 8.1 or later.
- **The whole table.** `V` switches between the scrolling view and the whole
  table at once.
- **Pause when you switch away.** If the system closes the app meanwhile, the
  game is there at the next launch.
- **High scores are saved as soon as they are entered**, no longer only when
  you leave the table.
- **Fixed:** a flipper could stay up after switching windows or losing the
  gamepad, and a key held while a table started stayed down in the menu.
- **Less work per frame.** Drawing takes less than half the time.
- **A single `pinballdreams.exe`** beside the Windows archive.

No game files are included. You need your own copy of the game.

The Mac app is ad-hoc signed and not notarized, so macOS asks before the first
start. On Linux make the AppImage executable and run it, or unpack
the `tar.xz` and run `./AppRun`.

This is a beta. The Android app is new, and the Windows build has had little
testing on physical machines.
