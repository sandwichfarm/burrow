package scrape

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const QueueVersion = 1

type Queue struct {
	Version int   `json:"version"`
	Jobs    []Job `json:"jobs,omitempty"`
}

type Status string

const (
	StatusPending Status = "pending"
	StatusRunning Status = "running"
	StatusDone    Status = "done"
	StatusFailed  Status = "failed"
)

type Job struct {
	ID   string `json:"id"`
	URL  string `json:"url"`
	Kind string `json:"kind,omitempty"`

	Status     Status    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	StartedAt  time.Time `json:"started_at,omitempty"`
	FinishedAt time.Time `json:"finished_at,omitempty"`

	Attempts     int    `json:"attempts,omitempty"`
	LastError    string `json:"last_error,omitempty"`
	SnapshotPath string `json:"snapshot_path,omitempty"`
}

func Load(path string) (Queue, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Queue{Version: QueueVersion}, nil
		}
		return Queue{}, err
	}
	var q Queue
	if err := json.Unmarshal(b, &q); err != nil {
		return Queue{}, err
	}
	if q.Version == 0 {
		q.Version = QueueVersion
	}
	return q, nil
}

func Save(path string, q Queue) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(q, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(path)
		return os.Rename(tmp, path)
	}
	return nil
}

func NewJob(url string, now time.Time) (Job, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return Job{}, errors.New("url is empty")
	}
	id, err := newID(now)
	if err != nil {
		return Job{}, err
	}
	return Job{
		ID:        id,
		URL:       url,
		Status:    StatusPending,
		CreatedAt: now,
	}, nil
}

func newID(now time.Time) (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return now.UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b[:]), nil
}

