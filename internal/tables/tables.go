//go:build recomp

// Package tables joins the generated table layouts (build/gen) with the
// code that runs them: the program records the engine and the tools load.
package tables

import (
	"pinballdreams/build/gen/pd"
	"pinballdreams/build/gen/pd2"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/x86"
)

// PD is PD.EXE: Ignition, Steel Wheel, Beat Box and Nightmare.
func PD() dos.Program {
	return dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup}
}

// PD2 is PD2.EXE: Neptune, Safari, Revenge and Stall Turn.
func PD2() dos.Program {
	return dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup}
}
