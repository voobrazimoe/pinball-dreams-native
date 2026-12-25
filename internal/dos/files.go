package dos

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type file struct {
	name string // the saved file's path, when written
	base string // the file's name, upper case
	r    io.ReadSeeker
	w    io.Writer // nil: writes are dropped
	c    io.Closer
	temp *os.File // what w writes until close renames it to name
}

func (m *Machine) path(seg, off uint16) string {
	a := int(seg)*16 + int(off)
	b := m.C.Mem[a : a+128]
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	name := strings.ReplaceAll(string(b), "\\", "/")
	if i := strings.IndexByte(name, ':'); i >= 0 {
		name = name[i+1:]
	}
	var parts []string
	for _, p := range strings.Split(name, "/") {
		if p != "" {
			parts = append(parts, p)
		}
	}
	cur := m.cwd
	if strings.HasPrefix(name, "/") || len(parts) > 0 && strings.EqualFold(parts[0], "deluxe") {
		// the drive's root is the folder above the program's
		cur = m.Root
	}
	for _, p := range parts {
		if p == "." {
			continue
		}
		if p == ".." {
			cur = filepath.Dir(cur)
			continue
		}
		next := filepath.Join(cur, p)
		if ents, err := os.ReadDir(cur); err == nil {
			for _, e := range ents {
				if strings.EqualFold(e.Name(), p) {
					next = filepath.Join(cur, e.Name())
					break
				}
			}
		}
		cur = next
	}
	return cur
}

// openRead opens p for reading: the copy in Saves first, then Root.
func (m *Machine) openRead(p string) *file {
	for _, n := range []string{m.saved(p), p} {
		if r, err := os.Open(n); err == nil {
			return &file{r: r, c: r, base: strings.ToUpper(filepath.Base(p))}
		}
	}
	if strings.EqualFold(filepath.Base(p), "SOUND.CFG") {
		// written by SETSOUND.EXE; stand in for "no sound card"
		return &file{r: bytes.NewReader([]byte("NOSOUND.SDR\x00\x00\x00"))}
	}
	return nil
}

// saved is where p (a file under Root) goes in Saves: flat, by its upper
// case name, as Fantasies keeps PINBALL.CFG and TABLEn.HI (the games write
// HISCORES.PD1, HISCORES.PD2 and DDPCOPTN.BIN). Outside Root or without
// Saves it is p.
func (m *Machine) saved(p string) string {
	rel, err := filepath.Rel(m.Root, p)
	if m.Saves == "" || err != nil || strings.HasPrefix(rel, "..") {
		return p
	}
	return filepath.Join(m.Saves, strings.ToUpper(filepath.Base(p)))
}

// writable opens p's copy in Saves for reading and writing: empty when
// create, else with what p holds now. The program works on a temporary
// file that closing puts in place, so scores survive a crash or a phone
// that ends the app in the middle of a save.
func (m *Machine) writable(p string, create bool) (*file, error) {
	s := m.saved(p)
	if s == p {
		return nil, os.ErrPermission
	}
	if err := os.MkdirAll(filepath.Dir(s), 0o700); err != nil {
		return nil, err
	}
	var old []byte
	if !create {
		var err error
		if old, err = os.ReadFile(s); err != nil {
			if old, err = os.ReadFile(p); err != nil {
				return nil, err
			}
		}
	}
	w, err := os.CreateTemp(filepath.Dir(s), ".save-*")
	if err != nil {
		return nil, err
	}
	f := &file{name: s, r: w, w: w, c: w, temp: w}
	if _, err := w.Write(old); err != nil {
		f.discard()
		return nil, err
	}
	if _, err := w.Seek(0, io.SeekStart); err != nil {
		f.discard()
		return nil, err
	}
	return f, nil
}

// close ends the program's use of f and puts a written file in place.
func (f *file) close() error {
	if f.temp == nil {
		if f.c != nil {
			return f.c.Close()
		}
		return nil
	}
	err := f.temp.Sync()
	if e := f.temp.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(f.temp.Name(), f.name)
	}
	if err != nil {
		os.Remove(f.temp.Name())
	}
	return err
}

// discard drops f as it is, for a program that stopped before closing it.
func (f *file) discard() {
	if f.c != nil {
		f.c.Close()
	}
	if f.temp != nil {
		os.Remove(f.temp.Name())
	}
}

func (m *Machine) open(f *file) {
	h := m.nextHandle
	m.nextHandle++
	m.files[h] = f
	m.C.AX, m.C.CF = h, false
}

// Cwd is the program's current folder.
func (m *Machine) Cwd() string { return m.cwd }
