// Package blobs defines the content-addressed object store used by LaunchGo.
// Every file served by the platform lives at blobs/<sha256-hex> inside the
// backing bucket, keyed solely by the SHA-256 of its bytes.
package blobs

import (
	"context"
	"errors"
	"io"
)

// ErrNotFound is returned by Get when the hash is not present in the store.
var ErrNotFound = errors.New("blobs: not found")

// Store is the minimum surface a backend must expose.
// Implementations must be safe for concurrent use.
type Store interface {
	Put(ctx context.Context, hash string, r io.Reader, size int64, contentType string) error
	Has(ctx context.Context, hash string) (bool, error)
	Get(ctx context.Context, hash string) (io.ReadCloser, error)
}
