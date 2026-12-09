# Pinball Dreams data files

This note describes the files that `DREAMS1/PD.EXE` reads and writes, as
reconstructed from the disassembly and from the files themselves. All
multi-byte values are little-endian unless a field is explicitly described
as packed decimal.

## Common loader

`load_file` at `0000:4E23` opens a file with `int 21h` `3Dh`, reads it in
`8000h`-byte chunks with `3Fh`, and closes it with `3Eh`. The destination is
`ES:DI`; the file is copied verbatim, with no header added or removed. The
caller supplies `DS:DX` as the file name. On success it clears carry.

`save_file` at `0000:27AC` creates the file with `3Ch`, writes
`file_write_size` bytes with `40h`, and closes it with `3Eh`. `save_hiscores`
at `0000:275E` calls it with the 144-byte hiscore table.

The main loaders and their buffers are:

| Routine | Address | Buffer |
| --- | --- | --- |
| `load_table_files` | `0000:0691` | builds the file names and loads the three table files |
| `init_playfield` | `0000:108F` | copies `TABLE2M` to VGA memory and loads `FLIPPERS.SPR` |
| `load_options` | `0000:4D9F` | `options`, 13 bytes at `DS:9A96` |
| `load_hiscores` | `0000:277E` | `hiscore_table`, 144 bytes at `DS:83B0` |
| `save_hiscores` | `0000:275E` | writes `hiscore_table` back to `HISCORES.PD1` |

## Table selection and destinations

The selected table is the byte at `DS:971A`: 0 = Ignition, 1 = Steel
Wheel, 2 = Beat Box, 3 = Nightmare. The loader builds the file names from
`TBLDETLO.`, `TBLDETHI.` and `TABLE2M.` and appends one of the extensions
`IGN`, `STW`, `BBX`, `NTM` from the table at `DS:80D3`.

The resulting destinations are:

| File | Destination | Size in DREAMS1 |
| --- | --- | --- |
| `TBLDETLO.<ext>` | `12A6:0960` | 13803-15875 bytes |
| `TBLDETHI.<ext>` | `12A6:47E0` | 6910-9912 bytes |
| `TABLE2M.<ext>` | segment at `DS:9A94`, offset 0 | 163840 bytes each |
| `FLIPPERS.SPR` | segment at `DS:9A90`, offset 0 | 11672 bytes |
| `HISCORES.PD1` | `DS:83B0` | 144 bytes |
| `DDPCOPTN.BIN` | `DS:9A96` | 13 bytes |

`TBLDETHI.IGN` does not exist and is not loaded for table 0. The other
tables have both collision layers.

The score and option files are read from `C:\DELUXE`: the GOG installer
creates them there, while the ISO image only contains the table, sprite
and music files under `DREAMS1`.

`TABLE2M` is loaded into a block allocated with `int 21h` `48h`; the
segment is saved in `table2m_segment`. `FLIPPERS.SPR` is loaded into a
separate 36Ch-paragraph allocation saved in `flippers_segment`.

## TBLDETLO and TBLDETHI: collision cells

`TBLDETLO` and `TBLDETHI` have the same format: collision cells of a
320x512 playfield, 512 row records one after another, with nothing before
or after them (`tools/pdfiles.py` parses every file to its last byte).

A row record has two lists: cells with x 0-255, then cells with x 256 and
up. A list of n cells is three arrays of n bytes:

1. values: the last byte has bit 7 set; a single `FFh` is an empty list
   (n = 0) and takes one byte. `scan_collision_run` at `0000:1A8D` counts
   it.
2. second bytes, one per cell.
3. x keys: x & `FFh` of each cell, in no particular order.

`build_collision_index` at `0000:1A68` walks the file once and writes, for
every row, four bytes at `12A6:0000`: the offset of the first list's keys,
the first list's length and the second list's length.

`collision_lookup` at `0000:1B8F` takes the row in DX (below 200h) and x in
CX. CH bit 0 selects the list and CL is the key. It searches the keys; on a
match it returns the cell kind (the value, bit 7 cleared) in AL and the
surface angle (the second byte) in DH, with carry set. Carry clear means
no cell there.

The second byte is the direction of the surface at that cell, 100h per
turn: `ball_bounce` turns the ball's speed by it with `sin_lookup` and
`cos_lookup`. The value is the cell kind, six bits (03h-37h in every file);
kinds whose low four bits are all set (0Fh, 1Fh, 2Fh, 3Fh) are special cells
handled at `0000:1DB3`. What the other kinds change in a bounce is not
traced yet.

