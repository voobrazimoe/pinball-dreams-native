// Package x86 is the 16-bit real-mode machine that code translated by
// tools/x86go.py runs on: registers, flags, a flat megabyte of memory and
// the arithmetic helpers that set flags the way the 386 does. Translated
// code is built from the player's own copy of the game and never committed;
// this package holds no game code.
package x86

import "fmt"

const MemSize = 0x110000

type CPU struct {
	AX, BX, CX, DX, SI, DI, BP, SP uint16
	CS, DS, ES, SS                 uint16

	CF, ZF, SF, OF, AF, PF, DF, IF bool

	Mem []byte

	// Ret is the address the last ret popped. A caller compares it with
	// its own return site; anything else is a ret used as a jump.
	Ret uint16

	Funcs map[uint16]func()
	// Ports replace named routines with hand-written ones: a port is
	// entered with the return address on the stack and pops it itself.
	// Orig holds the translated body of every named routine.
	Ports map[uint16]func()
	Orig  map[uint16]func()
	Int   func(n byte)
	In    func(port uint16) uint8
	Out   func(port uint16, v uint8)
	Hook  func(addr uint16) // called at addresses the generator was asked to mark
	Trace func(addr uint16) // called before every instruction in a --trace build
	Video Video
}

func New() *CPU { return &CPU{Mem: make([]byte, MemSize)} }

// byte registers
func (c *CPU) AL() uint8      { return uint8(c.AX) }
func (c *CPU) AH() uint8      { return uint8(c.AX >> 8) }
func (c *CPU) BL() uint8      { return uint8(c.BX) }
func (c *CPU) BH() uint8      { return uint8(c.BX >> 8) }
func (c *CPU) CL() uint8      { return uint8(c.CX) }
func (c *CPU) CH() uint8      { return uint8(c.CX >> 8) }
func (c *CPU) DL() uint8      { return uint8(c.DX) }
func (c *CPU) DH() uint8      { return uint8(c.DX >> 8) }
func (c *CPU) SetAL(v uint8)  { c.AX = c.AX&0xFF00 | uint16(v) }
func (c *CPU) SetAH(v uint8)  { c.AX = c.AX&0x00FF | uint16(v)<<8 }
func (c *CPU) SetBL(v uint8)  { c.BX = c.BX&0xFF00 | uint16(v) }
func (c *CPU) SetBH(v uint8)  { c.BX = c.BX&0x00FF | uint16(v)<<8 }
func (c *CPU) SetCL(v uint8)  { c.CX = c.CX&0xFF00 | uint16(v) }
func (c *CPU) SetCH(v uint8)  { c.CX = c.CX&0x00FF | uint16(v)<<8 }
func (c *CPU) SetDL(v uint8)  { c.DX = c.DX&0xFF00 | uint16(v) }
func (c *CPU) SetDH(v uint8)  { c.DX = c.DX&0x00FF | uint16(v)<<8 }
func lin(seg, off uint16) int { return int(seg)<<4 + int(off) }

// memory
// Video is the card behind A000:0000-FFFF.
type Video interface {
	Read(off uint16) uint8
	Write(off uint16, v uint8)
}

func isVideo(a int) bool { return a >= 0xA0000 && a < 0xB0000 }

func (c *CPU) RB(seg, off uint16) uint8 {
	a := lin(seg, off)
	if isVideo(a) && c.Video != nil {
		return c.Video.Read(uint16(a))
	}
	return c.Mem[a]
}
func (c *CPU) RW(seg, off uint16) uint16 {
	return uint16(c.RB(seg, off)) | uint16(c.RB(seg, off+1))<<8
}
func (c *CPU) WB(seg, off uint16, v uint8) {
	a := lin(seg, off)
	if isVideo(a) && c.Video != nil {
		c.Video.Write(uint16(a), v)
		return
	}
	c.Mem[a] = v
}
func (c *CPU) WW(seg, off uint16, v uint16) {
	c.WB(seg, off, uint8(v))
	c.WB(seg, off+1, uint8(v>>8))
}

// stack
func (c *CPU) Push(v uint16) { c.SP -= 2; c.WW(c.SS, c.SP, v) }
func (c *CPU) Pop() uint16   { v := c.RW(c.SS, c.SP); c.SP += 2; return v }

// Flags returns the FLAGS word.
func (c *CPU) Flags() uint16 {
	f := uint16(0x0002)
	set := func(b bool, m uint16) {
		if b {
			f |= m
		}
	}
	set(c.CF, 1)
	set(c.PF, 4)
	set(c.AF, 0x10)
	set(c.ZF, 0x40)
	set(c.SF, 0x80)
	set(c.IF, 0x200)
	set(c.DF, 0x400)
	set(c.OF, 0x800)
	return f
}
func (c *CPU) SetFlags(f uint16) {
	c.CF, c.PF, c.AF = f&1 != 0, f&4 != 0, f&0x10 != 0
	c.ZF, c.SF, c.IF = f&0x40 != 0, f&0x80 != 0, f&0x200 != 0
	c.DF, c.OF = f&0x400 != 0, f&0x800 != 0
}

