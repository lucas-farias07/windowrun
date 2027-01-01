package run

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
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
	list := exec.Command(e.ScriptPath)
	items, err := list.Output()
	if err != nil {
		return err
	}

	args := []string{"--prompt=[" + e.Name + "]> "}

	if e.HasPreview {
		args = append(args, "--preview='"+e.ScriptPath+"' {} preview") // not {2..} anymore
	}

	cmd := exec.Command("fzf", args...)

	cmd.Stdin = bytes.NewReader(items)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return err
	}

	cmd2 := exec.Command(e.ScriptPath, strings.TrimSuffix(string(out), "\n"))
	cmd2.Stdin, cmd2.Stdout, cmd2.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd2.Run()
}
