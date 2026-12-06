package platform

import (
	"os/exec"
	"path/filepath"
)

// OpenFolder shows a folder in File Explorer.
func OpenFolder(path string) error {
	windowsFolder, err := WindowsFolder()
	if err != nil {
		return err
	}
	return startDetached(exec.Command(filepath.Join(windowsFolder, "explorer.exe"), path))
}

// OpenURL opens a web page, or a Microsoft Store page, in its default app.
// FMOS only calls it with fixed addresses from its own code.
func OpenURL(url string) error {
	return OpenFolder(url) // File Explorer hands addresses to their default app
}
