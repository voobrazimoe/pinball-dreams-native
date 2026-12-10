package port

// Light group records: +0 first light, +16h frames to the next animation
// step, +17h its reload, +18h phase of the fill animation.
// Light records: +0 flags (1 random pick showing its flash phase, 2 the
// same for group flashes, 4 shows its blink state, 10h lit means off,
// 20h fill animation, 40h blinks), +1 lit (a bit per player), +2 blink
// state, +3 flash phase, +4 palette entry record, +6 next light.

// lightUpdate is the per-frame light work of the rules: animation, the
// lamp palette, table 0's draining chains and the ladder blinks. It
// leaves every register as it found it.
func (b *Ball) lightUpdate() {
	c := b.c
	ax, bx, cx, dx, si, di, bp := c.AX, c.BX, c.CX, c.DX, c.SI, c.DI, c.BP
	b.lightAnimate()
	b.lightRefresh()
	b.lightDrain()
	b.blinkNextLight()
	c.AX, c.BX, c.CX, c.DX, c.SI, c.DI, c.BP = ax, bx, cx, dx, si, di, bp
}

// lightAnimate steps the animation of every light group whose step
// counter ran out: blinking lights toggle, and a fill animation sets one
// more light of the chain to its phase per step, flipping the phase once
// the whole chain has it. Lights without flag 4 only animate in attract.
func (b *Ball) lightAnimate() {
	v := &b.v
	attract := b.rb(v.attractLights) != 0
	for list := b.rw(v.lightGroups); ; list += 2 {
		g := b.rw(list)
		if int16(g) < 0 {
			return
		}
		if b.rb(g+0x16) != 0 {
			b.wb(g+0x16, b.rb(g+0x16)-1)
			continue
		}
		b.wb(g+0x16, b.rb(g+0x17))
		for l := b.rw(g); ; {
			fl := b.rb(l)
			if !attract && fl&4 == 0 {
				break
			}
			if fl&0x40 != 0 {
				b.wb(l+2, ^b.rb(l+2))
				if l = b.rw(l + 6); l != 0 {
					continue
				}
				b.wb(g+0x16, b.rb(g+0x16)-1)
				break
			}
			if fl&0x20 != 0 {
				phase := b.rb(g + 0x18)
				for ; ; l = b.rw(l + 6) {
					if b.rb(l+2) != phase {
						b.wb(l+2, phase)
						break
					}
					if b.rw(l+6) == 0 {
						b.wb(g+0x18, ^phase)
						break
					}
				}
			}
			break
		}
	}
}

// lightRefresh shows each light lit or unlit for the current player by
// copying its on or off color into the palette, changing at most 10
// lights a frame. The player record keeps what each light shows (+18h
// on, one byte per light in group order); a tilt shows them all off.
func (b *Ball) lightRefresh() {
	c, v := b.c, &b.v
	attract := b.rb(v.attractLights) != 0
	bit := b.rb(v.playerBit)
	shown := b.rw(v.playerRecord) + 0x18
	left := 10
	for list := b.rw(v.lightGroups); ; list += 2 {
		g := b.rw(list)
		if int16(g) < 0 {
			return
		}
		for l := b.rw(g); l != 0; l = b.rw(l + 6) {
			fl := b.rb(l)
			var on uint8
			if fl&2 != 0 {
				on = b.rb(l + 3)
			} else {
				on = b.rb(l+1) & bit
				if fl&0x10 != 0 {
					// inverted: unlit is off, lit shows its blink state
					if on == 0 {
						goto show
					}
					on = 0
				}
				if attract || fl&4 != 0 {
					on |= b.rb(l + 2)
				}
			}
		show:
			want := on != 0 && b.rb(v.tilted) == 0
			if (b.rb(shown) != 0) == want {
				shown++
				continue
			}
			routine := "copy_palette_entry"
			if want {
				b.wb(shown, 0xFF)
				routine = "lamp_on_color"
			} else {
				b.wb(shown, 0)
			}
			if c.SI = b.rw(l + 4); c.SI != 0 {
				b.call(routine)
			}
			shown++
			if left--; left == 0 {
				return
			}
		}
	}
}

// lightDrain runs the draining chains of table 0: each chain has a
// timer (+0, reload +2); when it runs out, the last lit light of its
// light group (+4) goes off with the chain's sound (+8: effect, music),
// and the current player's counter in the record at +6 counts down.
func (b *Ball) lightDrain() {
	v := &b.v
	if b.rb(v.tableNumber) != 0 {
		return
	}
	bit := b.rb(v.playerBit)
	for list := b.rw(v.drainChains); ; list += 2 {
		ch := b.rw(list)
		if int16(ch) < 0 {
			return
		}
		if b.rw(ch) == 0 {
			b.ww(ch, b.rw(ch+2))
			b.drainLast(ch, bit)
			if rec := b.rw(ch + 6); rec != 0 {
				n := rec + 2 + uint16(b.rb(v.playerNumber))
				if b.rb(n) != 0 {
					b.wb(n, b.rb(n)-1)
				}
			}
		}
		b.ww(ch, b.rw(ch)-1)
	}
}

// drainLast switches off the last of the leading lit lights of the light
// group of chain ch. The lit lights are listed in drain_stack on the way;
// the word before it stands in when none is lit.
func (b *Ball) drainLast(ch uint16, bit uint8) {
	v := &b.v
	sp := v.drainStack
	if grp := b.rw(ch + 4); grp != 0 {
		for l := b.rw(grp); ; {
			if b.rb(l+1)&bit == 0 {
				break
			}
			b.ww(sp, l)
			sp += 2
			if l = b.rw(l + 6); l == 0 {
				break
			}
		}
	}
	sp -= 2
	l := b.rw(sp)
	if l == 0 || b.rb(l+1)&bit == 0 {
		return
	}
	b.wb(l+1, b.rb(l+1)&^bit)
	if snd := b.rw(ch + 8); snd != 0 {
		b.wb(v.effectRequest, uint8(snd>>8))
		b.wb(v.musicRequest, uint8(snd))
	}
}

// blinkNextLight makes the first unlit light of every ladder group blink
// and clears every light after it.
func (b *Ball) blinkNextLight() {
	v := &b.v
	bit := b.rb(v.playerBit)
	for list := b.rw(v.ladderGroups); ; list += 2 {
		g := b.rw(list)
		if int16(g) < 0 {
			return
		}
		l := b.rw(g)
		for b.rb(l+1)&bit != 0 {
			if l = b.rw(l + 6); l == 0 {
				break
			}
		}
		if l == 0 {
			continue
		}
		b.wb(l, b.rb(l)|0x40)
		for l = b.rw(l + 6); l != 0; l = b.rw(l + 6) {
			b.wb(l, b.rb(l)&0xBF)
			b.wb(l+1, b.rb(l+1)&^bit)
			b.wb(l+2, 0)
		}
	}
}
