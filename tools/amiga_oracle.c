/* Drives an existing Libretro PUAE core with local game disks.
 * The core runs the original game. This frontend only sends input and
 * records video/audio activity and read-only fields in emulated RAM.
 */
#include "libretro.h"
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdarg.h>

static struct retro_keyboard_callback keyboard;
static struct retro_frame_time_callback frame_time;
static unsigned char keys[RETROK_LAST];
static unsigned frame;
static unsigned audible;
static unsigned video_frames;
static const char *system_dir, *save_dir;

static void log_message(enum retro_log_level level, const char *fmt, ...) {
    if (level < RETRO_LOG_WARN) return;
    va_list args;
    va_start(args, fmt);
    vfprintf(stderr, fmt, args);
    va_end(args);
}

static bool env(unsigned cmd, void *data) {
    switch (cmd) {
    case RETRO_ENVIRONMENT_GET_CAN_DUPE:
        *(bool *)data = true;
        return true;
    case RETRO_ENVIRONMENT_GET_SYSTEM_DIRECTORY:
        *(const char **)data = system_dir;
        return true;
    case RETRO_ENVIRONMENT_GET_SAVE_DIRECTORY:
        *(const char **)data = save_dir;
        return true;
    case RETRO_ENVIRONMENT_GET_CORE_ASSETS_DIRECTORY:
        *(const char **)data = system_dir;
        return true;
    case RETRO_ENVIRONMENT_GET_LOG_INTERFACE:
        ((struct retro_log_callback *)data)->log = log_message;
        return true;
    case RETRO_ENVIRONMENT_SET_PIXEL_FORMAT:
        return *(enum retro_pixel_format *)data <= RETRO_PIXEL_FORMAT_RGB565;
    case RETRO_ENVIRONMENT_SET_KEYBOARD_CALLBACK:
        keyboard = *(struct retro_keyboard_callback *)data;
        return true;
    case RETRO_ENVIRONMENT_SET_FRAME_TIME_CALLBACK:
        frame_time = *(struct retro_frame_time_callback *)data;
        return true;
    case RETRO_ENVIRONMENT_GET_VARIABLE:
        {
            struct retro_variable *v = data;
            const struct retro_variable options[] = {
                {"puae_model", "A500"},
                {"puae_floppy_multidrive", "enabled"},
                {"puae_floppy_write_protection", "enabled"},
                {"puae_floppy_write_redirect", "enabled"},
                {"puae_floppy_speed", "100"},
                {"puae_floppy_sound", "disabled"},
            };
            v->value = NULL;
            for (size_t i = 0; i < sizeof options / sizeof options[0]; i++) {
                if (strcmp(v->key, options[i].key) == 0) {
                    v->value = options[i].value;
                    return true;
                }
            }
            return false;
        }
    case RETRO_ENVIRONMENT_GET_VARIABLE_UPDATE:
        *(bool *)data = false;
        return true;
    case RETRO_ENVIRONMENT_SET_VARIABLES:
    case RETRO_ENVIRONMENT_SET_INPUT_DESCRIPTORS:
    case RETRO_ENVIRONMENT_SET_CONTROLLER_INFO:
    case RETRO_ENVIRONMENT_SET_SYSTEM_AV_INFO:
    case RETRO_ENVIRONMENT_SET_GEOMETRY:
    case RETRO_ENVIRONMENT_SET_SUPPORT_NO_GAME:
    case RETRO_ENVIRONMENT_SET_DISK_CONTROL_INTERFACE:
    case RETRO_ENVIRONMENT_SET_DISK_CONTROL_EXT_INTERFACE:
        return true;
    case RETRO_ENVIRONMENT_GET_DISK_CONTROL_INTERFACE_VERSION:
        *(unsigned *)data = 1;
        return true;
    case RETRO_ENVIRONMENT_GET_CORE_OPTIONS_VERSION:
        *(unsigned *)data = 0;
        return true;
    case RETRO_ENVIRONMENT_GET_AUDIO_VIDEO_ENABLE:
        *(int *)data = 3;
        return true;
    case RETRO_ENVIRONMENT_GET_INPUT_BITMASKS:
        return true;
    case RETRO_ENVIRONMENT_SET_MESSAGE:
        fprintf(stderr, "%s\n", ((struct retro_message *)data)->msg);
        return true;
    default:
        return false;
    }
}

static void video(const void *data, unsigned width, unsigned height, size_t pitch) {
    (void)pitch;
    if (data && width && height) video_frames++;
}

