# ClaimWatch — Owner setup and launch checklist

**Start here.** You already have Claude, TypeSafeAI, Discord, GitHub and Fly.io accounts. Do not purchase anything. The only account you may still need is Tavily (optional free tier). This is a personal hackathon demo using synthetic data, not a deployment for your employer.

## 1. Start Claude Code locally tonight (no cloud resource creation)

Download and unzip the ClaimWatch kit. In your Mac terminal, create a fresh project and copy the two Markdown files into it. Adjust the Downloads path if your browser extracted the kit elsewhere.

```bash
mkdir -p ~/projects/claimwatch
cd ~/projects/claimwatch
cp ~/Downloads/claimwatch-kit/AGENT_BUILD_INSTRUCTIONS.md .
cp ~/Downloads/claimwatch-kit/OWNER_SETUP.md .
git init
claude
```

If Claude Code is not installed, use its official installation documentation at https://code.claude.com/docs/en/quickstart. If you already have a project directory, use that instead only if it contains no employer data and is dedicated to this demo.

Paste this exact starter message into Claude Code:

> Read AGENT_BUILD_INSTRUCTIONS.md and OWNER_SETUP.md in full. Implement ClaimWatch as specified. Start with read-only preflight and local/offline development. Create CLAUDE.md, the Go MCP server, synthetic fixtures, deterministic rule tests, connector adapters and documentation. My maximum additional spend is $0. Do not provision, wake or call a metered service until hard billing protection or equivalent no-charge coverage is verified and I explicitly approve. No employer data, real claims, secrets in prompts, or unapproved external writes. Give me a short list of account actions I must perform and keep working locally while I handle them. Prioritize one end-to-end demo over optional features.

Claude can help you install Go, create code, test and document the project. Review any requested shell commands. Do not enable blanket permissions or dangerously skip permissions. Don't send keys to Claude or paste them into its conversation.

## 2. Verify spending protections (before creating any Sprite or testing live APIs)

Open https://fly.io/dashboard and choose the organization that received your gifted balance. Check:

- [ ] Current eligible gifted balance and exact expiration date/time/timezone.
- [ ] Existing usage, pending charges and resources already consuming the balance.
- [ ] Sprite plan, active/warm compute, storage and checkpoint prices.
- [ ] Whether the balance or Hacksgiving allowance covers the particular project resource.
- [ ] Written confirmation of a hard stop or other enforceable protection against extra charges, including after expiry and delayed usage.

Fly.io's published Free plan includes $5/month but can roll into paid usage. It is not a hard spending cap. The annual reservation route was already rejected; do not retry it. If enforceable no-charge coverage cannot be established, stay local. The hackathon requires a real Sprite and connector, so local-only work would not satisfy the published requirements, but it still makes a useful portfolio project.

If unclear, contact Fly via its official support/billing channel or the Hacksgiving contact `customer-success@email.fly.io`. Suggested message:

> Hi Fly team, I received gifted Fly.io balance during an interview and would like to use a single Sprite for Hacksgiving. I can't incur any additional charges. Can you confirm the remaining eligible allowance, expiration time, whether it covers Sprite compute/storage/connectors, and whether there is a provider-enforced way to stop all paid usage before any out-of-pocket charge? I understand annual reservations aren't eligible. Thank you!

Also check your Claude account usage settings: extra usage must be disabled; do not enable API billing. TypeSafeAI: inspect available credits, expiration and whether paid overages can occur. Tavily: use free allocation without adding payment method or enabling pay-as-you-go. Do not assume the accounts are free just because you already have them.

## 3. GitHub — create one personal demo repository

1. Open https://github.com/new and create `claimwatch` under your personal account (private during development is fine).
2. Keep the demo billing engine in this repo. A second repository is not necessary.
3. Ensure the owner can create issues; enable Issues if disabled.
4. Do not give access to work repositories or organization accounts.
5. In Fly dashboard, select the authorized org → Sprites → Connectors → Add connector → GitHub. Review requested permissions and authorize only the demo repository if the UI supports it. Use the narrowest scope possible. If a connector requires broad permissions, stop and assess rather than accept them blindly.
6. Leave write access denied until the demo owner approval step. Only grant the intended Sprite; restrict paths/methods where supported. If safe read/write separation isn't available, use a temporary write grant for the owner-only publish step, then revoke it. Do not have Claude run while the owner-only write grant is enabled.

