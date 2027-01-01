package engine

import (
	"bytes"
	"slices"
	"strings"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/music"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"

	"pinballdreams/internal/dos"
	"pinballdreams/internal/options"
)

const (
	dosCRTRow        = 3
	dosHeadphonesRow = 5
	dosTurnRow       = 6 // where the host can turn the picture
	dosOptionTop     = 33
	dosOptionSpacing = 15
	dosHelpY         = 153
	dosHelpSpacing   = 13
)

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
	{"headphones", "HEADPHONES", []optionChoice{{"off", "OFF"}, {"on", "ON"}}},
}

func dosOptionY(row int) int { return dosOptionTop + row*dosOptionSpacing }

func (e *Engine) dosOptions(m *dos.Machine, key func(uint8) bool) {
	rows := slices.Clone(dosOptionRows[:])
	rows[dosCRTRow].choices = []optionChoice{{"off", "UNAVAILABLE"}}
	crtActive := m.CRT != nil && m.CRT.Supported
	saved := false
	if crtActive {
		original := m.CRT.Profile
		defer func() {
			if !saved {
				m.CRT.Profile = original
			}
		}()
	}
	if crtActive {
		rows[dosCRTRow].choices = make([]optionChoice, len(options.CRTNames))
		for i, name := range options.CRTNames {
			rows[dosCRTRow].choices[i] = optionChoice{name, strings.ToUpper(name)}
		}
	}
	turnActive := m.Turn != nil && m.Turn.Supported
	if turnActive {
		original := m.Turn.Turn
		defer func() {
			if !saved {
				m.Turn.Turn = original
			}
		}()
		var choices []optionChoice
		for t := range hostabi.TurnLeft + 1 {
			choices = append(choices, optionChoice{t.String(), t.Label()})
		}
		rows = append(rows, struct {
			key, title string
			choices    []optionChoice
		}{options.TurnKey, "ROTATE", choices})
	}
	if h := m.Headphones; h != nil {
		original := h.On
		defer func() {
			if !saved {
				h.On = original
			}
		}()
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
	if turnActive {
		values[options.TurnKey] = m.Turn.Turn.String()
	}
	if m.Headphones != nil && m.Headphones.On {
		values["headphones"] = "on"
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
		for i := 0; i <= len(rows); i++ {
			y := dosOptionY(i)
			if i == row {
				for j := 320 * (y - 4); j < 320*(y+14); j++ {
					pixels[j] = 2
				}
			}
			if i == len(rows) {
				drawOptionText(m, pixels[:], 16, y, 4, "SAVE AND EXIT")
				break
			}
			r := rows[i]
			drawOptionText(m, pixels[:], 16, y, 3, r.title)
			drawOptionText(m, pixels[:], 176, y, 4, r.choices[choices[i]].label)
		}
		drawOptionText(m, pixels[:], 16, dosHelpY, 3, "UP DOWN OR TAB - SELECT")
		drawOptionText(m, pixels[:], 16, dosHelpY+dosHelpSpacing, 3, "ENTER OR SPACE - CHANGE")
		hint := "ESC - SAVE AND EXIT"
		ink := byte(3)
		if failed {
			hint, ink = "COULD NOT SAVE", 4
		}
		drawOptionText(m, pixels[:], 16, dosHelpY+2*dosHelpSpacing, ink, hint)
		v.Draw(0, pixels[:])
	}
	save := func() error {
		for j, r := range rows {
			values[r.key] = r.choices[choices[j]].value
		}
		sound, _ := music.Parse(values[options.MusicKey])
		if m.Saves != "" {
			if err := settings.SaveFile(m.Saves, options.Name, options.Apply(record, values)); err != nil {
				return err
			}
			if err := options.SaveMusic(m.Saves, m.Dir, sound); err != nil {
				return err
			}
			if m.OnSave != nil {
				m.OnSave(options.Name)
			}
		}
		if crtActive {
			if err := m.CRT.Save(m.CRT.Profile); err != nil {
				return err
			}
		}
		if turnActive {
			if err := m.Turn.Save(); err != nil {
				return err
			}
		}
		if m.Headphones != nil {
			if err := m.Headphones.Save(); err != nil {
				return err
			}
		}
		e.music = sound
		return nil
	}
	var keys options.MenuInput
	saveRow := len(rows)
	draw()
	for {
		m.NextFrame()
		switch keys.Read(key) {
		case options.MenuPrevious:
			row = (row + saveRow) % (saveRow + 1)
		case options.MenuNext:
			row = (row + 1) % (saveRow + 1)
		case options.MenuActivate:
			if row != saveRow {
				choices[row] = (choices[row] + 1) % len(rows[row].choices)
				if crtActive && row == dosCRTRow {
					m.CRT.Profile = uint32(choices[row])
				}
				if m.Headphones != nil && row == dosHeadphonesRow {
					m.Headphones.On = choices[row] != 0
				}
				if turnActive && row == dosTurnRow {
					m.Turn.Turn = hostabi.Turn(choices[row])
				}
				break
			}
			fallthrough
		case options.MenuSave:
			if err := save(); err != nil {
				failed = true
				break
			}
			m.SetKey(keyEsc, false)
			saved = true
			return
		default:
			continue
		}
		draw()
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
