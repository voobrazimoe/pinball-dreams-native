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
| `PD.PDA` | The 13 packed spans are listed below. Disk 2 supplies table art and some table records. Disk 1 supplies selector resources, as verified below. Both the missing mappings and the exact digest block this output. |
| `PDTIT.VGA` | Disk 1 supplies four 320-pixel-wide picture strips. Compose a 320×200 indexed page and place the remapped palette in `PD.PDA`. The DOS selector layout and prompts need mapping. |
| `HIGHSCOR.VGA` | Disk 1 supplies the clean high-score background. Lay it out as a 320×200 chunky indexed page with space for the engine's score glyphs and captions, and a separate palette in `PD.PDA`. |
| `FLIPPERS.SPR` | Disk 2 supplies 17 poses per side in two planes. Decode coverage, then map five poses per side to the DOS sprite rectangles and byte mask levels. The ten little-endian record offsets, widths, heights, padding and mask levels must match the consumer. Pose and mask-level correspondence remains unverified. |
| `SELECT.MOD` | Disk 1 selector track. Expand the packed orders, note events, loop points and instrument data into a four-channel MOD. |
| `LEVEL1.MOD`, `LEVEL2.MOD`, `LEVEL3.MOD`, `LEVEL4.MOD` | The four Disk 2 table sound banks, in table order. Use the same MOD conversion. The runtime also needs the separate order and effect mappings in `PD.PDA`. |
| `TABLE2M.IGN`, `TABLE2M.STW`, `TABLE2M.BBX`, `TABLE2M.NTM` | The four Disk 2 static fields. Unpack six interleaved EHB planes to 320×512 chunky indices. Expand 32 RGB444 colors plus their half-bright variants, then map and quantize them to the DOS VGA RGB6 palette banks used by each setup. Lamp and sprite indices need a compatible mapping. |
| `TBLDETLO.IGN`, `TBLDETLO.STW`, `TBLDETLO.BBX`, `TBLDETLO.NTM` | Disk 2 has a 532-row, three-plane floor per table. Align the 512 output rows to DOS coordinates and reduce the filled regions to sparse collision cells. The DOS kind and second byte must come from a verified material, angle and event mapping. |
| `TBLDETHI.STW`, `TBLDETHI.BBX`, `TBLDETHI.NTM` | Disk 2 has a second 512-row layer and ramp switch rectangles for these tables. Convert as for the floor and map the switches to the DOS events that select the layer. The standalone contract has no `TBLDETHI.IGN`. |
| `HISCORES.PD1` | Optional external seed. The original 16 Amiga defaults have a verified BCD layout and can supply the optional seed. With the file absent, the engine uses the default scores in `PD.PDA`. |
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
| `[070C0,0A590)` | `[0000,34D0)` | Graphics block. Disk 2 EHB palettes can supply the four table palette banks at packed offsets `1EA8`, `20D6`, `22AA`, `249C`. Convert RGB444 with half-bright expansion to RGB6 and match the consumer's palette slots. The two 3,200-byte score and caption font sheets at `[0000,1900)`, the remaining panel glyphs and sprite graphics, and the two 768-byte selector palettes in `[2E50,3450)` need verified Disk 1 or Disk 2 source mappings. The Disk 1 selector palettes and one glyph strip are identified below. The remaining graphics need a mapping. |
| `[0A5F9,10B71)` | `[34D0,9A48)` | Initialized table and UI records starting at `DS:00A7`. Disk 2 lamp groups, sprite data, ramp switches and target and event rectangles supply part of this block. Little-endian packing and rebasing have to preserve the DOS pointer targets. The current decoder supplies no DOS-shaped award and mode records, handler references, or complete sprite and UI tables. Amiga descriptor IDs are local to the source edition. |
| `[10B71,12596)` | `[9A48,B46D)` | Table and panel messages and their descriptors. The DOS loader splits this span around a missing message, then adjusts DOS text references. Disk 2 table text is confirmed below. The presentation strings, digit fields, control records and their correspondence to the DOS message slots are unverified. |
| `[1259F,125AB)` | `[B46D,B479)` | Four three-byte DOS table suffixes. Write `IGN`, `STW`, `BBX`, `NTM` in the imported Disk 2 table order. These are output format names. |
| `[125DB,12693)` | `[B479,B531)` | Physics descriptors and per-pose flipper heights starting at `DS:81BA`. Disk 2 supplies silhouettes and pivot positions. It has no verified mapping to the DOS collision span and height records or all required descriptors. Some far pointers, including the two TBLDET buffer addresses, are set by `unpackStandalone` itself. |
| `[12863,12888)` | `[B531,B556)` | Initials-entry alphabet, loaded at `DS:8285`. The corresponding Amiga score-entry glyph repertoire and mapping are unverified. A DOS alphabet cannot be inferred from geometric data. |
| `[128DA,1296A)` | `[B556,B5E6)` | Built-in score defaults, loaded at `DS:82FD`. Disk 1 and Disk 2 carry the same 16 Amiga records. The record conversion is described below. |
| `[128CA,128DA)` | `[B5E6,B5F6)` | Four selector score positions. Derive and verify these from the identified score background and font. The current decoder supplies no positions for this layout. |
| `[1C3E8,1C46A)` | `[B5F6,B678)` | Per-table song-order assignments. Disk 2 modules supply their order lists. Each order still needs a verified mapping to the DOS background, jingle and event request slots. |
| `[1C47E,1C48E)` | `[B678,B688)` | Music index and companion values for the four order groups. Once the slot mapping is known, encode offsets and the four module index bytes consumed by `standaloneMusic`. The bare order list does not identify those slots. |
| `[20C77,20CD4)` | `[B688,B6E5)` | Effect bank offsets, hardware periods and sample IDs. The extracted Disk 2 modules supply the sample bank. A verified per-event sample and period mapping for the DOS runtime requests has not been decoded. |
| `[128A3,128CA)` | `[B6E5,B70C)` | Selector caption and score alphabet. Needs the character order of a verified selector glyph sheet. The current Amiga decoder supplies neither the selector sheet nor its encoding. |
| `[1296A,12C64)` | `[B70C,BA06)` | NUL-delimited selector captions. Disk 1 contains selector strings and instructions. The existing DOS selector displays them using the packed font and its own keyboard controls. The layout and prompt mapping are unverified. |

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

