package manifest

import (
	"context"
	"sync"
)

// MemStore is an in-memory Store intended for tests.
type MemStore struct {
	mu        sync.Mutex
	manifests map[string]*Manifest
}

func NewMemStore() *MemStore {
	return &MemStore{manifests: make(map[string]*Manifest)}
}

func (s *MemStore) Write(ctx context.Context, deployID string, m *Manifest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.manifests[deployID] = m
	return nil
}

func (s *MemStore) Read(ctx context.Context, deployID string) (*Manifest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.manifests[deployID]
	if !ok {
		return nil, ErrNotFound
	}
	return m, nil
}

var _ Store = (*MemStore)(nil)
