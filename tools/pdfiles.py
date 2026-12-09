"""Print the structure of Pinball Dreams data files and render them to PNG.

Usage: python3 pdfiles.py [GAMEDIR] [--out DIR]

GAMEDIR is the unpacked DREAMS1 directory (default: game/DREAMS1).  The
DELUXE files are looked up in GAMEDIR/DELUXE and in its parent directory.
The structure of every table, sprite, score and option file is printed;
collision maps, the TABLE2M playfield sheet and the flipper masks are
written as PNG files under --out (default: build).
"""
import glob
import os
import struct
import sys
import zlib

TABLES = {'IGN': 0, 'STW': 1, 'BBX': 2, 'NTM': 3}
PALETTE = {0: (0x1EA8, 0x3D), 1: (0x20D6, 0x2E),
           2: (0x22AA, 0x33), 3: (0x249C, 0x3E)}
COLLISION_ROWS = 512
PLAYFIELD_WIDTH = 640
PLAYFIELD_HEIGHT = 512


def read_file(path):
    with open(path, 'rb') as f:
        return f.read()


def mz_image(path):
    """The load image of a DOS EXE, without the MZ header."""
    data = read_file(path)
    header = struct.unpack_from('<H', data, 8)[0] * 16
    return data[header:]


def game_palette(game_dir, ext):
    """The VGA palette the table setup routine selects for this table."""
    index = TABLES.get(ext, 0)
    off, count = PALETTE[index]
    path = os.path.join(game_dir, 'PD.EXE')
    if not os.path.exists(path):
        return [(i * 17, i * 17, i * 17) for i in range(256)]
    img = mz_image(path)
    raw = img[0x570 * 16 + off:0x570 * 16 + off + count * 3]
    colors = [tuple(min(255, v * 255 // 63) for v in raw[i:i + 3])
              for i in range(0, len(raw) - 2, 3)]
    return (colors + [(0, 0, 0)] * 256)[:256]


def write_png(path, width, height, rows):
    raw = b''.join(b'\0' + bytes(row) for row in rows)
    def chunk(tag, data):
        return (struct.pack('>I', len(data)) + tag + data
                + struct.pack('>I', zlib.crc32(tag + data) & 0xffffffff))
    with open(path, 'wb') as f:
        f.write(b'\x89PNG\r\n\x1a\n')
        f.write(chunk(b'IHDR', struct.pack('>IIBBBBB', width, height,
                                           8, 2, 0, 0, 0)))
        f.write(chunk(b'IDAT', zlib.compress(raw, 9)))
        f.write(chunk(b'IEND', b''))


def scale(rows, factor):
    out = []
    for row in rows:
        wide = b''.join(bytes(row[i:i + 3]) * factor
                        for i in range(0, len(row), 3))
        out.extend([wide] * factor)
    return out


def scan_run(data, pos):
    """Count one collision run; 0FFh is an empty run and consumes one byte."""
    start = pos
    if data[pos] == 0xff:
        return 0, pos + 1
    pos += 1
    while not data[pos - 1] & 0x80:
        pos += 1
    return pos - start, pos


def collision_rows(data):
    """Rebuild the 512 row records exactly as 0000:1A68 does."""
    pos, rows = 0, []
    for _ in range(COLLISION_ROWS):
        left, pos = scan_run(data, pos)
        pos += left
        ptr = pos
        pos += left
        right, pos = scan_run(data, pos)
        pos += 2 * right
        rows.append((ptr, left, right))
    return rows, pos


def read_collision(path):
    data = read_file(path)
    rows, end = collision_rows(data)
    return data, rows, end


def print_collision(path, data, rows, end):
    used = sum(1 for _, left, right in rows if left or right)
    values = {}
    for ptr, left, right in rows:
        for value in data[ptr:ptr + left] + data[ptr + left:ptr + left + right]:
            values[value & 0x7f] = values.get(value & 0x7f, 0) + 1
    print('  %d bytes, %d rows (%d non-empty), parsed to %04X' % (
        len(data), len(rows), used, end))
    print('  row 0..7: %s' % ', '.join(
        '%d+%d' % (left, right) for _, left, right in rows[:8]))
    print('  tile values: %s' % ', '.join(
        '%02X:%d' % (v, n) for v, n in sorted(values.items())[:12]))


def collision_pixels(data, rows, base=None):
    pixels = []
    for y in range(COLLISION_ROWS):
        row = bytearray(base[y]) if base else bytearray([0, 0, 0]) * 640
        ptr, left, right = rows[y]
        for i in range(left):
            value = data[ptr + i] & 0x7f
            if not value:
                continue
            row[2 * i * 3:2 * i * 3 + 6] = bytes((min(255, 40 + value * 3),
                                                  min(255, 255 - value * 2),
                                                  min(255, 80 + value))) * 2
        for i in range(right):
            value = data[ptr + left + i] & 0x7f
            if not value:
                continue
            x = 640 - 2 * right + 2 * i
            row[x * 3:x * 3 + 6] = bytes((min(255, 40 + value * 3),
                                          min(255, 255 - value * 2),
                                          min(255, 80 + value))) * 2
        pixels.append(row)
    return pixels


def render_collision(path, data, rows, outdir):
    pixels = collision_pixels(data, rows)
    out = os.path.join(outdir, os.path.basename(path) + '.collision.png')
    write_png(out, 640, 512, pixels)
    return out


def render_overlay(path, data, rows, table_rows, outdir):
    pixels = collision_pixels(data, rows, table_rows)
    out = os.path.join(outdir, os.path.basename(path) + '.overlay.png')
    write_png(out, 640, 512, [bytes(r) for r in pixels])
    return out


def table2m_pixels(path):
    data = read_file(path)
    if len(data) != PLAYFIELD_WIDTH * PLAYFIELD_HEIGHT // 2:
        raise ValueError('expected 320 bytes per row and 512 rows')
    ext = os.path.basename(path).split('.')[-1].upper()
    palette = game_palette(os.path.dirname(path), ext)
    rows = []
    for y in range(PLAYFIELD_HEIGHT):
        row = bytearray()
        for x in range(PLAYFIELD_WIDTH):
            byte = data[y * 320 + x // 2]
            color = (byte >> 4) if x % 2 == 0 else (byte & 0x0f)
            row.extend(palette[color])
        rows.append(row)
    return data, rows


def print_table2m(path, data):
    counts = [0] * 16
    for y in range(PLAYFIELD_HEIGHT):
        for x in range(PLAYFIELD_WIDTH):
            byte = data[y * 320 + x // 2]
            color = (byte >> 4) if x % 2 == 0 else (byte & 0x0f)
            counts[color] += 1
    print('  %d bytes = %dx%d pixels, 4 bits per pixel, 320 bytes per row' % (
        len(data), PLAYFIELD_WIDTH, PLAYFIELD_HEIGHT))
    print('  first bytes: %s' % ' '.join('%02X' % b for b in data[:16]))
    print('  color use: %s' % ', '.join(
        '%X:%d' % (i, n) for i, n in enumerate(counts) if n))


def flipper_records(path):
    data = read_file(path)
    offsets = struct.unpack_from('<10H', data, 0)
    records = []
    for i, off in enumerate(offsets):
        width = struct.unpack_from('<H', data, off)[0]
        height = data[off + 2]
        body = data[off + 3:off + 3 + width * height]
        end = offsets[i + 1] if i + 1 < len(offsets) else len(data)
        records.append((i, off, width, height, body,
                        end - off - 3 - width * height))
    return data, offsets, records


def print_flippers(path, data, offsets, records):
    print('  %d bytes, 10 sprite offsets: %s' % (
        len(data), ' '.join('%04X' % o for o in offsets)))
    for i, off, width, height, body, pad in records:
        print('  sprite %d: %04Xh, %dx%d, %d bytes + %d pad, values %s' % (
            i, off, width, height, len(body), pad,
            ' '.join('%02X' % v for v in sorted(set(body)))))


def render_flippers(path, records, outdir):
    gap = 4
    width = sum(r[2] for r in records) + gap * (len(records) + 1)
    height = max(r[3] for r in records) + gap * 2
    pixels = [bytearray([24, 24, 32]) * width for _ in range(height)]
    x = gap
    for _, _, w, h, body, _ in records:
        for y in range(h):
            for i in range(w):
                value = body[y * w + i]
                if value:
                    shade = 80 + value * 7
                    color = bytes((shade, shade, min(255, shade + 30)))
                    p = (x + i) * 3
                    pixels[gap + y][p:p + 3] = color
        x += w + gap
    out = os.path.join(outdir, os.path.basename(path) + '.png')
    write_png(out, width * 2, height * 2,
              scale([bytes(r) for r in pixels], 2))
    return out


def read_hiscores(path):
    data = read_file(path)
    records = []
    for i in range(0, len(data), 9):
        record = data[i:i + 9]
        name = record[:3].decode('latin1')
        flag = record[3]
        digits = ''.join('%02x' % b for b in record[4:9])
        records.append((name, flag, int(digits)))
    return data, records


def print_hiscores(path, data, records):
    print('  %d bytes = %d records x 9 bytes' % (len(data), len(records)))
    for i, (name, flag, score) in enumerate(records):
        print('  %2d: %-3s flag=%02X score=%010d' % (i, name, flag, score))


def read_options(path):
    data = read_file(path)
    keys = [struct.unpack_from('<H', data, 4 + 2 * i)[0] for i in range(4)]
    return data, keys


def print_options(path, data, keys):
    print('  %d bytes' % len(data))
    print('  bytes 0..3: %s' % ' '.join('%02X' % b for b in data[:4]))
    print('  key bindings: %s' % ', '.join(
        '%04X (index %02X, mask %02X)' % (k, k & 0xff, k >> 8)
        for k in keys))
    print('  video mode byte: %02X' % data[12])


def find_deluxe(game_dir, name):
    for path in (os.path.join(game_dir, name),
                 os.path.join(game_dir, 'DELUXE', name),
                 os.path.join(os.path.dirname(game_dir.rstrip('/')), 'DELUXE', name)):
        if os.path.exists(path):
            return path
    return None


def main():
    args = list(sys.argv[1:])
    outdir = 'build'
    if '--out' in args:
        at = args.index('--out')
        outdir = args[at + 1]
        del args[at:at + 2]
    game_dir = args[0] if args else os.path.join('game', 'DREAMS1')
    os.makedirs(outdir, exist_ok=True)
    rendered = []

    for pattern in ('TBLDETLO.*', 'TBLDETHI.*'):
        for path in sorted(glob.glob(os.path.join(game_dir, pattern))):
            print('\n%s' % path)
            data, rows, end = read_collision(path)
            print_collision(path, data, rows, end)
            rendered.append(render_collision(path, data, rows, outdir))

    for path in sorted(glob.glob(os.path.join(game_dir, 'TABLE2M.*'))):
        print('\n%s' % path)
        data, rows = table2m_pixels(path)
        print_table2m(path, data)
        out = os.path.join(outdir, os.path.basename(path) + '.png')
        write_png(out, PLAYFIELD_WIDTH, PLAYFIELD_HEIGHT,
                  [bytes(r) for r in rows])
        rendered.append(out)
        ext = os.path.basename(path).split('.')[-1].upper()
        low = os.path.join(game_dir, 'TBLDETLO.' + ext)
        if os.path.exists(low):
            low_data, low_rows, _ = read_collision(low)
            rendered.append(render_overlay(
                os.path.basename(path), low_data, low_rows, rows, outdir))

    path = os.path.join(game_dir, 'FLIPPERS.SPR')
    if os.path.exists(path):
        print('\n%s' % path)
        data, offsets, records = flipper_records(path)
        print_flippers(path, data, offsets, records)
        rendered.append(render_flippers(path, records, outdir))

    path = find_deluxe(game_dir, 'HISCORES.PD1')
    if path:
        print('\n%s' % path)
        data, records = read_hiscores(path)
        print_hiscores(path, data, records)
    else:
        print('\nHISCORES.PD1: not found')

    path = find_deluxe(game_dir, 'DDPCOPTN.BIN')
    if path:
        print('\n%s' % path)
        data, keys = read_options(path)
        print_options(path, data, keys)
    else:
        print('\nDDPCOPTN.BIN: not found')

    print('\n%d PNG files written to %s' % (len(rendered), outdir))


if __name__ == '__main__':
    main()
