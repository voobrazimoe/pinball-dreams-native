package engine

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"pinballdreams/internal/dos"
	"pinballdreams/internal/port"
)

// A suspended game keeps the game in progress when the system ends the app
// in the background, as Android does. As in Fantasies it is not a save: it
// is written only when the app loses the focus during a game, and removed
// when the app comes back or the next launch reads it.
//
// The table's code runs on a Go stack, which cannot be written to a file.
// Between two game states only the main loop is on it, so the engine copies
// the machine when a state begins, and the next launch begins that state
// again: the pause, the ball in the lane, the lost ball. Play itself needs
// no copy, because losing the focus pauses it first.

// suspendedName is the file in the state folder, the name Fantasies uses.
const suspendedName = "suspended-game.pfs"

const suspendedVersion = 1

type suspended struct {
	Version int
	Table   int
	Base    [32]byte // the table's program as loaded: a changed one is refused
	State   uint8
	Machine *dos.Saved
}

// Game states (game_state in the hints).
const (
	stateServe    = 3
	stateHeld     = 4
	statePlay     = 5
	stateLost     = 6
	stateGameOver = 7
	statePause    = 8
	stateTilt     = 9
)

// programSum is of the loaded program without its command line, which the
// selectors write in different ways.
func programSum(m *dos.Machine) [32]byte { return sha256.Sum256(m.C.Mem[dos.LoadSeg*16:]) }

// watch copies table's machine at the start of each state a game can go on
// from. It runs on the machine's goroutine, while the host waits.
func (e *Engine) watch(m *dos.Machine, b *port.Ball, table int) {
	base := programSum(m)
	b.OnState = func(state uint16) {
		switch state {
		case statePlay: // one frame each; pausing leaves it
		case stateServe, stateHeld, stateLost, stateGameOver, statePause, stateTilt:
			e.last = &suspended{Version: suspendedVersion, Table: table, Base: base, State: uint8(state), Machine: m.Save()}
		default:
			e.last = nil
		}
	}
}

// resumeTable puts the suspended game into its table, just loaded.
func (e *Engine) resumeTable(m *dos.Machine, b *port.Ball, s *suspended) error {
	if s.Base != programSum(m) {
		return errors.New("it is of other game data")
	}
	if err := m.Restore(s.Machine); err != nil {
		return err
	}
	m.ReleaseKeys()
	m.Start = b.Continue
	// the lane and the pause wait for the player; the rest runs on
	e.pauseDue = s.State == stateHeld || s.State == stateLost
	return nil
}

// suspendedGame is the game a restart would lose, or nil.
func (e *Engine) suspendedGame() *suspended {
	s := e.last
	if s == nil || e.ended || e.m == e.menu || e.host.Scored || e.m.DataByte("game_state")&0x0F != s.State {
		return nil
	}
	if s.State == stateServe {
		// players join and the score goes on in the lane; its state can
		// begin again from any frame of it
		s.Machine.Update(e.m)
	}
	return s
}

func suspendedPath(state string) string { return filepath.Join(state, suspendedName) }

func removeSuspended(state string) {
	if state == "" {
		return
	}
	if err := os.Remove(suspendedPath(state)); err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(os.Stderr, "could not remove the suspended game:", err)
	}
}

// saveSuspended writes the game in progress, or removes a stale file when
// there is none.
func saveSuspended(state string, s *suspended) {
	if state == "" {
		return
	}
	if s == nil {
		removeSuspended(state)
		return
	}
	var b bytes.Buffer
	z, _ := gzip.NewWriterLevel(&b, gzip.BestSpeed)
	err := gob.NewEncoder(z).Encode(s)
	if e := z.Close(); err == nil {
		err = e
	}
	tmp := suspendedPath(state) + ".tmp"
	if err == nil {
		err = os.WriteFile(tmp, b.Bytes(), 0o600)
	}
	if err == nil {
		err = os.Rename(tmp, suspendedPath(state))
	}
	if err != nil {
		os.Remove(tmp)
		removeSuspended(state)
		fmt.Fprintln(os.Stderr, "could not keep the suspended game:", err)
	}
}

// takeSuspended reads and removes the file: it is used once, whether or not
// the game can go on.
func takeSuspended(state string, first, tables int) *suspended {
	if state == "" {
		return nil
	}
	data, err := os.ReadFile(suspendedPath(state))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	removeSuspended(state)
	s := &suspended{}
	if err == nil {
		var z *gzip.Reader
		if z, err = gzip.NewReader(bytes.NewReader(data)); err == nil {
			err = gob.NewDecoder(io.LimitReader(z, 8<<20)).Decode(s)
		}
	}
	if err == nil && (s.Version != suspendedVersion || s.Machine == nil || s.Table < first || s.Table >= first+tables) {
		err = errors.New("it is of another version or edition")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "the suspended game is not restored:", err)
		return nil
	}
	return s
}

// resumeChild runs the suspended game's table in the menu's place until it
// quits. False when there is none or it does not fit the game data.
func (e *Engine) resumeChild(menu *dos.Machine) bool {
	s := e.resume
	if s == nil {
		return false
	}
	path, prog, err := e.exe(s.Table)
	if err != nil {
		e.resume = nil
		return false
	}
	m, err := e.loadTable(path, prog, fmt.Sprintf(" %d", s.Table%4), s.Table)
	if err != nil || m.Start == nil {
		return false
	}
	e.table = s.Table
	e.runChild(menu, m)
	return true
}
