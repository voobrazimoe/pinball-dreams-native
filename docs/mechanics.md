# Game mechanics

How the ball moves and what it hits, as read from PD.EXE. PD2.EXE has the same
code at shifted addresses, and the per-kind bounce parameters are the same in
both. Names are the ones in `hints/PD.EXE.hints`.

## Frame and substeps

`ball_frame` runs `ball_substep` three times per frame. A substep:

1. `flipper_sweep` moves each flipper's collision frame toward the frame its
   angle asks for, one frame at a time, and tests the ball against every frame
   on the way. A hit gives cell kind 1 (left) or 2 (right). The right flipper
   uses the left flipper's shapes with x mirrored around `mirror_width`.
2. `ball_step_deltas` counts the whole pixels the ball crosses in x and y.
3. The ball walks those pixels one at a time. `ball_probe` tests each one
   against the collision layer (`collision_lookup`) and object spans. On a hit
   it sets `cell_kind` and `surface_angle` and `hit_dispatch` jumps through
   `hit_handlers` (every entry is `bounce_and_restep` in both programs).
4. The speed is added to the 24-bit position, then `flippers_and_gravity`
   turns the flippers, adds gravity and lets `ball_spin` decay by one toward 0.

## Bounce

`ball_bounce` puts the ball back on the pixel edge of the axis that hit and
calls `bounce_params`, which:

- copies five words for the cell kind (low nibble, kinds 0 and 1 share an
  entry) from `surface_params`: two friction terms for the speed along the
  surface, a divisor for the energy lost across it, and two kick thresholds;
- for a flipper hit (kinds 1 and 2) computes the speed of the flipper surface
  at the hit point, (hit point - pivot) turned by 90 degrees times the
  flipper's turning speed, into `flipper_push_x/y`. A hit on the pivot's
  far side gives no push;
- for kinds 10h-1Fh and 20h-2Fh points `hit_record` at the kicker records
  `kicker_a`/`kicker_b` and sets `kicker_hit`, unless the table is tilted.

Then the speed relative to the flipper surface is turned into the surface's
frame with the sine table: one part across the surface, one along it.

- Moving away from the surface: no bounce, the hit is forgotten.
- Moving into it: if the hit is a kicker and the speed passes both
  thresholds, `kick_boost` adds a fixed kick (a weaker one for kind 3 when the
  ball is already fast). The speed across is reversed, minus the part the
  divisor takes away. The speed along loses friction, scaled down for soft
  hits, and takes part of `ball_spin`.
- The result is turned back, the flipper surface speed is added, and both
  components are clamped to 0C80h. A zero x speed becomes 1.

## Cell kinds

The kind byte of a collision cell (`docs/formats.md`) selects the bounce
parameters by its low nibble. Kinds with high nibble 1 or 2 are kickers.
Kinds with low nibble F are handled by `special_cell` instead of bouncing:

- 0Fh: one-way gate. The ball passes when it moves in the direction the angle
  byte allows; from the other side it bounces as kind 6. The gate rearms once
  the ball has left every cell (`cell_arm`).
- 1Fh: event cell. The angle byte is an event number, run once per pass:
  - FCh/FBh set `gravity_y` to 10h/9 (probably steeper and flatter parts of the table);
  - FEh/FDh switch to the TBLDETHI/TBLDETLO layer and to that layer's target
    and zone lists (probably ramps over the floor);
  - any other number goes to `pending_event` and is run by `run_cell_event`
    on the next frame.

## Flippers

Each flipper has a turning speed, an angle (0 to 370h, 37h per frame, 17
frames) and a frame. Holding the key accelerates it up, letting go
accelerates it down, and it stops at either end. Pressing while both are at
rest plays the flipper sound. `flipper_sprites` picks the drawn frame.

## Objects and rules

`rules_update` runs once per frame after the ball has moved:

- `find_target_hit` looks the last hit point up in `target_rects`: a list of
  group rectangles, each with a chain of target rectangles. A target already
  lit for the current player (`player_bit`) is skipped. A hit plays the
  group's sound and music request.
- `find_zone_a_hit` and `find_zone_b_hit` do the same for two plain rectangle
  lists (sounds 2 and 6), which also mark the hit as a kicker hit.
- `light_target`, `light_linked` and `award_hit_score` light the target or
  the target it links to and add its score. Scores are packed BCD
  (`bcd_add`).
- `run_cell_event` runs events from event cells through `event_list`. Type 6
  is a lock hole, type 5 holds the ball and pays out in steps before kicking
  it out (`hold_award_interval`, `hold_award_steps`), type 14h runs a script.
  A hole sets the ball's speed and position from its record when it lets go.
- `mode_queue_update`, `mode_timers`, `target_timers`, `light_random` and
  `random_light_flash` run modes, their timers and the random lights.
- `hole_release` keeps the ball held while an award runs, then releases it.

## Tilt

`check_tilt` counts nudges in `tilt_window`; more than three in the window
starts `state_tilt`, which sets `tilted`. While tilted, kickers and zones
don't fire.
