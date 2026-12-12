package port

// The host supplies the player (dos.Sound). The table owns the request
// queues, fades and return position after a jingle. Only the latter position
// and the track flags are shared with other parts of the game.
type tableAudio struct {
	inTimer, inJingle bool
	ramp              uint16
}

// Offsets in the music data shared by both table formats. The first two
// module slots are reserved, whereas track and sample lists start at table 0.
const (
	currentTrack  = 0
	returnOrder   = 1
	musicStopped  = 3
	moduleRecords = 5
	trackLists    = 0x3a6
	startOrders   = 0x3ae
	sampleLists   = 0x3ba
	noRequest     = 0xff
)

func (b *Ball) moduleSlot() uint16 { return uint16(b.rb(b.v.tableNumber) + 2) }
func (b *Ball) startOrder() uint16 { return b.c.RW(b.musicSeg, startOrders+2*b.moduleSlot()) }

// Both entries into the DOS install/exec path now use the built-in player.
// There is no drive change, SOUND.CFG lookup or child process.
func (b *Ball) installSound() {
	b.wb(b.v.soundDriverActive, 0)
	b.c.CF = false
}

func (b *Ball) initSound() {
	c, v := b.c, &b.v
	saved, ds, es := b.regs(), c.DS, c.ES
	defer func() { b.setRegs(saved); c.DS, c.ES = ds, es }()
	c.DS, c.ES = b.musicSeg, b.ds
	c.DX = c.RW(b.musicSeg, moduleRecords+4*b.moduleSlot())
	c.SetAL(0x12)
	c.Int(0x66)
	if c.AL() != 0 {
		c.CF = true
		return
	}
	if int8(b.rb(v.tableNumber)) >= 0 {
		b.playOrder(b.startOrder())
		b.waitVsync()
	}
	b.wb(v.fadeDirection, 0)
	// The frame clock already delivers the timer callback. Register only
	// the player's position-jump handler.
	c.ES, c.DX = c.CS, b.names["sound_driver_callback"]
	c.SetAL(0x13)
	c.Int(0x66)
	b.wb(v.soundDriverActive, 1)
	c.CF = false
}

func (b *Ball) unloadSound() {
	if b.rb(b.v.soundDriverActive) != 0 {
		b.wb(b.v.soundDriverActive, 0)
		b.ww(b.v.videoCallback, b.names["idle_video_callback"])
	}
}

// playOrder returns the previous song position.
func (b *Ball) playOrder(order uint16) uint16 {
	c := b.c
	c.BX = order
	c.SetAL(0x10)
	c.Int(0x66)
	return uint16(c.AL())
}

func (b *Ball) playModule() {
	old := b.playOrder(b.startOrder())
	b.c.WW(b.musicSeg, returnOrder, old)
}

// A module jump returns its destination in AL. Two jingles have special
// endings: one starts a new track on the next tick, one restarts the module.
func (b *Ball) musicJump() {
	c, seg := b.c, b.musicSeg
	switch c.RB(seg, currentTrack) {
	case 5:
		b.wb(b.v.musicAll, 0)
	case 6:
		b.playModule()
		c.AX = c.RW(seg, returnOrder)
	default:
		if c.RW(seg, musicStopped) == 0 {
			c.AX = c.RW(seg, returnOrder)
		}
	}
}

// The driver clock is also the display clock. Present sprites and the
// palette before servicing sound, then signal the waiter even if muted.
func (b *Ball) soundTimer() {
	if b.audio.inTimer {
		return
	}
	b.audio.inTimer = true
	c, v := b.c, &b.v
	saved, ds, es := b.regs(), c.DS, c.ES
	defer func() { b.setRegs(saved); c.DS, c.ES = ds, es; b.audio.inTimer = false }()
	c.DS, c.ES = b.ds, b.ds
	if b.rb(v.gameRunning) != 0 {
		b.wb(v.spriteTickFlag, 0)
		c.Out(seq, 2)
		mask := c.In(seq + 1)
		c.Out(graphics, 4)
		read := c.In(graphics + 1)
		b.call("sprite_rects")
		c.ES = b.ds
		b.planes(mask, read)
	}
	c.DS = b.ds
	b.callAt(b.rw(v.videoCallback))
	if b.rb(v.soundDriverActive) == 1 {
		b.serviceSound()
	}
	b.wb(v.soundTick, 0xff)
}

