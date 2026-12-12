package port

import (
	"bytes"
	"fmt"
	"strings"

	"pinballdreams/internal/x86"
)

// flagsOut are the flags a routine's callers test after it returns; the
// others are not compared by Check.
var flagsOut = map[string]string{
	"arm_lock_lights": "Z", "add_matching_score": "Z", "switch_game_record": "Z",
	"ball_step_deltas":          "",
	"flippers_and_gravity":      "",
	"flipper_update":            "",
	"udiv16":                    "",
	"sdiv16":                    "",
	"ball_bounce":               "",
	"collision_lookup":          "CZS",
	"ball_probe":                "CZ",
	"flipper_sweep":             "",
	"ball_substep":              "",
	"hit_dispatch":              "",
	"bounce_and_restep":         "",
	"ball_frame":                "",
	"find_zone_hit":             "",
	"find_bumper_hit":           "",
	"find_slingshot_hit":        "",
	"find_target_hit":           "",
	"light_linked":              "",
	"light_target":              "",
	"bcd_add":                   "",
	"award_hit_score":           "",
	"clear_hit_state":           "",
	"check_target_banks":        "",
	"check_light_groups":        "",
	"target_bank_reset":         "",
	"light_group_flash":         "",
	"light_update":              "",
	"mode_queue_update":         "",
	"hold_award":                "",
	"update_score_panel":        "",
	"rules_update":              "",
	"fire_award_trigger":        "",
	"fire_trigger":              "",
	"bcd_sub":                   "S",
	"add_record_score":          "",
	"count_mode_progress":       "",
	"mode_step_and_light":       "",
	"award_extra_ball":          "",
	"collect_lock_jackpot":      "",
	"add_hold_pool":             "",
	"double_score":              "",
	"double_bonus":              "",
	"hold_bonus":                "",
	"show_progress_message":     "",
	"collect_jackpot":           "",
	"raise_jackpot":             "",
	"spin_roulette":             "Z",
	"check_hole_capture":        "Z",
	"check_hole_capture_2":      "Z",
	"check_hole_capture_3":      "Z",
	"set_bonus_multiplier_2":    "",
	"set_bonus_multiplier_3":    "",
	"set_bonus_multiplier_4":    "",
	"set_bonus_multiplier_5":    "",
	"set_bonus_multiplier_6":    "",
	"set_bonus_multiplier_7":    "",
	"set_bonus_multiplier_8":    "",
	"set_bonus_multiplier_9":    "",
	"set_bonus_multiplier_10":   "",
	"mode_routine_none":         "",
	"mode_routine_none_2":       "",
	"mode_routine_none_3":       "",
	"mode_routine_none_4":       "",
	"lamp_on_color":             "",
	"copy_palette_entry":        "",
	"reset_locks":               "",
	"show_text":                 "Z",
	"show_player_score":         "",
	"show_total_score":          "",
	"show_tally_score":          "",
	"play_message":              "Z",
	"play_idle_message":         "Z",
	"tally_bonus":               "",
	"tally_step":                "",
	"light_groups_clear_forced": "",
	"reset_modes_for_ball":      "",
	"reset_triggers_for_ball":   "",
	"reset_modes_for_game":      "",
	"reset_triggers_for_game":   "",
	"check_tilt":                "",
	"plunger_update":            "",
	"scroll_follow_ball":        "",
	"scroll_update":             "",
	"prepare_ball":              "",
	"reset_ball_state":          "",
	"clear_target_lights":       "",
	"clear_target_lights_of":    "",
	"table_ball_start":          "",
	"clear_mode_timers":         "",
	"reset_lamp_palette":        "",
	"serve_next_ball":           "",
	"next_player_or_game_over":  "",
	"light_groups_clear_all":    "",
	"add_count_points":          "",
	"serve_panel_text":          "Z",
	"attract_keys":              "",
	"attract_lights_step":       "",
	"light_refresh_attract":     "",
	"new_game":                  "",
	"clear_record_scores":       "",
	"reset_players":             "",
	"clear_shown_lights":        "",
	"table_game_start":          "",
	"hiscore_texts":             "",
	"table_setup":               "",
	"table_setup_0":             "",
	"table_setup_1":             "",
	"table_setup_2":             "",
	"table_setup_3":             "",
	"compare_score":             "",
	"run_cell_event":            "",
	"mode_timers":               "",
	"target_timers":             "",
	"rotate_lane_lights":        "",
	"light_random":              "",
	"random_light_flash":        "",
	"hole_release":              "",
}

