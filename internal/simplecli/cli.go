// Package simplecli exposes the on-demand, local-only Quantum Log product.
package simplecli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/janpereira-dev/quantum_log/internal/app"
	"github.com/janpereira-dev/quantum_log/internal/config"
	"github.com/janpereira-dev/quantum_log/internal/csvsafe"
	"github.com/janpereira-dev/quantum_log/internal/ingest/codexsession"
	"github.com/janpereira-dev/quantum_log/internal/ingest/pisession"
	"github.com/janpereira-dev/quantum_log/internal/storage/sqlite"
)

type Version struct {
	Version, Commit, BuildDate string
}

type Row struct {
	Project  string `json:"project"`
	Agent    string `json:"agent"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Tokens   int64  `json:"tokens"`
	Quality  string `json:"quality"`
}

type Summary struct {
	UsageSamples int64  `json:"usage_samples"`
	TotalTokens  int64  `json:"total_tokens"`
	CostQuality  string `json:"cost_quality"`
	Rows         []Row  `json:"rows"`
}

type ImportResult struct {
	Files      int `json:"files"`
	Candidates int `json:"candidate_files"`
	Samples    int `json:"samples"`
	Duplicates int `json:"duplicates"`
	Skipped    int `json:"skipped"`
}

type sessionFormat string

const (
	formatCodex sessionFormat = "codex"
	formatPi    sessionFormat = "pi"
)

const help = `Quantum Log — local Codex and Pi usage, on demand

Usage:
  qlog                         Show imported usage
  qlog import [flags] [path]    Read local Codex and Pi session logs
  qlog report [flags]          Show usage by project and model
  qlog export [flags]          Write an aggregate CSV to stdout
  qlog migrate                 Upgrade an explicitly selected older ledger

Import flags: --days 7 --limit 100 --json
Report flags: --today --project <slug> --json
Export flags: --today --project <slug>
Global flags: --home <directory> --version --help

Import reads the newest 100 files modified in the last 7 days by default.
An explicit file is imported regardless of its age. Put flags before the path.
No service, watcher, startup entry, or agent configuration is installed.
Usage samples are counter intervals, not a count of model calls. Costs are unavailable.
`

// Run performs one operation and returns; it never starts background processes.
func Run(ctx context.Context, args []string, out, errOut io.Writer, version Version) error {
	home, args, err := extractHome(args)
	if err != nil {
		return err
	}
	if len(args) > 0 {
		switch args[0] {
		case "help", "--help", "-h":
			_, err := io.WriteString(out, help)
			return err
		case "--version":
			_, err := fmt.Fprintf(out, "qlog %s (commit %s, built %s)\n", version.Version, version.Commit, version.BuildDate)
			return err
		}
	}
	if home == "" {
		paths, err := config.Resolve("")
		if err != nil {
			return err
		}
		home = filepath.Join(paths.Home, "simple")
	}
	command := "report"
	if len(args) > 0 {
		command, args = args[0], args[1:]
	}
	switch command {
	case "import":
		return importSessions(ctx, home, args, out, errOut)
	case "migrate":
		return migrate(ctx, home, args, out, errOut)
	case "report", "export":
		return report(ctx, home, command, args, out, errOut)
	default:
		return fmt.Errorf("unknown command %q; run qlog --help", command)
	}
}

func migrate(ctx context.Context, home string, args []string, out, errOut io.Writer) (resultErr error) {
	flags := flag.NewFlagSet("migrate", flag.ContinueOnError)
	flags.SetOutput(errOut)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("migrate accepts no positional arguments; use --home to select the ledger")
	}
	paths, err := config.Resolve(home)
	if err != nil {
		return err
	}
	if _, err := os.Stat(paths.Database); err != nil {
		return fmt.Errorf("migrate requires an existing ledger; run qlog import to create one: %w", err)
	}
	service, err := app.Open(ctx, home)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, service.Close()) }()
	_, err = fmt.Fprintln(out, "Ledger schema upgraded. Existing usage evidence is retained.")
	return err
}

func extractHome(args []string) (string, []string, error) {
	var home string
	remaining := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--":
			return home, append(remaining, args[i:]...), nil
		case args[i] == "--home":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
				return "", nil, errors.New("--home requires a directory")
			}
			i++
			home = args[i]
			if strings.TrimSpace(home) == "" {
				return "", nil, errors.New("--home requires a non-empty directory")
			}
		case strings.HasPrefix(args[i], "--home="):
			home = strings.TrimPrefix(args[i], "--home=")
			if strings.TrimSpace(home) == "" {
				return "", nil, errors.New("--home requires a non-empty directory")
			}
		default:
			remaining = append(remaining, args[i])
		}
	}
	return home, remaining, nil
}

func importSessions(ctx context.Context, home string, args []string, out, errOut io.Writer) (resultErr error) {
	flags := flag.NewFlagSet("import", flag.ContinueOnError)
	flags.SetOutput(errOut)
	days := flags.Int("days", 7, "include files modified in the last N days")
	limit := flags.Int("limit", 100, "maximum files per import (1-100)")
	jsonOutput := flags.Bool("json", false, "output a JSON import result")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() > 1 {
		return errors.New("import accepts one file or directory; put flags before the path")
	}
	if *days < 1 || *days > 36500 || *limit < 1 || *limit > 100 {
		return errors.New("--days must be 1-36500 and --limit must be 1-100")
	}
	path := flags.Arg(0)
	var roots []string
	var err error
	if path != "" {
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("inspect explicit source: %w", err)
		}
		roots = []string{path}
	} else {
		roots, err = defaultSessionRoots()
		if err != nil {
			return err
		}
	}
	files, candidates, err := discoverRoots(ctx, roots, time.Now().AddDate(0, 0, -*days), *limit)
	if err != nil {
		return err
	}
	result := ImportResult{Candidates: candidates}
	if len(files) > 0 {
		service, err := app.Initialize(ctx, home)
		if err != nil {
			return err
		}
		defer func() { resultErr = errors.Join(resultErr, service.Close()) }()
		codexImporter := codexsession.New(service)
		piImporter := pisession.New(service)
		for _, path := range files {
			if err := ctx.Err(); err != nil {
				return err
			}
			format, err := detectSessionFormat(path)
			if err != nil {
				return fmt.Errorf("detect session %s: %w", filepath.Base(path), err)
			}
			file, err := os.Open(path)
			if err != nil {
				return fmt.Errorf("open source session: %w", err)
			}
			var samples, duplicates, skipped int
			var importErr error
			switch format {
			case formatCodex:
				imported, err := codexImporter.Import(ctx, file)
				samples, duplicates, skipped = imported.Samples, imported.Duplicates, imported.Skipped
				importErr = err
			case formatPi:
				imported, err := piImporter.Import(ctx, file)
				samples, duplicates, skipped = imported.Samples, imported.Duplicates, imported.Skipped
				importErr = err
			}
			closeErr := file.Close()
			if err := errors.Join(importErr, closeErr); err != nil {
				return fmt.Errorf("import session %s: %w", filepath.Base(path), err)
			}
			result.Files++
			result.Samples += samples
			result.Duplicates += duplicates
			result.Skipped += skipped
		}
	}
	if *jsonOutput {
		return json.NewEncoder(out).Encode(result)
	}
	_, err = fmt.Fprintf(out, "Imported %d usage samples from %d files; %d duplicates, %d skipped.\n", result.Samples, result.Files, result.Duplicates, result.Skipped)
	if err != nil {
		return err
	}
	if result.Candidates > result.Files {
		_, err = fmt.Fprintf(out, "Selected the newest %d of %d recent files. Use an explicit file or narrower directory for older evidence.\n", result.Files, result.Candidates)
	}
	if len(files) == 0 {
		_, err = fmt.Fprintln(out, "No recent session files found. Use qlog import <file> for an older session.")
	}
	return err
}

type candidate struct {
	path     string
	modified time.Time
}

func discover(ctx context.Context, root string, since time.Time, limit int) ([]string, int, error) {
	return discoverRoots(ctx, []string{root}, since, limit)
}

func discoverRoots(ctx context.Context, roots []string, since time.Time, limit int) ([]string, int, error) {
	selected := make([]candidate, 0, limit+1)
	count := 0
	for _, root := range roots {
		info, err := os.Stat(root)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, 0, fmt.Errorf("inspect source: %w", err)
		}
		if !info.IsDir() {
			if !info.Mode().IsRegular() {
				return nil, 0, errors.New("source must be a regular file or directory")
			}
			count++
			selected = append(selected, candidate{root, info.ModTime()})
			continue
		}
		root, err = filepath.EvalSymlinks(root)
		if err != nil {
			return nil, 0, fmt.Errorf("resolve source directory: %w", err)
		}
		err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if walkErr != nil {
				return fmt.Errorf("read source directory: %w", walkErr)
			}
			if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || !strings.HasSuffix(strings.ToLower(entry.Name()), ".jsonl") {
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() || info.ModTime().Before(since) {
				return nil
			}
			count++
			selected = append(selected, candidate{path, info.ModTime()})
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
	}
	sort.Slice(selected, func(i, j int) bool {
		if selected[i].modified.Equal(selected[j].modified) {
			return selected[i].path < selected[j].path
		}
		return selected[i].modified.After(selected[j].modified)
	})
	if len(selected) > limit {
		selected = selected[:limit]
	}
	paths := make([]string, len(selected))
	for i, file := range selected {
		paths[i] = file.path
	}
	return paths, count, nil
}

func defaultSessionRoots() ([]string, error) {
	codexHome := os.Getenv("CODEX_HOME")
	piHome := os.Getenv("PI_HOME")
	if codexHome == "" || piHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		if codexHome == "" {
			codexHome = filepath.Join(home, ".codex")
		}
		if piHome == "" {
			piHome = filepath.Join(home, ".pi", "agent")
		}
	}
	return []string{filepath.Join(codexHome, "sessions"), filepath.Join(piHome, "sessions")}, nil
}

func detectSessionFormat(path string) (sessionFormat, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	line, err := bufio.NewReaderSize(file, 64*1024).ReadBytes('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	var header struct {
		Type    string `json:"type"`
		Version int    `json:"version"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(line), &header); err != nil {
		return "", errors.New("invalid session header")
	}
	switch {
	case header.Type == "session_meta":
		return formatCodex, nil
	case header.Type == "session" && header.Version == 3:
		return formatPi, nil
	default:
		return "", fmt.Errorf("unsupported session format %q", header.Type)
	}
}

