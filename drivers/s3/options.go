package s3

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// newClient creates an AWS S3 client from DSN config.
func newClient(cfg *dsnConfig) (*s3.Client, error) {
	awsCfg, err := config.LoadDefaultConfig(
		context.Background(),
		config.WithRegion(cfg.Region),
	)
	if err != nil {
		return nil, err
	}

	opts := []func(*s3.Options){}

	if cfg.Endpoint != "" {
		opts = append(opts, func(o *s3.Options) {
			o.BaseEndpoint = &cfg.Endpoint
			o.UsePathStyle = cfg.PathStyle
		})
	}

	return s3.NewFromConfig(awsCfg, opts...), nil
}
