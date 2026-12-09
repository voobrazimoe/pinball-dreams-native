# Translated program

`tools/x86go.py` translates the code of PD.EXE or PD2.EXE into Go,
instruction by instruction, for the machine in `internal/x86`.
`internal/dos` loads the EXE image and answers the DOS calls the game makes,
the same way `tools/oracle.py` does.

The translation is built from your own copy and holds the game's logic in
another language. It is written to `build/gen/`, which is never committed
or released. It is a scaffold: routines are rewritten by hand one at a
time, while the rest keeps running translated, and the hand-written port
is what gets released.

Build it:

    python3 tools/x86go.py game/DREAMS1/PD.EXE pd build/gen/pd \
        --hook wait_vsync,wait_vsync+13
    python3 tools/x86go.py game/DREAMS2/PD2.EXE pd2 build/gen/pd2 \
        --hook wait_vsync,wait_vsync+13
    gofmt -w build/gen
    go build -tags recomp -o build/pdrecomp ./cmd/pdrecomp

`build/pdrecomp` takes the same keys as the oracle and writes the same
JSON dump:

    build/pdrecomp -exe game/DREAMS1/PD.EXE -table 0 -frames 3000 \
        -keys 100:0x3b:1,102:0x3b:0 -dump build/go.jsonl

`-shots 50,300` saves those frames as `build/shot_FRAME.png`, drawn from
the emulated VGA (`internal/vga`: planes, latches, write modes, chain-4 and
unchained addressing, CRTC start address, split screen, DAC).

## How the translation works

- Every call target, every name in the hints file and every target of a
  call table becomes one Go method, holding all code reachable from it by
  jumps. Jumps are `goto`s and jump tables are `switch`es.
- Registers, flags, the stack and memory are those of the machine, so the
  translation keeps every flag the original sets. After a multiply the
  flags the 386 leaves undefined are set like the emulator the oracle runs
  on.
- A call pushes its return address. A `ret` that comes back elsewhere is
  either a jump through the stack (`push bx; ret`, run as that routine) or
  a return from an outer routine (`x86.CPU.Resume`).
- `--hook` marks addresses where the host takes over. At `wait_vsync` the
  host ends the frame and runs the sound driver's timer callback, like the
  oracle.

## Checking against the oracle

The translation matches the oracle on every variable of the hints file for
all 8 tables over 3000 frames of play (start, plunger, flippers, nudge).

For a mismatch, both sides can write a trace of every instruction with its
registers and flags:

    python3 tools/x86go.py ... --trace   # translation with traces
    PD_ITRACE=build/go.itr build/pdrecomp -frames 9
    python3 tools/oracle.py game/DREAMS1/PD.EXE 0 9 --itrace build/or.itr
    python3 tools/itrace_cmp.py build/or.itr build/go.itr

`itrace_cmp.py` prints the first instruction where they part.

## Playing it on macOS

`internal/engine` drives the translated game frame by frame at 70.086 Hz
(VGA 400-line refresh) with the same contract as the Pinball Fantasies
hosts, and `cmd/pdengine` exposes it through their C ABI
(`cmd/pdengine/abi.h`), so `hosts/macos` is their macOS host with a new
game-folder picker. Sound is silent for now: the game's sound driver is not
emulated yet.

    tools/build_macos.sh /path/to/PinballDreamsDeluxe

builds `build/macos-<arch>/Pinball Dreams.app`. It holds the translated
game code: keep it to yourself. Keys: shifts or Z and / flippers, Down the
plunger, Space nudge, F1-F4 (or 1-4) start a game for 1-4 players, Esc,
Tab switches to the next of the 8 tables.
