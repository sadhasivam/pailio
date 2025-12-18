package azure

import (
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/service"
)

// newClient creates a Blob Service client using Azure SDK defaults.
//
// Auth resolution order:
//  1. AZURE_STORAGE_CONNECTION_STRING (Azurite / explicit)
//  2. Azure Identity default chain (env vars, managed identity, CLI login)
func newClient(cfg *dsnConfig) (*service.Client, error) {

	// 1️⃣ Explicit connection string (Azurite or Azure)
	if cs := os.Getenv("AZURE_STORAGE_CONNECTION_STRING"); cs != "" {
		return service.NewClientFromConnectionString(cs, nil)
	}

	// 2️⃣ Azure Identity (DefaultAzureCredential)
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, err
	}

	// Service URL must be derived from account name
	// Example: https://<account>.blob.core.windows.net/
	serviceURL := "https://" + cfg.Account + ".blob.core.windows.net/"

	return service.NewClient(serviceURL, cred, nil)
}
