package main

import (
	"fmt"
	"os"

	"windowrun/internal/run"
)

func main() {
	// > 1 since first arg is executable of the main function

	if len(os.Args) > 1 {
		switch flag := os.Args[1]; flag {
		case "--extensions":
			if err := run.ExtensionStart(); err != nil {
				fmt.Fprintln(os.Stderr, "If a program error, please open an issue at https://github.com/lucas-farias07/windowrun/issues \n windowrun extensions:", err)
				os.Exit(1)
			}
		case "--help", "-h":
		// TODO: HELP COMMAND!
			fmt.Println("")
		default:
			fmt.Fprintln(os.Stderr, "unknown flag '", flag, "', please check your command flags for typos or --help to see more.")
			os.Exit(1)
		}

	}else if err := run.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "If a program error, please open an issue at https://github.com/lucas-farias07/windowrun/issues \n windowrun:", err)
		os.Exit(1)
	}
}
