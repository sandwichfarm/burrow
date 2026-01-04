package scrape

import (
	"path/filepath"
	"regexp"
	"testing"
	"time"
)

func TestNewJob_IDFormat(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	j, err := NewJob("https://docs.example.test", now)
	if err != nil {
		t.Fatalf("NewJob: %v", err)
	}
	if j.Status != StatusPending {
		t.Fatalf("expected pending, got %q", j.Status)
	}
	re := regexp.MustCompile(`^\d{8}T\d{6}Z-[0-9a-f]{16}$`)
	if !re.MatchString(j.ID) {
		t.Fatalf("unexpected id format: %q", j.ID)
	}
}

func TestQueue_SaveLoad(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "queue.json")
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	q := Queue{
		Version: QueueVersion,
		Jobs: []Job{
			{
				ID:        "id",
				URL:       "https://docs.example.test",
				Status:    StatusPending,
				CreatedAt: now,
			},
		},
	}
	if err := Save(path, q); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.Version != QueueVersion || len(got.Jobs) != 1 {
		t.Fatalf("unexpected queue: %#v", got)
	}
}
