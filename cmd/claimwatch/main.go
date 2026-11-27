// Command claimwatch is the ClaimWatch MCP server (claimwatch mcp) and the
// owner CLI. Owner-only commands (proposal publish) are denied to the agent
// in .claude/settings.json and have no MCP tool.
package main

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"claimwatch/config"
	"claimwatch/fixtures"
	"claimwatch/internal/claims"
	"claimwatch/internal/classify"
	"claimwatch/internal/github"
	"claimwatch/internal/mcpserver"
	"claimwatch/internal/proposal"
	"claimwatch/internal/ptp"
	"claimwatch/internal/rules"
	"claimwatch/internal/source"
	"claimwatch/internal/store"
)

const usage = `claimwatch: personal healthcare billing agent tools (synthetic data only)

Usage:
  claimwatch init --demo                         create the DB, seed synthetic claims and fictional rules
  claimwatch import-ptp --file PATH --version ID import an owner-downloaded CMS PTP .zip/.txt (clinic code range only)
  claimwatch status                              show data dir, versions, sources, proposals
  claimwatch diff --from ID --to ID              diff two rule versions (read-only)
  claimwatch simulate --set S --baseline ID --candidate ID
  claimwatch check --set S --version ID          per-claim results for one rule version (read-only)
  claimwatch proposal list
  claimwatch proposal show ID                    print the exact issue target, title, body and digest
  claimwatch proposal publish ID --digest SHA256 OWNER ONLY: create the GitHub issue via the Sprites connector
  claimwatch mcp                                 run the MCP server on stdio (used by Claude Code)

Environment:
  CLAIMWATCH_DATA                private data dir (default ~/claimwatch-data)
  CLAIMWATCH_JEV                 mock (default) or live
  CLAIMWATCH_JEV_BASE_URL        https://api.sprites.dev/v1/gateway/typesafe/<connection_id>
  CLAIMWATCH_JEV_MODEL           default jev-latest
  CLAIMWATCH_GITHUB_REPO         owner/name the proposal targets
  CLAIMWATCH_GITHUB_GATEWAY_URL  https://api.sprites.dev/v1/gateway/github/<connection_id>
`

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stdin, log); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

type env struct {
	db      *sql.DB
	dataDir string
	profile config.ClinicProfile
	allow   config.Allowlist
}

func open(ctx context.Context) (*env, error) {
	dir, err := config.DataDir()
	if err != nil {
		return nil, err
	}
	if inside, _ := insideRepo(dir); inside {
		return nil, fmt.Errorf("data dir %s is inside a git checkout; keep private data outside the repo", dir)
	}
	db, err := store.Open(ctx, config.DBPath(dir))
	if err != nil {
		return nil, err
	}
	p, err := config.Clinic()
	if err != nil {
		return nil, err
	}
	a, err := config.Sources()
	if err != nil {
		return nil, err
	}
	return &env{db: db, dataDir: dir, profile: p, allow: a}, nil
}

// insideRepo reports whether dir is inside a directory containing .git.
func insideRepo(dir string) (bool, error) {
	d := dir
	for {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return true, nil
		}
		parent := filepath.Dir(d)
		if parent == d {
			return false, nil
		}
		d = parent
	}
}

func run(ctx context.Context, args []string, out io.Writer, in io.Reader, log *slog.Logger) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(out, usage)
		return nil
	}
	e, err := open(ctx)
	if err != nil {
		return err
	}
	defer e.db.Close()
	switch args[0] {
	case "init":
		return cmdInit(ctx, e, args[1:], out)
	case "import-ptp":
		return cmdImport(ctx, e, args[1:], out, log)
	case "status":
		return cmdStatus(ctx, e, out)
	case "diff":
		fs := flag.NewFlagSet("diff", flag.ContinueOnError)
		from, to := fs.String("from", "", "from version"), fs.String("to", "", "to version")
		limit := fs.Int("examples", 5, "examples per category")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		d, err := rules.Diff(ctx, e.db, *from, *to, *limit)
		if err != nil {
			return err
		}
		return printJSON(out, d)
	case "simulate":
		fs := flag.NewFlagSet("simulate", flag.ContinueOnError)
		set := fs.String("set", "clinic-demo", "fixture set")
		base, cand := fs.String("baseline", "", "baseline version"), fs.String("candidate", "", "candidate version")
		limit := fs.Int("examples", 5, "changed claims to show")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		sim, err := claims.Compare(ctx, e.db, e.profile, *set, *base, *cand, *limit)
		if err != nil {
			return err
		}
		return printJSON(out, sim)
	case "check":
		fs := flag.NewFlagSet("check", flag.ContinueOnError)
		set := fs.String("set", "clinic-demo", "fixture set")
		ver := fs.String("version", "", "rule version")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		rs, err := claims.CheckSet(ctx, e.db, e.profile, *set, *ver)
		if err != nil {
			return err
		}
		for _, r := range rs {
			fmt.Fprintf(out, "%-13s %-16s %s\n", r.ClaimID, r.Result, r.Scenario)
			for _, h := range r.Hits {
				fmt.Fprintf(out, "    %s line %d -> line %d, indicator %s %s\n", h.ReasonID, h.Col1Line, h.Col2Line, h.ModifierIndicator, h.Note)
			}
			for _, why := range r.Reasons {
				fmt.Fprintf(out, "    %s\n", why)
			}
		}
		return nil
	case "proposal":
		return cmdProposal(ctx, e, args[1:], out, in)
	case "mcp":
		return cmdMCP(ctx, e, log)
	default:
		return fmt.Errorf("unknown command %q (try claimwatch help)", args[0])
	}
}

