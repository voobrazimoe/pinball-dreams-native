// Package port implements the table programs of both Dreams games.
// In the app, CPU.Funcs and CPU.Ports are the same dispatch map. In
// reference tests the original routines remain available via CPU.Orig
// so Check can compare the same machine state before and after a call.
package port

import (
	"fmt"

	"pinballdreams/internal/dos"
	"pinballdreams/internal/x86"
)

// Ball is the state of one table program, read and written in place in the
// game's data segment. Every ported routine is a method of it; the names in
// Routines tie them to the hints.
type Ball struct {
	extendedKey bool
	dreams2     bool // PD2 uses a full palette and two detail layers on every table
	c           *x86.CPU
	ds          uint16
	v           vars

	names    map[string]uint16
	setup    [][4]uint16 // table setup steps from the hints
	cells    uint16      // segment of the collision row index and cell lists
	musicSeg uint16
	audio    tableAudio
	lampSeg  uint16 // segment of the lamp colors
	saveSeg  uint16 // segment of the save flags

	// Paths counts how often the walk took each of its branches, for tests.
	Paths map[string]int

	// QuickServe gives a new ball to the player at once, as Fantasies
	// does: the serve jingle plays while the ball waits in the plunger
	// lane, instead of a pause of about 6 seconds with no control. Off,
	// the serve is the original's (the checks against the translation).
	QuickServe bool

	// Host is what a touch host sees and works beyond the keys, or nil.
	Host *Host

	// OnState, when set, hears of each game state before it runs.
	OnState func(state uint16)
}

// Host connects a table to a host without a keyboard.
type Host struct {
	// Question and Initials tell which prompt the table waits in.
	Question, Initials bool
	// Pulling holds the plunger at Pull (0 to 20h) instead of its key;
	// letting go of it shoots like the key.
	Pulling bool
	Pull    uint16
	// Scored is set once a game's high scores are entered and saved: only
	// the final scores still show.
	Scored bool
}

// call dispatches by the name recorded in the table layout.
func (b *Ball) call(name string) {
	b.c.Push(0)
	a, ok := b.names[name]
	if !ok {
		panic("port: unknown routine " + name)
	}
	b.c.Call(a)
	if b.c.Resume(0) { // a ret used as a jump (hit_dispatch) runs its target
		panic("physics: " + name + " did not return")
	}
}

// callAt runs the routine at addr (a handler from a table record).
func (b *Ball) callAt(addr uint16) {
	b.c.Push(0)
	b.c.Call(addr)
	if b.c.Resume(0) {
		panic(fmt.Sprintf("port: routine %04X did not return", addr))
	}
}

