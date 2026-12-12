package actions

// windowsUpdateEntry is the "Windows Update" menu entry. It opens Windows
// Update in Settings, where Windows installs its own updates. FMOS installs
// nothing itself, and never changes Windows Update's settings.
func windowsUpdateEntry() Action {
	return Action{
		ID:      "windows-update",
		Section: "tools",
		Group:   "Windows Update",
		Name:    "Windows Update",
		Description: "Opens Windows Update in Settings, where Windows installs its own " +
			"updates: security fixes, new features, and important drivers. FMOS does " +
			"not install anything itself.",
		Link: "ms-settings:windowsupdate",
		Opened: "Opened Windows Update in Settings. Click \"Check for updates\" if it " +
			"is there. Updates that are already listed install from that page, and " +
			"some need a restart to finish (\"Restart now\"); save your work before " +
			"restarting.",
		NeedsInternet: true,
	}
}

// optionalUpdatesEntry is the "Optional updates" menu entry. It opens
// Windows Update's page of optional updates: drivers and preview updates
// that Windows does not install by itself.
func optionalUpdatesEntry() Action {
	return Action{
		ID:      "optional-updates",
		Section: "tools",
		Group:   "Windows Update",
		Name:    "Optional updates",
		Description: "Opens Windows Update's optional updates page: extra drivers and " +
			"preview updates that Windows does not install by itself. Most PCs do not " +
			"need them; a driver there can help when a device is not working right. " +
			"FMOS does not install anything itself.",
		Link: "ms-settings:windowsupdate-optionalupdates",
		Opened: "Opened Windows Update's optional updates in Settings. Drivers are " +
			"under \"Driver updates\", which only shows up when Windows has some for " +
			"your PC. Install one only for a device that is not working right. Preview " +
			"updates are early versions of next month's update, and are not needed.",
		NeedsInternet: true,
	}
}
