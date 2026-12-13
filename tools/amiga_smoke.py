#!/usr/bin/env python3
"""Smoke-test the verified Dreams disk pair in a locally supplied PUAE core."""

import argparse
import hashlib
from pathlib import Path
import subprocess
import tempfile


TABLES = ("Ignition", "Steel Wheel", "Beat Box", "Nightmare")
# Entry, ball coordinate block, and table mode in the original chip RAM.
TABLE_ADDRESSES = {
    "adf": (
        (0x785E, 0x9E1C, 0x9F52), (0x78B4, 0x9D5C, 0x9E8C),
        (0x79CE, 0x9E84, 0x9FB4), (0x7966, 0x9E18, 0x9F50),
    ),
    "ipf": (
        (0x77E8, 0x9CC0, 0x9DEE), (0x78A4, 0x9D7C, 0x9EAC),
        (0x79DA, 0x9EB2, 0x9FE2), (0x796C, 0x9E04, 0x9F34),
    ),
}
DISK_DIGESTS = {
    "adf": (
        "7b0687001c9c74c023b33fd7ba6920c99ccfd89e6150890ec2948063b82c47ac",
        "a5b42aee394285fac10e56ac177ca5ab344acb4a44e3b4f8942e1a77b600c035",
    ),
    "ipf": (
        "aa934435efcd226d73892746d34f7d240825cf0d8030e7db214389a1a6dea6e4",
        "195377c341a7a33e303c4a217ad4e9c2ff30cc8fe9293d55670aac973ea7cb83",
    ),
}
SELECT_FRAME = {"adf": 4000, "ipf": 6600}
START_FRAME = {"adf": 6600, "ipf": 7600}
F1, DOWN, LEFT_SHIFT, RIGHT_SHIFT = 282, 274, 304, 303


def check_table(output, entry, start):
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
    require(any(r[-1] == 6 for r in interval(start - 600, start)), "selected table did not reach attract")
    require(any(r[-1] == 5 and r[1] >= 450 for r in interval(start, start + 220)), "first ball was not served")
    require(any(r[1] < 350 and r[3] < 0 for r in interval(start + 270, start + 450)), "plunger did not launch the ball")
    require(any(r[4] == 16 and r[5] == 0 for r in interval(start + 440, start + 490)), "left flipper did not rise")
    require(any(r[5] == 16 and r[4] == 0 for r in interval(start + 550, start + 600)), "right flipper did not rise")
    drain = next((f for f, r in frames.items() if f >= start + 270 and r[1] >= 512 and r[-1] == 2), None)
    require(drain is not None, "first ball did not drain")
    require(any(r[-1] == 5 and r[1] >= 450 for r in interval(drain + 1, start + 1650)), "second ball was not served")
    require(any(r[-1] == 9 for r in interval(start + 1650, start + 1801)), "pause was not reached")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--core", type=Path, required=True, help="local PUAE .dylib or .so")
    parser.add_argument("--include", type=Path, required=True, help="directory with libretro.h")
    parser.add_argument("--capsimg", type=Path, help="local CAPSImg library for an IPF pair")
    parser.add_argument("disk1", type=Path, help="verified Dreams disk 1 (ADF or IPF)")
    parser.add_argument("disk2", type=Path, help="verified Dreams disk 2 (same format as disk 1)")
    args = parser.parse_args()
    disks = (args.disk1.read_bytes(), args.disk2.read_bytes())
    digests = tuple(hashlib.sha256(data).hexdigest() for data in disks)
    disk_format = next((fmt for fmt, pair in DISK_DIGESTS.items() if pair == digests), None)
    if disk_format is None:
        parser.error("expected the verified ADF or IPF pair in disk order")
    if disk_format == "ipf" and (args.capsimg is None or not args.capsimg.is_file()):
        parser.error("an IPF pair requires --capsimg pointing to a local CAPSImg library")

    core, include = args.core.resolve(), args.include.resolve()
    source = Path(__file__).with_name("amiga_oracle.c").resolve()
    with tempfile.TemporaryDirectory(prefix="pd-amiga-oracle-") as tmp:
        work = Path(tmp).resolve()
        # Use read-only copies and a private save directory on every run.
        names = [f"Disk{number}.{disk_format}" for number in (1, 2)]
        for data, name in zip(disks, names):
            copy = work / name
            copy.write_bytes(data)
            copy.chmod(0o400)
        (work / "Dreams.m3u").write_text("\n".join(names) + "\n")
        system = work / "system"
        system.mkdir()
        if disk_format == "ipf":
            (system / "capsimg.so").symlink_to(args.capsimg.resolve())
        # Some macOS cores have a bare file name as their install name.
        (work / core.name).symlink_to(core)
        binary = work / "amiga_oracle"
        subprocess.run(
            ["cc", "-O2", "-Wall", "-Wextra", "-I", str(include), str(source), str(core),
             f"-Wl,-rpath,{core.parent}", "-o", str(binary)],
            check=True,
        )
        select, start = SELECT_FRAME[disk_format], START_FRAME[disk_format]
        for number, (table, (entry, ball, state)) in enumerate(zip(TABLES, TABLE_ADDRESSES[disk_format])):
            saves = work / f"save{number}"
            saves.mkdir()
            # Click past the logo and opening screen, select the table,
            # start one player, launch, exercise both flippers and pause.
            # The IPF release needs an extra key press during its opening.
            opening = ((4000, 4015, F1 + number),) if disk_format == "ipf" else ()
            pulses = (
                (1030, 1050, 0), (1140, 1160, 1), (3500, 3510, 0), (3600, 3610, 32),
                *opening,
                (select, select + 15, F1 + number), (start, start + 10, F1),
                (start + 220, start + 270, DOWN), (start + 440, start + 490, LEFT_SHIFT),
                (start + 550, start + 600, RIGHT_SHIFT), (start + 1650, start + 1665, ord("p")),
            )
            keys = [f"{f}:{key}:{down}" for start, end, key in pulses
                    for f, down in ((start, 1), (end, 0))]
            result = subprocess.run(
                [str(binary), str(work / "Dreams.m3u"), str(system), str(saves),
                 str(start + 1801), f"{ball:x}", f"{state:x}", *keys],
                cwd=work, capture_output=True, text=True, timeout=90,
            )
            if result.returncode:
                raise RuntimeError(f"{table}: PUAE failed\n" + result.stderr[-3000:])
            try:
                check_table(result.stdout, entry, start)
            except RuntimeError as error:
                raise RuntimeError(f"{table}: {error}") from error
            print(f"{disk_format.upper()} {table}: first serve, launch, both flippers, drain, second serve, pause",
                  flush=True)


if __name__ == "__main__":
    main()
