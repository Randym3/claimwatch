# START HERE (owner guide for Randy)

This is your checklist. The agent's instructions are in `MVP_OVERRIDES.md` (wins on conflicts), `CLAUDE.md`, and `AGENT_BUILD_INSTRUCTIONS.md` (full reference). `OWNER_SETUP.md` is the long version of this file. Use it only if you need detail.

**Deadline:** Sunday Nov 29, midnight PST. **Your target: submit by 6pm Sunday.**
**Qualifying minimum:** ClaimWatch running in a real Sprite + one real GitHub connector call (the approved issue).

## What's in this folder

| File | Who reads it | Purpose |
|---|---|---|
| `START_HERE.md` | You | This checklist |
| `MVP_OVERRIDES.md` | Claude Code | What to build now. Wins on any conflict. |
| `CLAUDE.md` | Claude Code (auto-loaded) | Short rules it follows every session |
| `AGENT_BUILD_INSTRUCTIONS.md` | Claude Code | Full spec and future design (reference) |
| `OWNER_SETUP.md` | You (optional) | Long-form account setup notes |
| `.mcp.json` | Claude Code | Registers the Go MCP server (once it's built) |
| `.claude/settings.json` | Claude Code | Permissions: what it can and can't run |
| `.claude/skills/investigate-billing/SKILL.md` | Claude Code | The investigation workflow for the demo |
| `config/clinic.example.json` | Both | Fictional clinic profile |
| `config/sources.allowlist.json` | Both | The only URLs the agent may fetch |
| `docs/STATUS.md` | Both | Progress log. Claude keeps it updated. |
| `.gitignore` | Git | Keeps data, secrets and licensed CMS files out of git |

---

## Tonight (Thu Nov 26), about 30 min of your time

### 1. Set up the project (5 min)

```bash
mkdir -p ~/projects
cd ~/projects
# unzip the kit here so you get ~/projects/claimwatch
unzip ~/Downloads/claimwatch-kit.zip
cd claimwatch
git init
git add .
git commit -m "Starter kit"
mkdir -p ~/claimwatch-data/ptp      # private data, outside the repo
claude
```

### 2. Paste this into Claude Code

> Read MVP_OVERRIDES.md first, then CLAUDE.md, START_HERE.md and AGENT_BUILD_INSTRUCTIONS.md. MVP_OVERRIDES.md wins on any conflict. Build only the MVP scope in its section 2, local and offline first. Private data dir is ~/claimwatch-data. Max additional spend is $0 beyond verified Fly credit. Never accept licenses, never call metered or write services without my explicit go-ahead, no secrets in chat, no real or employer data. Give me the short list of owner actions for tonight, then start the Go scaffold, synthetic fixtures and tests. Keep docs/STATUS.md current.

Approve commands one at a time. Don't turn on "allow all" or skip-permissions mode.

### 3. While it builds, do your account tasks

- [ ] **Fly billing self-check (5 min).** Go to fly.io/dashboard and pick the org with your gifted credit. Write the remaining balance, expiry date and the Sprites hourly rates (fly.io/pricing) into `docs/STATUS.md`. If the balance is there and the rates are small, you're cleared. Don't wait on email support.
- [ ] **Claude:** confirm extra usage is OFF in your Claude account settings.
- [ ] **GitHub:** create a new repo named `claimwatch` under your personal account. Keep it private for now and make sure Issues are enabled.
- [ ] **TypeSafe (Jev):** log in at console.typesafe.ai and check your credit balance and whether overages can happen. Don't create the connector yet.
- [ ] **CMS PTP files (10 min):** download the Medicare **practitioner** PTP edit table(s) for **v32.2 (effective Jul 1, 2026)** and **v32.3 (effective Oct 1, 2026)**. Start at cms.gov, search "NCCI PTP coding edits", and open the Practitioner PTP Edits tables. A license agreement pops up: **you** read it and accept. Claude must never do this step.
  - Start with just ONE matching table from each version, covering the same code range (the one with E/M codes in column 2 is a good pick). You don't need all 4.
  - Save them as `~/claimwatch-data/ptp/v322r0/` and `~/claimwatch-data/ptp/v323r0/`.
  - **Copy the direct ZIP link** you land on after accepting. You'll reuse it on Saturday to download inside the Sprite.
  - These files **never** go in git.

Tell Claude Code when the files are in place so it can build `import-ptp` against the real column format.

---

## Fri Nov 27: let Claude build, you review

Claude Code's goal for the day is a working local run, from importing the PTP files through to a draft proposal, all offline with Jev mocked.

- [ ] Run `make test` yourself and make sure it's green.
- [ ] Run the local demo Claude gives you and read the draft proposal. Does it clearly separate **confirmed facts**, **unknowns** and **simulated results**? If not, tell it to fix that.
- [ ] Skim `docs/STATUS.md`.

---

## Sat Nov 28: go live on a Sprite (protect this day)

### 1. Install the Sprite CLI and log in (on your Mac)

```bash
curl -fsSL https://sprites.dev/install.sh | sh   # read the script first if you like
sprite --help
sprite login
sprite list
```

### 2. Create exactly one Sprite

```bash
sprite create claimwatch-hacksgiving
sprite use claimwatch-hacksgiving
sprite console
```

Inside the Sprite, check what's installed: `go version` and `claude --version`.

### 3. Connectors (Fly dashboard → your org → Sprites → Connectors)

- [ ] **GitHub:** add it with OAuth. Give access only to the `claimwatch-hacksgiving` Sprite, not "all sprites". Add a path allow pattern for only your repo's issues (something like `/repos/YOUR_GITHUB_USERNAME/claimwatch/issues*`) and block everything else. Check the pattern syntax the dashboard shows you.
- [ ] **TypeSafeAI:** create an API key in console.typesafe.ai, then paste it **straight into the Fly dashboard** (never into chat or a file). Give access only to the `claimwatch-hacksgiving` Sprite.

### 4. Move the code into the Sprite

Easiest path: before pushing, run a secret scan (ask Claude Code locally to check that no keys, data or CMS files are tracked). Then push and **make the repo public** (judges need it public anyway). Inside the Sprite:

```bash
git clone https://github.com/YOUR_GITHUB_USERNAME/claimwatch.git
cd claimwatch
make build && make test
```

Then download the PTP files inside the Sprite using the ZIP links you copied on Thursday (you already accepted the license):

```bash
mkdir -p ~/claimwatch-data/ptp/v322r0 ~/claimwatch-data/ptp/v323r0
# curl -L -o ~/claimwatch-data/ptp/v322r0/ptp.zip "PASTE_LINK"
# curl -L -o ~/claimwatch-data/ptp/v323r0/ptp.zip "PASTE_LINK"
```

If a direct link doesn't work from the Sprite, ask Claude Code to check `sprite --help` for a supported file-copy command.

### 5. Run the agent live

```bash
./bin/claimwatch init --demo
./bin/claimwatch import-ptp --file ~/claimwatch-data/ptp/v322r0/ptp.zip --version v322r0
./bin/claimwatch import-ptp --file ~/claimwatch-data/ptp/v323r0/ptp.zip --version v323r0
claude
```

In Claude: run `/login` if needed (use the normal login, no API key) and `/mcp` to confirm the `claimwatch` server is connected. Then paste the demo prompt from `MVP_OVERRIDES.md` section 7.

### 6. Approve and publish (you, not Claude)

Exit Claude first. Then:

```bash
./bin/claimwatch proposal show PROPOSAL_ID
./bin/claimwatch proposal publish PROPOSAL_ID --digest THE_SHA256_SHOWN
```

Check that the issue appears on GitHub. **That's your qualifying moment.** Screenshot it.

---

## Sun Nov 29: record, submit, clean up

- [ ] **By 2pm:** record a 2 to 3 min video showing: the Sprite name, Claude Code calling the tools, the CMS source, the Jev triage, the synthetic simulation, you approving, and the GitHub issue. Say out loud that it uses "synthetic data only, not a HIPAA compliance claim".
- [ ] README polished (Claude can draft it). Run one last secret scan.
- [ ] Post the video on X or LinkedIn tagging **@flydotio**.
- [ ] **Submit by 6pm** at fly.io/hacksgiving (Google Form: code link, demo link, 1 to 2 sentence description).
- [ ] After submitting: export anything you want to keep, then `sprite destroy` the project Sprite (check the exact name first). Check the Fly bill on Dec 1.

## Suggested description for the form

> ClaimWatch is a personal healthcare billing agent on Fly.io Sprites. Claude Code uses custom Go MCP tools to read official CMS Medicare updates, triage them with Jev, diff real NCCI rule versions, simulate the impact on synthetic claims, and open a human-approved GitHub issue for engineering.

Only mention what actually worked.

## If you get stuck

Give Claude the exact error with any secrets removed, and ask it to check the official docs. Never let it guess commands, accept licenses, or turn on paid services to get around a blocker.

**Behind schedule?** Cut in this order: Slack, then Jev, then polish. Never cut the Sprite + GitHub issue.
