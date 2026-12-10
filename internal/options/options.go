// Package options keeps the game's own options record, DDPCOPTN.BIN (written
// by the Deluxe menu's options screen, read by PD.EXE and PD2.EXE), in step
// with settings.ini, the key=value file RecompLauncher edits, and holds the
// app's own CRT choice there.
package options

import (
	"errors"
	"os"
	"path/filepath"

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
	{"music", 1, map[string]byte{"on": 1, "off": 2}},
	{"screen", 2, map[string]byte{"colour": 2, "mono": 1}},
	{"angle", 3, map[string]byte{"low": 1, "high": 2}},
	{"resolution", 12, map[string]byte{"low": 1, "high": 2}},
}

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
	return out
}

// Text is the record as settings.ini keys.
func Text(record []byte) [][2]string {
	var out [][2]string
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
	return settings.SetText(state, Text(b)...)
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
