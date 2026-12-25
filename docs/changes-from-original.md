# Changes from the original

The port keeps the table logic of PD.EXE and PD2.EXE as it is. The changes
below are deliberate: controls the Amiga version of Pinball Dreams has and
the PC version lacks, and quality-of-life changes taken over from Pinball
Fantasies and the shared trilogy app. The Amiga game's in-game instructions
(on its disks, PowerPacker-crunched) list Enter to add players, the mouse
or Down for the spring, Alt, Shift or Amiga to flip, and M for the in-game
music. Each one is checked against
the translated original; the hand-written port keeps the original
behaviour behind a switch for those checks.

## A new ball comes at once

The original pauses for about 6 seconds before each ball (`serve_ball`:
105 frames of silence, the serve jingle, 180 frames, the ball's sound,
45 frames, the panel text for 70 frames, 15 frames). The flippers stay
still until the ball has left the plunger lane.

The port gives the ball to the player at once, with the flippers live, as
Fantasies does. The serve jingle, the ball's sound and the music that waits
for the plunger play on their original timing while the ball waits in the
lane. If the ball leaves the lane first, the rest is not played.
The end of a ball also leaves out its last pauses after the bonus count
(35 and 30 frames with a still picture). (`port.Ball.QuickServe`, set by
the engine.)

## M picks what of the music plays

As in the Amiga version and in Fantasies, M switches the music during a
game. Like Fantasies (shared code, `trilogy/music`), it cycles three modes:
music and jingles, jingles only, effects only; the mode's name shows for two
seconds. The game's effects always play. The PC version has no music switch.

The options screen's music button (DDPCOPTN.BIN byte 1) has only on and
off. In the original, off stops PD.EXE from asking for any music, so
jingles go too and nothing can bring them back during the game. The port
lets the table read "on" and takes the button as the mode instead: off is
effects only, and on brings the music back if it was off. M writes its mode
back (off for effects only, on otherwise), and settings.ini keeps all three
(`music` = on, jingles or off).

## V shows the whole table

V switches between the original's scrolling view and the whole table at once,
320x536 with the score panel on top, as in Illusions. The choice is kept in
settings.ini (`view` = scroll or table). An upright phone always shows the
whole table. The game itself does not notice.

## Enter starts a game

As in the Amiga version and in Fantasies, Enter starts a game for one player
in the attract mode (as F1), and takes the shown letter in the high score
entry (as the nudge key).

## Keys are held long enough to be seen

The high score entry reads the keys every 6 frames. A key press from the
host lasts 8 frames, and a short tap of the nudge key stays down for 8
frames, so typed letters and the confirmation are not missed.

## Losing the focus pauses the game

As in Fantasies, when the window loses the focus or the app goes to the
background, a ball in play stops in the game's own pause (as P) and goes on
with any key or control. The original's pause does not see the extended keys,
such as the right Ctrl and Down, which are a flipper and the plunger by
default; the port's does. While the ball waits in the plunger
lane there is no pause to enter, as in the original.

## A game survives the end of the app

As in Fantasies, a game in progress when the system ends the app in the
background, or when its window is closed without the focus, is there at the
next launch: paused, or with the ball in the lane. It works once and is not
a save. See [architecture.md](architecture.md#suspended-game).

## High scores are written at once

The original writes the high scores when the table quits. The port writes
them as soon as they are entered, so closing the app does not lose them.

## The mouse works the plunger

As in the Amiga version and in Fantasies, while a ball waits in the
plunger lane the mouse pulled back holds the plunger, and a click or a
move forward lets it go. The pull grows a step a frame, as with the key.
