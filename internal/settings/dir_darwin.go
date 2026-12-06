package settings

import (
	"fmt"
	"os"
	"path/filepath"
)

// settingsDir returns ~/Library/Application Support/FMOS, the standard place
// for an app's settings on macOS.
func settingsDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("could not find your settings folder: %w", err)
	}
	return filepath.Join(dir, "FMOS"), nil
}
