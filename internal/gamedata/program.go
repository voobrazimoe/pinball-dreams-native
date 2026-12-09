// Package gamedata loads a table of Pinball Dreams from the player's own
// copy of the game: the playfield picture, its palette, the collision
// layers and the per-table values the original program sets up.
//
// Nothing of the game ships with the port. The offsets below are where the
// original programs keep things, found in our disassembly (hints/).
package gamedata

// Program describes one of the two game programs of Pinball Dreams Deluxe.
type Program struct {
	Name   string    // PD.EXE or PD2.EXE
	Folder string    // folder of the program in the installation
	Exts   [4]string // file extension of each table, by table number
	// Segments, relative to the load segment.
	Code, Graphics, Data uint16
	// table_setup_0..3: they store the table's values with
	// mov word [var], imm16.
	Setup [4]uint16
	Vars  Vars
}

// Vars are the data segment offsets of the values a table setup stores.
type Vars struct {
	PaletteOffset, PaletteCount, LampOff, LampOn      uint16
	BallStartX, BallStartY, PlungerExitX, MirrorWidth uint16
	EventList, TargetRectsLo, TargetRectsHi           uint16
	BumperRectsLo, BumperRectsHi                      uint16
	SlingshotRectsLo, SlingshotRectsHi                uint16
}

// Programs are PD.EXE (first disk) and PD2.EXE (second disk).
var Programs = [2]Program{
	{
		Name: "PD.EXE", Folder: "DREAMS1",
		Exts: [4]string{"IGN", "STW", "BBX", "NTM"},
		Code: 0x0000, Graphics: 0x0570, Data: 0x08BD,
		Setup: [4]uint16{0x0788, 0x08EC, 0x0A50, 0x0BBA},
		Vars: Vars{
			PaletteOffset: 0x8CEA, PaletteCount: 0x89C1,
			LampOff: 0x89C3, LampOn: 0x89C5,
			BallStartX: 0x8CE1, BallStartY: 0x8CE5,
			PlungerExitX: 0x89BF, MirrorWidth: 0x975D,
			EventList:     0x9754,
			TargetRectsLo: 0x84A0, TargetRectsHi: 0x84A2,
			BumperRectsLo: 0x84A4, BumperRectsHi: 0x84A6,
			SlingshotRectsLo: 0x84A8, SlingshotRectsHi: 0x84AA,
		},
	},
	{
		Name: "PD2.EXE", Folder: "DREAMS2",
		Exts: [4]string{"UND", "SFR", "MNG", "STT"},
		Code: 0x0000, Graphics: 0x054B, Data: 0x088F,
		Setup: [4]uint16{0x0780, 0x08E4, 0x0A48, 0x0BB2},
		Vars: Vars{
			PaletteOffset: 0x8CFB, PaletteCount: 0x89D2,
			LampOff: 0x89D4, LampOn: 0x89D6,
			BallStartX: 0x8CF2, BallStartY: 0x8CF6,
			PlungerExitX: 0x89D0, MirrorWidth: 0x976E,
			EventList:     0x9765,
			TargetRectsLo: 0x84B1, TargetRectsHi: 0x84B3,
			BumperRectsLo: 0x84B5, BumperRectsHi: 0x84B7,
			SlingshotRectsLo: 0x84B9, SlingshotRectsHi: 0x84BB,
		},
	},
}
