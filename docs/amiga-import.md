# Amiga Dreams media import

The audio import recognizes the two verified ADFs and the two verified
SPS/CAPS IPFs of Pinball Dreams (1992). Supply disk 1 and disk 2 in either
order. A mixed ADF and IPF pair is also supported.

    go run ./cmd/pdimport -amiga-audio "/path/to/disk1.ipf" "/path/to/disk2.ipf" "/path/to/new-audio"

The new directory gets six signed 8-bit sample banks, in `.pcm` files
named INTRO, SELECT and LEVEL1 through LEVEL4. Each bank concatenates
the original MOD instruments. The import does not change the disks or
an existing destination. Keep original media and exports private.

The shared `trilogy/media` package recognizes source fingerprints.
It decodes the custom game tracks in IPF, validates checksums, and
unpacks the required PowerPacker blocks. The two encodings give
identical sample banks. Existing DOS and Deluxe game imports still
use `pdimport SOURCE NEW_DIRECTORY`.

A sample bank contains only instrument data. A playable Amiga import
also needs its own song orders, packed note streams, graphics, and
table data. This command produces an audio export for that work.
