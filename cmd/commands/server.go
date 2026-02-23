package commands

import (
	"github.com/mytheresa/go-hiring-challenge/internal/bootstrap"
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the API server",
	RunE: func(_ *cobra.Command, _ []string) error {
		app := bootstrap.HTTPApp()
		app.Run()
		return app.Err()
	},
}
