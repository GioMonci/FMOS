package platform

import "os/exec"

// OpenFolder shows a folder in Finder.
func OpenFolder(path string) error {
	return startDetached(exec.Command("/usr/bin/open", path))
}

// OpenURL opens a web page in the default browser. FMOS only calls it with
// fixed addresses from its own code.
func OpenURL(url string) error {
	return OpenFolder(url) // open hands addresses to their default app too
}
