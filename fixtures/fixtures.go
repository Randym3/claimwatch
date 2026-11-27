// Package fixtures embeds the synthetic claims and fictional rule rows that
// ship with the repo. Nothing here came from CMS or from a real claim.
package fixtures

import (
	"embed"
	"encoding/json"
	"fmt"

	"claimwatch/internal/rules"
)

//go:embed synthetic/*.json fictional/*.json
var files embed.FS

// ClaimSets maps fixture-set names to their embedded files.
var ClaimSets = map[string]string{
	"clinic-demo":    "synthetic/clinic-demo.json",
	"fictional-demo": "synthetic/fictional-demo.json",
}

// ClaimsFile returns the raw JSON for a claim set.
func ClaimsFile(set string) ([]byte, error) {
	p, ok := ClaimSets[set]
	if !ok {
		return nil, fmt.Errorf("unknown fixture set %q", set)
	}
	return files.ReadFile(p)
}

// FictionalVersion is one embedded fictional rule version.
type FictionalVersion struct {
	ID    string      `json:"id"`
	Label string      `json:"label"`
	Rows  []rules.Row `json:"rows"`
}

// FictionalRules returns the embedded fictional rule versions.
func FictionalRules() ([]FictionalVersion, error) {
	b, err := files.ReadFile("fictional/rules.json")
	if err != nil {
		return nil, err
	}
	var doc struct {
		Versions []FictionalVersion `json:"versions"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	return doc.Versions, nil
}
