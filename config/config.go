// Package config holds the fictional clinic profile, the source allowlist and
// runtime paths. The JSON files next to this file are embedded so the binary
// works from any directory.
package config

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed clinic.example.json
var clinicJSON []byte

//go:embed sources.allowlist.json
var allowlistJSON []byte

// ClinicProfile is the fictional clinic used for every demo run.
type ClinicProfile struct {
	Note                   string          `json:"_note"`
	ClinicID               string          `json:"clinic_id"`
	Name                   string          `json:"name"`
	State                  string          `json:"state"`
	Setting                string          `json:"setting"`
	ClaimType              string          `json:"claim_type"`
	PayersInScope          []string        `json:"payers_in_scope"`
	PayersOutOfScope       []string        `json:"payers_out_of_scope"`
	RuleFamiliesInScope    []string        `json:"rule_families_in_scope"`
	RuleFamiliesOutOfScope []string        `json:"rule_families_out_of_scope"`
	CodeRangeFilter        CodeRangeFilter `json:"code_range_filter"`
	Disclaimer             string          `json:"disclaimer"`
}

// CodeRangeFilter limits which PTP rows are imported.
type CodeRangeFilter struct {
	Note     string   `json:"_note"`
	Mode     string   `json:"mode"` // "both" or "either"
	Prefixes []string `json:"prefixes"`
}

// Matches reports whether a column 1 / column 2 pair passes the filter.
func (f CodeRangeFilter) Matches(col1, col2 string) bool {
	a, b := f.hasPrefix(col1), f.hasPrefix(col2)
	if f.Mode == "either" {
		return a || b
	}
	return a && b
}

// InRange reports whether a single code matches any prefix.
func (f CodeRangeFilter) InRange(code string) bool { return f.hasPrefix(code) }

func (f CodeRangeFilter) hasPrefix(code string) bool {
	for _, p := range f.Prefixes {
		if strings.HasPrefix(code, p) {
			return true
		}
	}
	return false
}

// Describe returns a stable, human-readable description stored with imports.
func (f CodeRangeFilter) Describe() string {
	mode := f.Mode
	if mode == "" {
		mode = "both"
	}
	return fmt.Sprintf("mode=%s prefixes=%s", mode, strings.Join(f.Prefixes, ","))
}

// Source is one allowlisted official URL.
type Source struct {
	ID            string            `json:"id"`
	Publisher     string            `json:"publisher"`
	Title         string            `json:"title"`
	URL           string            `json:"url"`
	KnownMetadata map[string]string `json:"known_metadata,omitempty"`
}

// Allowlist is the full set of fetchable sources.
type Allowlist struct {
	Note    string   `json:"_note"`
	Sources []Source `json:"sources"`
}

// Lookup returns the source with the given ID.
func (a Allowlist) Lookup(id string) (Source, bool) {
	for _, s := range a.Sources {
		if s.ID == id {
			return s, true
		}
	}
	return Source{}, false
}

// IDs lists the allowlisted source IDs.
func (a Allowlist) IDs() []string {
	out := make([]string, 0, len(a.Sources))
	for _, s := range a.Sources {
		out = append(out, s.ID)
	}
	return out
}

// Clinic returns the embedded fictional clinic profile.
func Clinic() (ClinicProfile, error) {
	var c ClinicProfile
	if err := json.Unmarshal(clinicJSON, &c); err != nil {
		return c, fmt.Errorf("parse clinic profile: %w", err)
	}
	if !strings.HasPrefix(c.ClinicID, "SYN-") {
		return c, errors.New("clinic profile must use a SYN- id")
	}
	return c, nil
}

// Sources returns the embedded source allowlist.
func Sources() (Allowlist, error) {
	var a Allowlist
	if err := json.Unmarshal(allowlistJSON, &a); err != nil {
		return a, fmt.Errorf("parse allowlist: %w", err)
	}
	for _, s := range a.Sources {
		if !strings.HasPrefix(s.URL, "https://") {
			return a, fmt.Errorf("allowlist source %q is not https", s.ID)
		}
	}
	return a, nil
}

// DataDir returns the private data directory (CLAIMWATCH_DATA, default
// ~/claimwatch-data). It lives outside the repository.
func DataDir() (string, error) {
	if d := os.Getenv("CLAIMWATCH_DATA"); d != "" {
		return filepath.Abs(d)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "claimwatch-data"), nil
}

// DBPath returns the SQLite path inside the data directory.
func DBPath(dataDir string) string { return filepath.Join(dataDir, "claimwatch.db") }
