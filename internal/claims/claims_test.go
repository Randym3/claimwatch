package claims_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"claimwatch/config"
	"claimwatch/fixtures"
	"claimwatch/internal/claims"
	"claimwatch/internal/rules"
	"claimwatch/internal/testutil"
)

func setup(t *testing.T) (context.Context, *sql.DB, config.ClinicProfile) {
	t.Helper()
	ctx := context.Background()
	db := testutil.DB(t)
	vs, err := fixtures.FictionalRules()
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vs {
		if err := rules.Import(ctx, db, rules.Version{ID: v.ID, Kind: rules.KindFictional, Label: v.Label, Filter: "none"}, v.Rows, false); err != nil {
			t.Fatal(err)
		}
	}
	for set := range fixtures.ClaimSets {
		raw, _ := fixtures.ClaimsFile(set)
		cs, err := claims.ParseSet(raw, set)
		if err != nil {
			t.Fatalf("%s: %v", set, err)
		}
		if err := claims.Seed(ctx, db, set, cs); err != nil {
			t.Fatal(err)
		}
	}
	p, err := config.Clinic()
	if err != nil {
		t.Fatal(err)
	}
	return ctx, db, p
}

func TestFixtureSets(t *testing.T) {
	ctx, db, _ := setup(t)
	cs, err := claims.LoadSet(ctx, db, "clinic-demo")
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 31 {
		t.Fatalf("clinic-demo has %d claims, want 31", len(cs))
	}
	for _, c := range cs {
		if !strings.HasPrefix(c.ID, "SYN-") || !c.Synthetic {
			t.Fatalf("bad claim %s", c.ID)
		}
	}
}

func TestCompareFictional(t *testing.T) {
	ctx, db, p := setup(t)
	sim, err := claims.Compare(ctx, db, p, "fictional-demo", "fx-base", "fx-cand", 30)
	if err != nil {
		t.Fatal(err)
	}
	check := func(name string, got map[string]int, want map[string]int) {
		t.Helper()
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s[%s] = %d, want %d (all %v)", name, k, got[k], v, got)
			}
		}
	}
	check("baseline", sim.BaselineCounts, map[string]int{claims.Flag: 2, claims.Review: 3, claims.NoMatchingEdit: 5})
	check("candidate", sim.CandidateCounts, map[string]int{claims.Flag: 5, claims.Review: 1, claims.NoMatchingEdit: 4})
	check("transitions", sim.Transitions, map[string]int{"review->flag": 2, "review->no_matching_edit": 1, "no_matching_edit->flag": 1, "no_matching_edit->review": 1})
	if sim.Unchanged != 5 || len(sim.ChangedClaims) != 5 {
		t.Errorf("unchanged=%d changed=%d", sim.Unchanged, len(sim.ChangedClaims))
	}
	if !strings.Contains(sim.Label, "FICTIONAL") {
		t.Error("fictional run must be labeled")
	}
	// Repeatable, and the candidate rules are not mutated.
	sim2, _ := claims.Compare(ctx, db, p, "fictional-demo", "fx-base", "fx-cand", 30)
	if sim2.DeterminismDigest != sim.DeterminismDigest {
		t.Error("simulation not deterministic")
	}
	m, _ := rules.Load(ctx, db, "fx-base")
	if len(m) != 5 {
		t.Error("baseline rules mutated")
	}
	if _, err := claims.GetRun(ctx, db, sim.RunID); err != nil {
		t.Error(err)
	}
}

func TestCompareRefusesMismatchedSets(t *testing.T) {
	ctx, db, p := setup(t)
	if _, err := claims.Compare(ctx, db, p, "clinic-demo", "fx-base", "fx-cand", 5); err == nil {
		t.Fatal("fictional rules must not run on clinic-demo claims")
	}
}

func fx(lines ...claims.Line) claims.Claim {
	return claims.Claim{ID: "SYN-T-0001", Synthetic: true, Payer: "Medicare fee-for-service", Setting: "outpatient physician office",
		ClaimType: "professional", ServiceDate: "2027-01-15", Lines: lines}
}

func line(n int, code string, mods ...string) claims.Line {
	return claims.Line{Line: n, Code: code, Modifiers: mods, Units: 1}
}

