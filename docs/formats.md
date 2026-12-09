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
| `init_playfield` | `0000:108F` | splits `TABLE2M` into planes and loads `FLIPPERS.SPR` |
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
table extensions have both a low and a high detail file.

The score and option files are read from `C:\DELUXE`: the GOG installer
creates them there, while the ISO image only contains the table, sprite
and music files under `DREAMS1`.

`TABLE2M` is loaded into a block allocated with `int 21h` `48h`; the
segment is saved in `table2m_segment`. `FLIPPERS.SPR` is loaded into a
separate 36Ch-paragraph allocation saved in `flippers_segment`.

## TBLDETLO and TBLDETHI: packed collision rows

`TBLDETLO` and `TBLDETHI` use the same format. They hold collision strips
for a 320-column by 512-row playfield: 512 row records, packed one after
another.

A row record is made of two runs. A run is a byte string whose last byte
has bit 7 set. A leading `FFh` is an empty run and consumes one byte. The
game's reader is `scan_collision_run` at `0000:1A8D`.

`build_collision_index` at `0000:1A68` reproduces the game's own index
calculation:

    n, pos = scan_run(data, pos)   ; run A
    pos   += n                     ; skip one n-byte block
    ptr    = pos                   ; recorded row data
    pos   += n                     ; skip another n-byte block
    m, pos = scan_run(data, pos)   ; run B
    pos   += 2 * m

The recorded row data at `ptr` is n bytes long. The n-byte blocks around it
and the 2*m bytes after run B are skipped; the collision lookup does not
read them directly.

It fills 512 entries at `12A6:0000`; each entry is four bytes:

    00h  word  pointer to the row data in the file (the second part)
    02h  byte  n, the number of bytes in the first run
    03h  byte  m, the number of bytes in the second run

`collision_lookup` at `0000:1B8F` walks this index for a cell: it loads the
entry for the row, compares the requested coordinate with the run lengths,
and returns the byte at the matching position. The low seven bits of each
byte are the collision/tile value; bit 7 also marks the end of a run.

The collision renderer in `tools/pdfiles.py` places the recorded n-byte
run at the left edge of a 320-pixel row and the m-byte run at the right
edge, then doubles the width to the 640-pixel table picture. The overlay
PNGs show the collision runs on top of the TABLE2M art; the left and right
walls line up with the table outline.

`TBLDETLO` is the layer used by the normal collision lookup. `TBLDETHI` is
addressed through the far pointer at `DS:8226` (`12A6:47E0`); its use as a
high-detail layer is inferred from that table and is marked unconfirmed.

## TABLE2M: packed playfield picture

Each `TABLE2M.<ext>` is exactly `28000h` bytes: 640x512 pixels, four bits
per pixel, packed two pixels per byte. Each row is 320 bytes; the high
nibble is the even pixel and the low nibble the odd pixel.

`split_table2m_planes` at `0000:159E` reads every fourth byte and writes it to
one of the four VGA planes at `A000:0780` (80 bytes per plane row, 512
rows). This is a de-interleave for the drawing code, not a direct
pixel-for-pixel display: the four plane bytes that belong to one 8-pixel
group are stored at the same offset in the four planes. The drawing code
operates on 80-byte rows: the row copy at `0000:4552` copies 80 bytes per
row into `DS:BB10`. The exact nibble recombination inside those drawing
routines is not fully traced and is marked unconfirmed here; the packed
render in `tools/pdfiles.py` is confirmed against the table art and the
collision overlay. The regular vertical striping in the PNGs is the art's
16-colour dither, not an interleave artifact: text and table features are
readable in the packed render.

The palette is selected per table by the setup routines. The source
palette is at segment `0570`, offset `table_palette_offset`, with
`palette_color_count` colours of three 6-bit VGA components. The offsets
are:

| Table | Palette offset | Colours |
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

It writes one collision PNG per `TBLDETLO`/`TBLDETHI` file, one 640x512
PNG and one collision overlay per `TABLE2M` file, and a flipper sheet for
`FLIPPERS.SPR`. PNG writing uses only the Python standard library; the
TABLE2M palette is read from the player's own `PD.EXE` when it is present.
