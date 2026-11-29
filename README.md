# ClaimWatch

**An AI agent that watches Medicare billing-rule changes and hands your engineering team an evidence-backed ticket before they take effect.**

Built for [Hacksgiving 2026](https://fly.io/hacksgiving/). It runs on a Fly.io Sprite, with Claude Code as the agent, custom Go MCP tools, and two Sprites connectors (TypeSafe AI's Jev and GitHub).

> **Synthetic data only.** The clinic and every claim are fictional. ClaimWatch is designed with PHI isolation in mind. It is not a HIPAA compliance claim, and its results are rule-edit simulations, not payment, coverage or coding determinations.

## The problem

Every quarter, CMS publishes a new version of the **NCCI procedure-to-procedure (PTP) edits**: over a million rules saying which pairs of billing codes shouldn't be billed together on the same day. Claim-checking software has to be updated **before each effective date**. If a team misses an update, claims go out with errors the system should have caught, and nobody notices until the denials arrive.

Doing this by hand means spotting the CMS notice, downloading the files, working out what changed, judging whether it affects your practice, and writing a ticket. ClaimWatch automates that chain and keeps a human in charge of the final step.

## What happened in the live run (2026-11-28)

The owner gave Claude Code one plain-English request inside the Sprite. Claude chose and called the tools on its own:

| Step | Result |
|---|---|
| **Scope** | Fictional family practice; Medicare fee-for-service; practitioner PTP edits only |
| **Evidence** | Fetched CMS transmittal [R13946CP](https://www.cms.gov/medicare/regulations-guidance/transmittals/2026-transmittals/r13946cp): **PTP v33.0, effective 2027-01-01**. Issued 2026-09-17, implementation 2027-01-04. Page SHA-256 `1965adae…` |
| **Triage (live Jev)** | `jev-1.14.0` via the Sprites TypeSafe connector: PTP change (confidence 1.0), relevant to the clinic P=0.97, needs engineering review P=0.94, enough detail to know which codes change P=0.04 |
| **Unknown, stated plainly** | v33.0's data files aren't published yet, so its code-level impact is **unknown**. Jev's 0.04 agrees |
| **Real diff as a worked example** | Last two published versions, v32.2 → v32.3 (real CMS files): **2,050 edits added** touching the clinic's code range, all effective 2026-10-01. Nearly all (2,044) involve new 091xx–094xx procedure codes, and 855 of those pair a new code with code families the clinic already bills (office visits, preventive care, ECG, blood draws, injections). None removed |
| **Simulation** | 31 synthetic claims, old rules vs new: **1 changed**. `SYN-CLM-0031` (a new procedure billed with an office visit) goes from `no_matching_edit` to `review`. A system still on the old rules would have let it through silently |
| **Proposal** | A draft with evidence, unknowns, simulated results and 5 engineering tasks. The owner reviewed it, confirmed the digest, and published it as **[issue #1](https://github.com/Randym3/claimwatch/issues/1)** through the Sprites GitHub connector |

The first draft in that run said "4 claims unknown because of a missing table" when it was really 3 plus 1 with no date. The agent flagged its own unsupported lines, and the owner published a corrected draft. Both versions are recorded in [docs/DECISIONS.md](docs/DECISIONS.md) (D-027).

## How it works

```mermaid
flowchart LR
  O[Owner] -->|plain-English request| C[Claude Code in a Fly Sprite]
  C -->|MCP stdio| T[ClaimWatch Go tools]
  T -->|allowlisted fetch| CMS[CMS.gov]
  T -->|Sprites connector| J[Jev / TypeSafe AI]
  T --> DB[(SQLite: CMS rule versions,<br/>synthetic claims, drafts)]
  T -->|draft + SHA-256 digest| P[Local proposal]
  O -->|reviews, types ID to confirm| CLI[Owner-only publish CLI]
  P --> CLI
  CLI -->|Sprites connector| GH[GitHub issue]
```

**Claude decides; Go computes.** The model picks tools, reads results, notices what's missing and writes the proposal. The deterministic work (fetching, hashing, parsing a million rows, diffing and simulating) is plain Go code, so the numbers are exact and repeatable.

| MCP tool | What it does |
|---|---|
| `get_clinic_profile` | Fictional clinic scope, allowlisted sources, imported rule versions |
| `fetch_official_source` | Fetches one allowlisted CMS page **by ID, never by URL**. Stores the SHA-256 and the publication, effective and implementation dates as separate fields |
| `classify_update` | Jev triage of the public text: typed yes/no and multiple-choice questions with probabilities. Cached by content hash |
| `diff_rule_versions` | Added, removed and changed edits between two imported CMS versions |
| `simulate_claims` | Runs synthetic claims against both versions: `flag` / `review` / `no_matching_edit` / `not_applicable` / `unknown` |
| `create_proposal` | Saves a **local** draft. Evidence sections are generated from stored records, not model text |

There is deliberately **no tool that publishes**. `claimwatch proposal publish ID --digest SHA256` is an owner-only CLI command. It requires the exact digest and an interactive confirmation, creates at most one issue per proposal, and won't retry if the outcome is unclear.

## How we know the results are right

See [docs/EVALUATION.md](docs/EVALUATION.md). In short:

- **Nothing lost on import:** the row counts match the record counts CMS publishes for each table, with 0 rows rejected.
- **An independent check:** `scripts/oracle.py` re-derives the diff and every per-claim result straight from the raw CMS ZIPs, sharing no code with the Go engine. `make verify-real` → **PASS: 2,050 / 0 / 0 and 62/62 per-claim results identical**, both on the Mac and on the Sprite.
- **Sensitivity to an open assumption:** flipping the one unverified rule (how deletion dates are read) changes 0 of 62 results.
- **39 test functions** (many with several cases each) cover the billing logic: modifier indicator 1 is always `review`, never a pass; effective and deletion-date edges; rows repeated across periods; table-boundary shifts; and the approval safeguards.

These checks were real: comparing the engine against the raw CMS files caught four bugs that unit tests on made-up data had missed (deletion-date meaning, repeated pairs, a filter that missed every real change, and shifted table boundaries). Each is written up in [docs/DECISIONS.md](docs/DECISIONS.md).

## Running it

Requires Go 1.27+.

```bash
make test            # gofmt, vet, all unit tests (offline)
make build           # ./bin/claimwatch
make demo-offline    # end-to-end on fictional rule fixtures, no downloads needed
```

**With real CMS data:** download the Medicare *practitioner* PTP tables yourself from [CMS](https://www.cms.gov/medicare/coding-billing/national-correct-coding-initiative-ncci-edits/medicare-ncci-procedure-procedure-ptp-edits). You must accept the AMA license; ClaimWatch never does this for you. Put them in `~/claimwatch-data/ptp/<version>/`, then:

```bash
./bin/claimwatch init --demo
./bin/claimwatch import-ptp --file ~/claimwatch-data/ptp/v322r0 --version v322r0
./bin/claimwatch import-ptp --file ~/claimwatch-data/ptp/v323r0 --version v323r0
make verify-real
claude               # .mcp.json registers ./bin/claimwatch mcp; ask it to investigate
```

**On a Sprite with live connectors:** add the GitHub and TypeSafeAI connectors in the Fly dashboard, limited to your Sprite. Then set these variables (none are secrets; the gateway attaches credentials):

| Variable | Value |
|---|---|
| `CLAIMWATCH_JEV` | `live` (default `mock`, clearly labeled as such) |
| `CLAIMWATCH_JEV_BASE_URL` | `https://api.sprites.dev/v1/gateway/typesafe/<connection_id>` |
| `CLAIMWATCH_GITHUB_REPO` | `owner/name` |
| `CLAIMWATCH_GITHUB_GATEWAY_URL` | `https://api.sprites.dev/v1/gateway/github/<connection_id>` |

`curl -s https://api.sprites.dev/v1/gateway/list` from inside the Sprite shows your connection IDs.

### Use it from your phone

You don't have to sit at a terminal. Claude Code's [Remote Control](https://code.claude.com/docs/en/remote-control) makes the Claude session on the Sprite show up in the Claude phone app (Code tab):

```bash
sprite exec -s claimwatch-hacksgiving --tty -- bash -lc 'cd ~/claimwatch && . ~/claimwatch.env && claude --remote-control "ClaimWatch"'
```

If you're already inside `sprite console`, skip `sprite exec` and run `cd ~/claimwatch && . ~/claimwatch.env && claude --remote-control "ClaimWatch"` directly. Never run the `sprite` CLI *inside* the Sprite: it logs in to Fly and stores a Fly token on the Sprite's disk.

Answer `y` to "Enable Remote Control?", then open the **ClaimWatch** session in the app and ask in plain English. It's the same session, the same 6 tools and the same rules. This needs a claude.ai login; API keys don't work for Remote Control.

- **Keep that terminal open.** A Sprite pauses about 30 seconds after the last activity, and a paused Sprite can't hear the phone. The running `--tty` session counts as activity.
- **Publishing still happens at a terminal.** From the phone you can investigate and draft. `proposal publish` stays denied to the agent, so the owner runs it in `sprite console`.
- We chose this over a Discord or Telegram bot because that bot's token would live on the Sprite's disk, and its chat replies would mean the agent sends messages. Both break project rules ([D-030](docs/DECISIONS.md)).

## Honest limits

- **Only practitioner PTP edits.** Not MUE, coverage, payer contracts or documentation review. A code being "in range" doesn't mean it's covered or payable.
- **Partial tables.** The live run imported 2 of the 4 practitioner tables (f1 and f4). Pairs outside them come back `unknown`, never a false "no edit".
- **One inferred rule.** Deletion dates are read as the last day an edit applies, based on patterns in the CMS files. This is not yet confirmed against CMS documentation, though it changes no current result.
- **Soft approval boundary.** The agent and the publish CLI share one Sprite and one OS user. The GitHub connector's OAuth scope is broader than one repo, because the dashboard has no per-path limit, so access is restricted by Sprite name instead. See [SECURITY.md](SECURITY.md).
- **Jev's numbers are model probabilities,** not verified accuracy. They inform the triage and never change rule results.

## Data and licensing

- CMS PTP files contain AMA CPT content. **No CMS file and no row derived from one is in this repo.** Public outputs show only code *families* (for example `992xx`), counts and file hashes.
- The fixtures here are synthetic claims (`SYN-` IDs, no patient fields) and fictional rule rows that use invented `FX` codes.

## Repo map

```text
cmd/claimwatch/      owner CLI + `mcp` server
internal/ptp/        CMS PTP file parser (multi-table ZIPs, size and path-traversal caps)
internal/rules/      versioned rule rows, diff, effective/deletion logic
internal/claims/     synthetic-claim gate + simulator
internal/source/     allowlisted CMS fetcher
internal/classify/   Jev adapter (mock / live via the Sprites gateway)
internal/proposal/   local drafts + digest
internal/github/     owner-only issue publisher via the Sprites gateway
scripts/oracle.py    independent re-check from raw CMS files
docs/                STATUS, HANDOFF, DECISIONS, AUDIT_LOG, EVALUATION
```

Project history, decisions and every external action are logged in [docs/](docs/). Built with [Claude Code](https://claude.com/claude-code).

## License

The ClaimWatch code is released under the [MIT License](LICENSE). This license covers the code only. CMS NCCI files and the AMA CPT content in them are **not** part of this repo and carry their own license terms, which each user must accept directly with CMS.
