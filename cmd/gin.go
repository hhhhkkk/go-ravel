package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/hhhhkkk/goravel/internal/ginapi"
	"github.com/spf13/cobra"
)

var gin = &cobra.Command{
	Use:   "gin",
	Short: "gin",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return ginapi.Run(ctx)
	},
}

func init() { rootCmd.AddCommand(gin) }
