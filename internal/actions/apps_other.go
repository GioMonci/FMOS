//go:build !windows

package actions

import "context"

// FMOS installs apps only on Windows so far. Homebrew (macOS) and apt
// (Debian-based Linux) come later, in their own steps.

// Apps lists the apps FMOS offers to install: none on this system yet.
func Apps() []App { return nil }

// InstallAction is not available on this system yet.
func InstallAction([]App) Action { return Action{} }

// UpdateAction is not available on this system yet.
func UpdateAction([]App) Action { return Action{} }

// AvailableUpdates is not available on this system yet.
func AvailableUpdates(context.Context) ([]App, error) { return nil, ErrNoPackageManager }

// InstalledApps is not available on this system yet.
func InstalledApps(context.Context, []App) (map[string]bool, error) { return nil, ErrNoPackageManager }

// AppInstallerStorePage is only used on Windows.
const AppInstallerStorePage = ""
