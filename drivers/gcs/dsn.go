package gcs

import (
	"fmt"
	"net/url"
)

type dsnConfig struct {
	Bucket string
}

func parseDSN(dsn string) (*dsnConfig, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return nil, err
	}

	if u.Scheme != "gcs" {
		return nil, fmt.Errorf("gcs: invalid scheme %q", u.Scheme)
	}

	if u.Host == "" {
		return nil, fmt.Errorf("gcs: bucket name required")
	}

	return &dsnConfig{
		Bucket: u.Host,
	}, nil
}
