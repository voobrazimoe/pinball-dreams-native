# Table rules

Each table's rules are data in the program's data segment, plus a small set
of routines in the code. `tools/pdtables.py GAME.EXE [TABLE]` prints them
from the player's own copy; its output belongs in `build/` and never in the
repository, since it holds the game's own numbers and panel texts.

## Setup

`table_setup` calls `table_setup_0..3` for `table_number`. Each stores about
fifty words: list pointers, palette and sprite values, `mirror_width`. The
lists below are what the rules use. Pointers named `..._lo`/`..._hi` have one
list per collision layer; `table_layer_event` switches the current one.

## How a hit becomes a rule

1. The physics leaves `hit_x/hit_y` and the cell kind.
2. `find_target_hit`, `find_bumper_hit` and `find_slingshot_hit` look the
   point up in rectangle lists. Each list entry is a rectangle (x1, y1, x2, y2)
   and a record pointer, ended by FFFFh.
3. An event cell (kind 1Fh) gives an event number instead; entry N of
   `event_list` is its event record.
4. The hit gives an **award** record. It is scored (`award_hit_score`) and its
   **trigger** is fired (`fire_award_trigger`).
5. A trigger queues **modes** on `trigger_queue`; `mode_queue_update` runs
   them on the following frames.

## Records

Offsets in hex.

Award (16h bytes)
- +0 first target of the group (target groups), or the owning event
- +2 sound: effect in the high byte, music in the low byte, FFh = none
- +4 score, 6 bytes packed BCD, lowest byte first
- +C bonus, same format
- +14 trigger, 0 = none

Target (chained from a group award)
- +0 type: 1 and 8 light when hit, 7 starts a short timer (+E)
- +1 lit bits, one per player (`player_bit`)
- +2 light to switch on, +4 next target
- +6 rectangle x1, y1, x2, y2

Bumper or slingshot: +0 type, +2 light, +4 award.

Event (`event_list` entries)
- +0 type: 14h and 15h plain (the difference is not known yet), 6 lock hole, 5 hole
  that holds the ball and pays out in steps
- +2 light, +4 award
- for holes: +6 frames per step, +8 steps, +A/+C kick-out speed,
  +E/+10 kick-out position

Trigger
- type 2Ah ("all"): from +2 a list of entries ended by FFFFh; every entry is
  queued.
- any other type ("step"): +2 one step counter per player, from +A a list.
  Only the entry at the player's counter is queued, and the counter moves on
  (type 29h never moves it; a mode routine does). List codes: FFFFh stop,
  FFFEh back to the first entry, FFFDh one step back, FFFCh n go to step n.
- entry bits: 4000h nested trigger, 8000h start a mode, none: finish a mode.

Mode
- +0 type: 1Fh can always finish; 1Eh only after it was started for the
  player. +1 = FEh keeps it started after finishing.
- +2/+3 message priority for finish/start
- finish: +4 sound, +6 score, +E bonus, +18 light, +1A message, +16 routine
- start: +1C sound, +1E light (switched off again on finish), +20 message
- +22 started bits per player, +23 flags (1 routine runs every frame until it
  returns zero, 2/4 reload the timer on finish/start), +24 timer reload,
  +26 timer
- +28/+2A/+2C extra pointers used by `mode_step_and_light`

Message (8 bytes): +2 speed, +3 style, +4 text, 20 characters per page with
FFh between pages. The highest priority message wins the panel
(`current_message`); with none, `attract_messages` cycle.

Light: +0 flags, +1 lit bits per player, +2 state, +6 next light in a chain.

## Mode routines

Shared code that modes call on finish: `mode_step_and_light`,
`award_extra_ball`, the bonus multiplier setters, `double_score`,
`double_bonus`, `raise_jackpot`, `collect_jackpot`, `collect_lock_jackpot`,
`add_hold_pool`, `spin_roulette`, `tally_bonus`, `show_progress_message`,
`check_hole_capture` (three variants), and a few empty ones. PD.EXE and
PD2.EXE share the routine set; each table picks the routines it uses.

## Not yet known

- the light flags in detail and what `set_flag_8A9A` enables;
- the remaining setup words (sprite and panel values, the lists at 849C,
  849E, 84AC-84BC, 84C0-84CC, 84D2-84DC).
