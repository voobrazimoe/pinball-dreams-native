"""Compare two instruction traces (tools/oracle.py --itrace and the
translated program's PD_ITRACE) and print the first place they part."""
import sys
import numpy as np

NAMES = ['ip', 'ax', 'bx', 'cx', 'dx', 'si', 'di', 'bp', 'sp', 'ds', 'es', 'fl']


def main():
    a = np.fromfile(sys.argv[1], dtype='<u2').reshape(-1, 12)
    # unicorn reports every repetition of a rep instruction; keep the first
    keep = np.ones(len(a), bool)
    keep[1:] = a[1:, 0] != a[:-1, 0]
    a = a[keep]
    b = np.fromfile(sys.argv[2], dtype='<u2').reshape(-1, 12)
    skip = [int(x, 16) for x in sys.argv[3:]]
    i = j = 0
    while i < len(a) and j < len(b):
        # resync on records the two runs produce differently
        if a[i, 0] in skip:
            i += 1
            continue
        if b[j, 0] in skip:
            j += 1
            continue
        n = min(len(a) - i, len(b) - j, 100000)
        d = np.nonzero((a[i:i + n] != b[j:j + n]).any(axis=1))[0]
        if not len(d):
            i += n
            j += n
            continue
        k = d[0]
        i += k
        j += k
        if a[i, 0] in skip or b[j, 0] in skip:
            continue
        print('differ at record %d / %d' % (i, j))
        for r in range(-6, 2):
            ra, rb = a[i + r], b[j + r]
            print('%5d  %s' % (r, ' '.join(
                '%s=%04X' % (NAMES[c], ra[c]) + ('' if ra[c] == rb[c] else
                                                 '/%04X' % rb[c])
                for c in range(12))))
        return
    print('no difference over %d / %d records' % (i, j))


main()
