package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gabrielgcarvalho/launchgo-pages/internal/blobs"
	"github.com/gabrielgcarvalho/launchgo-pages/internal/manifest"
	"github.com/gabrielgcarvalho/launchgo-pages/internal/serve"
)

func runServe(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	var (
		addr         = fs.String("addr", ":8080", "listen address")
		routesFile   = fs.String("routes", "routes.json", "path to host→deployID JSON file")
		bucket       = fs.String("bucket", "launchgo-dev", "object storage bucket")
		endpoint     = fs.String("endpoint", "http://localhost:9000", "S3 endpoint URL")
		region       = fs.String("region", "us-east-1", "S3 region")
		accessKey    = fs.String("access-key", "launchgo", "S3 access key (empty uses AWS credential chain)")
		secretKey    = fs.String("secret-key", "launchgo-dev-secret", "S3 secret key")
		usePathStyle = fs.Bool("path-style", true, "use path-style S3 addressing")
	)
	if err := fs.Parse(args); err != nil {
		return err
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	routes, err := serve.LoadRoutesFile(*routesFile)
	if err != nil {
		return err
	}
	logger.Info("loaded routes", "file", *routesFile, "hosts", len(routes))

	client, err := blobs.NewS3Client(ctx, blobs.S3Config{
		Endpoint:     *endpoint,
		Region:       *region,
		AccessKey:    *accessKey,
		SecretKey:    *secretKey,
		UsePathStyle: *usePathStyle,
	})
	if err != nil {
		return fmt.Errorf("s3 client: %w", err)
	}

	handler := serve.New(serve.Handler{
		Blobs:     blobs.NewS3Store(client, *bucket),
		Manifests: manifest.NewS3Store(client, *bucket),
		Routes:    routes,
		Logger:    logger,
	})

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		BaseContext:       func(_ net.Listener) context.Context { return ctx },
	}

	errc := make(chan error, 1)
	go func() {
		logger.Info("serving", "addr", *addr)
		errc <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errc:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
