package azure

import (
	"fmt"
	"net/url"
	"strings"
)

// dsnConfig represents parsed Azure Blob DSN information.
//
// The DSN identifies the logical storage target only.
// Authentication, endpoints, and emulator selection are
// resolved by the Azure SDK via environment configuration.
type dsnConfig struct {
	Account   string
	Container string
}

// parseDSN parses an Azure Blob DSN.
//
// Supported format:
//
//	azure://<account>/<container>
//
// Examples:
//
//	azure://devstoreaccount1/test-container
//	azure://myaccount/mycontainer
func parseDSN(dsn string) (*dsnConfig, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return nil, err
	}

	if u.Scheme != "azure" {
		return nil, fmt.Errorf("azure: invalid scheme %q", u.Scheme)
	}

	if u.Host == "" {
		return nil, fmt.Errorf("azure: account name is required")
	}

	if u.Path == "" || u.Path == "/" {
		return nil, fmt.Errorf("azure: container name is required")
	}

	return &dsnConfig{
		Account:   u.Host,
		Container: strings.TrimPrefix(u.Path, "/"),
	}, nil
}
