# Handoff for the next agent

Read this first if you're picking up ClaimWatch in a new session. Then read, in order: `CLAUDE.md` (hard rules), `MVP_OVERRIDES.md` (scope), `docs/STATUS.md` (live state), `docs/DECISIONS.md` (why things are the way they are), `docs/AUDIT_LOG.md` (what has touched the outside world) and `docs/EVALUATION.md` (how results are checked).

## What this is

ClaimWatch is a Hacksgiving 2026 entry, due **before midnight PST on Sun Nov 29**, with the owner's target of **6pm**. Claude Code is the reasoning agent. A Go MCP server (`./bin/claimwatch mcp`) provides 6 deterministic tools. The qualifying minimum is ClaimWatch running on one real Fly.io Sprite plus one real Sprites connector call: the owner-approved GitHub issue.

## Keep these files current as you work

| File | What goes in it | Rule |
|---|---|---|
| `docs/STATUS.md` | Current state: done, next, blockers, live evidence | Edit freely to match reality |
| `docs/DECISIONS.md` | One entry per decision, with evidence | Append only. Supersede, don't rewrite |
| `docs/AUDIT_LOG.md` | Network, account, license, git-remote and billing actions, plus anything blocked or refused | Append only, UTC, no secrets |
| `docs/HANDOFF.md` | This file: orientation and the remaining checklist | Update the checklist when an item finishes |

## Repo map

```text
cmd/claimwatch/        owner CLI + `mcp` subcommand
config/                fictional clinic profile + CMS URL allowlist (embedded)
fixtures/              31 synthetic clinic claims, 10 fictional claims, FX rule fixtures
internal/ptp/          CMS PTP TXT/ZIP parser (multi-file, CRLF, size and traversal caps)
internal/rules/        versioned rule rows, diff, active-date logic
internal/claims/       synthetic claim gate + simulator
internal/source/       allowlisted fetcher, date extraction
internal/classify/     Jev adapter (mock / live via Sprites gateway)
internal/proposal/     local draft + digest
internal/github/       owner-only issue publisher via Sprites gateway
internal/mcpserver/    the 6 MCP tools
```

## How to run (local)

```bash
make test && make build
./bin/claimwatch init --demo
./bin/claimwatch import-ptp --file ~/claimwatch-data/ptp/v322r0 --version v322r0 --replace
./bin/claimwatch import-ptp --file ~/claimwatch-data/ptp/v323r0 --version v323r0 --replace
./bin/claimwatch status
./bin/claimwatch check --set clinic-demo --version v323r0
```

Then start `claude` in the repo, run `/mcp` to see `claimwatch`, and paste the demo prompt from MVP_OVERRIDES §7.

## Current state (2026-11-27 evening)

- **Done and verified locally:** all 6 tools, owner CLI, real CMS fetch of R13946CP, real v32.2/v32.3 import, diff (2,050 added), simulation (SYN-CLM-0031 `no_matching_edit` → `review`), `make test` green, pushed to private `Randym3/claimwatch` `master`.
- **Built but never run live:** the Jev live adapter and the GitHub publisher. Both are tested only against local stubs. The Sprites gateway rejects calls from outside a Sprite.
- **Local Claude-driven demo:** done 2026-11-27 (mock Jev), draft PROP-bac7c7739523.
- **Sprite ready (2026-11-27):** repo, data, imports and verify-real all done; connectors live; `~/claimwatch.env` holds the live settings.
- **Qualifying run done (2026-11-28 00:12Z):** live Jev triage + GitHub issue #1 from the Sprite.
- **Not started:** the video, README polish, making the repo public, social post, submission, cleanup.
- **Sprite repo copy:** at 279af6f plus uncommitted doc edits by the Sprite session. The Mac copy is canonical: re-bundle and run `git checkout -- docs/ && git pull` from the bundle on the Sprite before any further work there.

## Remaining checklist

### Fri Nov 27 (owner)
- [x] Jev overage check: prepaid, no overage possible (owner, 2026-11-27)
- [x] Run the local Claude-driven demo (agent, 2026-11-27): draft PROP-bac7c7739523
- [x] Owner reviewed that draft. Do not publish it (see STATUS)
- [ ] Optional: record the Sprites rates in STATUS

