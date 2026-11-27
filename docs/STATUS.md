# ClaimWatch status

_Last updated: 2026-11-27 (Fri)_

## Billing self-check (owner fills in)

| Item | Value | Checked on |
|---|---|---|
| Fly org used | personal | 2026-11-27 (owner) |
| Remaining Fly credit | $492 | 2026-11-27 (owner) |
| Credit expiry (date, time, TZ) | none shown (owner) | 2026-11-27 |
| Sprites rates (active CPU/mem, storage) | not recorded yet | |
| Claude extra usage OFF? | yes (owner) | 2026-11-27 |
| Jev credit / overage possible? | $4 credit; overage not checked yet. Jev bills ~$0.042 per million input tokens, and one triage call is a few thousand tokens | 2026-11-27 |

## Done

- GitHub repo created 2026-11-27: https://github.com/Randym3/claimwatch (private, Issues on, empty, nothing pushed). Set `CLAIMWATCH_GITHUB_REPO=Randym3/claimwatch` on the Sprite. Connector path pattern: `/repos/Randym3/claimwatch/issues*`

- Billing self-check (owner, 2026-11-27): Fly personal org, $492 credit, no expiry shown; Claude extra usage off; Jev $4. Cleared to create the one Sprite. App guardrails unchanged: one Sprite, 3 live Jev calls per day, no retries, no paid fallbacks

- Starter kit committed; `git init` done; `~/claimwatch-data/ptp/` created
- Go 1.27.4 installed (Homebrew). Deps pinned: MCP go-sdk v1.8.0, modernc.org/sqlite v1.63.0 (pure Go)
- `make test` green: gofmt check, vet, tests for parser, rules diff, simulator, fetch, Jev adapter, proposal, publish, MCP protocol
- 6 MCP tools over stdio, checked end to end with a stdio smoke test
- Owner CLI: `init --demo`, `import-ptp`, `status`, `diff`, `simulate`, `proposal list|show|publish`
- 30 synthetic `clinic-demo` claims + 10 `fictional-demo` claims; fictional rule fixtures `fx-base` / `fx-cand` (FX codes, not CMS)
- Real fetch of R13946CP worked (2026-11-27, local Mac): SHA-256 `1965adae1eb51bde…`, issue 2026-09-17, effective 2027-01-01, implementation 2027-01-04 (implementation date was not in the allowlist metadata; it came from the page)
- Jev adapter built against the documented TypeSafe schema (`POST /v1/systemone`, `noul` + `choice` questions, no auth header via the Sprites gateway). Default is mock, clearly labeled. Live mode is untested until it runs on the Sprite
- GitHub publisher: digest check, interactive confirm, one action per proposal, unknown outcome blocks retry. Tested only against a local stub
- `.claude/settings.json` deny rule for `proposal publish` confirmed working (my own attempt was blocked)
- README.md, SECURITY.md

- Real PTP data imported (2026-11-27, local): v32.2 and v32.3 practitioner tables f1+f4, 0 malformed, 0 duplicate rows, ~4 s per version
  - v322r0: 1,283,264 rows read, 539,478 kept (mode=either). f1 `3c0444950b7e…`, f4 `0743892646c8…`
  - v323r0: 1,287,696 rows read, 541,842 kept. f1 `40adc15de0b5…`, f4 `028a6d91e27a…` (full hashes in the proposal draft)
  - Diff v32.2 → v32.3 (prefixes incl. 093): **2,050 edits added**, all effective 2026-10-01, mostly new 093xx/094xx codes paired with clinic codes. No pair between two previously billed clinic codes changed or was deleted. 2,658 rows excluded because CMS moved the f1/f4 table boundaries between releases (not real changes). Cross-checked independently with `comm` on the raw TXT (861 added before 093 joined the prefixes)
  - Simulation v32.2 → v32.3 on 31 synthetic claims: **1 claim changed**: SYN-CLM-0031 (a new 093xx code + a 992xx office visit, 2026-10-20) goes `no_matching_edit` → `review` (new indicator-1 edit effective 2026-10-01). Story: a system still on v32.2 rules would miss this edit. Other 30 unchanged. Candidate per claim: flag 1, review 15, no_matching_edit 9, unknown 4 (3 venipuncture claims because f2 is not imported, plus 1 with no service date), not_applicable 2