No GitHub personal access token needs to be pasted into Claude for the official OAuth connector. Use local Git authentication through your normal trusted login separately if needed. Publish a reviewed repository for judges at the end, never private runtime data or credentials.

## 4. TypeSafeAI / Jev — you have the correct account

1. Open https://console.typesafe.ai/playground and sign in. Verify account balance and overage protection before testing anything.
2. Use the console's API-key management interface (check current UI labels) to create a dedicated project key if eligible.
3. Open Fly dashboard → your org → Sprites → Connectors → Add connector → **TypeSafeAI**.
4. Paste the key directly into Fly's connector configuration. Do not put the key in a file or chat.
5. Restrict access to the project Sprite only, using the exact project name/prefix or unique project label. Disable Allow all sprites.
6. Open the connector details and keep the API Usage example handy. Share only the redacted request shape, never credentials, with Claude. The native connector supports Jev typed decisions and listing model aliases. The actual dashboard example determines the gateway URL and supported request schema.
7. After billing approval, run one minimal public-document classification test. A playground test or connector Test button may consume credit too. Don't test repeatedly.

Official guide: https://fly.io/sprites/jev/

## 5. Tavily — optional account (you didn't mention already having it)

1. Go to https://app.tavily.com/ and sign up only for the free allocation if you want search discovery.
2. Published allowance is 1,000 credits per month; basic search currently uses 1 credit. Do not add billing or enable pay-as-you-go.
3. Generate a dedicated key; add Tavily from the Fly Sprites Connectors catalog. Paste the key there directly and restrict access to ClaimWatch.
4. After approval, run one basic search from the authorized Sprite using the dashboard example. Use CMS/CDC-only search parameters and no advanced search/extraction/crawl.
5. If unavailable or unsafe to use, skip Tavily. ClaimWatch can directly fetch its allowlisted official CMS sources.

Pricing: https://docs.tavily.com/documentation/api-credits

## 6. Discord — notifications first, no full chatbot required

You can do the first part without a bot account or hosting a public service.

1. In Discord, create your own private server, e.g. `ClaimWatch Lab`.
2. Create a private text channel `#regulatory-alerts`. Only invite authorized demo users; never use a workplace server.
3. For a simple outbound notification, open channel settings → Integrations → Webhooks → New Webhook. Set its name to ClaimWatch. Keep the webhook URL secret: it is a credential.
4. Check Fly's custom connector (Custom API or Link, as available) for compatibility with Discord webhook path-based authentication. Do not paste the secret webhook URL into agent prompts or source control. If Fly cannot keep the webhook credential outside the agent, use the owner-controlled notifier described in the build spec or just manually post the generated summary. Never expose a webhook through a public file.
5. Grant only the approved project Sprite/channel scope. Preview the exact message and authorize one test after billing gates pass. No PHI, raw claim rows, or employer identifiers in messages.

Optional stretch: create a Discord application at https://discord.com/developers/applications. Set it up for your own guild, no public installation and no administrator/message-content permissions. Give Claude only non-secret application ID/public key/guild/channel/user IDs as needed. Bot token and interaction tokens are secrets. Let Claude implement signed HTTP interactions after the main demo works. `/status` and `/briefing` are enough; `/investigate` can queue a task for you to run in Claude. Do not make a subscription-backed unattended LLM bot. Cold Sprite wake may exceed Discord's interaction response deadline; skip inbound integration if that happens rather than paying for an always-on host.

Discord API guide: https://docs.discord.com/developers/interactions/receiving-and-responding

## 7. Fly.io Sprite — only after the billing gate is satisfied

Official instructions: https://docs.fly.io/sprites/quickstart

The `sprite` CLI is different from `flyctl`. First install only the CLI on your Mac (review the official installer or use documented manual installation):

```bash
curl -fsSL https://sprites.dev/install.sh | sh
sprite --help
sprite login
sprite list
```

`login` opens the normal Fly authentication flow. Verify active organization using the CLI help and dashboard before resource creation. Listing is for inventory only; don't open/wake an existing Sprite accidentally. Do not run the following until spending protection is confirmed and you explicitly approve:

```bash
sprite create claimwatch-hacksgiving
sprite use claimwatch-hacksgiving
sprite console
```

Inside the Sprite, confirm `go version` and `claude --version`. Claude Code is preinstalled according to Hacksgiving's page, but check your actual environment. Sign in through its native Anthropic flow; never copy your subscription OAuth token or API key to a custom service. Follow Claude's normal prompts and `/status` to check account. Don't enable extra usage.

