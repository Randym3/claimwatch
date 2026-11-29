# Decision log

One entry per decision: why it was made, the evidence, and its status. **Append new entries and never rewrite old ones.** If a decision changes, add a new entry and mark the old one `superseded by D-0xx`. Dates are local (PST). Evidence must be something observed: a file, a command result or a URL, never a guess.

Status values: `active`, `superseded`, `needs-verification`.

| ID | Date | Decision | Status |
|---|---|---|---|
| D-001 | 2026-11-26 | MVP_OVERRIDES.md wins over the full spec | active |
| D-002 | 2026-11-26 | Connectors: GitHub (required) + Jev. No Tavily or Discord | active |
| D-003 | 2026-11-26 | Real diff = PTP v32.2 vs v32.3. v33.0 impact = unknown | active |
| D-004 | 2026-11-27 | Go 1.27.4, MCP go-sdk v1.8.0, pure-Go SQLite | active |
| D-005 | 2026-11-27 | Rules come only from CMS imports or labeled FX fixtures | active |
| D-006 | 2026-11-27 | Import filter mode=both | superseded by D-013 |
| D-007 | 2026-11-27 | Deletion date exclusive | superseded by D-012 |
| D-008 | 2026-11-27 | Modifier indicator semantics in the simulator | active |
| D-009 | 2026-11-27 | Jev defaults to mock; live calls through the Sprites gateway only | active |
| D-010 | 2026-11-27 | Proposal digest covers the exact repo + title + body; publish is owner-only | active |
| D-011 | 2026-11-27 | Public issues show code families, not licensed code pairs | active |
| D-012 | 2026-11-27 | Deletion date inclusive; eff=del indicator-9 rows never in effect | needs-verification |
| D-013 | 2026-11-27 | Import filter mode=either | active |
| D-014 | 2026-11-27 | A rule row = pair + effective + deletion + indicator | active |
| D-015 | 2026-11-27 | Unimportable pairs make a claim `unknown` | active |
| D-016 | 2026-11-27 | Diff ignores column-1 codes not covered by both versions | active |
| D-017 | 2026-11-27 | Demo claim SYN-CLM-0031 added (owner approved) | active |
| D-018 | 2026-11-27 | Local Jev allowance 3 live calls/day, no retries | active |
| D-019 | 2026-11-27 | Work lands on `master` via a branch; repo private until Sunday | active |
| D-020 | 2026-11-27 | Jev cleared for live use on the Sprite (prepaid, no overage) | active |
| D-021 | 2026-11-27 | Proposals list the 10 largest code families, not all of them | active |
| D-022 | 2026-11-27 | An independent Python oracle must match the engine before publishing | active |
| D-023 | 2026-11-27 | Local draft PROP-bac7c7739523 is never published; counts in proposals must come from tool output | active |
| D-024 | 2026-11-27 | go.mod requires `go 1.27`, not 1.27.4, to match the Sprite's go1.27.3 | active |
| D-025 | 2026-11-27 | Connectors limited by Sprite name prefix; GitHub scope is broad (no path rules in the dashboard) | active |
| D-026 | 2026-11-27 | Jev gateway path `{base}/v1/systemone` confirmed by the Fly dashboard example (closes D-009 open item) | active |
| D-027 | 2026-11-28 | Sprite draft PROP-4b95ff14c1c3 retired; PROP-051b6d2051ef published as issue #1 | active |
| D-028 | 2026-11-28 | Code licensed MIT; CMS/AMA content explicitly excluded | active |
| D-029 | 2026-11-28 | Rewrite history before going public: drop connector IDs, the one named code pair, and the personal commit email | active |
| D-030 | 2026-11-29 | Phone access via Claude Code Remote Control, not a Discord/Telegram bot | active |

---

### D-001: MVP_OVERRIDES.md wins
- **Why:** the full spec is about 3x what fits in the Nov 26–29 window. A finished small agent beats an unfinished big one.
- **Evidence:** MVP_OVERRIDES.md, CLAUDE.md.

### D-002: Connectors are GitHub + Jev only
- **Why:** Hacksgiving requires at least one Sprites connector. GitHub gives the qualifying write, and a TypeSafe judge is on the panel. Discord webhooks put the secret in the URL path. Tavily isn't needed because CMS is fetched directly.
- **Evidence:** https://fly.io/hacksgiving/ (checked 2026-11-27: "at least one Sprites connector"), MVP_OVERRIDES §2–3.