### Sat Nov 28: qualifying day (protect it)
- [x] Sprite CLI installed (2026-11-03) and Sprite `claimwatch-hacksgiving` created in org `randy-meneses` (2026-11-27 ~23:43Z). Run commands with `sprite exec --no-stdin -s claimwatch-hacksgiving -- …` or `sprite console -s claimwatch-hacksgiving`
- [x] Connectors added 2026-11-27: GitHub (OAuth, scopes repo + read:org; the dashboard has no path rules, see SECURITY.md) and TypeSafeAI (owner pasted the key). Both limited to name prefix `claimwatch-hacksgiving`. Gateway URLs are in STATUS
- [x] Repo on the Sprite at `/home/sprite/claimwatch` (cloned from a git bundle; the repo is private and the Sprite has no git login). `make build && make test` green. To update it: commit locally, re-bundle, `sprite file push`, then `git pull` from the bundle on the Sprite
- [x] PTP ZIPs copied Mac → Sprite with `sprite file push` (not a CMS download). SHA-256 match STATUS
- [x] `init --demo`, both imports, `make verify-real` PASS on the Sprite (2,050; 62/62)
- [x] Gateway URLs discovered (in STATUS). Set them in the Sprite shell before the run: `CLAIMWATCH_JEV=live`, `CLAIMWATCH_JEV_BASE_URL`, `CLAIMWATCH_GITHUB_REPO=Randym3/claimwatch`, `CLAIMWATCH_GITHUB_GATEWAY_URL`
- [x] Demo prompt run in Claude inside the Sprite (2026-11-28 00:04Z): 1 live Jev call (jev-1.14.0); corrected draft PROP-051b6d2051ef. To re-run: `sprite console -s claimwatch-hacksgiving`, `cd ~/claimwatch && . ~/claimwatch.env && claude`
- [x] Owner published PROP-051b6d2051ef → **https://github.com/Randym3/claimwatch/issues/1** (2026-11-28 00:12:38Z). **Qualifying moment done.** Owner: screenshot the issue
- [x] Live evidence recorded in STATUS and AUDIT_LOG

### Sun Nov 29
- [x] README rewritten with the live-run results (2026-11-28; every number checked against tool output; owner review pending)
- [x] LICENSE: MIT (owner choice, 2026-11-28)
- [x] Final secret scan of all history (2026-11-28): no secrets or data files. History rewritten to remove connector IDs, one named code pair and the personal email (D-029); force-pushed
- [x] Repo made public by the owner (2026-11-28 20:38Z). Checked logged out: repo page and issue #1 load; GitHub detects the MIT license
- [x] Phone access documented (README "Use it from your phone", D-030)
- [x] Remote Control session started on the Sprite and reached from the phone (2026-11-29 ~04:45Z); claimwatch MCP connected
- [ ] Owner: run the demo prompt from the phone while screen-recording (see `docs/DEMO.md`)
- [ ] Record the 2–3 min video by 2pm. Post it tagging @flydotio
- [ ] Submit the Google Form by 6pm PST (code link, demo link, 1–2 sentences, mentioning only what worked)
- [ ] After submitting: export anything worth keeping, then the owner runs `sprite destroy` (check the exact name), removes both Fly connectors, and revokes the Fly GitHub app if no longer used. Check the Fly bill on Dec 1

### Stretch (only after the Saturday demo works)
- [ ] Import the f2 tables (covers 36415 venipuncture as column 1, turning 3 `unknown` claims into real results)
- [ ] Verify D-012 (deletion-date semantics) against CMS NCCI documentation
- [ ] Slack notification via the first-party connector (Sunday at the earliest)

## Gotchas

- Licensed CMS files and derived rows live **only** in `~/claimwatch-data`. The CLI refuses data dirs or import files inside a git checkout.
- Never run `proposal publish` yourself. It's denied in `.claude/settings.json` and reserved for the owner.
- A schema change requires deleting `~/claimwatch-data/claimwatch.db*` and re-running `init --demo` plus both imports. Only migrations that add columns are automatic.
- Mock Jev output is labeled MOCK. Never describe it as a live classification.
- Every number or proportion in a proposal must come from a tool result in that run. A local draft once said "most" when the real share was 41%.
- Facts for the Sprite run's proposal: of 2,050 added edits, 2,044 involve new 091xx–094xx codes, and 855 pair a new code with a family the clinic already bills.
- Cut order if behind: Slack, then Jev, then polish. Never cut the Sprite plus GitHub issue.
