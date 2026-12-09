"""Run the original PD.EXE / PD2.EXE headless in an x86 emulator.

Usage: python3 tools/oracle.py GAME.EXE TABLE FRAMES [--keys SPEC] [--dump OUT]

The program runs on unicorn in real mode with a small DOS: memory
allocation, file reads from the game folder, the keyboard and timer vectors
it installs, VGA ports. One frame is one call of wait_vsync. No hardware
interrupt is raised: keys are set straight in the key_state bitmap, which
is what the game's own keyboard handler does. With a sound driver the game
waits for the driver's timer, which runs sound_timer_callback; the oracle
calls it from that wait, one call per frame.

--keys SPEC   comma list of FRAME:SCANCODE:1|0 (press or release)
--dump OUT    after every frame append the frame number and the named
              variables of the hints file as one JSON line to OUT
--trace NAME:OUT
              on every call of the routine NAME write the data segment and
              the collision segment before and after the call to OUT
              (gzip; records: u32 frame, u8 0 before / 1 after, 64 KB data
              segment, 64 KB collision segment); the port's step tests
              replay these

This is the reference the port is checked against. Its output holds the
game's own state and stays in build/.
"""
import gzip
import io
import json
import os
import re
import struct
import sys

from unicorn import (Uc, UcError, UC_ARCH_X86, UC_MODE_16, UC_HOOK_INTR,
                     UC_HOOK_INSN, UC_HOOK_CODE)
from unicorn.x86_const import (
    UC_X86_REG_AX, UC_X86_REG_BX, UC_X86_REG_CX, UC_X86_REG_DX,
    UC_X86_REG_SI, UC_X86_REG_DI, UC_X86_REG_SP, UC_X86_REG_BP,
    UC_X86_REG_CS, UC_X86_REG_DS, UC_X86_REG_ES, UC_X86_REG_SS,
    UC_X86_REG_IP, UC_X86_REG_FLAGS, UC_X86_INS_IN, UC_X86_INS_OUT)

PSP = 0x0100
LOAD = PSP + 0x10
MEM_TOP = 0xA000
CF = 1


class Stop(Exception):
    pass


