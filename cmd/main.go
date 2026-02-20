package main

import (
	"fmt"
	"os"

	"github.com/mytheresa/go-hiring-challenge/cmd/commands"
)

func main() {
	if err := commands.Execute(os.Args[1:]); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
