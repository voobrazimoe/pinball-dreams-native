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
