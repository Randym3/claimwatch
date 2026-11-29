# Demo: prompt and video outline

## Start a session you can reach from your phone

From the Mac: `sprite console -s claimwatch-hacksgiving`, then inside the Sprite:

```bash
cd ~/claimwatch && . ~/claimwatch.env && claude --remote-control "ClaimWatch"
```

Check that `/mcp` lists **claimwatch ✔ 6 tools**. If it's missing, the project MCP server was declined once. Set `"enabledMcpjsonServers": ["claimwatch"]` in `.claude/settings.local.json` (gitignored) and restart. Then open **ClaimWatch** in the Claude app (Code tab). Keep the terminal open: the Sprite pauses about 30 seconds after the last activity.

## Demo prompt

> Check for upcoming Medicare practitioner PTP edit changes. Fetch the official CMS announcement for the January 1, 2027 update and triage it with Jev. Since v33.0 files may not be published yet, diff the last two published versions we imported (v32.2 to v32.3) for our clinic's code range and simulate their impact on our synthetic claims. Clearly separate confirmed facts, unknowns and simulated results, then draft an engineering proposal. Do not publish anything.

Expected tool sequence: `get_clinic_profile` → `fetch_official_source` → `classify_update` → `diff_rule_versions` → `simulate_claims` → `create_proposal`. The draft stays local. Publishing is an owner-only terminal step (`claimwatch proposal show ID`, then `proposal publish ID --digest SHA256`).

## Video outline (2–3 min)

1. **Hook:** what ClaimWatch is, in one sentence.
2. **Problem:** quarterly NCCI PTP updates, over a million rules, and denials when systems lag.
3. **Live ask:** show the Sprite name, then the phone prompt and the tool calls.
4. **Findings:** Jev triage; 2,050 added edits in v32.2 → v32.3 for the clinic's codes; 1 of 31 synthetic claims moves from `no_matching_edit` to `review`; v33.0 impact is `unknown`.
5. **Human in charge:** draft → digest confirmation → owner publishes → issue #1; the independent oracle matched 62/62.
6. **Close:** "Synthetic data only, not a HIPAA compliance claim," and no payment predictions.
