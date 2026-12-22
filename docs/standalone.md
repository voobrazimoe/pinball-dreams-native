# Standalone DOS imports

A single episode contains everything needed to play its four tables. No
Deluxe folder is consulted. Keep the local data, saves, screenshots and
any extracted records out of the repository.

| Episode | Program | Imported records | Selector |
| --- | --- | --- | --- |
| Dreams I | `PD.EXE` | `DREAMS1/PD.PDA` | `PDTIT.VGA` |
| Dreams II | `PD2.EXE` | `DREAMS2/PD2.PDA` | `SELECT.VGA` |

The table data (rules, physics records, panel texts, fonts) exists only
inside the program, so the import reads it from there once. The program
is never run, and only that data is checked: a loader, a crack or other
code around it makes no difference.

## Where to make changes

- `internal/install/standalone.go` recognizes the source, checks for the
  episode's table layers and copies only resources the player uses. The
  first 144 bytes of an optional 144- or 148-byte HISCORES seed contain
  sixteen entries. A missing seed falls back to the program's defaults.
- `internal/assets/standalone.go` cuts the data out of the MZ load
  image and checks its digest, not the program's. The reader identifies
  the layout from the same digest. A program that keeps this data at other
  offsets needs its own ranges.
- `internal/assets/standalone_sites.go` lists word locations in the common
  address space. The native handlers expect the same table offsets across
  editions. The loader adjusts object links, handler references, text
  offsets and sprite references separately. Never rebase every word in
  an address range. Valid scores and coordinates overlap those ranges.
- `internal/dos/standalone.go` binds native state and collision handlers
  by name. Both the headless runner and the interactive engine use it.
- `internal/engine/dos_selector.go` uses each edition's images, palettes,
  glyphs, captions and score block positions. The selector shares the
  host clock, audio device and child lifecycle with the rest of Dreams.
  It reloads scores after returning from a table. With `PD_MENU=off`,
  the saved table and Tab stay within the installed episode.

The selector is keyboard driven and uses the original 200-line mode.
Its F10 settings panel saves the per-edition options record. A table
can render either 200 or 350 lines. The latter uses the native VGA
configuration shared with Deluxe.
The opening sequences use each episode's original VGA files, `INTRO.MOD`,
`FONT.SPR` and locally imported palette and credit records. The engine
reads the original glyph bitmaps for the monochrome 640×200 scroll.
Missing startup files in an older import still allow a direct start at
the selector.

Dreams I passes the period from its effect bank to the shared MOD
mixer. Dreams II and Deluxe use note numbers. The same tracker mixes
all editions. Tests verify the imported slide order, original frame
pixels, credit screen, playable sound and menu transitions. They do
not establish PCM parity with DOS hardware.

## Verification

Build the native bindings first. Point each variable at an unpacked
source folder. Each missing fixture skips only its own subtest.

    tools/build_macos.sh universal
    PD_DOS1_DIR=/path/to/Dreams PD_DOS2_DIR=/path/to/Dreams2 \
        go test -count=1 -tags recomp,pdnative ./internal/engine -run TestStandaloneDOS

The test imports, copies the result to a new directory, runs every table
from that copy, launches a ball, returns to the selector, checks saved
scores and cycles across the episode boundary in direct mode. Set
`PD_GAME_DIR` to an imported Deluxe tree for the full suite.
