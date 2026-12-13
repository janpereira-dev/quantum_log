// Package pisession imports privacy-safe usage metadata from Pi v3 session logs.
package pisession

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/janpereira-dev/quantum_log/internal/app"
	storepkg "github.com/janpereira-dev/quantum_log/internal/storage/sqlite"
)

const Source = "pi-session-jsonl"
const maxLineBytes = 8 * 1024 * 1024

type Result struct {
	Samples    int `json:"samples"`
	Duplicates int `json:"duplicates"`
	Skipped    int `json:"skipped"`
}

type Importer struct {
	service  *app.Service
	projects map[string]app.ResolvedProject
}

func New(service *app.Service) *Importer {
	return &Importer{service: service, projects: make(map[string]app.ResolvedProject)}
}

func Import(ctx context.Context, service *app.Service, reader io.Reader) (Result, error) {
	return New(service).Import(ctx, reader)
}

type sessionHeader struct {
	Type          string          `json:"type"`
	Version       int             `json:"version"`
	ID            string          `json:"id"`
	Timestamp     string          `json:"timestamp"`
	CWD           string          `json:"cwd"`
	ParentSession json.RawMessage `json:"parentSession"`
}

type usage struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	Reasoning  int64 `json:"reasoning"`
	CacheRead  int64 `json:"cacheRead"`
	CacheWrite int64 `json:"cacheWrite"`
	Total      int64 `json:"totalTokens"`
}

type message struct {
	Role     string          `json:"role"`
	Provider string          `json:"provider"`
	Model    string          `json:"model"`
	Usage    json.RawMessage `json:"usage"`
}

type event struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	Timestamp string          `json:"timestamp"`
	Kind      string          `json:"kind"`
	Provider  string          `json:"provider"`
	Model     string          `json:"model"`
	Message   message         `json:"message"`
	Usage     json.RawMessage `json:"usage"`
}

type normalizedUsage struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	Reasoning  int64 `json:"reasoning"`
	CacheRead  int64 `json:"cache_read"`
	CacheWrite int64 `json:"cache_write"`
	Total      int64 `json:"total"`
}

func (i *Importer) Import(ctx context.Context, reader io.Reader) (Result, error) {
	var result Result
	if i == nil || i.service == nil || i.service.Store == nil || reader == nil {
		return result, errors.New("pi import requires an open ledger and reader")
	}
	buffer := bufio.NewReaderSize(reader, 64*1024)
	var header sessionHeader
	var headerSeen bool
	var childCreated time.Time
	var forkBoundaryUnknown bool

	for lineNumber := 1; ; lineNumber++ {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		line, complete, oversized, err := readLine(buffer)
		if err != nil {
			return result, fmt.Errorf("pi session line %d: %w", lineNumber, err)
		}
		if oversized {
			result.Skipped++
			if !complete {
				return result, nil
			}
			continue
		}
		if len(bytes.TrimSpace(line)) == 0 {
			if !complete {
				return result, nil
			}
			continue
		}
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(line, &raw); err != nil {
			if !complete {
				result.Skipped++
				return result, nil
			}
			return result, fmt.Errorf("pi session line %d: invalid JSON: %w", lineNumber, err)
		}
		var kind string
		if err := json.Unmarshal(raw["type"], &kind); err != nil {
			return result, fmt.Errorf("pi session line %d: missing event type", lineNumber)
		}
		if !headerSeen {
			if kind != "session" || json.Unmarshal(line, &header) != nil || header.Version != 3 || safeID(header.ID) == "" {
				return result, fmt.Errorf("pi session line %d: invalid v3 session header", lineNumber)
			}
			headerSeen = true
			childCreated, _ = time.Parse(time.RFC3339Nano, header.Timestamp)
			forkBoundaryUnknown = parentSession(header.ParentSession) != "" && childCreated.IsZero()
			if !complete {
				return result, nil
			}
			continue
		}
		if kind != "message" && kind != "usage" {
			if !complete {
				return result, nil
			}
			continue
		}
		var current event
		if err := json.Unmarshal(line, &current); err != nil {
			if !complete {
				result.Skipped++
				return result, nil
			}
			return result, fmt.Errorf("pi session line %d: invalid event: %w", lineNumber, err)
		}
		at, err := time.Parse(time.RFC3339Nano, current.Timestamp)
		if err != nil {
			result.Skipped++
			if !complete {
				return result, nil
			}
			continue
		}
		if parentSession(header.ParentSession) != "" && (forkBoundaryUnknown || (!childCreated.IsZero() && !at.After(childCreated))) {
			result.Skipped++
			if !complete {
				return result, nil
			}
			continue
		}
		if current.ID == "" {
			result.Skipped++
			if !complete {
				return result, nil
			}
			continue
		}
		provider, model := current.Provider, current.Model
		candidate, usageErr := decodeUsage(current.Usage)
		if kind == "message" {
			if current.Message.Role != "assistant" {
				if !complete {
					return result, nil
				}
				continue
			}
			provider, model = current.Message.Provider, current.Message.Model
			candidate, usageErr = decodeUsage(current.Message.Usage)
		}
		if usageErr != nil || candidate == nil || !validUsage(*candidate) {
			result.Skipped++
			if !complete {
				return result, nil
			}
			continue
		}
		if err := i.persist(ctx, header, current.ID, provider, model, *candidate, at, &result); err != nil {
			return result, fmt.Errorf("pi session line %d: %w", lineNumber, err)
		}
		if !complete {
			return result, nil
		}
	}
}

