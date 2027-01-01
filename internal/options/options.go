// Package options keeps the game's own options record, DDPCOPTN.BIN (written
// by the Deluxe menu's options screen, read by PD.EXE and PD2.EXE), in step
// with settings.ini, the key=value file RecompLauncher edits, and holds the
// app's own CRT choice there.
package options

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/music"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"
)

// Name is the options record's file name, in the state folder (flat, like
// the high scores).
const Name = "DDPCOPTN.BIN"

// Defaults are what PD.EXE's load_options fills in without a file.
var Defaults = []byte{0x01, 0x01, 0x02, 0x01, 0x05, 0x04, 0x06, 0x40, 0x07, 0x02, 0x1A, 0x01, 0x01}

// The launcher's keys and their values, in the order of the options
// screen. Each value is the byte the original writes.
var keys = []struct {
	key    string
	offset int
	values map[string]byte
}{
	{"balls", 0, map[string]byte{"3": 1, "5": 2}},
	{"screen", 2, map[string]byte{"colour": 2, "mono": 1}},
	{"angle", 3, map[string]byte{"low": 1, "high": 2}},
	{"resolution", 12, map[string]byte{"low": 1, "high": 2}},
}

// MusicKey is the M mode in settings.ini: on, jingles or off. The
// record's music byte (1) only tells off (2, effects only) from on (1).
const MusicKey = "music"

// CRTNames are the presenter's CRT profiles by number, as in Fantasies.
var CRTNames = []string{"off", "lottes", "hyllian", "pi"}

// CRTKey is the CRT profile in settings.ini.
const CRTKey = "crt"

// Load reads the record from state, else the game's DELUXE folder (seed),
// else Defaults.
func Load(state, seed string) []byte {
	for _, p := range []string{filepath.Join(state, Name), filepath.Join(seed, Name)} {
		if b, err := os.ReadFile(p); err == nil && len(b) == len(Defaults) {
			return b
		}
	}
	return append([]byte(nil), Defaults...)
}

// Apply overlays settings.ini's keys onto the record.
func Apply(record []byte, keysText map[string]string) []byte {
	out := append([]byte(nil), record...)
	for _, k := range keys {
		if v, ok := k.values[keysText[k.key]]; ok {
			out[k.offset] = v
		}
	}
	if m, ok := music.Parse(keysText[MusicKey]); ok {
		out[1] = musicByte(m)
	}
	return out
}

func musicByte(m music.Mode) byte {
	if m == music.Effects {
		return 2
	}
	return 1
}

// Text is the record as settings.ini keys; now is settings.ini as it is
// (music "on" in the record keeps "jingles").
func Text(record []byte, now map[string]string) [][2]string {
	m := music.All
	if record[1] == 2 {
		m = music.Effects
	} else if now[MusicKey] == music.Jingles.String() {
		m = music.Jingles
	}
	out := [][2]string{{MusicKey, m.String()}}
	for _, k := range keys {
		for name, v := range k.values {
			if record[k.offset] == v {
				out = append(out, [2]string{k.key, name})
			}
		}
	}
	return out
}

// FromLauncher runs at startup under RecompLauncher: settings.ini wins and
// is written into the game's record in state.
func FromLauncher(state, seed string) error {
	text, err := settings.ReadText(state)
	if err != nil {
		return err
	}
	old := Load(state, seed)
	rec := Apply(old, text)
	if _, err := os.Stat(filepath.Join(state, Name)); err == nil && string(rec) == string(old) {
		return nil
	}
	if len(text) == 0 {
		return nil // nothing set by the launcher: keep the seed as it is
	}
	return settings.SaveFile(state, Name, rec)
}

// ToLauncher copies the record into settings.ini after the game saved it.
func ToLauncher(state string) error {
	b, err := os.ReadFile(filepath.Join(state, Name))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || len(b) != len(Defaults) {
		return err
	}
	now, _ := settings.ReadText(state)
	return settings.SetText(state, Text(b, now)...)
}

// CRTControl shares the selected host-side profile between the menus
// and the in-game shortcut. The host reports whether it can render it.
type CRTControl struct {
	State     string
	Profile   uint32
	Supported bool
}

