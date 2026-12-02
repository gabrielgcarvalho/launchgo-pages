package blobs

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestMemStore_PutGetHas(t *testing.T) {
	ctx := context.Background()
	s := NewMemStore()

	const hash = "abc123"
	const body = "hello world"
	const ct = "text/plain; charset=utf-8"

	if err := s.Put(ctx, hash, strings.NewReader(body), int64(len(body)), ct); err != nil {
		t.Fatalf("Put: %v", err)
	}

	ok, err := s.Has(ctx, hash)
	if err != nil {
		t.Fatalf("Has: %v", err)
	}
	if !ok {
		t.Fatal("Has = false, want true")
	}

	rc, err := s.Get(ctx, hash)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	t.Cleanup(func() { _ = rc.Close() })

	got, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if string(got) != body {
		t.Errorf("body = %q, want %q", got, body)
	}
	if ct2 := s.ContentType(hash); ct2 != ct {
		t.Errorf("content type = %q, want %q", ct2, ct)
	}
}

func TestMemStore_HasMissing(t *testing.T) {
	ctx := context.Background()
	s := NewMemStore()
	ok, err := s.Has(ctx, "nope")
	if err != nil {
		t.Fatalf("Has: %v", err)
	}
	if ok {
		t.Error("Has = true, want false")
	}
}

func TestMemStore_GetMissing(t *testing.T) {
	ctx := context.Background()
	s := NewMemStore()
	_, err := s.Get(ctx, "nope")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemStore_PutSizeMismatch(t *testing.T) {
	ctx := context.Background()
	s := NewMemStore()
	err := s.Put(ctx, "h", bytes.NewReader([]byte("abc")), 5, "")
	if err == nil {
		t.Fatal("Put: want error, got nil")
	}
}

// Store is satisfied by *MemStore at compile time.
var _ Store = (*MemStore)(nil)
