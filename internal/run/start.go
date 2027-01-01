package run

import (
	"errors"
	"io/fs"
	"path/filepath"

	"windowrun/internal/config"
	"windowrun/internal/desktop"
	"windowrun/internal/paths"
	"windowrun/internal/ui"
)

func Start() error {
	configDir, err := paths.ConfigDir()
	if err != nil {
		return err
	}

	cfg, err := config.Config(filepath.Join(configDir, "config.jsonc"))
	if errors.Is(err, fs.ErrNotExist) {
		cfg, err = &config.Settings{}, nil // no config file is fine
	}
	if err != nil {
		return err
	}

	dirs, err := paths.DesktopDirs()
	if err != nil {
		return err
	}

	entries, err := desktop.Load(dirs, cfg.Base)
	if err != nil {
		return err
	}

	choice, err := ui.App(entries)
	if err != nil {
		return err
	}
	if choice == nil { // user cancelled
		return nil
	}

	return Spawn(*choice)
}

func ExtensionStart() (Err error) {

	configDir, err := paths.ConfigDir()
	if err != nil {
		return err
	}

	cfg, err := config.Config(filepath.Join(configDir, "config.jsonc"))
	if err != nil {
		return err
	}
	entries, err := config.LoadExtensions(cfg.Extensions)
	if err != nil {
		return err
	}

	choice, err := ui.ExtensionsApp(entries)
	if err != nil {
		return err
	}
	if choice == nil {
		return nil
	}

	return ExtensionSpawn(*choice)
}