// Resume settles a call whose ret did not come back to its return site
// next. A ret to a known routine is a jump through the stack ("push bx;
// ret"): run that routine, whose own ret pops the real return address.
// Anything else returns from an outer routine: report true so the caller
// returns as well.
func (c *CPU) Resume(next uint16) bool {
	for c.Ret != next {
		f := c.Funcs[c.Ret]
		if f == nil {
			return true
		}
		f()
	}
	return false
}

// Call runs the routine at addr (call through a register or a table).
func (c *CPU) Call(addr uint16) {
	f := c.Funcs[addr]
	if f == nil {
		panic(fmt.Sprintf("x86: no routine at %04X", addr))
	}
	f()
}

func parity(v uint8) bool {
	v ^= v >> 4
	v ^= v >> 2
	v ^= v >> 1
	return v&1 == 0
}
func (c *CPU) szp8(r uint8)   { c.ZF, c.SF, c.PF = r == 0, r&0x80 != 0, parity(r) }
func (c *CPU) szp16(r uint16) { c.ZF, c.SF, c.PF = r == 0, r&0x8000 != 0, parity(uint8(r)) }

func b2u(b bool) uint32 {
	if b {
		return 1
	}
	return 0
}

// add/adc/sub/sbb/cmp
func (c *CPU) Add8(a, b uint8, carry bool) uint8 {
	r32 := uint32(a) + uint32(b) + b2u(carry)
	r := uint8(r32)
	c.CF = r32 > 0xFF
	c.OF = (a^r)&(b^r)&0x80 != 0
	c.AF = (a^b^r)&0x10 != 0
	c.szp8(r)
	return r
}
func (c *CPU) Add16(a, b uint16, carry bool) uint16 {
	r32 := uint32(a) + uint32(b) + b2u(carry)
	r := uint16(r32)
	c.CF = r32 > 0xFFFF
	c.OF = (a^r)&(b^r)&0x8000 != 0
	c.AF = (a^b^r)&0x10 != 0
	c.szp16(r)
	return r
}
func (c *CPU) Sub8(a, b uint8, borrow bool) uint8 {
	r32 := uint32(a) - uint32(b) - b2u(borrow)
	r := uint8(r32)
	c.CF = r32 > 0xFF
	c.OF = (a^b)&(a^r)&0x80 != 0
	c.AF = (a^b^r)&0x10 != 0
	c.szp8(r)
	return r
}
func (c *CPU) Sub16(a, b uint16, borrow bool) uint16 {
	r32 := uint32(a) - uint32(b) - b2u(borrow)
	r := uint16(r32)
	c.CF = r32 > 0xFFFF
	c.OF = (a^b)&(a^r)&0x8000 != 0
	c.AF = (a^b^r)&0x10 != 0
	c.szp16(r)
	return r
}

// inc/dec keep CF
func (c *CPU) Inc8(a uint8) uint8    { cf := c.CF; r := c.Add8(a, 1, false); c.CF = cf; return r }
func (c *CPU) Inc16(a uint16) uint16 { cf := c.CF; r := c.Add16(a, 1, false); c.CF = cf; return r }
func (c *CPU) Dec8(a uint8) uint8    { cf := c.CF; r := c.Sub8(a, 1, false); c.CF = cf; return r }
func (c *CPU) Dec16(a uint16) uint16 { cf := c.CF; r := c.Sub16(a, 1, false); c.CF = cf; return r }
func (c *CPU) Neg8(a uint8) uint8    { r := c.Sub8(0, a, false); c.CF = a != 0; return r }
func (c *CPU) Neg16(a uint16) uint16 { r := c.Sub16(0, a, false); c.CF = a != 0; return r }

// logic
func (c *CPU) Logic8(r uint8) uint8    { c.CF, c.OF, c.AF = false, false, false; c.szp8(r); return r }
func (c *CPU) Logic16(r uint16) uint16 { c.CF, c.OF, c.AF = false, false, false; c.szp16(r); return r }