- Local MCP dry run on real data produced draft `PROP-d6ece0c6c810` (placeholder repo, not published; predates SYN-CLM-0031, so the demo will create a fresh one)
- `claimwatch check --set S --version V` prints per-claim results

## Saturday: getting the PTP files onto the Sprite

The links the owner saved are license-gate URLs (`https://www.cms.gov/license/ama?file=/files/zip/...`). The `file=` part is the direct path, for example `https://www.cms.gov/files/zip/medicare-ncci-2026q4-practitioner-ptp-edits-ccipra-v323r0-f1.zip`. Whether the direct path downloads without the license cookie is untested. The owner tries it (or uses a Sprite file-copy command). The agent must not automate this step. After the download, check each ZIP's SHA-256 against the hashes above. Files needed: v322r0 f1+f4 (2026q3) and v323r0 f1+f4 (2026q4).

## Next

- Optional: add the f2 tables (25401–37238, which covers 36415 venipuncture in column 1). This turns 3 `unknown` claims into real results
- Restart Claude Code in this folder so the `claimwatch` MCP server connects, then run the demo prompt (MVP_OVERRIDES section 7) locally
- Sat: Sprite + connectors; set `CLAIMWATCH_JEV=live`, `CLAIMWATCH_JEV_BASE_URL`, `CLAIMWATCH_GITHUB_REPO`, `CLAIMWATCH_GITHUB_GATEWAY_URL` from `curl -s https://api.sprites.dev/v1/gateway/list`

## Blockers

- Live Jev and GitHub calls only work from inside a Sprite (the gateway rejects calls from a laptop)

## Decisions

- MVP_OVERRIDES.md wins over the full spec
- Connectors: GitHub (required) + Jev. Slack optional stretch. No Tavily or Discord.
- Real data diff: PTP v32.2 vs v32.3. v33.0 impact = unknown until CMS posts its files.
- Hacksgiving page (checked 2026-11-27): deadline before midnight PST Sun Nov 29; must run on Sprites and use at least one Sprites connector; submit code link + demo + 1-2 sentences via the Google Form; compute is via Fly's Free plan (no credit amount stated). TypeSafe AI judge: Daniel Gafni.
- Schedule: Thursday's scaffold slipped, so Fri covers both Thu and Fri build targets.
- Import filter is mode=either (changed from both on 2026-11-27): mode=both missed every real v32.3 change. A pair is "confirmable" only if both codes pass the filter and column 1 is inside an imported table; otherwise the claim is `unknown`, never `no_matching_edit`.
- Deletion date = last day the edit applies (inclusive). Evidence: in v32.3 f4, deletion dates cluster on quarter ends (≈197k on 12/31). All 65,548 rows with effective = deletion carry indicator 9 and are treated as never in effect. Still verify against CMS NCCI documentation.
- A rule row is identified by pair + effective date + deletion date + indicator. CMS lists some pairs several times (re-added later, or an indicator-9 never-in-effect row next to the real edit with the same effective date). Only fully identical rows count as duplicates.
- Diffs only compare column-1 codes covered by both versions' imported tables.
- Demo claim SYN-CLM-0031 (a new 093xx code + a 992xx office visit) was added on 2026-11-27 so the real diff shows one claim-level change. The owner approved this. The fixture holds only code strings, no rule data; `093` added to the clinic prefixes so its scope covers every billed code.
- Licensed PTP ZIPs live in `~/claimwatch-data/ptp/` only. The owner dropped them in the repo folder once; git ignored them (`*.zip`), and they were moved out.
- Modifier indicator 1 always returns `review`, even with 59/X{EPSU}/25 present. Indicator 9 on an active edit returns `unknown`.
- Proposals (public GitHub issues) show code families like 992xx, not individual licensed code pairs.
- Jev mock never reports probabilities; mock and live answers are stored and labeled separately.
- Local Jev allowance: 3 live calls per UTC day, reserved before each call, no retries.

## Live evidence (record observed IDs and timestamps, redacted)

| Step | Result | When |
|---|---|---|
| Sprite created | | |
| MCP tools listed in /mcp | | |
| CMS source fetched (hash) | R13946CP sha256 1965adae1eb51bde77573702a163365f3c298aefe189949d004441288ae0a19a (local Mac, not Sprite) | 2026-11-27T21:16Z |
| Jev call | | |
| GitHub issue URL | | |