func (i *Importer) persist(ctx context.Context, header sessionHeader, entryID, provider, model string, value usage, at time.Time, result *Result) error {
	provider = safeID(provider)
	if provider == "" {
		provider = "unavailable"
	}
	model = safeID(model)
	if model == "" {
		model = "unavailable"
	}
	identity := entryIdentity(header.ID, entryID)
	checkpointAt, checkpointPayload, duplicate, err := i.service.Store.ModelCallImportCheckpoint(ctx, Source, header.ID, identity)
	if err != nil {
		return err
	}
	if duplicate {
		result.Duplicates++
		return nil
	}
	if !checkpointAt.IsZero() && at.Before(checkpointAt) {
		return errors.New("overlapping or conflicting Pi session evidence; earlier evidence was retained")
	}
	_ = checkpointPayload
	project := app.ResolvedProject{}
	if strings.TrimSpace(header.CWD) != "" {
		resolved, ok := i.projects[header.CWD]
		if ok {
			project = resolved
		} else {
			project, err = i.service.ResolveSourceProject(ctx, header.CWD)
			if err != nil {
				return fmt.Errorf("resolve source project: %w", err)
			}
			i.projects[header.CWD] = project
		}
	}
	payload, _ := json.Marshal(struct {
		Agent    string          `json:"agent_name"`
		Provider string          `json:"provider"`
		Model    string          `json:"model"`
		Usage    normalizedUsage `json:"usage"`
	}{"pi", provider, model, normalizedUsage(value)})
	if err := i.service.Store.EnsureSession(ctx, header.ID, "pi", at); err != nil {
		return err
	}
	raw, err := i.service.Store.AppendRawEvent(ctx, storepkg.RawEventInput{IngestionIdentity: identity, Source: Source, SourceVersion: fmt.Sprintf("v%d", header.Version), SessionID: header.ID, EventType: "model.call", OccurredAt: at, Payload: payload, ProjectID: project.ProjectID, ProjectLocationID: project.LocationID, ResolutionMethod: string(project.Resolution.Method), ResolutionConfidence: string(project.Resolution.Confidence)})
	if err != nil {
		return err
	}
	if !raw.Accepted {
		linked, err := i.service.Store.HasModelCallForRawEvent(ctx, raw.ID)
		if err != nil {
			return err
		}
		if linked {
			result.Duplicates++
			return nil
		}
	}
	input := storepkg.ModelCallInput{RawEventID: raw.ID, SessionID: header.ID, Provider: provider, ModelID: model, AgentName: "pi", CaptureQuality: "agent_reported", OccurredAt: at, ProjectID: project.ProjectID, ProjectLocationID: project.LocationID, InputTokens: value.Input, OutputTokens: value.Output - value.Reasoning, ReasoningTokens: value.Reasoning, CachedInputTokens: value.CacheRead, CacheWriteTokens: value.CacheWrite}
	metrics := []struct {
		name, rawKey string
		value        int64
	}{
		{"input_tokens", "usage.input", value.Input},
		{"output_tokens", "usage.output", value.Output - value.Reasoning},
		{"reasoning_tokens", "usage.reasoning", value.Reasoning},
		{"cached_input_tokens", "usage.cacheRead", value.CacheRead},
		{"cache_write_tokens", "usage.cacheWrite", value.CacheWrite},
		{"total_tokens", "usage.totalTokens", value.Total},
	}
	for _, metric := range metrics {
		valueCopy := metric.value
		input.Metrics = append(input.Metrics, storepkg.MetricInput{Name: metric.name, Value: &valueCopy, Source: Source, RawKey: metric.rawKey, Confidence: "reported"})
	}
	if _, err := i.service.Store.RecordModelCall(ctx, input); err != nil {
		return err
	}
	result.Samples++
	return nil
}

func decodeUsage(raw json.RawMessage) (*usage, error) {
	if len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, nil
	}
	var value usage
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	return &value, nil
}

func validUsage(value usage) bool {
	for _, number := range []int64{value.Input, value.Output, value.Reasoning, value.CacheRead, value.CacheWrite, value.Total} {
		if number < 0 {
			return false
		}
	}
	return value.Reasoning <= value.Output && value.Total == value.Input+value.Output+value.CacheRead+value.CacheWrite && value.Total > 0
}

func parentSession(raw json.RawMessage) string {
	var value string
	if json.Unmarshal(raw, &value) == nil {
		return value
	}
	return ""
}

func entryIdentity(sessionID, entryID string) string {
	digest := sha256.Sum256([]byte(sessionID + "\x00" + entryID))
	return hex.EncodeToString(digest[:])
}

func readLine(reader *bufio.Reader) ([]byte, bool, bool, error) {
	var line []byte
	oversized := false
	for {
		fragment, err := reader.ReadSlice('\n')
		if !oversized && len(line)+len(fragment) > maxLineBytes {
			oversized = true
			line = nil
		}
		if !oversized {
			line = append(line, fragment...)
		}
		switch err {
		case nil:
			return line, true, oversized, nil
		case bufio.ErrBufferFull:
			continue
		case io.EOF:
			return line, false, oversized, nil
		default:
			return nil, false, oversized, errors.New("cannot read source log")
		}
	}
}

func safeID(value string) string {
	if len(value) > 256 {
		return ""
	}
	for _, char := range value {
		if char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || strings.ContainsRune("._:/-", char) {
			continue
		}
		return ""
	}
	return value
}
