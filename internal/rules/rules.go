// Package rules stores versioned NCCI PTP edit rows and diffs versions.
// Rule rows come only from imported CMS files or labeled fictional fixtures;
// nothing here accepts rows from the model.
package rules

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"

	"claimwatch/internal/store"
)

// Kinds of rule versions.
const (
	KindCMS       = "cms_import"
	KindFictional = "fictional_fixture"
)

// Row is one column 1 / column 2 edit.
type Row struct {
	Col1              string  `json:"col1"`
	Col2              string  `json:"col2"`
	Prior1996         bool    `json:"prior_1996,omitempty"`
	EffectiveDate     string  `json:"effective_date"`          // YYYY-MM-DD
	DeletionDate      *string `json:"deletion_date,omitempty"` // nil = no deletion
	ModifierIndicator string  `json:"modifier_indicator"`      // "0", "1" or "9"
	Rationale         string  `json:"rationale,omitempty"`
}

// Key identifies one exact row. A pair can have several rows: different
// effective periods (deleted in 2019, re-added in 2020), and sometimes the
// same effective date twice (an indicator-9 row deleted on its effective
// date next to the real edit). Only fully identical rows are duplicates.
func (r Row) Key() string {
	del := "*"
	if r.DeletionDate != nil {
		del = *r.DeletionDate
	}
	return r.Col1 + "|" + r.Col2 + "|" + r.EffectiveDate + "|" + del + "|" + r.ModifierIndicator
}

// GroupKey identifies the logical edit (pair + effective date) for diffs.
func (r Row) GroupKey() string { return r.Col1 + "|" + r.Col2 + "|" + r.EffectiveDate }

// PairKey identifies the column 1 / column 2 pair.
func (r Row) PairKey() string { return r.Col1 + "|" + r.Col2 }

// Index groups rows by pair for evaluation.
type Index map[string][]Row

// NewIndex builds a pair index from rows keyed any way.
func NewIndex(rows map[string]Row) Index {
	ix := Index{}
	for _, r := range rows {
		ix[r.PairKey()] = append(ix[r.PairKey()], r)
	}
	for k := range ix {
		rs := ix[k]
		sort.Slice(rs, func(i, j int) bool { return rs[i].EffectiveDate > rs[j].EffectiveDate })
	}
	return ix
}

// Lookup returns the row for col1|col2 active on date. exists reports
// whether the pair has any row at all in this version.
func (ix Index) Lookup(col1, col2, date string) (row Row, active, exists bool) {
	rs, ok := ix[col1+"|"+col2]
	if !ok {
		return Row{}, false, false
	}
	for _, r := range rs {
		if r.ActiveOn(date) {
			return r, true, true
		}
	}
	return Row{}, false, true
}

// DeletionSemantics documents how deletion dates are read.
const DeletionSemantics = "deletion date = last day the edit applies (inclusive). Inferred from the v32.3 files: deletion dates fall on quarter ends such as 12/31 and 3/31. " +
	"Rows with effective date = deletion date all carry modifier indicator 9 and are treated as never in effect. Verify against CMS NCCI documentation."

// ActiveOn reports whether the edit applies on date (YYYY-MM-DD).
func (r Row) ActiveOn(date string) bool {
	if date < r.EffectiveDate {
		return false
	}
	if r.DeletionDate == nil {
		return true
	}
	if r.ModifierIndicator == "9" && *r.DeletionDate == r.EffectiveDate {
		return false // deleted on its effective date: never in effect
	}
	return date <= *r.DeletionDate
}

// FileRef records one imported source file.
type FileRef struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
}

// Col1Range is the span of column 1 codes present in one imported table
// (before the clinic filter). Codes sort as strings, like the CMS files.
type Col1Range struct {
	Min string `json:"min"`
	Max string `json:"max"`
}

// CoversCol1 reports whether a column 1 code falls inside an imported table.
// Fictional versions (no ranges recorded) cover everything.
func (v Version) CoversCol1(code string) bool {
	if len(v.Col1Ranges) == 0 {
		return v.Kind == KindFictional
	}
	for _, r := range v.Col1Ranges {
		if code >= r.Min && code <= r.Max {
			return true
		}
	}
	return false
}

