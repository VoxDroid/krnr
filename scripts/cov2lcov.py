#!/usr/bin/env python3
"""Convert a Go coverprofile into full LCOV format (DA/LF/LH lines,
BRDA/BRF/BRH branches, FN/FNDA/FNF/FNH functions, and basic-block regions)
and enforce minimum coverage thresholds across all four metrics.

Usage:
    python3 scripts/cov2lcov.py coverage.out coverage.lcov [--min-pct 100.0]
"""

import argparse
import math
import subprocess
import sys
from collections import defaultdict
from pathlib import Path


def parse_go_cover(
    cover_path: Path, module_prefix: str
) -> tuple[dict[str, dict[int, int]], dict[str, list[tuple[int, int, int]]], int, int]:
    """Parse Go coverprofile blocks into per-file line hits and branch/region records."""
    prefix = module_prefix.rstrip("/") + "/"
    files: dict[str, dict[int, int]] = defaultdict(dict)
    uncovered: dict[str, set[int]] = defaultdict(set)
    branches: dict[str, list[tuple[int, int, int]]] = defaultdict(list)
    total_regions = 0
    covered_regions = 0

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

            total_regions += 1
            if hits > 0:
                covered_regions += 1
            branches[file_part].append((start_line, len(branches[file_part]), hits))

            line_map = files[file_part]
            for ln in range(start_line, end_line + 1):
                if hits == 0:
                    uncovered[file_part].add(ln)
                    line_map[ln] = 0
                elif ln not in uncovered[file_part]:
                    line_map[ln] = max(line_map.get(ln, 0), hits)
    return files, branches, total_regions, covered_regions


def parse_go_funcs(cover_path: Path, module_prefix: str) -> dict[str, list[tuple[int, str, float]]]:
    """Parse per-function coverage using `go tool cover -func`."""
    prefix = module_prefix.rstrip("/") + "/"
    res = subprocess.run(
        ["go", "tool", "cover", f"-func={cover_path}"],
        check=True,
        capture_output=True,
        text=True,
    )
    funcs: dict[str, list[tuple[int, str, float]]] = defaultdict(list)
    for raw in res.stdout.splitlines():
        line = raw.strip()
        if not line or line.startswith("total:"):
            continue
        parts = line.split()
        if len(parts) < 3:
            continue
        loc, func_name, pct_str = parts[0], parts[1], parts[-1]
        if ":" not in loc:
            continue
        file_part, ln_str = loc.rstrip(":").rsplit(":", 1)
        if file_part.startswith(prefix):
            file_part = file_part[len(prefix):]
        pct = float(pct_str.rstrip("%"))
        funcs[file_part].append((int(ln_str), func_name, pct))
    return funcs


def write_lcov(
    files: dict[str, dict[int, int]],
    branches: dict[str, list[tuple[int, int, int]]],
    funcs: dict[str, list[tuple[int, str, float]]],
    out_path: Path,
) -> tuple[int, int, int, int, int, int]:
    total_lf = total_lh = 0
    total_brf = total_brh = 0
    total_fnf = total_fnh = 0
    out_lines: list[str] = []

    all_files = sorted(set(files) | set(branches) | set(funcs))
    for fname in all_files:
        out_lines.append("TN:")
        out_lines.append(f"SF:{fname}")

        fn_list = funcs.get(fname, [])
        for ln, fn_name, _ in fn_list:
            out_lines.append(f"FN:{ln},{fn_name}")
        fnh = 0
        for _, fn_name, pct in fn_list:
            hit = 1 if pct > 0.0 else 0
            if pct == 100.0:
                fnh += 1
            out_lines.append(f"FNDA:{hit},{fn_name}")
        fnf = len(fn_list)
        out_lines.append(f"FNF:{fnf}")
        out_lines.append(f"FNH:{fnh}")
        total_fnf += fnf
        total_fnh += fnh

        br_list = branches.get(fname, [])
        brh = 0
        for ln, idx, hits in br_list:
            out_lines.append(f"BRDA:{ln},0,{idx},{hits}")
            if hits > 0:
                brh += 1
        brf = len(br_list)
        out_lines.append(f"BRF:{brf}")
        out_lines.append(f"BRH:{brh}")
        total_brf += brf
        total_brh += brh

        line_map = files.get(fname, {})
        lf = lh = 0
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
    return total_lf, total_lh, total_brf, total_brh, total_fnf, total_fnh


def main() -> int:
    parser = argparse.ArgumentParser(description="Convert Go coverprofile to full LCOV.")
    parser.add_argument("coverprofile", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--module", default="github.com/VoxDroid/krnr")
    parser.add_argument("--min-pct", type=float, default=100.0)
    args = parser.parse_args()

    if not math.isfinite(args.min_pct) or args.min_pct < 0.0 or args.min_pct > 100.0:
        print(f"ERROR: --min-pct must be between 0.0 and 100.0, got {args.min_pct}", file=sys.stderr)
        return 2

    files, branches, total_regions, covered_regions = parse_go_cover(args.coverprofile, args.module)
    funcs = parse_go_funcs(args.coverprofile, args.module)
    lf, lh, brf, brh, fnf, fnh = write_lcov(files, branches, funcs, args.output)
    if lf == 0 or brf == 0 or total_regions == 0 or fnf == 0:
        print("ERROR: coverprofile contains empty coverage sections", file=sys.stderr)
        return 1

    metrics = [
        ("Lines", lh, lf),
        ("Branches", brh, brf),
        ("Regions", covered_regions, total_regions),
        ("Functions", fnh, fnf),
    ]
    failed = False
    for label, hit, total in metrics:
        pct = (hit / total) * 100.0
        print(f"LCOV {label}: {hit}/{total} ({pct:.2f}%)")
        if (args.min_pct == 100.0 and hit < total) or (pct < args.min_pct):
            print(f"ERROR: {label} coverage {pct:.2f}% is below required {args.min_pct:.2f}%", file=sys.stderr)
            failed = True
    print(f"LCOV written -> {args.output}")
    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(main())
