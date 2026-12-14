# Amiga Dreams media import

The importer recognizes the two verified ADFs and the two verified
SPS/CAPS IPFs of Pinball Dreams (1992). Supply disk 1 and disk 2 in either
order. A mixed ADF and IPF pair is also supported.

## Standalone import audit

The proposed entry point is `pdimport DISK1 DISK2 NEW_DIR`. The output
contract is the `DREAMS1` directory created by the standalone DOS path in
[`internal/install/standalone.go`](../internal/install/standalone.go). The
Amiga disks supply the assets. The existing native engine and DOS table
rules consume the result.

The audit uses Dreams main at `f58202f`. Conversion is blocked at the
loader. [`assets.Read`](../internal/assets/records.go) recognizes the
standalone `PD.PDA` by its exact packed SHA-256. A changed palette alone
changes that digest. The known Deluxe digest yields no standalone selector
and the legacy standalone digest requires a reimport.
`install.Standalone` therefore cannot identify an Amiga-derived
`PD.PDA` under the current contract. The 47,622-byte DOS reference matched
the current packed digest. The optional `INTRO/STARTUP.PDA` has its own
exact digest check in [`internal/assets/dos_intro.go`](../internal/assets/dos_intro.go).

### Output files and sources

Paths are relative to `DREAMS1`. "Unverified" means no suitable source has
been established in the verified disk blocks.

| DOS-compatible output | Amiga source and conversion |
| --- | --- |
| `PD.PDA` | The 13 packed spans are listed below. Disk 2 supplies table art and some table records. Disk 1 is the candidate source for selector resources. Both the missing mappings and the exact digest block this output. |
| `PDTIT.VGA` | Disk 1 selector visuals are the candidate. A 320×200 selector page compatible with the existing key prompts has not been identified. For a verified source, unpack planar pixels to one index per pixel and put its VGA palette in `PD.PDA`. |
| `HIGHSCOR.VGA` | Disk 1 high-score presentation is the candidate. A clean 320×200 background with space for the engine's score glyphs and captions is unverified. It needs a chunky indexed page and a separate palette in `PD.PDA`. |
| `FLIPPERS.SPR` | Disk 2 supplies 17 poses per side in two planes. Decode coverage, then map five poses per side to the DOS sprite rectangles and byte mask levels. The ten little-endian record offsets, widths, heights, padding and mask levels must match the consumer. Pose and mask-level correspondence remains unverified. |
| `SELECT.MOD` | Disk 1 selector track. Expand the packed orders, note events, loop points and instrument data into a four-channel MOD. |
| `LEVEL1.MOD`, `LEVEL2.MOD`, `LEVEL3.MOD`, `LEVEL4.MOD` | The four Disk 2 table sound banks, in table order. Use the same MOD conversion. The runtime also needs the separate order and effect mappings in `PD.PDA`. |
| `TABLE2M.IGN`, `TABLE2M.STW`, `TABLE2M.BBX`, `TABLE2M.NTM` | The four Disk 2 static fields. Unpack six interleaved EHB planes to 320×512 chunky indices. Expand 32 RGB444 colors plus their half-bright variants, then map and quantize them to the DOS VGA RGB6 palette banks used by each setup. Lamp and sprite indices need a compatible mapping. |
| `TBLDETLO.IGN`, `TBLDETLO.STW`, `TBLDETLO.BBX`, `TBLDETLO.NTM` | Disk 2 has a 532-row, three-plane floor per table. Align the 512 output rows to DOS coordinates and reduce the filled regions to sparse collision cells. The DOS kind and second byte must come from a verified material, angle and event mapping. |
| `TBLDETHI.STW`, `TBLDETHI.BBX`, `TBLDETHI.NTM` | Disk 2 has a second 512-row layer and ramp switch rectangles for these tables. Convert as for the floor and map the switches to the DOS events that select the layer. The standalone contract has no `TBLDETHI.IGN`. |
| `HISCORES.PD1` | Optional external seed. A verified conversion from an original Amiga score store to 16 nine-byte DOS records is unverified. With the file absent, the engine uses the default scores in `PD.PDA`. |
| `INTRO/INTRO.MOD` | Disk 1 intro track via the existing MOD decoder. The DOS importer puts it inside `INTRO`. The standalone path does not consume an `INTRO.MOD` at the `DREAMS1` root. |
| `INTRO/COMPANY.VGA`, `INTRO/SPIDER.VGA`, `INTRO/PRESENTS.VGA`, `INTRO/DIGITAL.VGA`, `INTRO/PINBALL.VGA` | Candidate source is the startup presentation on Disk 1. Each corresponding 320×200 image and its slot in the DOS sequence need verification. Convert each verified source to chunky indices and put its 64-color RGB6 palette in `STARTUP.PDA`. |
| `INTRO/FONT.SPR` | Candidate source is Disk 1's credits glyph data. The DOS reader needs little-endian glyph offsets, width, height, flags and a one-plane bitmap. The glyph mapping and source are unverified. This file is separate from the selector and table fonts. |
| `INTRO/STARTUP.PDA` | 1,341 bytes consisting of five 192-byte palettes and 381 bytes of DOS credit text and control data. DOS load-image palette ranges start at `1B290`, `1B350`, `1B650`, `1B950` and `1BA10`. Credit bytes come from `[12693,12810)`. Disk 1 palettes and credits are candidates. The sequence, credit encoding and alternative digest are unresolved. |

