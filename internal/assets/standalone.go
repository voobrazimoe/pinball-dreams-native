package assets

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
)

// Unpacked DOS releases. Offsets refer to the unrelocated MZ load image.
// The span order is graphics, table records, messages, file extensions,
// physics descriptors and per-pose flipper heights, initials alphabet,
// score defaults, score positions,
// and the edition's music data, selector alphabet and captions. No DOS startup or driver code is retained.
type standaloneLayout struct {
	packed, legacy string
	spans          []span
}

var standalone = map[string]standaloneLayout{
	"PD.EXE": {
		packed: "ed7d47c46aec1113d78f07c5173b7a01b1b38c814ce1c0a15010e700e885d5eb",
		legacy: "f38d1bbbf9dee1914889d42e1455edba53cda49960865ab0e5455949067d72f2",
		spans:  []span{{0x70c0, 0xa590}, {0xa5f9, 0x10b71}, {0x10b71, 0x12596}, {0x1259f, 0x125ab}, {0x125db, 0x12693}, {0x12863, 0x12888}, {0x128da, 0x1296a}, {0x128ca, 0x128da}, {0x1c3e8, 0x1c46a}, {0x1c47e, 0x1c48e}, {0x20c77, 0x20cd4}, {0x128a3, 0x128ca}, {0x1296a, 0x12c64}},
	},
	"PD2.EXE": {
		packed: "460f1948bf6833ec8fe677ec30ecaa9b9da58241ee60c22b3f542cfb1f2a3325",
		legacy: "ddbc1fe858df60997c19f95ee1ce2e47a48f2df445db60469dfdf7dd71d2ed75",
		spans:  []span{{0x6250, 0x9690}, {0x9738, 0xfd82}, {0xfd82, 0x11707}, {0x11710, 0x1171c}, {0x117f5, 0x1188b}, {0x11a6d, 0x11a92}, {0x11ae5, 0x11b75}, {0x11ad5, 0x11ae5}, {0x141a0, 0x14562}, {0x11aae, 0x11ad5}, {0x11b79, 0x11ead}},
	},
}

// StandaloneRecords takes the game data out of the program. Only that data
// has to match: the code around it, a loader or a crack does not matter.
func StandaloneRecords(path, name string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	l, ok := standalone[name]
	if !ok {
		return nil, fmt.Errorf("unknown program %s", name)
	}
	records, err := cut(b, l.spans)
	if err != nil || digest(records) != l.packed {
		return nil, fmt.Errorf("%s does not hold the expected game data", filepath.Base(path))
	}
	return records, nil
}

// cut joins spans of a program's load image, before relocation.
func cut(program []byte, spans []span) ([]byte, error) {
	if len(program) < 28 || string(program[:2]) != "MZ" {
		return nil, fmt.Errorf("not an MZ executable")
	}
	start := 16 * int(binary.LittleEndian.Uint16(program[8:]))
	var out []byte
	for _, s := range spans {
		if start+s.end > len(program) {
			return nil, fmt.Errorf("the program is too short")
		}
		out = append(out, program[start+s.begin:start+s.end]...)
	}
	return out, nil
}

// Selector contains the original DOS menu resources for this edition.
type Selector struct {
	Font, Palette, Positions, Alphabet, Captions []byte
}

