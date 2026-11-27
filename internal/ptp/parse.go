// Package ptp parses CMS NCCI practitioner PTP edit files supplied by the
// owner (a ZIP or the tab-delimited TXT inside it). The owner downloads these
// after accepting the CMS/AMA license; this package never downloads anything.
//
// Expected columns, in order (verify against the real file):
//
//	Column 1 | Column 2 | *=in existence prior to 1996 | Effective Date |
//	Deletion Date (*=no data) | Modifier (0/1/9) | PTP Edit Rationale
//
// Header and notice lines are skipped. Data rows are recognized by shape.
package ptp

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"claimwatch/internal/rules"
)

// Limits for owner-supplied archives.
const (
	MaxArchiveBytes = 512 << 20 // compressed input
	MaxEntryBytes   = 1 << 30   // uncompressed per entry
	MaxTotalBytes   = 2 << 30   // uncompressed total
	MaxRejectSample = 5
)

// Filter decides which pairs to keep.
type Filter interface {
	Matches(col1, col2 string) bool
	Describe() string
}

// Result is the outcome of parsing.
type Result struct {
	Rows          []rules.Row       `json:"-"`
	FileSHA256    string            `json:"combined_sha256"`
	Inputs        []rules.FileRef   `json:"inputs"`
	Files         []string          `json:"tables_parsed"`
	Col1Ranges    []rules.Col1Range `json:"col1_ranges"`
	RowsRead      int               `json:"rows_read"`
	RowsKept      int               `json:"rows_kept"`
	RowsSkipped   int               `json:"rows_skipped_by_filter"`
	RowsRejected  int               `json:"rows_rejected_malformed"`
	Duplicates    int               `json:"duplicates"`
	RejectSamples []string          `json:"reject_samples,omitempty"`
	NonDataLines  int               `json:"non_data_lines"`
}

// ParseFile parses one .zip or .txt file from disk.
func ParseFile(p string, f Filter) (*Result, error) { return ParseFiles([]string{p}, f) }

// ParseFiles parses several tables (for example f1 and f4) into one version.
// A directory argument expands to the .zip/.txt files directly inside it.
func ParseFiles(paths []string, f Filter) (*Result, error) {
	expanded, err := expand(paths)
	if err != nil {
		return nil, err
	}
	res := &Result{}
	seen := map[string]bool{}
	var total int64
	for _, p := range expanded {
		st, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		if st.Size() > MaxArchiveBytes {
			return nil, fmt.Errorf("%s is %d bytes, over the %d byte cap", p, st.Size(), MaxArchiveBytes)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(data)
		res.Inputs = append(res.Inputs, rules.FileRef{Name: filepath.Base(p), SHA256: hex.EncodeToString(sum[:])})
		switch strings.ToLower(filepath.Ext(p)) {
		case ".zip":
			if err := parseZip(data, filepath.Base(p), f, res, seen, &total, 0); err != nil {
				return nil, err
			}
		case ".txt":
			if err := parseText(bytes.NewReader(data), filepath.Base(p), f, res, seen); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("unsupported file type %q: give the CMS .zip or the .txt inside it", filepath.Ext(p))
		}
	}
	h := sha256.New()
	for _, in := range res.Inputs {
		h.Write([]byte(in.Name + ":" + in.SHA256 + "\n"))
	}
	res.FileSHA256 = hex.EncodeToString(h.Sum(nil))
	if len(res.Files) == 0 {
		return nil, errors.New("no .txt PTP table found in the archive (XLSX-only archives are not supported yet)")
	}
	if res.RowsRead == 0 {
		return nil, errors.New("no PTP data rows recognized; the column format may differ from what this parser expects")
	}
	res.RowsKept = len(res.Rows)
	return res, nil
}

func expand(paths []string) ([]string, error) {
	var out []string
	for _, p := range paths {
		st, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		if !st.IsDir() {
			out = append(out, p)
			continue
		}
		ents, err := os.ReadDir(p)
		if err != nil {
			return nil, err
		}
		for _, e := range ents {
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if !e.IsDir() && (ext == ".zip" || ext == ".txt") {
				out = append(out, filepath.Join(p, e.Name()))
			}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no .zip or .txt files given")
	}
	sort.Strings(out)
	return out, nil
}

// SafeEntryName rejects absolute paths, traversal and odd names.
func SafeEntryName(name string) error {
	if name == "" || strings.Contains(name, "\\") || strings.HasPrefix(name, "/") || strings.Contains(name, "\x00") {
		return fmt.Errorf("unsafe archive entry name %q", name)
	}
	clean := path.Clean(name)
	if clean == ".." || strings.HasPrefix(clean, "../") || strings.Contains(clean, "/../") {
		return fmt.Errorf("unsafe archive entry name %q", name)
	}
	return nil
}

func parseZip(data []byte, label string, f Filter, res *Result, seen map[string]bool, total *int64, depth int) error {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("open zip %s: %w", label, err)
	}
	for _, e := range zr.File {
		if err := SafeEntryName(e.Name); err != nil {
			return err
		}
		if e.FileInfo().IsDir() {
			continue
		}
		if e.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("archive entry %q is a symlink", e.Name)
		}
		ext := strings.ToLower(path.Ext(e.Name))
		if ext != ".txt" && ext != ".zip" {
			continue
		}
		if e.UncompressedSize64 > MaxEntryBytes {
			return fmt.Errorf("archive entry %q is too large", e.Name)
		}
		rc, err := e.Open()
		if err != nil {
			return err
		}
		body, err := io.ReadAll(io.LimitReader(rc, MaxEntryBytes+1))
		rc.Close()
		if err != nil {
			return err
		}
		if int64(len(body)) > MaxEntryBytes {
			return fmt.Errorf("archive entry %q expands past the size cap", e.Name)
		}
		*total += int64(len(body))
		if *total > MaxTotalBytes {
			return errors.New("archive expands past the total size cap")
		}
		name := label + "/" + e.Name
		if ext == ".zip" {
			if depth >= 1 {
				return fmt.Errorf("nested archive %q is too deep", e.Name)
			}
			if err := parseZip(body, name, f, res, seen, total, depth+1); err != nil {
				return err
			}
			continue
		}
		if err := parseText(bytes.NewReader(body), name, f, res, seen); err != nil {
			return err
		}
	}
	return nil
}

