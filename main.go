package main

import (
	"fmt"
	"os"

	"windowrun/internal/run"
)

func main() {
	flag := os.Args[1]
	switch flag {
	case "--extensions":
		if err := run.ExtensionStart(); err != nil {
			fmt.Fprintln(os.Stderr, "windowrun:", err)
			os.Exit(1)
		}
	default:
		if err := run.Start(); err != nil {
			fmt.Fprintln(os.Stderr, "windowrun:", err)
			os.Exit(1)
		}
	}

}
