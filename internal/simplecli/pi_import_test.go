package simplecli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func piFixture() string {
	return `{"type":"session","version":3,"id":"pi-session","timestamp":"2026-12-14T10:00:00Z","cwd":""}` + "\n" +
		`{"type":"message","id":"pi-response","timestamp":"2026-12-14T10:01:00Z","message":{"role":"assistant","provider":"openai","model":"gpt-5","content":"private","usage":{"input":1,"output":2,"reasoning":0,"cacheRead":0,"cacheWrite":0,"totalTokens":3}}}` + "\n"
}

func TestDefaultImportReadsCodexAndPiRoots(t *testing.T) {
	root := t.TempDir()
	codex := filepath.Join(root, "codex")
	pi := filepath.Join(root, "pi")
	if err := os.MkdirAll(filepath.Join(codex, "sessions"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(pi, "sessions"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(codex, "sessions", "codex.jsonl"), []byte(nativeSession(time.Now())), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pi, "sessions", "pi.jsonl"), []byte(piFixture()), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_HOME", codex)
	t.Setenv("PI_HOME", pi)
	var output Summary
	if err := json.Unmarshal([]byte(execute(t, "--home", filepath.Join(root, "ledger"), "import", "--json")), &ImportResult{}); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(execute(t, "--home", filepath.Join(root, "ledger"), "report", "--json")), &output); err != nil {
		t.Fatal(err)
	}
	if output.TotalTokens != 133 || len(output.Rows) != 2 {
		t.Fatalf("mixed roots report: %+v", output)
	}
	var piFound, codexFound bool
	for _, row := range output.Rows {
		piFound = piFound || row.Agent == "pi"
		codexFound = codexFound || row.Agent == "codex"
	}
	if !piFound || !codexFound {
		t.Fatalf("agents missing: %+v", output.Rows)
	}
}

func TestDiscoveryUsesOneLimitAcrossRoots(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	now := time.Now()
	for index, root := range []string{first, second} {
		for offset := 0; offset < 3; offset++ {
			path := filepath.Join(root, strings.Join([]string{"session", string(rune('a' + index)), string(rune('0' + offset))}, "-")+".jsonl")
			if err := os.WriteFile(path, []byte("{}\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			at := now.Add(-time.Duration(index*3+offset) * time.Minute)
			if err := os.Chtimes(path, at, at); err != nil {
				t.Fatal(err)
			}
		}
	}
	files, candidates, err := discoverRoots(context.Background(), []string{first, second}, now.Add(-time.Hour), 4)
	if err != nil || candidates != 6 || len(files) != 4 {
		t.Fatalf("shared discovery limit: files=%v candidates=%d err=%v", files, candidates, err)
	}
	if filepath.Base(files[0]) != "session-a-0.jsonl" || filepath.Base(files[3]) != "session-b-0.jsonl" {
		t.Fatalf("newest-first merged ordering: %v", files)
	}
}

func TestDetectSessionFormatFromFirstLine(t *testing.T) {
	root := t.TempDir()
	codex := filepath.Join(root, "codex.jsonl")
	pi := filepath.Join(root, "pi.jsonl")
	if err := os.WriteFile(codex, []byte(`{"type":"session_meta","payload":{"id":"codex"}}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pi, []byte(piFixture()), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := detectSessionFormat(codex); err != nil || got != formatCodex {
		t.Fatalf("Codex format: %q %v", got, err)
	}
	if got, err := detectSessionFormat(pi); err != nil || got != formatPi {
		t.Fatalf("Pi format: %q %v", got, err)
	}
}
