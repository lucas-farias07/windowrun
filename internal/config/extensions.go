package config

import (
	"os"
	"path/filepath"
	"strings"
	"windowrun/internal/paths"
)

type ExtensionEntry struct {
	Name       string
	ScriptPath string
	HasPreview bool
}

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

func LoadExtensions(extensions []string) (extensionEntries []ExtensionEntry, err error) {
	configFolder, err := paths.ConfigDir()
	if err != nil {
		return nil, err
	}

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
