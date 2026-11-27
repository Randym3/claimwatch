#!/bin/sh
# Compare the independent Python oracle with the Go engine on real PTP data.
# Usage: scripts/verify_real.sh PTP_DATA_DIR BIN [oracle flags...]
# Prints counts and claim IDs only (no licensed code pairs). Exits 1 on mismatch.
set -eu

data="$1"
bin="$2"
shift 2

work=$(mktemp -d "${TMPDIR:-/tmp}/claimwatch-verify.XXXXXX")
trap 'rm -r -- "$work"' EXIT

python3 -I scripts/oracle.py --data "$data" --from v322r0 --to v323r0 \
  --claims fixtures/synthetic/clinic-demo.json --clinic config/clinic.example.json "$@" > "$work/oracle.txt"
grep -v '^claim' "$work/oracle.txt"
grep '^claim' "$work/oracle.txt" | awk '{print $2, $3, $4}' | sort > "$work/oracle_claims.txt"

for v in v322r0 v323r0; do
  "./$bin" check --set clinic-demo --version "$v" | awk -v v="$v" '/^SYN-/ {print v, $1, $2}'
done | sort > "$work/engine_claims.txt"

echo "engine diff: $("./$bin" diff --from v322r0 --to v323r0 --examples 1 | python3 -I -c 'import json,sys; print(json.load(sys.stdin)["counts"])')"

if diff "$work/engine_claims.txt" "$work/oracle_claims.txt"; then
  echo "PASS: $(wc -l < "$work/engine_claims.txt" | tr -d ' ') per-claim results identical"
else
  echo "FAIL: engine and oracle disagree"
  exit 1
fi
