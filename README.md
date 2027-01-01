# Pinball Dreams Native

**English** | [Русский](README.ru.md)

Native beta reimplementation of the DOS versions of **Pinball Dreams** for modern Windows, Linux, macOS and Android. A sister project of [Pinball Fantasies Native](https://github.com/voobrazimoe/pinball-fantasies-native).

> **Important:** no game files are included. You need your own legally obtained DOS copy: Pinball Dreams, Pinball Dreams II or Pinball Dreams Deluxe (the GOG release works).

<p align="center">
  <img src="docs/screenshots/ignition.png" alt="Ignition" width="24%">
  <img src="docs/screenshots/steel-wheel.png" alt="Steel Wheel" width="24%">
  <img src="docs/screenshots/beat-box.png" alt="Beat Box" width="24%">
  <img src="docs/screenshots/nightmare.png" alt="Nightmare" width="24%">
  <img src="docs/screenshots/neptune.png" alt="Neptune" width="24%">
  <img src="docs/screenshots/safari.png" alt="Safari" width="24%">
  <img src="docs/screenshots/robot-warriors.png" alt="Revenge of the Robot Warriors" width="24%">
  <img src="docs/screenshots/stall-turn.png" alt="Stall Turn" width="24%">
</p>

<p align="center">
  <img src="docs/screenshots/deluxe-menu.png" alt="The Deluxe menu" width="62%">
  <img src="docs/screenshots/scrolling-beat-box.png" alt="Beat Box in the scrolling view" width="35%">
</p>

<p align="center"><sub>All eight tables in the whole-table view, the Deluxe menu and the original scrolling view.</sub></p>

## Quick start

1. Download the build for your system from the [releases page](https://github.com/voobrazimoe/pinball-dreams-native/releases):
   - **Windows:** `PinballDreams-Windows-x64.zip`, or the single `pinballdreams.exe`
   - **Linux:** `PinballDreams-x86_64.AppImage` or `PinballDreams-Linux-x64.tar.xz`
   - **macOS** (Apple Silicon and Intel): `PinballDreams-macOS-universal.zip`
   - **Android** 8.1 or later: `PinballDreams-android.apk`
2. Start it and choose the folder with your copy of the game, or the GOG installer.
3. The files are checked and copied into the app's own storage. Your originals are never changed, and the question does not come back.

Three editions are supported:

| Edition | What to choose | Tables |
|---|---|---|
| Pinball Dreams (DOS) | the folder with `PD.EXE` | Ignition, Steel Wheel, Beat Box, Nightmare |
| Pinball Dreams II (DOS) | the folder with `PD2.EXE` | Neptune, Safari, Revenge of the Robot Warriors, Stall Turn |
| Pinball Dreams Deluxe | the GOG installer `setup_….exe` (no need to run it), the GOG installation with `game.gog`, a CD image or the CD folder with `DELUXE`, `DREAMS1` and `DREAMS2` | all eight |

A folder above the game works too. What counts is the game data, not the release: the table data inside `PD.EXE` and `PD2.EXE` is checked, the rest of the program may differ. See [DOS editions](docs/standalone.md).

## Features

- All eight tables with their original rules, physics, music and high scores.
- The original table selectors and openings, plus the Deluxe menu with its options screen and pinball history browser.
- Native builds for Windows, Linux, macOS and Android, no emulator.
- Gamepads, mouse plunger and touch controls.
- The whole table at once, or the original's scrolling view.
- The game pauses when you switch away. If the system closes the app meanwhile, the game is there at the next launch.
- CRT profiles (`LOTTES`, `HYLLIAN`, `PI`) and remembered fullscreen.
- 320×200 view or the taller 320×350 view, on every edition.
- 1 to 4 players, as in the original.

## Controls

In the table selector:

| Key | Action |
|---|---|
| `F1`–`F4` (`F1`–`F8` in Deluxe) | Select a table |
| `Space` | Switch between the tables and the high scores (DOS editions) |
| `F9` | Pinball history (Deluxe) |
| `F10` | Options |
| `Esc` | Quit |

The Deluxe menu also works with the mouse: move the pointer to the top or bottom edge to scroll, click to choose.

On a table:

| Key | Action |
|---|---|
| `F1`–`F4` | Start a game with 1–4 players |
| `Enter` | Start a one-player game |
| `Down Arrow` | Hold to pull the plunger, release to launch |
| Left/right `Shift`, `Ctrl`, `Alt` (`Option` on macOS) | Left/right flippers |
| `Space` | Nudge; repeated nudges can tilt |
| `P` | Pause |
| `M` | Cycle music modes: music and jingles, jingles, effects only |
| `S` | Cycle CRT profiles |
| `V` | Whole table or scrolling view |
| `H` | Softer stereo for headphones, on or off |
| `Alt+Enter` (Windows/Linux) | Toggle borderless fullscreen |
| `Option+Return`, `Command+F` or View → Toggle Full Screen (macOS) | Toggle native fullscreen |
| `Esc` | Back to the attract mode; there `Esc` and `Y` return to the selector |

While a ball waits in the lane, pull the mouse back to pull the plunger; click or push it forward to launch.

On macOS, `F1`–`F10` control brightness and volume unless `Fn` is held, so the digit keys `1`–`9` and `0` do the same as `F1`–`F10`. `Z` / `/` and Left / Right Arrow are alternate flipper keys. If your Mac reports the Shift sides reversed, enable **View → Swap Left/Right Shift**.

On a gamepad, shoulders and triggers work the flippers, A or D-pad down the plunger, B or Y nudges, Start begins a one-player game and Back is `Esc`.

## Options

`F10` in the selector opens the options: 3 or 5 balls, table angle, music, resolution and CRT profile. `HIGH` angle makes the ball fall faster; `LOW` is the original default. Deluxe keeps its own options screen, with color or mono and its key bindings, and adds the CRT profile.

CRT runs on the GPU: OpenGL on Windows and Linux, Metal on macOS. Where it is not available, the picture is shown plain.

`ROTATE` (the `Turn` button in Deluxe) turns the picture by 90 degrees for a monitor on its side while the desktop stays wide, on Windows, Linux and macOS. Turning it on shows the whole table, and turning it off gives the earlier view back. If the system itself shows the desktop upright, leave it off.

`HEADPHONES` (the button with the headphones in Deluxe) softens the stereo for headphones: some of the low tones of each side also reach the other ear, as with speakers. It is off by default, and `H` switches it during a game.

Each DOS edition keeps its own scores and options.

## Android

The app asks for a folder with the game or the GOG installer, copies what it needs to its own storage and leaves the originals alone. It holds one edition at a time.

An upright screen shows the whole table; on its side the table scrolls as in the original. The flippers are the left and right sides of the screen, and the plunger strip pulls while a finger holds it. Touch controls hide while a gamepad or keyboard is in use.

## More than one edition

**macOS:** hold `Option` while the app starts to choose another edition. Earlier imports stay.

**Windows and Linux:** the start dialog imports one edition. For another one, pass its folder on each launch:

```text
pinballdreams.exe -data-dir "D:\Games\Pinball Dreams 2"
```

```sh
./pinballdreams -data-dir "/path/to/Pinball Dreams 2"
```

The game files can also stay in a `game` folder beside the program.

## Where files go

- **Windows and Linux:** imported files, settings and high scores go to `userdata/` beside the program, or to your user configuration folder if that place is not writable.
- **Android:** the app's private storage. Uninstalling the app removes the game and the scores.
- **macOS:** `~/Library/Application Support/Pinball Dreams/`, with the imported game in `Data` (`Data-DOS1`, `Data-DOS2` for the DOS editions) and scores and settings in `State`.

macOS 13 or later is required. The Mac app is ad-hoc signed and not notarized. The Linux package brings its own SDL2: make the AppImage executable and run it, or unpack the `tar.xz` and run `./AppRun`.

## What is implemented

The table rules, ball physics, flippers, lamps, score panel, attract mode, pause and high score entry are written by hand in Go, and so are the selectors, the Deluxe menu and the openings. They were checked against the original programs routine by routine and frame by frame.

This is not DOSBox and not a wrapper around the original executable. The original files are read as data; their x86 code is never executed.

Some things differ from the PC original on purpose: a new ball comes without the long pause, `M` switches the music, `V` shows the whole table, `Enter` starts a game, and the mouse works the plunger. See [changes from the original](docs/changes-from-original.md).

Tracker music and effects are mixed as 48 kHz stereo, with voices 0 and 3 on the left and 1 and 2 on the right, following the Amiga channel layout.

## Beta limitations

- The Amiga version is not playable. The [Amiga importer](docs/amiga-import.md) only exports its music and graphics for viewing.

## Build and documentation

Building needs Go and Python 3, plus the Xcode command line tools on macOS or the SDL2 development files on Linux. No game files are needed.

- [Build and verification](docs/recomp.md)
- [Architecture](docs/architecture.md) and [Android](docs/android.md)
- [DOS editions and tests](docs/standalone.md)
- [Changes from the original](docs/changes-from-original.md)
- [Table mechanics](docs/mechanics.md) and [table rules](docs/table-scripts.md)
- [Data file formats](docs/formats.md)
- [Deluxe menu](docs/menu.md)
- [Disassembly](docs/disassembly.md) and the [reference oracle](docs/oracle.md)

## License and game data

Native code and project-authored material are released under the [MIT License](LICENSE), copyright (c) 2026 voobrazimoe.

Pinball Dreams itself is not relicensed. The original game's data, artwork, music and trademarks are not covered by the MIT license, and this project claims no ownership of them.
