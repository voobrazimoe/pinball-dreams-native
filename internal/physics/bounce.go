package physics

// Speeds are 1/1024 pixel per substep. During a bounce they are 24 bits
// wide (a sign byte above the word) so that adding the flipper surface
// speed cannot overflow before the clamp.
const maxSpeed = 0x0C80

// fixed is a sine or cosine as the game keeps it: a magnitude (0 to 7FFFh,
// or the special 1 for a whole turn's quarter) and the angle byte, whose
// top bit is the sign.
type fixed struct {
	mag  uint16
	sign uint8
}

func signByte(v uint16) uint8 {
	if int16(v) < 0 {
		return 0xFF
	}
	return 0
}

// clamp limits the 24-bit speed hi:lo to +-maxSpeed; only the word
// changes, as in the original.
func clamp(hi uint8, lo uint16) uint16 {
	v := int32(int8(hi))<<16 | int32(lo)
	switch {
	case v > maxSpeed:
		return maxSpeed
	case v < -maxSpeed:
		return uint16(0x10000 - maxSpeed)
	}
	return lo
}

// add24 adds the signed word w to the 24-bit value hi:lo.
func add24(hi uint8, lo, w uint16) (uint8, uint16) {
	s := uint32(lo) + uint32(w)
	return hi + signByte(w) + uint8(s>>16), uint16(s)
}

// sub24 takes the signed word w from the 24-bit value hi:lo.
func sub24(hi uint8, lo, w uint16) (uint8, uint16) {
	borrow := uint8(0)
	if lo < w {
		borrow = 1
	}
	return hi - signByte(w) - borrow, lo - w
}

// quarter divides a turned speed by 4, keeping a small positive one at 1.
func quarter(v uint16) uint16 {
	q := uint16(int16(v) >> 2)
	if q == 0 && v&3 != 0 {
		q = 1
	}
	return q
}

// mulFixed multiplies the speed d by the sine or cosine f.
func mulFixed(d uint16, f fixed) uint16 {
	var r uint16
	if f.mag == 1 { // the quarter-turn value: whole
		r = d << 1
	} else {
		sign := f.sign
		if int16(d) < 0 {
			d = -d
			sign = ^sign
		}
		// the 32-bit product, scaled down by 8000h
		r = uint16(uint32(f.mag) * uint32(d) >> 15)
		f.sign = sign
	}
	if f.sign&0x80 != 0 {
		return -r
	}
	return r
}

// sine reads the quarter-wave table for an angle (100h per turn); the
// sign is the caller's, from the angle's top bit.
func (b *Ball) sine(angle uint8) fixed {
	f := fixed{sign: angle}
	i := angle & 0x3F
	if angle&0x40 != 0 {
		if i == 0 {
			f.mag = 1
			return f
		}
		i = 0x40 - i
	}
	seg := b.rw(b.v.sineTable + 2)
	off := b.rw(b.v.sineTable)
	f.mag = b.c.RW(seg, off+uint16(i)*2)
	return f
}

func (b *Ball) putFixed(at uint16, f fixed) {
	b.ww(at, f.mag)
	b.wb(at+2, f.sign)
}

// bounceParams loads the surface's bounce parameters for the cell kind
// that was hit and works out the flipper surface speed or the kicker hit.
func (b *Ball) bounceParams() {
	v := &b.v
	b.ww(v.pushX, 0)
	b.ww(v.pushY, 0)
	kind := b.rb(v.cellKind)
	b.wb(v.lastHitKind, kind)
	k := uint16(kind & 0xF)
	if k > 0 {
		k-- // kinds 0 and 1 share the first entry
	}
	for i := uint16(0); i < 5; i++ {
		b.ww(v.bounceParam+2*i, b.rw(v.surfaceParams+k*10+2*i))
	}
	b.c.DI = v.bounceParam + 10
	switch kind {
	case 1:
		b.flipperPush(v.leftFlipper, v.leftPivot, false)
		return
	case 2:
		b.flipperPush(v.rightFlipper, v.rightPivot, true)
		return
	}
	var rec uint16
	switch kind & 0xF0 {
	case 0x10:
		rec = v.kickerA
	case 0x20:
		rec = v.kickerB
	default:
		return
	}
	if b.rb(v.tilted) != 0 {
		return
	}
	b.wb(v.kickerHit, 0xFF)
	b.ww(v.hitRecord, rec)
	award := uint16(0)
	if n := b.rb(rec + 1); n != 0 {
		award = rec + uint16(n)
	}
	b.ww(v.hitAward, award)
}

// flipperPush is the speed of the flipper surface at the hit point: the
// hit's offset from the pivot turned by 90 degrees, times the flipper's
// turning speed. Only hits on the blade side of the pivot count.
func (b *Ball) flipperPush(rec, pivot uint16, right bool) {
	v := &b.v
	dx := b.rw(v.hitX) - b.rw(pivot)
	if (int16(dx) < 0) != right {
		return
	}
	speed := b.rw(rec)
	dy := b.rw(v.hitY) - b.rw(pivot+2)
	py, px := speed*dx, speed*dy // the low words of the signed products
	if right {
		px = -px
	} else {
		py = -py
	}
	b.ww(v.pushY, py)
	b.ww(v.pushX, px)
}

