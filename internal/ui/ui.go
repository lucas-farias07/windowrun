package ui

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"windowrun/internal/config"
	"windowrun/internal/desktop"
)

func HelpCommand() {
	fmt.Println(
		" windowrun - a fzf-based app and extension menu:\n",
		"  --extensions: Launches the extension menu that reads enabled plugins in the config.jsonc and returns them\n",
		"  --help:       This command you are seeing right now\n",
		"For the default usage of windowrun, pass no flags\n")
}

func ErrorPrint(err error) {
	fmt.Fprintln(os.Stderr, "If a program error, please open an issue at https://github.com/lucas-farias07/windowrun/issues \n windowrun:", err)
}

func UnknownFlagPrint(flag string) {
	fmt.Fprintln(os.Stderr, "unknown flag '", flag, "', please check your command flags for typos or --help to see more.")
}

func App(entries []desktop.Entry) (*desktop.Entry, error) {
	var in, out bytes.Buffer

	for i, e := range entries {
		name := e.Name
		if len(e.Keywords) > 0 {
			name += " (" + strings.Join(e.Keywords, ", ") + ")"
		}
		fmt.Fprintf(&in, "%s\t%d\n", name, i)
	}

	cmd := exec.Command("fzf", "--prompt=~ ", "--delimiter=\t", "--with-nth=1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = &in, &out, os.Stderr

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && (exitErr.ExitCode() == 1 || exitErr.ExitCode() == 130) {
			return nil, nil
		}
		return nil, err
	}

	_, strIdx, _ := strings.Cut(strings.TrimSpace(out.String()), "\t")
	idx, err := strconv.Atoi(strIdx)
	if err != nil || idx < 0 || idx >= len(entries) {
		return nil, errors.New("unexpected fzf output")
	}

	return &entries[idx], nil
}

func ExtensionsApp(entries []config.ExtensionEntry) (*config.ExtensionEntry, error) {
	var in, out bytes.Buffer

	// almost forgot i to stop duplicates
	for i, e := range entries {
		name := e.Name
		fmt.Fprintf(&in, "%s\t%d\n", name, i)
	}

	cmd := exec.Command("fzf", "--prompt=> ", "--delimiter=\t", "--with-nth=1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = &in, &out, os.Stderr

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && (exitErr.ExitCode() == 1 || exitErr.ExitCode() == 130) {
			return nil, nil
		}
		return nil, err
	}

	_, strIdx, _ := strings.Cut(strings.TrimSpace(out.String()), "\t")
	idx, err := strconv.Atoi(strIdx)
	if err != nil || idx < 0 || idx >= len(entries) {
		return nil, errors.New("unexpected fzf output")
	}

	return &entries[idx], nil
}
