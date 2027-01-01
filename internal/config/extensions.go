package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"windowrun/internal/paths"
)

type ExtensionEntry struct {
	Name       string
	ScriptPath string
	HasPreview bool
}

// weird code begins
// a friend keeps trying to run it even with the error showing thousands of times
// it should not be breaking lmaooo im crine
// TODO: make this more general to use DONE
// Use when dont want to think about the error that should be returned yet but must put a TODO on top too so someone can find it to fix (prob just me but whatever)
var warnings = []string{
	"Unspecified error happened! Please report course of action so error can be reproduced. Don't keep forcing or your pc will nuke",
	"why dont you believe me?",
	"you were warned",
	"NUUUUUKE... yes that was it. wait for a fix or fix it yourself godamnit",
}

func strikeFile() string {
	return filepath.Join(os.TempDir(), "windowrun-strikes")
}

func Complain() {
	data, _ := os.ReadFile(strikeFile())
	n, _ := strconv.Atoi(string(data)) // missing file = 0
	n = max(0, min(n, len(warnings)-1))

	_ = os.WriteFile(strikeFile(), []byte(strconv.Itoa(n+1)), 0o600) //funky file permission number for file owner access only

	fmt.Fprintln(os.Stderr, warnings[n])
	os.Exit(1)
}

// weird code ends

// useful for wallpaper picker, prob good for a rice picker too?
func hasPreview(path string) bool { //check if the extension should give a preview of selected content
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "# windowrun: preview" {
			return true
		}
	}
	return false
}

func LoadExtensions(extensions []string) (extensionEntries []ExtensionEntry) {
	configFolder, err := paths.ConfigDir()
	if err != nil {
		// TODO
		//panic("wtf happened to the config folder? pls create it again otherwise your pc will nuke")
		Complain()
	}
	_ = os.Remove(strikeFile())

	for _, extension := range extensions {
		path := filepath.Join(configFolder, "extensions", extension) // had to be extracted for haspreview method
		tempObject := ExtensionEntry{
			Name:       extension,
			ScriptPath: path,
			HasPreview: hasPreview(path),
		}
		extensionEntries = append(extensionEntries, tempObject)
	}
	return
}