Ask your local coding agent to explain the supported source transfer method, then move your clean repo to the Sprite (e.g., through approved GitHub access or documented transfer). Do not transfer ~/.claude credentials, work files, private databases or environment dumps. The local agent can guide you; the final ClaimWatch agent must actually be run inside the Sprite.

## 8. Run the finished agent

Claude will implement these commands; they aren't installed by this guide. From your project directory **inside the authorized Sprite**:

```bash
make build
make test
./bin/claimwatch init --demo
./bin/claimwatch seed --fixture-set medicare-ptp-demo
claude
```

Use `/mcp` in Claude Code to check that the ClaimWatch Go MCP server is connected. Start with:

> Investigate Medicare's upcoming practitioner procedure-to-procedure billing changes, focusing on the January 1, 2027 NCCI update. Use our configured discovery and classification connectors within the approved budget, verify the official source, compare it with our fictional clinic profile and rule catalog, evaluate synthetic claims, and prepare an evidence-backed engineering proposal. Clearly label any unknown impact or simulated results. Do not publish or change billing rules.

Then review its proposal, exit the Claude session, and use the owner CLI to inspect the exact GitHub issue and proposal digest. Approve only if the evidence is valid, scope/date correct and no sensitive data included. Enable temporary write access if needed and only as authorized. The implementation agent will provide exact commands with observed proposal ID and hash; example placeholders are in the build spec. Send the approved Discord summary, then revoke temporary write access. A local draft is fine if approval or billing is blocked, but don't call it a live issue.

## 9. Your schedule and priority order

| Date | Target |
|---|---|
| Nov 26 | Download kit, local Claude build, account/billing verification |
| Nov 27 | Working MCP tools, synthetic tests, CMS research, Jev/Tavily integration |
| Nov 28 | Live Sprite demonstration if safe, GitHub issue, Discord notification, security review |
| Nov 29 | Record, publish, submit early, export and clean up |

If behind: skip inbound Discord, multiple agents, scheduling, embeddings, dashboard, second repository and checkpoints. Prioritize actual agent running on Sprite with one real official connector, one authoritative source, one meaningful validation example and one approved engineering recommendation. Never skip billing or privacy safeguards to meet deadline.

## 10. Submission and cleanup

- [ ] Record a 2–3 minute video: actual Sprite and Claude Code, source discovery, tool activity, Jev results if live, synthetic validation, human approval, GitHub issue and Discord summary if live.
- [ ] Verify every claim in the demo; label synthetic fixtures and mock integrations. No HIPAA-compliant claim.
- [ ] Inspect repo for secrets, runtime data, proprietary code sets, employer code or credentials before making it accessible. Review screenshots and terminal recording too.
- [ ] Post short demo on X, Bluesky, LinkedIn or Reddit, tagging `@flydotio`.
- [ ] Submit the code link, demo and short description through https://fly.io/hacksgiving/ before midnight PST on November 29. One entry per developer.
- [ ] Export code, synthetic fixtures and sanitized reports locally. Confirm files can open.
- [ ] Exit Claude, stop project sessions, revoke temporary connector grants and remove only project resources whose ongoing charges are not safely covered.
- [ ] If deleting the project Sprite after verified export, confirm exact organization/name first, then use `sprite destroy -s claimwatch-hacksgiving` per official CLI docs. This is destructive; do not execute before backup. Verify inventory and any residual storage/retention charges. Check pending bills; zero additional charges cannot be claimed until settled.

Submission does not require leaving a paid Sprite running indefinitely according to the published page; if judges require live access, ask the event team rather than accepting ongoing costs. Keep your video and reproducible source as the durable demo.

## What to tell Claude when it asks for configuration

Safe to share in a dedicated personal demo project: non-secret repo owner/name, unique Sprite name, fictional clinic profile, public source URLs, confirmed budget ceiling and expiration, redacted connector usage examples, non-secret Discord IDs.

Do not share: API keys, OAuth credentials, webhook URL, bot token, access tokens, patient data, work repository access, or confidential billing files. Credentials belong in provider login or approved secret storage, not in Markdown, Git or prompts.

If you get stuck, give Claude the exact redacted error and ask it to check the official docs. Do not let it invent commands or enable paid services to work around a blocker.