The reference import emitted all files above. Current startup playback
uses the `INTRO` directory as a group when present. Its absence is
supported for older installs that start at the selector. The requested
full standalone test exercises the intro and credits.
`DDPCOPTN.BIN` is runtime settings state. The standalone import does
not copy it from its DOS source.

### `PD.PDA` spans

All ranges are hexadecimal, half-open byte offsets. The source column
uses offsets in the unpacked DOS MZ load image, after its header. The
packed column uses offsets in the emitted `PD.PDA`. This is the order in
[`internal/assets/standalone.go`](../internal/assets/standalone.go).

| DOS source | Packed `PD.PDA` | Content and Amiga mapping |
| --- | --- | --- |
| `[070C0,0A590)` | `[0000,34D0)` | Graphics block. Disk 2 EHB palettes can supply the four table palette banks at packed offsets `1EA8`, `20D6`, `22AA`, `249C`. Convert RGB444 with half-bright expansion to RGB6 and match the consumer's palette slots. The two 3,200-byte score and caption font sheets at `[0000,1900)`, the remaining panel glyphs and sprite graphics, and the two 768-byte selector palettes in `[2E50,3450)` need verified Disk 1 or Disk 2 source mappings. The extracted ball sprite alone cannot fill the graphics block. |
| `[0A5F9,10B71)` | `[34D0,9A48)` | Initialized table and UI records starting at `DS:00A7`. Disk 2 lamp groups, sprite data, ramp switches and target and event rectangles supply part of this block. Little-endian packing and rebasing have to preserve the DOS pointer targets. The current decoder supplies no DOS-shaped award and mode records, handler references, or complete sprite and UI tables. Amiga descriptor IDs are local to the source edition. |
| `[10B71,12596)` | `[9A48,B46D)` | Table and panel messages and their descriptors. The DOS loader splits this span around a missing message, then adjusts DOS text references. Disk 1 text and Disk 2 table text are candidates. The presentation strings, digit fields, control records and their correspondence to the DOS message slots are unverified. |
| `[1259F,125AB)` | `[B46D,B479)` | Four three-byte DOS table suffixes. Write `IGN`, `STW`, `BBX`, `NTM` in the imported Disk 2 table order. These are output format names. |
| `[125DB,12693)` | `[B479,B531)` | Physics descriptors and per-pose flipper heights starting at `DS:81BA`. Disk 2 supplies silhouettes and pivot positions. It has no verified mapping to the DOS collision span and height records or all required descriptors. Some far pointers, including the two TBLDET buffer addresses, are set by `unpackStandalone` itself. |
| `[12863,12888)` | `[B531,B556)` | Initials-entry alphabet, loaded at `DS:8285`. The corresponding Amiga score-entry glyph repertoire and mapping are unverified. A DOS alphabet cannot be inferred from geometric data. |
| `[128DA,1296A)` | `[B556,B5E6)` | Built-in score defaults, loaded at `DS:82FD`. A decoded Amiga default score table and conversion to this four-table BCD record layout are unverified. An optional save file does not supply these packed bytes. |
| `[128CA,128DA)` | `[B5E6,B5F6)` | Four selector score positions. Derive and verify these from the identified score background and font. The current decoder supplies no positions for this layout. |
| `[1C3E8,1C46A)` | `[B5F6,B678)` | Per-table song-order assignments. Disk 2 modules supply their order lists. Each order still needs a verified mapping to the DOS background, jingle and event request slots. |
| `[1C47E,1C48E)` | `[B678,B688)` | Music index and companion values for the four order groups. Once the slot mapping is known, encode offsets and the four module index bytes consumed by `standaloneMusic`. The bare order list does not identify those slots. |
| `[20C77,20CD4)` | `[B688,B6E5)` | Effect bank offsets, hardware periods and sample IDs. The extracted Disk 2 modules supply the sample bank. A verified per-event sample and period mapping for the DOS runtime requests has not been decoded. |
| `[128A3,128CA)` | `[B6E5,B70C)` | Selector caption and score alphabet. Needs the character order of a verified selector glyph sheet. The current Amiga decoder supplies neither the selector sheet nor its encoding. |
| `[1296A,12C64)` | `[B70C,BA06)` | NUL-delimited selector captions. Disk 1 selector captions are a candidate. The existing DOS selector displays them using the packed font and its own keyboard controls. A compatible source and mapping are unverified. |

