package port

const (
	statePlaying = 5
	statePaused  = 8
	scanPause    = 3 // key_state byte and bit of the pause key
	pauseMask    = 2
	lostBelow    = 0x40 // ball sprite y (in 2000h-pixel units) that means the ball has left the table
)

// ballFrame is one frame of the ball: the pause key, three substeps, then
// the ball's sprite record and playfield position from the physics state,
// and ball_lost once the ball is below the table.
func (b *Ball) ballFrame() {
	v := &b.v
	c := b.c
	// In the original P sets the state everywhere, but only play acts on it:
	// the plunger lane, the attract mode and a tilt run on and set their own
	// next state. The host reads the state, so with QuickServe it stays true.
	if b.rb(v.keyState+scanPause)&pauseMask != 0 && (!b.QuickServe || b.rw(v.gameState) == statePlaying) {
		b.ww(v.gameState, statePaused)
	}
	b.ww(v.hitAward, 0)
	b.wb(v.kickerHit, 0)
	b.ww(v.hitRecord, 0)
	for i := 0; i < 3; i++ {
		b.ballSubstep()
	}
	// the sprite record keeps the position and speed as 32-bit values in
	// 1/8192 pixel; the screen position is the whole pixels of it
	s := v.ballSprite
	var bx uint16
	for i, a := range []struct{ pos, screen uint16 }{{v.ballX, v.screenX}, {v.ballY, v.screenY}} {
		at := s + 2 + 4*uint16(i)
		p := uint32(int32(int16(b.rw(a.pos+1)))>>5)<<16 | uint32(b.rw(a.pos)<<3)
		p -= 0xE000
		b.ww(at, uint16(p))
		b.ww(at+2, uint16(p>>16))
		b.ww(a.screen, uint16(p>>13))
		bx = uint16(p)&0x00FF | uint16(uint8(p>>8)<<3)<<8
	}
	b.wb(v.spriteFlags, b.rb(v.spriteFlags)|2)
	var ax uint16
	for i, sp := range []uint16{v.ballDX, v.ballDY} {
		at := s + 0x12 + 4*uint16(i)
		b.ww(at, b.rw(sp)<<3)
		ax = uint16(int16(int8(b.rb(sp+1))) >> 5)
		b.ww(at+2, ax)
	}
	if int16(b.rw(s+8)) >= lostBelow {
		b.wb(v.ballLost, 0xFF)
	}
	c.SI, c.AX, c.BX = s, ax, bx
	c.CX = c.CX&0xFF00 | 5
}