// shifts and rotates; n is the count byte (masked to 5 bits like the 386)
func (c *CPU) Shl8(a uint8, n uint8) uint8 {
	n &= 31
	if n == 0 {
		return a
	}
	r := uint32(a) << n
	c.CF = r&0x100 != 0
	res := uint8(r)
	c.OF = (res&0x80 != 0) != c.CF
	c.szp8(res)
	return res
}
func (c *CPU) Shl16(a uint16, n uint8) uint16 {
	n &= 31
	if n == 0 {
		return a
	}
	r := uint32(a) << n
	c.CF = r&0x10000 != 0
	res := uint16(r)
	c.OF = (res&0x8000 != 0) != c.CF
	c.szp16(res)
	return res
}
func (c *CPU) Shr8(a uint8, n uint8) uint8 {
	n &= 31
	if n == 0 {
		return a
	}
	c.CF = (uint32(a)>>(n-1))&1 != 0
	res := uint8(uint32(a) >> n)
	c.OF = a&0x80 != 0
	c.szp8(res)
	return res
}
func (c *CPU) Shr16(a uint16, n uint8) uint16 {
	n &= 31
	if n == 0 {
		return a
	}
	c.CF = (uint32(a)>>(n-1))&1 != 0
	res := uint16(uint32(a) >> n)
	c.OF = a&0x8000 != 0
	c.szp16(res)
	return res
}
func (c *CPU) Sar8(a uint8, n uint8) uint8 {
	n &= 31
	if n == 0 {
		return a
	}
	s := int32(int8(a))
	c.CF = (s>>(n-1))&1 != 0
	res := uint8(s >> n)
	c.OF = false
	c.szp8(res)
	return res
}
func (c *CPU) Sar16(a uint16, n uint8) uint16 {
	n &= 31
	if n == 0 {
		return a
	}
	s := int32(int16(a))
	c.CF = (s>>(n-1))&1 != 0
	res := uint16(s >> n)
	c.OF = false
	c.szp16(res)
	return res
}
func (c *CPU) Rol8(a uint8, n uint8) uint8 {
	n &= 31
	if n == 0 {
		return a
	}
	for i := uint8(0); i < n; i++ {
		a = a<<1 | a>>7
	}
	c.CF = a&1 != 0
	c.OF = (a&0x80 != 0) != c.CF
	return a
}
func (c *CPU) Ror8(a uint8, n uint8) uint8 {
	n &= 31
	if n == 0 {
		return a
	}
	for i := uint8(0); i < n; i++ {
		a = a>>1 | a<<7
	}
	c.CF = a&0x80 != 0
	c.OF = (a&0x80 != 0) != (a&0x40 != 0)
	return a
}
func (c *CPU) Rol16(a uint16, n uint8) uint16 {
	n &= 31
	if n == 0 {
		return a
	}
	for i := uint8(0); i < n; i++ {
		a = a<<1 | a>>15
	}
	c.CF = a&1 != 0
	c.OF = (a&0x8000 != 0) != c.CF
	return a
}
func (c *CPU) Ror16(a uint16, n uint8) uint16 {
	n &= 31
	if n == 0 {
		return a
	}
	for i := uint8(0); i < n; i++ {
		a = a>>1 | a<<15
	}
	c.CF = a&0x8000 != 0
	c.OF = (a&0x8000 != 0) != (a&0x4000 != 0)
	return a
}
func (c *CPU) Rcl8(a uint8, n uint8) uint8 {
	n = (n & 31) % 9
	for i := uint8(0); i < n; i++ {
		cf := a&0x80 != 0
		a = a<<1 | uint8(b2u(c.CF))
		c.CF = cf
	}
	if n != 0 {
		c.OF = (a&0x80 != 0) != c.CF
	}
	return a
}
func (c *CPU) Rcr8(a uint8, n uint8) uint8 {
	n = (n & 31) % 9
	for i := uint8(0); i < n; i++ {
		if i == n-1 {
			c.OF = (a&0x80 != 0) != c.CF
		}
		cf := a&1 != 0
		a = a>>1 | uint8(b2u(c.CF))<<7
		c.CF = cf
	}
	return a
}
func (c *CPU) Rcl16(a uint16, n uint8) uint16 {
	n = (n & 31) % 17
	for i := uint8(0); i < n; i++ {
		cf := a&0x8000 != 0
		a = a<<1 | uint16(b2u(c.CF))
		c.CF = cf
	}
	if n != 0 {
		c.OF = (a&0x8000 != 0) != c.CF
	}
	return a
}
func (c *CPU) Rcr16(a uint16, n uint8) uint16 {
	n = (n & 31) % 17
	for i := uint8(0); i < n; i++ {
		if i == n-1 {
			c.OF = (a&0x8000 != 0) != c.CF
		}
		cf := a&1 != 0
		a = a>>1 | uint16(b2u(c.CF))<<15
		c.CF = cf
	}
	return a
}

