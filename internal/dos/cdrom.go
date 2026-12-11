package dos

import "github.com/voobrazimoe/pinball-fantasies-native/trilogy/cdaudio"

// CDDrive is the drive letter MSCDEX reports (D:, as the GOG setup mounts
// the CD).
const CDDrive = 3

// mscdex answers int 2Fh as MSCDEX does for the intro (DDPCINTR), which
// asks for the audio tracks and plays one: device requests (1510h) are
// IOCTL input (disk info, track info, volume size), play audio and stop.
// Without CD (m.CD nil) there are no audio tracks and nothing plays.
func (m *Machine) mscdex() {
	c := m.C
	switch c.AX {
	case 0x1500:
		c.BX, c.CX = 1, CDDrive
		return
	case 0x1510:
	default:
		return
	}
	req := c.BX
	busy := false
	switch c.RB(c.ES, req+2) {
	case 3: // IOCTL input: the control block is at the transfer address
		off, seg := c.RW(c.ES, req+0x0E), c.RW(c.ES, req+0x10)
		m.cdIoctl(seg, off)
	case 0x84: // play audio
		start := int(c.RW(c.ES, req+0x0E)) | int(c.RW(c.ES, req+0x10))<<16
		count := int(c.RW(c.ES, req+0x12)) | int(c.RW(c.ES, req+0x14))<<16
		if c.RB(c.ES, req+0x0D) == 1 {
			start = cdaudio.HSG(uint32(start))
		}
		if m.CD != nil {
			m.CD.Play(start, count)
		}
	case 0x85: // stop audio
		if m.CD != nil {
			m.CD.Stop()
		}
	}
	if m.CD != nil {
		busy = m.CD.Playing()
	}
	status := uint16(0x0100) // done
	if busy {
		status |= 0x0200
	}
	c.WW(c.ES, req+3, status)
}

func (m *Machine) cdIoctl(seg, off uint16) {
	c := m.C
	disc := &cdaudio.Disc{}
	if m.CD != nil {
		disc = m.CD.Disc()
	}
	dw := func(o uint16, v uint32) {
		c.WW(seg, off+o, uint16(v))
		c.WW(seg, off+o+2, uint16(v>>16))
	}
	switch c.RB(seg, off) {
	case 0x08: // volume size
		dw(1, uint32(disc.LeadOut()))
	case 0x0A: // audio disk info
		c.WB(seg, off+1, 1)
		c.WB(seg, off+2, uint8(disc.Last()))
		dw(3, cdaudio.RedBook(disc.LeadOut()))
	case 0x0B: // audio track info
		start, ok := disc.Start(int(c.RB(seg, off+1)))
		dw(2, cdaudio.RedBook(start))
		control := uint8(0x01) // audio
		if !ok || c.RB(seg, off+1) == 1 {
			control = 0x41 // data
		}
		c.WB(seg, off+6, control)
	}
}