// vars are the data segment offsets of the state, by hints name.
type vars struct {
	previousGameRecord, unusedScoreMessage, unusedScoreText uint16

	layerColor, lampSprites, flippersPath uint16

	workStart, flippersSeg, stateTable, keyboardVector uint16

	scorePath, scoreDefaults, optionsPath, tablePaths, tableExtensions uint16
	tableBuffer, writeSize, fileHandle                                 uint16

	fadeDirection, fadeDelay, soundVolume, musicEnabled, spriteTickFlag uint16

	flipperDescriptor                                 uint16
	soundTick, paletteMode                            uint16
	tablePaletteOffset, videoCallback, tableStartWord uint16
	ballX, ballY, ballDX, ballDY                      uint16
	stepX, stepY, dirX, dirY                          uint16 // pixels to cross and their direction
	stepsLeft, walk                                   uint16

	flippersOff, keyState, keyLeft, keyRight uint16
	leftFlipper, rightFlipper                uint16 // speed, angle, frame, drawn frame
	leftDrawn, rightDrawn                    uint16
	gravityX, gravityY, spin                 uint16
	effectRequest, flipperPressed            uint16
	divCount                                 uint16

	cellKind, surfaceAngle, lastHitKind uint16
	surfaceParams, bounceParam          uint16
	leftPivot, rightPivot               uint16 // x, y
	kickerA, kickerB, tilted            uint16
	kickerHit, hitRecord, hitAward      uint16
	hitX, hitY                          uint16
	pushX, pushY, biasY, kickBoost      uint16
	rotCos, rotSin, along, sineTable    uint16
	probeY, flipperShapes, cellArm      uint16
	mirrorWidth                         uint16
	ballHeld, leftFrame, rightFrame     uint16

	pendingEvent, detailLayer, layerLo, layerHi                                       uint16
	hitHandlers                                                                       uint16
	gameState, ballSprite, screenX, screenY                                           uint16
	spriteFlags, ballLost                                                             uint16
	playerBit, musicRequest                                                           uint16
	holdInterval, holdCountdown, holdRecord                                           uint16
	holdSteps, playerRecord, panelTimer                                               uint16
	holeReleasing, holeBusy, currentMessage                                           uint16
	queueStart, queueEnd                                                              uint16
	eventList, lockHoles, locksArmed                                                  uint16
	lockChanged, multiballInterval                                                    uint16
	timedModes, laneGroups, tickCounter                                               uint16
	randomLights, randomAward, randomFlash                                            uint16
	tiltText                                                                          uint16
	lastPlayer, countLeft, countStep, countPoints, finalText, multiplierText          uint16
	heldText, savedScore, lostMessage, countMessage, countWidth                       uint16
	gameRunning, playerRecords, ballTextServe, playerUpText, serveMessage             uint16
	serveBlink, serveBlinkTimer, plungerExitX                                         uint16
	attractMessages, attractTour, options, quitRequest, attractTourOn, tourPause      uint16
	tourScrollY, attractScrollDown, attractMessagePtr, attractTourPtr                 uint16
	attractLightList, playerRecordsData, randomSeedA, randomSeedB, table3GameRecord   uint16
	newHighScore, gameOverLast, gameOverRounds, gameOverPlayer, gameOverMessage       uint16
	hiscoreDigit, hiscoreTable, hiscoreText                                           uint16
	spriteFrames, spriteFrameCopyA, spriteFrameCopyB                                  uint16
	soundDriverActive                                                                 uint16
	entryScore, entryInitials, entryLetter, letterSet, entryText, pauseText, quitText uint16
	musicAll                                                                          uint16
	startX, startY, difficulty, ballFlag9E, ballFlag9B                                uint16
	table1Start, table3Start, table3Mode, paletteColors, ballsPerGame, ballsPlayed    uint16
	scrollPos, scrollPosHi, scrollSpeed, scrollSpeedHi, screenMode, screenStart       uint16
	tiltWindow, nudgeCount, nudgePhase, keyNudge, keyPlunger, plungerSprite           uint16
	plungerPull, nudgeKeyHeld, startXHi, startYHi, plungerDraw                        uint16
	modesPerBall, triggersPerBall                                                     uint16
	tallyMessage, tallyTimer, tallyDigit, tallyUnit, tallyUnitStart                   uint16
	tallyUnitPtr, tallyScorePtr, tallyNibble                                          uint16
	textColumn, msgIdle, msgBlinkReload, msgBlinkCount, msgBlinkPhase                 uint16
	msgBlinkTimes, msgScroll, msgTime, msgFade, msgFadeSrc, msgFadeMore               uint16
	msgChars, blankText, fadeText, tallyScore                                         uint16
	lampOnPalette, lampOffPalette, lampPalette                                        uint16
	hole2, hole3                                                                      uint16
	rouletteRunning, roulettePos, rouletteDelay, rouletteSpeed                        uint16
	rouletteText, rouletteList, rouletteRandom, modeDone, modeBusy                    uint16
	doubleScratch, bonusHeld, progressMessages, jackpotStep                           uint16
	extraBallLight, extraBalls, jackpot, jackpotStart                                 uint16
	loopMode, loopAwardMode, countModeB, loopsForAward                                uint16
	holdStart, triggerUnused, triggerValue, triggerPlayer                             uint16
	ballText, ballsLeft, shownScore, bonusText                                        uint16
	bonusMultiplier, counterText                                                      uint16
	scoreTexts                                                                        [4]uint16
	holdMode, holdPool, holdStep, holdMessage                                         uint16
	idleMessages, idlePtr, playerText                                                 uint16
	activeMode, modeScript, triggerQueue, messagePrio                                 uint16
	attractLights, drainStack, drainChains                                            uint16
	ladderGroups, tableNumber, playerNumber                                           uint16
	bankDelay, bankNext, groupFlashTimer                                              uint16
	groupFlash, lightGroups                                                           uint16
	rects, rectsLo, rectsHi                                                           [3]uint16 // bumpers (zone a), slingshots (zone b), targets
}

