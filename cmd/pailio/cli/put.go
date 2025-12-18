package cli

import (
	"bytes"
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

var (
	key  string
	file string
	text string
)

var putCmd = &cobra.Command{
	Use:   "put",
	Short: "Upload an object",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openStore()
		if err != nil {
			return err
		}

		var data []byte
		if file != "" {
			data, err = os.ReadFile(file)
		} else {
			data = []byte(text)
		}
		if err != nil {
			return err
		}
		ctx, cancel := signal.NotifyContext(
			context.Background(),
			os.Interrupt,
			syscall.SIGTERM,
		)

		defer cancel()
		return store.PutObject(ctx, key, bytes.NewReader(data), nil)
	},
}

func init() {
	rootCmd.AddCommand(putCmd)
	putCmd.Flags().StringVar(&key, "key", "", "object key")
	putCmd.Flags().StringVar(&file, "file", "", "file to upload")
	putCmd.Flags().StringVar(&text, "text", "", "inline text")
	putCmd.MarkFlagRequired("key")
}
