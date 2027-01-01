package main

import (
	"os"

	"windowrun/internal/run"
	"windowrun/internal/ui"
)

func main() {
	// > 1 since first arg is executable of the main function
	if len(os.Args) > 1 {
		switch flag := os.Args[1]; flag {
		case "--extensions":
			if err := run.ExtensionStart(); err != nil {
				ui.ErrorPrint(err)
				os.Exit(1)
			}
		case "--help", "-h":
			ui.HelpCommand()
		default:
			ui.UnknownFlagPrint(flag)
			os.Exit(1)
		}

	} else if err := run.Start(); err != nil {
		ui.ErrorPrint(err)
		os.Exit(1)
	}
}
