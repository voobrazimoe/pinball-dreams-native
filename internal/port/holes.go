package port

// clearHitState forgets the last hit once the frame's rules have used it,
// unless the ball is held.
func (b *Ball) clearHitState() {
	v := &b.v
	if b.rb(v.ballHeld) != 0 {
		return
	}
	b.ww(v.hitAward, 0)
	b.ww(v.hitRecord, 0)
	b.ww(v.hitX, 0)
	b.ww(v.hitY, 0)
	b.wb(v.kickerHit, 0)
}

// holeRelease keeps the ball held while a hole has it, and lets it go
// (sound 8) once the hole is done and every queued message has been shown.
func (b *Ball) holeRelease() {
	v := &b.v
	hold := func() { b.wb(v.ballHeld, 0xFF) }
	if b.rb(v.holeReleasing) == 0 {
		if b.rb(v.holeBusy) != 0 {
			hold()
		}
		return
	}
	if b.rw(v.currentMessage) != 0 {
		hold()
		return
	}
	b.c.SI = b.rw(v.queueEnd)
	if b.c.SI != b.rw(v.queueStart) {
		b.wb(v.holeReleasing, 0xFF)
		hold()
		return
	}
	if b.rb(v.holeBusy) != 0 {
		hold()
		return
	}
	b.wb(v.effectRequest, 8)
	b.wb(v.ballHeld, 0)
	b.wb(v.holeReleasing, 0)
}
