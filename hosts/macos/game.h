/* What the shared macOS host (trilogy/hosts/macos of the Pinball Fantasies
   repository) needs to know about Pinball Dreams. */
#ifndef PF_GAME_H
#define PF_GAME_H
#define PF_GAME_NAME "Pinball Dreams"
/* The 400-line VGA refresh; the sound driver's timer follows it. */
#define PF_GAME_HZ 70.086
#define PF_GAME_WINDOW_WIDTH 960
#define PF_GAME_WINDOW_HEIGHT 720
/* The table art has square pixels (the circles are round at 1:1), so the
   frame is shown at 1:1: 320x350 in the high resolution option as is, and
   the 200 lines the low resolution doubles to 400 as 200. */
#define PF_GAME_LOGICAL_HEIGHT(w,h) ((w)==320 && (h)==400 ? 200 : (h))
/* Tab: next table. */
#define PF_GAME_TAB_KEY 15
#endif
