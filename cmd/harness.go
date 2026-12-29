package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/hhhhkkk/goravel/internal/harness"
	"github.com/spf13/cobra"
)

func runHarness(ctx context.Context) error {
	return harness.RunHarness(ctx)
}

var harnessCmd = &cobra.Command{
	Use:   "harness",
	Short: "hn",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return runHarness(ctx)
	},
}

func init() { rootCmd.AddCommand(harnessCmd) }
