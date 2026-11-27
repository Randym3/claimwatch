# ClaimWatch status

_Last updated: 2026-11-27 (Fri)_

## Billing self-check (owner fills in)

| Item | Value | Checked on |
|---|---|---|
| Fly org used | | |
| Remaining Fly credit | | |
| Credit expiry (date, time, TZ) | | |
| Sprites rates (active CPU/mem, storage) | | |
| Claude extra usage OFF? | | |
| Jev credit / overage possible? | | |

## Done

- Starter kit committed

## Next

- Go scaffold, synthetic fixtures, tests (see MVP_OVERRIDES.md section 6)

## Blockers

- Go is not installed on the Mac (`go: command not found`). Needed before any build.
- Folder is not a git repo yet (starter-kit `git init` step not done).
- `~/claimwatch-data/ptp/` does not exist; v32.2 / v32.3 PTP files not downloaded yet (owner, license click-through).
- `claimwatch` MCP server fails to start because `./bin/claimwatch` is not built yet (expected).

## Decisions

- MVP_OVERRIDES.md wins over the full spec
- Connectors: GitHub (required) + Jev. Slack optional stretch. No Tavily or Discord.
- Real data diff: PTP v32.2 vs v32.3. v33.0 impact = unknown until CMS posts its files.
- Hacksgiving page (checked 2026-11-27): deadline before midnight PST Sun Nov 29; must run on Sprites and use at least one Sprites connector; submit code link + demo + 1-2 sentences via the Google Form; compute is via Fly's Free plan (no credit amount stated). TypeSafe AI judge: Daniel Gafni.
- Schedule: Thursday's scaffold slipped, so Fri covers both Thu and Fri build targets.

## Live evidence (record observed IDs and timestamps, redacted)

| Step | Result | When |
|---|---|---|
| Sprite created | | |
| MCP tools listed in /mcp | | |
| CMS source fetched (hash) | | |
| Jev call | | |
| GitHub issue URL | | |
