package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestAllocationLookupUsesSubjectIndex(t *testing.T) {
	store, err := Open(context.Background(), filepath.Join(t.TempDir(), "qlog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	rows, err := store.db.Query(`EXPLAIN QUERY PLAN SELECT project_id FROM usage_allocations WHERE subject_type = 'model_call' AND subject_id = 'missing'`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var detail string
	found := false
	for rows.Next() {
		var id, parent, notused int
		if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
			t.Fatal(err)
		}
		found = found || strings.Contains(detail, "idx_usage_allocations_subject")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatalf("allocation lookup did not use subject index; last plan=%q", detail)
	}
}
