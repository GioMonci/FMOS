package settings

import (
	"fmt"
	"os"
	"path/filepath"
)

// settingsDir returns $XDG_CONFIG_HOME/fmos, usually ~/.config/fmos, the
// standard place for an app's settings on Linux.
func settingsDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("could not find your settings folder: %w", err)
	}
	return filepath.Join(dir, "fmos"), nil
}
