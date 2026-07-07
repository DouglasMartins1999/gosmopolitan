#!/usr/bin/env python3

import os
import shutil
import subprocess
import sys
import tempfile
from typing import List


def usage() -> int:
    sys.stderr.write(
        "usage: remote_probe_runner.py [--direct] <loader-or-bin> <bin-or-timeout> [timeout]\n"
    )
    return 2


def build_command(path: str, direct: bool) -> List[str]:
    if not direct:
        return path.split(" ", 1)
    return [path]


def main() -> int:
    args = sys.argv[1:]
    direct = False
    if args and args[0] == "--direct":
      direct = True
      args = args[1:]

    if (direct and len(args) != 2) or ((not direct) and len(args) != 3):
        return usage()

    if direct:
        cmd = build_command(args[0], True)
        timeout_s = int(args[1])
    else:
        cmd = [args[0], args[1]]
        timeout_s = int(args[2])

    cwd = tempfile.mkdtemp(prefix="probe-run-")
    try:
        os.mkdir(os.path.join(cwd, "src"))
        os.mkdir(os.path.join(cwd, "testdata"))
        os.mkdir(os.path.join(cwd, "logs"))
        try:
            try:
                proc = subprocess.run(cmd, cwd=cwd, timeout=timeout_s, check=False)
            except OSError as exc:
                if direct and exc.errno == 8:
                    proc = subprocess.run(
                        ["/bin/sh", args[0]], cwd=cwd, timeout=timeout_s, check=False
                    )
                else:
                    raise
            sys.stderr.write(f"EXIT:{proc.returncode}\n")
            return proc.returncode
        except subprocess.TimeoutExpired:
            sys.stderr.write(f"TIMEOUT after {timeout_s}s\n")
            return 124
    finally:
        shutil.rmtree(cwd, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())
