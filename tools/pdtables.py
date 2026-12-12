"""Print the per-table rule data of PD.EXE / PD2.EXE.

Usage: python3 tools/pdtables.py GAME.EXE [TABLE]

Each table has a setup routine (hints names table_setup_0..3) that stores
pointers to its lists into fixed DS words.  This tool runs over those stores
and walks the lists from the program's own data segment.  It reads only the
player's own copy of the game; its output stays local.
"""
import os
import re
import struct
import argparse
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import dis16  # noqa: E402
from capstone import Cs, CS_ARCH_X86, CS_MODE_16  # noqa: E402


def load(path):
    mz = dis16.read_mz(path)
    md = Cs(CS_ARCH_X86, CS_MODE_16)
    ds = dis16.ds_segment(md, mz['img'], mz)
    hints = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..',
                         'hints', os.path.basename(path) + '.hints')
    names, vars_ = {}, {}
    for line in open(hints):
        m = re.match(r'name 0000:([0-9A-F]+) (\w+)', line)
        if m:
            names[m.group(2)] = int(m.group(1), 16)
        m = re.match(r'var ([0-9A-F]+) (\w+)', line)
        if m:
            vars_[int(m.group(1), 16)] = m.group(2)
    return mz, md, ds, names, vars_


def setup_stores(mz, md, start):
    """(DS offset, word) for every 'mov word [X], imm' until the first ret."""
    out = []
    img = mz['img']
    for ins in md.disasm(img[start:start + 0x200], start):
        if ins.mnemonic == 'ret':
            break
        m = re.match(r'word ptr \[(0x[0-9a-f]+)\], (0x[0-9a-f]+|\d+)$',
                     ins.op_str)
        if ins.mnemonic == 'mov' and m:
            out.append((int(m.group(1), 16), int(m.group(2), 0)))
    return out


class Data:
    def __init__(self, mz, ds):
        self.b = mz['img'][ds * 16:]

    def w(self, o):
        return struct.unpack_from('<H', self.b, o)[0]

    def sw(self, o):
        return struct.unpack_from('<h', self.b, o)[0]

    def by(self, o):
        return self.b[o]



def bcd(b):
    """Packed BCD, lowest byte first, as a plain number string."""
    t = ''.join('%02X' % x for x in reversed(b)).lstrip('0')
    return t or '0'


def sound(w):
    """Effect (high byte) and music (low byte); FF means none."""
    fx, mu = w >> 8, w & 0xFF
    parts = []
    if fx != 0xFF:
        parts.append('fx %d' % fx)
    if mu != 0xFF:
        parts.append('music %d' % mu)
    return ', '.join(parts) or '-'


