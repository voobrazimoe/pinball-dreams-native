package engine

import (
	"errors"

	"pinballdreams/internal/dos"
)

// Action is a logical control, whatever key or button works it.
type Action uint32

const (
	Left Action = iota
	Right
	Spring
	Tilt
)

// keyPulseTick is how many frames a key press from Key stays down. The
// high score entry reads the keys every 6 frames, so a shorter press
// can be missed.
const keyPulseTick = 8

// DOS make codes of the keys the engine itself uses.
const (
	keyEsc   = 0x01
	keyTab   = 0x0F
	keyEnter = 0x1C
	keyP     = 0x19
	keyS     = 0x1F
	keyV     = 0x2F
	keyH     = 0x23
	keyM     = 0x32
	keySpace = 0x39
	keyF1    = 0x3B
	keyF10   = 0x44
	keyUp    = 0xC8
	keyDown  = 0xD0
	keyLeft  = 0xCB
	keyRight = 0xCD
	keyY     = 0x15
	keyN     = 0x31
)

// SetAction holds or releases a logical control. The game tests the keys
// its options name (DDPCOPTN.BIN, defaults Shift, Shift, Space, Down; the
// shipped file sets both Ctrl keys for the flippers), so the action sets the
// key_state bit of the binding the game has loaded, whatever key that is.
func (e *Engine) SetAction(a Action, down bool) error {
	if e.intro {
		return nil
	}
	var binding string
	if e.InMenu() {
		// the menu moves its pointer with the cursor keys: the left
		// flipper up, the right flipper and the spring down; at the top
		// or bottom edge the menu scrolls
		switch a {
		case Left:
			e.m.SetKey(keyUp, down)
		case Right, Spring:
			e.m.SetKey(keyDown, down)
		case Tilt:
			// Space: a key for the options' key definition
			e.m.SetKey(keySpace, down)
		}
		return nil
	}
	switch a {
	case Left:
		binding = "key_left_flipper"
	case Right:
		binding = "key_right_flipper"
	case Spring:
		binding = "key_plunger"
	case Tilt:
		binding = "key_nudge"
		if e.ended {
			return nil
		}
		if down {
			e.nudgeDown, e.nudgeUp, e.nudgeHeld = e.ticks, 0, true
		} else if e.nudgeHeld && e.ticks < e.nudgeDown+keyPulseTick {
			e.nudgeUp = e.nudgeDown + keyPulseTick
			return nil
		} else {
			e.nudgeHeld = false
		}
	default:
		return errors.New("unknown action")
	}
	if !e.ended {
		e.m.SetBinding(binding, down)
	}
	return nil
}

// Key presses a DOS make code for a few frames (F1-F4, Esc, letters).
// Tab switches to the next table, on the host's clock of the last Advance.
func (e *Engine) Key(code uint8) {
	if code == keyTab && e.menu == nil {
		next := (e.table + 1) % TableCount
		if e.m.Selector != nil {
			next = (e.table/4)*4 + (e.table+1)%4
		}
		e.SetTable(next, e.now)
		return
	}
	if code == keyEnter && !e.ended && e.m != e.menu {
		// Enter, as in Fantasies: starts a game for one player in the
		// attract mode (F1) and takes the letter in the high score entry
		// (the nudge key)
		switch e.m.DataByte("game_state") & 0x0F {
		case 2:
			code = keyF1
		case 7:
			code = e.m.BindingCode("key_nudge")
		}
	}
	if e.ended {
		return
	}
	if e.intro {
		e.skipIntro = true
		return
	}
	if e.clip {
		e.skipClip = true
		return
	}
	e.m.SetKey(code, true)
	e.pulses[code] = keyPulseTick
}

// releaseInput lets go of everything the host holds, for when it will not
// hear of the releases: it lost the focus. A pulled plunger goes back
// without a shot, as in Fantasies.
func (e *Engine) releaseInput() {
	if e.ended {
		return
	}
	e.releaseKeys(e.m)
	e.nudgeHeld, e.nudgeUp = false, 0
	e.mouseHeld, e.mousePull = false, 0
	e.touch = touch{}
	if e.MousePlunger() {
		e.PullPlunger(0)
	}
}

// pauseForFocus asks for the game's own pause, as Fantasies does when its
// window loses the focus. The steps show the pause text in the window that
// stays behind; their sound is dropped.
func (e *Engine) pauseForFocus() {
	if !e.Playing() || e.host.Question {
		return
	}
	e.pauseDue = true
	for i := 0; i < 3 && !e.ended; i++ {
		e.step()
	}
	e.pcm = e.pcm[:0]
	e.render()
}

// pressPause holds P until the game has paused. A held ball or a lost one
// comes first; in the lane, where the ball waits anyway, and outside a game
// there is nothing to pause.
func (e *Engine) pressPause() {
	if !e.pauseDue {
		return
	}
	if !e.Playing() || e.host.Question {
		e.pauseDue = false
		return
	}
	state := e.m.DataByte("game_state") & 0x0F
	e.m.SetKey(keyP, state == 5)
	e.pauseDue = state == 4 || state == 5 || state == 6
}

// releaseKeys lets go of m's keys and mouse button. The menu and the high
// score entry wait until no key is down, so one left behind stops them.
func (e *Engine) releaseKeys(m *dos.Machine) {
	m.ReleaseKeys()
	m.Mouse.Buttons = 0
	e.clickFrames = 0
	clear(e.pulses)
}

