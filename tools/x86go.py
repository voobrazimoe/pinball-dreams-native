"""Translate the code of a 16-bit DOS program into Go, instruction by
instruction, for the internal/x86 machine.

Usage: python3 tools/x86go.py GAME.EXE PACKAGE OUTDIR [--hook ADDR,...]
       python3 tools/x86go.py --bindings PACKAGE OUTDIR NAME,...

The output is built from the player's own copy and holds the program's
logic in another language: it stays in build/ and is never committed or
released. It is the scaffold the hand-written port replaces routine by
routine, and a fast reference for tests.

Each routine (every call target, every name in the hints file, every
target of a call table) becomes one Go method holding all the code
reachable from it by jumps. Registers, flags, the stack and memory are
those of the x86 machine, so the translation behaves like the original
down to the flags; a ret that does not come back to its call site is
handled by x86.CPU.Resume.
"""
import os
import struct
import sys

# Native bindings use only the standard library.
if __name__ != '__main__' or sys.argv[1:2] != ['--bindings']:
    import capstone
    from capstone import x86
    import dis16

LOAD = 0x110   # segment the image is loaded at (PSP 0100h + 10h)

R16 = {'ax': 'c.AX', 'bx': 'c.BX', 'cx': 'c.CX', 'dx': 'c.DX', 'si': 'c.SI',
       'di': 'c.DI', 'bp': 'c.BP', 'sp': 'c.SP', 'cs': 'c.CS', 'ds': 'c.DS',
       'es': 'c.ES', 'ss': 'c.SS'}
R8 = {'al': 'AL', 'ah': 'AH', 'bl': 'BL', 'bh': 'BH', 'cl': 'CL', 'ch': 'CH',
      'dl': 'DL', 'dh': 'DH'}
COND = {'je': 'c.ZF', 'jne': '!c.ZF', 'jb': 'c.CF', 'jae': '!c.CF',
        'ja': '!c.CF && !c.ZF', 'jbe': 'c.CF || c.ZF', 'js': 'c.SF',
        'jns': '!c.SF', 'jl': 'c.SF != c.OF', 'jge': 'c.SF == c.OF',
        'jle': 'c.ZF || c.SF != c.OF', 'jg': '!c.ZF && c.SF == c.OF',
        'jo': 'c.OF', 'jno': '!c.OF', 'jp': 'c.PF', 'jnp': '!c.PF',
        'jcxz': 'c.CX == 0'}


class Unsupported(Exception):
    pass


