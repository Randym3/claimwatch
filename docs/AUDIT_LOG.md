# Audit log

A chronological record of actions that touch the network, accounts, licensed data, git remotes or billing, plus blocked or refused actions. **Append only.** Times are UTC. `~` means approximate. No secrets, tokens or PHI go in this file.

Actors: `owner` (Randy), `agent` (Claude Code in this repo).

| When (UTC) | Actor | Action | Target | Outcome / evidence |
|---|---|---|---|---|
| 2026-11-27 ~20:50 | agent | Read public page | https://fly.io/hacksgiving/ | Rules noted in D-002 and STATUS |
| 2026-11-27 ~20:55 | agent | `brew install go` | local Mac | go1.27.4 darwin/arm64 |
| 2026-11-27 21:01 | agent | `git init`, commit "Starter kit" | local repo | 38b509c |
| 2026-11-27 21:01 | agent | Create private data dir | `~/claimwatch-data/ptp/` | created |
| 2026-11-27 ~21:02 | agent | Download Go modules | proxy.golang.org | go-sdk v1.8.0, modernc sqlite v1.63.0 (go.sum) |
| 2026-11-27 ~21:10 | agent | Read public docs | fly.io/sprites/jev, docs.typesafe.ai, docs.fly.io connectors | Jev schema used in D-009 |
| 2026-11-27 21:15 | agent | Fetch allowlisted source (1st) | cms-r13946cp | sha256 1965adae1eb5…, dates not extracted (bug, fixed) |
| 2026-11-27 21:16 | agent | Fetch allowlisted source (2nd, after date fix) | cms-r13946cp | same hash, dates 2026-09-17 / 2027-01-01 / 2027-01-04 |
| 2026-11-27 ~21:20 | agent | Run `proposal publish` with a bad digest (test) | owner-only CLI | **Blocked** by `.claude/settings.json` deny rule, as designed |
| 2026-11-27 ~22:05 | agent | Read public page (metadata only, no license page) | CMS PTP landing page | listed v322r0/v323r0 file links |
| 2026-11-27 ~22:10 | agent | Refused to download PTP files | CMS license-gated ZIPs | CLAUDE.md rule 5. Owner downloads |
| 2026-11-27 ~22:14 | owner | Accepted AMA license, downloaded 4 ZIPs | v322r0 f1+f4, v323r0 f1+f4 | owner placed them in the repo folder |
| 2026-11-27 ~22:17 | agent | Moved licensed ZIPs out of the repo | → `~/claimwatch-data/ptp/v322r0/`, `v323r0/` | not tracked by git (`*.zip` ignored). SHA-256 in DECISIONS D-013/STATUS |
| 2026-11-27 22:24 | agent | Rebuilt local demo DB (schema change) | `~/claimwatch-data/claimwatch.db` | local demo data only |
| 2026-11-27 22:25 | agent | Fetch allowlisted source (3rd, after DB rebuild) | cms-r13946cp | same hash 1965adae1eb5… |
| 2026-11-27 22:25 | agent | Create local draft proposal | PROP-d6ece0c6c810 | draft, placeholder repo, not published |
| 2026-11-27 22:27 | agent | Import CMS PTP | v322r0, v323r0 | 0 rejected, 0 duplicates (D-014) |
| 2026-11-27 ~22:35 | agent | `rm` of temp files via shell variable | scratchpad | **Blocked** by safety check; re-run with a `${S:?}` guard |
| 2026-11-27 ~22:45 | owner | Billing self-check | Fly / Claude / Jev dashboards | Fly personal $492, no expiry; Claude extra usage off; Jev $4 |
| 2026-11-27 23:06 | agent | Commit (owner asked) | branch `mvp-local-build` | a1fa202. Secret scan clean |
| 2026-11-27 ~23:08 | agent | `gh repo create claimwatch --private` (owner asked) | github.com/Randym3/claimwatch | private, Issues on |
| 2026-11-27 23:09 | agent | Commit, fast-forward `master`, `git push -u origin master` (owner asked) | Randym3/claimwatch | 32376f4 pushed. No data or secret files tracked |
| 2026-11-27 23:15 | agent | Added decision, audit and handoff logs; CLAUDE.md rule to keep them current (owner asked) | docs/ | local commit |
| 2026-11-27 ~23:18 | agent | `git push` (owner asked) | Randym3/claimwatch master | b301412 pushed. No data or secret files tracked |
| 2026-11-27 ~23:25 | owner | Jev billing check | console.typesafe.ai | prepaid, no overage possible |
| 2026-11-27 ~23:26 | agent | Demo run: `get_clinic_profile` via MCP | local | jev_mode=mock, target repo placeholder |
| 2026-11-27 ~23:26 | agent | Fetch allowlisted source (4th) | cms-r13946cp | same hash 1965adae1eb5…, already_known |
| 2026-11-27 23:27 | agent | Fetch allowlisted source (5th) | cms-r13829cp | sha256 39136f0363d8…, dates 2026-06-30 / 2026-10-01 / 2026-10-05, matching the allowlist metadata |
| 2026-11-27 23:27 | agent | `classify_update` ×2 | source versions 1, 2 | MOCK (no Jev call, no cost) |
| 2026-11-27 ~23:28 | agent | Diff + simulate via MCP | v322r0 → v323r0, clinic-demo | 2,050 added; SIM-159bc7ea2fc3: SYN-CLM-0031 no_matching_edit → review |
| 2026-11-27 ~23:28 | agent | `create_proposal` (local draft) | PROP-bac7c7739523 | digest bbbcd274d265…, placeholder repo, not published |
| 2026-11-27 ~23:45 | agent | Independent oracle vs engine (local, reads licensed ZIPs, prints counts only) | v322r0, v323r0 | PASS: diff 2050/0/0, 62/62 claim results identical; deletion-exclusive variant also PASS |
| 2026-11-27 ~23:47 | agent | Commit + `git push` (owner asked: push if evaluation is solid) | Randym3/claimwatch master | see git log |
| 2026-11-27 ~23:55 | owner | Reviewed local draft PROP-bac7c7739523 | proposal show | retired, never to be published (D-023) |
| 2026-11-27 ~23:57 | agent | Commit + `git push` (owner asked) | Randym3/claimwatch master | review fixes, skill rule |

## Counters (keep current)

| Metered or external call | Count so far | Limit |
|---|---|---|
| Live Jev calls | 0 | 3 per UTC day (D-018) |
| GitHub issue creations | 0 | 1 per approved proposal |
| CMS allowlisted fetches | 5 | 8 per investigation (spec guardrail) |
| Sprites created | 0 | 1 total |
