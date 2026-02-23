package commands

import (
	"fmt"

	challenge "github.com/mytheresa/go-hiring-challenge"
	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show application version",
	Run: func(_ *cobra.Command, _ []string) {
		fmt.Println(challenge.Version)
	},
}
