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
PLAYFIELD_WIDTH = 320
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
    """The 256 VGA colours set_palette makes from this table's palette.

    The source at 0570:table_palette_offset holds 40h + palette_color_count
    colours (three 6-bit components), written from index 0; the rest of
    00h-7Fh is black; 80h-BFh and C0h-FFh repeat the first 40h colours.
    """
    index = TABLES.get(ext, 0)
    off, count = PALETTE[index]
    path = os.path.join(game_dir, 'PD.EXE')
    if not os.path.exists(path):
        return [(i, i, i) for i in range(256)]
    img = mz_image(path)
    base = 0x570 * 16 + off

    def colours(n):
        raw = img[base:base + n * 3]
        return [tuple(min(255, v * 255 // 63) for v in raw[i:i + 3])
                for i in range(0, n * 3, 3)]
    first = colours(0x40 + count)
    pal = first + [(0, 0, 0)] * (0x80 - len(first))
    return pal + colours(0x40) + colours(0x40)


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
    """The 512 row records, in the order build_collision_index walks them.

    Each row has two lists, for x 0-255 and for x 256 and up.  A list of
    n cells is three n-byte arrays: values (the last byte has bit 7 set;
    a single 0FFh is an empty list), second bytes, and the x keys that
    collision_lookup searches (x & 0FFh).  Returns per row
    [(x, value, second), ...] and the end position.
    """
    pos, rows = 0, []
    for _ in range(COLLISION_ROWS):
        cells = []
        for high in (0, 256):
            n, pos = scan_run(data, pos)
            vals = data[pos - n:pos]
            seconds = data[pos:pos + n]
            keys = data[pos + n:pos + 2 * n]
            pos += 2 * n
            cells += [(high + k, v & 0x7f, s2)
                      for k, v, s2 in zip(keys, vals, seconds)]
        rows.append(cells)
    return rows, pos


def read_collision(path):
    data = read_file(path)
    rows, end = collision_rows(data)
    return data, rows, end


def print_collision(path, data, rows, end):
    cells = [c for r in rows for c in r]
    print('  %d bytes, parsed to %04X (%s), %d rows with cells, %d cells' % (
        len(data), end, 'whole file' if end == len(data) else 'NOT the whole file',
        sum(1 for r in rows if r), len(cells)))
    if cells:
        print('  x %d..%d, value %02X..%02X, second byte %02X..%02X' % (
            min(c[0] for c in cells), max(c[0] for c in cells),
            min(c[1] for c in cells), max(c[1] for c in cells),
            min(c[2] for c in cells), max(c[2] for c in cells)))


def collision_pixels(rows, base=None):
    """Cells as points on the 320x512 playfield, coloured by value."""
    pixels = []
    for y in range(COLLISION_ROWS):
        if base:
            row = bytearray(v // 3 for v in base[y])
        else:
            row = bytearray(3 * PLAYFIELD_WIDTH)
        for x, value, _ in rows[y]:
            if x < PLAYFIELD_WIDTH:
                row[x * 3:x * 3 + 3] = bytes((255, min(255, value * 4), 40))
        pixels.append(bytes(row))
    return pixels


def render_collision(path, data, rows, outdir):
    out = os.path.join(outdir, os.path.basename(path) + '.collision.png')
    write_png(out, PLAYFIELD_WIDTH, COLLISION_ROWS, collision_pixels(rows))
    return out


def render_overlay(path, data, rows, table_rows, outdir):
    out = os.path.join(outdir, os.path.basename(path) + '.overlay.png')
    write_png(out, PLAYFIELD_WIDTH, COLLISION_ROWS,
              collision_pixels(rows, table_rows))
    return out


def table2m_pixels(path):
    """TABLE2M is 320x512 pixels, one palette index per byte, row by row."""
    data = read_file(path)
    if len(data) != PLAYFIELD_WIDTH * PLAYFIELD_HEIGHT:
        raise ValueError('expected 320x512 bytes')
    ext = os.path.basename(path).split('.')[-1].upper()
    palette = game_palette(os.path.dirname(path), ext)
    rows = []
    for y in range(PLAYFIELD_HEIGHT):
        row = bytearray()
        for b in data[y * PLAYFIELD_WIDTH:(y + 1) * PLAYFIELD_WIDTH]:
            row.extend(palette[b])
        rows.append(row)
    return data, rows


def print_table2m(path, data):
    used = sorted(set(data))
    print('  %d bytes = %dx%d pixels, one palette index per byte' % (
        len(data), PLAYFIELD_WIDTH, PLAYFIELD_HEIGHT))
    print('  first bytes: %s' % ' '.join('%02X' % b for b in data[:16]))
    print('  %d colours used, %02X..%02X' % (len(used), used[0], used[-1]))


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
