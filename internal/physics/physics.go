// Package physics is the hand-written port of the ball physics of PD.EXE
// and PD2.EXE. While the rest of the game still runs as the translation
// (docs/recomp.md), each ported routine replaces its translated twin
// through x86.CPU.Ports and works on the same memory, so the two can be
// checked against each other call by call (Check).
//
// The ports are written from what the routines do, as documented in
// docs/mechanics.md, not instruction by instruction: only the results the
// rest of the game reads (memory and the registers its callers use) are
// kept the same.
package physics

import (
	"fmt"

	"pinballdreams/internal/x86"
)

// Ball is the physics state of one program, read and written in place in
// the game's data segment.
type Ball struct {
	c  *x86.CPU
	ds uint16
	v  vars
}

// vars are the data segment offsets of the state, by hints name.
type vars struct {
	ballX, ballY, ballDX, ballDY uint16
	stepX, stepY, dirX, dirY     uint16 // pixels to cross and their direction
	stepsLeft, walk              uint16
}

// Routines are the names of the routines this package replaces.
var Routines = []string{"ball_step_deltas"}

// Install replaces the routines of the program bound to c. names and
// vars are the program's tables from its hints file; ds is its data
// segment.
func Install(c *x86.CPU, names, vars map[string]uint16, ds uint16) (*Ball, error) {
	b := &Ball{c: c, ds: ds}
	if err := b.v.load(vars); err != nil {
		return nil, err
	}
	if c.Ports == nil {
		c.Ports = map[uint16]func(){}
	}
	ports := map[string]func(){
		"ball_step_deltas": b.stepDeltas,
	}
	for _, n := range Routines {
		a, ok := names[n]
		if !ok {
			return nil, fmt.Errorf("physics: no routine %s", n)
		}
		f := ports[n]
		c.Ports[a] = func() {
			f()
			c.Ret = c.Pop()
		}
	}
	return b, nil
}

func (v *vars) load(m map[string]uint16) error {
	for _, f := range []struct {
		p    *uint16
		name string
	}{
		{&v.ballX, "ball_x"}, {&v.ballY, "ball_y"},
		{&v.ballDX, "ball_dx"}, {&v.ballDY, "ball_dy"},
		{&v.stepX, "step_x"}, {&v.stepY, "step_y"},
		{&v.dirX, "dir_x"}, {&v.dirY, "dir_y"},
		{&v.stepsLeft, "steps_left"}, {&v.walk, "walk_balance"},
	} {
		a, ok := m[f.name]
		if !ok {
			return fmt.Errorf("physics: no variable %s in the hints", f.name)
		}
		*f.p = a
	}
	return nil
}

func (b *Ball) rb(a uint16) uint8     { return b.c.RB(b.ds, a) }
func (b *Ball) rw(a uint16) uint16    { return b.c.RW(b.ds, a) }
func (b *Ball) wb(a uint16, v uint8)  { b.c.WB(b.ds, a, v) }
func (b *Ball) ww(a uint16, v uint16) { b.c.WW(b.ds, a, v) }
