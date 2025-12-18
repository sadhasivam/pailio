package gcs

import (
	"context"
	"io"

	"cloud.google.com/go/storage"
	"google.golang.org/api/iterator"
)

type store struct {
	client *storage.Client
	bucket string
}

func (s *store) bucketHandle() *storage.BucketHandle {
	return s.client.Bucket(s.bucket)
}

func (s *store) PutObject(ctx context.Context, path string, r io.Reader, _ map[string]string) error {
	// ctx := context.Background()
	w := s.bucketHandle().Object(path).NewWriter(ctx)
	defer w.Close()
	_, err := io.Copy(w, r)
	return err
}

func (s *store) GetObject(ctx context.Context, path string) (io.ReadCloser, error) {
	//ctx := context.Background()
	return s.bucketHandle().Object(path).NewReader(ctx)
}

func (s *store) Exists(ctx context.Context, path string) (bool, error) {
	//ctx := context.Background()
	_, err := s.bucketHandle().Object(path).Attrs(ctx)
	if err == storage.ErrObjectNotExist {
		return false, nil
	}
	return err == nil, err
}

func (s *store) List(ctx context.Context, prefix string) ([]string, error) {
	//ctx := context.Background()
	it := s.bucketHandle().Objects(ctx, &storage.Query{Prefix: prefix})

	var out []string
	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		out = append(out, attrs.Name)
	}
	return out, nil
}

func (s *store) Delete(ctx context.Context, path string) error {
	//ctx := context.Background()
	return s.bucketHandle().Object(path).Delete(ctx)
}
