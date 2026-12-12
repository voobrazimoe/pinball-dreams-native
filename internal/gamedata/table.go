package gamedata

import (
	"fmt"
	"image"
	"image/color"
	"os"

	"pinballdreams/hints"
	"pinballdreams/internal/assets"
	"pinballdreams/internal/dosexe"
)

const (
	// PlayfieldWidth and PlayfieldHeight are the size of TABLE2M.
	PlayfieldWidth  = 320
	PlayfieldHeight = 512
	collisionRows   = 512
)

// Cell is one entry of a collision row.
type Cell struct {
	X     int
	Kind  uint8 // cell kind, 6 bits
	Angle uint8 // surface angle, 256 per turn
}

// Collision is one collision layer: per row, its cells sorted by x.
type Collision [collisionRows][]Cell

// Table is everything loaded for one table.
type Table struct {
	Program   *Program
	Number    int
	Image     *dosexe.Image
	Playfield []byte // 320x512 palette indices
	Palette   color.Palette
	Floor     *Collision // TBLDETLO
	Ramps     *Collision // TBLDETHI, nil if the table has none
	Setup     map[uint16]uint16
}

// Load reads table number (0-3) of program from the installation in root,
// the folder that holds DREAMS1 and DREAMS2.
func Load(root string, program, number int) (*Table, error) {
	if program < 0 || program > 1 || number < 0 || number > 3 {
		return nil, fmt.Errorf("no table %d of program %d", number, program)
	}
	p := &Programs[program]
	dir, err := assets.FindFile(root, p.Folder)
	if err != nil {
		return nil, err
	}
	path, err := assets.Find(dir, p.Name)
	if err != nil {
		return nil, err
	}
	im, err := assets.Read(path)
	if err != nil {
		return nil, err
	}
	t := &Table{Program: p, Number: number, Image: &dosexe.Image{Bytes: im.Bytes}}
	if t.Setup, err = hints.Setup(p.Name, number); err != nil {
		return nil, fmt.Errorf("%s table %d: %w", p.Name, number, err)
	}
	ext := p.Exts[number]
	read := func(base string) ([]byte, error) {
		f, err := assets.FindFile(dir, base+"."+ext)
		if err != nil {
			return nil, err
		}
		return os.ReadFile(f)
	}
	if t.Playfield, err = read("TABLE2M"); err != nil {
		return nil, err
	}
	if len(t.Playfield) != PlayfieldWidth*PlayfieldHeight {
		return nil, fmt.Errorf("TABLE2M.%s: %d bytes, expected %d", ext,
			len(t.Playfield), PlayfieldWidth*PlayfieldHeight)
	}
	if t.Palette, err = t.palette(); err != nil {
		return nil, err
	}
	lo, err := read("TBLDETLO")
	if err != nil {
		return nil, err
	}
	if t.Floor, err = parseCollision(lo); err != nil {
		return nil, fmt.Errorf("TBLDETLO.%s: %w", ext, err)
	}
	if hi, err := read("TBLDETHI"); err == nil {
		if t.Ramps, err = parseCollision(hi); err != nil {
			return nil, fmt.Errorf("TBLDETHI.%s: %w", ext, err)
		}
	}
	return t, nil
}

// Var returns a word the table setup stores, and whether it stores it.
func (t *Table) Var(off uint16) (uint16, bool) {
	v, ok := t.Setup[off]
	return v, ok
}

// palette builds the 256 colours set_palette makes for the table: 40h plus
// palette_color_count colours from the graphics segment, black up to 7Fh,
// then the first 40h colours again at 80h and at C0h.
func (t *Table) palette() (color.Palette, error) {
	off, ok1 := t.Var(t.Program.Vars.PaletteOffset)
	count, ok2 := t.Var(t.Program.Vars.PaletteCount)
	if !ok1 || !ok2 {
		return nil, fmt.Errorf("table setup has no palette")
	}
	n := 0x40 + int(count)
	if n > 0x80 {
		return nil, fmt.Errorf("palette of %d colours", n)
	}
	raw, err := t.Image.At(t.Program.Graphics, off, n*3)
	if err != nil {
		return nil, err
	}
	c := func(i int) color.Color {
		v := func(x byte) uint8 { return uint8(min(255, int(x)*255/63)) }
		return color.RGBA{v(raw[i*3]), v(raw[i*3+1]), v(raw[i*3+2]), 255}
	}
	pal := make(color.Palette, 256)
	for i := range pal {
		switch {
		case i < n:
			pal[i] = c(i)
		case i < 0x80:
			pal[i] = color.RGBA{0, 0, 0, 255}
		default:
			pal[i] = c(i & 0x3F)
		}
	}
	return pal, nil
}

// PlayfieldImage is TABLE2M with the table's palette.
func (t *Table) PlayfieldImage() *image.Paletted {
	im := image.NewPaletted(image.Rect(0, 0, PlayfieldWidth, PlayfieldHeight), t.Palette)
	copy(im.Pix, t.Playfield)
	return im
}

// parseCollision reads a TBLDETLO/HI file: 512 rows, each with a list for
// x 0-255 and one for x 256 and up. A list of n cells is three n-byte
// arrays: kinds (bit 7 on the last; a lone FFh is an empty list), angles
// and x keys.
func parseCollision(d []byte) (*Collision, error) {
	var c Collision
	pos := 0
	for y := 0; y < collisionRows; y++ {
		for _, high := range [2]int{0, 256} {
			if pos >= len(d) {
				return nil, fmt.Errorf("ends in row %d", y)
			}
			if d[pos] == 0xFF {
				pos++
				continue
			}
			n := 0
			for {
				if pos+n >= len(d) {
					return nil, fmt.Errorf("ends in row %d", y)
				}
				n++
				if d[pos+n-1]&0x80 != 0 {
					break
				}
			}
			if pos+3*n > len(d) {
				return nil, fmt.Errorf("ends in row %d", y)
			}
			for i := 0; i < n; i++ {
				c[y] = append(c[y], Cell{
					X:     high + int(d[pos+2*n+i]),
					Kind:  d[pos+i] & 0x7F,
					Angle: d[pos+n+i],
				})
			}
			pos += 3 * n
		}
	}
	if pos != len(d) {
		return nil, fmt.Errorf("%d bytes left after the last row", len(d)-pos)
	}
	return &c, nil
}
