package commands

import (
	"github.com/mytheresa/go-hiring-challenge/internal/bootstrap"
	"github.com/spf13/cobra"
)

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Run database migrations and seed data",
	RunE: func(_ *cobra.Command, _ []string) error {
		app := bootstrap.SeedApp()
		app.Run()
		return app.Err()
	},
}