// Routines are the names of the routines this package replaces.
var Routines = []string{
	"state_unused_0C", "mode_routine_none_5", "mode_routine_none_6",
	"add_matching_score", "switch_game_record", "arm_lock_lights",

	"init_layer_sprites", "init_table_lamps", "prepare_lamp_palette",
	"init_playfield", "set_video_mode_320x400",
	"split_table2m_planes", "build_flipper_sprites", "sprite_rects",

	"start", "main_loop", "exit_program", "fatal_error_exit",
	"parse_command_line_digit", "install_keyboard_handler",
	"restore_keyboard_handler", "keyboard_interrupt_handler",

	"load_file", "save_file", "load_hiscores", "save_hiscores",
	"load_options", "dos_alloc_memory", "dos_free_memory", "load_table_files",

	"idle_video_callback",
	"sound_driver_install", "sound_driver_exec", "sound_driver_init",
	"sound_driver_unload", "sound_driver_callback", "sound_timer_callback",
	"sound_driver_set_volume", "sound_driver_play_module", "sound_driver_fade_volume",
	"sound_driver_play_track", "sound_driver_play_music", "sound_driver_play_sample",

	"scan_collision_run", "build_collision_index", "index_flipper_shapes",
	"flipper_sprites", "set_sprite_frame", "flush_palette", "set_palette",
	"fill_palette", "load_lamp_palette", "set_screen_start", "set_crtc_line_compare",
	"set_video_mode_13h", "clear_video_memory", "set_vga_plane", "set_vga_write_mode_0",
	"set_vga_write_mode_1", "draw_char", "wait_vsync", "wait_frames",
	"video_display_on", "video_display_off",
	"ball_step_deltas", "flippers_and_gravity", "flipper_update", "udiv16", "sdiv16", "ball_bounce", "collision_lookup", "ball_probe", "flipper_sweep", "ball_substep", "hit_dispatch", "bounce_and_restep", "ball_frame",
	"find_zone_hit", "find_bumper_hit", "find_slingshot_hit", "find_target_hit",
	"light_linked", "light_target", "bcd_add", "award_hit_score",
	"clear_hit_state", "hole_release", "run_cell_event",
	"mode_timers", "target_timers", "rotate_lane_lights", "light_random", "random_light_flash",
	"check_target_banks", "check_light_groups", "target_bank_reset", "light_group_flash", "light_update", "mode_queue_update", "hold_award", "update_score_panel", "rules_update",
	"fire_award_trigger", "fire_trigger", "bcd_sub", "add_record_score", "count_mode_progress",
	"mode_step_and_light", "award_extra_ball", "collect_lock_jackpot", "add_hold_pool",
	"double_score", "double_bonus", "hold_bonus", "show_progress_message", "collect_jackpot", "raise_jackpot", "spin_roulette",
	"check_hole_capture", "check_hole_capture_2", "check_hole_capture_3", "set_bonus_multiplier_2", "set_bonus_multiplier_3", "set_bonus_multiplier_4", "set_bonus_multiplier_5", "set_bonus_multiplier_6", "set_bonus_multiplier_7", "set_bonus_multiplier_8", "set_bonus_multiplier_9", "set_bonus_multiplier_10", "lamp_on_color", "copy_palette_entry", "reset_locks",
	"show_text", "show_player_score", "show_total_score", "show_tally_score", "play_message", "play_idle_message", "tally_bonus", "tally_step",
	"light_groups_clear_forced", "reset_modes_for_ball", "reset_triggers_for_ball", "reset_modes_for_game", "reset_triggers_for_game", "check_tilt", "plunger_update", "scroll_follow_ball", "scroll_update",
	"state_load_table", "state_quit", "state_reload",
	"prepare_ball", "light_groups_clear_all", "state_tilt", "state_ball_lost", "end_of_ball_bonus", "add_count_points", "state_serve_ball", "state_ball_held", "serve_panel_text", "state_attract", "attract_keys", "attract_step", "tour_scroll", "attract_scroll", "show_scroll", "attract_lights_step", "light_refresh_attract", "new_game", "clear_record_scores", "reset_players", "clear_shown_lights", "table_game_start", "state_game_over", "check_high_scores", "hiscore_texts", "table_setup", "table_setup_0", "table_setup_1", "table_setup_2", "table_setup_3", "state_pause", "confirm_quit", "enter_high_score", "insert_high_score", "compare_score", "enter_initials", "clear_keyboard_state", "state_play", "serve_next_ball", "next_player_or_game_over", "reset_ball_state", "clear_target_lights", "clear_target_lights_of", "table_ball_start", "clear_mode_timers", "reset_lamp_palette", "mode_routine_none", "mode_routine_none_2", "mode_routine_none_3", "mode_routine_none_4"}