func report(ctx context.Context, home, command string, args []string, out, errOut io.Writer) (resultErr error) {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(errOut)
	today := flags.Bool("today", false, "filter the current local calendar day")
	project := flags.String("project", "", "filter one project slug")
	var jsonOutput bool
	if command == "report" {
		flags.BoolVar(&jsonOutput, "json", false, "output JSON")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("report and export accept flags only")
	}
	summary := Summary{CostQuality: "unavailable", Rows: make([]Row, 0)}
	paths, err := config.Resolve(home)
	if err != nil {
		return err
	}
	if err := sqlite.CheckDatabaseLocation(paths.Database); err != nil {
		return err
	}
	if _, err := os.Stat(paths.Database); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	} else if err == nil {
		service, err := app.OpenSnapshotReadOnly(ctx, home)
		if err != nil {
			return err
		}
		defer func() { resultErr = errors.Join(resultErr, service.Close()) }()
		query := sqlite.UsageQuery{ProjectSlug: *project, GroupBy: []string{"project", "agent", "provider", "model", "capture_quality"}}
		if *today {
			now := time.Now()
			query.From = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			query.To = query.From.AddDate(0, 0, 1)
		}
		usage, err := service.Store.Usage(ctx, query)
		if err != nil {
			return err
		}
		summary.TotalTokens = usage.TotalTokens
		for _, measure := range usage.Measurements {
			summary.UsageSamples += measure.ModelCallCount
		}
		for _, row := range usage.Rows {
			summary.Rows = append(summary.Rows, Row{Project: row.ProjectSlug, Agent: row.AgentName, Provider: row.Provider, Model: row.Model, Tokens: row.TotalTokens, Quality: row.CaptureQuality})
		}
	}
	if command == "export" {
		writer := csv.NewWriter(out)
		if err := writer.Write([]string{"project", "agent", "provider", "model", "tokens", "quality", "cost_quality"}); err != nil {
			return err
		}
		for _, row := range summary.Rows {
			if err := writer.Write([]string{csvsafe.Text(row.Project), csvsafe.Text(row.Agent), csvsafe.Text(row.Provider), csvsafe.Text(row.Model), strconv.FormatInt(row.Tokens, 10), csvsafe.Text(row.Quality), summary.CostQuality}); err != nil {
				return err
			}
		}
		writer.Flush()
		return writer.Error()
	}
	if jsonOutput {
		return json.NewEncoder(out).Encode(summary)
	}
	if summary.UsageSamples == 0 {
		_, err := fmt.Fprintln(out, "No imported usage. Run qlog import, then qlog report.")
		return err
	}
	if _, err := fmt.Fprintf(out, "Usage samples: %d | Tokens: %d | Cost: unavailable\n", summary.UsageSamples, summary.TotalTokens); err != nil {
		return err
	}
	writer := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(writer, "PROJECT\tAGENT\tPROVIDER\tMODEL\tTOKENS\tQUALITY"); err != nil {
		return err
	}
	for _, row := range summary.Rows {
		if _, err := fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%d\t%s\n", row.Project, row.Agent, row.Provider, row.Model, row.Tokens, row.Quality); err != nil {
			return err
		}
	}
	return writer.Flush()
}
