package settings

import (
	"errors"
	"os"
	"path/filepath"
)

// settingsDir returns %LOCALAPPDATA%\FMOS, the folder that also holds the
// logs, so deleting that one folder removes everything FMOS saved.
func settingsDir() (string, error) {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return "", errors.New("the LOCALAPPDATA folder is not set")
	}
	return filepath.Join(localAppData, "FMOS"), nil
}
