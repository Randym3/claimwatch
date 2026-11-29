# Security and data handling

ClaimWatch is a hackathon demo. It uses **synthetic data only** and is designed with PHI isolation in mind. It is not HIPAA compliant, certified or production-ready.

## Data

- Claims are synthetic. They use `SYN-` IDs and carry no patient fields. The loader rejects any field outside a closed list, as well as claims not marked synthetic. There is no route for importing real claims.
- Only public CMS text and the fictional clinic profile are sent to Jev, never claims.
- GitHub issues contain aggregate counts, code families and invented `SYN-` IDs. Individual licensed code pairs stay local.
- Licensed CMS PTP files and derived rows live in `~/claimwatch-data`, outside git. The CLI refuses to use a data dir or import file located inside a git checkout.

## Threats and controls

| Threat | Control |
|---|---|
| Prompt injection in fetched pages | Excerpts are labeled untrusted. No tool can write externally, approve, run shell commands or fetch arbitrary URLs |
| SSRF / arbitrary fetch | Tools take an allowlist ID, not a URL. HTTPS only, same-host redirects only, timeouts and size caps |
| Model-invented rules | Rule rows come only from owner-imported CMS files or labeled fictional fixtures. No tool accepts rule rows |
| Unapproved GitHub write | No MCP tool publishes. The publish command requires the exact SHA-256 digest of target + title + body, an interactive confirmation, and one action per proposal. An unknown outcome blocks retry |
| Repeat metered calls | Jev results are cached by text hash and schema version. A local daily allowance is reserved before each call. Failures are not retried |
| Secrets | No keys in code, config, prompts or logs. The Sprites gateway attaches credentials. Logs carry allowlisted fields only, to stderr |
| Malicious archive | Path-traversal and symlink checks, size caps, one level of nesting |

## Known limits (honest)

- **The approval CLI is a soft boundary.** Claude Code and the owner CLI run as the same user on the same Sprite, and Sprites connector grants apply per Sprite, not per process. `.claude/settings.json` denies `proposal publish` to the agent, and no MCP tool can write to GitHub. Strong separation would need separate identities or an external approval gate.
- **The GitHub connector is broader than ClaimWatch needs.** The OAuth grant has scopes `repo` and `read:org` (all of the owner's repos, read and write). The Fly dashboard (checked 2026-11-27) offers no per-path or per-repo restriction, only which Sprites may use a connection. Controls in place: the connection is limited to the Sprite name prefix `claimwatch-hacksgiving`; the app only ever POSTs to `/repos/<CLAIMWATCH_GITHUB_REPO>/issues` and only from the owner's `proposal publish`. The owner should remove the connector (or revoke the Fly app in GitHub settings) after the demo.
- **The TypeSafe connector** forwards only `POST /v1/systemone` and `GET /v1/models` (Fly-enforced), is limited to the same Sprite prefix, and the TypeSafe account is prepaid ($4, no overage).
- DNS-rebinding and private-address checks beyond the exact-URL allowlist are future work.
- PTP deletion dates are treated as inclusive (the last day an edit applies), inferred from the CMS files (D-012). Verify this against the CMS file notes.
- **Remote Control (phone access, D-030)** stores the session transcript on Anthropic servers while connected. That's acceptable only because all data is synthetic. Anyone signed in to the owner's claude.ai account on a device can drive the session. No new credential is created, and publishing stays a terminal-only owner step.

## If real data appears

Stop, don't transmit it further, and tell the owner. Don't silently delete evidence.