// unchecked ports cannot be compared on their own: the translated
// hit_dispatch ends with a ret into its handler, which its caller then
// runs (it is checked as part of ball_substep); tally_bonus, the states and
// scroll_update wait for frames inside, and a frame cannot be run twice.
// The dumps of whole games cover them.
// Loading and quitting perform DOS and device I/O; TestLoadReloadQuit compares separate runs.
// Video, palette writes and frame waits must not run twice. Compare
// those externally, with separate machines and the same input.
var unchecked = map[string]bool{
	"state_unused_0C": true,
	// Playfield setup and sprite composition change VGA memory and latches.
	"init_layer_sprites":     true,
	"init_table_lamps":       true,
	"prepare_lamp_palette":   true,
	"init_playfield":         true,
	"set_video_mode_320x400": true,
	"split_table2m_planes":   true,
	"build_flipper_sprites":  true,
	"sprite_rects":           true,

	// Startup, state dispatch and interrupt handlers run on the live machine.
	"start":                      true,
	"main_loop":                  true,
	"exit_program":               true,
	"fatal_error_exit":           true,
	"parse_command_line_digit":   true,
	"install_keyboard_handler":   true,
	"restore_keyboard_handler":   true,
	"keyboard_interrupt_handler": true,

	// The filesystem and allocation map belong to the machine.
	"load_file":        true,
	"save_file":        true,
	"load_hiscores":    true,
	"save_hiscores":    true,
	"load_options":     true,
	"dos_alloc_memory": true,
	"dos_free_memory":  true,
	"load_table_files": true,

	// The mixer cannot be rewound by copying CPU memory. TestTableAudio
	// compares two independent players, including every frame of PCM.
	"sound_driver_install":     true,
	"sound_driver_exec":        true,
	"sound_driver_init":        true,
	"sound_driver_unload":      true,
	"sound_driver_callback":    true,
	"sound_timer_callback":     true,
	"sound_driver_set_volume":  true,
	"sound_driver_play_module": true,
	"sound_driver_fade_volume": true,
	"sound_driver_play_track":  true,
	"sound_driver_play_music":  true,
	"sound_driver_play_sample": true,

	"flush_palette":         true,
	"set_palette":           true,
	"fill_palette":          true,
	"load_lamp_palette":     true,
	"set_screen_start":      true,
	"set_crtc_line_compare": true,
	"set_video_mode_13h":    true,
	"clear_video_memory":    true,
	"set_vga_plane":         true,
	"set_vga_write_mode_0":  true,
	"set_vga_write_mode_1":  true,
	"draw_char":             true,
	"wait_vsync":            true,
	"wait_frames":           true,
	"state_load_table":      true, "state_quit": true, "hit_dispatch": true, "tally_bonus": true, "scroll_update": true, "state_play": true, "state_tilt": true, "state_ball_lost": true, "end_of_ball_bonus": true, "state_serve_ball": true, "state_ball_held": true, "state_attract": true, "attract_step": true, "tour_scroll": true, "attract_scroll": true, "show_scroll": true, "state_game_over": true, "check_high_scores": true, "state_pause": true, "confirm_quit": true, "enter_high_score": true, "insert_high_score": true, "enter_initials": true, "clear_keyboard_state": true}

// regsDead are registers a routine leaves behind that no caller reads.
var regsDead = map[string]string{
	// bounce_and_restep calls ball_step_deltas next (AX) and the walk
	// in ball_substep restores BX and DX from its stack
	"ball_bounce": "AX BX DX",
	// ball_substep reloads AX from rot_cos right after
	"flipper_sweep": "AX",
	// every caller of hit_dispatch restores BX and DX from its stack and
	// reads steps_left from memory
	"bounce_and_restep": "AX BX DX",
}

