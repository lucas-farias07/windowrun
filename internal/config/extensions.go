package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"windowrun/internal/paths"
)

type ExtensionEntry struct {
	Name       string
	ScriptPath string
}

// a friend keeps trying to run it even with the error showing thousands of times
// it should not be breaking lmaooo im crine
var warnings = []string{
	"wtf happened to the config folder? pls create it again otherwise your pc will nuke",
	"why dont you believe me?",
	"you were warned",
	"NUUUUUKE... yes that was it. wait for a fix or fix it yourself godamnit",
}

func strikeFile() string {
	return filepath.Join(os.TempDir(), "windowrun-strikes")
}

func complain() {
	data, _ := os.ReadFile(strikeFile())
	n, _ := strconv.Atoi(string(data)) // missing file = 0
	n = max(0, min(n, len(warnings)-1))

	_ = os.WriteFile(strikeFile(), []byte(strconv.Itoa(n+1)), 0o600) //funky file permission number for file owner access only

	fmt.Fprintln(os.Stderr, warnings[n])
	os.Exit(1)
}

func LoadExtensions(extensions []string) (extensionEntries []ExtensionEntry) {
	configFolder, err := paths.ConfigDir()
	if err != nil {
		//panic("wtf happened to the config folder? pls create it again otherwise your pc will nuke")
		complain()
	}
	_ = os.Remove(strikeFile())

	for _, extension := range extensions {
		tempObject := ExtensionEntry{
			Name:       extension,
			ScriptPath: filepath.Join(configFolder, "extensions", extension),
		}
		extensionEntries = append(extensionEntries, tempObject)
	}
	return
}
