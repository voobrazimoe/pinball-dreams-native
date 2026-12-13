package engine

import (
	"bytes"
	"strings"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/music"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"

	"pinballdreams/internal/dos"
	"pinballdreams/internal/options"
)

const dosCRTRow = 3

type optionChoice struct{ value, label string }

var dosOptionRows = [...]struct {
	key, title string
	choices    []optionChoice
}{
	{"resolution", "RESOLUTION", []optionChoice{{"low", "320X200"}, {"high", "320X350"}}},
	{"balls", "BALLS", []optionChoice{{"3", "3"}, {"5", "5"}}},
	{"angle", "TABLE ANGLE", []optionChoice{{"low", "LOW"}, {"high", "HIGH"}}},
	{options.CRTKey, "CRT FILTER", nil},
	{options.MusicKey, "MUSIC", []optionChoice{{"on", "ON"}, {"jingles", "JINGLES"}, {"off", "EFFECTS ONLY"}}},
}

func (e *Engine) dosOptions(m *dos.Machine, key func(uint8) bool) {
	rows := dosOptionRows
	rows[dosCRTRow].choices = []optionChoice{{"off", "UNAVAILABLE"}}
	crtActive := m.CRT != nil && m.CRT.Supported
	if crtActive {
		rows[dosCRTRow].choices = make([]optionChoice, len(options.CRTNames))
		for i, name := range options.CRTNames {
			rows[dosCRTRow].choices[i] = optionChoice{name, strings.ToUpper(name)}
		}
	}
	record := options.Load(m.Saves, m.Dir)
	values := make(map[string]string)
	for _, pair := range options.Text(record, nil) {
		values[pair[0]] = pair[1]
	}
	values[options.MusicKey] = e.music.String()
	values["screen"] = "colour"
	if crtActive {
		values[options.CRTKey] = options.CRTNames[m.CRT.Profile]
	}
	choices := make([]int, len(rows))
	for i, r := range rows {
		for j, choice := range r.choices {
			if values[r.key] == choice.value {
				choices[i] = j
				break
			}
		}
	}
	v := m.VGA
	selectorPalette := v.DAC
	defer func() { v.DAC = selectorPalette }()
	clear(v.DAC[:])
	v.DAC[1] = [3]byte{3, 5, 8}
	v.DAC[2] = [3]byte{7, 18, 24}
	v.DAC[3] = [3]byte{54, 57, 63}
	v.DAC[4] = [3]byte{56, 49, 26}
	var pixels [320 * 200]byte
	row := 0
	failed := false
	draw := func() {
		for i := range pixels {
			pixels[i] = 1
		}
		drawOptionText(m, pixels[:], 16, 12, 4, "SETTINGS")
		for i, r := range rows {
			y := 36 + 20*i
			if i == row {
				for j := 320 * (y - 4); j < 320*(y+14); j++ {
					pixels[j] = 2
				}
			}
			drawOptionText(m, pixels[:], 16, y, 3, r.title)
			drawOptionText(m, pixels[:], 176, y, 4, r.choices[choices[i]].label)
		}
		drawOptionText(m, pixels[:], 16, 151, 3, "UP DOWN OR TAB - SELECT")
		drawOptionText(m, pixels[:], 16, 165, 3, "SPACE - CHANGE")
		hint := "ENTER - SAVE    ESC - CANCEL"
		ink := byte(3)
		if failed {
			hint, ink = "COULD NOT SAVE    ESC - CANCEL", 4
		}
		drawOptionText(m, pixels[:], 16, 179, ink, hint)
		for i, b := range pixels {
			v.Planes[i&3][i>>2] = b
		}
	}
	// Use the host's raw navigation keys. Down also drives the spring,
	// which sets a second key bit for the Deluxe mouse menu.
	codes := [...]uint8{0x48, 0x50, 0x0f, 0x39, 0x1c, 0x01}
	var held [len(codes)]bool
	draw()
	for {
		m.NextFrame()
		for i, code := range codes {
			down := key(code)
			pressed := down && !held[i]
			held[i] = down
			if !pressed {
				continue
			}
			switch code {
			case 0x48:
				row = (row + len(choices) - 1) % len(choices)
			case 0x50, 0x0f:
				row = (row + 1) % len(choices)
			case 0x39:
				choices[row] = (choices[row] + 1) % len(rows[row].choices)
			case 0x01:
				m.SetKey(code, false)
				return
			case 0x1c:
				for j, r := range rows {
					values[r.key] = r.choices[choices[j]].value
				}
				if m.Saves == "" {
					return
				}
				if err := settings.SaveFile(m.Saves, options.Name, options.Apply(record, values)); err != nil {
					failed = true
					break
				}
				sound, _ := music.Parse(values[options.MusicKey])
				if err := options.SaveMusic(m.Saves, m.Dir, sound); err != nil {
					failed = true
					break
				}
				if crtActive {
					if err := m.CRT.Save(uint32(choices[dosCRTRow])); err != nil {
						failed = true
						break
					}
				}
				e.music = sound
				if m.OnSave != nil {
					m.OnSave(options.Name)
				}
				return
			}
			draw()
		}
	}
}

func drawOptionText(m *dos.Machine, pic []byte, x, y int, color byte, text string) {
	s := m.Selector
	// The second half of the font sheet is the transparent caption font
	// for both DOS editions.
	font := s.Font[320*10:]
	for _, c := range []byte(text) {
		i := bytes.IndexByte(s.Alphabet, c)
		if i >= 0 {
			for dy := range 10 {
				for dx, p := range font[dy*320+8*i:][:8] {
					if p != 0 {
						pic[(y+dy)*320+x+dx] = color
					}
				}
			}
		}
		x += 8
	}
}
