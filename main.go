package main

import (
	"fmt"
	"os"

	"windowrun/internal/run"
)

func main() {
	// > 1 since first arg is executable of the main function
	if len(os.Args) > 1 && os.Args[1] == "--extensions" {
		if err := run.ExtensionStart(); err != nil {
			fmt.Fprintln(os.Stderr, "windowrun:", err)
			os.Exit(1)

		}

	} else if err := run.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "windowrun:", err)
		os.Exit(1)

	}
}