// ballBounce bounces the ball off the surface it hit: it puts the ball back
// on the pixel edge of the axis that hit (CH bit 0: 0 for x, 1 for y),
// turns the speed into the surface's frame, reflects the part across the
// surface with the surface's losses and the kicker's push, applies the
// friction and spin along it, and turns it back.
func (b *Ball) ballBounce() {
	v := &b.v
	c := b.c
	cx := c.CX
	pos, dir := v.ballX, v.dirX
	if c.CH()&1 != 0 {
		pos, dir = v.ballY, v.dirY
	}
	edge := ^uint8(int8(b.rb(dir)) >> 1) // the near edge of the pixel: 0FFh moving forward, 0 back
	b.ww(pos, b.rw(pos)&0xFC00|uint16(edge))

	b.bounceParams()
	c.ES = b.rw(v.sineTable + 2)
	a := ^b.rb(v.surfaceAngle) + 0x40
	cos, sin := b.sine(a+0x40), b.sine(a)
	b.putFixed(v.rotCos, cos)
	b.putFixed(v.rotSin, sin)

	dx := b.rw(v.ballDX)
	hi, vx := add24(signByte(dx), dx, b.rw(v.pushX))
	vx = clamp(hi, vx)
	dy := b.rw(v.ballDY)
	hi, vy := add24(signByte(dy), dy, b.rw(v.pushY))
	hi, vy = add24(hi, vy, b.rw(v.biasY))
	vy = clamp(hi, vy)

	along := mulFixed(vy, cos) + mulFixed(vx, sin)
	across := mulFixed(vy, sin) - mulFixed(vx, cos)
	if int16(across) >= 0 { // moving away from the surface
		b.ww(v.hitAward, 0)
		b.wb(v.kickerHit, 0)
		b.ww(v.hitRecord, 0)
		c.CX = cx
		return
	}
	b.ww(v.along, along)
	p := func(i uint16) uint16 { return b.rw(v.bounceParam + 2*i) }

	// a glancing or soft hit does not bounce
	ratio := b.udivMem(along, across, 4)
	if int16(ratio-p(4)) >= 0 || int16(across-p(3)) >= 0 {
		across = 0
	}
	b.ww(v.kickBoost, 0)
	kicked := false
	if across != 0 && b.rb(v.kickerHit) != 0 {
		boost := uint16(0xE4A8)
		weak := b.rb(v.cellKind)&0xF == 3
		if !weak || int16(0xFC18-across) >= 0 {
			if weak {
				boost = 0xF63C
			}
			b.ww(v.kickBoost, boost)
			kicked = true
		}
	}
	if !kicked {
		b.ww(v.hitAward, 0)
		b.wb(v.kickerHit, 0)
		b.ww(v.hitRecord, 0)
	}
	// reflect: the speed across loses 1/divisor of itself
	n := across + b.rw(v.kickBoost)
	neg := int16(n) < 0
	if neg {
		n = -n
	}
	n -= b.udivMem(n, p(2), 8)
	if neg {
		n = -n
	}
	across = n

	// friction along the surface, weaker for soft hits
	f0, f1 := p(0), p(1)
	if int16(across-0xFC01) >= 0 {
		k := (-across)>>6&0x3FF + 1
		f0, f1 = f0*k, f1*k
	}
	slip := b.rw(v.biasY) - b.rw(v.along)
	spinIn := b.rw(v.spin) + slip
	b.ww(v.spin, b.rw(v.spin)-b.sdivMem(spinIn, f1, 8))
	along = b.rw(v.along) + b.sdivMem(spinIn, f0, 8)
	along = b.sdivMem(along, 0x801, 0xB)

	// turn back and take the frame speeds off again
	nx := mulFixed(across, cos) + mulFixed(along, sin)
	ny := mulFixed(along, cos) - mulFixed(across, sin)
	hi, vy = sub24(signByte(quarter(ny)), quarter(ny), b.rw(v.pushY))
	hi, vy = sub24(hi, vy, b.rw(v.biasY))
	b.ww(v.ballDY, clamp(hi, vy))
	hi, vx = sub24(signByte(quarter(nx)), quarter(nx), b.rw(v.pushX))
	vx = clamp(hi, vx)
	if vx == 0 {
		vx = 1
	}
	b.ww(v.ballDX, vx)
	c.CX = cx
}

// udivMem and sdivMem are the divisions with the original's side effect
// on div_count.
func (b *Ball) udivMem(n, d uint16, shift uint8) uint16 {
	b.wb(b.v.divCount, 1)
	return udiv(n, d, shift).q
}

func (b *Ball) sdivMem(n, d uint16, shift uint8) uint16 {
	b.wb(b.v.divCount, 1)
	q := udiv(n, d, shift).q
	if (n^d)&0x8000 != 0 {
		q = -q
	}
	return q
}
