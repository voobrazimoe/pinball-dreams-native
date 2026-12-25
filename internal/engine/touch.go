package engine

import "pinballdreams/internal/dos"

// Phases of a finger on the picture, as in pf_engine_pointer.
const (
	touchDown = iota
	touchMove
	touchUp
	touchCancel
)

// touchSlop is how many rows a finger moves before it scrolls.
const touchSlop = 8

// touch is a finger on the Deluxe menu: a tap clicks where it lands, a
// drag scrolls the selector.
type touch struct {
	down, dragged bool
	tapped        bool // the button is down because of a tap, not a mouse
	y             int
}

// lift takes the pointer off the edge, where the selector would scroll on.
func (t *touch) lift(m *dos.Mouse) {
	t.tapped = false
	if !t.down {
		_, _, minY, maxY := m.Range()
		m.Move(0, (minY+maxY)/2-m.Y)
	}
}

// PointerMenu tells whether the running screen is worked with a pointer:
// the Deluxe menu, its options and its history.
func (e *Engine) PointerMenu() bool { return e.InMenu() && !e.clip && e.m.Mouse.Present }

// Touch puts a finger on pixel x, y of the frame.
func (e *Engine) Touch(phase, x, y int) {
	if e.intro || e.clip {
		if phase == touchUp {
			e.Click()
		}
		return
	}
	if !e.PointerMenu() || e.img == nil {
		e.touch = touch{}
		return
	}
	m, t := &e.m.Mouse, &e.touch
	_, _, minY, maxY := m.Range()
	at := func() {
		// a mouse counts 640 across every mode, and the rows of the mode
		size, rows := e.img.Rect.Size(), 200
		if size.X == 640 {
			rows = size.Y
		}
		m.Move(x*640/size.X-m.X, y*rows/size.Y-m.Y)
	}
	switch phase {
	case touchDown:
		*t = touch{down: true, y: y}
	case touchMove:
		if !t.down {
			return
		}
		switch d := y - t.y; {
		case d <= -touchSlop:
			t.dragged = true
			m.Move(0, maxY-m.Y) // the bottom edge scrolls down
		case d >= touchSlop:
			t.dragged = true
			m.Move(0, minY-m.Y)
		}
	case touchUp:
		if !t.down {
			return
		}
		t.down = false
		if t.dragged {
			t.lift(m)
			return
		}
		at()
		t.tapped = true // step lifts the pointer when the button goes up
		e.Click()
	case touchCancel:
		t.down = false
		t.lift(m)
	}
}

// PullPlunger holds the plunger at t of 32 while a ball waits in the lane;
// Click lets it go.
func (e *Engine) PullPlunger(t int) {
	if !e.MousePlunger() {
		e.host.Pulling = false
		return
	}
	e.host.Pulling, e.host.Pull = true, uint16(max(0, min(32, t)))
	// A cancelled touch ends at 0 without a Click; the keys and the gamepad
	// must be able to pull again.
	e.dropPull = t <= 0
}
