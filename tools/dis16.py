"""Disassemble a 16-bit DOS MZ program into NASM source that rebuilds it byte for byte.

Usage: python3 dis16.py PROGRAM.EXE OUTDIR

Writes OUTDIR/NAME.asm (the load image) and OUTDIR/NAME.hdr.json (the MZ
header and relocations, which build16.py puts back). Code is found by
following control flow from the entry point and from hint entries; the
rest is emitted as data. An instruction NASM encodes differently from the
original is emitted as bytes with the instruction in a comment, so the
result always rebuilds identically; the report says how many.
Hints: hints/PROGRAM.EXE.hints beside tools/, one per line:
  entry SEG:OFF                 an extra code entry point
  name SEG:OFF label ; comment  a routine's or label's name
  var OFF name ; comment        a variable in the data segment (DS:OFF)
"""
import json
import re
import os
import struct
import subprocess
import sys
import tempfile

import capstone
from capstone import x86

CS_FLOW = {'jmp', 'ljmp', 'ret', 'retf', 'iret', 'hlt'}


def read_mz(path):
    d = open(path, 'rb').read()
    (sig, lastp, pages, nrel, hdr, minx, maxx, ss, sp, csum, ip, cs, relo,
     ov) = struct.unpack_from('<2s13H', d, 0)
    size = pages * 512 - ((512 - lastp) if lastp else 0)
    img = d[hdr * 16:size]
    rel = [struct.unpack_from('<HH', d, relo + 4 * i) for i in range(nrel)]
    header = d[:hdr * 16]
    return dict(data=d, img=img, rel=rel, cs=cs, ip=ip, header=header,
                tail=d[size:])


NAMES = {}   # linear -> (label, comment), from "name SEG:OFF label ; comment"
VARS = {}    # data offset -> (name, comment), from "var OFF name ; comment"


def disasm(path, outdir, hints=None):
    mz = read_mz(path)
    img = mz['img']
    relocs = set(s * 16 + o for o, s in mz['rel'])
    segs = {0}
    for o, s in mz['rel']:
        segs.add(struct.unpack_from('<H', img, s * 16 + o)[0])
    segs = sorted(x for x in segs if x * 16 < len(img))

    md = capstone.Cs(capstone.CS_ARCH_X86, capstone.CS_MODE_16)
    md.detail = True
    insns = {}          # linear -> (size, mnemonic, op_str, seg)
    labels = {}         # linear -> name
    work = [(mz['cs'], mz['ip'])]
    for line in (open(hints).read().splitlines() if hints else []):
        p = line.split()
        if len(p) == 2 and p[0] == 'entry':
            s, o = p[1].split(':')
            work.append((int(s, 16), int(o, 16)))
    for s, o in work:
        labels[s * 16 + o] = 'L_%04X_%04X' % (s, o)
    NAMES.clear()
    VARS.clear()
    for line in (open(hints).read().splitlines() if hints else []):
        body, _, comment = line.partition(';')
        p = body.split()
        if len(p) == 3 and p[0] == 'name':
            sg, of = p[1].split(':')
            NAMES[int(sg, 16) * 16 + int(of, 16)] = (p[2], comment.strip())
        elif len(p) == 3 and p[0] == 'var':
            VARS[int(p[1], 16)] = (p[2], comment.strip())

    owned = set()
    dsseg = ds_segment(md, img, mz)
    tables = []
    while work:
        seg, off = work.pop()
        hist = []
        while True:
            lin = seg * 16 + off
            if lin in insns or lin >= len(img) or lin in owned:
                break
            try:
                ins = next(md.disasm(img[lin:lin + 16], off, 1))
            except StopIteration:
                break
            span = range(lin, lin + ins.size)
            if any(a in owned for a in span):
                break
            insns[lin] = (ins.size, ins.mnemonic, ins.op_str, seg)
            owned.update(span)
            m = ins.mnemonic
            hist.append((m, ins.op_str))
            if m in ('call', 'jmp') and ins.op_str in ('bx', 'si', 'di', 'ax'):
                for t in jump_table(hist, ins.op_str, img, dsseg, seg):
                    work.append((seg, t))
                    labels[seg * 16 + t] = 'L_%04X_%04X' % (seg, t)
                tables.append(lin)
            if (ins.group(x86.X86_GRP_JUMP) or ins.group(x86.X86_GRP_CALL)
                    or m in ('loop', 'loope', 'loopne', 'jcxz')):
                op = ins.operands[0] if ins.operands else None
                if op is not None and op.type == x86.X86_OP_IMM:
                    if m in ('ljmp', 'lcall'):
                        pass
                    else:
                        t = op.imm & 0xFFFF
                        work.append((seg, t))
                        labels[seg * 16 + t] = 'L_%04X_%04X' % (seg, t)
                elif (m in ('ljmp', 'lcall') and len(ins.operands) == 2):
                    ts, to = ins.operands[0].imm, ins.operands[1].imm
                    work.append((ts, to))
                    labels[ts * 16 + to] = 'L_%04X_%04X' % (ts, to)
            if m in CS_FLOW or m.startswith('ret'):
                break
            off += ins.size
    for lin, (nm, _) in NAMES.items():
        labels[lin] = nm
    return mz, img, relocs, segs, insns, labels


