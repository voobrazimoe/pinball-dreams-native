package dos

import "fmt"

// The DOS menu and gameplay shared a program. Only the common gameplay
// states are reachable through the native table entry point.
func bindStandaloneTable(m *Machine, prog Program) error {
	states := [...]string{
		"state_quit",
		"state_load_table",
		"state_attract",
		"state_serve_ball",
		"state_ball_held",
		"state_play",
		"state_ball_lost",
		"state_game_over",
		"state_pause",
		"state_tilt",
		"exit_program",
		"state_reload",
		"state_unused_0C",
		"state_reload",
		"state_reload",
		"state_reload",
		"state_reload",
	}
	for i, name := range states {
		addr, ok := prog.Names[name]
		if !ok {
			return fmt.Errorf("missing state %s", name)
		}
		m.C.WW(m.DataSeg, prog.Vars["state_table"]+uint16(i*2), addr)
	}
	bounce, ok := prog.Names["bounce_and_restep"]
	if !ok {
		return fmt.Errorf("missing bounce handler")
	}
	for i := range uint16(8) {
		m.C.WW(m.DataSeg, prog.Vars["hit_handlers"]+i*2, bounce)
	}

	return nil
}
