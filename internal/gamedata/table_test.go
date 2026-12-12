package gamedata

import (
	"fmt"
	"maps"
	"os"
	"pinballdreams/internal/assets"
	"pinballdreams/internal/dosexe"
	"testing"
)

// The tests need the player's own installation: set PD_GAME_DIR to the
// folder that holds DREAMS1 and DREAMS2.
func gameDir(t *testing.T) string {
	d := os.Getenv("PD_GAME_DIR")
	if d == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	return d
}

func TestLoadAllTables(t *testing.T) {
	root := gameDir(t)
	for p := range Programs {
		for n := 0; n < 4; n++ {
			tb, err := Load(root, p, n)
			if err != nil {
				t.Fatalf("%s table %d: %v", Programs[p].Name, n, err)
			}
			cells := 0
			for _, row := range tb.Floor {
				cells += len(row)
			}
			if cells == 0 {
				t.Errorf("%s table %d: empty floor layer", Programs[p].Name, n)
			}
			if w, ok := tb.Var(Programs[p].Vars.MirrorWidth); !ok || w < 0x100 {
				t.Errorf("%s table %d: mirror width %X", Programs[p].Name, n, w)
			}
		}
	}
}

// Keep the decoder as a source-CD oracle for the reviewed setup records.
// Imported folders are covered independently by TestLoadAllTables.
func TestSetupAgainstSource(t *testing.T) {
	root := gameDir(t)
	for i, p := range Programs {
		dir, err := assets.FindFile(root, p.Folder)
		if err != nil {
			t.Fatal(err)
		}
		path, err := assets.FindFile(dir, p.Name)
		if err != nil {
			t.Skip("requires original table programs")
		}
		im, err := dosexe.Read(path)
		if err != nil {
			t.Fatal(err)
		}
		for n, at := range p.Setup {
			tb, err := Load(root, i, n)
			if err != nil {
				t.Fatal(err)
			}
			want, err := setupStores(im, p.Code, at)
			if err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(want, tb.Setup) {
				t.Errorf("%s table %d setup differs", p.Name, n)
			}
		}
	}
}

// setupStores decodes the "mov word [imm16], imm16" (C7 06) instructions at
// the start of a table setup routine, up to its first ret.
func setupStores(im *dosexe.Image, seg, start uint16) (map[uint16]uint16, error) {
	code, err := im.At(seg, start, 0x200)
	if err != nil {
		return nil, err
	}
	out := map[uint16]uint16{}
	var si uint16
	for i := 0; i+5 < len(code); {
		switch {
		case code[i] == 0xC7 && code[i+1] == 0x06:
			out[le16(code[i+2:])] = le16(code[i+4:])
			i += 6
		case code[i] == 0x8d && code[i+1] == 0x36: // lea si, [address]
			si = le16(code[i+2:])
			i += 4
		case code[i] == 0xc7 && code[i+1] == 0x44: // mov word [si+disp8], imm16
			out[si+uint16(int8(code[i+2]))] = le16(code[i+3:])
			i += 5
		case code[i] == 0xC3:
			if len(out) == 0 {
				return nil, fmt.Errorf("setup routine at %04X stores nothing", start)
			}
			return out, nil
		default:
			n := insnLength(code[i:])
			if n == 0 {
				return nil, fmt.Errorf("setup routine: unknown opcode %02X at %04X",
					code[i], int(start)+i)
			}
			i += n
		}
	}
	return nil, fmt.Errorf("setup routine at %04X has no ret", start)
}

// insnLength knows the few other instructions the setup routines use.
func insnLength(b []byte) int {
	switch b[0] {
	case 0xE8: // call rel16
		return 3
	case 0x8D: // lea r16, [disp16]
		if b[1]&0xC7 == 0x06 {
			return 4
		}
	}
	return 0
}

func le16(b []byte) uint16 { return uint16(b[0]) | uint16(b[1])<<8 }
