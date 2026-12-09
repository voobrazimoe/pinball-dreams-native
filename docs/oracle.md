# Oracle

`tools/oracle.py` runs the original PD.EXE or PD2.EXE from your copy,
headless, on the unicorn x86 emulator (`pip install unicorn`). It is the
reference the port is compared with, frame by frame.

    python3 tools/oracle.py game/DREAMS1/PD.EXE TABLE FRAMES \
        [--keys FRAME:SCANCODE:1|0,...] [--dump build/oracle.jsonl]

- TABLE is the command line digit the menu passes, 0-3 (`table_number`).
- A frame is one tick of the game: one call of `sound_timer_callback` (the
  game runs its frame from the sound driver's timer) or, without a driver,
  one `wait_vsync`.
- `--keys` sets and clears bits of `key_state` at given frames. Defaults:
  F1-F4 start a game for 1-4 players, left and right shift are the
  flippers, cursor down (scancode D0h) pulls the plunger, space nudges.
- `--trace NAME:OUT` writes the data segment and the collision segment
  before and after every call of the routine NAME (gzip, 64 KB + 64 KB per
  record). The port's step tests start from a "before" record, run the same
  routine and compare with the "after" record.
- `--itrace OUT` writes every instruction with its registers and flags
  (see `docs/recomp.md`).
- `--dump` writes the frame number and every `var` of the hints file as one
  JSON line per frame.

The small DOS behind it: memory allocation, file reads from the game folder
(`c:\deluxe\...` maps to the folder above it; writes are dropped, so the
copy is never changed), `SOUND.CFG` stands in for no sound card when it is
missing, the sound driver's exec reports success and int 66h does nothing.

The run is deterministic: the same keys give the same dump. Example: F1 at
frame 100 and the plunger held from frame 1100 to 1150 on table 0 serves
the ball, launches it, plays it until it drains and serves the next ball.
About 300 frames take 0.2 seconds.