static void audio(int16_t left, int16_t right) {
    if (left || right) audible++;
}
static size_t audio_batch(const int16_t *samples, size_t n) {
    for (size_t i=0;i<n;i++) audio(samples[2*i],samples[2*i+1]);
    return n;
}
static void input_poll(void) {}
static int16_t input_state(unsigned port,unsigned device,unsigned index,unsigned key) {
    (void)port; (void)index;
    if (device == RETRO_DEVICE_MOUSE) {
        if (key == RETRO_DEVICE_ID_MOUSE_LEFT) return keys[0];
        if (key == RETRO_DEVICE_ID_MOUSE_RIGHT) return keys[1];
    }
    return device == RETRO_DEVICE_KEYBOARD && key < RETROK_LAST ? keys[key] : 0;
}

static unsigned read_word(const unsigned char *ram, unsigned at) {
    return 256u * ram[at] + ram[at + 1];
}

static void trace(unsigned ball, unsigned state) {
    size_t length = retro_get_memory_size(RETRO_MEMORY_SYSTEM_RAM);
    const unsigned char *ram = retro_get_memory_data(RETRO_MEMORY_SYSTEM_RAM);
    if (!ram || length < 0x3008 || ball > length || state > length ||
        length - ball < 0x32 || length - state < 4) return;
    unsigned entry = 65536u * read_word(ram, 0x3004) + read_word(ram, 0x3006);
    unsigned mode = 65536u * read_word(ram, state) + read_word(ram, state + 2);
    printf("%u %x %u %u %d %d %u %u %u\n", frame, entry,
        read_word(ram, ball), read_word(ram, ball + 2),
        (int)(int16_t)read_word(ram, ball + 4), (int)(int16_t)read_word(ram, ball + 6),
        read_word(ram, ball + 0x2e), read_word(ram, ball + 0x30), mode);
}

struct key_event {
    unsigned frame, key, down;
};

struct snapshot {
    unsigned frame, address, size;
    const char *path;
};

struct collision_watch {
    unsigned first, address, size;
    unsigned char *previous;
};

static bool trace_collision(const struct collision_watch *watch) {
    if (!watch->size || frame < watch->first) return true;
    const unsigned char *ram = retro_get_memory_data(RETRO_MEMORY_SYSTEM_RAM);
    size_t capacity = retro_get_memory_size(RETRO_MEMORY_SYSTEM_RAM);
    if (!ram || watch->address > capacity || watch->size > capacity - watch->address) {
        fprintf(stderr, "Collision trace range is outside Amiga chip RAM\n");
        return false;
    }
    const unsigned char *data = ram + watch->address;
    if (frame == watch->first) {
        memcpy(watch->previous, data, watch->size);
        return true;
    }
    if (memcmp(watch->previous, data, watch->size) == 0) return true;
    for (unsigned i = 0; i < watch->size; i++) {
        if (watch->previous[i] != data[i]) {
            printf("collision %u %u %u %u\n", frame, i, watch->previous[i], data[i]);
        }
    }
    memcpy(watch->previous, data, watch->size);
    return true;
}

static void trace_contact(const struct collision_watch *watch, unsigned ball) {
    enum { plane_bytes = 40, floor_size = 532 * 3 * plane_bytes, ramp_size = 512 * 3 * plane_bytes };
    if (frame < watch->first || watch->size < floor_size || watch->address < 4) return;
    const unsigned char *ram = retro_get_memory_data(RETRO_MEMORY_SYSTEM_RAM);
    size_t capacity = retro_get_memory_size(RETRO_MEMORY_SYSTEM_RAM);
    if (!ram || ball > capacity || capacity - ball < 0x1c) return;
    // The slot preceding the floor holds the active layer address. The
    // ball record retains the most recent point probe and its three-bit kind.
    unsigned map = 65536u * read_word(ram, watch->address - 4) + read_word(ram, watch->address - 2);
    bool ramp = watch->size == floor_size + ramp_size && map == watch->address + floor_size;
    if (!ramp && map != watch->address) return;
    unsigned x = read_word(ram, ball + 0x14), y = read_word(ram, ball + 0x16);
    unsigned kind = read_word(ram, ball + 0x1a);
    if (x >= 320 || y >= (ramp ? 512u : 532u) || kind >= 8) return;
    const unsigned char *pixel = ram + map + y * 3 * plane_bytes + x / 8;
    unsigned bit = 7 - x % 8;
    unsigned end_kind = ((pixel[0] >> bit) & 1u) |
        (((pixel[plane_bytes] >> bit) & 1u) << 1) |
        (((pixel[2 * plane_bytes] >> bit) & 1u) << 2);
    printf("probe %u %u %u %u %u %u\n", frame, (unsigned)ramp, x, y, kind, end_kind);
}

