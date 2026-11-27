package ptp

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"claimwatch/config"
)

// Fictional sample in the expected CMS layout. FX codes are invented.
const sample = "NOTICE LINE: this is a fictional test file\n" +
	"Column 1\tColumn 2\t*=in existence prior to 1996\tEffective Date\tDeletion Date *=no data\tModifier 0=not allowed 1=allowed 9=not applicable\tPTP Edit Rationale\n" +
	"FX101\tFX102\t*\t19960101\t*\t0\tFictional rationale\n" +
	"FX101\tFX103\t\t20261001\t*\t1\tFictional rationale\n" +
	"FX104\tFX105\t\t20200101\t20270101\t1\tFictional rationale\n" +
	"FX104\tAB999\t\t20200101\t*\t1\tOut of range\n" +
	"FX106\tFX107\t\t2020-01-01\t*\t0\tBad date\n" +
	"FX106\tFX108\t\t20200101\t*\t7\tBad modifier\n" +
	"FX101\tFX102\t*\t19960101\t*\t0\tDuplicate\n"

var fxFilter = config.CodeRangeFilter{Mode: "both", Prefixes: []string{"FX"}}

func writeFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func zipOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	zw.Close()
	return buf.Bytes()
}

func TestParseText(t *testing.T) {
	res, err := ParseFile(writeFile(t, "t.txt", []byte(sample)), fxFilter)
	if err != nil {
		t.Fatal(err)
	}
	if res.RowsRead != 7 || res.RowsKept != 3 || res.RowsSkipped != 1 || res.RowsRejected != 2 || res.Duplicates != 1 {
		t.Fatalf("counts: %+v", res)
	}
	r := res.Rows[0]
	if !r.Prior1996 || r.EffectiveDate != "1996-01-01" || r.DeletionDate != nil || r.ModifierIndicator != "0" {
		t.Fatalf("row 0: %+v", r)
	}
	if d := res.Rows[2].DeletionDate; d == nil || *d != "2027-01-01" {
		t.Fatalf("deletion date: %v", d)
	}
}

func TestParseZipAndNestedZip(t *testing.T) {
	inner := zipOf(t, map[string]string{"table.txt": sample})
	outer := zipOf(t, map[string]string{"inner.zip": string(inner), "readme.pdf": "ignored"})
	res, err := ParseFile(writeFile(t, "outer.zip", outer), fxFilter)
	if err != nil {
		t.Fatal(err)
	}
	if res.RowsKept != 3 || len(res.Files) != 1 || !strings.HasSuffix(res.Files[0], "table.txt") {
		t.Fatalf("got %+v", res)
	}
	if len(res.FileSHA256) != 64 {
		t.Fatal("missing file hash")
	}
}

func TestParseFilesMultiTable(t *testing.T) {
	dir := t.TempDir()
	f1 := "FX101\tFX102\t\t20200101\t*\t0\tx\r\nFX103\tFX104\t\t20200101\t*\t1\tx\r\n"
	f4 := "FX801\tFX802\t\t20200101\t20261231\t1\tx\r\nFX901\tFX101\t\t20200101\t*\t0\tx\r\n"
	os.WriteFile(filepath.Join(dir, "t-f1.zip"), zipOf(t, map[string]string{"t-f1.TXT": f1, "t-f1.xlsx": "ignored"}), 0o600)
	os.WriteFile(filepath.Join(dir, "t-f4.zip"), zipOf(t, map[string]string{"t-f4.txt": f4}), 0o600)
	res, err := ParseFiles([]string{dir}, fxFilter)
	if err != nil {
		t.Fatal(err)
	}
	if res.RowsKept != 4 || len(res.Inputs) != 2 || len(res.Files) != 2 {
		t.Fatalf("got %+v", res)
	}
	if len(res.Col1Ranges) != 2 || res.Col1Ranges[0].Min != "FX101" || res.Col1Ranges[0].Max != "FX103" || res.Col1Ranges[1].Max != "FX901" {
		t.Fatalf("ranges %+v", res.Col1Ranges)
	}
	if res.Rows[2].DeletionDate == nil || *res.Rows[2].DeletionDate != "2026-12-31" {
		t.Fatalf("CRLF row parse: %+v", res.Rows[2])
	}
}

func TestZipTraversalRejected(t *testing.T) {
	z := zipOf(t, map[string]string{"../evil.txt": sample})
	if _, err := ParseFile(writeFile(t, "evil.zip", z), fxFilter); err == nil || !strings.Contains(err.Error(), "unsafe") {
		t.Fatalf("want unsafe-name error, got %v", err)
	}
	for _, bad := range []string{"/abs.txt", "a/../../b.txt", "a\\b.txt", ".."} {
		if SafeEntryName(bad) == nil {
			t.Errorf("SafeEntryName(%q) should fail", bad)
		}
	}
	if SafeEntryName("dir/ok.txt") != nil {
		t.Error("normal name rejected")
	}
}

func TestNoDataRowsFails(t *testing.T) {
	if _, err := ParseFile(writeFile(t, "x.txt", []byte("just a header\n")), fxFilter); err == nil {
		t.Fatal("want error for file with no data rows")
	}
	if _, err := ParseFile(writeFile(t, "x.xlsx", []byte("x")), fxFilter); err == nil {
		t.Fatal("want error for unsupported extension")
	}
}

func TestCodesStayStrings(t *testing.T) {
	data := "0001A\t00102\t\t20200101\t*\t0\tleading zeros\n"
	res, err := ParseFile(writeFile(t, "z.txt", []byte(data)), config.CodeRangeFilter{Mode: "either", Prefixes: []string{"000"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Rows[0].Col1 != "0001A" || res.Rows[0].Col2 != "00102" {
		t.Fatalf("codes mangled: %+v", res.Rows[0])
	}
}
