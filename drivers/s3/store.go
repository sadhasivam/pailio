package s3

import (
	"context"
	"errors"
	"io"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

type store struct {
	client *s3.Client
	bucket string
}

// PutObject writes an object to S3.
func (s *store) PutObject(ctx context.Context, path string, r io.Reader, metadata map[string]string) error {
	_, err := s.client.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket:   &s.bucket,
		Key:      &path,
		Body:     r,
		Metadata: metadata,
	})
	return err
}

// GetObject reads an object from S3.
func (s *store) GetObject(ctx context.Context, path string) (io.ReadCloser, error) {
	out, err := s.client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: &s.bucket,
		Key:    &path,
	})
	if err != nil {
		return nil, err
	}
	return out.Body, nil
}

// Exists checks if an object exists.
func (s *store) Exists(ctx context.Context, path string) (bool, error) {
	_, err := s.client.HeadObject(context.Background(), &s3.HeadObjectInput{
		Bucket: &s.bucket,
		Key:    &path,
	})
	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) && apiErr.ErrorCode() == "NotFound" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// List lists objects by prefix.
func (s *store) List(ctx context.Context, prefix string) ([]string, error) {
	var keys []string

	p := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
		Bucket: &s.bucket,
		Prefix: &prefix,
	})

	for p.HasMorePages() {
		page, err := p.NextPage(context.Background())
		if err != nil {
			return nil, err
		}

		for _, obj := range page.Contents {
			keys = append(keys, *obj.Key)
		}
	}

	return keys, nil
}

// Delete deletes an object.
func (s *store) Delete(ctx context.Context, path string) error {
	_, err := s.client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
		Bucket: &s.bucket,
		Key:    &path,
	})
	return err
}