class Dos:
    def __init__(self, exe, table, keys=(), dump=None, trace=None):
        self.dir = os.path.dirname(os.path.abspath(exe))
        self.root = os.path.dirname(self.dir)
        self.uc = Uc(UC_ARCH_X86, UC_MODE_16)
        self.uc.mem_map(0, 0x110000)
        self.files = {}
        self.next_handle = 5
        self.frame = 0
        self.keys = sorted(keys)
        self.vectors = {}
        self.dump = dump
        self.retrace = 0
        self.load(exe, table)
        self.load_hints(exe)
        if trace:
            self.trace_routine(*trace)

    # loading ---------------------------------------------------------
    def load(self, exe, table):
        d = open(exe, 'rb').read()
        (lastp, pages, nrel, hdr, minx, maxx, ss, sp, _, ip, cs,
         relo) = struct.unpack_from('<12H', d, 2)
        size = pages * 512 - ((512 - lastp) if lastp else 0)
        img = d[hdr * 16:size]
        self.uc.mem_write(LOAD * 16, img)
        for i in range(nrel):
            o, s = struct.unpack_from('<HH', d, relo + 4 * i)
            a = (LOAD + s) * 16 + o
            v = struct.unpack('<H', self.uc.mem_read(a, 2))[0]
            self.uc.mem_write(a, struct.pack('<H', (v + LOAD) & 0xFFFF))
        end = LOAD + (len(img) + 15) // 16 + minx
        self.alloc_next = end
        self.blocks = {PSP: end - PSP}
        tail = b' %d\r' % table
        psp = bytearray(256)
        psp[0:2] = b'\xcd\x20'
        struct.pack_into('<H', psp, 2, MEM_TOP)
        psp[0x80] = len(tail) - 1
        psp[0x81:0x81 + len(tail)] = tail
        self.uc.mem_write(PSP * 16, bytes(psp))
        u = self.uc
        u.reg_write(UC_X86_REG_CS, LOAD + cs)
        u.reg_write(UC_X86_REG_IP, ip)
        u.reg_write(UC_X86_REG_SS, LOAD + ss)
        u.reg_write(UC_X86_REG_SP, sp)
        u.reg_write(UC_X86_REG_DS, PSP)
        u.reg_write(UC_X86_REG_ES, PSP)
        self.cs = LOAD + cs
        self.entry = ((LOAD + cs) * 16 + ip)
        u.hook_add(UC_HOOK_INTR, self.on_int)
        u.hook_add(UC_HOOK_INSN, self.on_in, None, 1, 0, UC_X86_INS_IN)
        u.hook_add(UC_HOOK_INSN, self.on_out, None, 1, 0, UC_X86_INS_OUT)

    def load_hints(self, exe):
        path = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..',
                            'hints', os.path.basename(exe).upper() + '.hints')
        self.names, self.vars = {}, {}
        for line in open(path):
            m = re.match(r'name 0000:([0-9A-F]+) (\w+)', line)
            if m:
                self.names[m.group(2)] = int(m.group(1), 16)
            m = re.match(r'var ([0-9A-F]+) (\w+)', line)
            if m:
                self.vars[m.group(2)] = int(m.group(1), 16)
        a = self.cs * 16 + self.names['wait_vsync']
        self.uc.hook_add(UC_HOOK_CODE, self.on_vsync, None, a, a)
        # with a sound driver the game waits in wait_vsync until the driver's
        # timer has run sound_timer_callback; call it from that loop instead
        self.tick_loop = self.names['wait_vsync'] + 0x13
        a = self.cs * 16 + self.tick_loop
        self.uc.hook_add(UC_HOOK_CODE, self.on_tick_wait, None, a, a)

    def itrace(self, out):
        """Every instruction of the program: address and registers."""
        self.itrace_out = open(out, 'wb')
        regs = [UC_X86_REG_AX, UC_X86_REG_BX, UC_X86_REG_CX, UC_X86_REG_DX,
                UC_X86_REG_SI, UC_X86_REG_DI, UC_X86_REG_BP, UC_X86_REG_SP,
                UC_X86_REG_DS, UC_X86_REG_ES]
        cs = self.cs

        def hook(uc, addr, size, _):
            if uc.reg_read(UC_X86_REG_CS) != cs:
                return
            v = [addr - cs * 16] + [uc.reg_read(r) for r in regs]
            v.append(uc.reg_read(UC_X86_REG_FLAGS) & 0x8C1)
            self.itrace_out.write(struct.pack('<12H', *v))
        self.uc.hook_add(UC_HOOK_CODE, hook, None, cs * 16, cs * 16 + 0xFFFF)

    def trace_routine(self, name, out):
        self.trace_out = gzip.open(out, 'wb', compresslevel=3)
        self.trace_returns = set()
        a = self.cs * 16 + self.names[name]
        self.uc.hook_add(UC_HOOK_CODE, self.on_trace_entry, None, a, a)

    def trace_record(self, phase):
        u = self.uc
        self.trace_out.write(struct.pack('<IB', self.frame, phase))
        self.trace_out.write(bytes(u.mem_read(self.data_seg * 16, 0x10000)))
        self.trace_out.write(bytes(u.mem_read((self.cs + 0x12A6) * 16,
                                              0x10000)))

    def on_trace_entry(self, uc, addr, size, _):
        self.trace_record(0)
        ss, sp = self.r(UC_X86_REG_SS), self.r(UC_X86_REG_SP)
        self.trace_sp = sp + 2
        ret = struct.unpack('<H', uc.mem_read(ss * 16 + sp, 2))[0]
        if ret not in self.trace_returns:
            self.trace_returns.add(ret)
            a = self.cs * 16 + ret
            uc.hook_add(UC_HOOK_CODE, self.on_trace_exit, None, a, a)

    def on_trace_exit(self, uc, addr, size, _):
        # a return site can also be reached without the call: record only
        # the return of the traced call, found by its stack pointer
        if getattr(self, 'trace_sp', None) == self.r(UC_X86_REG_SP):
            self.trace_sp = None
            self.trace_record(1)

    # helpers ---------------------------------------------------------
    def r(self, reg):
        return self.uc.reg_read(reg)

    def w(self, reg, v):
        self.uc.reg_write(reg, v & 0xFFFF)

    def carry(self, on):
        f = self.r(UC_X86_REG_FLAGS)
        self.w(UC_X86_REG_FLAGS, (f | CF) if on else (f & ~CF))

    def ds_byte(self, off):
        ds = self.data_seg
        return self.uc.mem_read(ds * 16 + off, 1)[0]

    def path(self, seg, off):
        b = bytes(self.uc.mem_read(seg * 16 + off, 128)).split(b'\0')[0]
        name = b.decode('latin-1').replace('\\', '/')
        if ':' in name:
            name = name.split(':', 1)[1]
        parts = [p for p in name.split('/') if p]
        base = self.dir
        if parts and parts[0].lower() == 'deluxe':
            base = self.root
        cur = base
        for p in parts:
            try:
                hit = [e for e in os.listdir(cur) if e.lower() == p.lower()]
            except FileNotFoundError:
                hit = []
            cur = os.path.join(cur, hit[0] if hit else p)
        return cur

    # interrupts ------------------------------------------------------
    def on_int(self, uc, intno, _):
        if intno == 0x21:
            self.int21()
        elif intno == 0x10:
            pass
        elif intno == 0x66:
            self.w(UC_X86_REG_AX, 0)
        elif intno == 0x20:
            raise Stop('int 20h')
        else:
            raise Stop('int %02Xh' % intno)

    def int21(self):
        ax = self.r(UC_X86_REG_AX)
        ah = ax >> 8
        bx, cx, dx = (self.r(UC_X86_REG_BX), self.r(UC_X86_REG_CX),
                      self.r(UC_X86_REG_DX))
        ds, es = self.r(UC_X86_REG_DS), self.r(UC_X86_REG_ES)
        if ah == 0x62:
            self.w(UC_X86_REG_BX, PSP)
            self.data_seg = ds
        elif ah == 0x4A:
            self.carry(False)
        elif ah == 0x48:
            if self.alloc_next + bx > MEM_TOP:
                self.w(UC_X86_REG_AX, 8)
                self.w(UC_X86_REG_BX, MEM_TOP - self.alloc_next)
                self.carry(True)
            else:
                self.w(UC_X86_REG_AX, self.alloc_next)
                self.alloc_next += bx
                self.carry(False)
        elif ah == 0x49:
            self.carry(False)
        elif ah == 0x25:
            self.vectors[ax & 0xFF] = (ds, dx)
        elif ah == 0x35:
            self.w(UC_X86_REG_ES, 0xF000)
            self.w(UC_X86_REG_BX, 0x1000 + (ax & 0xFF))
        elif ah == 0x0E:
            self.w(UC_X86_REG_AX, (ax & 0xFF00) | 26)
        elif ah in (0x3B, 0x47):
            if ah == 0x47:
                self.uc.mem_write(ds * 16 + self.r(UC_X86_REG_SI), b'\0')
            self.carry(False)
        elif ah == 0x19:
            self.w(UC_X86_REG_AX, (ax & 0xFF00) | 2)
        elif ah == 0x3D:
            p = self.path(ds, dx)
            try:
                if os.path.basename(p).upper() == 'SOUND.CFG' and not os.path.exists(p):
                    # written by SETSOUND.EXE; stand in for "no sound card"
                    f = io.BytesIO(b'NOSOUND.SDR\0\0\0')
                else:
                    f = open(p, 'rb')
            except OSError:
                self.w(UC_X86_REG_AX, 2)
                self.carry(True)
                return
            h = self.next_handle
            self.next_handle += 1
            self.files[h] = f
            self.w(UC_X86_REG_AX, h)
            self.carry(False)
        elif ah == 0x3C:
            p = self.path(ds, dx)
            f = open(p + '.oracle', 'w+b')
            h = self.next_handle
            self.next_handle += 1
            self.files[h] = f
            self.w(UC_X86_REG_AX, h)
            self.carry(False)
        elif ah == 0x3F:
            data = self.files[bx].read(cx)
            self.uc.mem_write(ds * 16 + dx, data)
            self.w(UC_X86_REG_AX, len(data))
            self.carry(False)
        elif ah == 0x40:
            # never write into the game folder
            self.w(UC_X86_REG_AX, cx)
            self.carry(False)
        elif ah == 0x3E:
            f = self.files.pop(bx, None)
            if f:
                f.close()
            self.carry(False)
        elif ah == 0x42:
            f = self.files[bx]
            off = (cx << 16) | dx
            f.seek(off, ax & 0xFF)
            pos = f.tell()
            self.w(UC_X86_REG_AX, pos & 0xFFFF)
            self.w(UC_X86_REG_DX, pos >> 16)
            self.carry(False)
        elif ah == 0x09:
            pass
        elif ah == 0x4C:
            raise Stop('exit %d' % (ax & 0xFF))
        elif ah == 0x4B:
            # the sound driver: report it loaded; int 66h then does nothing
            self.carry(False)
        else:
            raise Stop('int 21h ah=%02Xh' % ah)

    # ports -----------------------------------------------------------
    def on_in(self, uc, port, size, _):
        if port == 0x3DA:
            self.retrace ^= 8
            return self.retrace
        if port == 0x60:
            return 0
        return 0

    def on_out(self, uc, port, size, value, _):
        pass

    # frames ----------------------------------------------------------
    def on_vsync(self, uc, addr, size, _):
        if not self.ds_byte(self.vars['sound_driver_active']):
            self.on_frame(uc)

    def on_tick_wait(self, uc, addr, size, _):
        if self.ds_byte(self.vars['sound_tick']):
            return
        sp = self.r(UC_X86_REG_SP) - 4
        ss = self.r(UC_X86_REG_SS)
        uc.mem_write(ss * 16 + sp, struct.pack('<HH', self.tick_loop, self.cs))
        self.w(UC_X86_REG_SP, sp)
        self.w(UC_X86_REG_IP, self.names['sound_timer_callback'])
        uc.emu_stop()
        self.on_frame(uc)

    def on_frame(self, uc):
        self.frame += 1
        ks = self.vars.get('key_state')
        while self.keys and self.keys[0][0] <= self.frame:
            _, code, down = self.keys.pop(0)
            # key_state is a bitmap: byte scancode >> 3, bit scancode & 7
            a = self.data_seg * 16 + ks + (code >> 3)
            b = uc.mem_read(a, 1)[0]
            bit = 1 << (code & 7)
            uc.mem_write(a, bytes([(b | bit) if down else (b & ~bit)]))
        if self.dump:
            state = {'frame': self.frame}
            for name, off in self.vars.items():
                if off < 0xFFFF:
                    state[name] = struct.unpack(
                        '<H', uc.mem_read(self.data_seg * 16 + off, 2))[0]
            self.dump.write(json.dumps(state) + '\n')
        if self.frame >= self.limit:
            raise Stop('frames')

    def run(self, frames):
        self.limit = frames
        pc = self.entry
        try:
            while True:
                self.uc.emu_start(pc, 0x110000)
                cs, ip = self.r(UC_X86_REG_CS), self.r(UC_X86_REG_IP)
                pc = cs * 16 + ip
        except Stop as e:
            return str(e)
        except UcError as e:
            cs, ip = self.r(UC_X86_REG_CS), self.r(UC_X86_REG_IP)
            return 'emulator error %s at %04X:%04X' % (e, cs - self.cs, ip)


def main():
    args = sys.argv[1:]
    keys, dump = [], None
    if '--keys' in args:
        i = args.index('--keys')
        for k in args[i + 1].split(','):
            f, c, d = k.split(':')
            keys.append((int(f), int(c, 0), d == '1'))
        del args[i:i + 2]
    if '--dump' in args:
        i = args.index('--dump')
        dump = open(args[i + 1], 'w')
        del args[i:i + 2]
    trace = None
    if '--trace' in args:
        i = args.index('--trace')
        trace = args[i + 1].split(':', 1)
        del args[i:i + 2]
    itrace = None
    if '--itrace' in args:
        i = args.index('--itrace')
        itrace = args[i + 1]
        del args[i:i + 2]
    exe, table, frames = args[0], int(args[1]), int(args[2])
    dos = Dos(exe, table, keys, dump, trace)
    if itrace:
        dos.itrace(itrace)
    why = dos.run(frames)
    if trace:
        dos.trace_out.close()
    if itrace:
        dos.itrace_out.close()
    if dump:
        dump.close()
    print('stopped after %d frames: %s' % (dos.frame, why))


if __name__ == '__main__':
    main()
