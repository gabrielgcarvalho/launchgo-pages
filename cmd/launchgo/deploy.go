package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/gabrielgcarvalho/launchgo-pages/internal/blobs"
	"github.com/gabrielgcarvalho/launchgo-pages/internal/deploy"
	"github.com/gabrielgcarvalho/launchgo-pages/internal/manifest"
)

func runDeploy(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("deploy", flag.ContinueOnError)
	var (
		dir          = fs.String("dir", "", "local directory to deploy (required)")
		bucket       = fs.String("bucket", "launchgo-dev", "object storage bucket")
		endpoint     = fs.String("endpoint", "http://localhost:9000", "S3 endpoint URL (empty for AWS default)")
		region       = fs.String("region", "us-east-1", "S3 region")
		accessKey    = fs.String("access-key", "launchgo", "S3 access key (empty uses AWS credential chain)")
		secretKey    = fs.String("secret-key", "launchgo-dev-secret", "S3 secret key")
		usePathStyle = fs.Bool("path-style", true, "use path-style S3 addressing (required for VersityGW/MinIO)")
	)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dir == "" {
		fs.Usage()
		return fmt.Errorf("-dir is required")
	}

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

	id, err := deploy.Run(ctx, deploy.Config{
		Dir:       *dir,
		Blobs:     blobs.NewS3Store(client, *bucket),
		Manifests: manifest.NewS3Writer(client, *bucket),
	})
	if err != nil {
		return err
	}
	fmt.Printf("deployed: %s\n", id)
	return nil
}
