package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"tiny-habit-club/api/infrastructure/config"
)

type s3Storage struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
}

// NewS3Storage builds the client from config. An empty endpoint means AWS S3.
func NewS3Storage(cfg *config.Config) (Storage, error) {
	sc := cfg.Storage
	if sc.Bucket == "" {
		return nil, fmt.Errorf("STORAGE_BUCKET is required")
	}
	opts := s3.Options{
		Region:       sc.Region,
		UsePathStyle: sc.UsePathStyle,
	}
	if sc.AccessKey != "" {
		opts.Credentials = credentials.NewStaticCredentialsProvider(sc.AccessKey, sc.SecretKey, "")
	}
	if sc.Endpoint != "" {
		opts.BaseEndpoint = aws.String(sc.Endpoint)
	}
	client := s3.New(opts)
	return &s3Storage{client: client, presign: s3.NewPresignClient(client), bucket: sc.Bucket}, nil
}

func (s *s3Storage) Put(ctx context.Context, key string, data []byte, contentType string) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(data),
		ContentLength: aws.Int64(int64(len(data))),
		ContentType:   aws.String(contentType),
	})
	if err != nil {
		return fmt.Errorf("storage put %s: %w", key, err)
	}
	return nil
}

func (s *s3Storage) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)})
	if err != nil {
		return fmt.Errorf("storage delete %s: %w", key, err)
	}
	return nil
}

// maxDeleteKeys is the S3 limit of keys per DeleteObjects call.
const maxDeleteKeys = 1000

func (s *s3Storage) DeleteMany(ctx context.Context, keys []string) ([]DeleteFailure, error) {
	var failed []DeleteFailure
	var errs []error
	for start := 0; start < len(keys); start += maxDeleteKeys {
		batch := keys[start:min(start+maxDeleteKeys, len(keys))]
		objects := make([]types.ObjectIdentifier, len(batch))
		for i, k := range batch {
			objects[i] = types.ObjectIdentifier{Key: aws.String(k)}
		}
		out, err := s.client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
			Bucket: aws.String(s.bucket),
			Delete: &types.Delete{Objects: objects, Quiet: aws.Bool(true)},
		})
		if err != nil {
			err = fmt.Errorf("storage delete %d keys: %w", len(batch), err)
			for _, k := range batch {
				failed = append(failed, DeleteFailure{Key: k, Reason: err.Error()})
			}
			errs = append(errs, err)
			continue
		}
		for _, e := range out.Errors {
			failed = append(failed, DeleteFailure{Key: aws.ToString(e.Key), Reason: aws.ToString(e.Code) + ": " + aws.ToString(e.Message)})
		}
	}
	return failed, errors.Join(errs...)
}

func (s *s3Storage) List(ctx context.Context, prefix string) ([]Object, error) {
	var out []Object
	pages := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{Bucket: aws.String(s.bucket), Prefix: aws.String(prefix)})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("storage list %s: %w", prefix, err)
		}
		for _, o := range page.Contents {
			out = append(out, Object{Key: aws.ToString(o.Key), LastModified: aws.ToTime(o.LastModified)})
		}
	}
	return out, nil
}

func (s *s3Storage) PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error) {
	req, err := s.presign.PresignGetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(key)},
		s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("storage presign %s: %w", key, err)
	}
	return req.URL, nil
}
