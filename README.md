# ClaimWatch

A personal healthcare billing agent for Hacksgiving 2026. Claude Code is the reasoning agent. A small Go MCP server does the deterministic work:

1. Fetch the official CMS announcement of an upcoming NCCI PTP update. Only allowlisted CMS URLs are fetched, and each fetch is stored with a SHA-256 hash.
2. Triage it with **Jev** (TypeSafe AI) through the Fly.io Sprites connector.
3. Diff two real, imported CMS practitioner PTP rule versions for a fictional clinic's code range.
4. Simulate the impact on **synthetic** `SYN-` claims.
5. Draft an evidence-backed engineering proposal. The owner approves it by digest and publishes it as a GitHub issue through the Sprites GitHub connector.

**Synthetic data only.** The clinic and claims are fictional. ClaimWatch is designed with PHI isolation in mind. It is not a HIPAA compliance claim, and its results are simulations, not payment or coverage determinations.

## Quick start (offline)

Requires Go 1.27+.

```bash
make test           # gofmt check, go vet, all tests (no network)
make build          # ./bin/claimwatch
make demo-offline   # fictional fixtures in a temp data dir
```

Local use with Claude Code:

```bash
./bin/claimwatch init --demo
claude              # .mcp.json registers ./bin/claimwatch mcp
```

Private data lives in `~/claimwatch-data` (override with `CLAIMWATCH_DATA`), outside the repo.

## MCP tools

| Tool | What it does |
|---|---|
| `get_clinic_profile` | Fictional clinic scope, allowlisted sources, imported rule versions |
| `fetch_official_source` | Fetch one allowlisted CMS page by ID. Stores a hash plus publication, effective and implementation dates as separate fields |
| `classify_update` | Jev triage of public text (mock by default, live through the Sprites gateway). Cached by content hash |
| `diff_rule_versions` | Added pairs, deletion dates, modifier indicator changes between two imported versions |
| `simulate_claims` | `flag` / `review` / `no_matching_edit` / `not_applicable` / `unknown` counts, baseline vs candidate |
| `create_proposal` | Local draft with evidence generated from stored records and a SHA-256 digest. Never writes externally |

Publishing is an owner-only CLI command with no MCP tool: `claimwatch proposal publish ID --digest SHA256`.

## Rule data and licensing

CMS PTP files contain AMA CPT codes and sit behind a license click-through. The owner downloads them manually. `import-ptp` keeps only pairs where both codes are in the clinic's code range. Neither the files nor any rows derived from them are committed. The fixtures in this repo are synthetic claims and **fictional** rule rows with invented `FX` codes.

## Configuration

| Variable | Purpose |
|---|---|
| `CLAIMWATCH_JEV` | `mock` (default) or `live` |
| `CLAIMWATCH_JEV_BASE_URL` | `https://api.sprites.dev/v1/gateway/typesafe/<connection_id>` |
| `CLAIMWATCH_GITHUB_REPO` | `owner/name` the proposal targets |
| `CLAIMWATCH_GITHUB_GATEWAY_URL` | `https://api.sprites.dev/v1/gateway/github/<connection_id>` |

None of these are secrets. Connector credentials live in the Fly dashboard, and the gateway attaches them.

See [SECURITY.md](SECURITY.md) for the threat model.