def ds_segment(md, img, mz):
    """The segment the entry code loads into DS (mov ax, SEG; mov ds, ax)."""
    start = mz['cs'] * 16 + mz['ip']
    prev = None
    for ins in md.disasm(img[start:start + 64], mz['ip']):
        if ins.mnemonic == 'mov' and ins.op_str == 'ds, ax' and prev:
            return prev
        if ins.mnemonic == 'mov' and ins.op_str.startswith('ax, 0x'):
            prev = int(ins.op_str[4:], 16)
    return None


def jump_table(hist, reg, img, dsseg, seg):
    """Targets of a table jump: add REG, TABLE; mov REG, [REG] in the
    instructions before it; AND REG, MASK bounds the count."""
    base = None
    count = None
    for m, o in reversed(hist[-8:-1]):
        if m == 'add' and o.startswith(reg + ', 0x') and base is None:
            base = int(o.split(',')[1], 16)
        elif m == 'and' and o.startswith(reg + ', 0x') and count is None:
            count = int(o.split(',')[1], 16) + 1
        elif m == 'shl' and o.startswith(reg + ', 1') and count:
            count //= 2
    if base is None or dsseg is None:
        return []
    out = []
    a = dsseg * 16 + base
    for k in range(count or 64):
        if a + 2 * k + 2 > len(img):
            break
        v = struct.unpack_from('<H', img, a + 2 * k)[0]
        if v == 0 or v >= 0x10000 or seg * 16 + v >= dsseg * 16:
            break
        out.append(v)
    return out


def nasm_text(mnem, ops, seg, size, labels):
    """Capstone syntax to NASM; None if not expressible."""
    m = mnem
    if m in ('ljmp', 'lcall') and ',' not in ops:
        o = fix_ops('x', ops)[2:].replace('dword ', '')
        return '%s far %s' % (m[1:], o)
    if m in ('ljmp', 'lcall'):
        a, b = [x.strip() for x in ops.split(',')]
        return '%s far %s:%s' % (m[1:], a, b)
    if m.startswith('j') or m in ('call', 'loop', 'loope', 'loopne', 'jcxz'):
        try:
            t = int(ops, 16) & 0xFFFF
        except ValueError:
            return fix_ops(m, ops)
        lab = labels.get(seg * 16 + t)
        if lab is None:
            return None
        if m == 'call' or m == 'jmp':
            kind = 'short ' if (size == 2 and m == 'jmp') else ('near ' if m == 'jmp' else '')
            return '%s %s%s' % (m, kind, lab)
        if m.startswith('j') and m not in ('jcxz',) and size == 2:
            return '%s short %s' % (m, lab)
        return '%s %s' % (m, lab)
    return fix_ops(m, ops)


def fix_ops(m, ops):
    m = {'cwde': 'cbw', 'cdq': 'cwd'}.get(m, m)
    if VARS:
        ops = re.sub(r'\[0x([0-9a-f]+)\]', lambda x: '[%s]' % VARS[int(x.group(1), 16)][0]
                     if int(x.group(1), 16) in VARS else x.group(0), ops)
    o = ops.replace(' ptr ', ' ')
    for r in ('cs', 'ds', 'es', 'ss'):
        o = o.replace(r + ':[', '[' + r + ':')
    if m.startswith('rep') and ' ' in m:
        pass
    if m in ('rcl', 'rcr', 'rol', 'ror', 'shl', 'shr', 'sar', 'sal') and ',' not in o:
        o += ', 1'
    if m in ('movsb', 'movsw', 'stosb', 'stosw', 'lodsb', 'lodsw', 'scasb',
             'scasw', 'cmpsb', 'cmpsw', 'insb', 'insw', 'outsb', 'outsw'):
        return m
    if m.split()[0] in ('rep', 'repe', 'repne') and len(m.split()) == 2:
        return m
    return (m + ' ' + o).strip()


