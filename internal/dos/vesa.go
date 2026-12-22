package dos

import "pinballdreams/internal/vga"

// vesa answers the VBE calls the menu's history pages make: a VBE 1.2
// card whose only mode is 101h (640x480, 256 colours, one 64 KB window).
func (m *Machine) vesa() {
	c := m.C
	fill := func(off uint16, n int) {
		for i := 0; i < n; i++ {
			c.WB(c.ES, c.DI+off+uint16(i), 0)
		}
	}
	switch c.AL() {
	case 0x00: // controller info at ES:DI, the mode list inside it
		fill(0, 256)
		for i, b := range []byte("VESA") {
			c.WB(c.ES, c.DI+uint16(i), b)
		}
		c.WW(c.ES, c.DI+4, 0x0102)
		c.WW(c.ES, c.DI+0x0E, c.DI+0x22)
		c.WW(c.ES, c.DI+0x10, c.ES)
		c.WW(c.ES, c.DI+0x12, 5) // 64 KB blocks of memory
		c.WW(c.ES, c.DI+0x22, 0x101)
		c.WW(c.ES, c.DI+0x24, 0xFFFF)
	case 0x01: // mode info at ES:DI
		if c.CX&0x1FF != 0x101 {
			c.AX = 0x014F
			return
		}
		fill(0, 256)
		c.WW(c.ES, c.DI, 0x1B) // supported, colour, graphics
		c.WB(c.ES, c.DI+2, 7)  // window A: there, readable, writable
		c.WW(c.ES, c.DI+4, 64) // granularity, KB
		c.WW(c.ES, c.DI+6, 64) // window size, KB
		c.WW(c.ES, c.DI+8, 0xA000)
		c.WW(c.ES, c.DI+0x10, vga.SVGAWidth)
		c.WW(c.ES, c.DI+0x12, vga.SVGAWidth)
		c.WW(c.ES, c.DI+0x14, vga.SVGAHeight)
		c.WB(c.ES, c.DI+0x16, 8)
		c.WB(c.ES, c.DI+0x17, 16)
		c.WB(c.ES, c.DI+0x18, 1)
		c.WB(c.ES, c.DI+0x19, 8)
		c.WB(c.ES, c.DI+0x1A, 1)
		c.WB(c.ES, c.DI+0x1B, 4) // packed pixels
	case 0x02:
		if c.BX&0x1FF != 0x101 {
			c.AX = 0x014F
			return
		}
		m.VGA.SetSVGA()
	case 0x05:
		if c.BH() == 0 {
			m.VGA.Bank = int(c.DX)
		} else {
			c.DX = uint16(m.VGA.Bank)
		}
	default:
		c.AX = 0x014F
		return
	}
	c.AX = 0x004F
}