### D-003: Diff v32.2 → v32.3; v33.0 impact unknown
- **Why:** R13946CP announces v33.0 (effective 2027-01-01), but the v33.0 data files usually post around Dec 1, after the deadline. v32.2 and v32.3 are both published.
- **Evidence:** the R13946CP page was fetched 2026-11-27 (sha256 `1965adae…`). The CMS PTP landing page lists the v322r0 and v323r0 practitioner tables.

### D-004: Stack
- **Choice:** Go 1.27.4 (Homebrew), `github.com/modelcontextprotocol/go-sdk` v1.8.0, `modernc.org/sqlite` v1.63.0 (pure Go, no cgo). Standard library everywhere else. `log/slog` to stderr, because stdout is reserved for MCP.
- **Evidence:** go.mod, go.sum.

### D-005: Rule provenance
- **Decision:** rule rows come only from owner-imported CMS files (`cms_import`) or embedded fictional fixtures that use invented `FX` codes (`fictional_fixture`). No MCP tool accepts rule rows. Diffs and simulations refuse to mix the two kinds.
- **Why:** CLAUDE.md rule 7, plus honest labeling (rule 9).

### D-006: Import filter mode=both (superseded by D-013)
- **Original reasoning:** keep a row only if both codes are clinic codes, which keeps the import small.

### D-007: Deletion date exclusive (superseded by D-012)
- **Original reasoning:** an assumption made before seeing real data.

### D-008: Modifier indicator semantics
- **Decision:** indicator 0 → `flag`, even if a modifier is present. Indicator 1 → `review`, always, even with 25/59/X{EPSU}. Indicator 9 on an active edit → `unknown`. Results are never a payment determination.
- **Why:** CLAUDE.md billing notes.

### D-009: Jev integration
- **Decision:** `CLAIMWATCH_JEV=mock` is the default. Mock answers are keyword heuristics, labeled MOCK, and never report probabilities. Live mode calls `POST {CLAIMWATCH_JEV_BASE_URL}/v1/systemone` with no Authorization header, because the Sprites gateway attaches the key. It uses `noul` and `choice` questions. Results are cached by text hash + schema version + provider. Only public CMS text and the fictional profile are sent.
- **Evidence:** docs.typesafe.ai/api/system-one.md and docs.fly.io/sprites/concepts/connectors (read 2026-11-27).
- **Open:** the exact gateway path (whether `/v1` is appended) is inferred from the docs. Confirm with `curl -s https://api.sprites.dev/v1/gateway/list` on the Sprite.

### D-010: Approval and publish
- **Decision:** the digest is SHA-256 over `["github_issue", repo, title, body]`. `proposal publish` recomputes the digest, needs the digest typed by the owner plus an interactive confirmation, and allows one external action per proposal (a DB unique constraint). A 4xx can be retried. A 5xx or network error is `unknown` and blocks retry until someone checks GitHub for the `claimwatch:proposal=` marker. There is no MCP tool for publishing, and `.claude/settings.json` denies the CLI command to the agent.
- **Known limit:** this is a soft boundary, because the agent and the owner share the same OS user and Sprite. The real limit is the connector's path pattern. Documented in SECURITY.md.
- **Evidence:** the agent's own `proposal publish` attempt was blocked by permissions on 2026-11-27.

### D-011: Licensed data in public output
- **Decision:** proposal and issue bodies list code families (for example `093xx/992xx`), counts, file hashes, synthetic `SYN-` IDs and the column-1 ranges of the imported tables. They don't list individual code pairs from the CMS files.
- **Why:** CPT content is AMA-licensed (CLAUDE.md rule 6).

### D-012: Deletion dates are inclusive
- **Decision:** an edit applies on and before its deletion date (`date <= deletion`). Rows where effective date = deletion date and indicator = 9 are treated as never in effect.
- **Evidence:** in v32.3 f4, deletion dates cluster on quarter ends (about 197k on 12/31, plus 6/30, 3/31, 9/30). All 65,548 rows with effective = deletion carry indicator 9.
- **Status:** needs-verification against the CMS NCCI documentation ("How to use the NCCI PTP edit files").
- **Sensitivity (2026-11-27):** flipping to exclusive deletion dates changes 0 of 62 demo claim results (`make verify-real ORACLE_FLAGS=--deletion-exclusive`).

