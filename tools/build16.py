"""Rebuild a DOS MZ program from dis16.py's output and compare with the original.

Usage: python3 build16.py OUTDIR/NAME ORIGINAL.EXE
Assembles NAME.asm with NASM, puts NAME.hdr.json's header and tail around
it, writes NAME.EXE beside it and reports whether it equals ORIGINAL.EXE.
"""
import json
import subprocess
import sys

base, orig = sys.argv[1], sys.argv[2]
subprocess.run(['nasm', '-Ox', '-f', 'bin', base + '.asm', '-o', base + '.img'], check=True)
h = json.load(open(base + '.hdr.json'))
exe = bytes.fromhex(h['header']) + open(base + '.img', 'rb').read() + bytes.fromhex(h['tail'])
open(base + '.EXE', 'wb').write(exe)
same = exe == open(orig, 'rb').read()
print('%s.EXE: %d bytes, identical to %s: %s' % (base, len(exe), orig, same))
sys.exit(0 if same else 1)
