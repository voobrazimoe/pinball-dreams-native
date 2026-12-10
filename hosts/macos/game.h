/* What the shared macOS host (trilogy/hosts/macos of the Pinball Fantasies
   repository) needs to know about Pinball Dreams. */
#ifndef PF_GAME_H
#define PF_GAME_H
#define PF_GAME_NAME "Pinball Dreams"
/* The 400-line VGA refresh; the sound driver's timer follows it. */
#define PF_GAME_HZ 70.086
#define PF_GAME_WINDOW_WIDTH 960
#define PF_GAME_WINDOW_HEIGHT 720
/* The art has square pixels (the table circles are round at 1:1), so the
   frame is shown at 1:1. The engine gives one row per line of video
   memory: 320x200 for a table in the low resolution option (doubled to 400
   scanlines on the VGA), 320x350 in the high one, 320x400 for the menu. */
#define PF_GAME_LOGICAL_HEIGHT(w,h) (h)
/* Tab: next table. */
#define PF_GAME_TAB_KEY 15
#endif
