// Package claims holds synthetic claims and the deterministic PTP simulator.
// Results are flag / review / no_matching_edit / not_applicable / unknown.
// They are simulations on synthetic data, never payment determinations.
package claims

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
	"time"

	"claimwatch/config"
	"claimwatch/internal/rules"
	"claimwatch/internal/store"
)

// Line is one service line.
type Line struct {
	Line      int      `json:"line"`
	Code      string   `json:"code"`
	Modifiers []string `json:"modifiers"`
	Units     int      `json:"units"`
}

// Claim is a synthetic professional claim. It has no patient fields by design.
type Claim struct {
	ID                string `json:"id"`
	FixtureSet        string `json:"fixture_set"`
	Synthetic         bool   `json:"synthetic"`
	Scenario          string `json:"scenario"`
	Payer             string `json:"payer"`
	Setting           string `json:"setting"`
	ClaimType         string `json:"claim_type"`
	ServiceDate       string `json:"service_date"`
	RenderingProvider string `json:"rendering_provider"`
	Lines             []Line `json:"lines"`
}

var (
	synIDRe = regexp.MustCompile(`^SYN-[A-Z0-9-]{3,40}$`)
	modRe   = regexp.MustCompile(`^[0-9A-Z]{2}$`)
)

// allowedFields is the closed set of claim fields. Anything else (a name,
// DOB, address, member ID, diagnosis narrative...) is rejected on load.
var allowedFields = map[string]bool{"id": true, "fixture_set": true, "synthetic": true, "scenario": true, "payer": true,
	"setting": true, "claim_type": true, "service_date": true, "rendering_provider": true, "lines": true}

// Validate enforces the synthetic provenance gate.
func (c Claim) Validate() error {
	if !c.Synthetic {
		return fmt.Errorf("claim %s is not marked synthetic", c.ID)
	}
	if !synIDRe.MatchString(c.ID) {
		return fmt.Errorf("claim id %q must be a SYN- id", c.ID)
	}
	if c.RenderingProvider != "" && !strings.HasPrefix(c.RenderingProvider, "SYN-") {
		return fmt.Errorf("claim %s provider must be a SYN- id", c.ID)
	}
	for _, l := range c.Lines {
		if !rules.ValidCode(l.Code) {
			return fmt.Errorf("claim %s line %d has invalid code %q", c.ID, l.Line, l.Code)
		}
		for _, m := range l.Modifiers {
			if !modRe.MatchString(m) {
				return fmt.Errorf("claim %s line %d has invalid modifier %q", c.ID, l.Line, m)
			}
		}
	}
	return nil
}

