package pisession

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/janpereira-dev/quantum_log/internal/app"
	storepkg "github.com/janpereira-dev/quantum_log/internal/storage/sqlite"
)

func importFixture(t *testing.T, source string) (Result, storepkg.UsageReport, []byte) {
	t.Helper()
	home := filepath.Join(t.TempDir(), "ledger")
	ctx := context.Background()
	service, err := app.Initialize(ctx, home)
	if err != nil {
		t.Fatal(err)
	}
	result, err := Import(ctx, service, strings.NewReader(source))
	if err != nil {
		_ = service.Close()
		t.Fatal(err)
	}
	report, err := service.Store.Usage(ctx, storepkg.UsageQuery{GroupBy: []string{"agent", "provider", "model"}})
	if err != nil {
		_ = service.Close()
		t.Fatal(err)
	}
	if err := service.Close(); err != nil {
		t.Fatal(err)
	}
	database, err := os.ReadFile(filepath.Join(home, "qlog.db"))
	if err != nil {
		t.Fatal(err)
	}
	return result, report, database
}

func piSessionHeader(id, at, cwd string, parent string) string {
	return `{"type":"session","version":3,"id":` + quote(id) + `,"timestamp":` + quote(at) + `,"cwd":` + quote(cwd) + `,"parentSession":` + quote(parent) + `}` + "\n"
}

func piMessage(id, at, provider, model string, input, output, reasoning, cacheRead, cacheWrite, total int64, content string) string {
	return `{"type":"message","id":` + quote(id) + `,"timestamp":` + quote(at) + `,"message":{"role":"assistant","provider":` + quote(provider) + `,"model":` + quote(model) + `,"content":` + quote(content) + `,"usage":{"input":` + number(input) + `,"output":` + number(output) + `,"reasoning":` + number(reasoning) + `,"cacheRead":` + number(cacheRead) + `,"cacheWrite":` + number(cacheWrite) + `,"totalTokens":` + number(total) + `}}}` + "\n"
}

func piUsage(id, kind, provider, model string, at string, input, output, reasoning, cacheRead, cacheWrite, total int64) string {
	return `{"type":"usage","id":` + quote(id) + `,"kind":` + quote(kind) + `,"provider":` + quote(provider) + `,"model":` + quote(model) + `,"timestamp":` + quote(at) + `,"usage":{"input":` + number(input) + `,"output":` + number(output) + `,"reasoning":` + number(reasoning) + `,"cacheRead":` + number(cacheRead) + `,"cacheWrite":` + number(cacheWrite) + `,"totalTokens":` + number(total) + `}}` + "\n"
}

func quote(value string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(value, `\`, `\\`), `"`, `\"`) + `"`
}
func number(value int64) string { return strconv.FormatInt(value, 10) }

func TestImportMapsPiUsageAndOmitsContent(t *testing.T) {
	at := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC).Format(time.RFC3339Nano)
	source := piSessionHeader("pi-session", at, t.TempDir(), "") +
		piMessage("response-1", at, "openai", "gpt-5", 100, 30, 10, 40, 5, 175, "PRIVATE_PROMPT_OR_RESPONSE") +
		piUsage("warm-1", "cache_warm", "openai", "gpt-5", at, 0, 0, 0, 3, 2, 5)
	result, report, database := importFixture(t, source)
	if result.Samples != 2 || result.Skipped != 0 || result.Duplicates != 0 {
		t.Logf("source=%s", source)
		t.Fatalf("result: %+v", result)
	}
	if report.TotalTokens != 180 || len(report.Rows) != 1 {
		t.Fatalf("report: %+v", report)
	}
	if strings.Contains(string(database), "PRIVATE_PROMPT_OR_RESPONSE") {
		t.Fatal("Pi content persisted")
	}
}

func TestImportReplayIsIdempotent(t *testing.T) {
	at := time.Now().UTC().Format(time.RFC3339Nano)
	source := piSessionHeader("pi-session", at, "", "") + piMessage("response-1", at, "openai", "gpt-5", 10, 4, 1, 2, 0, 16, "secret")
	home := filepath.Join(t.TempDir(), "ledger")
	ctx := context.Background()
	service, err := app.Initialize(ctx, home)
	if err != nil {
		t.Fatal(err)
	}
	first, err := Import(ctx, service, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	second, err := Import(ctx, service, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	report, err := service.Store.Usage(ctx, storepkg.UsageQuery{GroupBy: []string{"agent"}})
	_ = service.Close()
	if err != nil {
		t.Fatal(err)
	}
	if first.Samples != 1 || second.Samples != 0 || second.Duplicates != 1 || report.TotalTokens != 16 {
		t.Fatalf("first=%+v second=%+v report=%+v", first, second, report)
	}
}

func TestImportSkipsInvalidUsageAndInheritedForkHistory(t *testing.T) {
	created := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	before := created.Add(-time.Minute).Format(time.RFC3339Nano)
	after := created.Add(time.Minute).Format(time.RFC3339Nano)
	source := piSessionHeader("child", created.Format(time.RFC3339Nano), "", "parent") +
		piMessage("parent-response", before, "openai", "gpt-5", 10, 4, 1, 0, 0, 14, "inherited") +
		piMessage("child-response", after, "openai", "gpt-5", 10, 4, 1, 0, 0, 14, "child") +
		piMessage("bad-response", after, "openai", "gpt-5", -1, 4, 1, 0, 0, 4, "bad")
	result, report, _ := importFixture(t, source)
	if result.Samples != 1 || result.Skipped != 2 || report.TotalTokens != 14 {
		t.Fatalf("result=%+v report=%+v", result, report)
	}
}

func TestImportStopsOnIncompleteTrailingLine(t *testing.T) {
	at := time.Now().UTC().Format(time.RFC3339Nano)
	source := piSessionHeader("pi-session", at, "", "") + piMessage("response-1", at, "openai", "gpt-5", 1, 2, 0, 0, 0, 3, "ok") + `{"type":"message"`
	result, report, _ := importFixture(t, source)
	if result.Samples != 1 || report.TotalTokens != 3 || result.Skipped != 1 {
		t.Fatalf("result=%+v report=%+v", result, report)
	}
}

func TestImportRejectsOversizedLine(t *testing.T) {
	at := time.Now().UTC().Format(time.RFC3339Nano)
	const maxPiLineBytes = 8 * 1024 * 1024
	source := piSessionHeader("pi-session", at, "", "") + `{"type":"message","id":"large","message":{"role":"tool","content":"` + strings.Repeat("x", maxPiLineBytes) + `"}}\n`
	service, err := app.Initialize(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	result, err := Import(context.Background(), service, strings.NewReader(source))
	_ = service.Close()
	if err != nil || result.Samples != 0 || result.Skipped != 1 {
		t.Fatalf("oversized line must be drained and skipped: result=%+v error=%v", result, err)
	}
}
