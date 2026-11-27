// Package testutil has shared test helpers. It is imported only by tests.
package testutil

import (
	"context"
	"database/sql"
	"net/http"
	"net/url"
	"path/filepath"
	"testing"

	"claimwatch/internal/store"
)

// DB opens a fresh database in a temp directory.
func DB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// Rewrite is an http.RoundTripper that sends every request to target
// (an httptest server URL) while keeping the original path. It lets tests
// exercise code that only accepts real gateway URLs.
type Rewrite struct {
	Target string
	Base   http.RoundTripper
	Seen   []*http.Request
}

// RoundTrip implements http.RoundTripper.
func (r *Rewrite) RoundTrip(req *http.Request) (*http.Response, error) {
	r.Seen = append(r.Seen, req.Clone(req.Context()))
	u, _ := url.Parse(r.Target)
	out := req.Clone(req.Context())
	out.URL.Scheme, out.URL.Host = u.Scheme, u.Host
	out.Host = u.Host
	base := r.Base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(out)
}
