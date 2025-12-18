package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

var rmKey string

var rmCmd = &cobra.Command{
	Use:   "rm",
	Short: "Delete an object",
	Long:  "Delete an object from the object store",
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
		if err := store.Delete(ctx, rmKey); err != nil {
			return err
		}

		fmt.Println("deleted:", rmKey)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(rmCmd)
	rmCmd.Flags().StringVar(&rmKey, "key", "", "object key to delete")
	rmCmd.MarkFlagRequired("key")
}
