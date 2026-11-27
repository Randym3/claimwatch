// Package proposal builds local, immutable engineering-proposal drafts.
// Evidence sections are generated from stored data (sources, diffs,
// simulations), never from model text. The agent supplies only its written
// findings. Nothing here writes to any external service.
package proposal

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"claimwatch/internal/claims"
	"claimwatch/internal/rules"
	"claimwatch/internal/source"
	"claimwatch/internal/store"
)

// PlaceholderRepo is used when no target repo is configured. Publish refuses it.
const PlaceholderRepo = "OWNER/claimwatch"

var repoRe = regexp.MustCompile(`^[A-Za-z0-9-]{1,39}/[A-Za-z0-9._-]{1,100}$`)

// ValidRepo checks owner/name format.
func ValidRepo(s string) bool { return repoRe.MatchString(s) }

// Input is what the agent may supply.
type Input struct {
	Title            string   `json:"title"`
	SourceVersionIDs []int64  `json:"source_version_ids"`
	DiffFrom         string   `json:"diff_from_version,omitempty"`
	DiffTo           string   `json:"diff_to_version,omitempty"`
	SimulationRunID  string   `json:"simulation_run_id,omitempty"`
	Confirmed        []string `json:"confirmed"`
	Unknown          []string `json:"unknown"`
	Simulated        []string `json:"simulated"`
	Assumptions      []string `json:"assumptions"`
	ProposedWork     []string `json:"proposed_work"`
	TestRefs         []string `json:"test_refs"`
}

