# Amiga Dreams media import

The importer recognizes the two verified ADFs and the two verified
SPS/CAPS IPFs of Pinball Dreams (1992). Supply disk 1 and disk 2 in either
order. A mixed ADF and IPF pair is also supported.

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
| `ball-sprite.bin` | 15 rows with four big-endian 16-bit sprite words per row |
| `flipper-frames.bin` | Nine groups of 43 rows. Each row has two 32-byte planes, each split into 8-byte slots for left even, left odd, right even, right odd |
| `table.json` | Original flipper coordinates, lamp chains and ramp-switch rectangles |

The collision planes encode kinds in least-significant-bit order. Lamp
masks in the JSON are base64-encoded, with the most-significant bit first
within each byte. The ramp rectangles use inclusive coordinates.
The bundle is for media inspection. Loading a playable Amiga table still
requires an adapter for the Amiga collision model, animations and rules.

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
