#!/usr/bin/env python3
"""Independent oracle for ClaimWatch results.

Re-derives the v_from -> v_to diff and per-claim PTP results straight from the
owner's CMS ZIPs, with no code shared with the Go engine, and prints them in a
format comparable to `claimwatch diff` / `claimwatch check`.

It reads licensed files at runtime only. It writes nothing and prints only
counts, claim IDs and results (no code pairs), so its output is safe to log.

Usage:
  python3 -I scripts/oracle.py --data ~/claimwatch-data/ptp --from v322r0 --to v323r0 \
      --claims fixtures/synthetic/clinic-demo.json --clinic config/clinic.example.json
"""
import argparse
import io
import json
import os
import re
import sys
import zipfile

CODE = re.compile(r"^[0-9A-Z]{5}$")


def read_version(directory):
    """Return (rows, col1_ranges). rows: set of (c1, c2, eff, dele, mod)."""
    rows, ranges = set(), []
    for name in sorted(os.listdir(directory)):
        if not name.lower().endswith(".zip"):
            continue
        with zipfile.ZipFile(os.path.join(directory, name)) as z:
            for entry in z.namelist():
                if not entry.lower().endswith(".txt"):
                    continue
                lo = hi = None
                with z.open(entry) as fh:
                    for raw in io.TextIOWrapper(fh, encoding="latin-1"):
                        f = [x.strip() for x in raw.rstrip("\r\n").split("\t")]
                        if len(f) < 6 or not CODE.match(f[0]) or not CODE.match(f[1]):
                            continue
                        lo = f[0] if lo is None or f[0] < lo else lo
                        hi = f[0] if hi is None or f[0] > hi else hi
                        eff = f"{f[3][:4]}-{f[3][4:6]}-{f[3][6:]}"
                        dele = None if f[4] in ("*", "") else f"{f[4][:4]}-{f[4][4:6]}-{f[4][6:]}"
                        rows.add((f[0], f[1], eff, dele, f[5]))
                ranges.append((lo, hi))
    return rows, ranges


def covers(ranges, code):
    return any(lo <= code <= hi for lo, hi in ranges)


def in_prefix(prefixes, code):
    return any(code.startswith(p) for p in prefixes)


DELETION_EXCLUSIVE = False  # sensitivity switch for decision D-012


def active(row, date):
    _, _, eff, dele, mod = row
    if date < eff:
        return False
    if dele is None:
        return True
    if mod == "9" and dele == eff:
        return False
    return date < dele if DELETION_EXCLUSIVE else date <= dele


def evaluate(claim, by_pair, ranges, clinic):
    if claim["payer"] not in clinic["payers_in_scope"]:
        return "not_applicable"
    if claim["setting"] != clinic["setting"] or claim["claim_type"] != clinic["claim_type"]:
        return "not_applicable"
    if not re.match(r"^\d{4}-\d{2}-\d{2}$", claim.get("service_date") or ""):
        return "unknown"
    prefixes = clinic["code_range_filter"]["prefixes"]
    rank = {"no_matching_edit": 0, "unknown": 1, "review": 2, "flag": 3}
    worst, unconfirmed = "no_matching_edit", False
    codes = [l["code"] for l in claim["lines"]]
    for a in codes:
        for b in codes:
            if a == b:
                continue
            rows = by_pair.get((a, b), [])
            if not rows and not ((in_prefix(prefixes, a) or in_prefix(prefixes, b)) and covers(ranges, a)):
                unconfirmed = True
            for r in rows:
                if active(r, claim["service_date"]):
                    out = {"0": "flag", "1": "review"}.get(r[4], "unknown")
                    if rank[out] > rank[worst]:
                        worst = out
                    break
    if unconfirmed and rank[worst] < rank["unknown"]:
        worst = "unknown"
    return worst


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--data", required=True)
    ap.add_argument("--from", dest="v_from", required=True)
    ap.add_argument("--to", dest="v_to", required=True)
    ap.add_argument("--claims", required=True)
    ap.add_argument("--clinic", required=True)
    ap.add_argument("--deletion-exclusive", action="store_true",
                    help="sensitivity check: treat deletion dates as exclusive (the alternative to D-012)")
    args = ap.parse_args()
    global DELETION_EXCLUSIVE
    DELETION_EXCLUSIVE = args.deletion_exclusive
    clinic = json.load(open(args.clinic))
    prefixes = clinic["code_range_filter"]["prefixes"]

    data = os.path.expanduser(args.data)
    a_rows, a_rng = read_version(os.path.join(data, args.v_from))
    b_rows, b_rng = read_version(os.path.join(data, args.v_to))
    print(f"rows read: {args.v_from}={len(a_rows)} unique, {args.v_to}={len(b_rows)} unique")

    def keep(r, rng_a, rng_b):
        return (in_prefix(prefixes, r[0]) or in_prefix(prefixes, r[1])) and covers(rng_a, r[0]) and covers(rng_b, r[0])

    def groups(rows):
        g = {}
        for r in rows:
            if keep(r, a_rng, b_rng):
                g.setdefault(r[:3], set()).add(r)
        return g

    ga, gb = groups(a_rows), groups(b_rows)
    added = sum(len(v) for k, v in gb.items() if k not in ga)
    removed = sum(len(v) for k, v in ga.items() if k not in gb)
    changed = sum(1 for k in gb if k in ga and ga[k] != gb[k])
    print(f"diff {args.v_from}->{args.v_to}: added={added} removed={removed} changed_groups={changed}")

    claims = json.load(open(args.claims))["claims"]
    for label, rows, rng in ((args.v_from, a_rows, a_rng), (args.v_to, b_rows, b_rng)):
        by_pair = {}
        for r in rows:
            if in_prefix(prefixes, r[0]) or in_prefix(prefixes, r[1]):
                by_pair.setdefault((r[0], r[1]), []).append(r)
        for lst in by_pair.values():
            lst.sort(key=lambda r: r[2], reverse=True)
        for c in sorted(claims, key=lambda c: c["id"]):
            print(f"claim {label} {c['id']} {evaluate(c, by_pair, rng, clinic)}")


if __name__ == "__main__":
    sys.exit(main())
