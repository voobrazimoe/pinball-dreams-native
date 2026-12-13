#!/usr/bin/env python3
"""Smoke-test the original Dreams ADFs in a locally supplied PUAE core."""

import argparse
import hashlib
from pathlib import Path
import shutil
import subprocess
import tempfile


TABLES = (
    ("Ignition", 0x785E, 0x9E1C, 0x9F52),
    ("Steel Wheel", 0x78B4, 0x9D5C, 0x9E8C),
    ("Beat Box", 0x79CE, 0x9E84, 0x9FB4),
    ("Nightmare", 0x7966, 0x9E18, 0x9F50),
)
ADF_DIGESTS = (
    "7b0687001c9c74c023b33fd7ba6920c99ccfd89e6150890ec2948063b82c47ac",
    "a5b42aee394285fac10e56ac177ca5ab344acb4a44e3b4f8942e1a77b600c035",
)
FRAMES = 8401
F1, DOWN, LEFT_SHIFT, RIGHT_SHIFT = 282, 274, 304, 303


def check_table(output, entry):
    frames = {}
    video = audio = 0
    for line in output.splitlines():
        fields = line.split()
        if len(fields) == 4 and fields[0] == "video" and fields[2] == "audio":
            video, audio = int(fields[1]), int(fields[3])
        elif len(fields) == 9 and fields[0].isdigit() and fields[1] == f"{entry:x}":
            frames[int(fields[0])] = tuple(map(int, fields[2:]))

    def interval(start, end):
        return [values for frame, values in frames.items() if start <= frame < end]

    def require(condition, message):
        if not condition:
            raise RuntimeError(message)

    require(video > 0 and audio > 0, "no video or audible PCM")
    require(any(r[-1] == 6 for r in interval(5000, 6600)), "selected table did not reach attract")
    require(any(r[-1] == 5 and r[1] >= 450 for r in interval(6600, 6820)), "first ball was not served")
    require(any(r[1] < 350 and r[3] < 0 for r in interval(6870, 7050)), "plunger did not launch the ball")
    require(any(r[4] == 16 and r[5] == 0 for r in interval(7040, 7090)), "left flipper did not rise")
    require(any(r[5] == 16 and r[4] == 0 for r in interval(7150, 7200)), "right flipper did not rise")
    drain = next((f for f, r in frames.items() if f >= 6870 and r[1] >= 512 and r[-1] == 2), None)
    require(drain is not None, "first ball did not drain")
    require(any(r[-1] == 5 and r[1] >= 450 for r in interval(drain + 1, 8250)), "second ball was not served")
    require(any(r[-1] == 9 for r in interval(8250, FRAMES)), "pause was not reached")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--core", type=Path, required=True, help="local PUAE .dylib or .so")
    parser.add_argument("--include", type=Path, required=True, help="directory with libretro.h")
    parser.add_argument("disk1", type=Path, help="verified Dreams ADF disk 1")
    parser.add_argument("disk2", type=Path, help="verified Dreams ADF disk 2")
    args = parser.parse_args()

    core, include = args.core.resolve(), args.include.resolve()
    source = Path(__file__).with_name("amiga_oracle.c").resolve()
    with tempfile.TemporaryDirectory(prefix="pd-amiga-oracle-") as tmp:
        work = Path(tmp).resolve()
        # Use read-only copies and a private save directory on every run.
        for number, (disk, expected) in enumerate(zip((args.disk1, args.disk2), ADF_DIGESTS), 1):
            copy = work / f"Disk{number}.adf"
            shutil.copyfile(disk, copy)
            if hashlib.sha256(copy.read_bytes()).hexdigest() != expected:
                parser.error(f"unrecognized Dreams ADF disk {number}")
            copy.chmod(0o400)
        (work / "Dreams.m3u").write_text("Disk1.adf\nDisk2.adf\n")
        (work / "system").mkdir()
        # Some macOS cores have a bare file name as their install name.
        (work / core.name).symlink_to(core)
        binary = work / "amiga_oracle"
        subprocess.run(
            ["cc", "-O2", "-Wall", "-Wextra", "-I", str(include), str(source), str(core),
             f"-Wl,-rpath,{core.parent}", "-o", str(binary)],
            check=True,
        )
        for number, (table, entry, ball, state) in enumerate(TABLES):
            saves = work / f"save{number}"
            saves.mkdir()
            # Click past the logo and opening screen, select the table,
            # start one player, launch, exercise both flippers and pause.
            pulses = (
                (1030, 1050, 0), (1140, 1160, 1), (3500, 3510, 0), (3600, 3610, 32),
                (4000, 4015, F1 + number), (6600, 6610, F1), (6820, 6870, DOWN),
                (7040, 7090, LEFT_SHIFT), (7150, 7200, RIGHT_SHIFT), (8250, 8265, ord("p")),
            )
            keys = [f"{f}:{key}:{down}" for start, end, key in pulses
                    for f, down in ((start, 1), (end, 0))]
            result = subprocess.run(
                [str(binary), str(work / "Dreams.m3u"), str(work / "system"), str(saves),
                 str(FRAMES), f"{ball:x}", f"{state:x}", *keys],
                cwd=work, capture_output=True, text=True, timeout=90,
            )
            if result.returncode:
                raise RuntimeError(f"{table}: PUAE failed\n" + result.stderr[-3000:])
            try:
                check_table(result.stdout, entry)
            except RuntimeError as error:
                raise RuntimeError(f"{table}: {error}") from error
            print(f"{table}: first serve, launch, both flippers, drain, second serve, pause", flush=True)


if __name__ == "__main__":
    main()