### Two-disk feasibility check

The reference is the fresh standalone DOS import described above. The
Amiga search covered the four logical disk streams and every valid PP20
block found in them, including embedded blocks. The ADF and IPF pairs
each contained three blocks on Disk 1 and four on Disk 2. Both pairs gave
identical decoded collision masks, event zones and modules for this
check. The disks use a custom loader. The 68k payloads, including the
selector and each table, are flat code-and-data images. The scan included
their full contents and the uncompressed track data. It found no
standalone HUNK directory to split out, and used no disassembly.

| Disk and role | ADF PP20 offset | IPF PP20 offset |
| --- | ---: | ---: |
| 1, startup | `02C9E` | `0281E` |
| 1, selector and records screen | `46C54` | `4673C` |
| 1, selector module | `52DFE` | `528E6` |
| 2, Ignition | `0049E` | `0001E` |
| 2, Steel Wheel | `39558` | `38FB6` |
| 2, Beat Box | `6B2DE` | `6AD22` |
| 2, Nightmare | `A09E8` | `A0436` |

#### Table, physics and audio records

The signature percentage counts the union of DOS bytes covered by
matching 16-byte windows, after testing raw bytes and reversing the bytes
in each 16-bit or 32-bit word. DOS windows had a stride of two bytes from
the start of each span and at least five distinct byte values. The Amiga
search tested every start offset. An eight-byte pass with at least four
distinct values checked for shorter candidates. The percentages describe
literal signature coverage. Structured records were also compared
through their decoded fields and links, since those can survive a layout
change without matching a byte window.

| Packed range | Signature coverage, 16 bytes | Findings |
| --- | ---: | --- |
| `[34D0,9A48)` | 202 / 25,976 (0.78%) | Small matches include DOS `6D4A` at Ignition ADF block `9963`, DOS `71D6` at Steel Wheel `A557`, and consecutive index bytes at Beat Box `A9D6` and Steel Wheel `8B4F`. The latter runs repeat in several contexts. These matches identify no complete DOS records. Disk 2 provides confirmed analogs for target, lamp and event data, detailed below. |
| `[B479,B531)` | 70 / 184 (38.04%) | The entire seven-by-five 16-bit surface-parameter table at `[B479,B4BF)` matches after word swapping, including the zero row. Its offsets in Ignition, Steel Wheel, Beat Box and Nightmare are ADF `6E64`, `6DA4`, `6ECC`, `6E60` and IPF `6D08`, `6DC4`, `6EFA`, `6E4C`. The other 114 bytes still need a mapping. The DOS reader rebinds the flipper shape list, two collision buffers and the sine-table segment. The Amiga flipper origins and per-pose masks use their own layout and do not supply a verified DOS height or shape-list table. |
| `[B5F6,B6E5)` | 0 / 239 (0%) | The eight-byte pass found one 8-byte hit (3.35%) at DOS `B646`, repeated in unrelated areas such as Steel Wheel ADF `8B4C` and `8BE7`. No sound slot mapping was verified. The four Disk 2 module header/order/sample banks are the structural analogs. |

