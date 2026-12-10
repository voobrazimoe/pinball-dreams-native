#!/usr/bin/env python3
"""Writes the table setups of PD.EXE/PD2.EXE as `setup` lines.

table_setup_0..3 only store words into DS, set SI and call a few
routines. This lists those steps in order, as hints lines:

    setup T word ADDR VALUE
    setup T si ADDR
    setup T call NAME

Table 4 is the common start of table_setup.

usage: setuphints.py build/PD.asm hints/PD.EXE.hints
Prints the lines; the hints file only gives the routine names. The
values are addresses and numbers from the EXE, no game data.
"""
import re
import sys


def main(asm, hints):
    lines = open(asm).read().splitlines()
    equ = {}
    for l in lines:
        m = re.match(r'(\w+)\s+equ\s+0x([0-9A-Fa-f]+)', l)
        if m:
            equ[m.group(1)] = int(m.group(2), 16)
    names = {}
    for l in open(hints):
        q = l.split(';')[0].split()
        if len(q) == 3 and q[0] == 'name':
            names[int(q[1].split(':')[1], 16)] = q[2]

    def addr(s):
        s = s.strip()
        return int(s, 16) if s.startswith('0x') else equ[s]

    out = []
    # table 4: the common steps at the start of table_setup, before it
    # calls the setup of the selected table
    for t, label in [(0, 'table_setup_0'), (1, 'table_setup_1'), (2, 'table_setup_2'), (3, 'table_setup_3'), (4, 'table_setup')]:
        start = lines.index(label + ':')
        si = None
        for l in lines[start + 1:]:
            code = l.split(';')[0].strip()
            if not code:
                continue
            if code == 'ret' or code.startswith('cmp '):
                break
            m = re.match(r'mov word \[(si \+ |si\b)?([\w]*)\], (0x[0-9a-f]+|\d+)$', code)
            if m:
                v = int(m.group(3), 0)
                if m.group(1):
                    a = si + (int(m.group(2), 0) if m.group(2) else 0)
                else:
                    a = addr(m.group(2))
                out.append('setup %d word %04X %04X' % (t, a, v))
                continue
            m = re.match(r'lea si, \[(\w+)\]$', code)
            if m:
                si = addr(m.group(1))
                out.append('setup %d si %04X' % (t, si))
                continue
            m = re.match(r'call (?:L_0000_([0-9A-F]+)|(\w+))$', code)
            if m:
                n = names[int(m.group(1), 16)] if m.group(1) else m.group(2)
                out.append('setup %d call %s' % (t, n))
                continue
            sys.exit('%s: %s' % (label, code))
    print('\n'.join(out))


if __name__ == '__main__':
    main(*sys.argv[1:])
