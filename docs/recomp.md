# Native tables and reference builds

Both Dreams table programs run Go handlers. The private macOS build
uses only the table layouts in `hints/` and the player's Deluxe menu
program. See [Playing it on macOS](#playing-it-on-macos) below.

## Optional translation oracle

For differential tests, `tools/x86go.py` translates the original table
programs to Go. The generated reference lives in `build/gen/` and stays
out of version control. The application excludes these table bodies with
the `pdnative` build tag. The Deluxe menu still runs translated.

Generate the reference packages from a source CD folder with

    python3 tools/x86go.py game/DREAMS1/PD.EXE pd build/gen/pd \
        --hook wait_vsync,wait_vsync+13
    python3 tools/x86go.py game/DREAMS2/PD2.EXE pd2 build/gen/pd2 \
        --hook wait_vsync,wait_vsync+13
    python3 tools/x86go.py game/DELUXE/DDPCMAIN.EXE menu build/gen/menu \
        --hook wait_frame,wait_frame+14,wait_keys_released+B,wait_key_down+B
    gofmt -w build/gen
    go build -tags recomp -o build/pdrecomp ./cmd/pdrecomp

`build/pdrecomp` takes the same keys as the oracle and writes the same
JSON dump:

    build/pdrecomp -exe game/DREAMS1/PD.EXE -table 0 -frames 3000 \
        -keys 100:0x3b:1,102:0x3b:0 -dump build/go.jsonl

`-shots 50,300` saves those frames as `build/shot_FRAME.png`, drawn from
the emulated VGA (`internal/vga`: planes, latches, write modes, chain-4 and
unchained addressing, CRTC start address, split screen, DAC).

## How the translation works

- Every call target, every name in the hints file and every target of a
  call table becomes one Go method, holding all code reachable from it by
  jumps. Jumps are `goto`s and jump tables are `switch`es.
- Registers, flags, the stack and memory are those of the machine, so the
  translation keeps every flag the original sets. After a multiply the
  flags the 386 leaves undefined are set like the emulator the oracle runs
  on.
- A call pushes its return address. A `ret` that comes back elsewhere is
  either a jump through the stack (`push bx; ret`, run as that routine) or
  a return from an outer routine (`x86.CPU.Resume`).
- `--hook` marks addresses where the host takes over. At `wait_vsync` the
  host ends the frame and runs the sound driver's timer callback, like the
  oracle.

## Checking against the oracle

The translation matches the oracle on every variable of the hints file for
all 8 tables over 3000 frames of play (start, plunger, flippers, nudge).

For a mismatch, both sides can write a trace of every instruction with its
registers and flags:

    python3 tools/x86go.py ... --trace   # translation with traces
    PD_ITRACE=build/go.itr build/pdrecomp -frames 9
    python3 tools/oracle.py game/DREAMS1/PD.EXE 0 9 --itrace build/or.itr
    python3 tools/itrace_cmp.py build/or.itr build/go.itr

`itrace_cmp.py` prints the first instruction where they part.

## Playing it on macOS

`internal/engine` drives the game frame by frame at 70.086 Hz
(VGA 400-line refresh) with the same contract as the Pinball Fantasies
hosts. The engine ABI and the macOS host are shared with Pinball Fantasies
through its `trilogy` Go module (`trilogy/hostabi`, `trilogy/hosts/macos`):
`cmd/pdengine` only registers the Dreams engine with `hostabi`, and
`hosts/macos` here holds what is Dreams' own: `game.h` (name, 70.086 Hz,
4:3 frames, Tab), the game-folder picker (`storage.m`) and `Info.plist`.
The build script finds the shared host with `go list -m`.

    tools/build_macos.sh /path/to/PinballDreamsDeluxe [universal|arm64|x86_64]

