package install

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// record is an ISO 9660 directory record.
func record(name string, lba, length uint32, dir bool) []byte {
	n := len(name)
	l := 33 + n
	if l%2 == 1 {
		l++
	}
	r := make([]byte, l)
	r[0] = byte(l)
	binary.LittleEndian.PutUint32(r[2:], lba)
	binary.BigEndian.PutUint32(r[6:], lba)
	binary.LittleEndian.PutUint32(r[10:], length)
	binary.BigEndian.PutUint32(r[14:], length)
	if dir {
		r[25] = 2
	}
	r[32] = byte(n)
	copy(r[33:], name)
	return r
}

// writeISO writes a raw 2352-byte-sector image (data 24 bytes in, like
// game.gog) with the folders and files given, one sector each.
func writeISO(t *testing.T, path string, files map[string]map[string][]byte) {
	sectors := map[uint32][]byte{}
	next := uint32(20)
	var rootEntries []byte
	rootLBA := next
	next++
	rootEntries = append(rootEntries, record("\x00", rootLBA, 2048, true)...)
	rootEntries = append(rootEntries, record("\x01", rootLBA, 2048, true)...)
	for dir, fs := range files {
		dirLBA := next
		next++
		var ents []byte
		ents = append(ents, record("\x00", dirLBA, 2048, true)...)
		ents = append(ents, record("\x01", rootLBA, 2048, true)...)
		for name, data := range fs {
			sectors[next] = data
			ents = append(ents, record(name+";1", next, uint32(len(data)), false)...)
			next++
		}
		sectors[dirLBA] = ents
		rootEntries = append(rootEntries, record(dir, dirLBA, 2048, true)...)
	}
	sectors[rootLBA] = rootEntries
	pvd := make([]byte, 2048)
	pvd[0] = 1
	copy(pvd[1:], "CD001")
	copy(pvd[156:], record("\x00", rootLBA, 2048, true))
	sectors[16] = pvd
	img := make([]byte, int(next)*2352)
	for lba, d := range sectors {
		copy(img[int(lba)*2352+24:], d)
	}
	if err := os.WriteFile(path, img, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestImportFromGOGImage(t *testing.T) {
	gog := t.TempDir()
	writeISO(t, filepath.Join(gog, "game.gog"), map[string]map[string][]byte{
		"DELUXE":  {"DDPCMAIN.EXE": []byte("menu"), "HISCORES.PD1": []byte("cd")},
		"DREAMS1": {"PD.EXE": []byte("pd")},
		"DREAMS2": {"PD2.EXE": []byte("pd2")},
	})
	// the GOG installation's own drive C: keeps the saves
	os.MkdirAll(filepath.Join(gog, "deluxe"), 0700)
	os.WriteFile(filepath.Join(gog, "deluxe", "hiscores.pd1"), []byte("mine"), 0600)
	// and the CD's audio tracks
	os.MkdirAll(filepath.Join(gog, "MUSIC"), 0700)
	os.WriteFile(filepath.Join(gog, "MUSIC", "Track02.ogg"), []byte("ogg"), 0600)
	if err := CheckSource(gog); err != nil {
		t.Fatal(err)
	}
	stage := t.TempDir()
	if err := Copy(gog, stage); err != nil {
		t.Fatal(err)
	}
	if err := Validate(stage); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(stage, "DREAMS2", "PD2.EXE")); string(b) != "pd2" {
		t.Fatalf("PD2.EXE %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(stage, "DELUXE", "HISCORES.PD1")); string(b) != "mine" {
		t.Fatalf("high scores %q, want the installation's own", b)
	}
	if b, _ := os.ReadFile(filepath.Join(stage, "MUSIC", "TRACK02.OGG")); string(b) != "ogg" {
		t.Fatalf("CD track %q", b)
	}
	if CheckSource(t.TempDir()) == nil {
		t.Fatal("an empty folder passed")
	}
}

func TestImportFromGameFolder(t *testing.T) {
	src := os.Getenv("PD_GAME_DIR")
	if src == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	stage := t.TempDir()
	if err := Copy(src, stage); err != nil {
		t.Fatal(err)
	}
	if err := Validate(stage); err != nil {
		t.Fatal(err)
	}
}
