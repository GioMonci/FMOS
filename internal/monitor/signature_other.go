//go:build !windows

package monitor

import "github.com/GioMonci/FMOS/internal/runner"

// SignatureCommand is not built yet for systems other than Windows.
func SignatureCommand(paths []string) (runner.Command, bool) {
	return runner.Command{}, false
}

// WindowsFolder is "" on systems other than Windows.
func WindowsFolder() string {
	return ""
}