// multiply and divide
func (c *CPU) Mul8(b uint8) {
	c.AX = uint16(c.AL()) * uint16(b)
	c.CF = c.AX>>8 != 0
	c.OF = c.CF
	c.mulFlags8(uint8(c.AX))
}
func (c *CPU) Mul16(b uint16) {
	r := uint32(c.AX) * uint32(b)
	c.AX, c.DX = uint16(r), uint16(r>>16)
	c.CF = c.DX != 0
	c.OF = c.CF
	c.mulFlags16(c.AX)
}
func (c *CPU) Imul16(b uint16) {
	r := int32(int16(c.AX)) * int32(int16(b))
	c.AX, c.DX = uint16(r), uint16(uint32(r)>>16)
	c.CF = r != int32(int16(r))
	c.OF = c.CF
	c.mulFlags16(c.AX)
}
func (c *CPU) Imul8(b uint8) {
	r := int16(int8(c.AL())) * int16(int8(b))
	c.AX = uint16(r)
	c.CF = r != int16(int8(r))
	c.OF = c.CF
	c.mulFlags8(uint8(c.AX))
}
func (c *CPU) Div8(b uint8) {
	if b == 0 {
		panic("x86: divide by zero")
	}
	q, r := c.AX/uint16(b), c.AX%uint16(b)
	if q > 0xFF {
		panic("x86: divide overflow")
	}
	c.SetAL(uint8(q))
	c.SetAH(uint8(r))
}
func (c *CPU) Div16(b uint16) {
	if b == 0 {
		panic("x86: divide by zero")
	}
	n := uint32(c.DX)<<16 | uint32(c.AX)
	q, r := n/uint32(b), n%uint32(b)
	if q > 0xFFFF {
		panic("x86: divide overflow")
	}
	c.AX, c.DX = uint16(q), uint16(r)
}

// The 386 leaves ZF, SF, PF and AF undefined after a multiply; set them
// from the low half like the emulator the oracle runs on, so the two stay
// comparable flag for flag.
func (c *CPU) mulFlags8(lo uint8)   { c.szp8(lo); c.AF = false }
func (c *CPU) mulFlags16(lo uint16) { c.szp16(lo); c.AF = false }

// BCD adjust after add/sub
func (c *CPU) Daa() {
	al, cf := c.AL(), c.CF
	c.CF = false
	if al&0x0F > 9 || c.AF {
		c.CF = cf || al > 0xF9
		c.SetAL(c.AL() + 6)
		c.AF = true
	} else {
		c.AF = false
	}
	if al > 0x99 || cf {
		c.SetAL(c.AL() + 0x60)
		c.CF = true
	}
	c.szp8(c.AL())
}
func (c *CPU) Das() {
	al, cf := c.AL(), c.CF
	c.CF = false
	if al&0x0F > 9 || c.AF {
		c.CF = cf || al < 6
		c.SetAL(c.AL() - 6)
		c.AF = true
	} else {
		c.AF = false
	}
	if al > 0x99 || cf {
		c.SetAL(c.AL() - 0x60)
		c.CF = true
	}
	c.szp8(c.AL())
}

func (c *CPU) Pusha() {
	sp := c.SP
	for _, v := range []uint16{c.AX, c.CX, c.DX, c.BX, sp, c.BP, c.SI, c.DI} {
		c.Push(v)
	}
}
func (c *CPU) Popa() {
	c.DI, c.SI, c.BP = c.Pop(), c.Pop(), c.Pop()
	c.Pop()
	c.BX, c.DX, c.CX, c.AX = c.Pop(), c.Pop(), c.Pop(), c.Pop()
}

// string ops (byte and word); the generator wraps them in rep loops
// Step is the string instruction increment for the direction flag.
func (c *CPU) Step(n uint16) uint16 {
	if c.DF {
		return -n
	}
	return n
}
func (c *CPU) Movsb() { c.WB(c.ES, c.DI, c.RB(c.DS, c.SI)); c.SI += c.Step(1); c.DI += c.Step(1) }
func (c *CPU) Movsw() { c.WW(c.ES, c.DI, c.RW(c.DS, c.SI)); c.SI += c.Step(2); c.DI += c.Step(2) }
func (c *CPU) Stosb() { c.WB(c.ES, c.DI, c.AL()); c.DI += c.Step(1) }
func (c *CPU) Stosw() { c.WW(c.ES, c.DI, c.AX); c.DI += c.Step(2) }
func (c *CPU) Lodsb() { c.SetAL(c.RB(c.DS, c.SI)); c.SI += c.Step(1) }
func (c *CPU) Lodsw() { c.AX = c.RW(c.DS, c.SI); c.SI += c.Step(2) }
func (c *CPU) Scasb() { c.Sub8(c.AL(), c.RB(c.ES, c.DI), false); c.DI += c.Step(1) }
func (c *CPU) Scasw() { c.Sub16(c.AX, c.RW(c.ES, c.DI), false); c.DI += c.Step(2) }
func (c *CPU) Insb()  { c.WB(c.ES, c.DI, c.In(c.DX)); c.DI += c.Step(1) }
func (c *CPU) Outsb() { c.Out(c.DX, c.RB(c.DS, c.SI)); c.SI += c.Step(1) }
