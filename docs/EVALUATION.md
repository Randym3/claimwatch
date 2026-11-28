# How ClaimWatch results are evaluated

ClaimWatch makes no payment predictions, so there's no "was the claim paid?" ground truth to score against. What can be checked is narrower and exact: **does the engine apply the CMS PTP tables faithfully to the synthetic claims?** Five layers check that, from the cheapest to the strongest.

| # | Check | What it proves | How to run | Last result |
|---|---|---|---|---|
| 1 | Unit tests (39 test functions, many table-driven) on fictional FX data | The engine follows its stated rules: indicator 0/1/9, effective and deletion boundaries, multi-period pairs, coverage → `unknown`, table-boundary shifts, digest, publish guards, the synthetic-only gate | `make test` | green, 2026-11-27 |
| 2 | Import completeness | The parser read every row. The row counts must equal the record counts CMS prints in each download link, with 0 rows rejected | `claimwatch import-ptp …` output vs the CMS link text | v32.2 1,283,264 = 675,037 + 608,227 ✅, v32.3 1,287,696 = 675,157 + 612,539 ✅. The oracle finds 1 fully identical duplicate row per version, outside the clinic filter, so it's never imported |
| 3 | **Independent oracle** | A separate Python implementation that reads the raw ZIPs, shares no code with Go, and must reproduce the diff and **every** per-claim result | `make verify-real` | diff 2,050 / 0 / 0 matches; 62/62 claim results identical, 2026-11-27 |
| 4 | Sensitivity to open assumptions | Whether an unverified rule (D-012, deletion dates) could change any result | `make verify-real ORACLE_FLAGS=--deletion-exclusive` | 0 of 62 results change |
| 5 | Determinism | The same inputs give the same digest | compare `determinism_digest` across runs | stable (SIM-159bc7ea2fc3) |

## What this does NOT prove

- **That our reading of CMS semantics is right.** The oracle and the engine share the same *interpretation* (indicator 1 = review, deletion dates inclusive, indicator-9 rows with effective = deletion never in effect). Layer 3 catches implementation bugs, not wrong interpretations. Layer 4 shows the deletion-date question doesn't affect the current claims. D-012 is still marked needs-verification.
- **Coverage outside the imported tables.** Only f1 + f4 are imported. Pairs whose column 1 falls in f2/f3 return `unknown` by design (3 claims).
- **Real-world billing outcomes.** PTP edits are one rule family. MUE, coverage, payer policy and documentation are out of scope. Results are simulations on synthetic claims.
- **Triage quality.** Mock triage is a keyword heuristic. Live Jev answers are model probabilities, not verified accuracy, and they never change rule results.

## When to re-run

- After any change to the parser, rules, simulator, clinic prefixes or fixtures: run `make test`, then `make verify-real`.
- After importing on the Sprite: run `make verify-real` there and record the result in STATUS "Live evidence".
- Before publishing a proposal: the oracle must match the engine.