var (
	codeRe = regexp.MustCompile(`^[0-9A-Z]{5}$`)
	dateRe = regexp.MustCompile(`^\d{8}$`)
)

func parseText(r io.Reader, name string, f Filter, res *Result, seen map[string]bool) error {
	res.Files = append(res.Files, name)
	var rng rules.Col1Range
	defer func() {
		if rng.Min != "" {
			res.Col1Ranges = append(res.Col1Ranges, rng)
		}
	}()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		fields := splitLine(line)
		if len(fields) < 6 || !codeRe.MatchString(fields[0]) || !codeRe.MatchString(fields[1]) {
			res.NonDataLines++
			continue
		}
		res.RowsRead++
		if rng.Min == "" || fields[0] < rng.Min {
			rng.Min = fields[0]
		}
		if fields[0] > rng.Max {
			rng.Max = fields[0]
		}
		row, err := toRow(fields)
		if err != nil {
			res.RowsRejected++
			if len(res.RejectSamples) < MaxRejectSample {
				res.RejectSamples = append(res.RejectSamples, fmt.Sprintf("%s|%s: %v", fields[0], fields[1], err))
			}
			continue
		}
		if !f.Matches(row.Col1, row.Col2) {
			res.RowsSkipped++
			continue
		}
		if seen[row.Key()] {
			res.Duplicates++
			continue
		}
		seen[row.Key()] = true
		res.Rows = append(res.Rows, row)
	}
	return sc.Err()
}

// splitLine splits a tab-delimited line, falling back to CSV when there are
// no tabs. Fields are trimmed of spaces and quotes.
func splitLine(line string) []string {
	var parts []string
	if strings.Contains(line, "\t") {
		parts = strings.Split(line, "\t")
	} else if strings.Count(line, ",") >= 5 {
		cr := csv.NewReader(strings.NewReader(line))
		cr.LazyQuotes = true
		rec, err := cr.Read()
		if err != nil {
			return nil
		}
		parts = rec
	} else {
		return nil
	}
	for i, p := range parts {
		parts[i] = strings.Trim(strings.TrimSpace(p), `"`)
	}
	return parts
}

func toRow(f []string) (rules.Row, error) {
	var r rules.Row
	r.Col1, r.Col2 = f[0], f[1]
	switch f[2] {
	case "*":
		r.Prior1996 = true
	case "":
	default:
		return r, fmt.Errorf("unexpected prior-1996 marker %q", f[2])
	}
	eff, err := parseDate(f[3])
	if err != nil {
		return r, fmt.Errorf("effective date: %w", err)
	}
	r.EffectiveDate = eff
	if f[4] != "*" && f[4] != "" {
		d, err := parseDate(f[4])
		if err != nil {
			return r, fmt.Errorf("deletion date: %w", err)
		}
		r.DeletionDate = &d
	}
	switch f[5] {
	case "0", "1", "9":
		r.ModifierIndicator = f[5]
	default:
		return r, fmt.Errorf("unknown modifier indicator %q", f[5])
	}
	if len(f) > 6 {
		r.Rationale = truncate(f[6], 200)
	}
	return r, nil
}

func parseDate(s string) (string, error) {
	if !dateRe.MatchString(s) {
		return "", fmt.Errorf("not YYYYMMDD: %q", s)
	}
	t, err := time.Parse("20060102", s)
	if err != nil {
		return "", err
	}
	return t.Format("2006-01-02"), nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