The engine resolves normal DOS cell kinds through its existing handlers.
The Amiga floor and ramp planes store filled areas with three-bit kinds.
DOS TBLDET stores two sparse lists per row, each with a kind, a second byte
and an x coordinate per cell. The second byte encodes a surface angle for
ordinary contacts, a gate direction for kind `0F`, or an event for kind
`1F`. The Amiga planes contain no corresponding per-cell byte. Geometry
can supply candidate normals and contours. It cannot identify a DOS
event number or material mapping on its own.

### Read-only comparison against standalone DOS

Both verified disk pairs produced identical decoded Amiga table resources
and modules in memory. The reference was a fresh import of the recognized
standalone DOS `PD.EXE`. The audit compared directly against its assets.

| MOD | File bytes in each edition | Different bytes |
| --- | ---: | ---: |
| `INTRO.MOD` | 222,304 | 648 |
| `SELECT.MOD` | 67,340 | 19 |
| `LEVEL1.MOD` | 201,064 | 373 |
| `LEVEL2.MOD` | 151,524 | 303 |
| `LEVEL3.MOD` | 152,792 | 331 |
| `LEVEL4.MOD` | 151,800 | 297 |

The six ordered pattern ID lists and six PCM banks matched byte for byte.
The complete MODs differ. The import should retain the Amiga modules.

| Table | Equal chunky indices out of 163,840 | Equal displayed RGB pixels with the source palettes |
| --- | ---: | ---: |
| Ignition | 111,785 | 9,861 |
| Steel Wheel | 65,514 | 6,192 |
| Beat Box | 87,599 | 4,517 |
| Nightmare | 74,707 | 6,028 |

The pixel comparison uses identical coordinates and each edition's
palette. These counts precede any palette remapping or asset placement.

| Table and layer | Amiga nonzero pixels | DOS unique cell locations | Shared coordinates | Bytes if each Amiga nonzero pixel became a DOS cell |
| --- | ---: | ---: | ---: | ---: |
| Ignition floor | 41,514 | 4,576 | 20 | 124,542 |
| Steel Wheel floor | 43,959 | 4,861 | 141 | 131,877 |
| Steel Wheel ramp | 11,506 | 2,725 | 203 | 34,748 |
| Beat Box floor | 50,706 | 5,275 | 253 | 152,118 |
| Beat Box ramp | 17,978 | 3,226 | 127 | 54,148 |
| Nightmare floor | 42,115 | 5,042 | 284 | 126,345 |
| Nightmare ramp | 14,818 | 2,193 | 153 | 44,685 |

The comparison uses Amiga rows 0–511 and counts the duplicate DOS key
in Beat Box's ramp once. Occupancy and sparse contact samples represent
different data. A direct nonzero-pixel expansion exceeds the
`0x3E80` byte validator limit in every layer. The DOS flipper bank is
11,672 bytes with ten masks. The Amiga stored poses occupy 24,768 bytes
per table. A byte or pixel comparison of converted flipper masks depends
on the pose and mask-level mapping above.

### Decisions needed before implementation

1. Approve an explicit standalone asset-reader extension for verified
   Amiga-derived PDA data while preserving the DOS and Deluxe paths.
   The exact-digest contract currently prevents even a complete asset
   conversion from opening the selector. The optional startup pack needs
   the same decision if the import must include the intro.
2. Resolve how to supply the unverified selector, font, message, score,
   table-record and sound-slot data. Candidates can be investigated
   directly on the disks. A separately authorized app-owned presentation
   or record fallback would be a change to the requested contract.
3. Specify how to validate contour, angle and event conversion against
   the DOS reader. Geometric differences are expected. DOS physics and
   rules stay the consumer.

The existing `testDOSSession` helper is the gameplay acceptance path.
Its Amiga caller must build the directory using only the two disk images,
then verify the selector, each table and the Amiga modules. The existing
`TestStandaloneWithAmigaMusic` obtains its table records from a DOS
installation. The audit stopped at the missing mappings, so the two-disk
gameplay acceptance test has no import to run.

## Music and table resources in one import

On Windows, run from PowerShell in the folder containing the importer.

    .\pdimport.exe -amiga-media "PinballDreams_Disk1.ipf" "PinballDreams_Disk2.ipf" "AmigaMedia"

