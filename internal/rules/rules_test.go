package rules_test

import (
	"context"
	"errors"
	"testing"

	"claimwatch/fixtures"
	"claimwatch/internal/rules"
	"claimwatch/internal/testutil"
)

func TestActiveOn(t *testing.T) {
	del := "2026-12-31"
	r := rules.Row{EffectiveDate: "2026-10-01", DeletionDate: &del, ModifierIndicator: "1"}
	cases := map[string]bool{"2026-09-30": false, "2026-10-01": true, "2026-12-31": true, "2027-01-01": false}
	for d, want := range cases {
		if got := r.ActiveOn(d); got != want {
			t.Errorf("ActiveOn(%s) = %v, want %v", d, got, want)
		}
	}
	same := "2005-01-01"
	nine := rules.Row{EffectiveDate: same, DeletionDate: &same, ModifierIndicator: "9"}
	if nine.ActiveOn(same) {
		t.Error("indicator 9 row deleted on its effective date must never be active")
	}
	open := rules.Row{EffectiveDate: "2020-01-01", ModifierIndicator: "0"}
	if !open.ActiveOn("2030-01-01") {
		t.Error("row without deletion date must stay active")
	}
}

func TestCoversCol1(t *testing.T) {
	v := rules.Version{Kind: rules.KindCMS, Col1Ranges: []rules.Col1Range{{Min: "0001A", Max: "25400"}, {Min: "62292", Max: "U0003"}}}
	for code, want := range map[string]bool{"0001A": true, "20610": true, "36415": false, "99213": true, "G0439": true, "V5000": false} {
		if got := v.CoversCol1(code); got != want {
			t.Errorf("CoversCol1(%s) = %v, want %v", code, got, want)
		}
	}
	if (rules.Version{Kind: rules.KindCMS}).CoversCol1("99213") {
		t.Error("CMS version with no recorded ranges covers nothing")
	}
	if !(rules.Version{Kind: rules.KindFictional}).CoversCol1("FX101") {
		t.Error("fictional version covers its own codes")
	}
}

func TestDiffFictional(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	vs, _ := fixtures.FictionalRules()
	for _, v := range vs {
		if err := rules.Import(ctx, db, rules.Version{ID: v.ID, Kind: rules.KindFictional, Label: v.Label, Filter: "none"}, v.Rows, false); err != nil {
			t.Fatal(err)
		}
	}
	d, err := rules.Diff(ctx, db, "fx-base", "fx-cand", 10)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{rules.ChangeAdded: 2, rules.ChangeModifierChanged: 1, rules.ChangeNewlyDeleted: 1}
	for k, n := range want {
		if d.Counts[k] != n {
			t.Errorf("%s = %d, want %d (all: %v)", k, d.Counts[k], n, d.Counts)
		}
	}
	if len(d.Counts) != len(want) {
		t.Errorf("unexpected categories: %v", d.Counts)
	}
	top := d.TopFamilies[rules.ChangeAdded]
	if len(top) == 0 || top[0].Count != 2 || top[0].Family != "FX1xx/FX1xx" {
		t.Errorf("top families: %+v", top)
	}
	// Deterministic: same diff twice.
	d2, _ := rules.Diff(ctx, db, "fx-base", "fx-cand", 10)
	if d2.Examples[rules.ChangeAdded][0].Col1 != d.Examples[rules.ChangeAdded][0].Col1 {
		t.Error("diff not deterministic")
	}
}

func TestImportIsAtomicAndNoSilentOverwrite(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	good := []rules.Row{{Col1: "FX101", Col2: "FX102", EffectiveDate: "2020-01-01", ModifierIndicator: "0"}}
	v := rules.Version{ID: "fx-one", Kind: rules.KindFictional, Label: "x", Filter: "none"}
	if err := rules.Import(ctx, db, v, good, false); err != nil {
		t.Fatal(err)
	}
	if err := rules.Import(ctx, db, v, good, false); !errors.Is(err, rules.ErrVersionExists) {
		t.Fatalf("want ErrVersionExists, got %v", err)
	}
	// A failed replace (bad code) leaves the old version intact.
	bad := []rules.Row{{Col1: "bad", Col2: "FX102", EffectiveDate: "2020-01-01", ModifierIndicator: "0"}}
	if err := rules.Import(ctx, db, v, bad, true); err == nil {
		t.Fatal("want error for bad code")
	}
	m, err := rules.Load(ctx, db, "fx-one")
	if err != nil || len(m) != 1 {
		t.Fatalf("baseline not intact: %v %v", m, err)
	}
}

func TestDiffRefusesMixedKinds(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	row := []rules.Row{{Col1: "FX101", Col2: "FX102", EffectiveDate: "2020-01-01", ModifierIndicator: "0"}}
	rules.Import(ctx, db, rules.Version{ID: "a1", Kind: rules.KindFictional, Label: "a", Filter: "none"}, row, false)
	rules.Import(ctx, db, rules.Version{ID: "b1", Kind: rules.KindCMS, Label: "b", Filter: "none"}, row, false)
	if _, err := rules.Diff(ctx, db, "a1", "b1", 5); err == nil {
		t.Fatal("want error mixing CMS and fictional")
	}
	if _, err := rules.Diff(ctx, db, "a1", "nope", 5); err == nil {
		t.Fatal("want error for missing version")
	}
}

func TestDiffIgnoresTableBoundaryShift(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	row := func(c1, c2 string) rules.Row {
		return rules.Row{Col1: c1, Col2: c2, EffectiveDate: "2020-01-01", ModifierIndicator: "0"}
	}
	// "a" covers FX100-FX500; "b" covers FX050-FX500, so FX060 moved into the table.
	rules.Import(ctx, db, rules.Version{ID: "a1", Kind: rules.KindCMS, Label: "a", Filter: "x",
		Col1Ranges: []rules.Col1Range{{Min: "FX100", Max: "FX500"}}}, []rules.Row{row("FX200", "FX201")}, false)
	rules.Import(ctx, db, rules.Version{ID: "b1", Kind: rules.KindCMS, Label: "b", Filter: "x",
		Col1Ranges: []rules.Col1Range{{Min: "FX050", Max: "FX500"}}}, []rules.Row{row("FX060", "FX201"), row("FX200", "FX201"), row("FX300", "FX201")}, false)
	d, err := rules.Diff(ctx, db, "a1", "b1", 5)
	if err != nil {
		t.Fatal(err)
	}
	if d.Counts[rules.ChangeAdded] != 1 || d.ExcludedNotInBoth != 1 {
		t.Fatalf("counts %v excluded %d", d.Counts, d.ExcludedNotInBoth)
	}
}

func TestVersionIDValidation(t *testing.T) {
	for _, ok := range []string{"v322r0", "fx-base"} {
		if !rules.ValidVersionID(ok) {
			t.Errorf("%s should be valid", ok)
		}
	}
	for _, bad := range []string{"", "V322", "../x", "a b", "x;DROP"} {
		if rules.ValidVersionID(bad) {
			t.Errorf("%q should be invalid", bad)
		}
	}
}