`TBLDETLO` is at `12A6:0960` and `TBLDETHI` at `12A6:47E0`. The far
pointers at `DS:8222` and `DS:8226` point at them. The event codes FDh and
FEh (around `0000:1E0F`) rebuild the index from one or the other during
play, so the two files are two collision layers switched by the game (most
likely the table floor and the raised ramp level), not low and high
detail. Ignition has no `TBLDETHI` file. The meaning of the switch is
inferred from the code and is unconfirmed until it is seen in a run.

## TABLE2M: the playfield picture

Each `TABLE2M.<ext>` is exactly `28000h` bytes: the 320x512 playfield, one
palette index per pixel, row after row from the top.

`split_table2m_planes` at `0000:159E` copies it to the unchained VGA
memory at `A000:0780`: byte i goes to plane i mod 4 at offset i / 4, which
is the plain mode-X layout of the same picture (80 bytes per plane row).

The palette is chosen per table by the table setup routines:
`table_palette_offset` in segment `0570` and `palette_color_count`.
`set_palette` at `0000:4B39` writes `40h + palette_color_count` colours from
there to indices 0 and up (three 6-bit components each), black up to 7Fh,
then the first 40h colours again at 80h-BFh and at C0h-FFh, and finally
colour FEh by an option. The picture uses indices up to BFh.

| Table | Palette offset | `palette_color_count` |
| --- | --- | --- |
| Ignition | `1EA8h` | `3Dh` |
| Steel Wheel | `20D6h` | `2Eh` |
| Beat Box | `22AAh` | `33h` |
| Nightmare | `249Ch` | `3Eh` |

`build_flipper_sprites` at `0000:4816` also uses the TABLE2M segment as
the pixel source for the flipper sprites.

## FLIPPERS.SPR: ten flipper masks

`FLIPPERS.SPR` is a small sprite bank:

    00h  10 words: offsets to the ten records
    14h  first record

Each record is:

    00h  word  width in pixels
    02h  byte  height in pixels
    03h  width*height bytes: one byte per pixel

The bytes are mask/coverage values, not packed pixels: 00h is transparent,
14h, 17h and 18h are the visible levels. For the ten records in the shipped
file the dimensions are 49x29, 52x21, 52x15, 52x21, 49x29, 49x29, 52x21,
52x15, 52x21 and 49x29. Every record is followed by one extra byte of
padding, so the next record starts at the offset in the table.

The file is loaded into `flippers_segment`. `build_flipper_sprites` reads
the width/height headers and `blit_masked_sprite` at `0000:4863` expands
the masks together with the TABLE2M pixel sheet.

## HISCORES.PD1: 16 high-score records

`HISCORES.PD1` is exactly 144 bytes: four tables, four records per table,
nine bytes per record. The table order is Ignition, Steel Wheel, Beat Box,
Nightmare; the record offset for table `t` is `t*36`.

Record layout:

    00h  3 bytes  table tag or name, space padded
    03h  byte     flag (zero in the shipped file)
    04h  5 bytes  score as ten packed BCD digits, most significant first

Examples from the shipped file:

    00: "IGN" score 5000000
    01: "IGN" score 2500000
    02: "IGN" score 1000000
    03: "IGN" score  500000

A tag of three spaces means that slot has no name; the score can still
be non-zero. `load_hiscores` loads the file into `hiscore_table` and falls
back to the built-in table at `DS:82FD` when the file is missing.
`save_hiscores` writes all 144 bytes back.

## DDPCOPTN.BIN: options block

`DDPCOPTN.BIN` is exactly 13 bytes:

    00h  byte  mode/count byte, copied to DS:971B and DS:653B
    01h  byte  sound enabled (01h)
    02h  byte  palette/detail mode (checked by the palette setup)
    03h  byte  game count byte (extends the counter at DS:974C)
    04h  word  key binding 1
    06h  word  key binding 2
    08h  word  key binding 3
    0Ah  word  key binding 4
    0Ch  byte  video mode: 2 = 320x400, otherwise 320x200

A key binding is a 16-bit value: the low byte is the index into the
`key_state` byte array and the high byte is the bit mask tested there.
The shipped file has bindings `2003h`, `2013h`, `0207h` and `011Ah`.
The exact meanings of bytes 0, 2 and 3 are inferred from their uses and
are marked unconfirmed.

If the file is missing, `load_options` fills in defaults: bytes
`01 01 02 01`, key words `0405h`, `4006h`, `0207h`, `011Ah`, and video
mode byte `01h`.

## Tool

`tools/pdfiles.py` prints these structures and writes the renders to
`build/`:

    python3 tools/pdfiles.py game/DREAMS1

It writes one collision PNG per `TBLDETLO`/`TBLDETHI` file (cells as
points), one 320x512 PNG per `TABLE2M` file with an overlay of its
`TBLDETLO` cells, and a flipper sheet for
`FLIPPERS.SPR`. PNG writing uses only the Python standard library; the
TABLE2M palette is read from the player's own `PD.EXE` when it is present.
