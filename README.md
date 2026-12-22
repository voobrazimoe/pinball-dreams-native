# pinball-dreams-native

Pinball Dreams Deluxe (DOS, CD-ROM 1994) taken apart, with the aim of a
native reimplementation that runs with the game files of the player's own
copy, in the same way as
[pinball-fantasies-native](https://github.com/voobrazimoe/pinball-fantasies-native).

No game files go into this repository, and no bytes of them. The assembly
source is made from the player's own copy each time, into `build/`.

## Play from a local import

The Deluxe importer accepts the supported GOG installation (with
`game.gog`) or an unpacked CD. Pick it once on macOS, or create a new
folder from the command line.

    go run ./cmd/pdimport "/path/to/Deluxe" "/path/to/imported-game"

The new folder has the menu, eight tables, original intro and any available
OGG tracks. It does not need the DOS executables. The selector, both table programs and
the playfield viewer use the imported records. Building the macOS app
requires Go, Python 3 and the Xcode command line tools. The game files
are needed for the one-time import and optional reference comparisons.

    tools/build_macos.sh universal

See [build and verification](docs/recomp.md).

### Standalone DOS editions

Pinball Dreams and Pinball Dreams II each work on their own. Extract the
archive first. Pick the folder containing `PD.EXE` or `PD2.EXE`, the tables
and the music. Each supported revision imports its own selector, score
screen, fonts, messages, rules, four tables and MODs. The original program
is needed once. Keep the two imports in different folders.

    go run ./cmd/pdimport "/path/to/Dreams" "/path/to/imported-dos1"
    go run ./cmd/pdimport "/path/to/Dreams2" "/path/to/imported-dos2"

Hold Option while starting the macOS app to choose another edition. It
keeps the previous imports. `PD_GAME_DIR` selects a folder for one launch.
On Windows and Linux use `-data-dir`. Scores and game options are separate
for each DOS edition. F1–F4 select a table, Space switches between the
selector and high scores, and Esc leaves the selector. During play Esc
returns to attract mode, where Esc and Y return to the selector.

F10 opens the native settings panel from the standalone selector. Use
Up, Down or Tab to select a setting. Enter or Space changes the value.
Choose Save and Exit or press Esc to save and leave. CRT previews
each profile as you cycle through them. Choose 320×200 or 320×350, three or five balls,
table angle, CRT filter, and the music mode. Deluxe also offers CRT
in its F10 settings. The 350-line
view uses the Deluxe display mode with the standalone table data.
Alt+Enter toggles fullscreen on Windows and Linux.

With the original startup files present, the standalone editions play
the opening slides, MOD music and scrolling credits. Press a key to skip.
For an older import, hold Option on macOS and choose the original folder
again, or pass that folder with `-data-dir` on Windows and Linux. This adds
the opening files to your existing import and keeps the scores.

The separate [Amiga media importer](docs/amiga-import.md) exports playable
tracker modules and the four tables' playfields, sprites, lamp masks and
collision layers from the original Dreams ADF or IPF images.
See [DOS layouts and tests](docs/standalone.md).

## Stage 1: source from the programs

`tools/dis16.py` turns a 16-bit DOS program into NASM source that
assembles back to the same bytes; `tools/build16.py` assembles it, puts the
MZ header back and compares the result with the original.

    python3 tools/dis16.py game/DREAMS1/PD.EXE build
    python3 tools/build16.py build/PD game/DREAMS1/PD.EXE
    python3 tools/dis16.py game/DREAMS2/PD2.EXE build
    python3 tools/build16.py build/PD2 game/DREAMS2/PD2.EXE

Needs Python 3 with `capstone` (`pip install capstone`) and NASM.

`game/` is the unpacked CD (`python3 tools/isox.py game.gog game`): the
GOG release's `game.gog` is an ISO 9660
image (MODE2/2352).

State: PD.EXE and PD2.EXE rebuild byte for byte. Code is found by following
control flow from the entry point, through jump tables and from the entry
points in `hints/` (`tools/gaps.py` lists what is not reached and suggests
entries). All code of the code segment is reached; what is left there is
data: strings, small tables and padding.

Names and comments live in the hints (`name SEG:OFF label ; comment`,
`var OFF name ; comment`; see the docstring of `tools/dis16.py`). The
generated source uses them and still rebuilds byte for byte.

- `docs/architecture.md`: where each feature lives in the code.
- `docs/formats.md`: the game's data files (`tools/pdfiles.py`).
- `docs/mechanics.md`: ball physics, flippers, special cells, objects.
- `docs/oracle.md`: the original game run headless as the reference for the port.
- `docs/recomp.md`: the game translated into Go from your copy, the scaffold the hand-written port replaces.
- `docs/menu.md`: the Deluxe menu, intro and FLI player programs.
- `docs/table-scripts.md`: how the tables' rules are stored and run
  (`tools/pdtables.py` prints them from your copy into `build/`).

## License and game data

Native code and project-authored material are released under the
[MIT License](LICENSE), copyright (c) 2026 voobrazimoe.

Pinball Dreams itself is not relicensed. The original game's data, artwork,
music and trademarks are not covered by the MIT license, and this project
claims no ownership of them.
