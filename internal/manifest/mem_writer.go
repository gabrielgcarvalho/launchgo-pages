package manifest

import (
	"context"
	"sync"
)

// MemWriter is an in-memory Writer intended for tests.
type MemWriter struct {
	mu        sync.Mutex
	manifests map[string]*Manifest
}

func NewMemWriter() *MemWriter {
	return &MemWriter{manifests: make(map[string]*Manifest)}
}

func (w *MemWriter) Write(ctx context.Context, deployID string, m *Manifest) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.manifests[deployID] = m
	return nil
}

// Get returns the manifest previously written for deployID, or nil if absent.
func (w *MemWriter) Get(deployID string) *Manifest {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.manifests[deployID]
}

var _ Writer = (*MemWriter)(nil)