class Gen:
    def __init__(self, exe, hooks):
        name = os.path.basename(exe).upper()
        hints = os.path.join(os.path.dirname(os.path.abspath(__file__)),
                             '..', 'hints', name + '.hints')
        (self.mz, self.img, self.relocs, self.segs, self.insns,
         self.labels) = dis16.disasm(exe, '/tmp', hints)
        self.md = capstone.Cs(capstone.CS_ARCH_X86, capstone.CS_MODE_16)
        self.md.detail = True
        self.dsseg = dis16.ds_segment(self.md, self.img, self.mz)
        self.dec = {}
        for lin, (size, *_rest) in self.insns.items():
            self.dec[lin] = next(self.md.disasm(
                self.img[lin:lin + size], lin, 1))
        self.order = sorted(self.insns)
        self.tables = {}
        self.entries = set()
        self.skipped = set()
        self.hints = hints
        self.trace = '--trace' in sys.argv
        self.find_entries(hints)
        self.hooks = set(self.resolve(h) for h in hooks)

    def resolve(self, h):
        """A hook address: hex, or a routine name with an optional +hex."""
        name, _, plus = h.partition('+')
        for a, n in self.labels.items():
            if n == name:
                return a + int(plus or '0', 16)
        return int(h, 16)

    # analysis --------------------------------------------------------
    def hist(self, lin):
        i = self.order.index(lin)
        return [(self.dec[a].mnemonic, self.dec[a].op_str)
                for a in self.order[max(0, i - 8):i + 1]]

    def find_entries(self, hints):
        self.entries.add(self.mz['ip'])
        for lin in self.order:
            ins = self.dec[lin]
            m = ins.mnemonic
            if m in ('call', 'jmp') and ins.op_str in ('bx', 'si', 'di', 'ax'):
                t = dis16.jump_table(self.hist(lin), ins.op_str, self.img,
                                     self.dsseg, 0)
                self.tables[lin] = t
                if m == 'call':
                    self.entries.update(t)
            elif m == 'call' and ins.operands[0].type == x86.X86_OP_IMM:
                self.entries.add(ins.operands[0].imm & 0xFFFF)
        for line in open(hints):
            p = line.split(';')[0].split()
            if len(p) == 3 and p[0] == 'name':
                s, o = p[1].split(':')
                if int(s, 16) == 0 and int(o, 16) in self.insns:
                    self.entries.add(int(o, 16))
            if len(p) == 2 and p[0] == 'entry':
                s, o = p[1].split(':')
                self.entries.add(int(o, 16))

    def succ(self, lin):
        """(fallthrough or None, jump targets)."""
        ins = self.dec[lin]
        m = ins.mnemonic
        nxt = lin + ins.size
        if m == 'jmp':
            if ins.operands[0].type == x86.X86_OP_IMM:
                return None, [ins.operands[0].imm & 0xFFFF]
            return None, list(self.tables.get(lin, []))
        if m in COND or m.startswith('loop'):
            return nxt, [ins.operands[0].imm & 0xFFFF]
        if m.startswith('ret') or m == 'iret':
            return None, []
        return nxt, []

    def body(self, entry):
        seen, work = set(), [entry]
        targets = set()
        while work:
            a = work.pop()
            while a not in seen:
                if a not in self.insns:
                    raise Unsupported('no instruction at %04X (from %04X)'
                                      % (a, entry))
                seen.add(a)
                ft, js = self.succ(a)
                for t in js:
                    targets.add(t)
                    work.append(t)
                if ft is None:
                    break
                a = ft
        return sorted(seen), targets

    # operands --------------------------------------------------------
    def mem(self, ins, op):
        m = op.mem
        parts = []
        base = ins.reg_name(m.base) if m.base else None
        index = ins.reg_name(m.index) if m.index else None
        for r in (base, index):
            if r:
                parts.append(R16[r])
        disp = m.disp & 0xFFFF
        if disp or not parts:
            parts.append('0x%04X' % disp)
        ea = ' + '.join(parts)
        if m.segment:
            seg = R16[ins.reg_name(m.segment)]
        elif base == 'bp' or (index == 'bp'):
            seg = 'c.SS'
        else:
            seg = 'c.DS'
        return seg, ea

    def reloc_in(self, ins):
        return any(a in self.relocs for a in range(ins.address,
                                                     ins.address + ins.size))

    def get(self, ins, op):
        if op.type == x86.X86_OP_REG:
            r = ins.reg_name(op.reg)
            if r in R16:
                return R16[r]
            return 'c.%s()' % R8[r]
        if op.type == x86.X86_OP_IMM:
            v = op.imm & (0xFF if op.size == 1 else 0xFFFF)
            if self.reloc_in(ins) and op.size == 2:
                v = (v + LOAD) & 0xFFFF
            return '0x%X' % v
        seg, ea = self.mem(ins, op)
        return 'c.R%s(%s, %s)' % ('B' if op.size == 1 else 'W', seg, ea)

    def set(self, ins, op, val):
        if op.type == x86.X86_OP_REG:
            r = ins.reg_name(op.reg)
            if r in R16:
                return '%s = %s' % (R16[r], val)
            return 'c.Set%s(%s)' % (R8[r], val)
        seg, ea = self.mem(ins, op)
        return 'c.W%s(%s, %s, %s)' % ('B' if op.size == 1 else 'W', seg, ea,
                                       val)

    @staticmethod
    def w(op):
        return '8' if op.size == 1 else '16'

    def cast(self, op, ins, other):
        """An immediate source sized to the destination."""
        v = self.get(ins, other)
        if other.type == x86.X86_OP_IMM:
            mask = 0xFF if op.size == 1 else 0xFFFF
            v = '0x%X' % (int(v, 16) & mask)
        return v

    # instructions ----------------------------------------------------
    def emit(self, lin, out):
        ins = self.dec[lin]
        m = ins.mnemonic
        ops = ins.operands
        nxt = (lin + ins.size) & 0xFFFF
        o = out.append
        if lin in self.hooks:
            o('c.Hook(0x%04X)' % lin)
        if self.trace:
            o('if c.Trace != nil {\nc.Trace(0x%04X)\n}' % lin)
        if m == 'mov':
            src = self.cast(ops[0], ins, ops[1])
            if src != self.get(ins, ops[0]) or ops[0].type != x86.X86_OP_REG:
                o(self.set(ins, ops[0], src))
        elif m in ('add', 'adc', 'sub', 'sbb', 'cmp'):
            fn = 'Add' if m in ('add', 'adc') else 'Sub'
            cy = 'c.CF' if m in ('adc', 'sbb') else 'false'
            a, b = self.get(ins, ops[0]), self.cast(ops[0], ins, ops[1])
            if ops[1].type == x86.X86_OP_IMM and ops[0].size == 2:
                b = '0x%X' % ((ops[1].imm) & 0xFFFF)
            if ops[1].type == x86.X86_OP_IMM and self.reloc_in(ins) and ops[0].size == 2:
                b = self.get(ins, ops[1])
            e = 'c.%s%s(%s, %s, %s)' % (fn, self.w(ops[0]), a, b, cy)
            o(e if m == 'cmp' else self.set(ins, ops[0], e))
        elif m in ('and', 'or', 'xor', 'test'):
            op = {'and': '&', 'test': '&', 'or': '|', 'xor': '^'}[m]
            a, b = self.get(ins, ops[0]), self.cast(ops[0], ins, ops[1])
            e = 'c.Logic%s(%s %s %s)' % (self.w(ops[0]), a, op, b)
            o(e if m == 'test' else self.set(ins, ops[0], e))
        elif m in ('inc', 'dec', 'neg'):
            e = 'c.%s%s(%s)' % (m.capitalize(), self.w(ops[0]),
                                self.get(ins, ops[0]))
            o(self.set(ins, ops[0], e))
        elif m == 'not':
            o(self.set(ins, ops[0], '^%s' % self.get(ins, ops[0])))
        elif m in ('shl', 'shr', 'sar', 'rol', 'ror', 'rcl', 'rcr', 'sal'):
            n = self.get(ins, ops[1]) if len(ops) > 1 else '1'
            e = 'c.%s%s(%s, %s)' % ({'sal': 'Shl'}.get(m, m.capitalize()),
                                    self.w(ops[0]), self.get(ins, ops[0]), n)
            o(self.set(ins, ops[0], e))
        elif m in ('push', 'pop'):
            if m == 'push':
                o('c.Push(%s)' % self.get(ins, ops[0]))
            else:
                o(self.set(ins, ops[0], 'c.Pop()'))
        elif m == 'pushf':
            o('c.Push(c.Flags())')
        elif m == 'popf':
            o('c.SetFlags(c.Pop())')
        elif m == 'pushaw':
            o('c.Pusha()')
        elif m == 'popaw':
            o('c.Popa()')
        elif m == 'lea':
            ea = self.mem(ins, ops[1])[1]
            if ea != self.get(ins, ops[0]):
                o(self.set(ins, ops[0], ea))
        elif m == 'les':
            seg, ea = self.mem(ins, ops[1])
            o('{ s, a := %s, uint16(%s); %s; c.ES = c.RW(s, a+2) }' % (
                seg, ea, self.set(ins, ops[0], 'c.RW(s, a)')))
        elif m == 'xchg':
            a, b = self.get(ins, ops[0]), self.get(ins, ops[1])
            o('{ t := %s; %s; %s }' % (a, self.set(ins, ops[0], b),
                                       self.set(ins, ops[1], 't')))
        elif m == 'xlatb':
            o('c.SetAL(c.RB(c.DS, c.BX+uint16(c.AL())))')
        elif m in ('cwde', 'cbw'):
            o('c.AX = uint16(int16(int8(c.AL())))')
        elif m in ('cdq', 'cwd'):  # 99h without 66h is cwd in 16-bit code
            o('c.DX = uint16(int16(c.AX) >> 15)')
        elif m == 'lahf':
            o('c.SetAH(uint8(c.Flags()))')
        elif m == 'sahf':
            o('c.SetFlags(c.Flags()&0xFF00 | uint16(c.AH()))')
        elif m in ('clc', 'stc', 'cmc', 'cld', 'std', 'cli', 'sti'):
            o({'clc': 'c.CF = false', 'stc': 'c.CF = true',
               'cmc': 'c.CF = !c.CF', 'cld': 'c.DF = false',
               'std': 'c.DF = true', 'cli': 'c.IF = false',
               'sti': 'c.IF = true'}[m])
        elif m == 'nop':
            pass
        elif m in ('daa', 'das'):
            o('c.%s()' % m.capitalize())
        elif m in ('mul', 'div', 'imul'):
            if m == 'imul' and len(ops) == 3 and ops[0].size == 2:
                o('{ r := int32(int16(%s)) * int32(int16(%s)); %s; '
                  'c.CF = r != int32(int16(r)); c.OF = c.CF }' % (
                      self.get(ins, ops[1]), self.get(ins, ops[2]),
                      self.set(ins, ops[0], 'uint16(r)')))
                return
            if len(ops) != 1:
                raise Unsupported('%s %s' % (m, ins.op_str))
            o('c.%s%s(%s)' % (m.capitalize(), self.w(ops[0]),
                              self.get(ins, ops[0])))
        elif m in ('lodsb', 'lodsw') and 'cs:' in ins.op_str:
            if m == 'lodsb':
                o('c.SetAL(c.RB(c.CS, c.SI)); c.SI += c.Step(1)')
            else:
                o('c.AX = c.RW(c.CS, c.SI); c.SI += c.Step(2)')
        elif m in ('movsb', 'movsw', 'stosb', 'stosw', 'lodsb', 'lodsw',
                   'scasb', 'scasw', 'outsb', 'insb'):
            if ':' in ins.op_str and 'es:[di]' not in ins.op_str.replace(
                    'ptr ', '').split(',')[0] and m not in ('stosb', 'stosw',
                                                           'scasb', 'scasw'):
                if 'ds:' not in ins.op_str:
                    raise Unsupported('%s %s' % (m, ins.op_str))
            o('c.%s()' % m.capitalize())
        elif m.startswith('rep'):
            pre, op = m.split()
            body = 'c.%s(); c.CX--' % op.capitalize()
            if pre == 'repe' and op.startswith(('scas', 'cmps')):
                body += '; if !c.ZF { break }'
            elif pre == 'repne':
                body += '; if c.ZF { break }'
            o('for c.CX != 0 { %s }' % body)
        elif m == 'in':
            port = self.get(ins, ops[1])
            if ops[0].size != 1:
                raise Unsupported('in word')
            o('c.SetAL(c.In(%s))' % port)
        elif m == 'out':
            port = self.get(ins, ops[0])
            if ops[1].size == 1:
                o('c.Out(%s, c.AL())' % port)
            else:
                o('c.Out(%s, c.AL()); c.Out(%s+1, c.AH())' % (port, port))
        elif m == 'int':
            o('c.Int(0x%02X)' % (ops[0].imm & 0xFF))
        elif m == 'call':
            if ops[0].type == x86.X86_OP_IMM:
                t = ops[0].imm & 0xFFFF
                o('c.Push(0x%04X); p.f%04X()' % (nxt, t))
            else:
                o('c.Push(0x%04X); c.Call(%s)' % (nxt, self.get(ins, ops[0])))
            o('if c.Ret != 0x%04X && c.Resume(0x%04X) {\nreturn\n}'
              % (nxt, nxt))
        elif m == 'jmp':
            if ops[0].type == x86.X86_OP_IMM:
                o('goto l%04X' % (ops[0].imm & 0xFFFF))
            else:
                ts = self.tables.get(lin)
                if not ts:
                    raise Unsupported('jmp %s at %04X' % (ins.op_str, lin))
                r = self.get(ins, ops[0])
                cases = ''.join('case 0x%04X:\ngoto l%04X\n' % (t, t)
                                for t in sorted(set(ts)))
                o('switch %s {\n%s}\npanic("x86: jump table at %04X")'
                  % (r, cases, lin))
        elif m in COND:
            o('if %s {\ngoto l%04X\n}' % (COND[m], ops[0].imm & 0xFFFF))
        elif m in ('loop', 'loope', 'loopne'):
            cond = 'c.CX != 0'
            if m == 'loope':
                cond += ' && c.ZF'
            if m == 'loopne':
                cond += ' && !c.ZF'
            o('c.CX--\nif %s {\ngoto l%04X\n}' % (cond, ops[0].imm & 0xFFFF))
        elif m == 'ret':
            n = ops[0].imm if ops else 0
            o('c.Ret = c.Pop()%s\nreturn' % ('; c.SP += %d' % n if n else ''))
        elif m == 'retf':
            o('c.Ret = c.Pop(); c.Pop()\nreturn')
        elif m == 'iret':
            o('c.Ret = c.Pop(); c.Pop(); c.SetFlags(c.Pop())\nreturn')
        else:
            raise Unsupported('%s %s at %04X' % (m, ins.op_str, lin))

    def routine(self, entry):
        addrs, targets = self.body(entry)
        name = self.labels.get(entry, '')
        out = []
        if name and not name.startswith('L_'):
            # a named routine can be replaced by a hand-written port
            out = ['func (p *Prog) f%04X() {' % entry,
                   'if f := p.C.Ports[0x%04X]; f != nil {' % entry,
                   'f()', 'return', '}', 'p.o%04X()' % entry, '}',
                   '// %s' % name]
        out += ['func (p *Prog) %s%04X() {' % ('o' if out else 'f', entry),
                'c := p.C']
        if entry != addrs[0]:
            out.append('goto l%04X' % entry)
            targets.add(entry)
        prev_ft = None
        for a in addrs:
            if prev_ft is not None and prev_ft != a:
                out.append('goto l%04X' % prev_ft)
                targets.add(prev_ft)
            if a in targets:
                out.append('l%04X:' % a)
            name = self.labels.get(a)
            if name and not name.startswith('L_'):
                out.append('// %s' % name)
            self.emit(a, out)
            prev_ft, _ = self.succ(a)
        if prev_ft is not None:
            out.append('goto l%04X' % prev_ft)
            targets.add(prev_ft)
        # labels never jumped to are errors in Go
        text = []
        for line in out:
            if line.endswith(':') and line.startswith('l') and \
                    int(line[1:5], 16) not in targets:
                continue
            text.append(line)
        text.append('}')
        return '\n'.join(text)

    def generate(self, pkg):
        parts = ['// Code generated by tools/x86go.py from the player\'s own '
                 'copy. DO NOT COMMIT.\n',
                 'package %s\n' % pkg,
                 'import "pinballdreams/internal/x86"\n',
                 'type Prog struct{ C *x86.CPU }\n',
                 'const DataSegment = 0x%04X\n' % (self.dsseg + LOAD),
                 'const Load = 0x%04X\n' % LOAD]
        reg = ['// New returns the program bound to c and registers its '
               'routines.', 'func New(c *x86.CPU) *Prog {',
               'p := &Prog{C: c}', 'c.Funcs = map[uint16]func(){']
        for e in sorted(self.entries):
            reg.append('0x%04X: p.f%04X,' % (e, e))
        reg += ['}', 'c.Orig = map[uint16]func(){']
        for e in sorted(self.entries):
            n = self.labels.get(e, '')
            if n and not n.startswith('L_'):
                reg.append('0x%04X: p.o%04X,' % (e, e))
        reg += ['}', 'return p', '}']
        parts.append('\n'.join(reg) + '\n')
        labels = {e: self.labels.get(e, '') for e in self.entries}
        parts.append(layout(self.hints, labels))
        bodies = []
        for e in sorted(self.entries):
            try:
                bodies.append(self.routine(e) + '\n')
            except Unsupported as err:
                print('skipped %04X: %s' % (e, err))
                self.skipped.add(e)
        reg = [l for l in reg if not any(l.startswith('0x%04X:' % e)
                                         for e in self.skipped)]
        parts[-2] = '\n'.join(reg) + '\n'
        parts += bodies
        return '\n'.join(parts)


