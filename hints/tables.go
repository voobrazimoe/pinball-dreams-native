// Package hints exposes the table layout to the standalone data viewer.
// The game build resolves these records at build time instead.
package hints

import (
	"embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed PD.EXE.hints PD2.EXE.hints
var tables embed.FS

// Setup returns the fixed word stores for a single table. Ignore calls
// and register assignments, which the viewer does not execute.
func Setup(program string, table int) (map[uint16]uint16, error) {
	raw, err := tables.ReadFile(program + ".hints")
	if err != nil {
		return nil, err
	}
	out := make(map[uint16]uint16)
	id := strconv.Itoa(table)
	for _, line := range strings.Split(string(raw), "\n") {
		content, _, _ := strings.Cut(line, ";")
		fields := strings.Fields(content)
		if len(fields) < 3 || fields[0] != "setup" || fields[1] != id || fields[2] != "word" {
			continue
		}
		if len(fields) != 5 {
			return nil, fmt.Errorf("invalid setup line %q", line)
		}
		off, err := strconv.ParseUint(fields[3], 16, 16)
		if err != nil {
			return nil, err
		}
		value, err := strconv.ParseUint(fields[4], 16, 16)
		if err != nil {
			return nil, err
		}
		out[uint16(off)] = uint16(value)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no setup for %s table %d", program, table)
	}
	return out, nil
}
