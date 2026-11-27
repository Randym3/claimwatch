package github_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"claimwatch/config"
	"claimwatch/fixtures"
	"claimwatch/internal/claims"
	"claimwatch/internal/github"
	"claimwatch/internal/proposal"
	"claimwatch/internal/rules"
	"claimwatch/internal/source"
	"claimwatch/internal/testutil"
)

// setup builds a full offline chain: fetched source, fictional diff,
// simulation, proposal.
func setup(t *testing.T, repo string) (*sql.DB, proposal.Proposal) {
	t.Helper()
	ctx := context.Background()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<main><p>Issue Date: September 17, 2026</p><p>Fictional PTP update.</p></main>"))
	}))
	t.Cleanup(srv.Close)
	db := testutil.DB(t)
	f := &source.Fetcher{DB: db, RawDir: t.TempDir(),
		Allowlist: config.Allowlist{Sources: []config.Source{{ID: "p", Publisher: "CMS", Title: "Fictional page", URL: "https://www.cms.gov/p"}}},
		Client:    &http.Client{Transport: &testutil.Rewrite{Target: srv.URL, Base: srv.Client().Transport}}}
	sv, err := f.Fetch(ctx, "p")
	if err != nil {
		t.Fatal(err)
	}
	vs, _ := fixtures.FictionalRules()
	for _, v := range vs {
		rules.Import(ctx, db, rules.Version{ID: v.ID, Kind: rules.KindFictional, Label: v.Label, Filter: "none"}, v.Rows, false)
	}
	raw, _ := fixtures.ClaimsFile("fictional-demo")
	cs, _ := claims.ParseSet(raw, "fictional-demo")
	claims.Seed(ctx, db, "fictional-demo", cs)
	prof, _ := config.Clinic()
	sim, err := claims.Compare(ctx, db, prof, "fictional-demo", "fx-base", "fx-cand", 3)
	if err != nil {
		t.Fatal(err)
	}
	p, err := proposal.Create(ctx, db, proposal.Input{
		Title: "Review fictional PTP changes @someone", SourceVersionIDs: []int64{sv.ID},
		DiffFrom: "fx-base", DiffTo: "fx-cand", SimulationRunID: sim.RunID,
		Confirmed:    []string{"Page fetched <!-- hidden -->"},
		ProposedWork: []string{"Add regression tests for indicator changes"},
	}, repo)
	if err != nil {
		t.Fatal(err)
	}
	return db, p
}

func TestProposalContentAndIdempotency(t *testing.T) {
	db, p := setup(t, "someone/claimwatch")
	for _, want := range []string{"FICTIONAL", "SHA-256", "2026-09-17", "modifier_indicator_changed: 1", "SYN-FX-", "not a HIPAA compliance claim", "claimwatch:proposal=" + p.ID} {
		if !strings.Contains(p.Body, want) {
			t.Errorf("body missing %q", want)
		}
	}
	if strings.Contains(p.Title, "@someone") || strings.Contains(p.Body, "hidden") {
		t.Error("mentions and HTML comments must be neutralized")
	}
	if p.Digest != proposal.Digest(p.TargetRepo, p.Title, p.Body) {
		t.Error("digest mismatch")
	}
	// Same input gives the same proposal, not a duplicate.
	all, _ := proposal.List(context.Background(), db)
	if len(all) != 1 {
		t.Errorf("want 1 proposal, got %d", len(all))
	}
}

