package s3

import (
	"fmt"
	"net/url"
)

// dsnConfig represents parsed S3 connection info.
type dsnConfig struct {
	Bucket    string
	Region    string
	Endpoint  string
	PathStyle bool
}

// parseDSN parses an S3-style DSN.
//
// Examples:
//
//	s3://my-bucket
//	s3://my-bucket?region=us-east-1
//	s3://my-bucket?endpoint=http://localhost:9000&pathStyle=true
func parseDSN(dsn string) (*dsnConfig, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return nil, err
	}

	if u.Scheme != "s3" {
		return nil, fmt.Errorf("s3: invalid scheme %q", u.Scheme)
	}

	if u.Host == "" {
		return nil, fmt.Errorf("s3: bucket name is required")
	}

	q := u.Query()

	cfg := &dsnConfig{
		Bucket:    u.Host,
		Region:    q.Get("region"),
		Endpoint:  q.Get("endpoint"),
		PathStyle: q.Get("pathStyle") == "true",
	}

	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}

	return cfg, nil
}
