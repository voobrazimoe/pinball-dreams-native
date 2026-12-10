package port

// Table objects are found by the hit point of the last bounce (hit_x,
// hit_y) in rectangle lists: x0, y0, x1, y1 and a record pointer, 10
// bytes each, ended by FFFFh.

const endOfList = 0xFFFF

// findZoneHit looks the hit point up in a bumper or slingshot list at si.
// A hit (x1, y1 excluded) makes the record the hit record, its award at
// +4 the award, marks a kick and asks for the sound, unless the table is
// tilted.
func (b *Ball) findZoneHit(si uint16, sound uint8) {
	v := &b.v
	c := b.c
	x, y := b.rw(v.hitX), b.rw(v.hitY)
	c.AX, c.DX = x, y
	for ; b.rw(si) != endOfList; si += 10 {
		if x < b.rw(si) || y < b.rw(si+2) || x >= b.rw(si+4) || y >= b.rw(si+6) {
			continue
		}
		if b.rb(v.tilted) != 0 {
			break
		}
		rec := b.rw(si + 8)
		b.ww(v.hitRecord, rec)
		si = rec
		c.BX = b.rw(rec + 4)
		b.ww(v.hitAward, c.BX)
		b.wb(v.kickerHit, 0xFF)
		b.wb(v.effectRequest, sound)
		break
	}
	c.SI = si
	c.CX = c.CX&0xFF00 | uint16(sound)
}

// findTargetHit looks the hit point up in the target groups (target_rects,
// bounds included): a group rectangle, then its chain of targets (x0, y0,
// x1, y1 at +6, next at +4). A target already lit for this player, or a
// type 7 target whose timer still runs, gives no hit. The group's record
// is the award and holds the sound and music to ask for (FFh: none).
// Nothing is looked up after a kicker hit; a hit on a kind 5 surface
// clears the hit.
func (b *Ball) findTargetHit() {
	v := &b.v
	c := b.c
	if b.rb(v.kickerHit) != 0 {
		return
	}
	clear := func() {
		b.ww(v.hitRecord, 0)
		b.ww(v.hitAward, 0)
	}
	if b.rb(v.lastHitKind) == 5 {
		clear()
		return
	}
	player := b.rb(v.playerBit)
	x, y := b.rw(v.hitX), b.rw(v.hitY)
	c.AX, c.BX = x, y
	c.DX = c.DX&0xFF00 | uint16(player)
	scratch := b.names["find_target_hit"] - 2 // the original keeps the sounds in its code segment
	inside := func(at uint16) bool {
		return x >= b.rw(at) && y >= b.rw(at+2) && x <= b.rw(at+4) && y <= b.rw(at+6)
	}
	si := b.rw(v.rects[2])
	for {
		if b.rw(si) == endOfList {
			c.SI = si
			clear()
			return
		}
		if inside(si) {
			break
		}
		si += 10
	}
	group := b.rw(si + 8)
	b.ww(v.hitAward, group)
	sounds := b.rw(group + 2)
	c.CX = sounds
	c.WW(c.CS, scratch, sounds)
	t := b.rw(group)
	for !inside(t + 6) {
		next := b.rw(t + 4)
		c.CX = next
		if next == 0 {
			c.SI = t
			clear()
			return
		}
		t = next
	}
	c.SI = t
	lit := b.rb(t+1) & player
	c.DX = uint16(lit)<<8 | uint16(player)
	if lit != 0 {
		clear()
		return
	}
	b.ww(v.hitRecord, t)
	if b.rb(t) == 7 && b.rw(t+0xE) != 0 {
		b.ww(v.hitAward, 0)
		b.ww(v.hitRecord, 0)
	}
	c.CX = sounds
	if sounds>>8 != 0xFF {
		b.wb(v.effectRequest, uint8(sounds>>8))
	}
	if uint8(sounds) != 0xFF {
		b.wb(v.musicRequest, uint8(sounds))
	}
}

// lightLinked lights, for the current player, the record that the hit
// record links to (+2).
func (b *Ball) lightLinked() {
	v := &b.v
	c := b.c
	rec := b.rw(v.hitRecord)
	if rec == 0 {
		return
	}
	c.BX = rec
	c.DX = b.rw(rec + 2)
	if c.DX == 0 {
		return
	}
	c.BX = c.DX
	p := b.rb(v.playerBit)
	c.AX = c.AX&0xFF00 | uint16(p)
	b.wb(c.BX+1, b.rb(c.BX+1)|p)
}

// lightTarget: targets of type 1 and 8 light for the current player, type
// 7 starts its timer (14h).
func (b *Ball) lightTarget() {
	v := &b.v
	c := b.c
	rec := b.rw(v.hitRecord)
	if rec == 0 {
		return
	}
	c.SI = rec
	kind := b.rb(rec) & 0x7F
	c.DX = uint16(kind)<<8 | c.DX&0xFF
	switch kind {
	case 1, 8:
		p := b.rb(v.playerBit)
		c.AX = c.AX&0xFF00 | uint16(p)
		b.wb(rec+1, b.rb(rec+1)|p)
	case 7:
		b.ww(rec+0xE, 0x14)
	}
}
