package azure

import (
	"context"
	"io"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/container"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/service"
	"github.com/sadhasivam/pailio/pkg/storage"
)

var _ storage.ObjectStore = (*store)(nil)
var _ storage.ObjectStoreProvisioner = (*store)(nil)

type store struct {
	serviceClient *service.Client
	container     string
}

func (s *store) containerClient() *container.Client {
	return s.serviceClient.NewContainerClient(s.container)
}

func (s *store) PutObject(ctx context.Context, path string, r io.Reader, _ map[string]string) error {
	cc := s.containerClient()
	bc := cc.NewBlockBlobClient(path)

	_, err := bc.UploadStream(ctx, r, nil)
	return err
}

func (s *store) GetObject(ctx context.Context, path string) (io.ReadCloser, error) {
	cc := s.containerClient()
	bc := cc.NewBlockBlobClient(path)

	resp, err := bc.DownloadStream(ctx, nil)
	if err != nil {
		return nil, err
	}

	return resp.Body, nil
}

func (s *store) Exists(ctx context.Context, path string) (bool, error) {
	cc := s.containerClient()
	bc := cc.NewBlockBlobClient(path)

	_, err := bc.GetProperties(ctx, nil)
	if err != nil {
		if isAzureErrorCode(err, "BlobNotFound") {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (s *store) List(ctx context.Context, prefix string) ([]string, error) {
	cc := s.containerClient()

	var keys []string
	pager := cc.NewListBlobsFlatPager(&container.ListBlobsFlatOptions{
		Prefix: &prefix,
	})

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, blob := range page.Segment.BlobItems {
			keys = append(keys, *blob.Name)
		}
	}

	return keys, nil
}

func (s *store) Delete(ctx context.Context, path string) error {
	cc := s.containerClient()
	bc := cc.NewBlockBlobClient(path)

	_, err := bc.Delete(ctx, nil)
	return err
}
