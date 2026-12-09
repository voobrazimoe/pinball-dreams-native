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
- +0 type: 14h scores and fires the award trigger, 15h only scores, 6 lock
  hole, 5 hole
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
(`current_message`); with none, `idle_messages` cycle.

Light
- +0 flags: 2 forced (shows +3, used for flashing), 4 always shows the blink
  state, 8 not counted for group completion, 10h blinks instead of
  staying lit, 20h chase, 40h blink
- +1 lit bits per player, +2 blink state, +3 forced state
- +4 lamp record: a lamp is a palette color (its +22h is the color index,
  set at run time); `lamp_on_color` and `copy_palette_entry` load it from the
  lit (`lamp_on_palette`) or unlit (`lamp_off_palette`) colors of the table
- +6 next light of the chain

## Light lists

- `light_groups`: award records whose +0 is the first light of a chain, with
  the blink rate at +16h/+17h and the chase state at +18h. `light_animate`
  runs blink and chase, `light_refresh` shows them for the current player.
  When every counted light is lit, `check_light_groups` switches them off,
  fires the group award and `light_group_flash` flashes the group.
- `lane_groups`: `rotate_lane_lights` moves the lit lights one place along the
  chain on every flipper press (`flipper_pressed`).
- `ladder_groups`: `blink_next_light` makes the first unlit light blink.
- `drain_chains` (table 0 of PD.EXE only): every period `light_drain`
  switches the last lit light off and steps the chain's trigger back.
- `random_lights` and `random_light_award`: `light_random` lights one at
  random, `random_light_flash` flashes them and awards the lit one.
- Target groups: when every target of a group is lit, `check_target_banks`
  fires the group award and `target_bank_reset` switches the targets off one
  by one.

## Other setup lists

- `lock_holes`: 6-byte entries (event, light, state: 0 empty, FFFFh
  locked). `reset_locks` empties them; `collect_lock_jackpot` pays per
  locked ball.
- `modes_per_ball`, `triggers_per_ball`: started bits and step counters put
  back at every new ball (`reset_modes_for_ball`, `reset_triggers_for_ball`)
  and at a new game.
- `attract_messages`: the attract mode's messages. `attract_tour` (table 0
  of PD.EXE): message, light list and scroll position per entry; the attract
  mode scrolls to that part of the table, lights it and explains it.
- `loop_mode`, `loop_award_mode`, `count_mode_b`: modes whose finishes are
  counted in the player record (`count_mode_progress`); `progress_messages`
  are shown for each count.
- `hold_mode`: the mode whose pool grows while the ball is held.
- `roulette_list`, `roulette_random`: entries for `spin_roulette` and the
  random table it starts from.
- `msg_player_up`, `msg_tilt`, `msg_game_over`, `msg_bonus`, `msg_count`:
  fixed panel messages; 84CC-84D2 are panel text lines.

## Mode routines

Shared code that modes call on finish: `mode_step_and_light`,
`award_extra_ball`, the bonus multiplier setters, `double_score`,
`double_bonus`, `hold_bonus` (`bonus_held`: the next ball keeps the
bonus), `raise_jackpot`, `collect_jackpot`, `collect_lock_jackpot`,
`add_hold_pool`, `spin_roulette`, `tally_bonus`, `show_progress_message`,
`check_hole_capture` (three variants), and a few empty ones. PD.EXE and
PD2.EXE share the routine set; each table picks the routines it uses.

## Other setup values

`ball_start_x/y` (24-bit position in the plunger lane), `plunger_exit_x`
(the ball counts as launched left of it), `loops_for_award`,
`msg_count_width`, `mirror_width`, the palette offsets and `sprite_frames`.