func TestPublishFlow(t *testing.T) {
	db, p := setup(t, "someone/claimwatch")
	calls := 0
	var sent map[string]string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/v1/gateway/github/conn_test/repos/someone/claimwatch/issues" || r.Method != http.MethodPost {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&sent)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"html_url":"https://github.com/someone/claimwatch/issues/1","number":1}`))
	}))
	defer srv.Close()
	pub := &github.Publisher{DB: db, BaseURL: "https://api.sprites.dev/v1/gateway/github/conn_test",
		HTTP: &http.Client{Transport: &testutil.Rewrite{Target: srv.URL, Base: srv.Client().Transport}}}
	ctx := context.Background()

	if _, err := pub.Publish(ctx, p.ID, strings.Repeat("0", 64)); err == nil || calls != 0 {
		t.Fatal("wrong digest must be refused before any call")
	}
	out, err := pub.Publish(ctx, p.ID, p.Digest)
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != "published" || out.IssueURL == "" || sent["body"] != p.Body {
		t.Errorf("outcome %+v", out)
	}
	if _, err := pub.Publish(ctx, p.ID, p.Digest); err == nil || calls != 1 {
		t.Fatal("second publish must be refused (one action per proposal)")
	}
	got, _ := proposal.Get(ctx, db, p.ID)
	if got.Status != "published" {
		t.Errorf("status %s", got.Status)
	}
}

func TestPublishTamperedBodyRefused(t *testing.T) {
	db, p := setup(t, "someone/claimwatch")
	db.Exec(`UPDATE proposals SET body = body || 'extra' WHERE id = ?`, p.ID)
	pub := &github.Publisher{DB: db, BaseURL: "https://api.sprites.dev/v1/gateway/github/conn_test"}
	if _, err := pub.Publish(context.Background(), p.ID, p.Digest); err == nil || !strings.Contains(err.Error(), "digest mismatch") {
		t.Fatalf("want digest mismatch, got %v", err)
	}
}

func TestPublishGuards(t *testing.T) {
	db, p := setup(t, "")
	pub := &github.Publisher{DB: db, BaseURL: "https://api.sprites.dev/v1/gateway/github/conn_test"}
	if _, err := pub.Publish(context.Background(), p.ID, p.Digest); err == nil || !strings.Contains(err.Error(), "placeholder") {
		t.Fatalf("want placeholder refusal, got %v", err)
	}
	db2, p2 := setup(t, "someone/claimwatch")
	pub2 := &github.Publisher{DB: db2, BaseURL: "https://api.github.com"}
	if _, err := pub2.Publish(context.Background(), p2.ID, p2.Digest); err == nil || !strings.Contains(err.Error(), "gateway") {
		t.Fatalf("want gateway refusal, got %v", err)
	}
}

func TestPublishUnknownOutcomeBlocksRetry(t *testing.T) {
	db, p := setup(t, "someone/claimwatch")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadGateway) }))
	defer srv.Close()
	pub := &github.Publisher{DB: db, BaseURL: "https://api.sprites.dev/v1/gateway/github/conn_test",
		HTTP: &http.Client{Transport: &testutil.Rewrite{Target: srv.URL, Base: srv.Client().Transport}}}
	out, err := pub.Publish(context.Background(), p.ID, p.Digest)
	if err == nil || out.Status != "unknown" {
		t.Fatalf("want unknown, got %+v %v", out, err)
	}
	if _, err := pub.Publish(context.Background(), p.ID, p.Digest); err == nil {
		t.Fatal("unknown outcome must block automatic retry")
	}
}

func TestPublishFailedAllowsRetry(t *testing.T) {
	db, p := setup(t, "someone/claimwatch")
	status := http.StatusForbidden
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		if status == http.StatusCreated {
			w.Write([]byte(`{"html_url":"https://github.com/someone/claimwatch/issues/2","number":2}`))
		}
	}))
	defer srv.Close()
	pub := &github.Publisher{DB: db, BaseURL: "https://api.sprites.dev/v1/gateway/github/conn_test",
		HTTP: &http.Client{Transport: &testutil.Rewrite{Target: srv.URL, Base: srv.Client().Transport}}}
	if _, err := pub.Publish(context.Background(), p.ID, p.Digest); err == nil {
		t.Fatal("want 403 failure")
	}
	status = http.StatusCreated
	if out, err := pub.Publish(context.Background(), p.ID, p.Digest); err != nil || out.Status != "published" {
		t.Fatalf("retry after definitive failure: %+v %v", out, err)
	}
}