class Walker:
    """Collects the records reachable from a table's lists."""

    def __init__(self, d, names=None):
        self.d = d
        self.names = names or {}
        self.seen = {}
        self.queue = []
        self.routines = set()

    def ref(self, kind, addr):
        if not addr or addr >= 0xFFF0:
            return '-'
        label = '%s_%04X' % (kind, addr)
        if addr not in self.seen:
            self.seen[addr] = kind
            self.queue.append((kind, addr))
        return label

    def text(self, addr, limit=200):
        b = self.d.b[addr:addr + limit]
        out = []
        for x in b:
            if x == 0:
                break
            out.append('|' if x == 0xFF else (chr(x) if 32 <= x < 127 else '.'))
        return ''.join(out)

    # record printers -----------------------------------------------------
    def award(self, a):
        d = self.d
        return ['first %s' % ('%04X' % d.w(a) if d.w(a) else '-'),
                'sound %s' % sound(d.w(a + 2)),
                'score %s' % bcd(d.b[a + 4:a + 10]),
                'bonus %s' % bcd(d.b[a + 12:a + 18]),
                'trigger %s' % self.ref('T', d.w(a + 0x14))]

    def event(self, a):
        d = self.d
        t = d.by(a)
        out = ['type %02X' % t, 'light %s' % self.ref('L', d.w(a + 2)),
               'award %s' % self.ref('A', d.w(a + 4))]
        if t in (5, 6):
            out += ['hold %d x %d frames' % (d.w(a + 8), d.w(a + 6)),
                    'kick speed %d,%d' % (d.sw(a + 10), d.sw(a + 12)),
                    'kick from %d,%d' % (d.w(a + 14), d.w(a + 16))]
        return out

    def target(self, a):
        d = self.d
        out = ['type %02X' % d.by(a), 'light %s' % self.ref('L', d.w(a + 2)),
               'rect %d,%d-%d,%d' % tuple(d.w(a + 6 + 2 * i) for i in range(4))]
        if d.w(a + 4):
            out.append('next %s' % self.ref('G', d.w(a + 4)))
        return out

    def zone(self, a):
        d = self.d
        return ['type %02X' % d.by(a), 'light %s' % self.ref('L', d.w(a + 2)),
                'award %s' % self.ref('A', d.w(a + 4))]

    def trigger(self, a):
        d = self.d
        t = d.by(a)
        out = []
        if t == 0x2A:
            out.append('all of:')
            p = a + 2
        else:
            out.append({0x29: 'step (no advance):'}.get(t, 'step %02X:' % t))
            p = a + 10
        for _ in range(64):
            w = d.w(p)
            p += 2
            if w == 0xFFFF:
                out.append('  stop')
                break
            if t != 0x2A and w == 0xFFFE:
                out.append('  back to first')
                break
            if t != 0x2A and w == 0xFFFD:
                out.append('  step back')
                break
            if t != 0x2A and w == 0xFFFC:
                out.append('  go to step %d' % d.w(p))
                break
            if w & 0x4000:
                out.append('  trigger %s' % self.ref('T', w & 0xBFFF))
            elif w & 0x8000:
                out.append('  start %s' % self.ref('M', w & 0x7FFF))
            else:
                out.append('  finish %s' % self.ref('M', w))
        return out

    def mode(self, a):
        d = self.d
        f = d.by(a + 0x23)
        t = d.by(a)
        out = [{0x1E: 'needs start', 0x1F: 'always'}.get(t, 'type %02X' % t)
               + (', stays started' if d.by(a + 1) == 0xFE else ''),
               'on start: sound %s, light %s, message %s (prio %d)' % (
                   sound(d.w(a + 0x1C)), self.ref('L', d.w(a + 0x1E)),
                   self.ref('S', d.w(a + 0x20)), d.by(a + 3)),
               'on finish: sound %s, score %s, bonus %s, light %s, '
               'message %s (prio %d)' % (
                   sound(d.w(a + 4)), bcd(d.b[a + 6:a + 12]),
                   bcd(d.b[a + 14:a + 20]), self.ref('L', d.w(a + 0x18)),
                   self.ref('S', d.w(a + 0x1A)), d.by(a + 2))]
        r = d.w(a + 0x16)
        if r:
            self.routines.add(r)
            out.append('routine %s%s' % (self.names.get(r, '%04X' % r),
                                         ' (runs until done)' if f & 1 else ''))
        if d.w(a + 0x24) or f & 6:
            out.append('timer %d frames%s%s' % (
                d.w(a + 0x24), ', set on start' if f & 4 else '',
                ', set on finish' if f & 2 else ''))
        return out

    def message(self, a):
        d = self.d
        return ['style %d' % d.by(a + 3), 'speed %d' % d.by(a + 2),
                'text "%s"' % self.text(d.w(a + 4))]

    LIGHT_FLAGS = [(2, 'forced'), (4, 'always blink state'), (8, 'not counted'),
                   (0x10, 'blinks when lit'), (0x20, 'chase'), (0x40, 'blink')]

    def light(self, a):
        d = self.d
        f = d.by(a)
        lamp = d.w(a + 4)
        out = ['flags %02X%s, lamp %s' % (
            f, ''.join(' ' + n for b, n in self.LIGHT_FLAGS if f & b) and
            ' (' + ', '.join(n for b, n in self.LIGHT_FLAGS if f & b) + ')',
            '%04X' % lamp if lamp else '-')]
        if d.w(a + 6) and d.w(a + 6) < 0x8000:
            out.append('next %s' % self.ref('L', d.w(a + 6)))
        return out

    def show(self):
        printers = dict(A=self.award, E=self.event, G=self.target, Z=self.zone,
                        T=self.trigger, M=self.mode, S=self.message,
                        L=self.light)
        while self.queue:
            kind, a = self.queue.pop(0)
            lines = printers[kind](a)
            print('%s_%04X: %s' % (kind, a, lines[0]))
            for line in lines[1:]:
                print('    ' + line)


LISTS = [
    ('light_groups', 'light groups (all lit: award)'),
    ('lane_groups', 'lane groups (flippers rotate them)'),
    ('ladder_groups', 'ladders (next light blinks)'),
    ('drain_chains', 'draining chains'),
    ('random_lights', 'random lights'),
    ('lock_holes', 'lock holes'),
    ('modes_per_ball', 'modes reset every ball'),
    ('triggers_per_ball', 'triggers reset every ball'),
]

