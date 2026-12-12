package install

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pinballdreams/internal/assets"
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
	// This synthetic ISO tests staging, before revision checks and extraction.
	if err := stageFiles(gog, stage); err != nil {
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
	if err := filepath.WalkDir(stage, func(p string, d os.DirEntry, err error) error {
		if err == nil && strings.EqualFold(filepath.Ext(p), ".EXE") {
			t.Errorf("retained executable %s", p)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	second := t.TempDir()
	if err := Copy(stage, second); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(second, "DREAMS1", "PD.PDA")
	if err := os.WriteFile(bad, []byte("truncated"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := assets.Read(bad); err == nil {
		t.Fatal("accepted damaged records")
	}
	if err := Copy(second, t.TempDir()); err == nil {
		t.Fatal("reimported damaged records")
	}

}

func TestImportRejectsOverlappingFolders(t *testing.T) {
	src := t.TempDir()
	if err := Copy(src, src); err == nil {
		t.Fatal("accepted in-place conversion")
	}
	if err := Copy(src, mustTemp(t, src)); err == nil {
		t.Fatal("accepted nested staging folder")
	}
}

func mustTemp(t *testing.T, parent string) string {
	t.Helper()
	dir, err := os.MkdirTemp(parent, "nested")
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestImportNewPreservesDestination(t *testing.T) {
	src := t.TempDir()
	for _, rel := range required {
		file := filepath.Join(src, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("unknown revision"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	parent := t.TempDir()
	dst := filepath.Join(parent, "Data")
	if err := ImportNew(src, dst); err == nil {
		t.Fatal("accepted unknown revision")
	}
	if files, err := os.ReadDir(parent); err != nil || len(files) != 0 {
		t.Fatal("left staging files", files, err)
	}
	if err := os.WriteFile(dst, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ImportNew(src, dst); err == nil {
		t.Fatal("accepted existing destination")
	}
	if b, err := os.ReadFile(dst); err != nil || string(b) != "existing" {
		t.Fatal("overwrote destination", err)
	}
}
