package install

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ISO reads an ISO 9660 image with 2048-byte sectors or raw 2352-byte ones
// (game.gog is MODE2 with the data 24 bytes into each sector).
type ISO struct {
	f          *os.File
	size, data int64
	root       entry
}

type entry struct {
	name   string
	lba    uint32
	length uint32
	dir    bool
}

// OpenISO opens an image and finds its primary volume descriptor.
func OpenISO(name string) (*ISO, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	iso := &ISO{f: f}
	for _, l := range [][2]int64{{2352, 16}, {2352, 24}, {2048, 0}} {
		iso.size, iso.data = l[0], l[1]
		b, err := iso.read(16, 2048)
		if err == nil && string(b[1:6]) == "CD001" {
			iso.root = parseEntry(b[156:190])
			return iso, nil
		}
	}
	f.Close()
	return nil, errors.New("not an ISO 9660 image")
}

func (iso *ISO) Close() error { return iso.f.Close() }

func (iso *ISO) read(lba uint32, n uint32) ([]byte, error) {
	out := make([]byte, 0, n)
	for i := uint32(0); uint32(len(out)) < n; i++ {
		buf := make([]byte, 2048)
		if _, err := iso.f.ReadAt(buf, int64(lba+i)*iso.size+iso.data); err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		out = append(out, buf...)
	}
	return out[:n], nil
}

func parseEntry(r []byte) entry {
	nl := int(r[32])
	name := string(r[33 : 33+nl])
	if i := strings.IndexByte(name, ';'); i >= 0 {
		name = name[:i]
	}
	return entry{name: name, lba: binary.LittleEndian.Uint32(r[2:]), length: binary.LittleEndian.Uint32(r[10:]), dir: r[25]&2 != 0}
}

func (iso *ISO) list(dir entry) ([]entry, error) {
	data, err := iso.read(dir.lba, dir.length)
	if err != nil {
		return nil, err
	}
	var out []entry
	for i := 0; i < len(data); {
		l := int(data[i])
		if l == 0 {
			i = (i/2048 + 1) * 2048
			continue
		}
		if i+l > len(data) || l < 34 {
			break
		}
		r := data[i : i+l]
		i += l
		if r[32] == 1 && (r[33] == 0 || r[33] == 1) {
			continue
		}
		out = append(out, parseEntry(r))
	}
	return out, nil
}

// Find looks up a slash path, without case.
func (iso *ISO) Find(rel string) (entry, error) {
	cur := iso.root
	for _, p := range strings.Split(rel, "/") {
		ents, err := iso.list(cur)
		if err != nil {
			return entry{}, err
		}
		found := false
		for _, e := range ents {
			if strings.EqualFold(e.name, p) {
				cur, found = e, true
				break
			}
		}
		if !found {
			return entry{}, fmt.Errorf("%s: %w", rel, os.ErrNotExist)
		}
	}
	return cur, nil
}

// Extract writes the folder or file rel to dst, names upper case.
func (iso *ISO) Extract(rel, dst string) error {
	e, err := iso.Find(rel)
	if err != nil {
		return err
	}
	return iso.extract(e, dst)
}

func (iso *ISO) extract(e entry, dst string) error {
	if !e.dir {
		b, err := iso.read(e.lba, e.length)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0600)
	}
	if err := os.MkdirAll(dst, 0700); err != nil {
		return err
	}
	ents, err := iso.list(e)
	if err != nil {
		return err
	}
	for _, c := range ents {
		if err := iso.extract(c, filepath.Join(dst, strings.ToUpper(c.name))); err != nil {
			return err
		}
	}
	return nil
}