static bool record_snapshot(const struct snapshot *snap) {
    const unsigned char *ram = retro_get_memory_data(RETRO_MEMORY_SYSTEM_RAM);
    size_t capacity = retro_get_memory_size(RETRO_MEMORY_SYSTEM_RAM);
    if (!ram || snap->address > capacity || snap->size > capacity - snap->address) {
        fprintf(stderr, "Snapshot range is outside Amiga chip RAM\n");
        return false;
    }
    FILE *file = fopen(snap->path, "wbx");
    if (!file) {
        perror(snap->path);
        return false;
    }
    bool written = fwrite(ram + snap->address, 1, snap->size, file) == snap->size;
    bool closed = fclose(file) == 0;
    if (!written || !closed) fprintf(stderr, "Could not write %s\n", snap->path);
    return written && closed;
}

int main(int argc, char **argv) {
    if (argc < 7) {
        fprintf(stderr, "amiga_oracle PLAYLIST SYSTEM SAVE FRAMES BALL_ADDR STATE_ADDR"
            " [FRAME:KEY:DOWN ...] [--snapshot FRAME:ADDR:SIZE PATH ...]"
            " [--collision-watch FIRST:ADDR:SIZE]\n");
        return 2;
    }
    unsigned frames = (unsigned)strtoul(argv[4], NULL, 10);
    unsigned ball = (unsigned)strtoul(argv[5], NULL, 16);
    unsigned state = (unsigned)strtoul(argv[6], NULL, 16);
    struct key_event events[32];
    struct snapshot snaps[3];
    struct collision_watch watch = {0};
    size_t event_count = 0, snap_count = 0;
    for (int i = 7; i < argc; i++) {
        if (strcmp(argv[i], "--collision-watch") == 0) {
            if (i + 1 >= argc || watch.size ||
                sscanf(argv[++i], "%u:%x:%u", &watch.first, &watch.address, &watch.size) != 3 ||
                watch.first >= frames || watch.size == 0) return 2;
            continue;
        }
        if (strcmp(argv[i], "--snapshot") == 0) {
            if (i + 2 >= argc || snap_count == sizeof snaps / sizeof snaps[0]) return 2;
            struct snapshot *snap = &snaps[snap_count++];
            if (sscanf(argv[++i], "%u:%x:%u", &snap->frame, &snap->address, &snap->size) != 3 ||
                snap->frame >= frames || snap->size == 0) return 2;
            snap->path = argv[++i];
            continue;
        }
        if (event_count == sizeof events / sizeof events[0]) return 2;
        struct key_event *e = &events[event_count++];
        if (sscanf(argv[i], "%u:%u:%u", &e->frame, &e->key, &e->down) != 3 ||
            e->frame >= frames || e->key >= RETROK_LAST || e->down > 1) return 2;
    }

    if (watch.size) {
        watch.previous = malloc(watch.size);
        if (!watch.previous) {
            perror("Collision trace buffer");
            return 1;
        }
    }
    system_dir = argv[2];
    save_dir = argv[3];
    retro_set_environment(env);
    retro_set_video_refresh(video);
    retro_set_audio_sample(audio);
    retro_set_audio_sample_batch(audio_batch);
    retro_set_input_poll(input_poll);
    retro_set_input_state(input_state);
    retro_init();
    struct retro_game_info info = {.path = argv[1]};
    if (!retro_load_game(&info)) {
        fprintf(stderr, "Could not boot the disk list\n");
        retro_deinit();
        free(watch.previous);
        return 1;
    }
    retro_set_controller_port_device(0, RETRO_DEVICE_MOUSE);
    retro_set_controller_port_device(1, RETRO_DEVICE_JOYPAD);
    int status = 0;
    for (frame = 0; frame < frames && status == 0; frame++) {
        for (size_t i = 0; i < event_count; i++) {
            const struct key_event *e = &events[i];
            if (frame != e->frame) continue;
            keys[e->key] = e->down;
            if (keyboard.callback && e->key > 1) keyboard.callback(e->down, e->key, 0, 0);
        }
        if (frame_time.callback) frame_time.callback(frame_time.reference);
        retro_run();
        trace(ball, state);
        if (!trace_collision(&watch)) {
            status = 1;
            break;
        }
        trace_contact(&watch, ball);
        for (size_t i = 0; i < snap_count; i++) {
            if (frame == snaps[i].frame && !record_snapshot(&snaps[i])) {
                status = 1;
                break;
            }
        }
    }
    printf("video %u audio %u\n", video_frames, audible);
    retro_unload_game();
    retro_deinit();
    free(watch.previous);
    return status;
}
