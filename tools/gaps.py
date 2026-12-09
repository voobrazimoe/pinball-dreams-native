"""List the parts of the code segment dis16.py does not reach, and suggest entry points.

Usage: python3 gaps.py PROGRAM.EXE [CODE_END_HEX]

A gap start is suggested as an entry when a word in the data segment or an
immediate in the reached code equals its offset and its bytes decode as
code. Suggestions are printed as hints lines ("entry 0000:XXXX"); check
each before putting it into hints/PROGRAM.EXE.hints.
"""
import os
import struct
import sys

import capstone

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import dis16  # noqa: E402


def main():
    path = sys.argv[1]
    mz, img, relocs, segs, insns, labels = dis16.disasm(path, None, hints_for(path))
    code_end = int(sys.argv[2], 16) if len(sys.argv) > 2 else segs[1] * 16
    owned = set()
    for k, v in insns.items():
        owned.update(range(k, k + v[0]))
    gaps, s = [], None
    for a in range(code_end + 1):
        if a < code_end and a not in owned:
            s = a if s is None else s
        elif s is not None:
            gaps.append((s, a))
            s = None
    print('; %d gaps, %d bytes of %d' % (len(gaps), sum(b - a for a, b in gaps), code_end))
    md = capstone.Cs(capstone.CS_ARCH_X86, capstone.CS_MODE_16)
    dsseg = dis16.ds_segment(md, img, mz)
    words = set()
    for o in range((dsseg or 0) * 16, len(img) - 1):
        words.add(struct.unpack_from('<H', img, o)[0])
    imms = set()
    for k, (sz, m, ops, sg) in insns.items():
        if m in ('mov', 'push') and ops.split(',')[-1].strip().startswith('0x'):
            imms.add(int(ops.split(',')[-1].strip(), 16))
    for a, b in gaps:
        why = [w for w, src in (('data', words), ('immediate', imms)) if a in src]
        after = img[a - 1] in (0xC3, 0xCB, 0xCF) or img[a - 3] == 0xE9
        if after:
            why.append('after ret/jmp')
        ok = plausible(md, img[a:b], a)
        print('%sentry 0000:%04X ; %d bytes, %s, %s' % (
            '' if why and ok else '; ', a, b - a, '+'.join(why) or 'no reference',
            'decodes' if ok else 'not code'))


def plausible(md, data, off):
    """Decodes into a few instructions, without zero runs or text."""
    if b'\0\0' in data[:8]:
        return False
    head = data[:8]
    if len(head) >= 6 and all(32 <= c < 127 for c in head[:6]):
        return False
    n = 0
    for ins in md.disasm(data[:48], off):
        n += 1
        if ins.mnemonic in ('ret', 'retf', 'iret', 'jmp') or n >= 6:
            return True
    return False


def hints_for(path):
    h = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'hints',
                     os.path.basename(path) + '.hints')
    return h if os.path.exists(h) else None


if __name__ == '__main__':
    main()
