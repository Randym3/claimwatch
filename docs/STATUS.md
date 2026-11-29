# ClaimWatch status

_Last updated: 2026-11-28 00:13Z. **Qualifying run done**: live on the Sprite, GitHub issue #1 published_

Companion docs: [HANDOFF.md](HANDOFF.md) (orientation and remaining checklist), [DECISIONS.md](DECISIONS.md) (why), [AUDIT_LOG.md](AUDIT_LOG.md) (external actions).

## Billing self-check

| Item | Value | Checked on |
|---|---|---|
| Fly org used | personal | 2026-11-27 (owner) |
| Remaining Fly credit | $492 | 2026-11-27 (owner) |
| Credit expiry (date, time, TZ) | none shown (owner) | 2026-11-27 |
| Sprites rates (active CPU/mem, storage) | not recorded yet | |
| Claude extra usage OFF? | yes (owner) | 2026-11-27 |
| Jev credit / overage possible? | $4 prepaid credit; no overage possible (prepaid, per owner). Jev bills ~$0.042 per million input tokens | 2026-11-27 (owner) |

Cleared to create the one Sprite. App guardrails: one Sprite, 3 live Jev calls per day, no retries, no paid fallbacks (D-018).

## Done

- **Environment:** Go 1.27.4 (Homebrew). Deps pinned (D-004). Private data dir `~/claimwatch-data/`
- **Repo:** https://github.com/Randym3/claimwatch (**public** since 2026-11-28 20:38Z, Issues on, MIT). History rewritten before going public (D-029)
- **Build:** `make test` green (gofmt, vet, tests for parser, rules, simulator, fetch, Jev, proposal, publish, MCP protocol)
- **MCP tools (6):** `get_clinic_profile`, `fetch_official_source`, `classify_update`, `diff_rule_versions`, `simulate_claims`, `create_proposal`. Verified over stdio
- **Owner CLI:** `init --demo`, `import-ptp`, `status`, `diff`, `simulate`, `check`, `proposal list|show|publish`
- **Fixtures:** 31 synthetic `clinic-demo` claims, 10 `fictional-demo` claims, FX rule fixtures (not CMS)
- **Real CMS fetch:** R13946CP, sha256 `1965adae1eb51bde77573702a163365f3c298aefe189949d004441288ae0a19a`. Issued 2026-09-17, effective 2027-01-01, implementation 2027-01-04 (all from the page)
- **Real PTP import** (practitioner tables f1+f4, 0 malformed, 0 duplicates, ~4 s each):
  - v322r0: 1,283,264 rows read, 539,478 kept. f1 `3c0444950b7ef48e72d8091e6475b8cc7f775a7032f77dbea451f0e73b1ff0d1`, f4 `0743892646c8422c5b5a433630cd35afa9a2e4023ff95ca7f11176c808eb4c57`
  - v323r0: 1,287,696 rows read, 541,842 kept. f1 `40adc15de0b5cf9470f874b4a0183a2edb285783f2c1c3db35ab27e1a0b032e2`, f4 `028a6d91e27ab177a70f125db22f3f3e898f66345852e7f5470e2065796ef545`
- **Real diff v32.2 → v32.3:** 2,050 edits added, all effective 2026-10-01, mostly new 093xx/094xx codes paired with clinic codes. No pair between previously billed clinic codes changed. 2,658 rows excluded because of the table-boundary shift (D-016). Cross-checked against the raw files
- **Simulation (31 claims):** 1 changed. SYN-CLM-0031 goes `no_matching_edit` → `review` (D-017). Candidate per claim: flag 1, review 15, no_matching_edit 9, unknown 4, not_applicable 2
- **Safety checks observed:** the agent's `proposal publish` attempt was blocked by settings. Licensed ZIPs were never tracked by git
- **Local agent demo run (2026-11-27, via MCP in Claude Code):** profile → fetch R13946CP + R13829CP → mock triage → diff → simulate → draft `PROP-bac7c7739523` (digest `bbbcd274d265…`, placeholder repo). Proposal family list capped afterwards (D-021)
- **Evaluation (D-022, docs/EVALUATION.md):** independent Python oracle over the raw ZIPs matches the engine: diff 2,050/0/0, 62/62 per-claim results identical. Deletion-date sensitivity: 0 results change
- **Docs:** README, SECURITY, STATUS, HANDOFF, DECISIONS, AUDIT_LOG, EVALUATION

