# Where things are

The hosts (windows, sound output, gamepads, CRT shader, fullscreen, import
dialog) come from the shared `trilogy` module of pinball-fantasies-native.
They drive `internal/engine` through `hostabi.Core`. The engine runs one
program at a time, a selector or a table, and hands frames and sound back.

| Layer | Package |
| --- | --- |
| Apps | `cmd/pinballdreams` (Windows, Linux), `cmd/pdengine` (library for the macOS and Android hosts), `hosts/android` ([android.md](android.md)) |
| Engine for the hosts | `internal/engine` |
| Table rules and physics | `internal/port` |
| Deluxe menu | `internal/deluxe` |
| Generated table layouts as programs | `internal/tables` |
| DOS services the programs call | `internal/dos`, `internal/vga`, `internal/x86` |
| Game data | `internal/install` (import), `internal/assets`, `internal/gamedata`, `internal/fli` |
| Options record and settings.ini | `internal/options` |

## Where to change a feature

| Feature | File |
| --- | --- |
| Keys, flippers, nudge, mouse plunger, gamepad buttons | `internal/engine/input.go` |
| Touch on the menu and the plunger | `internal/engine/touch.go` |
| CRT filter, S key | `internal/engine/crt.go`; profiles and saving in `internal/options` |
| ROTATE, for a monitor on its side | `internal/engine/turn.go`; saving in `internal/options` |
| HEADPHONES, the softer stereo, H key | `internal/engine/headphones.go`; `internal/engine/core.go` passes the finished sound through `trilogy/headphones`; saving in `internal/options` |
| Music modes, M key, options music byte | `internal/engine/sound.go` |
| Sound driver calls, music and effects | `internal/dos/sound.go`; table requests in `internal/port/audio.go` |
| Picture from video memory, whole tables and the V key, mouse pointer | `internal/engine/render.go`, `internal/vga` |
| Pause on focus loss | `internal/engine/input.go` |
| Keeping the game when the system ends the app | `internal/engine/suspended.go`, `internal/dos/saved.go` |
| Frame clock, starting and stopping a program | `internal/engine/engine.go` |
| Host interface, last table, state folder | `internal/engine/core.go` |
| Balls, angle, resolution and other settings | `internal/options` |
| Where saved files go | `internal/dos/files.go` |

## Screens

| Screen | Deluxe | Standalone DOS |
| --- | --- | --- |
| Opening | `engine/deluxe_intro.go`, `engine/clips.go` | `engine/dos_intro.go` |
| Selector and scores | `deluxe/selector.go`; tables start in `engine/deluxe.go` | `engine/dos_selector.go` |
| Settings (F10) | `deluxe/options.go` | `engine/dos_options.go` |
| History (F9) | `deluxe/history.go` | none |

The screens of a table are the same in every edition, in `internal/port`:

| Screen or stage | File |
| --- | --- |
| Attract mode, new game | `attract.go` |
| New ball, plunger | `prepare.go`, `serve.go`, `plunger.go` |
| Play | `frame.go` (ball), `rules.go` (table rules) |
| Tilt | `tilt.go` |
| Ball lost, bonus count | `ball_lost.go`, `tally.go` |
| Pause, quit question | `pause.go` |
| Game over, high score entry | `gameover.go`, `score_entry.go` |

`internal/port/ball.go` lists every ported routine and its place in the
program. `check.go` compares the routines with the translated original.
See [recomp.md](recomp.md) for that check and
[changes-from-original.md](changes-from-original.md) for deliberate changes.

## Suspended game

`Core.Suspend` writes the game in progress to `suspended-game.pfs` in the
state folder, for a standalone DOS edition in its own folder below it (`DOS1`
or `DOS2`). `Core.Resume` removes it, and so does `Core.Close` of a game that
is not suspended. `LoadCore` reads and removes it and starts its table, from
the selector's place, so quitting the table opens the selector as usual.

The file is a copy of the table's machine (memory, video memory, registers,
music position) at the start of its current game state: only the main loop is
on the stack then, and a fresh machine can begin that state again. The file
holds data of the player's game, so it must not leave the device. A file of
another version or other game data is dropped.