// Version is the metadata stored for one import.
type Version struct {
	ID           string      `json:"id"`
	Kind         string      `json:"kind"`
	Label        string      `json:"label"`
	FileName     string      `json:"file_name,omitempty"`
	FileSHA256   string      `json:"file_sha256,omitempty"`
	Files        []FileRef   `json:"files,omitempty"`
	Col1Ranges   []Col1Range `json:"col1_ranges,omitempty"`
	Filter       string      `json:"filter"`
	RowsRead     int         `json:"rows_read"`
	RowsKept     int         `json:"rows_kept"`
	RowsSkipped  int         `json:"rows_skipped_by_filter"`
	RowsRejected int         `json:"rows_rejected_malformed"`
	Duplicates   int         `json:"duplicates"`
	ImportedAt   string      `json:"imported_at"`
}

var versionIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,31}$`)

// ValidVersionID checks the version ID format (for example v322r0).
func ValidVersionID(id string) bool { return versionIDRe.MatchString(id) }

var codeRe = regexp.MustCompile(`^[0-9A-Z]{5}$`)

// ValidCode reports whether s looks like a 5-character HCPCS/CPT-style code.
func ValidCode(s string) bool { return codeRe.MatchString(s) }

// ErrVersionExists is returned when importing over an existing version.
var ErrVersionExists = errors.New("rule version already exists")

// Import writes a version and its rows in one transaction. If replace is
// false and the version exists, it fails and leaves the existing data intact.
func Import(ctx context.Context, db *sql.DB, v Version, rows []Row, replace bool) error {
	if !ValidVersionID(v.ID) {
		return fmt.Errorf("invalid version id %q", v.ID)
	}
	if v.Kind != KindCMS && v.Kind != KindFictional {
		return fmt.Errorf("invalid kind %q", v.Kind)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM rule_versions WHERE id = ?`, v.ID).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		if !replace {
			return fmt.Errorf("%w: %s", ErrVersionExists, v.ID)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM rule_rows WHERE version_id = ?`, v.ID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM rule_versions WHERE id = ?`, v.ID); err != nil {
			return err
		}
	}
	if v.ImportedAt == "" {
		v.ImportedAt = store.Now()
	}
	v.RowsKept = len(rows)
	if _, err := tx.ExecContext(ctx, `INSERT INTO rule_versions
		(id, kind, label, file_name, file_sha256, files, col1_ranges, filter, rows_read, rows_kept, rows_skipped, rows_rejected, duplicates, imported_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		v.ID, v.Kind, v.Label, v.FileName, v.FileSHA256, jsonOrNil(v.Files), jsonOrNil(v.Col1Ranges), v.Filter, v.RowsRead, v.RowsKept, v.RowsSkipped, v.RowsRejected, v.Duplicates, v.ImportedAt); err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO rule_rows
		(version_id, row_key, col1, col2, prior_1996, effective_date, deletion_date, modifier_indicator, rationale)
		VALUES (?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, r := range rows {
		if !ValidCode(r.Col1) || !ValidCode(r.Col2) {
			return fmt.Errorf("invalid code in row %s", r.Key())
		}
		if _, err := stmt.ExecContext(ctx, v.ID, r.Key(), r.Col1, r.Col2, boolInt(r.Prior1996), r.EffectiveDate, r.DeletionDate, r.ModifierIndicator, r.Rationale); err != nil {
			return fmt.Errorf("insert %s: %w", r.Key(), err)
		}
	}
	return tx.Commit()
}

func jsonOrNil[T any](xs []T) any {
	if len(xs) == 0 {
		return nil
	}
	b, _ := json.Marshal(xs)
	return string(b)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// GetVersion loads version metadata.
func GetVersion(ctx context.Context, db *sql.DB, id string) (Version, error) {
	var v Version
	var fileName, fileSHA, files, ranges sql.NullString
	err := db.QueryRowContext(ctx, `SELECT id, kind, label, file_name, file_sha256, files, col1_ranges, filter, rows_read, rows_kept, rows_skipped, rows_rejected, duplicates, imported_at
		FROM rule_versions WHERE id = ?`, id).Scan(&v.ID, &v.Kind, &v.Label, &fileName, &fileSHA, &files, &ranges, &v.Filter, &v.RowsRead, &v.RowsKept, &v.RowsSkipped, &v.RowsRejected, &v.Duplicates, &v.ImportedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return v, fmt.Errorf("rule version %q not imported", id)
	}
	if err != nil {
		return v, err
	}
	v.FileName, v.FileSHA256 = fileName.String, fileSHA.String
	if files.Valid {
		json.Unmarshal([]byte(files.String), &v.Files)
	}
	if ranges.Valid {
		json.Unmarshal([]byte(ranges.String), &v.Col1Ranges)
	}
	return v, nil
}

// ListVersions returns all imported versions.
func ListVersions(ctx context.Context, db *sql.DB) ([]Version, error) {
	rows, err := db.QueryContext(ctx, `SELECT id FROM rule_versions ORDER BY id`)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	out := make([]Version, 0, len(ids))
	for _, id := range ids {
		v, err := GetVersion(ctx, db, id)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// Load returns all rows of a version keyed by Row.Key.
func Load(ctx context.Context, db *sql.DB, id string) (map[string]Row, error) {
	if _, err := GetVersion(ctx, db, id); err != nil {
		return nil, err
	}
	rs, err := db.QueryContext(ctx, `SELECT col1, col2, prior_1996, effective_date, deletion_date, modifier_indicator, COALESCE(rationale,'')
		FROM rule_rows WHERE version_id = ?`, id)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	out := map[string]Row{}
	for rs.Next() {
		var r Row
		var prior int
		var del sql.NullString
		if err := rs.Scan(&r.Col1, &r.Col2, &prior, &r.EffectiveDate, &del, &r.ModifierIndicator, &r.Rationale); err != nil {
			return nil, err
		}
		r.Prior1996 = prior == 1
		if del.Valid {
			d := del.String
			r.DeletionDate = &d
		}
		out[r.Key()] = r
	}
	return out, rs.Err()
}

// Change describes one pair that differs between versions.
type Change struct {
	Col1   string `json:"col1"`
	Col2   string `json:"col2"`
	Before *Row   `json:"before,omitempty"`
	After  *Row   `json:"after,omitempty"`
}

// DiffResult summarizes changes from one version to another.
type DiffResult struct {
	From         Version             `json:"from"`
	To           Version             `json:"to"`
	Counts       map[string]int      `json:"counts"`
	Examples     map[string][]Change `json:"examples"`
	ExampleLimit int                 `json:"example_limit"`
	CodeFamilies map[string][]string `json:"code_families"`
	// TopFamilies lists family pairs per category, largest first.
	TopFamilies      map[string][]FamilyCount `json:"top_code_families"`
	DeletionSemantic string                   `json:"deletion_date_semantics"`
	// ExcludedNotInBoth counts rows skipped because their column 1 code is
	// only inside one version's imported tables (CMS moves table boundaries
	// between releases; those rows are not real changes).
	ExcludedNotInBoth int `json:"excluded_column1_not_covered_by_both"`
}

// Diff categories.
const (
	ChangeAdded           = "added"
	ChangeRemoved         = "removed_from_file"
	ChangeNewlyDeleted    = "deletion_date_added"
	ChangeModifierChanged = "modifier_indicator_changed"
	ChangeRowsChanged     = "multi_row_edit_changed"
	ChangeDeletionChanged = "deletion_date_changed"
)

// Diff compares two imported versions deterministically.
func Diff(ctx context.Context, db *sql.DB, fromID, toID string, exampleLimit int) (DiffResult, error) {
	var res DiffResult
	from, err := GetVersion(ctx, db, fromID)
	if err != nil {
		return res, err
	}
	to, err := GetVersion(ctx, db, toID)
	if err != nil {
		return res, err
	}
	if from.Kind != to.Kind {
		return res, fmt.Errorf("cannot diff %s (%s) against %s (%s): mixing CMS and fictional rules", fromID, from.Kind, toID, to.Kind)
	}
	a, err := Load(ctx, db, fromID)
	if err != nil {
		return res, err
	}
	b, err := Load(ctx, db, toID)
	if err != nil {
		return res, err
	}
	if exampleLimit <= 0 || exampleLimit > 50 {
		exampleLimit = 10
	}
	res = DiffResult{From: from, To: to, ExampleLimit: exampleLimit,
		Counts:           map[string]int{},
		Examples:         map[string][]Change{},
		CodeFamilies:     map[string][]string{},
		TopFamilies:      map[string][]FamilyCount{},
		DeletionSemantic: DeletionSemantics,
	}
	families := map[string]map[string]int{}
	inBoth := func(col1 string) bool {
		if from.Kind != KindCMS {
			return true
		}
		return from.CoversCol1(col1) && to.CoversCol1(col1)
	}
	add := func(cat string, before, after *Row) {
		res.Counts[cat]++
		var c Change
		if before != nil {
			c.Col1, c.Col2 = before.Col1, before.Col2
		} else {
			c.Col1, c.Col2 = after.Col1, after.Col2
		}
		c.Before, c.After = before, after
		res.Examples[cat] = append(res.Examples[cat], c)
		if families[cat] == nil {
			families[cat] = map[string]int{}
		}
		families[cat][family(c.Col1)+"/"+family(c.Col2)]++
	}
	ga, gb := groups(a), groups(b)
	for _, k := range sortedGroupKeys(gb) {
		nbs := gb[k]
		if !inBoth(nbs[0].Col1) {
			res.ExcludedNotInBoth += len(nbs)
			continue
		}
		oas, ok := ga[k]
		if !ok {
			for i := range nbs {
				add(ChangeAdded, nil, &nbs[i])
			}
			continue
		}
		if sameRows(oas, nbs) {
			continue
		}
		if len(oas) != 1 || len(nbs) != 1 {
			add(ChangeRowsChanged, &oas[0], &nbs[0])
			continue
		}
		oa, nb := oas[0], nbs[0]
		if oa.DeletionDate == nil && nb.DeletionDate != nil {
			add(ChangeNewlyDeleted, &oa, &nb)
		} else if !sameDate(oa.DeletionDate, nb.DeletionDate) {
			add(ChangeDeletionChanged, &oa, &nb)
		}
		if oa.ModifierIndicator != nb.ModifierIndicator {
			add(ChangeModifierChanged, &oa, &nb)
		}
	}
	for _, k := range sortedGroupKeys(ga) {
		if _, ok := gb[k]; ok {
			continue
		}
		oas := ga[k]
		if !inBoth(oas[0].Col1) {
			res.ExcludedNotInBoth += len(oas)
			continue
		}
		for i := range oas {
			add(ChangeRemoved, &oas[i], nil)
		}
	}
	for cat, ex := range res.Examples {
		if len(ex) > exampleLimit {
			res.Examples[cat] = ex[:exampleLimit]
		}
	}
	for cat, fs := range families {
		list := make([]string, 0, len(fs))
		top := make([]FamilyCount, 0, len(fs))
		for f, n := range fs {
			list = append(list, f)
			top = append(top, FamilyCount{Family: f, Count: n})
		}
		sort.Strings(list)
		sort.Slice(top, func(i, j int) bool {
			if top[i].Count != top[j].Count {
				return top[i].Count > top[j].Count
			}
			return top[i].Family < top[j].Family
		})
		res.CodeFamilies[cat] = list
		res.TopFamilies[cat] = top
	}
	return res, nil
}

// FamilyCount is a code-family pair (for example 093xx/992xx) and its row count.
type FamilyCount struct {
	Family string `json:"family"`
	Count  int    `json:"count"`
}

// family returns a code family label such as 992xx.
func family(code string) string {
	if len(code) < 3 {
		return code
	}
	return code[:3] + "xx"
}

func sameDate(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func groups(m map[string]Row) map[string][]Row {
	g := map[string][]Row{}
	for _, k := range sortedKeys(m) {
		r := m[k]
		g[r.GroupKey()] = append(g[r.GroupKey()], r)
	}
	return g
}

func sortedGroupKeys(m map[string][]Row) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// sameRows compares two row groups (already in Key order) ignoring rationale.
func sameRows(a, b []Row) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Key() != b[i].Key() {
			return false
		}
	}
	return true
}

func sortedKeys(m map[string]Row) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
