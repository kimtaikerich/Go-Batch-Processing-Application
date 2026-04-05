package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type FileUploader interface {
	UploadFile(ctx context.Context, key string, body io.Reader) error
}

type ContaboUploader struct {
	client *s3.Client
	bucket string
}

func NewContaboUploader(ctx context.Context, endpoint, region, key, secret, bucket string) (*ContaboUploader, error) {
	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, rgn string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			URL:               endpoint, // e.g. "https://eu2.contabostorage.com"
			HostnameImmutable: true,
			SigningRegion:     region,
		}, nil
	})

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
		config.WithEndpointResolverWithOptions(customResolver),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(key, secret, "")),
	)
	if err != nil {
		return nil, err
	}

	return &ContaboUploader{
		client: s3.NewFromConfig(cfg),
		bucket: bucket,
	}, nil
}

func (u *ContaboUploader) UploadFile(ctx context.Context, objKey string, body io.Reader) error {
	buf := new(bytes.Buffer)
	buf.ReadFrom(body)
	bBody := bytes.NewReader(buf.Bytes())

	_, err := u.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(u.bucket),
		Key:    aws.String(objKey),
		Body:   bBody,
	})
	if err != nil {
		return fmt.Errorf("failed to upload to bucket: %w", err)
	}

	return nil
}

// MemoryUploader for local testing without real credentials
type MemoryUploader struct{}

func (m *MemoryUploader) UploadFile(ctx context.Context, key string, body io.Reader) error {
	return nil // no-op success
}