// The native table handlers and setup hints share one address space per game.
// Normalize only known pointers. Never scan arbitrary words for address-like
// values: coordinates, packed scores and strings can look like pointers too.
func unpackStandalone(name string, b []byte) Image {
	layout := layouts[name]
	data := make([]byte, layout.spans[len(layout.spans)-1].end)
	var chunks [][]byte
	for _, s := range standalone[name].spans {
		size := s.end - s.begin
		chunks = append(chunks, b[:size])
		b = b[size:]
	}
	graphics, ds, music := 0x5700, 0x8bd0, 0x12680
	flippers, queue, paths, physics := 0xa7, 0x65a1, 0x80bc, 0x81ba
	alphabet, defaults, options := 0x8285, 0x82fd, 0x845e
	playerDelta, lampDelta, linkDelta := 0x4d6, 0x4d5, 62
	scoreName := "HISCORES.PD1"
	second := name == "PD2.EXE"
	if second {
		graphics, ds, music = 0x54b0, 0x88f0, 0x123b0
		flippers, queue, paths, physics = 0xa8, 0x6674, 0x80ef, 0x81ed
		alphabet, defaults, options = 0x8296, 0x830e, 0x846f
		playerDelta, lampDelta, linkDelta = 0x463, 0x463, 0
		scoreName = "HISCORES.PD2"
	}
	copy(data[graphics:], chunks[0])
	x := data[ds:]
	put := func(at, value int) { binary.LittleEndian.PutUint16(x[at:], uint16(value)) }
	adjust := func(at, delta int) { put(at, int(binary.LittleEndian.Uint16(x[at:]))+delta) }
	rebase := func(sites []uint16, delta int) {
		for _, off := range sites {
			adjust(int(off), delta)
		}
	}
	copy(x[flippers:], chunks[1])
	// The DOS releases lack one unused descriptor and its 112-byte message.
	copy(x[queue+0x86:], chunks[2][:0x273])
	copy(x[queue+0x369:], chunks[2][0x273:])
	copy(x[paths:], scoreName)
	copy(x[paths+23:], chunks[3])
	copy(x[physics:], chunks[4])
	copy(x[alphabet:], chunks[5])
	copy(x[defaults:], chunks[6])
	copy(x[options:], "DDPCOPTN.BIN")
	var effectPeriods [4]uint16
	if second {
		rebase(callSites2, -4)
		rebase(textSites2, 0x78)
		rebase(spriteSites2, -lampDelta)
		copy(data[music:], chunks[8])
	} else {
		rebase(linkSites1, linkDelta)
		rebase(callSites1, -0x2a)
		rebase(specialSites1, -0x28)
		rebase(textSites1, 0xb6)
		rebase(spriteSites1, -lampDelta)
		effectPeriods = standaloneMusic(data[music:], chunks[8], chunks[9], chunks[10])
	}
	for i := range 8 {
		adjust(queue-128+2*i, -playerDelta)
	}
	for i := range 3 {
		adjust(queue+2*i, -lampDelta)
	}
	for i := range 7 {
		adjust(queue+0x4a+8*i, linkDelta+8)
	}
	ball := 0x7d0c
	if second {
		ball = 0x7d80
	}
	for _, at := range []int{ball, ball + 96} {
		adjust(at, linkDelta+0x78)
		put(at+2, ds/16+LoadSegment)
	}
	// Flipper shape list, collision buffers and sine table.
	descriptor := physics + 0x64
	adjust(descriptor, linkDelta)
	put(descriptor+2, ds/16+LoadSegment)
	cells := 0x12a6
	if second {
		cells = 0x1279
	}
	put(descriptor+4, 0x960)
	put(descriptor+6, cells+LoadSegment)
	put(descriptor+8, 0x47e0)
	put(descriptor+10, cells+LoadSegment)
	put(descriptor+14, graphics/16+LoadSegment)
	// Start the volume envelope in the same state as a completed fade.
	x[options-15], x[options-14] = 16, 1
	palette := 0x2e50
	if second {
		palette = 0x2db8
	}
	selector := &Selector{Font: chunks[0][:6400], Palette: chunks[0][palette:][:1536], Positions: chunks[7], Alphabet: chunks[len(chunks)-2], Captions: chunks[len(chunks)-1]}
	return Image{Bytes: data, SS: layout.SS, SP: layout.SP, Extra: layout.Extra, Selector: selector, EffectPeriods: effectPeriods}
}

// Dreams I stores MOD orders and sample numbers in separate banks.
func standaloneMusic(out, tracks, index, effects []byte) (periods [4]uint16) {
	word := func(b []byte, off int) int { return int(binary.LittleEndian.Uint16(b[off:])) }
	put := func(off, v int) { binary.LittleEndian.PutUint16(out[off:], uint16(v)) }
	for i := range 4 {
		module := 0x2d + i*11
		put(13+4*i, module)
		copy(out[module:], fmt.Sprintf("LEVEL%d.MOD", i+1))

		out[16+4*i] = index[12+i]
		put(0x3b2+2*i, int(index[12+i]))
		start := word(index, 2*i) - word(index, 0)
		end := len(tracks)
		if i < 3 {
			end = word(index, 2*i+2) - word(index, 0)
		}
		out[15+4*i] = tracks[start]
		dest := 0x302 + i*41
		put(0x3a6+i*2, dest)
		copy(out[dest:], tracks[start:end])
		sample := word(effects, i*2) - word(effects, 0)
		stop := len(effects) - 16
		if i < 3 {
			stop = word(effects, 2*i+2) - word(effects, 0)
		}
		dest = 0x9a + 4*sample
		put(0x3ba+i*2, dest)
		periods[i] = uint16(word(effects, 8+2*i))
		for _, id := range effects[16+sample : 16+stop] {
			out[dest], out[dest+1], out[dest+2], out[dest+3] = 0, 64, id, 4
			dest += 4
		}
	}
	return periods
}
