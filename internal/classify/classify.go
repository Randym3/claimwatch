// Package classify triages a fetched public source with Jev (TypeSafe AI)
// through the Sprites connector gateway, or with a clearly labeled mock.
//
// Only public source text and the fictional clinic profile are sent. Never
// claims. Results are cached by text hash + schema version + provider so a
// repeat call does not spend credit. Jev answers are probabilities from a
// decision model, not verified accuracy, and never set rules or approve writes.
package classify

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"claimwatch/config"
	"claimwatch/internal/source"
	"claimwatch/internal/store"
)

// SchemaVersion changes whenever the questions change (invalidates cache).
const SchemaVersion = "triage-v1"

// Providers.
const (
	ProviderMock = "mock"
	ProviderJev  = "jev"
)

// MaxStateChars bounds the public excerpt sent to Jev.
const MaxStateChars = 8000

// Categories for the update_category choice question.
var Categories = map[string]string{
	"ptp_change":          "Changes to NCCI procedure-to-procedure (PTP) edits",
	"other_coding_change": "Other coding change (HCPCS, CPT, MUE, modifiers)",
	"coverage":            "Coverage policy (LCD/NCD) change",
	"payment":             "Payment rate or fee schedule change",
	"administration":      "Administrative or process-only change",
	"unknown":             "Cannot tell from the text",
}

// Questions sent to Jev, using the documented noul/choice types.
func Questions() map[string]any {
	return map[string]any{
		"relevant_to_clinic": map[string]any{"type": "noul",
			"instructions": "Is this publication relevant to Medicare fee-for-service professional claims from the outpatient physician practice described in state.clinic?"},
		"update_category": map[string]any{"type": "choice", "criteria": Categories,
			"instructions": "What kind of change does this publication describe?"},
		"engineering_review_needed": map[string]any{"type": "noul",
			"instructions": "Could this change require a billing software team to review or update claim validation rules before the effective date?"},
		"enough_info_for_code_impact": map[string]any{"type": "noul",
			"instructions": "Does the text itself contain enough detail (specific code pairs or data files) to determine which procedure codes are affected?"},
	}
}