// Install replaces the routines of the program bound to c, using the
// names, variables and segments of its hints file.
func Install(c *x86.CPU, prog dos.Program) (*Ball, error) {
	names := prog.Names
	b := &Ball{c: c, ds: prog.DataSeg, names: names, setup: prog.Setup, Paths: map[string]int{}}
	if err := b.v.load(prog.Vars); err != nil {
		return nil, err
	}
	var ok bool
	if b.cells, ok = prog.Segs["collision_index"]; !ok {
		return nil, fmt.Errorf("physics: no segment collision_index in the hints")
	}
	b.v.fileHandle = prog.Vars["file_handle"] // only PD keeps a copy in the data segment
	_, b.dreams2 = prog.Vars["full_palette_offset"]
	if b.lampSeg, ok = prog.Segs["lamp_colors"]; !ok {
		return nil, fmt.Errorf("port: no segment lamp_colors in the hints")
	}
	if b.musicSeg, ok = prog.Segs["music_state"]; !ok {
		return nil, fmt.Errorf("port: no segment music_state in the hints")
	}
	b.audio.ramp = 256
	if b.saveSeg, ok = prog.Segs["save_flags"]; !ok {
		return nil, fmt.Errorf("port: no segment save_flags in the hints")
	}
	if c.Ports == nil {
		c.Ports = map[uint16]func(){}
	}
	ports := map[string]func(){
		"state_unused_0C":     b.unusedScoreState,
		"mode_routine_none_5": func() {},
		"mode_routine_none_6": func() {},
		"add_matching_score":  b.addMatchingScore,
		"switch_game_record":  b.switchGameRecord,
		"arm_lock_lights":     b.armLockLights,

		"init_layer_sprites":     b.initLayerSprites,
		"init_table_lamps":       b.initTableLamps,
		"prepare_lamp_palette":   b.prepareLampPalette,
		"init_playfield":         b.initPlayfield,
		"set_video_mode_320x400": b.tallVideoMode,
		"split_table2m_planes":   b.splitPlayfield,
		"build_flipper_sprites":  b.buildFlipperSprites,
		"sprite_rects":           b.spriteRects,

		"start":                      b.startTable,
		"main_loop":                  b.mainLoop,
		"exit_program":               b.exitProgram,
		"fatal_error_exit":           b.fatalExit,
		"parse_command_line_digit":   b.parseTable,
		"install_keyboard_handler":   b.installKeyboard,
		"restore_keyboard_handler":   b.restoreKeyboard,
		"keyboard_interrupt_handler": b.keyboardInterrupt,

		"load_file":        b.loadFile,
		"save_file":        b.saveFile,
		"load_hiscores":    b.loadHighScores,
		"save_hiscores":    b.saveHighScores,
		"load_options":     b.loadOptions,
		"dos_alloc_memory": b.allocMemory,
		"dos_free_memory":  b.freeMemory,
		"load_table_files": b.loadTableFiles,

		"idle_video_callback":      func() {}, // selected while the display is idle
		"sound_driver_install":     b.installSound,
		"sound_driver_exec":        b.installSound,
		"sound_driver_init":        b.initSound,
		"sound_driver_unload":      b.unloadSound,
		"sound_driver_callback":    b.musicJump,
		"sound_timer_callback":     b.soundTimer,
		"sound_driver_set_volume":  b.rampSound,
		"sound_driver_play_module": b.playModule,
		"sound_driver_fade_volume": b.fadeSound,
		"sound_driver_play_track":  b.playTrack,
		"sound_driver_play_music":  b.playMusic,
		"sound_driver_play_sample": b.playSample,

		"scan_collision_run":    b.scanCollisionRun,
		"build_collision_index": b.buildCollisionIndex,
		"index_flipper_shapes":  b.indexFlipperShapes,
		"flipper_sprites":       b.flipperSprites,
		"set_sprite_frame":      b.setSpriteFrame,
		"flush_palette":         b.flushPalette,
		"set_palette":           b.setPalette,
		"fill_palette":          b.fillPalette,
		"load_lamp_palette":     b.loadLampPalette,
		"set_screen_start":      b.setScreenStart,
		"set_crtc_line_compare": b.setLineCompare,
		"set_video_mode_13h":    b.setVideoMode13,
		"clear_video_memory":    b.clearVideoMemory,
		"set_vga_plane":         func() { b.planes(c.DL(), c.DH()) },
		"set_vga_write_mode_0":  func() { b.register(graphics, 5, 0) },
		"set_vga_write_mode_1":  func() { b.planes(15, 0); b.register(graphics, 5, 1) },
		"draw_char":             b.drawPanelGlyph,
		"wait_vsync":            b.waitVsync,
		"wait_frames":           b.waitFrameCount,
		// BIOS display enable/disable has no visible effect on the
		// frame-based host, just as in dos.Machine.interrupt.
		"video_display_on":  func() {},
		"video_display_off": func() {},

		"ball_step_deltas":          b.stepDeltas,
		"flippers_and_gravity":      b.flippersAndGravity,
		"flipper_update":            func() { b.flipperUpdate(c.BX, !c.ZF) },
		"udiv16":                    b.udiv16,
		"sdiv16":                    b.sdiv16,
		"ball_bounce":               b.ballBounce,
		"collision_lookup":          b.collisionLookup,
		"ball_probe":                b.ballProbe,
		"flipper_sweep":             b.flipperSweep,
		"ball_substep":              b.ballSubstep,
		"hit_dispatch":              b.hitDispatch,
		"bounce_and_restep":         b.bounceAndRestep,
		"ball_frame":                b.ballFrame,
		"find_zone_hit":             func() { b.findZoneHit(c.SI, c.CL()) },
		"find_bumper_hit":           func() { b.findZoneHit(b.rw(b.v.rects[0]), 2) },
		"find_slingshot_hit":        func() { b.findZoneHit(b.rw(b.v.rects[1]), 6) },
		"find_target_hit":           b.findTargetHit,
		"light_linked":              b.lightLinked,
		"light_target":              b.lightTarget,
		"bcd_add":                   func() { b.bcdAdd(c.DI, c.BP) },
		"award_hit_score":           b.awardHitScore,
		"clear_hit_state":           b.clearHitState,
		"hole_release":              b.holeRelease,
		"run_cell_event":            b.runCellEvent,
		"mode_timers":               b.modeTimers,
		"target_timers":             b.targetTimers,
		"rotate_lane_lights":        b.rotateLaneLights,
		"light_random":              b.lightRandom,
		"random_light_flash":        b.randomLightFlash,
		"check_target_banks":        b.checkTargetBanks,
		"check_light_groups":        b.checkLightGroups,
		"target_bank_reset":         b.targetBankReset,
		"light_group_flash":         b.lightGroupFlash,
		"light_update":              b.lightUpdate,
		"mode_queue_update":         b.modeQueueUpdate,
		"hold_award":                b.holdAward,
		"update_score_panel":        b.updateScorePanel,
		"rules_update":              b.rulesUpdate,
		"fire_award_trigger":        b.fireAwardTrigger,
		"fire_trigger":              b.fireTrigger,
		"bcd_sub":                   b.bcdSub,
		"add_record_score":          b.addRecordScore,
		"count_mode_progress":       b.countModeProgress,
		"mode_step_and_light":       b.modeStepAndLight,
		"award_extra_ball":          b.awardExtraBall,
		"collect_lock_jackpot":      b.collectLockJackpot,
		"double_score":              b.doubleScore,
		"double_bonus":              b.doubleBonus,
		"hold_bonus":                b.holdBonus,
		"show_progress_message":     b.showProgressMessage,
		"collect_jackpot":           b.collectJackpot,
		"raise_jackpot":             b.raiseJackpot,
		"spin_roulette":             b.spinRoulette,
		"check_hole_capture":        func() { b.checkHoleCapture(0) },
		"check_hole_capture_2":      func() { b.checkHoleCapture(b.v.hole2) },
		"check_hole_capture_3":      func() { b.checkHoleCapture(b.v.hole3) },
		"set_bonus_multiplier_2":    b.setBonusMultiplier(2),
		"set_bonus_multiplier_3":    b.setBonusMultiplier(3),
		"set_bonus_multiplier_4":    b.setBonusMultiplier(4),
		"set_bonus_multiplier_5":    b.setBonusMultiplier(5),
		"set_bonus_multiplier_6":    b.setBonusMultiplier(6),
		"set_bonus_multiplier_7":    b.setBonusMultiplier(7),
		"set_bonus_multiplier_8":    b.setBonusMultiplier(8),
		"set_bonus_multiplier_9":    b.setBonusMultiplier(9),
		"set_bonus_multiplier_10":   b.setBonusMultiplier(10),
		"mode_routine_none":         func() {},
		"mode_routine_none_2":       func() {},
		"mode_routine_none_3":       func() {},
		"mode_routine_none_4":       func() {},
		"lamp_on_color":             func() { b.lampColor(true) },
		"copy_palette_entry":        func() { b.lampColor(false) },
		"reset_locks":               b.resetLocks,
		"show_text":                 b.showText,
		"show_player_score":         b.showPlayerScore,
		"show_total_score":          b.showTotalScore,
		"show_tally_score":          b.showTallyScore,
		"play_message":              b.playMessage,
		"play_idle_message":         b.playIdleMessage,
		"tally_bonus":               b.tallyBonus,
		"tally_step":                b.tallyStep,
		"light_groups_clear_forced": b.lightGroupsClearForced,
		"reset_modes_for_ball":      b.resetModesForBall,
		"reset_triggers_for_ball":   b.resetTriggersForBall,
		"reset_modes_for_game":      b.resetModesForGame,
		"reset_triggers_for_game":   b.resetTriggersForGame,
		"check_tilt":                b.checkTilt,
		"plunger_update":            b.plungerUpdate,
		"scroll_follow_ball":        b.scrollFollowBall,
		"scroll_update":             b.scrollUpdate,
		"state_load_table":          b.stateLoadTable,
		"state_quit":                b.stateQuit,
		"state_reload":              b.stateReload,
		"prepare_ball":              b.prepareBall,
		"reset_ball_state":          b.resetBallState,
		"clear_target_lights":       b.clearTargetLights,
		"clear_target_lights_of":    b.clearTargetLightsOf,
		"table_ball_start":          b.tableBallStart,
		"clear_mode_timers":         b.clearModeTimers,
		"reset_lamp_palette":        b.resetLampPalette,
		"serve_next_ball":           b.serveNextBall,
		"next_player_or_game_over":  b.nextPlayerOrGameOver,
		"state_play":                b.statePlay,
		"light_groups_clear_all":    b.lightGroupsClearAll,
		"state_ball_lost":           b.stateBallLost,
		"end_of_ball_bonus":         b.endOfBallBonus,
		"add_count_points":          b.addCountPoints,
		"state_serve_ball":          b.stateServeBall,
		"state_ball_held":           b.stateBallHeld,
		"serve_panel_text":          b.servePanelText,
		"state_attract":             b.stateAttract,
		"attract_keys":              b.attractKeys,
		"attract_step":              b.attractStep,
		"tour_scroll":               b.tourScroll,
		"attract_scroll":            b.attractScroll,
		"show_scroll":               b.showScroll,
		"attract_lights_step":       b.attractLightsStep,
		"light_refresh_attract":     b.lightRefreshAttract,
		"new_game":                  b.newGame,
		"clear_record_scores":       b.clearRecordScores,
		"reset_players":             b.resetPlayers,
		"clear_shown_lights":        b.clearShownLights,
		"table_game_start":          b.tableGameStart,
		"state_game_over":           b.stateGameOver,
		"check_high_scores":         b.checkHighScores,
		"hiscore_texts":             b.hiscoreTexts,
		"table_setup":               b.tableSetup,
		"table_setup_0":             func() { b.runSetup(0) },
		"table_setup_1":             func() { b.runSetup(1) },
		"table_setup_2":             func() { b.runSetup(2) },
		"table_setup_3":             func() { b.runSetup(3) },
		"state_pause":               b.statePause,
		"confirm_quit":              b.confirmQuit,
		"enter_high_score":          b.enterHighScore,
		"insert_high_score":         b.insertHighScore,
		"compare_score":             b.compareScore,
		"enter_initials":            b.enterInitials,
		"clear_keyboard_state":      b.clearKeyboardState,
		"state_tilt":                b.stateTilt,
		"add_hold_pool":             b.addHoldPool,
	}
	for _, n := range Routines {
		a, ok := names[n]
		if !ok {
			return nil, fmt.Errorf("physics: no routine %s", n)
		}
		f := ports[n]
		if f == nil {
			return nil, fmt.Errorf("physics: routine %s has no port", n)
		}
		irq := n == "keyboard_interrupt_handler"
		far := irq || n == "sound_timer_callback" || n == "sound_driver_callback"
		c.Ports[a] = func() {
			f()
			c.Ret = c.Pop()
			if far {
				c.Pop() // saved CS
			}
			if irq {
				c.SetFlags(c.Pop())
			}
		}
	}
	return b, nil
}