def emit(path, outdir):
    hints = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..',
                         'hints', os.path.basename(path) + '.hints')
    mz, img, relocs, segs, insns, labels = disasm(
        path, outdir, hints if os.path.exists(hints) else None)
    name = os.path.splitext(os.path.basename(path))[0]
    os.makedirs(outdir, exist_ok=True)
    bad = set()
    for attempt in range(400):
        lines, starts = build_lines(img, relocs, segs, insns, labels, bad)
        src = '\n'.join(lines) + '\n'
        out, errs, lst = assemble(src)
        if errs:
            bad |= {starts[e] for e in errs if e in starts}
            continue
        if out == img:
            break
        wrong = {starts[ln] for ln, (o, b) in lst.items()
                 if ln in starts and len(b) != insns[starts[ln]][0]}
        if not wrong:
            first = next(i for i in range(len(img) + 1)
                         if i >= len(out) or i >= len(img) or out[i] != img[i])
            for ln, (o, b) in sorted(lst.items(), key=lambda x: x[1][0]):
                if ln in starts and o <= first < o + len(b):
                    wrong = {starts[ln]}
            if not wrong:
                raise SystemExit('cannot place difference at %X' % first)
        bad |= wrong
    open(os.path.join(outdir, name + '.asm'), 'w').write(src)
    hdr = dict(header=mz['header'].hex(), tail=mz['tail'].hex(),
               size=len(img))
    json.dump(hdr, open(os.path.join(outdir, name + '.hdr.json'), 'w'))
    code = sum(v[0] for v in insns.values())
    print('%s: image %d bytes, %d instructions (%d bytes code, %.1f%%), '
          '%d as bytes, segments %s, identical %s' % (
              name, len(img), len(insns), code, 100.0 * code / len(img),
              len(bad), ' '.join('%04X' % s for s in segs), out == img))


REGS8 = ['al', 'cl', 'dl', 'bl', 'ah', 'ch', 'dh', 'bh']
REGS16 = ['ax', 'cx', 'dx', 'bx', 'sp', 'bp', 'si', 'di']
DOPS = {'add': 0x02, 'or': 0x0A, 'adc': 0x12, 'sbb': 0x1A, 'and': 0x22,
        'sub': 0x2A, 'xor': 0x32, 'cmp': 0x3A, 'mov': 0x8A}
PRELUDE = '\n'.join(
    ['; register-to-register forms with the direction bit set, as the',
     '; original assembler encoded them: "rr sub, ax, dx" is sub ax, dx']
    + ['%%define RN_%s %d' % (r, i) for i, r in enumerate(REGS8)]
    + ['%%define RN_%s %d' % (r, i) for i, r in enumerate(REGS16)]
    + ['%%define RW_%s 0' % r for r in REGS8]
    + ['%%define RW_%s 1' % r for r in REGS16]
    + ['%%define OP_%s 0x%02X' % (k, v) for k, v in DOPS.items()]
    + ['%macro rr 3', '    db OP_%1 + RW_%2, 0xC0 | (RN_%2 << 3) | RN_%3',
       '%endmacro'])


def reg_reg_d(m, ops, b):
    """rr form when the original used the direction-bit encoding."""
    if m == 'xchg' and len(b) == 2 and b[1] >= 0xC0:
        p = [x.strip() for x in ops.split(',')]
        return 'xchg %s, %s' % (p[1], p[0])
    if (b[:1] == b'\x81' and len(b) == 4 and b[1] >= 0xC0
            and m in DOPS and ops.count(',') == 1):
        p = [x.strip() for x in ops.split(',')]
        return '%s %s, strict word %s' % (m, p[0], p[1])
    if m not in DOPS or len(b) != 2 or b[0] != DOPS[m] + (b[0] & 1):
        return None
    p = [x.strip() for x in ops.split(',')]
    if len(p) == 2 and all(x in REGS8 + REGS16 for x in p) and b[1] >= 0xC0:
        return 'rr %s, %s, %s' % (m, p[0], p[1])
    return None


