# Deluxe menu

The following notes describe the DOS originals. In the port the menu
still runs translated. The slide show and FLI player are native Go code.
On an imported installation the DOS command names select handlers and
do not refer to files on disk. See [runtime data](recomp.md#runtime-data-and-private-builds).


`DELUXE.BAT` runs `DELUXE\DDPCMAIN.EXE`. It rebuilds byte for byte like the
games; so do `DDPCINTR.EXE` (intro) and `DDFLIPLY.EXE` (FLI player). All
code of DDPCMAIN and DDPCINTR is reached. DDFLIPLY is mostly compiler
runtime and only partly reached; the port will play FLI files with its own
code, so it is left at that.

Names are in `hints/DDPCMAIN.EXE.hints`.

## Flow

1. `start`: `init_memory`, keyboard and mouse, `run_intro` (runs
   `ddpcintr.exe` with argument 2 or 3, picked from the timer: the CD
   audio track it plays under three pictures).
2. `menu_init` / `load_menu_screen`: mode X with 400 lines, the menu picture,
   both hiscore tables (`load_hiscores`, `draw_hiscores`), then a fade in.
3. `menu_loop`: mouse (`read_mouse`) or keys (`read_menu_keys`), scrolling
   at the screen edges (`scroll_by_mouse`), slow up and down scrolling while
   idle (`idle_scroll`), clicks through `menu_hotspots` (`menu_click`). Esc
   leaves the menu.
4. `start_selection` for `selection`:
   - 1-8, a table: fade out, stop the music, `play_table_fli` runs
     `ddfliply.exe` with the digit (the table's FLI animation), then
     `run_game` changes to `..\DREAMS1` or `..\DREAMS2` and runs `PD.EXE` or
     `PD2.EXE` with the table digit 0-3 on the command line. Back in the menu
     it reloads the screen and the hiscores.
   - 9 (F9): `language_screen` (five flags), then `after_language`: a
     pinball history browser (Name, Factory, Design, Year, Exit; picture
     `DDPCHIST.VGA`). Its lists (by name, factory, designer, year) run in
     BIOS mode 12h (640x480, 16 colours) with the mouse driver's own
     pointer (int 33h AX=1/2); a table's page is a picture and its text in
     VESA mode 101h (640x480, 256 colours; int 10h 4F00/4F01/4F02, 64 KB
     windows with 4F05), or mode 12h without VESA. The port emulates both
     (internal/vga) and draws the driver's pointer itself. The item handlers are reached through a
     word table (DS:D2ED of the image), listed as entries in the hints.
   - 10 (F10): `other_screen`, the options: number of balls, in-game music,
     colour or mono, table angle (difficulty), the four game keys, low or
     high resolution. OK writes the 13 bytes of `C:\DELUXE\DDPCOPTN.BIN`
     (see formats.md). The key definition reads the keyboard handler's
     last code (`last_scancode`) and refuses a key already taken.
5. On exit, `exit_with_code` prints the message for the code and returns to
   DOS.

Music runs through the sound driver on int 66h (`play_music`,
`stop_music`); `run_sound_setup` reads `SOUND.CFG` and runs the driver it
names. While music runs, `wait_frame` waits for the driver's tick instead of
the vertical retrace.

## For the port

The port does not need the menu's code: it needs its behaviour. A table
choice of 1-8 maps to program (`game_programs`), folder (`game_folders`) and
table digit 0-3 (`table_number` in the games); the table FLI and the intro
are optional extras.
