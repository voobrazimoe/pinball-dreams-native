package deluxe

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballdreams/internal/options"
)

const (
	crtOption    = 2
	saveOption   = 5
	cancelOption = 6
	// the port's own, in the free corner
	turnOption       = 8
	headphonesOption = 9
)

type panel struct {
	*menu
	layout, icons, background, record []byte
	pixels                            [320 * 200]byte
	order                             [48 * 24]int
	turnRect, headphonesRect          []byte // as the layout has them
}

func (m *menu) options() error {
	p := &panel{
		menu: m, layout: m.segment(0xc6e),
		icons:      file(m.Dir, "DDPCICON.SPR"),
		background: file(m.Dir, "DDPCBKGD.VGA"),
		record:     m.record(options.Name, options.Defaults),
	}
	saved := false
	if p.CRT != nil {
		original := p.CRT.Profile
		defer func() {
			if !saved {
				p.CRT.Profile = original
			}
		}()
	}
	if p.turns() {
		original := p.Turn.Turn
		defer func() {
			if !saved {
				p.Turn.Turn = original
			}
		}()
		p.turnRect = bytes.Clone(p.rect(7))
		copy(p.turnRect[2:4], p.rect(saveOption)[2:4])
		copy(p.turnRect[6:8], p.rect(saveOption)[6:8])
	}
	if p.Headphones != nil {
		original := p.Headphones.On
		defer func() {
			if !saved {
				p.Headphones.On = original
			}
		}()
		p.headphonesRect = bytes.Clone(p.rect(saveOption))
		left := (word(p.rect(cancelOption), 4) + word(p.rect(7), 0) - 48) / 2
		binary.LittleEndian.PutUint16(p.headphonesRect, uint16(left))
		binary.LittleEndian.PutUint16(p.headphonesRect[4:], uint16(left+48))
	}
	if len(p.background) != 64000 || len(p.icons) < 16474 {
		return fmt.Errorf("invalid options artwork")
	}
	for i := range 15 {
		off := word(p.icons, 2*i)
		if off+4+48*24 > len(p.icons) {
			return fmt.Errorf("invalid icon %d", i)
		}
	}
	m.VGA.Mode13()
	m.NextFrame()
	clear(m.VGA.DAC[:])
	p.shuffle()
	m.centerPointer(184)
	if p.CRT != nil {
		p.focusOption(0)
	}
	m.NextFrame()
	p.draw()
	pal := p.layout[0x301:]
	m.fade(pal, true, 256, m.NextFrame)
	hover, phase := -1, 0
	held := false
	var keys options.MenuInput
	for {
		m.NextFrame()
		var clicked, escape, activate bool
		if p.CRT == nil {
			// The reference runner keeps the original mouse controls.
			clicked, escape = m.input(2)
		} else {
			clicked = m.Mouse.Buttons != 0
			switch keys.Read(func(code uint8) bool { return m.down(int(code)) }) {
			case options.MenuPrevious:
				p.moveOption(-1)
			case options.MenuNext:
				p.moveOption(1)
			case options.MenuActivate:
				activate = true
			case options.MenuSave:
				m.SetKey(0x01, false)
				if err := p.save(); err != nil {
					return err
				}
				saved = true
				escape = true
			}
		}
		if escape {
			break
		}
		i := p.button()
		if i != hover {
			if hover >= 0 {
				p.border(hover, 0)
			}
			if i >= 0 {
				p.border(i, 255)
			}
			hover = i
		}
		if i >= 0 {
			a := 0x2aa + phase/4*3
			m.VGA.DAC[255] = [3]byte{p.layout[a] / 2, p.layout[a+1], p.layout[a+2]}
			phase = (phase + 1) % 64
		}
		p.show()
		if !clicked {
			held = false
		}
		if i < 0 || !(activate || clicked && !held) {
			continue
		}
		held = clicked
		if i == crtOption && p.CRT != nil {
			if p.CRT.Supported {
				p.CRT.Profile = (p.CRT.Profile + 1) % uint32(len(options.CRTNames))
				p.drawCRT()
				p.show()
			}
			continue
		}
		if i == turnOption {
			p.Turn.Turn = p.Turn.Turn.Next()
			p.drawTurn()
			p.show()
			continue
		}
		if i == headphonesOption {
			p.Headphones.On = !p.Headphones.On
			p.drawHeadphones()
			p.show()
			continue
		}
		switch i {
		case 4:
			p.defineKeys()
			hover = -1
			p.draw()
		case saveOption, cancelOption:
			if i == saveOption {
				if err := p.save(); err != nil {
					return err
				}
				saved = true
			}
			m.fade(pal, false, 256, m.NextFrame)
			return nil
		default:
			index := i
			if i == 7 {
				index = 12
			}
			p.record[index] = p.record[index]%p.rect(i)[9] + 1
			p.icon(i, true)
		}
	}
	m.fade(pal, false, 256, m.NextFrame)
	return nil
}

