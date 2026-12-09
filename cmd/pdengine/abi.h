#ifndef PF_ENGINE_ABI_H
#define PF_ENGINE_ABI_H
#include <stdint.h>
#include <stddef.h>
#ifdef __cplusplus
extern "C" {
#endif
#define PF_ABI_VERSION 1
#define PF_OK 0
#define PF_INVALID -1
#define PF_BUSY -2
#define PF_ERROR -3
#define PF_LEFT 0
#define PF_RIGHT 1
#define PF_SPRING 2
#define PF_TILT 3
#define PF_MODE_STARTUP 0
#define PF_MODE_SELECTOR 1
#define PF_MODE_SELECTOR_TEXT 2
#define PF_MODE_OPTIONS 3
#define PF_MODE_ATTRACT 4
#define PF_MODE_PLAYING 5
#define PF_MODE_PAUSED 6
#define PF_MODE_QUIT_QUESTION 7
#define PF_MODE_GAME_END 8
#define PF_MODE_INITIALS 9
#define PF_MODE_ENTRY_WAIT 10
#define PF_MODE_QUIT 11
#define PF_MODE_CLOSING 12
#define PF_STATE_CRT (1u << 4)
/* CRT profile in flags bits 5-6 when PF_STATE_CRT is set: 1 Lottes, 2 Hyllian, 3 Pi. */
#define PF_STATE_CRT_PROFILE(flags) (((flags) >> 5) & 3u)
/* Sink runs synchronously on the engine call path. PCM is interleaved signed
 * little-endian int16, 48000 Hz stereo; bytes is divisible by four. Borrowed
 * samples are valid ONLY during the callback: copy into a host-owned ring.
 * No engine reentry; native device callbacks consume the ring only. */
typedef void (*pf_pcm_sink)(void *context, const uint8_t *samples, uint32_t bytes);
int32_t pf_engine_abi_version(void);
/* data/state are UTF-8 paths, copied during creation. Error receives a bounded
 * NUL-terminated message when capacity > 0. Zero handle means failure. */
uint64_t pf_engine_create(char *data, char *state, int64_t ns, char *error, uint32_t capacity);
int32_t pf_engine_destroy(uint64_t handle);
int32_t pf_engine_suspend(uint64_t handle);
int32_t pf_engine_resume(uint64_t handle, int64_t ns);
int32_t pf_engine_set_action(uint64_t handle, uint32_t action, int32_t down);
int32_t pf_engine_key(uint64_t handle, uint8_t logical_make);
/* Optional additive ABI 1 gamepad input, serialized like other calls.
 * kind 0: button a, down b (0/1). Buttons 0..14 use SDL standard positions:
 * A B X Y Back Guide Start LStick RStick LShoulder RShoulder Up Down Left Right.
 * Buttons 15/16 are digital left/right trigger aliases.
 * kind 1: trigger axis a (4 left / 5 right), value b (0..32767).
 * kind 2: connect; a is initial held-button mask (17 bits), b ignored.
 * kind 3: disconnect; a/b ignored. Neither connection nor disconnect launches.
 * kind 4: glyph family a (0 generic, 1 Xbox, 2 PlayStation, 3 Nintendo).
 * kind 5: face button a (0..3), glyph b (0 default, 1 A, 2 B, 3 X, 4 Y,
 * 5 cross, 6 circle, 7 square, 8 triangle); optional platform symbol mapping.
 * Hosts send only one active controller. Background events maintain physical
 * history while suspended; actions remain suppressed. Older hosts need not call. */
int32_t pf_engine_gamepad(uint64_t handle, int32_t kind, int32_t a, int32_t b);
int32_t pf_engine_release(uint64_t handle);
int32_t pf_engine_plunger_delta(uint64_t handle, int32_t delta);
/* Optional additive ABI 1 touch extension: clamped absolute 0..32 charge,
 * ignored outside active valid spring input. Consumed on the source task.
 * Existing relative DOS mouse semantics and release timing are unchanged. */
int32_t pf_engine_plunger_target(uint64_t handle, int32_t target);
int32_t pf_engine_plunger_fire(uint64_t handle);
int32_t pf_engine_advance(uint64_t handle, int64_t ns, pf_pcm_sink sink, void *context);
/* RGBA8, top-down, engine-owned C storage. Valid until next frame retrieval or
 * destroy. Do not free/write. Retrieval copies the authoritative Go raster into
 * reusable C storage: never exports a retained Go pointer; no per-frame malloc.
 * Every out pointer must be non-null. */
/* Optional additive ABI 1 extension. full_table must be 0 (saved presentation)
 * or 1 (full 320x609 table presentation). Changes only frame composition;
 * never settings, simulation, cadence, audio, table or player state. Serialized
 * like all other calls. Older hosts need not call it; default is 0. */
int32_t pf_engine_set_presentation(uint64_t handle, int32_t full_table);
int32_t pf_engine_frame(uint64_t handle, uint8_t **pixels, int32_t *width, int32_t *height, int32_t *stride);
/* Optional: the host draws CRT profiles with its GPU shader (supported=1).
 * Until a host says so the CRT option is hidden and state flags report CRT
 * off; the saved profile is kept. Pixels from pf_engine_frame are never
 * filtered. */
int32_t pf_engine_set_crt_support(uint64_t handle, int32_t supported);
/* flags: bit 0 suspended, bit 1 quit, bit 2 mouse plunger active,
 * bit 3 controller connected (contextual hints rendered in host frame),
 * bit 4 CRT profile enabled, bits 5-6 its profile (host presentation only). */
int32_t pf_engine_state(uint64_t handle, uint64_t *tick, uint32_t *mode, uint32_t *table, uint32_t *flags);
#ifdef __cplusplus
}
#endif
#endif
