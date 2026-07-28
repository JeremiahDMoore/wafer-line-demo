package audit

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/JeremiahDMoore/fab2-go-project/internal/domain"
)

func TestAppendAndList(t *testing.T) {
	t.Parallel()

	log, err := New(filepath.Join(t.TempDir(), "audit.jsonl"))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	for i := 0; i < 3; i++ {
		err := log.Append(domain.AuditEntry{
			ID:       string(rune('a' + i)),
			At:       time.Now().UTC(),
			Actor:    "test",
			Action:   "tool.start",
			Resource: "LITHO-01",
		})
		if err != nil {
			t.Fatalf("Append() error = %v", err)
		}
	}

	entries, err := log.List(2)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("List() returned %d entries, want 2", len(entries))
	}
	if entries[0].ID != "b" || entries[1].ID != "c" {
		t.Fatalf("List() returned unexpected order: %#v", entries)
	}
}