def reloc_text(t, img, i, sz, relocs, segs):
    """mov REG, SEG_xxxx when the relocated word is the immediate."""
    if t is None or not t.startswith('mov ') or i + sz - 2 not in relocs:
        return None
    v = struct.unpack_from('<H', img, i + sz - 2)[0]
    if not t.endswith('0x%x' % v):
        return None
    return t[:-len('0x%x' % v)] + 'SEG_%04X' % v


def build_lines(img, relocs, segs, insns, labels, bad):
    lines = ['; generated by dis16.py from the player\'s own copy', 'cpu 386',
             'bits 16', 'org 0', ''] + PRELUDE.splitlines() + [''] + [
                 '%-24s equ 0x%04X%s' % (n, o, ('  ; ' + c) if c else '')
                 for o, (n, c) in sorted(VARS.items())] + [''] + [
                 'SEG_%04X equ 0x%04X' % (v, v) for v in sorted(
                     {struct.unpack_from('<H', img, r)[0] for r in relocs})] + ['']
    segset = {s * 16: s for s in segs}
    starts = {}
    i = 0
    n = len(img)
    seg = 0
    while i < n:
        if i in segset:
            seg = segset[i]
            lines.append('')
            lines.append('; ---- segment %04X ----' % seg)
        if i in labels:
            if i in NAMES and NAMES[i][1]:
                lines.append('; ' + NAMES[i][1])
            lines.append('%s:' % labels[i])
        if i in insns and i not in bad:
            sz, m, ops, s = insns[i]
            t = (reg_reg_d(m, ops, img[i:i + sz])
                 or nasm_text(m, ops, s, sz, labels))
            if t is not None and not any((i + k) in relocs for k in range(sz)):
                lines.append('    %-40s; %04X:%04X' % (t, s, i - s * 16))
                starts[len(lines)] = i
                i += sz
                continue
            rt = reloc_text(t, img, i, sz, relocs, segs)
            if rt is not None:
                lines.append('    %-40s; %04X:%04X' % (rt, s, i - s * 16))
                starts[len(lines)] = i
                i += sz
                continue
            if t is not None:
                lines.append('    db %s ; %s  (relocated)' % (
                    ','.join('0x%02X' % b for b in img[i:i + sz]), t))
                i += sz
                continue
        if i in insns:
            sz, m, ops, s = insns[i]
            lines.append('    db %s ; %s %s' % (
                ','.join('0x%02X' % b for b in img[i:i + sz]), m, ops))
            i += sz
            continue
        j = i + 1
        while (j < n and j not in insns and j not in labels and j not in segset
               and j - i < 16):
            j += 1
        lines.append('    db %s' % ','.join('0x%02X' % b for b in img[i:j]))
        i = j
    return lines, starts


def assemble(src):
    with tempfile.TemporaryDirectory() as t:
        a = os.path.join(t, 'a.asm')
        b = os.path.join(t, 'a.bin')
        open(a, 'w').write(src)
        lfile = os.path.join(t, 'a.lst')
        r = subprocess.run(['nasm', '-Ox', '-f', 'bin', a, '-o', b, '-l', lfile],
                           capture_output=True, text=True)
        if r.returncode:
            errs = set()
            for l in r.stderr.splitlines():
                p = l.split(':')
                if len(p) > 2 and p[1].isdigit():
                    errs.add(int(p[1]))
            if not errs:
                raise SystemExit(r.stderr[:2000])
            return None, errs, None
        return open(b, 'rb').read(), None, listing(lfile)


def listing(path):
    """NASM listing: source line -> (offset, bytes)."""
    res = {}
    for l in open(path):
        p = l[:40].split()
        if len(p) >= 3 and p[0].isdigit():
            try:
                off = int(p[1], 16)
            except ValueError:
                continue
            hx = p[2].replace('[', '').replace(']', '').replace('(', '').replace(')', '')
            try:
                res[int(p[0])] = (off, bytes.fromhex(hx))
            except ValueError:
                pass
    return res


if __name__ == '__main__':
    emit(sys.argv[1], sys.argv[2])
