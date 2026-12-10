package port

// rulesUpdate is the per-frame work of the table rules: the panel, the
// timers, the hold pool, then for each kind of object the ball may have
// hit this frame (targets, bumpers, slingshots, event cells) its lights
// and score, then the lights, modes and holes.
func (b *Ball) rulesUpdate() {
	c, v := b.c, &b.v
	b.updateScorePanel()
	b.modeTimers()
	b.holdAward()
	clearHit := func() {
		b.ww(v.hitRecord, 0)
		b.ww(v.hitAward, 0)
	}
	clearHit()
	b.findTargetHit()
	if b.rw(v.hitRecord) != 0 {
		b.lightLinked()
		b.lightTarget()
		b.awardHitScore()
	}
	clearHit()
	b.findZoneHit(b.rw(v.rects[0]), 2)
	if b.rw(v.hitRecord) != 0 {
		b.lightLinked()
		b.awardHitScore()
	}
	clearHit()
	b.findZoneHit(b.rw(v.rects[1]), 6)
	if b.rw(v.hitRecord) != 0 {
		b.lightLinked()
		b.awardHitScore()
	}
	clearHit()
	c.SetAL(b.rb(v.pendingEvent))
	c.SetAL(c.Inc8(c.AL()))
	if c.AL() != 0 { // FFh: no event; run_cell_event takes it 1-based
		b.runCellEvent()
	}
	if b.rw(v.hitRecord) != 0 {
		b.lightLinked()
		b.awardHitScore()
	}
	b.randomLightFlash()
	b.modeQueueUpdate()
	b.lightUpdate()
	b.checkTargetBanks()
	b.checkLightGroups()
	b.targetBankReset()
	b.lightGroupFlash()
	b.rotateLaneLights()
	b.targetTimers()
	b.holeRelease()
	b.clearHitState()
}
