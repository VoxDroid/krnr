#!/usr/bin/env python3
"""Convert a Go coverprofile into LCOV format (line records: DA/LF/LH)
and enforce a minimum line-coverage threshold.

Usage:
    python3 scripts/cov2lcov.py coverage.out coverage.lcov [--min-pct 100.0]
"""

import argparse
import math
import sys
from collections import defaultdict
from pathlib import Path


def parse_go_cover(cover_path: Path, module_prefix: str) -> dict[str, dict[int, int]]:
    """Parse Go coverprofile blocks into per-file per-line hit counts.

    Blocks with 0 statements are ignored. If multiple blocks touch the same
    line and any block has 0 hits, that line is recorded with 0 hits so
    partial-line uncovered branches are never masked.
    """
    prefix = module_prefix.rstrip("/") + "/"
    files: dict[str, dict[int, int]] = defaultdict(dict)
    uncovered: dict[str, set[int]] = defaultdict(set)

    with cover_path.open("r", encoding="utf-8") as fh:
        for raw in fh:
            line = raw.strip()
            if not line or line.startswith("mode:"):
                continue
            loc_part, stmts_str, count_str = line.rsplit(" ", 2)
            stmts = int(stmts_str)
            if stmts == 0:
                continue
            hits = int(count_str)
            file_part, span = loc_part.split(":", 1)
            if file_part.startswith(prefix):
                file_part = file_part[len(prefix):]
            start_pos, end_pos = span.split(",", 1)
            start_line = int(start_pos.split(".")[0])
            end_line = int(end_pos.split(".")[0])
            line_map = files[file_part]
            for ln in range(start_line, end_line + 1):
                if hits == 0:
                    uncovered[file_part].add(ln)
                    line_map[ln] = 0
                elif ln not in uncovered[file_part]:
                    line_map[ln] = max(line_map.get(ln, 0), hits)
    return files


def write_lcov(files: dict[str, dict[int, int]], out_path: Path) -> tuple[int, int]:
    total_lf = 0
    total_lh = 0
    out_lines: list[str] = []
    for fname in sorted(files):
        line_map = files[fname]
        out_lines.append("TN:")
        out_lines.append(f"SF:{fname}")
        lf = 0
        lh = 0
        for ln in sorted(line_map):
            hits = line_map[ln]
            out_lines.append(f"DA:{ln},{hits}")
            lf += 1
            if hits > 0:
                lh += 1
        out_lines.append(f"LF:{lf}")
        out_lines.append(f"LH:{lh}")
        out_lines.append("end_of_record")
        total_lf += lf
        total_lh += lh
    out_path.write_text("\n".join(out_lines) + "\n", encoding="utf-8")
    return total_lf, total_lh


def main() -> int:
    parser = argparse.ArgumentParser(description="Convert Go coverprofile to LCOV.")
    parser.add_argument("coverprofile", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--module", default="github.com/VoxDroid/krnr")
    parser.add_argument("--min-pct", type=float, default=100.0)
    args = parser.parse_args()

    if not math.isfinite(args.min_pct) or args.min_pct < 0.0 or args.min_pct > 100.0:
        print(f"ERROR: --min-pct must be between 0.0 and 100.0, got {args.min_pct}", file=sys.stderr)
        return 2

    files = parse_go_cover(args.coverprofile, args.module)
    lf, lh = write_lcov(files, args.output)
    if lf == 0:
        print("ERROR: coverprofile contains 0 executable lines", file=sys.stderr)
        return 1

    pct = (lh / lf) * 100.0
    print(f"LCOV coverage: {lh}/{lf} lines ({pct:.2f}%) -> {args.output}")
    if (args.min_pct == 100.0 and lh < lf) or (pct < args.min_pct):
        print(f"ERROR: LCOV coverage {pct:.2f}% is below required {args.min_pct:.2f}%", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
