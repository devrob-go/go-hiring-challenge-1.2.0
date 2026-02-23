package commands

import (
	challenge "github.com/mytheresa/go-hiring-challenge"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "challenge",
	Short:   "Go Hiring Challenge",
	Version: challenge.Version,
}

func init() {
	rootCmd.AddCommand(serverCmd)
	rootCmd.AddCommand(seedCmd)
	rootCmd.AddCommand(migrateCmd)
	rootCmd.AddCommand(versionCmd)
}

func Execute(args []string) error {
	rootCmd.SetArgs(args)
	return rootCmd.Execute()
}