For the first span, the DOS setup resolves 16-bit addresses into group
lists, member chains, award records and event lists. In Amiga data the
table base is `$3000`. The 12-byte zone entries contain four big-endian
coordinate words and a 32-bit address. Traversing the list and member
links gives the same target-group and member counts on each floor
(`4/14`, `2/8`, `3/5`, `3/11` in table order), with the same
multiset of group sizes per table. This identifies structural analogs
for **12/12 groups and 38/38 target members**. Of these, **0/12 group
bounds and 0/38 member bounds** match exactly in the editions' own
coordinates. No bumper or sling rectangle matched either after
normalizing DOS exclusive right and bottom bounds. For example, the
Ignition ADF target and ball lists start at block offsets `7A70` and
`7AAC`, and their IPF equivalents start at `78FC` and `7938`.
Descriptors link to lamps or store ball resets. A member can therefore
be found by following its group's link independently of its address,
while DOS awards, handler selectors, lamp links and mode records still
need a field-level translation.

For the audio span, all **130/130** DOS order references are within the
corresponding Amiga modules' song lengths (55, 62, 49 and 65). This
checks the order operands. Mapping a DOS game request to an order is a
separate problem. Of 77 DOS effect slots, **51** reference nonempty,
byte-identical PCM in the same numbered Amiga MOD instrument
(19/19, 16/19, 8/20 and 8/19 by table). The full concatenated sample
banks agree, but some per-instrument boundaries differ. The four
little-endian order offsets and four effect offsets in the DOS span
point into DOS request arrays. Neither the engine's request assignments
nor the four DOS effect playback periods were verified in Amiga data.

#### Ignition collision packing against DOS

The first trial used every nonzero Amiga floor pixel adjacent to an
empty pixel in the four cardinal directions. It estimated the outward
normal from the binary occupancy in a 3×3 Sobel neighborhood, using the
first empty neighbor when the gradient was zero. For an outward normal `(nx,ny)`, the byte was
`round(atan2(ny,nx) × 256 / (2π)) − 65`, reduced modulo 256 to use the
[`ballBounce`](../internal/port/bounce.go) convention with screen Y
growing downward. When a contact pixel was inside an inclusive
`ball` zone or a matching `contact-3` or `contact-7` zone, the trial
stored DOS kind `1F` and the zone's original zero-based descriptor ID
in place of the angle. Other pixels kept their three-bit material
number. This measures a direct projection of the disk data.

A second trial dilated the binary mask with a seven-pixel disk before
sampling its boundary. Seven pixels is the shift visible on opposite
straight walls in the DOS reference, for example `x=298→305` and
`x=318→311` on row 350. For each boundary pixel of the expanded mask
the trial used the vector away from the nearest original contact
for its normal and copied that contact's material or event ID.
Both candidate files round-tripped in the probe, and the existing DOS
parser read both. Sizes include the empty-run markers and all three cell
arrays. The installer's size check is separate from the parser.

| Trial | Packed bytes (limit 16,000) | Cells | Exact DOS coordinates out of 4,576 | Exact kind and second byte at the same coordinate | Exact angles among comparable shared cells | Shared event coordinates |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| DOS `TBLDETLO.IGN` | 13,803 | 4,576 | 4,576 | 4,576 | — | 61 |
| Amiga mask boundary | 16,359 (+359) | 5,436 | 20 (0.44%) | 0 (0%) | 0 / 20 (0%) | 0 |
| Seven-pixel expansion | 13,344 (2,656 spare) | 4,415 | 2,650 (57.91%) | 52 (1.14%) | 54 / 2,458 (2.20%) | 0 |

Angular error is the shorter circular distance between byte values at
a shared coordinate. Event and one-way gate cells are excluded from the
angle sample. One unit is 1.40625 degrees.

