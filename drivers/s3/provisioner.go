package s3

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

// EnsureContainer ensures the S3 bucket exists.
// This method is idempotent.
func (s *store) EnsureContainer(ctx context.Context) error {

	// First check if bucket exists
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: &s.bucket,
	})
	if err == nil {
		// Bucket already exists
		return nil
	}

	// If error is not "NotFound", return it
	var apiErr smithy.APIError
	if !errors.As(err, &apiErr) {
		return err
	}

	// Create bucket
	_, err = s.client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: &s.bucket,
	})
	if err != nil {
		// If bucket was created concurrently, ignore
		if errors.As(err, &apiErr) && apiErr.ErrorCode() == "BucketAlreadyOwnedByYou" {
			return nil
		}
		return err
	}

	return nil
}