func (c *CRTControl) Save(profile uint32) error {
	if c.State != "" {
		if err := SaveCRT(c.State, profile); err != nil {
			return err
		}
	}
	c.Profile = profile
	return nil
}

// LoadCRT is the CRT profile from settings.ini (0, off, when unset).
func LoadCRT(state string) uint32 {
	text, err := settings.ReadText(state)
	if err != nil {
		return 0
	}
	for i, n := range CRTNames {
		if text[CRTKey] == n {
			return uint32(i)
		}
	}
	return 0
}

// SaveCRT writes the CRT profile into settings.ini.
func SaveCRT(state string, crt uint32) error {
	if int(crt) >= len(CRTNames) {
		crt = 0
	}
	return settings.SetText(state, [2]string{CRTKey, CRTNames[crt]})
}

// TurnKey is the turn of the picture in settings.ini.
const TurnKey = "rotate"

// TurnControl shares the host's turn of the picture with the menus. A menu
// changes Turn, which shows at once, and calls Save or puts it back.
type TurnControl struct {
	State     string
	Turn      hostabi.Turn
	Supported bool
	// Saved is told of a change that is kept.
	Saved func(before, after hostabi.Turn)
	saved hostabi.Turn
}

// NewTurnControl reads the turn from settings.ini.
func NewTurnControl(state string) TurnControl {
	c := TurnControl{State: state}
	if text, err := settings.ReadText(state); err == nil {
		c.Turn = hostabi.ParseTurn(text[TurnKey])
	}
	c.saved = c.Turn
	return c
}

func (c *TurnControl) Save() error {
	before := c.saved
	if c.Turn == before {
		return nil
	}
	if c.State != "" {
		if err := settings.SetText(c.State, [2]string{TurnKey, c.Turn.String()}); err != nil {
			return err
		}
	}
	c.saved = c.Turn
	if c.Saved != nil {
		c.Saved(before, c.Turn)
	}
	return nil
}

// headphonesKey is the softer stereo in settings.ini, off or on.
const headphonesKey = "headphones"

// HeadphonesControl shares the softer stereo with the menus. A menu changes
// On, which is heard at once, and calls Save or puts it back.
type HeadphonesControl struct {
	State string
	On    bool
}

// NewHeadphonesControl reads it from settings.ini.
func NewHeadphonesControl(state string) HeadphonesControl {
	text, err := settings.ReadText(state)
	return HeadphonesControl{State: state, On: err == nil && text[headphonesKey] == "on"}
}

func (c *HeadphonesControl) Save() error {
	if c.State == "" {
		return nil
	}
	value := "off"
	if c.On {
		value = "on"
	}
	return settings.SetText(c.State, [2]string{headphonesKey, value})
}

// The whole-table view (V) in settings.ini, the key and values Illusions uses.
const (
	viewKey    = "view"
	viewScroll = "scroll"
	viewTable  = "table"
)

// LoadView tells whether settings.ini asks for the whole table (scrolling
// when unset).
func LoadView(state string) bool {
	text, err := settings.ReadText(state)
	return err == nil && text[viewKey] == viewTable
}

// SaveView writes the view into settings.ini.
func SaveView(state string, whole bool) error {
	name := viewScroll
	if whole {
		name = viewTable
	}
	return settings.SetText(state, [2]string{viewKey, name})
}

// LoadMusic is the M mode from settings.ini (music and jingles when unset).
func LoadMusic(state string) music.Mode {
	text, err := settings.ReadText(state)
	if err != nil {
		return music.All
	}
	m, _ := music.Parse(text[MusicKey])
	return m
}

// SaveMusic writes the M mode into settings.ini and the record's music
// byte, so that the options screen shows it (off for effects only).
func SaveMusic(state, seed string, m music.Mode) error {
	if err := settings.SetText(state, [2]string{MusicKey, m.String()}); err != nil {
		return err
	}
	rec := Load(state, seed)
	if rec[1] == musicByte(m) {
		return nil
	}
	rec[1] = musicByte(m)
	return settings.SaveFile(state, Name, rec)
}
