"""Carry name and var hints from one DOS program to another.

Usage: python3 xfer.py SOURCE.EXE TARGET.EXE [--dry-run]

Both programs are disassembled like dis16.py.  The instruction streams are
aligned with difflib after replacing addresses with "#"; only a name whose
instruction lies inside a matching block is carried.  A var is carried when
the instructions that use it align and point at the same target offset.
Lines that cannot be mapped with confidence are reported on stderr.

The carried lines are appended to hints/TARGET.EXE.hints, whose existing
lines are kept.  With --dry-run they are only printed.
"""
import difflib
import os
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import dis16  # noqa: E402

MIN_BLOCK = 3       # instructions needed around a mapped name
MAX_VAR_SHIFT = 0x400


def hints_for(path):
    h = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'hints',
                     os.path.basename(path) + '.hints')
    return h if os.path.exists(h) else None


def read_lines(path):
    if not path:
        return []
    with open(path) as f:
        return f.read().splitlines()


def parse_hints(lines):
    """Return (names, vars, kept lines); names are (addr, label, comment)."""
    names, variables = [], []
    for line in lines:
        body, _, comment = line.partition(';')
        p = body.split()
        if len(p) == 3 and p[0] == 'name':
            seg, off = p[1].split(':')
            names.append((int(seg, 16) * 16 + int(off, 16), p[2], comment.strip()))
        elif len(p) == 3 and p[0] == 'var':
            variables.append((int(p[1], 16), p[2], comment.strip()))
    return names, variables, lines


def stream(path):
    _, _, _, _, insns, _ = dis16.disasm(path, None, hints_for(path))
    return insns, [(a, normalise(v[1], v[2]))
                   for a, v in sorted(insns.items())]


def normalise(mnem, ops):
    return (mnem + ' ' + re.sub(r'0x[0-9a-f]+', '#', ops)).strip()


def align(left, right):
    """Map source instruction addresses to (target, remaining block length)."""
    sm = difflib.SequenceMatcher(None, [t for _, t in left],
                                 [t for _, t in right], autojunk=False)
    addr_map = {}
    for i, j, n in sm.get_matching_blocks():
        if n < MIN_BLOCK:
            continue
        for k in range(n):
            addr_map[left[i + k][0]] = (right[j + k][0], n - k)
    return addr_map


def refs(ops):
    """Absolute data-segment references in an instruction, ES/DS prefixes allowed."""
    return [int(x, 16) for x in
            re.findall(r'(?:[ed]s:)?\[0x([0-9a-f]+)\]', ops)]


def map_names(names, addr_map):
    carried, missed = [], []
    for addr, label, comment in names:
        found = addr_map.get(addr)
        if found is None:
            missed.append((addr, label, 'instruction is outside an aligned block'))
        elif found[1] < MIN_BLOCK:
            missed.append((addr, label, 'too little context after the address'))
        else:
            carried.append((found[0], label, comment))
    return carried, missed


def map_vars(variables, insns, target_insns, addr_map):
    carried, missed = [], []
    for off, name, comment in variables:
        pattern = re.compile(r'(?:[ed]s:)?\[0x%x\]' % off)
        votes = {}
        for addr, (size, mnem, ops, seg) in insns.items():
            if not pattern.search(ops):
                continue
            target = addr_map.get(addr)
            if target is None:
                continue
            found = refs(target_insns[target[0]][2])
            if len(found) != 1:
                continue
            cand = found[0]
            if abs(cand - off) <= MAX_VAR_SHIFT:
                votes[cand] = votes.get(cand, 0) + 1
        if not votes:
            missed.append((off, name, 'no aligned instruction uses it'))
            continue
        best, count = max(votes.items(), key=lambda x: x[1])
        if len(votes) > 1 and count <= sum(votes.values()) // 2:
            missed.append((off, name, 'uses point at %s' % ', '.join(
                '%04X' % v for v in sorted(votes))))
        else:
            carried.append((best, name, comment))
    return carried, missed


def plural(n, word):
    return word if n == 1 else word + 's'


def existing(lines):
    names, variables, _ = parse_hints(lines)
    return ({a: n for a, n, _ in names}, {n: a for a, n, _ in names},
            {o: n for o, n, _ in variables}, {n: o for o, n, _ in variables})


def main():
    if len(sys.argv) < 3:
        raise SystemExit('usage: xfer.py SOURCE.EXE TARGET.EXE [--dry-run]')
    dry = '--dry-run' in sys.argv[3:]
    source, target = sys.argv[1], sys.argv[2]
    src_lines = read_lines(hints_for(source))
    dst_path = hints_for(target) or os.path.join(
        os.path.dirname(os.path.abspath(__file__)), '..', 'hints',
        os.path.basename(target) + '.hints')
    dst_lines = read_lines(dst_path) if os.path.exists(dst_path) else []
    names, variables, _ = parse_hints(src_lines)

    insns, left = stream(source)
    target_insns, right = stream(target)
    addr_map = align(left, right)
    new_names, missed_names = map_names(names, addr_map)
    new_vars, missed_vars = map_vars(variables, insns, target_insns, addr_map)

    have_names, have_labels, have_vars, have_var_names = existing(dst_lines)
    out, skipped = list(dst_lines), []
    for addr, label, comment in new_names:
        if addr in have_names or label in have_labels:
            skipped.append(('name', addr, label, 'already present'))
            continue
        out.append('name 0000:%04X %s ; %s' % (addr, label, comment))
        have_names[addr] = label
        have_labels[label] = addr
    for off, name, comment in new_vars:
        if off in have_vars or name in have_var_names:
            skipped.append(('var', off, name, 'already present'))
            continue
        out.append('var %04X %s ; %s' % (off, name, comment))
        have_vars[off] = name
        have_var_names[name] = off

    for addr, name, why in missed_names:
        if name in have_labels:
            print('kept name 0000:%04X %s: target has it at 0000:%04X' % (
                addr, name, have_labels[name]), file=sys.stderr)
        else:
            print('unmapped name 0000:%04X %s: %s' % (addr, name, why),
                  file=sys.stderr)
    for addr, name, why in missed_vars:
        if name in have_var_names:
            print('kept var %04X %s: target has it at %04X' % (
                addr, name, have_var_names[name]), file=sys.stderr)
        else:
            print('unmapped var %04X %s: %s' % (addr, name, why),
                  file=sys.stderr)
    for kind, addr, name, why in skipped:
        print('skipped %s %04X %s: %s' % (kind, addr, name, why),
              file=sys.stderr)
    added_names = len(new_names) - sum(k == 'name' for k, _, _, _ in skipped)
    added_vars = len(new_vars) - sum(k == 'var' for k, _, _, _ in skipped)
    missing_names = sum(n not in have_labels for _, n, _ in missed_names)
    missing_vars = sum(n not in have_var_names for _, n, _ in missed_vars)
    print('%d %s and %d %s carried, %d %s and %d %s unmapped' % (
        added_names, plural(added_names, 'name'), added_vars,
        plural(added_vars, 'var'), missing_names,
        plural(missing_names, 'name'), missing_vars,
        plural(missing_vars, 'var')), file=sys.stderr)

    added = out[len(dst_lines):]
    if dry or not added:
        print('\n'.join(added))
        return
    with open(dst_path, 'w') as f:
        f.write('\n'.join(out) + '\n')
    print('wrote %s (%d lines)' % (dst_path, len(added)), file=sys.stderr)


if __name__ == '__main__':
    main()