### D-013: Import filter mode=either
- **Decision:** keep a PTP row if either code starts with a clinic prefix. Prefixes: 093, 992, 993, 994, 205, 206, 111, 170, 171, 692, 963, 364, 930, G04.
- **Why:** mode=both missed every real v32.3 change, because the new edits pair new codes with clinic codes. The import grows to about 540k rows per version, which takes about 4 seconds.
- **Evidence:** a raw-file `comm` comparison on 2026-11-27 found 0 changed rows with both codes in range and 2,347 rows touching a clinic code.

### D-014: Rule row identity
- **Decision:** the primary key is (version, `row_key`), where row_key = col1|col2|effective|deletion|indicator. The diff groups rows by col1|col2|effective. Only fully identical rows count as duplicates.
- **Why:** CMS lists some pairs several times, either as separate effective periods or as an indicator-9 never-in-effect row next to the real edit on the same date. Keying by pair alone dropped the active edit (for example a `9` row hiding an active `0` row).
- **Evidence:** v32.3 had 1,563 pairs with more than one row in the 992xx subset and 144 rows sharing pair+effective but with different values. After the fix there were 0 duplicates.

### D-015: Coverage and `unknown`
- **Decision:** a missing edit counts as `no_matching_edit` only if the pair passes the filter and column 1 falls inside an imported table's range. Otherwise the claim is `unknown` with reason `R-PAIR-NOT-IMPORTED`.
- **Why:** only tables f1 and f4 are imported, so 36415 (in f2) can't be checked as column 1.

### D-016: Diff ignores table-boundary shifts
- **Decision:** the diff only compares rows whose column-1 code is covered by both versions' imported ranges. The excluded count is reported.
- **Evidence:** v32.2 f4 starts at 62323 and v32.3 f4 at 62292. That shift produced 2,658 false "added" rows.

### D-017: Demo claim SYN-CLM-0031
- **Decision:** add a synthetic claim with a new 093xx code + a 992xx office visit on 2026-10-20, and add prefix `093`. Result: `no_matching_edit` under v32.2 → `review` under v32.3.
- **Why:** with real data alone the demo showed no claim-level change. The owner approved this on 2026-11-27. The fixture holds only code strings.

### D-018: Metered-call guardrails
- **Decision:** at most 3 live Jev calls per UTC day, recorded in `usage_ledger` before each call. Calls are never retried, and failures still count. Hitting the limit returns `budget_blocked`. There is no paid fallback.
- **Evidence:** owner billing check on 2026-11-27: Jev $4 credit. Jev bills about $0.042 per million input tokens.

### D-019: Git flow
- **Decision:** work happens on a branch, then is fast-forwarded into `master`. The repo `Randym3/claimwatch` stays private until a secret scan on Sunday.
- **Evidence:** commits 3a16088, 65396d0 and 3b36876, pushed 2026-11-27.

### D-020: Jev is cleared for live use
- **Decision:** live Jev calls are allowed on the Sprite under the D-018 guardrails.
- **Evidence:** owner on 2026-11-27: the TypeSafe account is prepaid ($4) and can't go into overage.

### D-021: Cap code families in proposals
- **Decision:** the diff returns `top_code_families` (family pair + count, largest first). Proposal bodies show the 10 largest plus "and N more".
- **Why:** the first local demo draft (PROP-bac7c7739523) listed about 140 family pairs on one line, which is unreadable in a GitHub issue. The full list is still in the diff tool output.

### D-022: Independent oracle as an acceptance check
- **Decision:** `scripts/oracle.py` re-derives the diff and every per-claim result from the raw CMS ZIPs, using no Go code. `make verify-real` must PASS before a proposal is published, and again on the Sprite after import.
- **Why:** unit tests only show the engine follows its own rules on fictional data. The oracle catches parser, filter, index and coverage bugs on the real files. It shares the *interpretation*, so semantics questions stay tracked separately (D-012).
- **Evidence (2026-11-27):** diff added=2050 removed=0 changed=0 in both; 62/62 claim results identical. Method and limits: docs/EVALUATION.md.

### D-023: Retire the first local draft; numbers come from tool output
- **Decision:** PROP-bac7c7739523 stays a local artifact and is never published. The `investigate-billing` skill now requires every count or proportion in a proposal to come from a tool result in the same run.
- **Evidence:** owner review on 2026-11-27. The draft said "most added edits pair new 093xx/094xx codes with the clinic's E/M… codes". Computed from `top_code_families`: 2,044 of 2,050 involve new 091xx–094xx codes, and only 855 (41%) pair a new code with a family the clinic already bills. The draft also predates D-021 and targets the placeholder repo.