// Key is a key press from the host: S, M and H work during play, V at a table
// but not where a name is typed, the rest goes
// to the game.
func (c *Core) Key(code uint8) {
	switch {
	case code == keyS && c.crt.Supported && c.e.Playing():
		c.cycleCRT()
		return
	case code == keyM && c.e.Playing():
		c.cycleMusic()
		return
	case code == keyH && c.e.Playing():
		c.switchHeadphones()
		return
	case code == keyV && !c.e.ended && c.e.AtTable() && !c.e.host.Initials:
		c.cycleView()
		return
	}
	before := c.e.Table()
	c.e.Key(code)
	if t := c.e.Table(); t != before {
		saveTable(c.state, t)
	}
}

// Gamepad: shoulders and triggers are the flippers, A or Down the plunger,
// B or Y a nudge, Start the first player's game, Back Esc. padMenu has the
// buttons of the menus and prompts.
func (c *Core) Gamepad(kind, a, b int) error {
	if kind == 1 {
		act := Left
		if a == 5 {
			act = Right
		}
		c.holdPad(11+a, b > 8000)
		return c.e.SetAction(act, b > 8000)
	}
	if kind == 3 { // the pad is gone: its buttons go up
		for button := range 32 {
			if c.pad&(1<<button) != 0 {
				c.Gamepad(0, button, 0)
			}
		}
		return nil
	}
	if kind != 0 || a < 0 || a > 31 {
		return nil
	}
	down := b != 0
	c.holdPad(a, down)
	if c.e.padMenu(a, down) {
		return nil
	}
	switch a {
	case 9, 15:
		c.e.SetAction(Left, down)
	case 10, 16:
		c.e.SetAction(Right, down)
	case 0, 12:
		c.e.SetAction(Spring, down)
	case 1, 3:
		c.e.SetAction(Tilt, down)
	case 6:
		if down {
			c.e.Key(keyF1)
		}
	case 4:
		if down {
			c.e.Key(keyEsc)
		}
	}
	return nil
}

func (c *Core) holdPad(button int, down bool) {
	if down {
		c.pad |= 1 << button
	} else {
		c.pad &^= 1 << button
	}
}

// padMenu works everything but a table with a pad: A skips the intro and
// presses what the pointer or the settings row is on, the D-pad moves. The
// DOS selector has no cursor, so A, B, X and Y are its four tables and Start
// its settings. A and B answer the quit question. False leaves the button to
// the table.
func (e *Engine) padMenu(button int, down bool) bool {
	press := func(code uint8) {
		if down {
			e.Key(code)
		}
	}
	const back = 4
	switch {
	case e.ended || button == back:
		return false
	case e.intro || e.clip:
		press(keySpace)
	case e.host.Question:
		switch button {
		case 0:
			press(keyY)
		case 1:
			press(keyN)
		}
	case !e.InMenu():
		return false
	case !e.m.Mouse.Present && !e.inOptions:
		switch button {
		case 0, 1, 2, 3:
			press(keyF1 + uint8(button))
		case 6:
			press(keyF10)
		case 11, 12, 13, 14:
			press(keySpace) // the other page: tables or high scores
		}
	default:
		// the pointer follows the held extended key, the settings screens
		// count presses of the plain one
		arrow := func(held, plain uint8) {
			e.m.SetKey(held, down)
			if plain != 0 {
				press(plain)
			}
		}
		switch button {
		case 0:
			press(keyEnter)
		case 11:
			arrow(keyUp, 0x48)
		case 12:
			arrow(keyDown, 0x50)
		case 13:
			arrow(keyLeft, 0)
		case 14:
			arrow(keyRight, 0)
		}
	}
	return true
}

// MouseMove moves the menu's pointer on both axes; the menu
// scrolls when the pointer reaches the top or bottom edge.
func (e *Engine) MouseMove(dx, dy int) {
	switch {
	case e.InMenu():
		e.m.Mouse.Move(dx, dy)
	case dy != 0 && e.MousePlunger():
		// pulling the mouse back pulls the plunger, as in Fantasies
		e.mousePull = max(0, min(mousePullMax, e.mousePull+dy))
		e.mouseHeld = true
	}
}

// Click presses the menu's left mouse button for a few frames.
func (e *Engine) Click() {
	if e.clip {
		e.skipClip = true
		return
	}
	if e.intro {
		e.Key(keySpace) // the intro ends on any key
		return
	}
	switch {
	case e.InMenu():
		e.m.Mouse.Buttons |= 1
		e.clickFrames = keyPulseTick
	case e.host.Pulling:
		e.host.Pulling = false
	case e.MousePlunger():
		// a click lets the plunger go
		e.mousePull = 0
	}
}

// mousePullMax caps how far back the mouse counts (host counts), so that
// a short move forward lets the plunger go.
const mousePullMax = 64

// MousePlunger tells whether the mouse works the plunger now: a ball
// waits in the plunger lane (game state 3).
func (e *Engine) MousePlunger() bool {
	return !e.ended && e.m != e.menu && e.m.DataByte("game_state")&0x0F == 3
}

// mousePlunger holds the plunger key while the mouse is pulled back, as
// Fantasies does: the game pulls a step a frame while the key is down (the
// mouse cannot pull faster) and shoots when it goes up, on a click or when
// the mouse goes forward again.
func (e *Engine) mousePlunger() {
	if !e.mouseHeld {
		return
	}
	if !e.MousePlunger() {
		e.mouseHeld, e.mousePull = false, 0
		return
	}
	down := e.mousePull > 0
	e.m.SetBinding("key_plunger", down)
	if !down {
		e.mouseHeld = false
	}
}
