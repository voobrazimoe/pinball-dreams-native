# Oracle

`tools/oracle.py` runs the original PD.EXE or PD2.EXE from your copy,
headless, on the unicorn x86 emulator (`pip install unicorn`). It is the
reference the port is compared with, frame by frame.

    python3 tools/oracle.py game/DREAMS1/PD.EXE TABLE FRAMES \
        [--keys FRAME:SCANCODE:1|0,...] [--dump build/oracle.jsonl]

- TABLE is the command line digit the menu passes, 0-3 (`table_number`).
- A frame is one tick of the game: one call of `sound_timer_callback` (the
  game runs its frame from the sound driver's timer) or, without a driver,
  one `wait_vsync`.
- `--keys` sets and clears bits of `key_state` at given frames. Defaults:
  F1-F4 start a game for 1-4 players, left and right shift are the
  flippers, cursor down (scancode D0h) pulls the plunger, space nudges.
- `--trace NAME:OUT` writes the data segment and the collision segment
  before and after every call of the routine NAME (gzip, 64 KB + 64 KB per
  record). The port's step tests start from a "before" record, run the same
  routine and compare with the "after" record.
- `--itrace OUT` writes every instruction with its registers and flags
  (see `docs/recomp.md`).
- `--dump` writes the frame number and every `var` of the hints file as one
  JSON line per frame.

The small DOS behind it: memory allocation, file reads from the game folder
(`c:\deluxe\...` maps to the folder above it; writes are dropped, so the
copy is never changed), `SOUND.CFG` stands in for no sound card when it is
missing, the sound driver's exec reports success and int 66h does nothing.

The run is deterministic: the same keys give the same dump. Example: F1 at
frame 100 and the plunger held from frame 1100 to 1150 on table 0 serves
the ball, launches it, plays it until it drains and serves the next ball.
About 300 frames take 0.2 seconds.

## Amiga reference run

`tools/amiga_smoke.py` boots a verified original Dreams disk pair in a
local [PUAE Libretro core](https://docs.libretro.com/library/puae/) with
its built-in AROS ROM. It requires Python 3, a C compiler, a PUAE dynamic
library for the host architecture, and the Libretro API header.

    python3 tools/amiga_smoke.py --core /path/puae_libretro.dylib \
        --include /path/to/directory/with/libretro.h /path/Disk1.adf /path/Disk2.adf

For the IPF pair, add `--capsimg /path/to/capsimg.so` with a local
[CAPSImg library](https://fs-uae.net/plugins/capsimg/) for the same
architecture as the core. The verified ADF and IPF releases have
different startup timings and table addresses. The script selects
the matching input schedule from the two image fingerprints.

The harness uses private read-only disk copies. It checks the identity
of each selected table in emulated Amiga RAM, then confirms a serve,
plunger launch, both flipper strokes, drain, next serve and pause. It
also checks video and nonzero audio output. It does not check saving
scores or exiting to the selector. No core, ROM, game assets or traces
are included in the repository.

The native suite has a separate `TestStandaloneWithAmigaMusic` regression.
Build the native bindings as described in [recomp.md](recomp.md). Set
`PD_DOS1_DIR` to the original DOS Dreams I folder and either
`PD_ADF1` and `PD_ADF2` or `PD_IPF1` and `PD_IPF2` to the verified
Amiga pair. Run the same standalone session with:

    go test -tags recomp,pdnative ./internal/engine -run 'TestStandalone' -count=1

It verifies all six Amiga modules load in the native engine, renders its
intro audio, and reuses the standalone menu, flipper-contact, launch,
score and settings tests. It stages the DOS installation in a temporary
directory before adding the original Amiga modules. The native gameplay
in this regression still uses the DOS rules and collision data. The test
also checks all 17 poses on both imported Amiga flippers for each table.

### Collision comparison

Run the reference harness with `--collision-snapshots /path/to/new-snapshots`
and export the same disks through `pdimport -amiga-media`. Point the Go
test at both local directories.

    PD_AMIGA_MEDIA=/path/to/AmigaMedia \
      PD_AMIGA_COLLISION_SNAPSHOTS=/path/to/new-snapshots \
      go test ./internal/gamedata -run TestAmigaCollisionOracle -count=1

The comparison checks the complete initialized floor and ramp layers
and their ball occlusion planes. It also compares both flipper regions
while either blade is up. The Go collision view preserves the static
floor and adds each pose to the matching bitplane. Events during play
can alter cells elsewhere, so the raised-pose checks cover the flipper
regions only. Keep the sampled chip RAM and the imported media local.

### Collision changes during play

Add `--collision-trace /path/to/new-trace` to the Amiga reference command
to record the floor and ramp collision changes after each PUAE frame.
It produces one JSONL file per table, two extra Ignition launches with the
plunger held for 24 and 32 frames, and a Beat Box run with two ramp shots.
Each file starts on the last attract frame, numbered -1. Frame 0 sends F1
and frame 270 releases the first ball from the plunger.
The ball sample contains its sprite origin and signed velocities. Each
change is an offset, previous byte and new byte. Offsets start at the floor
layer and continue into the ramp layer on tables that have one. Keep these
traces local.

New traces also include a `probe` when the original's last point probe is
within the active collision layer. It records the floor or ramp, the
coordinates, the kind the game recorded, and the kind at the same point
in the end-of-frame map. Re-record older traces to run these comparisons.

    PD_AMIGA_MEDIA=/path/to/AmigaMedia \
      PD_AMIGA_COLLISION_TRACE=/path/to/new-trace \
      go test ./internal/gamedata -run '^TestAmiga(IgnitionLaunch|Imported|BeatBoxRamp)CollisionOracle$' -count=1

The Ignition launch test replays the reference changes from the imported rest
position, excluding the two flipper regions in their respective planes.
It checks the number and bounds of changed cells, the collision kinds
before and after each write, and entry of the ball center into the matching
imported zone on the same frame.

`TestAmigaImportedCollisionOracle` applies the actual writes decoded by
`pdimport` and compares their offsets and before/after bytes against PUAE
on all four tables. Use an export with collision writes in `table.json`.
The verified sequences are Ignition 4 → 1 → 0, Steel Wheel 13 → 1 → 0 → 2,
Beat Box 0 → 1 → 11 and Nightmare 7. Steel Wheel also resets its target
groups on the first serve. The only visible changes from these resets are
3 and 9 bytes from the first and third targets in the second floor group.
The intervening reset leaves the layer identical. The test compares each
changed byte to the imported target reset in order and uses the resulting
floor as the baseline for the launch events. The second serve in this
script makes no additional target reset changes.

`TestAmigaBeatBoxRampCollisionOracle` uses `BeatBox-ramp.jsonl`. A strong
launch and a timed right-flipper shot send the ball up the left ramp.
Entering ramp zone 17 changes 104 bytes. The shot on the second ball
crosses zone 23, which restores those 104 bytes, then crosses zone 17
again. The test compares each offset and before/after byte to the
corresponding imported ramp write. Both disk pairs produce the same data
at frames 583, 1589 and 1613.

The two tests also check newly recorded ball probes during motion. For
each probe, the test reads the same pixel from the imported layer after
applying the relevant writes and final flipper poses. A recorded contact
can also match a pose traversed during that frame. A live watch confirmed
that Nightmare's left flipper at pose 3 registers contact at (135, 482)
before reaching pose 6, and that Beat Box's right flipper at pose 11
registers contact at (161, 462) before reaching pose 14. The fixtures
capture the last recorded probe per frame. The tests omit repeated
records and frames where the active layer changes between samples.

The standard 50-frame pull on Ignition reaches three kind-20 ball zones.
The ADF and IPF runs recorded the same writes. The original's active event
descriptor also matched each zone on the frame of the write.

| Zone | Frames after release | Changed bytes | Pixel kind changes |
|---|---:|---:|---|
| 4, shooter lane | 24 | 14 | 13 pixels from 6 to 0 |
| 1, right side of the upper lane | 38 | 36 | 46 pixels from 0 to 5 |
| 0, left side of the upper lane | 53 | 41 | 46 pixels from 0 to 5, 5 pixels from 6 to 0 |

Across all three writes, 89 distinct bytes change in floor rows 33–45.
The 24-frame pull reaches none of these zones. The 32-frame pull reaches
zone 4 only and makes the same 14-byte change as the full launch.

The standard scripts on Steel Wheel, Beat Box and Nightmare changed 124,
72 and 44 distinct floor bytes outside the flipper regions, respectively.
Steel Wheel changed rows 240 and 267–271 around the first serve and rows
13–35 around launch. Beat Box changed rows 13–27 and 46–56 after launch,
with another write to rows 13–27 at the second serve. Nightmare changed
rows 266–279 during launch. Both disk pairs produced the same byte changes
on each table. Steel Wheel reached several of the changes on different
frames. The standard scripts leave the ramp layers unchanged. The native
gameplay regression above still uses DOS physics and rules.

### Native Ignition serve and launch

`pdshot` runs the headless launch model in the Go engine at 50 Hz. It
starts at the sprite origin extracted from the Amiga disks, settles the
ball against the imported floor, and launches it when the spring is
released. Imported ball-zone writes update the floor used by the next
frame. Use a fresh export with `serve` in `table.json`.
Add `--table 0` to the PUAE collision trace command to capture just Ignition.

    go run ./cmd/pdshot -amiga-media /path/to/AmigaMedia -table 0 \
      -oracle /path/to/new-trace/Ignition.jsonl > ignition-launch.csv

The CSV uses the same frame zero as the PUAE input script and releases
the spring at frame 270. It includes the native motion, the original
motion and the signed pixel differences from rounding native sprite
origins down. PUAE velocity fields are converted to pixels per frame.
Use `-hold 24` with `Ignition-short.jsonl` or `-hold 32` with
`Ignition-medium.jsonl` for the other pull lengths.

The launch model serves immediately and uses constant gravity, a capped
linear spring, and one coefficient of restitution for contacts on the
floor. It uses no DOS table files or original executable at runtime. The
comparison measures differences in serve timing, the resting point, and
the launch and deflection trajectories.

On the reference disk pairs, the first visible original ball is on
frame 86 for ADF and frame 112 for IPF. The native ball settles at
(302, 471) and the original settles at (299, 471). With a full pull both
write zone 4 on frame 294 and hit the first launch-channel wall on
frame 296. On that frame the native origin is (295, 115) and the
original is at (299, 108). The medium pull reaches zone 4 on frame 331
in the native model and on frame 314 in PUAE. These frame numbers use
the default release on frame 270.