| Error in byte units | 0 | 1–7 | 8–15 | 16–31 | 32–63 | 64–95 | 96–128 | Mean |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Amiga mask boundary | 0 | 0 | 0 | 1 | 9 | 9 | 1 | 90.35° |
| Seven-pixel expansion | 54 | 2,132 | 253 | 17 | 2 | 0 | 0 | 3.83° |

All 20 unexpanded coordinate matches are in the drain area, between
rows 478 and 501. After expansion the outer right wall
(`x=240–319, y=256–383`) shares 406 of 523 DOS contacts. The upper
left (`x=0–79, y=0–127`) shares 22 of 150. The largest expanded angle
errors are on the exit slopes at `(246,452)` (49 units) and
`(56,456)` (47 units). The experiment generated 428 and 441 event
cells respectively. Neither set shares a coordinate with the 61 DOS
event cells, so the exact event count is zero. The original DOS data
also has 11 one-way gate cells and kicker kinds absent from the direct
material mapping. The size limit is achievable for Ignition. A usable
event raster and DOS material mapping still need verification.

#### Selector, records, fonts and text

| Packed range | Confirmed source and DOS layout work |
| --- | --- |
| `[0000,34D0)` | The byte-identical Disk 1 selector blocks at ADF `46C54` and IPF `4673C` contain the four picture strips and the high-score page. The five 32-word RGB444 palettes are at block offsets `07D6`, `3572`, `630E`, `90AA` and `BE46`. Each is followed by 320-pixel-wide, five-plane interleaved rows. The four strips have 58 rows each. The first 180 rows after the fifth palette show the high-score background. Compose the strips and lay out the score page on separate 320×200 chunky canvases, remap their RGB6 palettes, and reserve the native caption line at y=189. A glyph strip readable from about `189BA` contains digits and uppercase letters. The DOS consumer needs two row-major 320×10 sheets of 8×10 glyphs, with transparent index zero. A second selector font with all punctuation and the table panel's DOS 16-segment glyph/plane lists remain unmapped. Disk 2 provides the table palettes separately. |
| `[9A48,B46D)` | All four Disk 2 table payloads contain panel text and hints. The start of the located text groups is around ADF block `88E2`, `9652`, `92D8` and `96A3` respectively. Of 161 printable DOS runs with at least ten characters after whitespace normalization and at least one letter, 97 raw runs occur verbatim on the Amiga disks and 104 match after folding case and whitespace. The remaining work is to assign messages to the DOS text slots, repack the descriptors and preserve placeholders. Amiga key hints and differently worded captions require their own mapping. |
| `[B531,B5F6)` | The same 16 default records occur in the raw logical Disk 1 at ADF `52D2E` and IPF `52816`, and on Disk 2 at ADF `D0FCE` and IPF `D09FC`. Each Amiga record contains four initials bytes (last byte a space) and eight big-endian BCD score bytes. Use three initials and the low six BCD bytes, already in display order. Eight numeric fields match DOS by table and rank after conversion. The Amiga names and the other eight scores should be preserved. The displayed letter and digit repertoire is available from the selector glyph strip, but the Amiga initials-entry alphabet was not located as a contiguous table. The confirmed high-score background provides layout for measuring the four text anchors. Write them as little-endian `x,y` words and check the four 11-pixel row steps fit. |
| `[B6E5,BA06)` | The selector block contains the caption and instructions streams near `1A5A6` and `1AA0F`. None of the 22 printable DOS caption runs tested appeared verbatim or matched after folding case and whitespace. Extract and wrap the Amiga lines for the DOS 40-glyph caption row, pack them as NUL-delimited entries, and assign glyph indices for the DOS consumer. Confirm the full character repertoire and map prompts to the existing selector controls. |

**Feasibility: the two disks cannot yet supply a complete `DREAMS1` for the current loader. Remaining gaps are the exact PDA digest, the DOS table/mode and flipper records, collision events and material mappings, audio request slots, and the remaining font, message and startup mappings.**

### Decisions needed before implementation

1. Approve an explicit standalone asset-reader extension for verified
   Amiga-derived PDA data while preserving the DOS and Deluxe paths.
   The exact-digest contract currently prevents even a complete asset
   conversion from opening the selector. The optional startup pack needs
   the same decision if the import must include the intro.
2. Resolve the remaining selector layout, glyph, message, table-record
   and sound-slot mappings. The two disks supply the default scores and
   the selector art.
3. Verify DOS-compatible event placement and collision materials. The
   Ignition size and angle measurements above cover two trials. DOS
   physics and rules stay the consumer.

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
