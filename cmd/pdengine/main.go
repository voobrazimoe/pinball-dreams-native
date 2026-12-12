//go:build recomp

// Command pdengine is the engine library the native hosts link
// (-buildmode=c-archive or c-shared). The ABI and the hosts are shared with
// Pinball Fantasies (trilogy module); this package only plugs the Dreams
// engine in. Build with recomp,pdnative (see docs/recomp.md).
package main

import (
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballdreams/build/gen/pd"
	"pinballdreams/build/gen/pd2"
	"pinballdreams/internal/deluxe"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/engine"
	"pinballdreams/internal/x86"
)

var programs = engine.Programs{
	PD:    dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
	PD2:   dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
	Menu:  deluxe.Program(),
	Intro: true,
}

func init() {
	hostabi.Register(func(data, state string, ns int64) (hostabi.Core, error) {
		return engine.LoadCore(programs, data, state, ns)
	})
}

func main() {}
