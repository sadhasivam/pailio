package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

var existsKey string

var existsCmd = &cobra.Command{
	Use:   "exists",
	Short: "Check if an object exists",
	Long:  "Check whether an object exists in the object store",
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
		ok, err := store.Exists(ctx, existsKey)
		if err != nil {
			return err
		}

		fmt.Println(ok)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(existsCmd)
	existsCmd.Flags().StringVar(&existsKey, "key", "", "object key to check")
	existsCmd.MarkFlagRequired("key")
}