func (p *panel) save() error {
	if p.Saves == "" {
		return nil
	}
	if err := os.MkdirAll(p.Saves, 0700); err != nil {
		return err
	}
	if p.CRT != nil {
		p.record = options.Apply(p.record, map[string]string{"screen": "colour"})
	}
	path := filepath.Join(p.Saves, options.Name)
	if err := os.WriteFile(path, p.record, 0600); err != nil {
		return err
	}
	if p.CRT != nil && p.CRT.Supported {
		if err := p.CRT.Save(p.CRT.Profile); err != nil {
			return err
		}
	}
	if p.turns() {
		if err := p.Turn.Save(); err != nil {
			return err
		}
	}
	if p.Headphones != nil {
		if err := p.Headphones.Save(); err != nil {
			return err
		}
	}
	if p.OnSave != nil {
		p.OnSave(path)
	}
	return nil
}

func (p *panel) turns() bool { return p.Turn != nil && p.Turn.Supported }

func (p *panel) rect(i int) []byte {
	switch i {
	case turnOption:
		return p.turnRect
	case headphonesOption:
		return p.headphonesRect
	}
	return p.layout[10+i*10:]
}

func (p *panel) button() int {
	x, y := p.Mouse.X/2, p.Mouse.Y
	if p.CRT != nil {
		r := p.rect(saveOption)
		if x >= 4 && x < word(r, 0) && y >= word(r, 2) && y <= word(r, 6) {
			return saveOption
		}
	}
	for i := range 8 {
		if contains(p.rect(i), x, y) {
			return i
		}
	}
	if p.turnRect != nil && contains(p.turnRect, x, y) {
		return turnOption
	}
	if p.headphonesRect != nil && contains(p.headphonesRect, x, y) {
		return headphonesOption
	}
	return -1
}

// The keyboard follows the visual order and wraps through Save and Exit.
func (p *panel) moveOption(step int) {
	order := []int{0, 1, crtOption, 3, 4, 7, saveOption}
	if p.turnRect != nil {
		order = slices.Insert(order, 6, turnOption)
	}
	if p.headphonesRect != nil {
		order = slices.Insert(order, len(order)-1, headphonesOption)
	}
	index := -1
	current := p.button()
	for i, button := range order {
		if current == button {
			index = i
			break
		}
	}
	if index < 0 {
		if step < 0 {
			p.focusOption(saveOption)
		} else {
			p.focusOption(0)
		}
		return
	}
	p.focusOption(order[(index+step+len(order))%len(order)])
}

func (p *panel) focusOption(button int) {
	r := p.rect(button)
	// Two mouse units per pixel. Move clamps to the current screen range.
	p.Mouse.Move(word(r, 0)+word(r, 4)-p.Mouse.X, (word(r, 2)+word(r, 6))/2-p.Mouse.Y)
}

func (p *panel) border(i int, color byte) {
	r := p.rect(i)
	x, y, right, bottom := word(r, 0)-2, word(r, 2)-2, word(r, 4)+1, word(r, 6)+1
	for j := x; j <= right; j++ {
		p.pixels[y*320+j] = color
		p.pixels[bottom*320+j] = color
	}
	for j := y; j <= bottom; j++ {
		p.pixels[j*320+x] = color
		p.pixels[j*320+right] = color
	}
}

func (p *panel) show() {
	p.blit(0, p.pixels[:])
	pos := 320*p.Mouse.Y + min(p.Mouse.X/2, 304)
	for i, c := range p.icons[word(p.icons, 0)+4:][:256] {
		if c != 0 {
			a := pos + i/16*320 + i%16
			p.VGA.Planes[a&3][a>>2] = c
		}
	}
}

func (p *panel) draw() {
	copy(p.pixels[:], p.background)
	for i := range 8 {
		if i != crtOption || p.CRT == nil {
			p.icon(i, false)
		}
	}
	for i := range int(p.layout[0x2dc]) {
		if i == crtOption && p.CRT != nil {
			p.drawCRT()
			continue
		}
		r := p.layout[0x2dd+i*6:]
		p.text(word(r, 0), word(r, 2), terminated(p.layout[word(r, 4):]))
	}
	if p.CRT != nil {
		p.text(4, 182, []byte("Save and exit"))
	}
	if p.turnRect != nil {
		p.drawTurn()
	}
	if p.headphonesRect != nil {
		p.drawHeadphones()
	}
	p.show()
}