def layout(hints, labels):
    """Data layout common to the test oracle and the native tables."""
    nm = ['// Names of the routines from the hints file.',
          'var Names = map[string]uint16{']
    for e in sorted(labels):
        n = labels[e]
        if n and not n.startswith('L_'):
            nm.append('"%s": 0x%04X,' % (n, e))
    nm.append('}')
    nm.append('// Data segment variables from the hints file.')
    nm.append('var Vars = map[string]uint16{')
    for line in open(hints):
        q = line.split(';')[0].split()
        if len(q) == 3 and q[0] == 'var':
            nm.append('"%s": 0x%s,' % (q[2], q[1]))
    nm.append('}')
    nm.append('// Segments named in the hints file, as loaded.')
    nm.append('var Segs = map[string]uint16{')
    for line in open(hints):
        q = line.split(';')[0].split()
        if len(q) == 3 and q[0] == 'seg':
            nm.append('"%s": 0x%04X,' % (q[2], int(q[1], 16) + LOAD))
    nm.append('}')
    nm.append('// Table setups from the hints file: table, kind (0 word ADDR')
    nm.append('// VALUE, 1 si ADDR, 2 call routine), two operands.')
    nm.append('var Setup = [][4]uint16{')
    routines = {}
    for line in open(hints):
        q = line.split(';')[0].split()
        if len(q) == 3 and q[0] == 'name':
            routines[q[2]] = int(q[1].split(':')[1], 16)
    for line in open(hints):
        q = line.split(';')[0].split()
        if not q or q[0] != 'setup':
            continue
        t = int(q[1])
        if q[2] == 'word':
            nm.append('{%d, 0, 0x%s, 0x%s},' % (t, q[3], q[4]))
        elif q[2] == 'si':
            nm.append('{%d, 1, 0x%s, 0},' % (t, q[3]))
        elif q[2] == 'call':
            nm.append('{%d, 2, 0x%04X, 0},' % (t, routines[q[3]]))
    nm.append('}')
    return '\n'.join(nm) + '\n'