func TestEvaluateEdgeCases(t *testing.T) {
	_, _, p := setup(t)
	del := "2026-12-31"
	rs := map[string]rules.Row{
		"FX101|FX102": {Col1: "FX101", Col2: "FX102", EffectiveDate: "2020-01-01", ModifierIndicator: "0"},
		"FX101|FX103": {Col1: "FX101", Col2: "FX103", EffectiveDate: "2020-01-01", ModifierIndicator: "1"},
		"FX104|FX105": {Col1: "FX104", Col2: "FX105", EffectiveDate: "2020-01-01", ModifierIndicator: "1", DeletionDate: &del},
		"FX106|FX107": {Col1: "FX106", Col2: "FX107", EffectiveDate: "2027-06-01", ModifierIndicator: "0"},
		"FX108|FX109": {Col1: "FX108", Col2: "FX109", EffectiveDate: "2020-01-01", ModifierIndicator: "9"},
	}
	codes := map[string]bool{}
	for _, r := range rs {
		codes[r.Col1], codes[r.Col2] = true, true
	}
	sc := claims.ScopeFor(p, rules.Version{Kind: rules.KindFictional}, codes)

	cases := []struct {
		name string
		c    claims.Claim
		want string
	}{
		{"mod0 with modifier still flags", fx(line(1, "FX101"), line(2, "FX102", "59")), claims.Flag},
		{"mod1 without modifier is review", fx(line(1, "FX101"), line(2, "FX103")), claims.Review},
		{"mod1 with modifier is still review", fx(line(1, "FX101"), line(2, "FX103", "XU")), claims.Review},
		{"deleted edit after deletion date", fx(line(1, "FX104"), line(2, "FX105")), claims.NoMatchingEdit},
		{"future effective date", fx(line(1, "FX106"), line(2, "FX107")), claims.NoMatchingEdit},
		{"indicator 9 active is unknown", fx(line(1, "FX108"), line(2, "FX109")), claims.Unknown},
		{"reverse order matches by column", fx(line(1, "FX102"), line(2, "FX101")), claims.Flag},
		{"code outside imported range is unknown", fx(line(1, "FX101"), line(2, "ZZ999")), claims.Unknown},
	}
	for _, tc := range cases {
		if got := claims.Evaluate(tc.c, rules.NewIndex(rs), sc); got.Result != tc.want {
			t.Errorf("%s: got %s, want %s (%+v)", tc.name, got.Result, tc.want, got)
		}
	}

	payer := fx(line(1, "FX101"), line(2, "FX102"))
	payer.Payer = "Medi-Cal"
	if got := claims.Evaluate(payer, rules.NewIndex(rs), sc); got.Result != claims.NotApplicable {
		t.Errorf("payer mismatch: %s", got.Result)
	}
	setting := fx(line(1, "FX101"), line(2, "FX102"))
	setting.Setting = "hospital outpatient"
	if got := claims.Evaluate(setting, rules.NewIndex(rs), sc); got.Result != claims.NotApplicable {
		t.Errorf("setting mismatch: %s", got.Result)
	}
	nodate := fx(line(1, "FX101"), line(2, "FX102"))
	nodate.ServiceDate = ""
	if got := claims.Evaluate(nodate, rules.NewIndex(rs), sc); got.Result != claims.Unknown {
		t.Errorf("missing date: %s", got.Result)
	}
	dup := claims.Evaluate(fx(line(1, "FX106"), line(2, "FX106")), rules.NewIndex(rs), sc)
	if dup.Result != claims.NoMatchingEdit || len(dup.Reasons) == 0 || !strings.Contains(dup.Reasons[0], "DUPLICATE") {
		t.Errorf("duplicate line: %+v", dup)
	}
	// The deletion date itself is the last day the edit applies.
	onDel := fx(line(1, "FX104"), line(2, "FX105"))
	onDel.ServiceDate = "2026-12-31"
	if got := claims.Evaluate(onDel, rules.NewIndex(rs), sc); got.Result != claims.Review {
		t.Errorf("on deletion date: %s", got.Result)
	}
}

func TestMultiplePeriodsPerPair(t *testing.T) {
	_, _, p := setup(t)
	old := "2019-12-31"
	rs := map[string]rules.Row{
		"a": {Col1: "FX101", Col2: "FX102", EffectiveDate: "2019-01-01", DeletionDate: &old, ModifierIndicator: "1"},
		"b": {Col1: "FX101", Col2: "FX102", EffectiveDate: "2020-10-01", ModifierIndicator: "0"},
	}
	sc := claims.ScopeFor(p, rules.Version{Kind: rules.KindFictional}, map[string]bool{"FX101": true, "FX102": true})
	for date, want := range map[string]string{"2019-06-01": claims.Review, "2020-05-01": claims.NoMatchingEdit, "2026-10-15": claims.Flag} {
		c := fx(line(1, "FX101"), line(2, "FX102"))
		c.ServiceDate = date
		if got := claims.Evaluate(c, rules.NewIndex(rs), sc); got.Result != want {
			t.Errorf("%s: got %s, want %s", date, got.Result, want)
		}
	}
}

