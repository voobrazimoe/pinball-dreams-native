package physics

// Cells whose kind has low nibble F are not walls.

const (
	armGate  = 1 // a one-way gate may stop the ball
	armEvent = 2 // an event cell may fire
)

// specialCell decides whether the ball passes a special cell (kind in
// cell_kind, angle byte in angle, step direction mask in surface_angle);
// it reports true when the cell stops the ball like a wall.
//
// Kind 0Fh is a one-way gate: while armed it lets the ball through only
// in the direction the angle byte allows, otherwise it is a wall of kind
// 6. Passing disarms it until the ball touches no cell at all.
// Kind 1Fh is an event cell: while armed, its angle byte is a table event,
// run at once for the layer and gravity events and left in pending_event
// for the others; it disarms the same way. Other kinds pass.
func (b *Ball) specialCell(angle uint8) bool {
	v := &b.v
	arm := b.rb(v.cellArm)
	switch b.rb(v.cellKind) & 0xF0 {
	case 0x00:
		if arm&armGate == 0 {
			return false
		}
		b.wb(v.cellKind, 6)
		mask := b.rb(v.surfaceAngle)
		side := mask>>1 | mask<<7 // ror 1: x steps
		if mask >= 3 {            // y steps: ror 3, against the angle turned a quarter
			side = mask>>3 | mask<<5
			angle -= 0x40
		}
		if (side^angle)&0x80 == 0 {
			b.Paths["gate-closed"]++
			return true
		}
		b.Paths["gate-open"]++
		b.wb(v.cellArm, arm&^armGate)
	case 0x10:
		if arm&armEvent == 0 {
			return false
		}
		b.Paths["event"]++
		ev := b.tableLayerEvent(angle)
		b.wb(v.cellArm, b.rb(v.cellArm)&^armEvent)
		b.wb(v.pendingEvent, ev)
	}
	return false
}

// tableLayerEvent runs the events an event cell handles itself and
// returns FFh for them; any other event number comes back unchanged.
// FC/FB: gravity along the table 10h/9. FE/FD: the ball goes onto the
// upper (TBLDETHI) or lower (TBLDETLO) collision layer, with its object
// lists.
func (b *Ball) tableLayerEvent(ev uint8) uint8 {
	v := &b.v
	switch ev {
	case 0xFC:
		b.ww(v.gravityY, 0x10)
	case 0xFB:
		b.ww(v.gravityY, 9)
	case 0xFE, 0xFD:
		b.Paths["layer"]++
		from, layer, detail := v.rectsHi, v.layerHi, uint8(0xFF)
		if ev == 0xFD {
			from, layer, detail = v.rectsLo, v.layerLo, 0x80
		}
		for i := range v.rects {
			b.ww(v.rects[i], b.rw(from[i]))
		}
		bx := b.c.BX
		b.c.BX = layer
		b.call("build_collision_index")
		b.c.BX = bx
		b.wb(v.detailLayer, detail)
	default:
		return ev
	}
	return 0xFF
}