def table_bindings(pkg, outdir, ports):
    """Build the table interface from reviewed hints alone, without a DOS image."""
    if pkg not in ('pd', 'pd2'):
        raise ValueError('expected pd or pd2')
    hints = os.path.join(os.path.dirname(os.path.abspath(__file__)),
                         '..', 'hints', pkg.upper() + '.EXE.hints')
    labels = {}
    data = None
    with open(hints) as f:
        for line in f:
            q = line.split(';')[0].split()
            if len(q) == 3 and q[0] == 'name':
                labels[int(q[1].split(':')[1], 16)] = q[2]
            if len(q) == 3 and q[0] == 'seg' and q[2] == 'table_data':
                data = int(q[1], 16) + LOAD
            if len(q) == 4 and q[0] == 'setup' and q[2] == 'call' and q[3] not in ports:
                raise ValueError('unported setup target: ' + q[3])
    missing = ports.difference(labels.values())
    if data is None or missing:
        raise ValueError('incomplete table layout: ' + ', '.join(sorted(missing)))
    os.makedirs(outdir, exist_ok=True)
    with open(os.path.join(outdir, 'native.go'), 'w') as f:
        f.write("""//go:build pdnative

// Code generated by tools/x86go.py from table layout hints. DO NOT EDIT.
package %s

import "pinballdreams/internal/x86"

const DataSegment = 0x%04X

// Install populates this map with Go handlers. There is no fallback.
func New(c *x86.CPU) {
    c.Ports = make(map[uint16]func())
    c.Funcs = c.Ports
}

""" % (pkg, data))
        f.write(layout(hints, labels))
    print('%s: native table layout, %d Go handlers' % (pkg, len(ports)))


def main():
    args = sys.argv[1:]
    if args and args[0] == '--bindings':
        _, pkg, outdir, ports = args
        table_bindings(pkg, outdir, set(ports.split(',')))
        return
    hooks = []
    if '--hook' in args:
        i = args.index('--hook')
        hooks = args[i + 1].split(',')
        del args[i:i + 2]
    if '--trace' in args:
        args.remove('--trace')
    exe, pkg, outdir = args
    g = Gen(exe, hooks)
    os.makedirs(outdir, exist_ok=True)
    src = g.generate(pkg)
    if pkg in ('pd', 'pd2', 'menu'):
        src = '//go:build !pdnative\n\n' + src
    with open(os.path.join(outdir, 'code.go'), 'w') as f:
        f.write(src)
    print('%s: %d routines, %d instructions, %d lines' % (
        os.path.basename(exe), len(g.entries), len(g.insns),
        src.count('\n')))


if __name__ == '__main__':
    main()