- **Connectors (2026-11-27 ~23:49–23:51Z):** GitHub (OAuth as Randym3, scopes `repo`, `read:org`) and TypeSafeAI (owner pasted the key). Both are limited to Sprite name prefix `claimwatch-hacksgiving`. Verified from inside the Sprite: the gateway list shows both, and a read-only GitHub `GET /user` returned 200 Randym3. Jev not called yet
- **Sprite env values (no secrets; the gateway attaches credentials):**
  - `CLAIMWATCH_GITHUB_GATEWAY_URL=https://api.sprites.dev/v1/gateway/github/<connection_id>`
  - `CLAIMWATCH_JEV_BASE_URL=https://api.sprites.dev/v1/gateway/typesafe/<connection_id>`
  - `CLAIMWATCH_GITHUB_REPO=Randym3/claimwatch`, `CLAIMWATCH_JEV=live`

## Built but not yet run live

- Nothing. Jev live and the GitHub publisher both ran for real on the Sprite on 2026-11-28

## Next

See the checklist in [HANDOFF.md](HANDOFF.md#remaining-checklist). Top items:
1. Owner reviewed `PROP-bac7c7739523` (2026-11-27). **Do not publish it:** placeholder repo, the old long family list, and one wrong sentence ("most added edits pair new codes with clinic E/M"; actual: 855 of 2,050 = 41%). The Sprite run creates a fresh draft
2. Sat: one Sprite, GitHub + TypeSafe connectors, live run, owner publishes the issue

## Blockers

- None for the Sprite itself. Note: the org also has a pre-existing Sprite `web-terminal` that this project didn't create. The owner decides whether to keep it (it may accrue storage cost)

- Live Jev and GitHub calls only work from inside a Sprite (the gateway rejects calls from a laptop)

## Getting the PTP files onto the Sprite (Saturday)

The links the owner saved are license-gate URLs (`https://www.cms.gov/license/ama?file=/files/zip/...`). The `file=` part is the direct path:

- `https://www.cms.gov/files/zip/medicare-ncci-2026q3-practitioner-ptp-edits-ccipra-v322r0-f1.zip`
- `https://www.cms.gov/files/zip/medicare-ncci-2026q3-practitioner-ptp-edits-ccipra-v322r0-f4.zip`
- `https://www.cms.gov/files/zip/medicare-ncci-2026q4-practitioner-ptp-edits-ccipra-v323r0-f1.zip`
- `https://www.cms.gov/files/zip/medicare-ncci-2026q4-practitioner-ptp-edits-ccipra-v323r0-f4.zip`

It's untested whether these download without the license cookie. **The owner** tries them (or uses a Sprite file-copy command); the agent must not automate this. Check each file's SHA-256 against the hashes above.

## Live evidence (record observed IDs and timestamps, redacted)

| Step | Result | When |
|---|---|---|
| Sprite created | `claimwatch-hacksgiving` in org randy-meneses (Ubuntu 26.04, go1.27.3, Claude Code 2.1.319) | 2026-11-27 ~23:43Z |
| Repo + data on Sprite | master 279af6f cloned from a git bundle; 4 PTP ZIPs copied, SHA-256 match; `make test` green; imports identical to local; `make verify-real` PASS (2050/0/0, 62/62) | 2026-11-27 ~23:57Z |
| MCP tools listed in /mcp | `claimwatch` connected, 6 tools (Claude Code 2.1.319 in the Sprite) | 2026-11-28 ~00:01Z |
| CMS source fetched (hash) | R13946CP sha256 1965adae1eb5… from inside the Sprite (same hash as the Mac fetch) | 2026-11-28T00:04:43Z |
| Jev call | LIVE `jev-1.14.0` via the Sprites TypeSafe connector, 837 input tokens: ptp_change (conf 1.0), relevant P=0.97, eng review P=0.94, enough info P=0.04 | 2026-11-28T00:04:46Z |
| Draft proposal | PROP-051b6d2051ef, digest 4137321203df06630047d6432979198c95ad8861225cefd81d5ecfd6bfda2e9a (PROP-4b95ff14c1c3 retired, D-027) | 2026-11-28 ~00:09Z |
| Independent check on Sprite | `make verify-real` PASS: 2050/0/0, 62/62 | 2026-11-28 ~00:08Z |
| Phone access (Remote Control) | `claude --remote-control "ClaimWatch"` on the Sprite; the owner reached it from the Claude phone app; `/mcp` shows claimwatch ✔ 6 tools (D-030) | 2026-11-29 ~04:45Z |
| GitHub issue URL | **https://github.com/Randym3/claimwatch/issues/1**. Published by the owner via the Sprites GitHub connector; verified with `gh` (open, marker present, no duplicate) | 2026-11-28T00:12:38Z |
