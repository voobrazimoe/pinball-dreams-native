/* What the shared macOS host (trilogy/hosts/macos of the Pinball Fantasies
   repository) needs to know about Pinball Dreams. */
#ifndef PF_GAME_H
#define PF_GAME_H
#define PF_GAME_NAME "Pinball Dreams"
/* The 400-line VGA refresh; the sound driver's timer follows it. */
#define PF_GAME_HZ 70.086
#define PF_GAME_WINDOW_WIDTH 960
#define PF_GAME_WINDOW_HEIGHT 720
/* Every 320-wide mode the game sets fills a 4:3 screen: 200 lines doubled
   to 400 (low resolution) or 350 lines (high resolution). */
#define PF_GAME_LOGICAL_HEIGHT(w,h) ((w)==320 ? 240 : (h))
/* Tab: next table. */
#define PF_GAME_TAB_KEY 15
#endif
