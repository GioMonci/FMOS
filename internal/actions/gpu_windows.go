package actions

// GPUApps lists the graphics card makers' apps for Windows, in display
// order. Each page is the maker's own official download page, checked on
// 2026-12-06.
func GPUApps() []GPUApp {
	return []GPUApp{
		{
			Maker:       "NVIDIA",
			Name:        "NVIDIA App",
			Description: "For NVIDIA GeForce graphics cards: drivers, game settings, and updates.",
			Page:        "https://www.nvidia.com/en-us/software/nvidia-app/",
			keywords:    []string{"nvidia", "geforce", "quadro"},
		},
		{
			Maker:       "AMD",
			Name:        "AMD Software: Adrenalin Edition",
			Description: "For AMD Radeon graphics, including the graphics built into Ryzen processors.",
			Page:        "https://www.amd.com/en/products/software/adrenalin.html",
			keywords:    []string{"amd", "radeon"},
		},
		{
			Maker:       "Intel",
			Name:        "Intel Driver & Support Assistant",
			Description: "For Intel graphics (UHD, Iris, and Arc): finds and installs Intel's latest drivers.",
			Page:        "https://www.intel.com/content/www/us/en/support/detect.html",
			keywords:    []string{"intel"},
		},
	}
}

// graphicsAppEntry is the "Graphics card app" menu entry. Choosing it opens
// a screen with the official page for each matching app.
func graphicsAppEntry() Action {
	return Action{
		ID:      GraphicsAppID,
		Section: "tools",
		Group:   "Drivers",
		Name:    "Graphics card app",
		Description: "Finds who made your graphics card and opens the official download " +
			"page for its maker's app, which installs and updates its drivers. The page " +
			"opens in your web browser. FMOS does not download or install anything itself.",
		WebPages:      true,
		NeedsInternet: true,
	}
}