// Check runs every port and its translated twin side by side: each call
// runs the port, keeps its result, rewinds and runs the translation, and
// reports any difference in the data segment, the stack segment, the
// registers or the flags its callers use. The game goes on with the
// translation's result.
func (b *Ball) Check(names map[string]uint16, report func(routine, what string)) {
	c := b.c
	var bufs [][4][]byte
	depth := 0
	for _, n := range Routines {
		if unchecked[n] {
			continue
		}
		a := names[n]
		port, orig := c.Ports[a], c.Orig[a]
		live := flagsOut[n]
		name := n
		c.Ports[a] = func() {
			if depth == len(bufs) {
				bufs = append(bufs, [4][]byte{})
				for i := range bufs[depth] {
					bufs[depth][i] = make([]byte, 0x10000)
				}
			}
			buf := &bufs[depth]
			depth++
			defer func() { depth-- }()
			save := *c
			ds, ss, gotDS, gotSS := buf[0], buf[1], buf[2], buf[3]
			region(c, b.ds, ds)
			region(c, c.SS, ss)
			port()
			got := *c
			region(c, b.ds, gotDS)
			region(c, c.SS, gotSS)
			*c = save
			restore(c, b.ds, ds)
			restore(c, c.SS, ss)
			orig()
			for _, d := range diffCPU(&got, c, live, regsDead[name]) {
				report(name, d)
			}
			// the stack below SP is free memory: what calls left there is
			// not part of a routine's result
			free := func(seg uint16, off int) bool {
				p := int(seg)*16 + off
				return p >= int(c.SS)*16 && p < int(c.SS)*16+int(min(c.SP, got.SP))
			}
			if d := diffMem(gotDS, c.Mem[int(b.ds)*16:int(b.ds)*16+0x10000], "ds", b.ds, free); d != "" {
				report(name, d+fmt.Sprintf(" (in: AX %04X BX %04X CX %04X DX %04X; out AX %04X CF %v ZF %v BX %04X DX %04X)", save.AX, save.BX, save.CX, save.DX, c.AX, c.CF, c.ZF, c.BX, c.DX))
			}
			if d := diffMem(gotSS, c.Mem[int(c.SS)*16:int(c.SS)*16+0x10000], "ss", c.SS, free); d != "" {
				report(name, d)
			}
		}
	}
}

func region(c *x86.CPU, seg uint16, into []byte) { copy(into, c.Mem[int(seg)*16:]) }

func restore(c *x86.CPU, seg uint16, b []byte) { copy(c.Mem[int(seg)*16:], b) }

func diffMem(got, want []byte, seg string, at uint16, free func(uint16, int) bool) string {
	if bytes.Equal(got, want) {
		return ""
	}
	for i := range got {
		if got[i] != want[i] && !free(at, i) {
			return fmt.Sprintf("%s:%04X port %02X translation %02X", seg, i, got[i], want[i])
		}
	}
	return ""
}

func diffCPU(got, want *x86.CPU, flags, dead string) []string {
	var out []string
	regs := []struct {
		n    string
		g, w uint16
	}{
		{"AX", got.AX, want.AX}, {"BX", got.BX, want.BX}, {"CX", got.CX, want.CX},
		{"DX", got.DX, want.DX}, {"SI", got.SI, want.SI}, {"DI", got.DI, want.DI},
		{"BP", got.BP, want.BP}, {"SP", got.SP, want.SP}, {"DS", got.DS, want.DS},
		{"ES", got.ES, want.ES}, {"Ret", got.Ret, want.Ret},
	}
	for _, r := range regs {
		if r.g != r.w && !strings.Contains(dead, r.n) {
			out = append(out, fmt.Sprintf("%s port %04X translation %04X", r.n, r.g, r.w))
		}
	}
	for _, f := range flags {
		var g, w bool
		switch f {
		case 'C':
			g, w = got.CF, want.CF
		case 'Z':
			g, w = got.ZF, want.ZF
		case 'S':
			g, w = got.SF, want.SF
		case 'O':
			g, w = got.OF, want.OF
		}
		if g != w {
			out = append(out, fmt.Sprintf("%cF port %v translation %v", f, g, w))
		}
	}
	return out
}

// Count counts the calls of every port into calls.
func (b *Ball) Count(names map[string]uint16, calls map[string]int) {
	for _, n := range Routines {
		a, name := names[n], n
		f := b.c.Ports[a]
		b.c.Ports[a] = func() { calls[name]++; f() }
	}
}