// drawCRT replaces the display icon and caption at runtime. The original
// background, palette, typeface and mouse hitbox remain in use.
func (p *panel) drawCRT() {
	r := p.rect(crtOption)
	x := word(r, 0)
	caption := p.layout[0x2dd+crtOption*6:]
	captionX, captionY := word(caption, 0), word(caption, 2)
	for j := 0; j < 8; j++ {
		start := 320 * (captionY + j)
		copy(p.pixels[start+captionX:start+x-4], p.background[start+captionX:start+x-4])
	}
	name, icon := "unavailable", "N/A"
	if p.CRT.Supported {
		name, icon = options.CRTNames[p.CRT.Profile], "ON"
		if p.CRT.Profile == 0 {
			icon = "OFF"
		}
	}
	p.textIcon(crtOption, "CRT", icon)
	p.text(captionX, captionY, []byte("CRT filter - "+name))
}

// textIcon is an icon of the port's own: two words in a frame.
func (p *panel) textIcon(i int, title, value string) {
	r := p.rect(i)
	x, y := word(r, 0), word(r, 2)
	for j := 0; j < 24; j++ {
		for k := 0; k < 48; k++ {
			color := byte(64)
			if j == 0 || j == 23 || k == 0 || k == 47 {
				color = 252
			}
			p.pixels[320*(y+j)+x+k] = color
		}
	}
	p.text(x+(48-8*len(title))/2, y+2, []byte(title))
	p.text(x+(48-8*len(value))/2, y+13, []byte(value))
}

func (p *panel) drawTurn() {
	p.textIcon(turnOption, "Turn", map[hostabi.Turn]string{
		hostabi.TurnNone: "OFF", hostabi.TurnRight: "right", hostabi.TurnLeft: "left",
	}[p.Turn.Turn])
}

// drawHeadphones has a picture for the title, which is too long for the icon.
func (p *panel) drawHeadphones() {
	value := "OFF"
	if p.Headphones.On {
		value = "ON"
	}
	p.textIcon(headphonesOption, "", value)
	r := p.rect(headphonesOption)
	picture := [...]string{
		"    #########    ",
		"  ##         ##  ",
		" #             # ",
		" #             # ",
		"###           ###",
		"###           ###",
		"###           ###",
		" ##           ## ",
	}
	for y, line := range picture {
		for x, c := range line {
			if c == '#' {
				p.pixels[320*(word(r, 2)+3+y)+word(r, 0)+(48-len(line))/2+x] = 251
			}
		}
	}
}

// The selector reveals each changed icon in 24 batches of 48 pixels.
// Its timer seed is zero in the host, so the permutation is repeatable.
func (p *panel) shuffle() {
	for i := range p.order {
		p.order[i] = i
	}
	var seed uint16
	next := func() int {
		for {
			seed = 257*seed + 41
			if seed < 1151 {
				return int(seed)
			}
		}
	}
	for range 4000 {
		i, j := next(), next()
		p.order[i], p.order[j] = p.order[j], p.order[i]
	}
}

func (p *panel) icon(i int, animate bool) {
	r := p.rect(i)
	value := byte(1)
	if i < 4 {
		value = p.record[i]
	} else if i == 7 {
		value = p.record[12]
	}
	if value < 1 || value > r[9] {
		value = 1
	}
	id := int(p.layout[word(p.layout, 0x67+2*i)+int(value)-1]) + 1
	start := 320*word(r, 2) + word(r, 0)
	src := p.icons[word(p.icons, 2*id)+4:]
	for j, k := range p.order {
		p.pixels[start+k/48*320+k%48] = src[k]
		if animate && j%48 == 47 {
			p.show()
			p.NextFrame()
		}
	}
}

func (p *panel) text(x, y int, label []byte) {
	font := p.fonts[9600:]
	for _, c := range label {
		if c < 32 || c > 126 {
			break
		}
		glyph := font[word(font, 2*int(c-32))+4:]
		for i, b := range glyph[:64] {
			if b != 254 {
				p.pixels[(y+i/8)*320+x+i%8] = b
			}
		}
		x += 8
	}
}

func (p *panel) defineKeys() {
	pal := p.layout[0x301:]
	p.fade(pal, false, 256, p.NextFrame)
	p.blit(0, p.background)
	p.fade(pal, true, 256, p.NextFrame)
	var assigned [256]bool
	for i := range 4 {
		prompt := terminated(p.layout[word(p.layout, 0x2a0+2*i):])
		copy(p.pixels[:], p.background)
		p.text(160-len(prompt)*4, 96, prompt)
		p.blit(0, p.pixels[:])
		for {
			for !p.anyKey() {
				p.NextFrame()
			}
			code := p.data[lastKey]
			p.release()
			if assigned[code] {
				continue
			}
			assigned[code] = true
			binding := uint16(code>>3) | 1<<(8+(code&7))
			binary.LittleEndian.PutUint16(p.record[4+2*i:], binding)
			break
		}
	}
	p.blit(0, p.background)
	p.fade(pal, false, 256, p.NextFrame)
	p.fade(pal, true, 256, p.NextFrame)
}