// aliases are other names of the same variables in a hints file
// (PD2.EXE.hints calls the bumper and slingshot lists zone a and b).
var aliases = map[string]string{
	"bumper_rects":    "zone_a_rects",
	"slingshot_rects": "zone_b_rects",
}

func (v *vars) load(m map[string]uint16) error {
	for _, f := range []struct {
		p    *uint16
		name string
	}{
		{&v.ballX, "ball_x"}, {&v.ballY, "ball_y"},
		{&v.ballDX, "ball_dx"}, {&v.ballDY, "ball_dy"},
		{&v.stepX, "step_x"}, {&v.stepY, "step_y"},
		{&v.dirX, "dir_x"}, {&v.dirY, "dir_y"},
		{&v.stepsLeft, "steps_left"}, {&v.walk, "walk_balance"},
		{&v.flippersOff, "flippers_off"}, {&v.keyState, "key_state"},
		{&v.keyLeft, "key_left_flipper"}, {&v.keyRight, "key_right_flipper"},
		{&v.leftFlipper, "left_flipper"}, {&v.rightFlipper, "right_flipper"},
		{&v.previousGameRecord, "previous_game_record"}, {&v.unusedScoreMessage, "unused_score_message"}, {&v.unusedScoreText, "unused_score_text"},
		{&v.layerColor, "layer_color"}, {&v.lampSprites, "lamp_sprites"}, {&v.flippersPath, "flippers_path"},
		{&v.workStart, "work_start"}, {&v.flippersSeg, "flippers_segment"}, {&v.stateTable, "state_table"}, {&v.keyboardVector, "old_int9_offset"},
		{&v.scorePath, "hiscore_path"}, {&v.scoreDefaults, "hiscore_defaults"}, {&v.optionsPath, "options_path"},
		{&v.tablePaths, "table_paths"}, {&v.tableExtensions, "table_extensions"},
		{&v.tableBuffer, "table2m_segment"}, {&v.writeSize, "file_write_size"},
		{&v.fadeDirection, "fade_direction"}, {&v.fadeDelay, "fade_delay"}, {&v.soundVolume, "sound_volume"},
		{&v.musicEnabled, "music_enabled"}, {&v.spriteTickFlag, "sprite_tick_flag"},
		{&v.soundTick, "sound_tick"}, {&v.paletteMode, "palette_mode"},
		{&v.leftDrawn, "left_flipper_drawn"}, {&v.rightDrawn, "right_flipper_drawn"},
		{&v.gravityX, "gravity_x"}, {&v.gravityY, "gravity_y"}, {&v.spin, "ball_spin"},
		{&v.effectRequest, "effect_request"}, {&v.flipperPressed, "flipper_pressed"},
		{&v.divCount, "div_count"},
		{&v.cellKind, "cell_kind"}, {&v.surfaceAngle, "surface_angle"}, {&v.lastHitKind, "last_hit_kind"},
		{&v.surfaceParams, "surface_params"}, {&v.bounceParam, "bounce_param"},
		{&v.leftPivot, "left_flipper_pivot"}, {&v.rightPivot, "right_flipper_pivot"},
		{&v.kickerA, "kicker_a"}, {&v.kickerB, "kicker_b"}, {&v.tilted, "tilted"},
		{&v.kickerHit, "kicker_hit"}, {&v.hitRecord, "hit_record"}, {&v.hitAward, "hit_award"},
		{&v.hitX, "hit_x"}, {&v.hitY, "hit_y"},
		{&v.pushX, "flipper_push_x"}, {&v.pushY, "flipper_push_y"}, {&v.biasY, "bounce_bias_y"},
		{&v.kickBoost, "kick_boost"}, {&v.rotCos, "rot_cos"}, {&v.rotSin, "rot_sin"},
		{&v.along, "bounce_along"}, {&v.sineTable, "sine_table_ptr"},
		{&v.probeY, "probe_y"}, {&v.flipperShapes, "flipper_shapes"},
		{&v.cellArm, "cell_arm"}, {&v.mirrorWidth, "mirror_width"},
		{&v.ballHeld, "ball_held"}, {&v.leftFrame, "left_flipper_frame"},
		{&v.rightFrame, "right_flipper_frame"},
		{&v.hitHandlers, "hit_handlers"},
		{&v.gameState, "game_state"}, {&v.ballSprite, "ball_sprite"},
		{&v.screenX, "ball_screen_x"}, {&v.screenY, "ball_screen_y"},
		{&v.spriteFlags, "sprite_flags"}, {&v.ballLost, "ball_lost"},
		{&v.playerBit, "player_bit"}, {&v.musicRequest, "music_track_request"},
		{&v.holdInterval, "hold_award_interval"}, {&v.holdCountdown, "hold_award_countdown"},
		{&v.holdRecord, "hold_award_record"}, {&v.holdSteps, "hold_award_steps"},
		{&v.playerRecord, "player_record"}, {&v.panelTimer, "panel_score_timer"},
		{&v.holeReleasing, "hole_releasing"}, {&v.holeBusy, "hole_busy"},
		{&v.currentMessage, "current_message"},
		{&v.queueStart, "queue_start"}, {&v.queueEnd, "queue_end"},
		{&v.eventList, "event_list"}, {&v.lockHoles, "lock_holes"}, {&v.locksArmed, "locks_armed"},
		{&v.lockChanged, "lock_changed"}, {&v.multiballInterval, "multiball_interval"},
		{&v.timedModes, "timed_modes"}, {&v.laneGroups, "lane_groups"}, {&v.tickCounter, "tick_counter"},
		{&v.bankDelay, "bank_reset_delay"}, {&v.bankNext, "bank_reset_next"},
		{&v.groupFlashTimer, "group_flash_timer"}, {&v.groupFlash, "group_flash"}, {&v.lightGroups, "light_groups"},
		{&v.attractLights, "attract_lights"}, {&v.drainStack, "drain_stack"}, {&v.drainChains, "drain_chains"},
		{&v.ladderGroups, "ladder_groups"}, {&v.tableNumber, "table_number"}, {&v.playerNumber, "player_number"},
		{&v.activeMode, "active_mode"}, {&v.modeScript, "mode_script_running"},
		{&v.triggerQueue, "trigger_queue"}, {&v.messagePrio, "current_message_prio"},
		{&v.holdMode, "hold_mode"}, {&v.holdPool, "hold_pool"}, {&v.holdStep, "hold_step"},
		{&v.holdMessage, "hold_message"}, {&v.idleMessages, "idle_messages"}, {&v.idlePtr, "idle_ptr"},
		{&v.playerText, "player_text"},
		{&v.ballText, "ball_text"}, {&v.ballsLeft, "balls_left"}, {&v.shownScore, "shown_score"},
		{&v.scoreTexts[0], "score_text_a"}, {&v.scoreTexts[1], "score_text_b"}, {&v.scoreTexts[2], "score_text_c"}, {&v.scoreTexts[3], "score_text_d"},
		{&v.bonusText, "bonus_text"}, {&v.bonusMultiplier, "bonus_multiplier"}, {&v.counterText, "counter_text"},
		{&v.holdStart, "hold_start"}, {&v.triggerUnused, "trigger_unused"},
		{&v.triggerValue, "trigger_value"}, {&v.triggerPlayer, "trigger_player"},
		{&v.loopMode, "loop_mode"}, {&v.loopAwardMode, "loop_award_mode"},
		{&v.countModeB, "count_mode_b"}, {&v.loopsForAward, "loops_for_award"},
		{&v.extraBallLight, "extra_ball_light"}, {&v.extraBalls, "extra_balls"},
		{&v.jackpot, "jackpot"}, {&v.jackpotStart, "jackpot_start"},
		{&v.doubleScratch, "double_scratch"}, {&v.bonusHeld, "bonus_held"},
		{&v.progressMessages, "progress_messages"}, {&v.jackpotStep, "jackpot_step"},
		{&v.rouletteRunning, "roulette_running"}, {&v.roulettePos, "roulette_pos"},
		{&v.rouletteDelay, "roulette_delay"}, {&v.rouletteSpeed, "roulette_speed"}, {&v.rouletteText, "roulette_text"},
		{&v.rouletteList, "roulette_list"}, {&v.rouletteRandom, "roulette_random"},
		{&v.modeDone, "mode_done_flag"}, {&v.modeBusy, "mode_busy_flag"},
		{&v.hole2, "hole2_captured"}, {&v.hole3, "hole3_captured"},
		{&v.lampOnPalette, "lamp_on_palette"}, {&v.lampOffPalette, "lamp_off_palette"}, {&v.lampPalette, "lamp_palette"},
		{&v.textColumn, "text_column"}, {&v.msgIdle, "msg_idle"}, {&v.msgBlinkReload, "msg_blink_reload"}, {&v.msgBlinkCount, "msg_blink_count"}, {&v.msgBlinkPhase, "msg_blink_phase"}, {&v.msgBlinkTimes, "msg_blink_times"}, {&v.msgScroll, "msg_scroll"}, {&v.msgTime, "msg_time"}, {&v.msgFade, "msg_fade"}, {&v.msgFadeSrc, "msg_fade_src"}, {&v.msgFadeMore, "msg_fade_more"}, {&v.msgChars, "msg_chars"}, {&v.blankText, "blank_text"}, {&v.fadeText, "fade_text"}, {&v.tallyScore, "tally_score"},
		{&v.tallyMessage, "tally_message"}, {&v.tallyTimer, "tally_timer"}, {&v.tallyDigit, "tally_digit"}, {&v.tallyUnit, "tally_unit"}, {&v.tallyUnitStart, "tally_unit_start"}, {&v.tallyUnitPtr, "tally_unit_ptr"}, {&v.tallyScorePtr, "tally_score_ptr"}, {&v.tallyNibble, "tally_nibble"},
		{&v.modesPerBall, "modes_per_ball"}, {&v.triggersPerBall, "triggers_per_ball"},
		{&v.tiltWindow, "tilt_window"}, {&v.nudgeCount, "nudge_count"}, {&v.nudgePhase, "nudge_phase"}, {&v.keyNudge, "key_nudge"}, {&v.keyPlunger, "key_plunger"}, {&v.plungerSprite, "plunger_sprite"}, {&v.plungerPull, "plunger_pull"}, {&v.nudgeKeyHeld, "nudge_key_held"}, {&v.startXHi, "ball_start_x_hi"}, {&v.startYHi, "ball_start_y_hi"}, {&v.plungerDraw, "plunger_draw"},
		{&v.scrollPos, "scroll_pos"}, {&v.scrollPosHi, "scroll_pos_hi"}, {&v.scrollSpeed, "scroll_speed"}, {&v.scrollSpeedHi, "scroll_speed_hi"}, {&v.screenMode, "screen_mode"}, {&v.screenStart, "screen_start"},
		{&v.startX, "ball_start_x"}, {&v.startY, "ball_start_y"}, {&v.difficulty, "difficulty"}, {&v.ballFlag9E, "ball_flag_9e"}, {&v.ballFlag9B, "ball_flag_9b"}, {&v.table1Start, "table1_start_trigger"}, {&v.table3Start, "table3_start_trigger"}, {&v.table3Mode, "table3_start_mode"}, {&v.paletteColors, "palette_color_count"}, {&v.ballsPerGame, "balls_per_game"}, {&v.ballsPlayed, "balls_played"},
		{&v.musicAll, "music_request"},
		{&v.tablePaletteOffset, "table_palette_offset"}, {&v.videoCallback, "video_callback"}, {&v.tableStartWord, "table_start_word"},
		{&v.tiltText, "tilt_text"},
		{&v.lastPlayer, "last_player"}, {&v.countLeft, "count_left"}, {&v.countStep, "count_step"}, {&v.countPoints, "count_points"}, {&v.finalText, "final_score_text"}, {&v.multiplierText, "multiplier_text"},
		{&v.heldText, "held_text"}, {&v.savedScore, "saved_score"}, {&v.lostMessage, "lost_message"}, {&v.countMessage, "count_message"}, {&v.countWidth, "msg_count_width"},
		{&v.gameRunning, "game_running"}, {&v.playerRecords, "player_records"}, {&v.ballTextServe, "ball_text_serve"}, {&v.playerUpText, "player_up_text"}, {&v.serveMessage, "serve_message"}, {&v.serveBlink, "serve_blink"}, {&v.serveBlinkTimer, "serve_blink_timer"}, {&v.plungerExitX, "plunger_exit_x"},
		{&v.attractMessages, "attract_messages"}, {&v.attractTour, "attract_tour"}, {&v.options, "options"}, {&v.quitRequest, "quit_request"}, {&v.attractTourOn, "attract_tour_on"}, {&v.tourPause, "tour_pause"},
		{&v.tourScrollY, "tour_scroll_y"}, {&v.attractScrollDown, "attract_scroll_down"}, {&v.attractMessagePtr, "attract_message_ptr"}, {&v.attractTourPtr, "attract_tour_ptr"},
		{&v.attractLightList, "attract_light_list"}, {&v.playerRecordsData, "player_records_data"}, {&v.randomSeedA, "random_seed_a"}, {&v.randomSeedB, "random_seed_b"}, {&v.table3GameRecord, "table3_game_record"},
		{&v.newHighScore, "new_high_score"}, {&v.gameOverLast, "game_over_last_player"}, {&v.gameOverRounds, "game_over_rounds"}, {&v.gameOverPlayer, "game_over_player"}, {&v.gameOverMessage, "game_over_message"},
		{&v.hiscoreDigit, "hiscore_player_digit"}, {&v.hiscoreTable, "hiscore_table"}, {&v.hiscoreText, "hiscore_text"},
		{&v.spriteFrames, "sprite_frames"}, {&v.spriteFrameCopyA, "sprite_frame_copy_a"}, {&v.spriteFrameCopyB, "sprite_frame_copy_b"},
		{&v.soundDriverActive, "sound_driver_active"}, {&v.entryScore, "entry_score"}, {&v.entryInitials, "entry_initials"}, {&v.entryLetter, "entry_letter"}, {&v.letterSet, "letter_set"}, {&v.entryText, "entry_text"}, {&v.pauseText, "pause_text"}, {&v.quitText, "quit_text"},
		{&v.randomLights, "random_lights"}, {&v.randomAward, "random_light_award"}, {&v.randomFlash, "random_flash"},
		{&v.pendingEvent, "pending_event"}, {&v.detailLayer, "detail_layer"},
		{&v.flipperDescriptor, "flipper_descriptor"},
		{&v.layerLo, "layer_lo"}, {&v.layerHi, "layer_hi"},
		{&v.rects[0], "bumper_rects"}, {&v.rects[1], "slingshot_rects"}, {&v.rects[2], "target_rects"},
		{&v.rectsLo[0], "bumper_rects_lo"}, {&v.rectsLo[1], "slingshot_rects_lo"}, {&v.rectsLo[2], "target_rects_lo"},
		{&v.rectsHi[0], "bumper_rects_hi"}, {&v.rectsHi[1], "slingshot_rects_hi"}, {&v.rectsHi[2], "target_rects_hi"},
	} {
		a, ok := m[f.name]
		if alt, has := aliases[f.name]; !ok && has {
			a, ok = m[alt]
		}
		if !ok {
			return fmt.Errorf("physics: no variable %s in the hints", f.name)
		}
		*f.p = a
	}
	return nil
}

func (b *Ball) rb(a uint16) uint8     { return b.c.RB(b.ds, a) }
func (b *Ball) rw(a uint16) uint16    { return b.c.RW(b.ds, a) }
func (b *Ball) wb(a uint16, v uint8)  { b.c.WB(b.ds, a, v) }
func (b *Ball) ww(a uint16, v uint16) { b.c.WW(b.ds, a, v) }

func (b *Ball) copy8(dst, src uint16) {
	for i := uint16(0); i < 8; i += 2 {
		b.ww(dst+i, b.rw(src+i))
	}
}
