//go:build recomp

// Command pdengine is the engine library the native hosts link
// (-buildmode=c-archive or c-shared). The ABI and the hosts are shared with
// Pinball Fantasies (trilogy module); this package only plugs the Dreams
// engine in. Build with recomp,pdnative (see docs/recomp.md).
package main

import (
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballdreams/internal/deluxe"
	"pinballdreams/internal/engine"
	"pinballdreams/internal/tables"
)

var programs = engine.Programs{
	PD:    tables.PD(),
	PD2:   tables.PD2(),
	Menu:  deluxe.Program(),
	Intro: true,
}

func init() {
	hostabi.Register(func(data, state string, ns int64) (hostabi.Core, error) {
		return engine.LoadCore(programs, data, state, ns)
	})
}

func main() {}
