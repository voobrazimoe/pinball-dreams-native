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
| `ramp-ball-occlusion.bin` | The separate 516-row occlusion region for ramp play |
| `ball-sprite.bin` | 15 rows with four big-endian 16-bit sprite words per row |
| `flipper-frames.bin` | Nine groups of 43 rows. Each row has two 32-byte planes, each split into 8-byte slots for left even, left odd, right even, right odd |
| `table.json` | Ball serve point, flipper coordinates, lamp chains, ramp switches, trigger rectangles, event collision writes and target groups |

The collision planes encode kinds in least-significant-bit order. Lamp
masks in the JSON are base64-encoded, with the most-significant bit first
within each byte. The ramp rectangles use inclusive coordinates.
The `zones` field preserves floor and ramp event areas, target areas and
original event kinds. Its lamp references are zero-based group and lamp
indices. Hold and lock events include their recorded ball reset values.
Ball zones with a linked collision write carry its byte offset, width and
replacement rows. Target records of kinds 1 and 8 include a
`collisionReset` with the same format. The bundle supports media inspection
and collision comparisons. Playing the Amiga tables still requires Amiga
physics and rules.

## Inspect an imported table

`pdview` reads an existing `AmigaMedia` directory directly. On Windows,
run it beside that directory and use a new PNG output name.

    .\pdview.exe -amiga-media "AmigaMedia" -table 1 -overlay ramps -png steel-ramps.png
    .\pdview.exe -amiga-media "AmigaMedia" -table 1 -overlay flippers -pose 16 -png steel-flippers.png
    .\pdview.exe -amiga-media "AmigaMedia" -table 1 -overlay zones -png steel-zones.png

Table numbers 0–3 select Ignition, Steel Wheel, Beat Box and Nightmare.
Omit the overlay for the indexed playfield or choose `floor`,
`floor-with-flippers`, `ramps`,
`occlusion`, `ramp-occlusion`, `switches`, `lamps`, `flippers`,
`zones` or `ramp-zones`.
The floor view includes all 532 stored rows. In the switches view,
blue outlines select the ramp layer and yellow outlines select the floor.
`-pose` selects flipper positions 0–16 and defaults to 0. The
`floor-with-flippers` view shows the collision kinds after adding
both footprints to the floor at that pose.
The zone overlays show ball, sprite and contact trigger rectangles in
blue, yellow, orange and pink. Target groups and targets are green.
An export without `zones` in `table.json` needs a fresh import for these
two overlays.

Use `-collision-events` with `floor`, `floor-with-flippers` or `ramps`
to preview the writes from selected ball zones in the order given. The
event IDs come from that layer's `zones` records in `table.json`. Use a
fresh export to preview event writes from an older bundle.

    .\pdview.exe -amiga-media "AmigaMedia" -table 0 -overlay floor-with-flippers -pose 16 -collision-events 4,1,0 -png ignition-after-launch.png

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
