# Amiga Dreams media import

The importer recognizes the two verified ADFs and the two verified
SPS/CAPS IPFs of Pinball Dreams (1992). Supply disk 1 and disk 2 in either
order. A mixed ADF and IPF pair is also supported.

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

A playable Amiga installation also requires the animated graphics
and table data.
