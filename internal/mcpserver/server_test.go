package mcpserver_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"sort"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"claimwatch/config"
	"claimwatch/fixtures"
	"claimwatch/internal/claims"
	"claimwatch/internal/classify"
	"claimwatch/internal/mcpserver"
	"claimwatch/internal/rules"
	"claimwatch/internal/source"
	"claimwatch/internal/testutil"
)

func session(t *testing.T) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	db := testutil.DB(t)
	prof, _ := config.Clinic()
	allow, _ := config.Sources()
	vs, _ := fixtures.FictionalRules()
	for _, v := range vs {
		rules.Import(ctx, db, rules.Version{ID: v.ID, Kind: rules.KindFictional, Label: v.Label, Filter: "none"}, v.Rows, false)
	}
	raw, _ := fixtures.ClaimsFile("fictional-demo")
	cs, _ := claims.ParseSet(raw, "fictional-demo")
	claims.Seed(ctx, db, "fictional-demo", cs)

	app := &mcpserver.App{DB: db, Profile: prof, Allowlist: allow, TargetRepo: "OWNER/claimwatch",
		Log:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		Fetcher:    &source.Fetcher{DB: db, Allowlist: allow, RawDir: t.TempDir()},
		Classifier: &classify.Classifier{DB: db, Profile: prof}}
	ct, st := mcp.NewInMemoryTransports()
	if _, err := mcpserver.NewServer(app).Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cl := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	s, err := cl.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func call(t *testing.T, s *mcp.ClientSession, name string, args any) (*mcp.CallToolResult, map[string]any) {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil
	}
	var out map[string]any
	if b, err := json.Marshal(res.StructuredContent); err == nil {
		json.Unmarshal(b, &out)
	}
	return res, out
}

func text(r *mcp.CallToolResult) string {
	var parts []string
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, " ")
}

func TestToolList(t *testing.T) {
	s := session(t)
	lt, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tl := range lt.Tools {
		names = append(names, tl.Name)
	}
	sort.Strings(names)
	want := "classify_update,create_proposal,diff_rule_versions,fetch_official_source,get_clinic_profile,simulate_claims"
	if strings.Join(names, ",") != want {
		t.Fatalf("tools = %v", names)
	}
}

func TestEndToEndFictional(t *testing.T) {
	s := session(t)
	r, out := call(t, s, "get_clinic_profile", map[string]any{})
	if r.IsError || out["jev_mode"] != "mock" {
		t.Fatalf("profile: %s", text(r))
	}
	r, out = call(t, s, "diff_rule_versions", map[string]any{"from_version": "fx-base", "to_version": "fx-cand"})
	if r.IsError {
		t.Fatalf("diff: %s", text(r))
	}
	if c := out["counts"].(map[string]any); c["added"].(float64) != 2 {
		t.Errorf("diff counts %v", c)
	}
	r, out = call(t, s, "simulate_claims", map[string]any{"fixture_set": "fictional-demo", "baseline_version": "fx-base", "candidate_version": "fx-cand"})
	if r.IsError {
		t.Fatalf("simulate: %s", text(r))
	}
	if !strings.Contains(out["label"].(string), "FICTIONAL") {
		t.Error("simulation label")
	}
	// create_proposal needs a real source version; without one it must fail.
	r, _ = call(t, s, "create_proposal", map[string]any{"title": "x", "source_version_ids": []int{}, "proposed_work": []string{"y"},
		"confirmed": []string{}, "unknown": []string{}, "simulated": []string{}, "assumptions": []string{}, "test_refs": []string{}})
	if !r.IsError {
		t.Error("proposal without evidence must fail")
	}
}

func TestToolInputValidation(t *testing.T) {
	s := session(t)
	r, _ := call(t, s, "fetch_official_source", map[string]any{"source_id": "https://evil.example/"})
	if !r.IsError || !strings.Contains(text(r), "not allowlisted") {
		t.Errorf("arbitrary URL must be refused: %s", text(r))
	}
	r, _ = call(t, s, "fetch_official_source", map[string]any{"source_id": "cms-r13946cp", "url": "https://evil.example/"})
	if !r.IsError {
		t.Error("unknown field must be rejected")
	}
	r, _ = call(t, s, "diff_rule_versions", map[string]any{"from_version": "fx-base; DROP TABLE rule_rows", "to_version": "fx-cand"})
	if !r.IsError {
		t.Error("bad version must fail")
	}
	r, _ = call(t, s, "simulate_claims", map[string]any{"fixture_set": "clinic-demo", "baseline_version": "fx-base", "candidate_version": "fx-cand"})
	if !r.IsError {
		t.Error("fictional rules on clinic-demo must fail")
	}
}