// One request per tick, in priority order. A fade blocks both music
// queues and sample playback until its final tick.
func (b *Ball) serviceSound() {
	v := &b.v
	switch {
	case b.rb(v.fadeDirection) != 0:
		b.fadeSound()
	case b.rb(v.musicAll) != noRequest:
		if b.rb(v.musicEnabled) == 1 {
			b.playTrack()
		} else {
			b.wb(v.musicAll, noRequest)
			b.playModule()
		}
	case b.rb(v.musicRequest) != noRequest:
		if b.rb(v.musicEnabled) == 1 {
			b.playMusic()
		} else {
			b.wb(v.musicRequest, noRequest)
			b.playModule()
		}
	case b.rb(v.effectRequest) != noRequest:
		b.playSample()
	}
}

func (b *Ball) rampSound() {
	ax, cx := b.c.AX, b.c.CX
	b.soundVolume(b.audio.ramp)
	b.audio.ramp -= 12
	if int16(b.audio.ramp) < 0 {
		b.audio.ramp = 256
	}
	b.c.AX, b.c.CX = ax, cx
}

func (b *Ball) fadeSound() {
	v := &b.v
	dir := b.rb(v.fadeDirection)
	if dir != 1 && dir != 2 {
		return
	}
	left := b.rb(v.fadeDelay) - 1
	b.wb(v.fadeDelay, left)
	vol := b.rw(v.soundVolume)
	if dir == 1 {
		vol += 16
		if left != 0 && vol&256 == 0 {
			b.ww(v.soundVolume, vol)
			b.soundVolume(vol & 511)
			return
		}
	} else {
		vol -= 16
		if left != 0 && int16(vol) >= 0 {
			b.ww(v.soundVolume, vol&511)
			b.soundVolume(vol & 511)
			return
		}
	}
	// The last tick resets the envelope without sending another volume.
	b.wb(v.fadeDirection, 0)
	b.wb(v.fadeDelay, 16)
	if dir == 1 {
		b.ww(v.soundVolume, 256)
	} else {
		b.ww(v.soundVolume, 1)
		b.playModule()
	}
}

func (b *Ball) playTrack() {
	req := b.rb(b.v.musicAll)
	b.wb(b.v.musicAll, noRequest)
	if req == 0x80 {
		b.wb(b.v.fadeDirection, 2)
		return
	}
	c, seg := b.c, b.musicSeg
	order := c.RB(seg, moduleRecords+4*b.moduleSlot()+2+uint16(req))
	b.playOrder(uint16(order))
	c.WW(seg, returnOrder, 0xffff)
	c.WW(seg, musicStopped, 1)
}

func (b *Ball) playMusic() {
	c, seg := b.c, b.musicSeg
	req := b.rb(b.v.musicRequest)
	b.wb(b.v.musicRequest, noRequest)
	if req&0x80 != 0 {
		b.playModule()
		b.audio.inJingle = false
		c.WW(seg, musicStopped, 1)
		return
	}
	c.WW(seg, musicStopped, 0)
	list := c.RW(seg, trackLists+2*uint16(b.rb(b.v.tableNumber)))
	order := uint16(c.RB(seg, list+uint16(req)))
	c.WB(seg, currentTrack, req)
	if req < 2 {
		b.soundVolume(255)
		c.WW(seg, returnOrder, order)
		b.playOrder(order)
		b.audio.inJingle = false
		return
	}
	// A second jingle must not replace the first one's return position.
	old := b.playOrder(order)
	if !b.audio.inJingle {
		c.WW(seg, returnOrder, old)
		b.audio.inJingle = true
	}
}

func (b *Ball) playSample() {
	req := b.rb(b.v.effectRequest)
	b.wb(b.v.effectRequest, noRequest)
	if req&0x80 != 0 {
		return
	}
	c, seg := b.c, b.musicSeg
	list := c.RW(seg, sampleLists+2*uint16(b.rb(b.v.tableNumber)))
	off := list + 4*uint16(req)
	c.BX = c.RW(seg, off)     // note and volume
	c.SetCL(c.RB(seg, off+2)) // sample
	c.SetDL(c.RB(seg, off+3)) // channel
	c.SetAL(0x11)
	c.Int(0x66)
}
