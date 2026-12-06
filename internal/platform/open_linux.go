package platform

import (
	"errors"
	"os/exec"
)

// OpenFolder shows a folder in the desktop's file manager.
func OpenFolder(path string) error {
	xdgOpen, err := exec.LookPath("xdg-open")
	if err != nil {
		return errors.New("xdg-open is not installed, so FMOS cannot open folders")
	}
	return startDetached(exec.Command(xdgOpen, path))
}

// OpenURL opens a web page in the default browser. FMOS only calls it with
// fixed addresses from its own code.
func OpenURL(url string) error {
	return OpenFolder(url) // xdg-open hands addresses to their default app too
}