// Proposal is a stored draft.
type Proposal struct {
	ID         string `json:"proposal_id"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
	TargetRepo string `json:"target_repo"`
	Title      string `json:"title"`
	Body       string `json:"body"`
	Digest     string `json:"digest"`
	Content    string `json:"-"`
}

// Limits on agent-written text.
const (
	maxItems   = 12
	maxItemLen = 600
	maxTitle   = 120
)

var (
	commentRe = regexp.MustCompile(`(?s)<!--.*?-->|<!--|-->`)
	mentionRe = regexp.MustCompile(`@([A-Za-z0-9])`)
	ctrlRe    = regexp.MustCompile(`[\x00-\x08\x0b-\x1f\x7f]`)
)

// clean neutralizes GitHub mentions and HTML comments and bounds length.
func clean(s string, n int) string {
	s = ctrlRe.ReplaceAllString(s, "")
	s = commentRe.ReplaceAllString(s, "")
	s = mentionRe.ReplaceAllString(s, "@​$1")
	s = strings.TrimSpace(s)
	if len(s) > n {
		s = s[:n] + "..."
	}
	return s
}

func cleanList(xs []string, field string) ([]string, error) {
	if len(xs) > maxItems {
		return nil, fmt.Errorf("%s has %d items, max %d", field, len(xs), maxItems)
	}
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		if c := clean(x, maxItemLen); c != "" {
			out = append(out, c)
		}
	}
	return out, nil
}

// Create validates references, renders the body and stores a draft.
func Create(ctx context.Context, db *sql.DB, in Input, targetRepo string) (Proposal, error) {
	var p Proposal
	if targetRepo == "" {
		targetRepo = PlaceholderRepo
	}
	if !ValidRepo(targetRepo) {
		return p, fmt.Errorf("invalid target repo %q", targetRepo)
	}
	title := clean(in.Title, maxTitle)
	if title == "" {
		return p, errors.New("title is required")
	}
	if len(in.SourceVersionIDs) == 0 {
		return p, errors.New("at least one source_version_id is required (fetch an official source first)")
	}
	lists := map[string]*[]string{"confirmed": &in.Confirmed, "unknown": &in.Unknown, "simulated": &in.Simulated,
		"assumptions": &in.Assumptions, "proposed_work": &in.ProposedWork, "test_refs": &in.TestRefs}
	for name, l := range lists {
		c, err := cleanList(*l, name)
		if err != nil {
			return p, err
		}
		*l = c
	}
	if len(in.ProposedWork) == 0 {
		return p, errors.New("proposed_work is required")
	}

	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("> Drafted by the ClaimWatch agent from synthetic data only. Designed with PHI isolation in mind; not a HIPAA compliance claim. ")
	w("Simulation results are not payment, coverage or coding determinations. Owner review required.\n\n")

	w("## Evidence (generated from stored records)\n\n")
	ids := append([]int64(nil), in.SourceVersionIDs...)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		sv, err := source.Get(ctx, db, id)
		if err != nil {
			return p, err
		}
		w("- **%s** (%s)\n  - URL: %s\n  - SHA-256: `%s`, fetched %s\n", sv.Title, sv.Publisher, sv.URL, sv.SHA256, sv.FetchedAt)
		w("  - Publication date: %s; effective date: %s; implementation date: %s (%s)\n",
			orUnknown(sv.PublicationDate), orUnknown(sv.EffectiveDate), orUnknown(sv.ImplementationDate), sv.DatesOrigin)
		if c, ok := latestClassification(ctx, db, id); ok {
			w("  - Triage: %s\n", c)
		}
	}
	w("\n")

	if in.DiffFrom != "" || in.DiffTo != "" {
		d, err := rules.Diff(ctx, db, in.DiffFrom, in.DiffTo, 1)
		if err != nil {
			return p, err
		}
		kind := "CMS PTP files imported by the owner"
		if d.From.Kind == rules.KindFictional {
			kind = "FICTIONAL fixtures, not CMS data"
		}
		w("## Rule version diff: %s -> %s (%s)\n\n", d.From.ID, d.To.ID, kind)
		w("- Import filter: `%s`\n", d.To.Filter)
		for _, v := range []rules.Version{d.From, d.To} {
			for _, f := range v.Files {
				w("- %s file `%s` SHA-256 `%s`\n", v.ID, f.Name, f.SHA256)
			}
			if len(v.Col1Ranges) > 0 {
				var rs []string
				for _, r := range v.Col1Ranges {
					rs = append(rs, r.Min+"-"+r.Max)
				}
				w("- %s column 1 ranges imported: %s\n", v.ID, strings.Join(rs, ", "))
			}
		}
		cats := sortedCats(d.Counts)
		if len(cats) == 0 {
			w("- No differences in the imported range.\n")
		}
		for _, c := range cats {
			w("- %s: %d (largest code families: %s)\n", c, d.Counts[c], topFamilies(d.TopFamilies[c], 10))
		}
		w("- Deletion dates: %s\n\n", d.DeletionSemantic)
	}

	if in.SimulationRunID != "" {
		sim, err := claims.GetRun(ctx, db, in.SimulationRunID)
		if err != nil {
			return p, err
		}
		w("## Simulation %s\n\n", sim.RunID)
		w("- %s\n- Fixture set `%s`: %d synthetic claims, %d lines; baseline `%s`, candidate `%s`\n",
			sim.Label, sim.FixtureSet, sim.ClaimsEvaluated, sim.LinesEvaluated, sim.BaselineVersion.ID, sim.CandidateVersion.ID)
		w("- Baseline: %s\n- Candidate: %s\n- Changed: %s; unchanged: %d\n",
			countStr(sim.BaselineCounts), countStr(sim.CandidateCounts), countStr(sim.Transitions), sim.Unchanged)
		if len(sim.ChangedClaims) > 0 {
			var ex []string
			for _, t := range sim.ChangedClaims {
				ex = append(ex, t.ClaimID)
			}
			w("- Example synthetic claims: %s\n", strings.Join(ex, ", "))
		}
		w("- Determinism digest: `%s`\n\n", sim.DeterminismDigest)
	}

	section := func(h string, xs []string) {
		if len(xs) == 0 {
			return
		}
		w("## %s\n\n", h)
		for _, x := range xs {
			w("- %s\n", x)
		}
		w("\n")
	}
	w("---\n_Sections below were written by the agent. The owner must review them before publishing._\n\n")
	section("Confirmed", in.Confirmed)
	section("Unknown", in.Unknown)
	section("Simulated", in.Simulated)
	section("Assumptions", in.Assumptions)
	section("Proposed engineering work", in.ProposedWork)
	section("Regression tests", in.TestRefs)

	content, _ := json.Marshal(struct {
		Input  Input  `json:"input"`
		Repo   string `json:"target_repo"`
		Body   string `json:"body"`
		Schema string `json:"schema"`
	}{in, targetRepo, b.String(), "proposal-v1"})
	idSum := sha256.Sum256(content)
	p = Proposal{ID: "PROP-" + hex.EncodeToString(idSum[:])[:12], Status: "draft", CreatedAt: store.Now(), TargetRepo: targetRepo, Title: title, Content: string(content)}
	p.Body = b.String() + fmt.Sprintf("\n<!-- claimwatch:proposal=%s -->\n", p.ID)
	p.Digest = Digest(p.TargetRepo, p.Title, p.Body)

	if existing, err := Get(ctx, db, p.ID); err == nil {
		return existing, nil // identical content: idempotent
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO proposals (id, created_at, status, target_repo, title, body, content, digest) VALUES (?,?,?,?,?,?,?,?)`,
		p.ID, p.CreatedAt, p.Status, p.TargetRepo, p.Title, p.Body, p.Content, p.Digest); err != nil {
		return p, err
	}
	return p, nil
}

