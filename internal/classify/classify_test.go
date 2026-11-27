package classify_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"claimwatch/config"
	"claimwatch/internal/classify"
	"claimwatch/internal/source"
	"claimwatch/internal/testutil"
)

func fetched(t *testing.T) (*source.Fetcher, int64) {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<main><p>Fictional Medicare NCCI procedure-to-procedure (PTP) update.</p></main>"))
	}))
	t.Cleanup(srv.Close)
	f := &source.Fetcher{DB: testutil.DB(t), RawDir: t.TempDir(),
		Allowlist: config.Allowlist{Sources: []config.Source{{ID: "p", Publisher: "CMS", Title: "T", URL: "https://www.cms.gov/p"}}},
		Client:    &http.Client{Transport: &testutil.Rewrite{Target: srv.URL, Base: srv.Client().Transport}}}
	v, err := f.Fetch(context.Background(), "p")
	if err != nil {
		t.Fatal(err)
	}
	return f, v.ID
}

func TestMockIsLabeledAndCached(t *testing.T) {
	f, id := fetched(t)
	p, _ := config.Clinic()
	c := &classify.Classifier{DB: f.DB, Profile: p}
	r, err := c.Classify(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if r.Live || r.Provider != classify.ProviderMock || !strings.Contains(r.Notice, "MOCK") || !r.NeedsHumanReview {
		t.Errorf("mock must be labeled: %+v", r)
	}
	for _, a := range r.Answers {
		if a.Noul != nil || a.Confidence != nil {
			t.Error("mock must not report probabilities")
		}
	}
	if r.Answers["update_category"].MockValue != "ptp_change" {
		t.Errorf("category: %+v", r.Answers["update_category"])
	}
	r2, _ := c.Classify(context.Background(), id)
	if !r2.Cached {
		t.Error("second call should be cached")
	}
}

func TestLiveRequestShapeAndBudget(t *testing.T) {
	f, id := fetched(t)
	p, _ := config.Clinic()
	var got map[string]any
	var auth string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/v1/systemone") {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		auth = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&got)
		w.Write([]byte(`{"model":"jev-test","answers":{
			"relevant_to_clinic":{"type":"noul","noul":0.93},
			"update_category":{"type":"choice","choice":"ptp_change","confidence":0.9,"probabilities":{"ptp_change":0.9,"unknown":0.1}},
			"engineering_review_needed":{"type":"noul","noul":0.5},
			"enough_info_for_code_impact":{"type":"noul","noul":0.1}},"usage":{"input_tokens":321,"output_tokens":4}}`))
	}))
	defer srv.Close()
	c := &classify.Classifier{DB: f.DB, Profile: p, Mode: "live", DailyLimit: 1,
		BaseURL: "https://api.sprites.dev/v1/gateway/typesafe/conn_test",
		HTTP:    &http.Client{Transport: &testutil.Rewrite{Target: srv.URL, Base: srv.Client().Transport}}}
	r, err := c.Classify(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if auth != "" {
		t.Error("must not send an Authorization header; the gateway attaches the key")
	}
	qs, _ := got["questions"].(map[string]any)
	if got["model"] != "jev-latest" || len(qs) != 4 || got["state"] == nil {
		t.Errorf("request shape: %v", got)
	}
	if cat, _ := qs["update_category"].(map[string]any); cat["type"] != "choice" || cat["criteria"] == nil {
		t.Errorf("choice question: %v", cat)
	}
	if !r.Live || r.Model != "jev-test" || r.InputTokens != 321 || *r.Answers["relevant_to_clinic"].Noul != 0.93 {
		t.Errorf("parsed: %+v", r)
	}
	if !r.NeedsHumanReview {
		t.Error("a 0.5 answer should need human review")
	}
	// Cached: no second call. A different text would hit the budget.
	if r2, err := c.Classify(context.Background(), id); err != nil || !r2.Cached {
		t.Errorf("want cached, got %v %v", r2.Cached, err)
	}
	f.DB.Exec(`DELETE FROM classifications`)
	if _, err := c.Classify(context.Background(), id); !errors.Is(err, classify.ErrBudget) {
		t.Errorf("want budget_blocked, got %v", err)
	}
}

func TestLiveRequiresGatewayURL(t *testing.T) {
	f, id := fetched(t)
	c := &classify.Classifier{DB: f.DB, Mode: "live", BaseURL: "https://api.typesafe.ai"}
	if _, err := c.Classify(context.Background(), id); err == nil || !strings.Contains(err.Error(), "gateway") {
		t.Fatalf("want gateway error, got %v", err)
	}
}