ROOTS = [
    ('event_list', 'events (cell event N is entry N)'),
    ('target_rects_lo', 'targets, floor layer'),
    ('target_rects_hi', 'targets, ramp layer'),
    ('bumper_rects_lo', 'bumpers, floor layer'),
    ('bumper_rects_hi', 'bumpers, ramp layer'),
    ('slingshot_rects_lo', 'slingshots, floor layer'),
    ('slingshot_rects_hi', 'slingshots, ramp layer'),
]


def show_table(d, ptrs, vars_, names):
    w = Walker(d, {v: k for k, v in names.items()})
    by_name = {vars_.get(o): v for o, v in ptrs}
    p = by_name.get('event_list')
    print('-- events (cell event N is entry N)')
    n = 1
    while p and d.w(p) != 0xFFFF:
        print('  %2d: %s' % (n, w.ref('E', d.w(p))))
        p += 2
        n += 1
    for name, title in ROOTS[1:]:
        p = by_name.get(name)
        print('-- ' + title)
        while p and d.w(p) != 0xFFFF:
            r = tuple(d.w(p + 2 * i) for i in range(4))
            rec = d.w(p + 8)
            if name.startswith('target'):
                g = rec
                print('  rect %d,%d-%d,%d: group award %s, first target %s' % (
                    r + (w.ref('A', g), w.ref('G', d.w(g)))))
            else:
                print('  rect %d,%d-%d,%d: %s' % (r + (w.ref('Z', rec),)))
            p += 10
    for name, title in LISTS:
        p = by_name.get(name)
        if not p:
            continue
        print('-- ' + title)
        for _ in range(64):
            v = d.w(p)
            if v >= 0x8000 or (v == 0 and name != 'lock_holes'):
                break
            if name == 'lock_holes':
                print('  event %s, light %s' % (w.ref('E', v), w.ref('L', d.w(p + 2))))
                p += 6
                continue
            if name == 'drain_chains':
                print('  every %d frames: group %s, trigger %s, sound %s' % (
                    d.w(v + 2), w.ref('A', d.w(v + 4)), w.ref('T', d.w(v + 6)),
                    sound(d.w(v + 8))))
            elif name in ('modes_per_ball',):
                print('  ' + w.ref('M', v))
            elif name in ('triggers_per_ball',):
                print('  ' + w.ref('T', v))
            elif name == 'random_lights':
                print('  ' + w.ref('L', d.w(v + 2)))
            else:
                print('  group %s, first light %s' % (w.ref('A', v), w.ref('L', d.w(v))))
            p += 2
    p = by_name.get('idle_messages')
    print('-- idle messages')
    while p and d.w(p) < 0x8000:
        print('  ' + w.ref('S', d.w(p)))
        p += 2
    print('-- other pointers')
    for o, v in ptrs:
        nm = vars_.get(o, '')
        if nm and nm not in [r[0] for r in ROOTS + LISTS] + ['idle_messages']:
            print('  %04X %-22s = %04X' % (o, nm, v))
        elif not nm:
            print('  %04X %-22s = %04X' % (o, '?', v))
    print('-- records')
    w.show()
    if w.routines:
        print('-- mode routines: ' + ' '.join(
            w.names.get(r, '%04X' % r) for r in sorted(w.routines)))
    return w.routines


def main():
    parser = argparse.ArgumentParser(description="Inspect a Dreams table script")
    parser.add_argument('path')
    parser.add_argument('table', type=int, nargs='?')
    parser.add_argument('--check-ports', help='comma-separated names from tools/listports.go')
    args = parser.parse_args()
    path, only = args.path, args.table
    mz, md, ds, names, vars_ = load(path)
    d = Data(mz, ds)
    for t in range(4):
        if only is not None and t != only:
            continue
        start = names['table_setup_%d' % t]
        print('== table %d (setup %04X)' % (t, start))
        targets = show_table(d, setup_stores(mz, md, start), vars_, names)
        if args.check_ports is not None:
            ports = set(args.check_ports.split(','))
            bound = {addr for name, addr in names.items() if name in ports}
            missing = targets - bound
            if missing:
                raise SystemExit('unbound mode callbacks: ' +
                                 ', '.join('%04X' % a for a in sorted(missing)))


if __name__ == '__main__':
    main()
