# Audit log

A chronological record of actions that touch the network, accounts, licensed data, git remotes or billing, plus blocked or refused actions. **Append only.** Times are UTC. `~` means approximate. No secrets, tokens or PHI go in this file.

Actors: `owner` (Randy), `agent` (Claude Code in this repo).

| When (UTC) | Actor | Action | Target | Outcome / evidence |
|---|---|---|---|---|
| 2026-11-27 ~20:50 | agent | Read public page | https://fly.io/hacksgiving/ | Rules noted in D-002 and STATUS |
| 2026-11-27 ~20:55 | agent | `brew install go` | local Mac | go1.27.4 darwin/arm64 |
| 2026-11-27 21:01 | agent | `git init`, commit "Starter kit" | local repo | 3a16088 |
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
| 2026-11-27 23:06 | agent | Commit (owner asked) | branch `mvp-local-build` | 65396d0. Secret scan clean |
| 2026-11-27 ~23:08 | agent | `gh repo create claimwatch --private` (owner asked) | github.com/Randym3/claimwatch | private, Issues on |
| 2026-11-27 23:09 | agent | Commit, fast-forward `master`, `git push -u origin master` (owner asked) | Randym3/claimwatch | 3b36876 pushed. No data or secret files tracked |
| 2026-11-27 23:15 | agent | Added decision, audit and handoff logs; CLAUDE.md rule to keep them current (owner asked) | docs/ | local commit |
| 2026-11-27 ~23:18 | agent | `git push` (owner asked) | Randym3/claimwatch master | 889fd3d pushed. No data or secret files tracked |
| 2026-11-27 ~23:25 | owner | Jev billing check | console.typesafe.ai | prepaid, no overage possible |
| 2026-11-27 ~23:26 | agent | Demo run: `get_clinic_profile` via MCP | local | jev_mode=mock, target repo placeholder |
| 2026-11-27 ~23:26 | agent | Fetch allowlisted source (4th) | cms-r13946cp | same hash 1965adae1eb5…, already_known |
| 2026-11-27 23:27 | agent | Fetch allowlisted source (5th) | cms-r13829cp | sha256 39136f0363d8…, dates 2026-06-30 / 2026-10-01 / 2026-10-05, matching the allowlist metadata |
| 2026-11-27 23:27 | agent | `classify_update` ×2 | source versions 1, 2 | MOCK (no Jev call, no cost) |
| 2026-11-27 ~23:28 | agent | Diff + simulate via MCP | v322r0 → v323r0, clinic-demo | 2,050 added; SIM-159bc7ea2fc3: SYN-CLM-0031 no_matching_edit → review |
| 2026-11-27 ~23:28 | agent | `create_proposal` (local draft) | PROP-bac7c7739523 | digest bbbcd274d265…, placeholder repo, not published |
| 2026-11-27 ~23:34 | agent | Independent oracle vs engine (local, reads licensed ZIPs, prints counts only) | v322r0, v323r0 | PASS: diff 2050/0/0, 62/62 claim results identical; deletion-exclusive variant also PASS |
| 2026-11-27 23:36 | agent | Commit + `git push` (owner asked: push if evaluation is solid) | Randym3/claimwatch master | 6f6cb84 |
| 2026-11-27 ~23:37 | owner | Reviewed local draft PROP-bac7c7739523 | proposal show | retired, never to be published (D-023) |
| 2026-11-27 23:38 | agent | Commit + `git push` (owner asked) | Randym3/claimwatch master | 91bbf12, review fixes, skill rule |
| 2026-11-27 ~23:39 | agent | Downloaded and read the Sprite installer, then ran it | https://sprites.dev/install.sh (sha256 b0453e8fc2d5…) | sprite 2026-11-03 installed to ~/.local/bin; the installer verified the binary checksum |
| 2026-11-27 ~23:40 | owner | `sprite login` (browser OAuth) | Fly.io | logged in; first org picker didn't take the Enter key |
| 2026-11-27 ~23:42 | agent | `sprite login --force -o randy-meneses` (owner asked to help) | Fly.io | Sprite token created for org randy-meneses |
| 2026-11-27 ~23:42 | agent | Observed a pre-existing Sprite `web-terminal` in the org | randy-meneses | not created by this project; left untouched |
| 2026-11-27 ~23:43 | agent | **`sprite create -o randy-meneses --skip-console claimwatch-hacksgiving`** (owner asked) | Fly Sprites | created in 7.5 s. First billable resource |
| 2026-11-27 ~23:44 | agent | `sprite exec` read-only tool check | claimwatch-hacksgiving | Ubuntu 26.04.1 x86_64, go1.27.3, Claude Code 2.1.319, python3 3.13, git, gh, make, sqlite3, curl, unzip; 8 vCPU, 15 GiB RAM, 99 GB disk |
| 2026-11-27 23:45 | agent | Corrected estimated times on the rows above, using git commit times and `date -u` | docs/AUDIT_LOG.md | earlier estimates ran ahead of the real clock |
| 2026-11-27 23:45 | agent | Commit + `git push` (owner asked) | Randym3/claimwatch master | Sprite record, go.mod 1.27 |
| 2026-11-27 ~23:46 | agent | Opened Fly dashboard in the built-in browser | fly.io | owner couldn't sign in there; tab closed |
| 2026-11-27 ~23:48 | agent | Claude in Chrome (owner asked): opened Sprites → Connectors, started the GitHub connector | fly.io | owner confirmed GitHub identity with a passkey; no separate consent screen was shown |
| 2026-11-27 23:49 | owner/agent | GitHub connector created (OAuth as Randym3, scopes repo, read:org) | Fly GitHub connector (ID not recorded publicly) | access policy saved: name prefix claimwatch-hacksgiving (agent) |
| 2026-11-27 ~23:50 | owner | Created a TypeSafe API key and pasted it into the Fly connector form | console.typesafe.ai, Fly | the key was never seen by the agent |
| 2026-11-27 ~23:50 | agent | TypeSafeAI connector access policy saved | Fly TypeSafeAI connector (ID not recorded publicly) | name prefix claimwatch-hacksgiving |
| 2026-11-27 ~23:51 | agent | From the Sprite: `GET /v1/gateway/list`, GitHub `GET /user`, `GET /repos/Randym3/claimwatch` (read-only) | Sprites gateway, GitHub | all 200; login Randym3; repo private, Issues on |
| 2026-11-27 23:52 | agent | Closed the Chrome tab it opened | Chrome | |
| 2026-11-27 23:52 | agent | Commit + `git push` (owner asked) | Randym3/claimwatch master | connector records, SECURITY correction |
| 2026-11-27 ~23:53 | agent | `git bundle` of master (279af6f) pushed with `sprite file push`, cloned on the Sprite | claimwatch-hacksgiving:/home/sprite/claimwatch | committed history only; origin set to GitHub URL |
| 2026-11-27 ~23:54 | agent | `make build && make test` on the Sprite | claimwatch-hacksgiving | green on go1.27.3, no toolchain download |
| 2026-11-27 ~23:56 | agent | Copied the owner's licensed PTP ZIPs Mac → Sprite (`sprite file push`, not a CMS download) | /home/sprite/claimwatch-data/ptp | 4 files, SHA-256 identical to the Mac copies and STATUS |
| 2026-11-27 ~23:57 | agent | `init --demo`, import v322r0 + v323r0, `make verify-real` on the Sprite | claimwatch-hacksgiving | 539,478 / 541,842 rows kept, 0 rejected, 0 dups; PASS 2050/0/0, 62/62 |
| 2026-11-27 ~23:57 | agent | Wrote `/home/sprite/claimwatch.env` (gateway URLs, repo, Jev live; no secrets) | claimwatch-hacksgiving | outside the repo |
| 2026-11-27 23:58 | agent | Commit + `git push` (owner asked) | Randym3/claimwatch master | Sprite setup records |
| 2026-11-28 00:01 | owner | `sprite console`, then `claude` in the Sprite (auto mode chosen over the preinstalled bypass default) | claimwatch-hacksgiving | `/mcp`: claimwatch connected, 6 tools |
| 2026-11-28 00:04 | agent (Sprite) | Fetch allowlisted source | cms-r13946cp | sha256 1965adae1eb5… (unchanged); dates 2026-09-17 / 2027-01-01 / 2027-01-04 |
| 2026-11-28 00:04:46 | agent (Sprite) | **Live Jev call** via the Sprites TypeSafe connector | classify_update, source_version_id 1 | jev-1.14.0, 837 input tokens; ptp_change conf 1.0; relevant 0.97; eng review 0.94; enough info 0.04 |
| 2026-11-28 ~00:05 | agent (Sprite) | Diff + simulate + draft | PROP-4b95ff14c1c3 | **retired** (said 4 claims unknown from f2; really 3 + 1 missing date). Never published (D-027) |
| 2026-11-28 ~00:08 | agent (Sprite) | `make verify-real`, `claimwatch check` | Sprite | PASS 2050/0/0, 62/62; unknowns: 0003, 0021, 0022 R-PAIR-NOT-IMPORTED; 0030 R-MISSING-DATE |
| 2026-11-28 ~00:09 | agent (Sprite) | Corrected draft (cached Jev result, no new calls) | PROP-051b6d2051ef | digest 4137321203df…; target Randym3/claimwatch |
| 2026-11-28 ~00:11 | agent (Mac) | Line-by-line review of PROP-051b6d2051ef (owner pasted `proposal show`) | — | numbers match tool output; no licensed pairs; OK to publish |
| 2026-11-28 00:12:38 | **owner** | **`proposal publish PROP-051b6d2051ef --digest 4137…`** (typed ID to confirm) via the Sprites GitHub connector | Randym3/claimwatch | **Issue #1 created**: https://github.com/Randym3/claimwatch/issues/1. Qualifying connector write |
| 2026-11-28 00:12 | agent (Mac) | `gh issue view 1` (read-only) | Randym3/claimwatch | open, by Randym3, marker present, Jev line present; 1 issue total (no duplicate) |
| 2026-11-28 00:13 | agent (Mac) | Folded the Sprite session's evidence into the Mac docs (the Mac copy is canonical; the Sprite's uncommitted doc edits will be overwritten at the next sync) | docs/ | |
| 2026-11-28 00:14 | agent | Commit + `git push` (owner asked) | Randym3/claimwatch master | live-run evidence, issue #1 |
| 2026-11-28 20:29 | agent | Commit + `git push` (owner asked) | Randym3/claimwatch master | README rewrite, MIT LICENSE (D-028) |
| 2026-11-28 20:32 | agent | Pre-public scan of all 11 commits (secrets, data files, PHI-like fields, code pairs, connection IDs, author emails) + `gh issue view 1` (read-only) | Randym3/claimwatch | no secrets, no data files; findings: 2 connector IDs, 1 specific code pair, personal commit email. Repo still private |
| 2026-11-28 20:34 | agent | `gh api user` (read-only) for the GitHub noreply address | api.github.com | |
| 2026-11-28 20:34 | agent | Backup bundle of all refs before rewrite | ~/claimwatch-backups/ (outside git) | holds the pre-rewrite history; keep private |
| 2026-11-28 20:34 | agent | History rewrite of master, 11 commits (owner approved, D-029): connector IDs → `<connection_id>`, one specific code pair → code families, commit email → GitHub noreply | local master | code files byte-identical; only 3 docs changed; SHA references in docs updated to new commits |
| 2026-11-28 20:34 | agent | `git push --force-with-lease` (owner approved the rewrite) | Randym3/claimwatch master | replaces remote history |
| 2026-11-28 20:36 | agent | Verified remote after force-push (`gh repo view`, `gh issue view 1`, commits API; read-only) | Randym3/claimwatch | master 9dad5ff; still PRIVATE; issue #1 open; only noreply emails |
| 2026-11-28 20:36 | agent | Re-synced the Sprite copy: new bundle via `sprite file push`, fresh clone of master; old copy moved aside to `~/claimwatch.pre-rewrite` | claimwatch-hacksgiving | 9dad5ff, `make test` green, data dir untouched |
| 2026-11-28 20:38 | **owner** | Changed repo visibility to public | Randym3/claimwatch | |
| 2026-11-28 20:38 | agent | Checked logged out (`curl` repo page, issue #1, public API; read-only) | github.com | 200, 200; private=false, license MIT |
| 2026-11-29 04:20 | agent | Read docs (read-only): Claude Code channels, Claude Code Remote Control, Fly Sprites lifecycle/services/keeping-running | code.claude.com, docs.fly.io | inputs to D-030 |
| 2026-11-29 04:22 | agent | `sprite exec` read-only check: tmux present, Claude Code 2.1.332 has `remote-control` | claimwatch-hacksgiving | |
| 2026-11-29 04:29 | owner | Ran the Mac-side `sprite exec` command **inside** the Sprite. The Sprite's `sprite` CLI logged in to Fly (org randy-meneses) and stored a Sprite token unencrypted in `~/.sprites/keyring/` on the Sprite | claimwatch-hacksgiving | unintended credential on the Sprite; value not read. Fix: `sprite logout` on the Sprite + revoke the token in the Fly dashboard |
| 2026-11-29 04:31 | agent | `sprite exec` read-only listing of `~/.sprites` (names only, no contents) | claimwatch-hacksgiving | confirmed keyring created 04:29–04:30 |
| 2026-11-29 04:45 | agent | Sprite `.claude/settings.local.json` (gitignored): `disabledMcpjsonServers: [claimwatch]` (from an accidental "Continue without") changed to `enabledMcpjsonServers: [claimwatch]` | claimwatch-hacksgiving | owner then saw `/mcp`: claimwatch ✔ 6 tools, under Remote Control |
| 2026-11-29 04:48 | agent | Commit + `git push` (owner asked) | Randym3/claimwatch master | phone access docs (D-030), docs/DEMO.md, SECURITY fix (deletion dates inclusive) |

## Counters (keep current)

| Metered or external call | Count so far | Limit |
|---|---|---|
| Live Jev calls | 1 (2026-11-28 00:04:46Z) | 3 per UTC day (D-018) |
| GitHub issue creations | 1 (issue #1, PROP-051b6d2051ef) | 1 per approved proposal |
| GitHub read-only gateway calls | 2 | as needed (free) |
| CMS allowlisted fetches | 6 | 8 per investigation (spec guardrail) |
| Sprites created | 1 (claimwatch-hacksgiving) | 1 total |