On other systems, use `go run ./cmd/pdimport` in place of `.\pdimport.exe`.
The importer creates a new directory and refuses an existing destination.
It writes six playable MODs to `music/` and a folder for each of the four
tables. Each table folder contains the following original resources.

| File | Format |
| --- | --- |
| `playfield.png` | 320×512 indexed image with the original EHB palette |
| `floor-collision.bin` | 532 scanlines with three 40-byte bitplanes per row |
| `ramp-collision.bin` | 512 scanlines in the same format. Ignition has no ramp layer |
| `ball-occlusion.bin` | 516 scanlines with one 40-byte bitplane per row |
| `ramp-ball-occlusion.bin` | The separate 516-row occlusion region for ramp play |
| `ball-sprite.bin` | 15 rows with four big-endian 16-bit sprite words per row |
| `flipper-frames.bin` | Nine groups of 43 rows. Each row has two 32-byte planes, each split into 8-byte slots for left even, left odd, right even, right odd |
| `table.json` | Flipper coordinates, lamp chains, ramp switches, trigger rectangles and target groups |

The collision planes encode kinds in least-significant-bit order. Lamp
masks in the JSON are base64-encoded, with the most-significant bit first
within each byte. The ramp rectangles use inclusive coordinates.
The `zones` field preserves floor and ramp event areas, target areas and
original event kinds. Its lamp references are zero-based group and lamp
indices. Hold and lock events include their recorded ball reset values.
The bundle is for media inspection. The standalone two-disk target uses
the DOS asset contract described above.

## Inspect an imported table

`pdview` reads an existing `AmigaMedia` directory directly. On Windows,
run it beside that directory and use a new PNG output name.

    .\pdview.exe -amiga-media "AmigaMedia" -table 1 -overlay ramps -png steel-ramps.png
    .\pdview.exe -amiga-media "AmigaMedia" -table 1 -overlay flippers -pose 16 -png steel-flippers.png
    .\pdview.exe -amiga-media "AmigaMedia" -table 1 -overlay zones -png steel-zones.png

Table numbers 0–3 select Ignition, Steel Wheel, Beat Box and Nightmare.
Omit the overlay for the indexed playfield or choose `floor`, `ramps`,
`occlusion`, `ramp-occlusion`, `switches`, `lamps`, `flippers`,
`zones` or `ramp-zones`.
The floor view includes all 532 stored rows. In the switches view,
blue outlines select the ramp layer and yellow outlines select the floor.
`-pose` selects flipper positions 0–16 and defaults to 0.
The zone overlays show ball, sprite and contact trigger rectangles in
blue, yellow, orange and pink. Target groups and targets are green.
An export without `zones` in `table.json` needs a fresh import for these
two overlays.

If your earlier export lacks `ramp-ball-occlusion.bin`, export to a
new directory before inspecting the ramp occlusion and flippers on
Steel Wheel, Beat Box and Nightmare. The geometry views can use either
export for their floor and ramp collision layers.

## Playable tracker modules

    go run ./cmd/pdimport -amiga-music "/path/to/disk1.ipf" "/path/to/disk2.ipf" "/path/to/new-music"

On Windows, run from PowerShell in the folder containing the importer.

    .\pdimport.exe -amiga-music "PinballDreams_Disk1.ipf" "PinballDreams_Disk2.ipf" "AmigaMusic"

The new directory contains INTRO.MOD, SELECT.MOD and LEVEL1.MOD
through LEVEL4.MOD. These are standard four-channel modules with
the Amiga edition's own order lists, notes, instrument settings and
samples. Use a MOD player to play them.

## Sample banks

    go run ./cmd/pdimport -amiga-audio "/path/to/disk1.ipf" "/path/to/disk2.ipf" "/path/to/new-audio"

This route writes the same six instrument banks as signed 8-bit PCM.
The import leaves source disks and existing destinations intact.
Keep original media and exports private.

The shared `trilogy/media` package checks source fingerprints. It
decodes the custom game tracks in IPF, validates their checksums and
unpacks the required PowerPacker blocks. The ADF and IPF inputs yield
identical modules and sample banks. Existing DOS and Deluxe imports
still use `pdimport SOURCE NEW_DIRECTORY`.

## Static playfields

    go run ./cmd/pdimport -amiga-playfields "/path/to/disk2.ipf" "/path/to/new-playfields"

On Windows, from PowerShell:

    .\pdimport.exe -amiga-playfields "PinballDreams_Disk2.ipf" "AmigaPlayfields"

This writes `Ignition.png`, `SteelWheel.png`, `BeatBox.png` and
`Nightmare.png`. Each is a 320×512 indexed image with the original
EHB palette. Disk 2 supplies the playfield data and the palette.