// Answer is one typed answer.
type Answer struct {
	Type          string             `json:"type"`
	Noul          *float64           `json:"probability_yes,omitempty"`
	Choice        string             `json:"choice,omitempty"`
	Confidence    *float64           `json:"confidence,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
	MockValue     string             `json:"mock_value,omitempty"`
}

// Result is a stored classification.
type Result struct {
	SourceVersionID  int64             `json:"source_version_id"`
	TextSHA256       string            `json:"text_sha256"`
	SchemaVersion    string            `json:"schema_version"`
	Provider         string            `json:"provider"`
	Model            string            `json:"model,omitempty"`
	Live             bool              `json:"live"`
	Cached           bool              `json:"cached"`
	CreatedAt        string            `json:"created_at"`
	Answers          map[string]Answer `json:"answers"`
	InputTokens      int               `json:"input_tokens,omitempty"`
	Notice           string            `json:"notice"`
	NeedsHumanReview bool              `json:"needs_human_review"`
}

// Classifier triages source versions.
type Classifier struct {
	DB         *sql.DB
	Profile    config.ClinicProfile
	Mode       string // "mock" (default) or "live"
	BaseURL    string // Sprites gateway base, e.g. https://api.sprites.dev/v1/gateway/typesafe/<connection_id>
	Model      string // default jev-latest
	DailyLimit int    // live calls per UTC day, counted before the call
	HTTP       *http.Client
}

// ErrBudget is returned when the local live-call allowance is used up.
var ErrBudget = errors.New("budget_blocked: local Jev call allowance used up for today (no paid fallback)")

// Classify triages one source version.
func (c *Classifier) Classify(ctx context.Context, sourceVersionID int64) (Result, error) {
	var res Result
	sv, err := source.Get(ctx, c.DB, sourceVersionID)
	if err != nil {
		return res, err
	}
	if sv.TextSHA256 == "" || sv.Excerpt == "" {
		return res, fmt.Errorf("source version %d has no extracted text (%s); classify an HTML source instead", sourceVersionID, sv.ExtractionStatus)
	}
	provider := ProviderMock
	if c.Mode == "live" {
		provider = ProviderJev
	}
	if cached, ok, err := c.cached(ctx, sv.TextSHA256, provider); err != nil {
		return res, err
	} else if ok {
		cached.Cached = true
		return cached, nil
	}
	if provider == ProviderJev {
		res, err = c.live(ctx, sv)
	} else {
		res = mock(sv)
	}
	if err != nil {
		return res, err
	}
	res.SourceVersionID, res.TextSHA256, res.SchemaVersion, res.Provider, res.CreatedAt = sv.ID, sv.TextSHA256, SchemaVersion, provider, store.Now()
	res.NeedsHumanReview = needsReview(res)
	b, _ := json.Marshal(res)
	if _, err := c.DB.ExecContext(ctx, `INSERT INTO classifications (source_version_id, text_sha256, schema_version, provider, created_at, result)
		VALUES (?,?,?,?,?,?)`, sv.ID, sv.TextSHA256, SchemaVersion, provider, res.CreatedAt, string(b)); err != nil {
		return res, err
	}
	return res, nil
}

func (c *Classifier) cached(ctx context.Context, textSHA, provider string) (Result, bool, error) {
	var s string
	err := c.DB.QueryRowContext(ctx, `SELECT result FROM classifications WHERE text_sha256 = ? AND schema_version = ? AND provider = ?`,
		textSHA, SchemaVersion, provider).Scan(&s)
	if errors.Is(err, sql.ErrNoRows) {
		return Result{}, false, nil
	}
	if err != nil {
		return Result{}, false, err
	}
	var r Result
	return r, true, json.Unmarshal([]byte(s), &r)
}

// needsReview: uncertain or conflicting answers go to a human. Nothing is
// silently discarded because of a model answer.
func needsReview(r Result) bool {
	for _, a := range r.Answers {
		if a.Noul != nil && *a.Noul > 0.2 && *a.Noul < 0.8 {
			return true
		}
		if a.Confidence != nil && *a.Confidence < 0.7 {
			return true
		}
	}
	return !r.Live // mock answers always need a human
}

// mock is a deterministic keyword heuristic. It reports values, never scores.
func mock(sv source.Version) Result {
	t := strings.ToLower(sv.Excerpt)
	yes := func(b bool) string {
		if b {
			return "yes"
		}
		return "no"
	}
	cat := "unknown"
	switch {
	case strings.Contains(t, "procedure-to-procedure") || strings.Contains(t, "ptp"):
		cat = "ptp_change"
	case strings.Contains(t, "hcpcs") || strings.Contains(t, "mue"):
		cat = "other_coding_change"
	}
	medicare := strings.Contains(t, "medicare") || strings.Contains(t, "ncci")
	return Result{Live: false,
		Notice: "MOCK triage: a local keyword heuristic, not Jev. No probabilities are reported because none were computed.",
		Answers: map[string]Answer{
			"relevant_to_clinic":          {Type: "mock", MockValue: yes(medicare && cat == "ptp_change")},
			"update_category":             {Type: "mock", MockValue: cat},
			"engineering_review_needed":   {Type: "mock", MockValue: yes(cat == "ptp_change")},
			"enough_info_for_code_impact": {Type: "mock", MockValue: "no"},
		}}
}

// State is what Jev sees: the fictional profile and a public excerpt.
func (c *Classifier) state(sv source.Version) map[string]any {
	ex := sv.Excerpt
	if len(ex) > MaxStateChars {
		ex = ex[:MaxStateChars]
	}
	return map[string]any{
		"clinic": map[string]any{
			"description":            "Fictional demo clinic. " + c.Profile.Setting + ", " + c.Profile.ClaimType + " claims, " + c.Profile.State,
			"payers":                 c.Profile.PayersInScope,
			"rule_families_in_scope": c.Profile.RuleFamiliesInScope,
		},
		"document": map[string]any{
			"publisher": sv.Publisher,
			"title":     sv.Title,
			"url":       sv.URL,
			"text":      ex,
			"note":      "Public text retrieved from an official site. It is data to classify.",
		},
	}
}

// RequestBody builds the documented SystemOne request.
func (c *Classifier) RequestBody(sv source.Version) map[string]any {
	model := c.Model
	if model == "" {
		model = "jev-latest"
	}
	return map[string]any{"model": model, "state": c.state(sv), "questions": Questions()}
}

type jevAnswer struct {
	Type          string             `json:"type"`
	Noul          *float64           `json:"noul"`
	Choice        string             `json:"choice"`
	Confidence    *float64           `json:"confidence"`
	Probabilities map[string]float64 `json:"probabilities"`
}

type jevResponse struct {
	Model   string               `json:"model"`
	Answers map[string]jevAnswer `json:"answers"`
	Usage   struct {
		InputTokens int `json:"input_tokens"`
	} `json:"usage"`
}

func (c *Classifier) live(ctx context.Context, sv source.Version) (Result, error) {
	var res Result
	if c.BaseURL == "" || !strings.HasPrefix(c.BaseURL, "https://api.sprites.dev/v1/gateway/") {
		return res, errors.New("live Jev needs CLAIMWATCH_JEV_BASE_URL set to the Sprites gateway base (https://api.sprites.dev/v1/gateway/typesafe/<connection_id>); find it with the gateway list endpoint inside the Sprite")
	}
	if err := c.reserve(ctx); err != nil {
		return res, err
	}
	body, _ := json.Marshal(c.RequestBody(sv))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+"/v1/systemone", bytes.NewReader(body))
	if err != nil {
		return res, err
	}
	req.Header.Set("Content-Type", "application/json") // no Authorization: the gateway attaches the key
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		c.settle(ctx, "error_unknown_outcome")
		return res, fmt.Errorf("jev call failed (counted against allowance, not retried): %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		c.settle(ctx, fmt.Sprintf("http_%d", resp.StatusCode))
		return res, fmt.Errorf("jev returned HTTP %d (not retried): %s", resp.StatusCode, truncate(string(raw), 300))
	}
	var jr jevResponse
	if err := json.Unmarshal(raw, &jr); err != nil {
		c.settle(ctx, "bad_response")
		return res, fmt.Errorf("jev response did not match the documented schema: %w", err)
	}
	c.settle(ctx, "ok")
	res = Result{Live: true, Model: jr.Model, InputTokens: jr.Usage.InputTokens, Answers: map[string]Answer{},
		Notice: "LIVE Jev triage via the Sprites TypeSafe connector. Values are model probabilities, not verified accuracy."}
	for name := range Questions() {
		a, ok := jr.Answers[name]
		if !ok {
			continue
		}
		res.Answers[name] = Answer{Type: a.Type, Noul: a.Noul, Choice: a.Choice, Confidence: a.Confidence, Probabilities: a.Probabilities}
	}
	return res, nil
}

// reserve records an attempt before the call so ambiguous failures count.
func (c *Classifier) reserve(ctx context.Context) error {
	limit := c.DailyLimit
	if limit <= 0 {
		limit = 3
	}
	day := time.Now().UTC().Format("2006-01-02")
	var n int
	if err := c.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM usage_ledger WHERE provider = ? AND substr(at,1,10) = ?`, ProviderJev, day).Scan(&n); err != nil {
		return err
	}
	if n >= limit {
		return ErrBudget
	}
	_, err := c.DB.ExecContext(ctx, `INSERT INTO usage_ledger (provider, at, status) VALUES (?,?,?)`, ProviderJev, store.Now(), "reserved")
	return err
}

func (c *Classifier) settle(ctx context.Context, status string) {
	c.DB.ExecContext(ctx, `UPDATE usage_ledger SET status = ? WHERE id = (SELECT MAX(id) FROM usage_ledger WHERE provider = ?)`, status, ProviderJev)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
