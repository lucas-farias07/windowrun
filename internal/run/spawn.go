package run

import (
	"errors"
	"os"
	"os/exec"
	"syscall"

	"windowrun/internal/config"
	"windowrun/internal/desktop"
)

func Spawn(e desktop.Entry) error {
	var cmd *exec.Cmd

	if e.Terminal {
		term := os.Getenv("TERMINAL")
		if term == "" {
			return errors.New("$TERMINAL is not set")
		}
		cmd = exec.Command(term, "sh", "-c", e.Exec)
	} else {
		cmd = exec.Command("sh", "-c", e.Exec)
	}

	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func ExtensionSpawn(e config.ExtensionEntry) error {
	var cmd *exec.Cmd

	term := os.Getenv("TERMINAL")
	if term == "" {
		return errors.New("$TERMINAL is not set")
	}
	cmd = exec.Command(term, "sh", "-c", e.Exec)

	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