func cmdInit(ctx context.Context, e *env, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	demo := fs.Bool("demo", false, "seed synthetic claims and fictional rule fixtures")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(e.dataDir, "ptp"), 0o700); err != nil {
		return err
	}
	if !*demo {
		fmt.Fprintf(out, "Database ready at %s\n", config.DBPath(e.dataDir))
		return nil
	}
	for set := range fixtures.ClaimSets {
		raw, err := fixtures.ClaimsFile(set)
		if err != nil {
			return err
		}
		cs, err := claims.ParseSet(raw, set)
		if err != nil {
			return err
		}
		if err := claims.Seed(ctx, e.db, set, cs); err != nil {
			return err
		}
		fmt.Fprintf(out, "Seeded %d synthetic claims in fixture set %s\n", len(cs), set)
	}
	vs, err := fixtures.FictionalRules()
	if err != nil {
		return err
	}
	for _, v := range vs {
		if err := rules.Import(ctx, e.db, rules.Version{ID: v.ID, Kind: rules.KindFictional, Label: v.Label,
			Filter: "none (fictional fixture)", RowsRead: len(v.Rows)}, v.Rows, true); err != nil {
			return err
		}
		fmt.Fprintf(out, "Loaded fictional rule version %s (%d rows, not CMS data)\n", v.ID, len(v.Rows))
	}
	fmt.Fprintf(out, "Database ready at %s\n", config.DBPath(e.dataDir))
	return nil
}

func cmdImport(ctx context.Context, e *env, args []string, out io.Writer, log *slog.Logger) error {
	fs := flag.NewFlagSet("import-ptp", flag.ContinueOnError)
	var files multiFlag
	fs.Var(&files, "file", "CMS PTP .zip/.txt, or a directory of them (repeatable)")
	version := fs.String("version", "", "version ID, for example v322r0")
	label := fs.String("label", "", "human label, for example 'Practitioner PTP v32.2 (eff 2026-07-01)'")
	replace := fs.Bool("replace", false, "replace an existing version of the same ID")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if len(files) == 0 || *version == "" {
		return errors.New("--file and --version are required")
	}
	var abs []string
	for _, f := range files {
		a, err := filepath.Abs(f)
		if err != nil {
			return err
		}
		if inside, _ := insideRepo(a); inside {
			return fmt.Errorf("refusing to import %s from inside a git checkout; keep licensed CMS files in ~/claimwatch-data", f)
		}
		abs = append(abs, a)
	}
	res, err := ptp.ParseFiles(abs, e.profile.CodeRangeFilter)
	if err != nil {
		return err
	}
	if *label == "" {
		*label = "CMS practitioner PTP " + *version
	}
	names := make([]string, 0, len(res.Inputs))
	for _, in := range res.Inputs {
		names = append(names, in.Name)
	}
	v := rules.Version{ID: *version, Kind: rules.KindCMS, Label: *label, FileName: strings.Join(names, ","), FileSHA256: res.FileSHA256,
		Files: res.Inputs, Col1Ranges: res.Col1Ranges,
		Filter: e.profile.CodeRangeFilter.Describe(), RowsRead: res.RowsRead, RowsSkipped: res.RowsSkipped,
		RowsRejected: res.RowsRejected, Duplicates: res.Duplicates}
	if err := rules.Import(ctx, e.db, v, res.Rows, *replace); err != nil {
		return err
	}
	log.Info("import-ptp", "version", *version, "rows_kept", res.RowsKept)
	return printJSON(out, map[string]any{"version": *version, "parse": res, "filter": v.Filter,
		"note": "Rows stay in the private data dir. Never commit them."})
}

