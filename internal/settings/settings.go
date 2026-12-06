// Package settings saves the few choices FMOS remembers between runs, such
// as which mascot to show. They are kept in one small JSON file in FMOS's own
// folder, next to the logs folder on Windows.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Settings are the choices FMOS remembers.
type Settings struct {
	Mascot    string `json:"mascot,omitempty"`    // a mascot ID such as "skull", or "none"
	SkipIntro bool   `json:"skipIntro,omitempty"` // true when the intro animation is turned off
}

const (
	fileName = "settings.json"
	// maxSize keeps a damaged or unexpected file from being read in full.
	maxSize = 64 * 1024
)

// Load reads the saved settings. A missing file is not an error: it gives
// empty Settings, so FMOS uses its defaults.
func Load() (Settings, error) {
	path, err := filePath()
	if err != nil {
		return Settings{}, err
	}
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxSize))
	if err != nil {
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, fmt.Errorf("could not read %s: %w", path, err)
	}
	return s, nil
}

// Save writes the settings. It writes a new file and then swaps it in, so a
// crash halfway never leaves a half-written file behind.
func Save(s Settings) error {
	path, err := filePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(temp, path); err != nil {
		os.Remove(temp)
		return err
	}
	return nil
}

// filePath is where the settings file is kept.
func filePath() (string, error) {
	dir, err := settingsDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, fileName), nil
}