// ParseSet decodes and validates a fixture file. Unknown fields fail.
func ParseSet(raw []byte, wantSet string) ([]Claim, error) {
	var doc struct {
		Claims []json.RawMessage `json:"claims"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	out := make([]Claim, 0, len(doc.Claims))
	for _, rc := range doc.Claims {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(rc, &fields); err != nil {
			return nil, err
		}
		for k := range fields {
			if !allowedFields[k] {
				return nil, fmt.Errorf("claim field %q is not allowed (synthetic fixtures carry no patient data)", k)
			}
		}
		var c Claim
		if err := json.Unmarshal(rc, &c); err != nil {
			return nil, err
		}
		if c.FixtureSet != wantSet {
			return nil, fmt.Errorf("claim %s is in set %q, want %q", c.ID, c.FixtureSet, wantSet)
		}
		if err := c.Validate(); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// Seed replaces a fixture set in the database.
func Seed(ctx context.Context, db *sql.DB, set string, cs []Claim) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM synthetic_claims WHERE fixture_set = ?`, set); err != nil {
		return err
	}
	for _, c := range cs {
		b, err := json.Marshal(c)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO synthetic_claims (id, fixture_set, synthetic, data) VALUES (?,?,1,?)`, c.ID, set, string(b)); err != nil {
			return fmt.Errorf("seed %s: %w", c.ID, err)
		}
	}
	return tx.Commit()
}

// LoadSet reads a fixture set from the database.
func LoadSet(ctx context.Context, db *sql.DB, set string) ([]Claim, error) {
	rs, err := db.QueryContext(ctx, `SELECT data FROM synthetic_claims WHERE fixture_set = ? ORDER BY id`, set)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []Claim
	for rs.Next() {
		var s string
		if err := rs.Scan(&s); err != nil {
			return nil, err
		}
		var c Claim
		if err := json.Unmarshal([]byte(s), &c); err != nil {
			return nil, err
		}
		if err := c.Validate(); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rs.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("fixture set %q is empty; run ./bin/claimwatch init --demo", set)
	}
	return out, nil
}

// Result values.
const (
	Flag           = "flag"
	Review         = "review"
	NoMatchingEdit = "no_matching_edit"
	NotApplicable  = "not_applicable"
	Unknown        = "unknown"
)

// severity orders per-edit outcomes when a claim hits several edits.
var severity = map[string]int{NoMatchingEdit: 0, Unknown: 1, Review: 2, Flag: 3}

// ncciModifiers are modifiers commonly associated with PTP bypass. Their
// presence never turns an edit into a pass here; it only adds a note.
var ncciModifiers = map[string]bool{"25": true, "59": true, "XE": true, "XS": true, "XP": true, "XU": true, "91": true,
	"24": true, "57": true, "27": true, "E1": true, "E2": true, "E3": true, "E4": true, "FA": true, "F1": true, "F2": true,
	"F3": true, "F4": true, "F5": true, "F6": true, "F7": true, "F8": true, "F9": true, "LT": true, "RT": true, "LC": true,
	"LD": true, "RC": true, "LM": true, "RI": true, "TA": true, "T1": true, "T2": true, "T3": true, "T4": true, "T5": true,
	"T6": true, "T7": true, "T8": true, "T9": true}

// Hit is one edit that matched a pair of lines.
type Hit struct {
	Col1Line          int    `json:"col1_line"`
	Col2Line          int    `json:"col2_line"`
	Col1              string `json:"col1"`
	Col2              string `json:"col2"`
	ModifierIndicator string `json:"modifier_indicator"`
	Outcome           string `json:"outcome"`
	ReasonID          string `json:"reason_id"`
	Note              string `json:"note,omitempty"`
}

// ClaimResult is the outcome for one claim against one rule version.
type ClaimResult struct {
	ClaimID  string   `json:"claim_id"`
	Result   string   `json:"result"`
	Reasons  []string `json:"reasons,omitempty"`
	Hits     []Hit    `json:"hits,omitempty"`
	Scenario string   `json:"scenario,omitempty"`
}

// Scope is what the simulator treats as in scope.
type Scope struct {
	Payers    []string
	Setting   string
	ClaimType string
	// Confirmable reports whether the absence of an edit for the ordered
	// pair col1|col2 is meaningful: both codes passed the import filter and
	// col1 falls in an imported table. Unconfirmable pairs make the claim
	// unknown, never no_matching_edit.
	Confirmable func(col1, col2 string) bool
}

// ScopeFor builds the scope from the clinic profile for one rule version.
func ScopeFor(p config.ClinicProfile, v rules.Version, fictionalCodes map[string]bool) Scope {
	s := Scope{Payers: p.PayersInScope, Setting: p.Setting, ClaimType: p.ClaimType}
	if v.Kind == rules.KindFictional {
		s.Confirmable = func(a, b string) bool { return fictionalCodes[a] && fictionalCodes[b] }
	} else {
		s.Confirmable = func(a, b string) bool { return p.CodeRangeFilter.Matches(a, b) && v.CoversCol1(a) }
	}
	return s
}

// Evaluate runs one claim against a rule set at the claim's service date.
func Evaluate(c Claim, ix rules.Index, sc Scope) ClaimResult {
	res := ClaimResult{ClaimID: c.ID, Scenario: c.Scenario}
	if !contains(sc.Payers, c.Payer) {
		res.Result, res.Reasons = NotApplicable, []string{"R-SCOPE-PAYER: payer " + c.Payer + " is out of scope"}
		return res
	}
	if c.Setting != sc.Setting || c.ClaimType != sc.ClaimType {
		res.Result, res.Reasons = NotApplicable, []string{"R-SCOPE-SETTING: setting/claim type out of scope (practitioner PTP only)"}
		return res
	}
	if _, err := time.Parse("2006-01-02", c.ServiceDate); err != nil {
		res.Result, res.Reasons = Unknown, []string{"R-MISSING-DATE: service date missing or invalid"}
		return res
	}
	if len(c.Lines) == 0 {
		res.Result, res.Reasons = Unknown, []string{"R-MISSING-LINES: claim has no lines"}
		return res
	}
	var unconfirmed []string
	outcome := NoMatchingEdit
	seenCodes := map[string]int{}
	for _, l := range c.Lines {
		if prev, ok := seenCodes[l.Code]; ok {
			res.Reasons = append(res.Reasons, fmt.Sprintf("R-DUPLICATE-LINE: code repeated on lines %d and %d (PTP edits do not cover duplicates; MUE is out of scope)", prev, l.Line))
		} else {
			seenCodes[l.Code] = l.Line
		}
	}
	for _, a := range c.Lines {
		for _, b := range c.Lines {
			if a.Line == b.Line || a.Code == b.Code {
				continue
			}
			r, active, exists := ix.Lookup(a.Code, b.Code, c.ServiceDate)
			if !exists && sc.Confirmable != nil && !sc.Confirmable(a.Code, b.Code) {
				unconfirmed = append(unconfirmed, a.Code+"/"+b.Code)
			}
			if !active {
				continue
			}
			h := Hit{Col1Line: a.Line, Col2Line: b.Line, Col1: r.Col1, Col2: r.Col2, ModifierIndicator: r.ModifierIndicator}
			mods := ncciMods(a, b)
			switch r.ModifierIndicator {
			case "0":
				h.Outcome, h.ReasonID = Flag, "R-PTP-MOD0"
				if len(mods) > 0 {
					h.Note = "modifier(s) " + strings.Join(mods, ",") + " present, but indicator 0 allows no modifier override"
				}
			case "1":
				h.Outcome, h.ReasonID = Review, "R-PTP-MOD1"
				if len(mods) > 0 {
					h.Note = "modifier(s) " + strings.Join(mods, ",") + " present; a modifier may allow this, documentation review needed"
				} else {
					h.Note = "no NCCI-associated modifier on either line; a modifier may allow this only if documentation supports it"
				}
			case "9":
				h.Outcome, h.ReasonID = Unknown, "R-PTP-MOD9"
				h.Note = "indicator 9 on an active edit: follow the source; not evaluated"
			default:
				h.Outcome, h.ReasonID = Unknown, "R-PTP-MOD-UNRECOGNIZED"
			}
			res.Hits = append(res.Hits, h)
			if severity[h.Outcome] > severity[outcome] {
				outcome = h.Outcome
			}
		}
	}
	if len(unconfirmed) > 0 && severity[outcome] < severity[Unknown] {
		outcome = Unknown
		res.Reasons = append(res.Reasons, "R-PAIR-NOT-IMPORTED: column1/column2 pair(s) "+strings.Join(unconfirmed, ", ")+
			" fall outside the imported tables or code range, so a missing edit cannot be confirmed")
	}
	res.Result = outcome
	return res
}

func ncciMods(ls ...Line) []string {
	var out []string
	for _, l := range ls {
		for _, m := range l.Modifiers {
			if ncciModifiers[m] {
				out = append(out, m)
			}
		}
	}
	return out
}

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

// Transition is a claim whose result differs between baseline and candidate.
type Transition struct {
	ClaimID   string      `json:"claim_id"`
	Scenario  string      `json:"scenario"`
	Baseline  ClaimResult `json:"baseline"`
	Candidate ClaimResult `json:"candidate"`
}

// Simulation is the aggregate comparison of two rule versions.
type Simulation struct {
	RunID             string         `json:"run_id"`
	Label             string         `json:"label"`
	FixtureSet        string         `json:"fixture_set"`
	BaselineVersion   rules.Version  `json:"baseline_version"`
	CandidateVersion  rules.Version  `json:"candidate_version"`
	ClaimsEvaluated   int            `json:"claims_evaluated"`
	LinesEvaluated    int            `json:"lines_evaluated"`
	BaselineCounts    map[string]int `json:"baseline_counts"`
	CandidateCounts   map[string]int `json:"candidate_counts"`
	Transitions       map[string]int `json:"transitions"`
	ChangedClaims     []Transition   `json:"changed_claims"`
	Unchanged         int            `json:"unchanged"`
	Disclaimer        string         `json:"disclaimer"`
	DeterminismDigest string         `json:"determinism_digest"`
}

// Compare simulates every claim in a set against two rule versions.
// Candidate rules are only read; nothing is written to rule tables.
func Compare(ctx context.Context, db *sql.DB, profile config.ClinicProfile, set, baseID, candID string, exampleLimit int) (Simulation, error) {
	var sim Simulation
	bv, err := rules.GetVersion(ctx, db, baseID)
	if err != nil {
		return sim, err
	}
	cv, err := rules.GetVersion(ctx, db, candID)
	if err != nil {
		return sim, err
	}
	if bv.Kind != cv.Kind {
		return sim, errors.New("baseline and candidate must both be CMS imports or both be fictional fixtures")
	}
	if bv.Kind == rules.KindFictional && set != "fictional-demo" {
		return sim, errors.New("fictional rule versions run only against the fictional-demo fixture set")
	}
	if bv.Kind == rules.KindCMS && set == "fictional-demo" {
		return sim, errors.New("CMS rule versions run against the clinic-demo fixture set, not fictional codes")
	}
	cs, err := LoadSet(ctx, db, set)
	if err != nil {
		return sim, err
	}
	base, err := rules.Load(ctx, db, baseID)
	if err != nil {
		return sim, err
	}
	cand, err := rules.Load(ctx, db, candID)
	if err != nil {
		return sim, err
	}
	fxCodes := map[string]bool{}
	for _, m := range []map[string]rules.Row{base, cand} {
		for _, r := range m {
			fxCodes[r.Col1], fxCodes[r.Col2] = true, true
		}
	}
	bsc, csc := ScopeFor(profile, bv, fxCodes), ScopeFor(profile, cv, fxCodes)
	bix, cix := rules.NewIndex(base), rules.NewIndex(cand)
	if exampleLimit <= 0 || exampleLimit > 30 {
		exampleLimit = 5
	}
	label := "SIMULATED on synthetic claims against real CMS PTP rule versions"
	if bv.Kind == rules.KindFictional {
		label = "SIMULATED on synthetic claims against FICTIONAL rule fixtures (not CMS data)"
	}
	sim = Simulation{Label: label, FixtureSet: set, BaselineVersion: bv, CandidateVersion: cv,
		BaselineCounts: map[string]int{}, CandidateCounts: map[string]int{}, Transitions: map[string]int{},
		Disclaimer: "Synthetic data only. Results are rule-edit simulations, not payment, coverage or coding determinations."}
	var all []Transition
	for _, c := range cs {
		sim.ClaimsEvaluated++
		sim.LinesEvaluated += len(c.Lines)
		b := Evaluate(c, bix, bsc)
		k := Evaluate(c, cix, csc)
		sim.BaselineCounts[b.Result]++
		sim.CandidateCounts[k.Result]++
		if b.Result == k.Result && hitsEqual(b.Hits, k.Hits) {
			sim.Unchanged++
			continue
		}
		key := b.Result + "->" + k.Result
		sim.Transitions[key]++
		all = append(all, Transition{ClaimID: c.ID, Scenario: c.Scenario, Baseline: b, Candidate: k})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ClaimID < all[j].ClaimID })
	digest := sha256.New()
	enc, _ := json.Marshal(struct {
		B, C, T map[string]int
		All     []Transition
	}{sim.BaselineCounts, sim.CandidateCounts, sim.Transitions, all})
	digest.Write(enc)
	sim.DeterminismDigest = hex.EncodeToString(digest.Sum(nil))
	if len(all) > exampleLimit {
		all = all[:exampleLimit]
	}
	sim.ChangedClaims = all
	sim.RunID = "SIM-" + sim.DeterminismDigest[:12]
	stored, _ := json.Marshal(sim)
	if _, err := db.ExecContext(ctx, `INSERT INTO simulation_runs (id, fixture_set, baseline_version, candidate_version, created_at, result)
		VALUES (?,?,?,?,?,?) ON CONFLICT(id) DO NOTHING`, sim.RunID, set, baseID, candID, store.Now(), string(stored)); err != nil {
		return sim, err
	}
	return sim, nil
}

// GetRun loads a stored simulation run.
func GetRun(ctx context.Context, db *sql.DB, id string) (Simulation, error) {
	var s string
	var sim Simulation
	err := db.QueryRowContext(ctx, `SELECT result FROM simulation_runs WHERE id = ?`, id).Scan(&s)
	if errors.Is(err, sql.ErrNoRows) {
		return sim, fmt.Errorf("simulation run %q not found", id)
	}
	if err != nil {
		return sim, err
	}
	return sim, json.Unmarshal([]byte(s), &sim)
}

func hitsEqual(a, b []Hit) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// CheckSet evaluates every claim in a set against one rule version.
func CheckSet(ctx context.Context, db *sql.DB, profile config.ClinicProfile, set, versionID string) ([]ClaimResult, error) {
	v, err := rules.GetVersion(ctx, db, versionID)
	if err != nil {
		return nil, err
	}
	if (v.Kind == rules.KindFictional) != (set == "fictional-demo") {
		return nil, errors.New("fictional versions run on fictional-demo; CMS versions run on clinic-demo")
	}
	cs, err := LoadSet(ctx, db, set)
	if err != nil {
		return nil, err
	}
	rows, err := rules.Load(ctx, db, versionID)
	if err != nil {
		return nil, err
	}
	fx := map[string]bool{}
	for _, r := range rows {
		fx[r.Col1], fx[r.Col2] = true, true
	}
	ix, sc := rules.NewIndex(rows), ScopeFor(profile, v, fx)
	out := make([]ClaimResult, 0, len(cs))
	for _, c := range cs {
		out = append(out, Evaluate(c, ix, sc))
	}
	return out, nil
}
