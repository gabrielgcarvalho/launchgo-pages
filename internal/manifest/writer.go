package manifest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Writer stores manifests at a deployment-scoped location.
type Writer interface {
	Write(ctx context.Context, deployID string, m *Manifest) error
}

// S3Writer stores manifests at "deployments/<id>/manifest.json".
type S3Writer struct {
	client *s3.Client
	bucket string
}

func NewS3Writer(client *s3.Client, bucket string) *S3Writer {
	return &S3Writer{client: client, bucket: bucket}
}

func (w *S3Writer) Write(ctx context.Context, deployID string, m *Manifest) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}
	key := path.Join("deployments", deployID, "manifest.json")
	_, err = w.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(w.bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(data),
		ContentLength: aws.Int64(int64(len(data))),
		ContentType:   aws.String("application/json"),
	})
	if err != nil {
		return fmt.Errorf("s3 put manifest %s: %w", deployID, err)
	}
	return nil
}

var _ Writer = (*S3Writer)(nil)
