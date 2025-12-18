package cli

import (
	"context"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

var out string

var getCmd = &cobra.Command{
	Use:   "get",
	Short: "Download an object",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openStore()
		if err != nil {
			return err
		}

		ctx, cancel := signal.NotifyContext(
			context.Background(),
			os.Interrupt,
			syscall.SIGTERM,
		)

		defer cancel()

		rc, err := store.GetObject(ctx, key)
		if err != nil {
			return err
		}
		defer rc.Close()

		data, err := io.ReadAll(rc)
		if err != nil {
			return err
		}

		if out == "" {
			os.Stdout.Write(data)
			return nil
		}
		return os.WriteFile(out, data, 0644)
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
	getCmd.Flags().StringVar(&key, "key", "", "object key")
	getCmd.Flags().StringVar(&out, "out", "", "output file (optional)")
	getCmd.MarkFlagRequired("key")
}