// Digest is the SHA-256 over the exact external action: target, title, body.
func Digest(repo, title, body string) string {
	canon, _ := json.Marshal([]string{"github_issue", repo, title, body})
	s := sha256.Sum256(canon)
	return hex.EncodeToString(s[:])
}

// Get loads a proposal.
func Get(ctx context.Context, db *sql.DB, id string) (Proposal, error) {
	var p Proposal
	err := db.QueryRowContext(ctx, `SELECT id, status, created_at, target_repo, title, body, content, digest FROM proposals WHERE id = ?`, id).
		Scan(&p.ID, &p.Status, &p.CreatedAt, &p.TargetRepo, &p.Title, &p.Body, &p.Content, &p.Digest)
	if errors.Is(err, sql.ErrNoRows) {
		return p, fmt.Errorf("proposal %q not found", id)
	}
	return p, err
}

// List returns all proposals, newest first.
func List(ctx context.Context, db *sql.DB) ([]Proposal, error) {
	rs, err := db.QueryContext(ctx, `SELECT id FROM proposals ORDER BY created_at DESC, id`)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rs.Next() {
		var id string
		rs.Scan(&id)
		ids = append(ids, id)
	}
	rs.Close()
	var out []Proposal
	for _, id := range ids {
		p, err := Get(ctx, db, id)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func latestClassification(ctx context.Context, db *sql.DB, svID int64) (string, bool) {
	var provider, raw string
	err := db.QueryRowContext(ctx, `SELECT provider, result FROM classifications WHERE source_version_id = ? ORDER BY id DESC LIMIT 1`, svID).Scan(&provider, &raw)
	if err != nil {
		return "", false
	}
	var r struct {
		Model   string `json:"model"`
		Live    bool   `json:"live"`
		Answers map[string]struct {
			Noul       *float64 `json:"probability_yes"`
			Choice     string   `json:"choice"`
			Confidence *float64 `json:"confidence"`
			MockValue  string   `json:"mock_value"`
		} `json:"answers"`
	}
	if json.Unmarshal([]byte(raw), &r) != nil {
		return "", false
	}
	names := make([]string, 0, len(r.Answers))
	for k := range r.Answers {
		names = append(names, k)
	}
	sort.Strings(names)
	var parts []string
	for _, k := range names {
		a := r.Answers[k]
		switch {
		case a.MockValue != "":
			parts = append(parts, fmt.Sprintf("%s=%s", k, a.MockValue))
		case a.Choice != "" && a.Confidence != nil:
			parts = append(parts, fmt.Sprintf("%s=%s (confidence %.2f)", k, a.Choice, *a.Confidence))
		case a.Noul != nil:
			parts = append(parts, fmt.Sprintf("%s: P(yes)=%.2f", k, *a.Noul))
		}
	}
	label := "MOCK (local heuristic, not Jev)"
	if r.Live {
		label = "Jev " + r.Model + " via Sprites connector (model probabilities, not verified accuracy)"
	}
	return label + ": " + strings.Join(parts, "; "), true
}

// topFamilies renders the n largest family pairs and how many were left out.
func topFamilies(fs []rules.FamilyCount, n int) string {
	var parts []string
	for i, f := range fs {
		if i == n {
			break
		}
		parts = append(parts, fmt.Sprintf("%s %d", f.Family, f.Count))
	}
	out := strings.Join(parts, ", ")
	if len(fs) > n {
		out += fmt.Sprintf(", and %d more", len(fs)-n)
	}
	return out
}

func orUnknown(s *string) string {
	if s == nil {
		return "unknown"
	}
	return *s
}

func sortedCats(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func countStr(m map[string]int) string {
	if len(m) == 0 {
		return "none"
	}
	var parts []string
	for _, k := range sortedCats(m) {
		parts = append(parts, fmt.Sprintf("%s %d", k, m[k]))
	}
	return strings.Join(parts, ", ")
}