builds `build/macos-universal/Pinball Dreams.app` (Apple Silicon and Intel) and a `ditto` zip of it for copying to another Mac. Keep it private while it contains the translated menu. Keys: Shift, Ctrl, Option, the side arrows or Z and / flippers (the host sends flipper actions, and the engine presses the keys the game's options bind), Down the
plunger, Space nudge, F1-F4 (or 1-4) start a game for 1-4 players, Esc,
Tab switches to the next of the 8 tables.

## Sound

The table programs use `internal/port/audio.go`. The two DOS driver
installation entries select the built-in player without looking up
SOUND.CFG or launching a child process. The timer updates the sprite
rectangles and video callback, then processes one pending request per
tick (fade, track, music or effect, in that order). The first jingle
remembers the song position for the whole chain. The player calls
`musicJump` when a pattern jumps.

`TestTableAudio` compares a translated run from the source CD with an
imported run using the ports. It checks every frame of 48 kHz stereo
PCM, module position, volume, request queues and jingle state across all
eight tables. It forces overlapping requests and fades before play.
`TestLoadReloadQuit` checks the single close and contents of the high
score file. Skipping SOUND.CFG changes the numeric DOS handle on exit.

`internal/dos/sound.go` answers the game's calls to its sound driver
(int 66h, the interface of the .SDR drivers, checked against SB16.SDR):
12h loads the table's module, 10h moves to order BX (0-based) and returns
the old one, 11h plays an effect sample on one of the four voices, 6 sets
the volume, 13h registers the game's far callback. The driver calls that
callback at every position jump (Bxx) with the target in AL and plays the
order it returns: every jingle in the modules jumps onto itself, and the
callback is how the game goes back to the music that played before it.
8 (driver tick), 0Bh (timer callback, run by the machine) and 4 need no
answer. The music player is
the shared Fantasies one (`trilogy/modplayer`, Amiga panning, 48 kHz). The engine
renders the sound frame by frame; `pdrecomp -wav out.wav` writes it to a
file. A machine without `Sound` answers every call with 0, like the oracle.

## Runtime data and private builds

The player can use the output of `cmd/pdimport` without the source CD,
`game.gog` or any DOS EXE. The macOS picker calls the same importer for
an original folder and stores the result under Application Support/Pinball
Dreams/Data. A selected imported folder works in place. `PD_GAME_DIR`
still permits a direct path for development. The CLI refuses to replace
an existing folder. Keep imports outside the source tree.

`internal/assets` checks the source SHA-256, applies the data relocations
and packs the initialized records from the supported Deluxe revision.
PD.PDA, PD2.PDA and DDPCMAIN.PDA contain concatenated data spans, with
no MZ header or translated routines. On load their digests are checked
and the spans are restored at the offsets still used by the port. The
slide show reads four VGA palettes from INTRO.PAL. Neither these records
nor the other local assets belong in version control.

The macOS build reads only `DELUXE/DDPCMAIN.EXE` from its game
directory. `tools/x86go.py --bindings` reads each table layout directly
from the repository hints. It checks all 203 registered names per game
against `tools/listports.go`, including setup callbacks. It emits address
maps, data offsets and setup steps. `port.Install` fills the entire
dispatch map with hand-written Go functions. There is no translated
fallback in either table package. The DOS memory model and VGA device
are still in use.

    tools/build_macos.sh "$PD_GAME_DIR" universal
    PD_GAME_DIR=/path/to/imported-game go test -count=1 -tags recomp,pdnative ./...
    go run -tags recomp,pdnative ./cmd/pdrecomp -exe /path/to/imported-game/DREAMS2/PD2.PDA -table 0 -frames 2500

To run the differential tests, generate the optional reference packages
above, set `PD_GAME_DIR` to the unpacked source folder, then run

    go test -count=1 -tags recomp -timeout 30m ./internal/port
    ports=$(go run tools/listports.go)
    python3 tools/pdtables.py "$PD_GAME_DIR/DREAMS1/PD.EXE" --check-ports "$ports"
    python3 tools/pdtables.py "$PD_GAME_DIR/DREAMS2/PD2.EXE" --check-ports "$ports"

`TestImportedDisplay` compares the original and imported tables in both
resolutions with 2,500 ticks per table and mode. It checks the collision
row index, DAC, CRTC and all four VGA planes on every frame, with only
Go handlers in the imported dispatch map. `PD_PORT=translated` applies
only to the reference builds.

## Table program and storage

- `internal/port/program.go` selects the local table, clears working
  memory, and dispatches through the imported 16-entry state table. It
  also owns normal exit and failed startup. A command tail must select
  slots 0 through 3. Other first characters now take the error path
  instead of indexing beyond the table records. The engine supplies valid
  slots for both direct launch and the Deluxe menu.
- `internal/port/keyboard.go` handles raw make/break scancodes and E0
  prefixes. The app still delivers host keys via `Machine.SetKey` and
  `SetBinding`. No binding or timing changes are required.
- `internal/port/storage.go` loads table detail layers, the playfield
  picture, options and high scores. Ignition has no upper detail layer.
  Reads cross segments in 32 KiB blocks. The machine retains its file
  hooks, per-user overrides and allocator. Missing high scores come from
  the imported data. Missing options use the same defaults as the host.
  The menu's ball selector becomes a count only in the table's memory.

`TestTableKeyboard` compares raw scancodes and interrupt returns.
`TestTableStartupFailure` compares the exit and tick count with missing
resources. `TestStorageRecords` checks both default and saved records.

## Playfield and indirect calls

`playfield.go` prepares the two display modes, layer colors, lamp
records, planar playfield and ten flipper masks. `sprites.go` groups
overlapping dirty rectangles, restores old backgrounds, saves the new
ones and draws the four slots in descending order. Stationary sprites
join the group when another sprite uncovers them.

`TestIndirectHandlers` validates the state, hit and setup targets and
exercises the rare mode callbacks. These include the independent
four-word comparison used to choose a score record in multiplayer,
the lock lights and the record switch. `TestUnusedScoreState` forces
state 12 and compares the displayed digits and reload timing. The
script walker checks mode targets reachable from the table records.

The `pdview` viewer accepts the same imported folders. It gets table
setup words from `hints/tables.go`. Only its reference test decodes
the setup instructions in an original program.

## Replacing routines by hand

In the oracle each named routine of the translation is a wrapper: if `x86.CPU.Ports`
holds a function for its address, that runs instead (it pops its own
return address); `x86.CPU.Orig` keeps the translated body.
`internal/port` holds the hand-written routines, the ball physics first. It works on the
game's memory in place, so it can replace routines one at a time:

- `port.Install` puts the ports in. The engine always uses them
  (`PD_PORT=translated` turns them off); `pdrecomp -port` too.
- `Ball.Check` runs each replayable port and its translated routine
  and reports any difference in memory, registers or the flags the callers
  read. `go test -tags recomp ./internal/port` plays three full games
  on each of the 8 tables with the check on (`-short`: one shorter game).

Ported: the whole ball frame. `ball_frame` (pause key, three substeps,
the ball's sprite record and screen position, the lost ball),
`ball_substep` (flipper sweeps, the pixel walk with its bounce, slide and
stop branches), `hit_dispatch`, `bounce_and_restep`, `ball_bounce` (with
`bounce_params`, the flipper push and the kicker hit), `ball_probe`,
`special_cell` with `table_layer_event` (one-way gates, event cells,
layer and gravity switches), `collision_lookup`, `flipper_sweep`,
`ball_step_deltas`, `flippers_and_gravity`, `flipper_update`, `udiv16` and
`sdiv16`. The collision index, flipper pose index and flipper sprites also run in Go. The test logs how often
each branch of the walk, the gates and the events ran. `hit_dispatch` is
checked as part of `ball_substep`, because the translated one returns
into its handler.

Ported too: the table rules. `rules_update` and everything it calls:
`update_score_panel`, `mode_timers`, `hold_award` (with the panel
messages), the hit search (`find_target_hit`, `find_bumper_hit`,
`find_slingshot_hit`, `find_zone_hit`), `light_linked`, `light_target`,
`award_hit_score` with `bcd_add`, `run_cell_event` (event list, lock and
hold holes), `random_light_flash`, `light_random`, `mode_queue_update`,
`light_update` (light animation, lamp palette, table 0's draining
chains, ladder blinks), `check_target_banks`, `check_light_groups`,
`target_bank_reset`, `light_group_flash`, `rotate_lane_lights`,
`target_timers`, `hole_release` and `clear_hit_state`.

Ported too: the triggers and the mode routines. `fire_award_trigger`,
`fire_trigger` (list and step triggers, nested triggers, mode start and
finish), `add_record_score`, `count_mode_progress`, `bcd_sub` and the
per-mode routines (`mode_step_and_light`, `award_extra_ball`,
`collect_lock_jackpot`, `add_hold_pool`, `double_score`, `double_bonus`,
`hold_bonus`, `show_progress_message`, `collect_jackpot`, `raise_jackpot`,
`spin_roulette`, `check_hole_capture` and its two variants, the
`set_bonus_multiplier_*` and the empty ones). Random play reaches few of
the mode routines, so `TestModeRoutinesForced` calls each of them during
a game on every table, with the check on.

Ported too: the panel and the lamps. `show_text`, `show_player_score`,
`show_total_score`, `show_tally_score`, `play_message`,
`play_idle_message` (scroll, blink and fade effects), `tally_bonus` with
`tally_step`, `lamp_on_color`, `copy_palette_entry` and `reset_locks`.
`tally_bonus` runs frames of its own, so it is not checked call by call;
`tally_step` and the panel routines it calls are, and the forced test
runs it on every table.

`internal/port/video.go` handles panel glyphs, VGA planes, the split line,
screen start and frame waits. The palette port assembles the three banks
for PD and loads all 256 entries together for PD2. The compositor uses the same indexed VGA registers.

Ported too, from the game states: `check_tilt` (nudges and the tilt),
`plunger_update`, `scroll_follow_ball`, `scroll_update`,
`light_groups_clear_forced` and the resets at the start of a ball and a
game (`reset_modes_for_ball`, `reset_triggers_for_ball`,
`reset_modes_for_game`, `reset_triggers_for_game`). `scroll_update` ends
in `set_screen_start`, which waits for a frame, so like `tally_bonus` it
is covered by the dumps (they hold every hint variable each frame), not
by the call check.

Ported too: `prepare_ball` with `reset_ball_state`, `clear_target_lights`,
`table_ball_start`, `clear_mode_timers` and `reset_lamp_palette`;
`serve_next_ball`, `next_player_or_game_over` and `state_play`. Like
`tally_bonus`, `state_play` runs a frame and is covered by the dumps;
ports that are not checked call their parts through the routine table
(`Ball.call`), so the check still compares each part.

Ported too, from the game states: `state_tilt` (with
`light_groups_clear_all`), `state_ball_lost` with the end-of-ball bonus
(`end_of_ball_bonus`: multiplier steps, then the tally) and the counted
steps of player record +10h (`add_count_points`), the release of a
locked ball, `state_serve_ball`, `state_ball_held` and
`serve_panel_text`. The states run frames of their own and are covered
by the dumps. Random play never holds the bonus, releases a locked ball
or gives an extra ball, so `TestStatesForced` sets these up at the lost
balls and plays each table twice, translated and ported, comparing every
hint variable each frame.

Ported too: the attract mode (`state_attract` with `attract_keys`,
`attract_step`, the light tour of table 0 and its `tour_scroll`,
`attract_scroll`, `show_scroll`, `attract_lights_step`,
`light_refresh_attract`), the start of a game (`new_game`,
`reset_players`, `clear_shown_lights`, `clear_record_scores`,
`table_game_start`) and game over (`state_game_over`,
`check_high_scores`, `hiscore_texts`).

Ported too: `state_pause`, `confirm_quit`, the high score entry
(`enter_high_score`, `insert_high_score`, `compare_score`,
`enter_initials`) and `clear_keyboard_state`. In PD.EXE these wait in
loops without frames: for a key, for the keys to go up, or for the sound
driver to take the high score jingle. On DOS the keyboard and timer
interrupts end those loops; here nothing would, and the host hung on the
pause or the first high score. As in the Fantasies frontend, the game
keeps running frames while it waits: the ports wait a frame in each turn
of those loops and otherwise do what the original does, including its
quirk of overwriting the third score instead of moving it down. They
cannot be compared with the translation, which hangs there;
`TestPauseAndHighScore` pauses (P), answers the quit question with N,
plays on, and enters a high score on every table.

The remaining state handlers are ported too. `state_load_table` coordinates
table setup, the sound driver and palette, `state_reload` requests a new
load, and `state_quit` saves scores before exit. `TestLoadReloadQuit` compares
two loads and a quit with the translation on every table, including the
saved high scores.

The table setups are ported as data: `table_setup_0..3` and the start of
`table_setup` only store numbers and addresses into DS, set SI and call
the palette and layer routines. `tools/setuphints.py` lists these steps
in order as `setup` lines in the hints files (table 4 is the common
start), the generator passes them on as `Setup`, and `runSetup` runs
them. Both lamp palette conversion and layer sprite setup run in Go.

## The Deluxe menu

DDPCMAIN.EXE is translated like the games (package `menu`). The engine
starts in the menu when the build has it (`PD_MENU=off` starts the last
table instead). The menu's exec of PD.EXE or PD2.EXE (int 21h 4Bh) runs the
table as a second machine on the same goroutine; when the table quits,
the menu goes on. The clips are played by the engine itself: an
exec of DDFLIPLY.EXE with 1-8 shows that table's FLI (internal/fli decodes
it into the menu's mode 13h screen at the clip's own speed), and with 0 the
intro (SPIN21ST, INTRO_P1..P3). A key or a click skips the rest.

`internal/engine/intro.go` replaces DDPCINTR entirely. It displays the
four VGA pictures with 32-step fades, holds the first three for 216,
216 and 144 ticks and waits on the last for CD track 2 or 3. A key or
click ends the show with a fade. Without OGG tracks it runs silently.

A frame in the menu is the wait in `wait_frame` (the retrace, or the music
tick while music plays). The menu also waits for keys in two loops that
see no frame (`wait_keys_released`, `wait_key_down`); the hooks there run
a frame, so the host can deliver the keys.

DOS keeps a current folder per drive. The machine runs the game from D:
(the CD in the GOG setup): the translated PD.EXE selects C:, changes to \DELUXE to load
the sound driver, and goes back to D:, whose folder stays DREAMS1. The native table
driver stays on D: throughout.

Files the programs write (high scores on quitting a table, the options
from the menu's F10 screen) go to `Programs.Saves`, flat by name
(HISCORES.PD1, HISCORES.PD2, DDPCOPTN.BIN); a saved copy shadows the
game's file when it is read. The player's game folder is never changed.

The apps keep their state as Fantasies does, through the shared
`trilogy/storage`: `userdata` beside the program, else the user's
configuration folder (`PinballDreams` on Windows, `pinballdreams`
elsewhere), under RecompLauncher `RECOMPLAUNCHER_DATA`. Without the game
the first start offers to import it (`trilogy/launch`): from the GOG
installation (the CD image `game.gog` is unpacked, the installation's own
DELUXE saves are kept) or from the CD folder, into `Data` in that folder.
`-data-dir` (as the launcher passes it) plays a game folder in place or
imports a GOG installation once.

Under RecompLauncher `settings.ini` (packaging/recomplauncher.json) carries
balls, angle, music, screen, resolution, crt and fullscreen: at start it is
written into DDPCOPTN.BIN, and when the options screen saves, DDPCOPTN.BIN
goes back into it. `crt` is the app's own key in any case; S during play
cycles the CRT profiles (as in Fantasies) and the name shows for two
seconds (`trilogy/overlay`).

`cmd/pdmenu` runs the menu headless with keys and screenshots:

    go run -tags recomp ./cmd/pdmenu -frames 900 \
        -keys 400:0x3C:1,410:0x3C:0 -shots 399,600