### D-024: Relax the Go version in go.mod
- **Decision:** `go 1.27` instead of `go 1.27.4`.
- **Why:** the Sprite ships go1.27.3, and with GOTOOLCHAIN=auto a 1.27.4 requirement would download a second toolchain. Nothing uses 1.27.4-only features. `make test` stays green locally on 1.27.4.

### D-025: Connector access scope
- **Decision:** both connectors use access policy `name_prefix = claimwatch-hacksgiving`, which matches exactly one Sprite. "Allow all sprites" stays off. The pre-existing `web-terminal` Sprite has no access.
- **Finding:** the GitHub OAuth grant came back with scopes `repo` and `read:org`. GitHub showed no consent screen, probably because the Fly app was already authorized. The Fly dashboard has no path or repo restriction, so the MVP plan's "path allow pattern" control doesn't exist in the UI. SECURITY.md is corrected. Remaining controls: the Sprite prefix, no MCP write tool, and the owner-only digest-gated publish. Remove the connector after the demo.
- **Evidence:** dashboard connector pages and the gateway list from inside the Sprite (2026-11-27 ~23:50Z).

### D-026: Jev gateway path confirmed
- **Decision:** `CLAIMWATCH_JEV_BASE_URL` is the connector URL without `/v1`. The client appends `/v1/systemone`, with no Authorization header.
- **Evidence:** the Fly dashboard API usage example for the TypeSafeAI connector shows `POST .../gateway/typesafe/<id>/v1/systemone`, with a body of `model`, `state` and `questions` (`noul`). That matches `internal/classify`.

### D-027: Which Sprite draft was published
- **Decision:** PROP-4b95ff14c1c3 is retired and never published. PROP-051b6d2051ef was reviewed line by line and published by the owner as issue #1.
- **Why:** the first Sprite draft said 4 claims were unknown because of the missing f2 table. `claimwatch check` showed 3 (SYN-CLM-0003, 0021, 0022) plus 1 with a missing date (SYN-CLM-0030). The Sprite agent flagged its own unsupported lines (D-023 rule working). The corrected draft reused the cached live Jev result, so there was no second Jev call.
- **Evidence:** `proposal show PROP-051b6d2051ef` output reviewed 2026-11-28 ~00:11Z; issue https://github.com/Randym3/claimwatch/issues/1.

### D-028: License
- **Decision:** the repo's code is MIT-licensed (`LICENSE`, copyright 2026 Randy Meneses). The README states that CMS NCCI files and AMA CPT content are not in the repo and keep their own terms.
- **Why:** the repo becomes public for judging, and without a license nobody may reuse the code. The owner chose MIT over Apache 2.0 on 2026-11-28.

### D-029: History rewrite before going public
- **Decision:** rewrite all 11 commits on master and force-push, so the public history has no Fly connector IDs, no individually named licensed code pair (now "a new 093xx code + a 992xx office visit"), and the GitHub noreply address instead of a personal email. The repo's local git config now uses the noreply address.
- **Why:** the pre-public scan found no secrets or data files, but found these three. Connector IDs aren't credentials, yet there's no reason to publish them. Naming one pair broke the families-only rule for public text. The owner chose a rewrite over fixing current files only.
- **Evidence:** after the rewrite, 0 matches for either ID or the pair in `git log -p master`; non-doc files identical to the pre-rewrite tip; a backup bundle of the old history is kept outside git. Old commit SHAs in the docs were mapped to the new ones.
- **Limit:** GitHub may keep the old, now unreferenced commits reachable by exact SHA until its own cleanup. The old IDs stop working when the connectors are removed after submission.

### D-030: Phone access
- **Decision:** to use ClaimWatch away from a terminal, run the Sprite's Claude session with `claude --remote-control "ClaimWatch"` inside a `sprite exec --tty` session and use it from the Claude phone app. No code changes. Publishing stays an owner terminal step.
- **Why:** the owner chose it. A Claude Code channels bot (Discord or Telegram, research preview) stores its bot token at `~/.claude/channels/<app>/.env` on the Sprite, which breaks rule 2. Its chat replies would break rule 3. Remote Control uses the existing claude.ai login and adds no secret.
- **Evidence:** code.claude.com/docs/en/channels and /remote-control; docs.fly.io/sprites lifecycle (pauses after about 30 s idle; a detached tmux isn't activity; a running TTY session is); Sprite check: Claude Code 2.1.332, tmux present.
- **Deferred:** always-on (a Sprite service running `claude remote-control` plus a Tasks API heartbeat; costs credits while awake). A chat bot only with an explicit change to rules 2 and 3.
