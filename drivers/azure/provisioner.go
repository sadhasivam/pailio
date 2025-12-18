package azure

import (
	"context"
)

func (s *store) EnsureContainer(ctx context.Context) error {
	cc := s.containerClient()

	_, err := cc.GetProperties(ctx, nil)
	if err == nil {
		return nil
	}

	if isAzureErrorCode(err, "ContainerNotFound") {
		_, err = cc.Create(ctx, nil)
		return err
	}

	return err
}