func TestSameDateNineRowDoesNotHideRealEdit(t *testing.T) {
	_, _, p := setup(t)
	d := "1998-01-01"
	rs := map[string]rules.Row{
		"nine": {Col1: "FX101", Col2: "FX102", EffectiveDate: d, DeletionDate: &d, ModifierIndicator: "9"},
		"real": {Col1: "FX101", Col2: "FX102", EffectiveDate: d, ModifierIndicator: "0"},
	}
	sc := claims.ScopeFor(p, rules.Version{Kind: rules.KindFictional}, map[string]bool{"FX101": true, "FX102": true})
	if got := claims.Evaluate(fx(line(1, "FX101"), line(2, "FX102")), rules.NewIndex(rs), sc); got.Result != claims.Flag {
		t.Fatalf("got %s, want flag", got.Result)
	}
}

func TestSyntheticGate(t *testing.T) {
	bad := []string{
		`{"claims":[{"id":"CLM-1","fixture_set":"s","synthetic":true,"lines":[]}]}`,
		`{"claims":[{"id":"SYN-CLM-1","fixture_set":"s","synthetic":false,"lines":[]}]}`,
		`{"claims":[{"id":"SYN-CLM-1","fixture_set":"s","synthetic":true,"patient_name":"x","lines":[]}]}`,
		`{"claims":[{"id":"SYN-CLM-1","fixture_set":"s","synthetic":true,"rendering_provider":"1234567890","lines":[]}]}`,
		`{"claims":[{"id":"SYN-CLM-1","fixture_set":"s","synthetic":true,"lines":[{"line":1,"code":"x; drop","units":1}]}]}`,
	}
	for _, b := range bad {
		if _, err := claims.ParseSet([]byte(b), "s"); err == nil {
			t.Errorf("should reject: %s", b)
		}
	}
}

func TestClinicDemoAgainstEmptyCMSVersion(t *testing.T) {
	ctx, db, p := setup(t)
	// Empty CMS-kind versions covering only part of column 1: results show
	// scope handling and that uncovered pairs become unknown.
	for _, id := range []string{"cms-a", "cms-b"} {
		v := rules.Version{ID: id, Kind: rules.KindCMS, Label: id, Filter: p.CodeRangeFilter.Describe(),
			Col1Ranges: []rules.Col1Range{{Min: "0001A", Max: "25400"}, {Min: "62292", Max: "U0003"}}}
		if err := rules.Import(ctx, db, v, nil, false); err != nil {
			t.Fatal(err)
		}
	}
	sim, err := claims.Compare(ctx, db, p, "clinic-demo", "cms-a", "cms-b", 5)
	if err != nil {
		t.Fatal(err)
	}
	if sim.BaselineCounts[claims.NotApplicable] != 2 || sim.BaselineCounts[claims.Unknown] < 1 {
		t.Errorf("scope handling: %v", sim.BaselineCounts)
	}
	// SYN-CLM-0003 has 99213 + 36415. 36415 as column 1 is not in an imported
	// table, so the claim must be unknown, not no_matching_edit.
	cs, _ := claims.LoadSet(ctx, db, "clinic-demo")
	v, _ := rules.GetVersion(ctx, db, "cms-a")
	sc := claims.ScopeFor(p, v, nil)
	for _, c := range cs {
		if c.ID == "SYN-CLM-0003" {
			if r := claims.Evaluate(c, rules.Index{}, sc); r.Result != claims.Unknown {
				t.Errorf("uncovered column 1: %+v", r)
			}
		}
		if c.ID == "SYN-CLM-0001" {
			if r := claims.Evaluate(c, rules.Index{}, sc); r.Result != claims.NoMatchingEdit {
				t.Errorf("single line claim: %+v", r)
			}
		}
	}
	if len(sim.Transitions) != 0 {
		t.Errorf("identical versions should not change results: %v", sim.Transitions)
	}
}
