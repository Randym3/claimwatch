// Package github publishes an approved proposal as a GitHub issue through
// the Sprites GitHub connector. Only the owner CLI calls this; there is no MCP
// tool for it. One external action per proposal, enforced in the database.
package github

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

	"claimwatch/internal/proposal"
	"claimwatch/internal/store"
)

// GatewayPrefix is the only base URL family accepted.
const GatewayPrefix = "https://api.sprites.dev/v1/gateway/github/"

// Publisher creates issues.
type Publisher struct {
	DB      *sql.DB
	BaseURL string // https://api.sprites.dev/v1/gateway/github/<connection_id>
	HTTP    *http.Client
}

// Outcome is the recorded result.
type Outcome struct {
	ProposalID string `json:"proposal_id"`
	Status     string `json:"status"`
	IssueURL   string `json:"issue_url,omitempty"`
	IssueID    string `json:"issue_number,omitempty"`
}

// Publish checks the digest and creates exactly one issue.
func (p *Publisher) Publish(ctx context.Context, id, digest string) (Outcome, error) {
	out := Outcome{ProposalID: id}
	pr, err := proposal.Get(ctx, p.DB, id)
	if err != nil {
		return out, err
	}
	// Recompute from stored fields: any edit to repo, title or body breaks approval.
	if got := proposal.Digest(pr.TargetRepo, pr.Title, pr.Body); got != pr.Digest || digest != pr.Digest {
		return out, errors.New("digest mismatch: the approved digest does not match this proposal's content; nothing was sent")
	}
	if pr.TargetRepo == proposal.PlaceholderRepo {
		return out, errors.New("proposal targets the placeholder repo; set CLAIMWATCH_GITHUB_REPO and re-create the proposal")
	}
	// "failed" means GitHub definitively rejected the request (4xx), so no
	// issue exists and a retry is safe. "unknown" and "published" never retry.
	if pr.Status != "draft" && pr.Status != "failed" {
		return out, fmt.Errorf("proposal is %s; refusing to publish again", pr.Status)
	}
	if !strings.HasPrefix(p.BaseURL, GatewayPrefix) {
		return out, fmt.Errorf("CLAIMWATCH_GITHUB_GATEWAY_URL must start with %s<connection_id>", GatewayPrefix)
	}

	// Claim the single external action slot before any network call.
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM external_actions WHERE proposal_id = ? AND status = 'failed'`, id); err != nil {
		tx.Rollback()
		return out, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO external_actions (proposal_id, digest, kind, status, started_at) VALUES (?,?,?,?,?)`,
		id, digest, "github_issue", "publishing", store.Now()); err != nil {
		tx.Rollback()
		return out, fmt.Errorf("an external action already exists for %s; check GitHub for the marker before doing anything else: %w", id, err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE proposals SET status = 'publishing' WHERE id = ? AND status IN ('draft','failed')`, id); err != nil {
		tx.Rollback()
		return out, err
	}
	if err := tx.Commit(); err != nil {
		return out, err
	}

	payload, _ := json.Marshal(map[string]string{"title": pr.Title, "body": pr.Body})
	url := strings.TrimRight(p.BaseURL, "/") + "/repos/" + pr.TargetRepo + "/issues"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return out, p.finish(ctx, id, "failed", "", "", err.Error())
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/vnd.github+json")
	hc := p.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		// Outcome unknown: the issue may or may not exist. Do not retry.
		p.finish(ctx, id, "unknown", "", "", err.Error())
		out.Status = "unknown"
		return out, fmt.Errorf("request outcome unknown (%v). Check the repo's issues for the marker claimwatch:proposal=%s before any retry", err, id)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusCreated {
		status := "failed"
		if resp.StatusCode >= 500 {
			status = "unknown"
		}
		p.finish(ctx, id, status, "", "", fmt.Sprintf("HTTP %d", resp.StatusCode))
		out.Status = status
		return out, fmt.Errorf("GitHub connector returned HTTP %d: %s", resp.StatusCode, truncate(string(raw), 300))
	}
	var gi struct {
		HTMLURL string `json:"html_url"`
		Number  int    `json:"number"`
	}
	json.Unmarshal(raw, &gi)
	out.Status, out.IssueURL, out.IssueID = "published", gi.HTMLURL, fmt.Sprint(gi.Number)
	return out, p.finish(ctx, id, "published", gi.HTMLURL, out.IssueID, "")
}

func (p *Publisher) finish(ctx context.Context, id, status, url, num, msg string) error {
	if _, err := p.DB.ExecContext(ctx, `UPDATE external_actions SET status = ?, finished_at = ?, result_url = ?, result_id = ?, error = ? WHERE proposal_id = ?`,
		status, store.Now(), url, num, msg, id); err != nil {
		return err
	}
	_, err := p.DB.ExecContext(ctx, `UPDATE proposals SET status = ? WHERE id = ?`, status, id)
	if err == nil && msg != "" && status == "failed" {
		return errors.New(msg)
	}
	return err
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
