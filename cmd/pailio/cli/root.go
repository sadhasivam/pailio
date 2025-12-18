package cli

import (
	"os"

	"github.com/spf13/cobra"
)

var (
	driver string
	dsn    string
)

var rootCmd = &cobra.Command{
	Use:   "pailio",
	Short: "pailio — agnostic object storage CLI",
	Long:  "pailio provides S3/Azure/GCS compatible object storage operations via a single API.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&driver, "driver", "", "storage driver: s3 | azure | gcs")
	rootCmd.PersistentFlags().StringVar(&dsn, "dsn", "", "storage DSN (required)")
	rootCmd.MarkPersistentFlagRequired("driver")
	rootCmd.MarkPersistentFlagRequired("dsn")
}