func cmdStatus(ctx context.Context, e *env, out io.Writer) error {
	fmt.Fprintf(out, "Data dir: %s\nClinic:   %s (%s)\n", e.dataDir, e.profile.Name, e.profile.ClinicID)
	fmt.Fprintf(out, "Jev mode: %s   GitHub target: %s\n\n", envOr("CLAIMWATCH_JEV", "mock"), envOr("CLAIMWATCH_GITHUB_REPO", proposal.PlaceholderRepo+" (placeholder)"))
	vs, err := rules.ListVersions(ctx, e.db)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "Rule versions:")
	if len(vs) == 0 {
		fmt.Fprintln(out, "  (none; run init --demo and import-ptp)")
	}
	for _, v := range vs {
		fmt.Fprintf(out, "  %-10s %-18s rows=%-6d %s\n", v.ID, v.Kind, v.RowsKept, v.Label)
	}
	var n int
	e.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM synthetic_claims`).Scan(&n)
	fmt.Fprintf(out, "\nSynthetic claims: %d\n", n)
	rs, err := e.db.QueryContext(ctx, `SELECT source_id, sha256, fetched_at FROM source_versions ORDER BY id`)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "\nFetched sources:")
	for rs.Next() {
		var id, sha, at string
		rs.Scan(&id, &sha, &at)
		fmt.Fprintf(out, "  %-18s %s...  %s\n", id, sha[:16], at)
	}
	rs.Close()
	ps, err := proposal.List(ctx, e.db)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "\nProposals:")
	for _, p := range ps {
		fmt.Fprintf(out, "  %s  %-10s %s\n", p.ID, p.Status, p.Title)
	}
	return nil
}

func cmdProposal(ctx context.Context, e *env, args []string, out io.Writer, in io.Reader) error {
	if len(args) == 0 {
		return errors.New("usage: proposal list | show ID | publish ID --digest SHA256")
	}
	switch args[0] {
	case "list":
		ps, err := proposal.List(ctx, e.db)
		if err != nil {
			return err
		}
		for _, p := range ps {
			fmt.Fprintf(out, "%s  %-10s %s\n", p.ID, p.Status, p.Title)
		}
		return nil
	case "show":
		if len(args) < 2 {
			return errors.New("usage: proposal show ID")
		}
		p, err := proposal.Get(ctx, e.db, args[1])
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Proposal:  %s\nStatus:    %s\nTarget:    GitHub issue in %s\nDigest:    %s\nTitle:     %s\n\n----- body -----\n%s\n----- end body -----\n",
			p.ID, p.Status, p.TargetRepo, p.Digest, p.Title, p.Body)
		var st, url sql.NullString
		e.db.QueryRowContext(ctx, `SELECT status, result_url FROM external_actions WHERE proposal_id = ?`, p.ID).Scan(&st, &url)
		if st.Valid {
			fmt.Fprintf(out, "External action: %s %s\n", st.String, url.String)
		}
		if p.Status == "draft" {
			fmt.Fprintf(out, "\nTo publish (owner only, from a trusted terminal, with Claude exited):\n  ./bin/claimwatch proposal publish %s --digest %s\n", p.ID, p.Digest)
		}
		return nil
	case "publish":
		fs := flag.NewFlagSet("publish", flag.ContinueOnError)
		digest := fs.String("digest", "", "the exact SHA-256 digest shown by proposal show")
		yes := fs.Bool("yes", false, "skip the interactive confirmation")
		if len(args) < 2 {
			return errors.New("usage: proposal publish ID --digest SHA256")
		}
		id := args[1]
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if *digest == "" {
			return errors.New("--digest is required")
		}
		p, err := proposal.Get(ctx, e.db, id)
		if err != nil {
			return err
		}
		if !*yes {
			fmt.Fprintf(out, "About to create ONE GitHub issue in %s titled:\n  %s\nType the proposal ID to confirm: ", p.TargetRepo, p.Title)
			line, _ := bufio.NewReader(in).ReadString('\n')
			if strings.TrimSpace(line) != id {
				return errors.New("confirmation did not match; nothing was sent")
			}
		}
		pub := &github.Publisher{DB: e.db, BaseURL: os.Getenv("CLAIMWATCH_GITHUB_GATEWAY_URL")}
		o, err := pub.Publish(ctx, id, *digest)
		if err != nil {
			return err
		}
		return printJSON(out, o)
	default:
		return fmt.Errorf("unknown proposal command %q", args[0])
	}
}

func cmdMCP(ctx context.Context, e *env, log *slog.Logger) error {
	mode := envOr("CLAIMWATCH_JEV", "mock")
	if mode != "live" {
		mode = "mock"
	}
	a := &mcpserver.App{DB: e.db, Profile: e.profile, Allowlist: e.allow, Log: log,
		TargetRepo: os.Getenv("CLAIMWATCH_GITHUB_REPO"),
		Fetcher:    &source.Fetcher{DB: e.db, Allowlist: e.allow, RawDir: filepath.Join(e.dataDir, "sources")},
		Classifier: &classify.Classifier{DB: e.db, Profile: e.profile, Mode: mode,
			BaseURL: os.Getenv("CLAIMWATCH_JEV_BASE_URL"), Model: os.Getenv("CLAIMWATCH_JEV_MODEL")},
	}
	if a.TargetRepo == "" {
		a.TargetRepo = proposal.PlaceholderRepo
	}
	log.Info("mcp server starting", "version", mcpserver.Version, "jev_mode", mode, "data_dir", e.dataDir)
	return mcpserver.NewServer(a).Run(ctx, &mcp.StdioTransport{})
}

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func printJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
