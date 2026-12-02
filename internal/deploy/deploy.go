// Package deploy orchestrates a single deployment: walk a local directory,
// upload only the blobs the store does not already have, and write the
// manifest. Uploads are sequential in Phase 1 — bounded concurrency arrives
// with the worker in Phase 4.
package deploy

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/google/uuid"

	"github.com/gabrielgcarvalho/launchgo-pages/internal/blobs"
	"github.com/gabrielgcarvalho/launchgo-pages/internal/manifest"
)

type Config struct {
	Dir       string
	Blobs     blobs.Store
	Manifests manifest.Writer
	Logger    *slog.Logger
}

// Run deploys the contents of cfg.Dir and returns the generated deployment ID.
func Run(ctx context.Context, cfg Config) (string, error) {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	deployID := uuid.NewString()

	m, refs, err := manifest.Walk(cfg.Dir)
	if err != nil {
		return "", fmt.Errorf("walk: %w", err)
	}
	logger.Info("walked site", "dir", cfg.Dir, "files", len(refs), "deploy_id", deployID)

	var uploaded, skipped int
	for _, ref := range refs {
		has, err := cfg.Blobs.Has(ctx, ref.Hash)
		if err != nil {
			return "", fmt.Errorf("has %s: %w", ref.Path, err)
		}
		if has {
			skipped++
			continue
		}
		if err := putOne(ctx, cfg.Blobs, ref); err != nil {
			return "", err
		}
		uploaded++
	}
	logger.Info("uploaded blobs", "uploaded", uploaded, "skipped", skipped)

	if err := cfg.Manifests.Write(ctx, deployID, m); err != nil {
		return "", fmt.Errorf("write manifest: %w", err)
	}
	logger.Info("wrote manifest", "deploy_id", deployID)
	return deployID, nil
}

func putOne(ctx context.Context, store blobs.Store, ref manifest.FileRef) error {
	f, err := os.Open(ref.LocalPath)
	if err != nil {
		return fmt.Errorf("open %s: %w", ref.LocalPath, err)
	}
	defer f.Close()
	if err := store.Put(ctx, ref.Hash, f, ref.Size, ref.ContentType); err != nil {
		return fmt.Errorf("put %s: %w", ref.Path, err)
	}
	return nil
}
