package actions

import "strings"

// GPUApp is a graphics card maker's own app, which installs and updates the
// card's drivers. These apps are not in winget, so FMOS opens the maker's
// official download page and never downloads or installs them itself.
type GPUApp struct {
	Maker       string // such as "NVIDIA"
	Name        string // such as "NVIDIA App"
	Description string // one plain-English line about it
	Page        string // the maker's official download page

	// keywords are lower-case words in a graphics card's name that mean this
	// maker made it, such as "geforce".
	keywords []string
}

// GraphicsAppID is the ID of the "Graphics card app" menu entry.
const GraphicsAppID = "graphics-app"

// MatchGPUApps picks the apps for the graphics cards in gpuNames, the names
// the System panel shows, such as "Intel(R) UHD Graphics 770, NVIDIA GeForce
// RTX 3060". A PC can have graphics from two makers, such as a laptop with
// Intel graphics and an NVIDIA card, and then both apps are returned. When
// no name matches a maker, sure is false and every app is returned, so the
// user can pick the one that matches their card.
func MatchGPUApps(gpuNames string) (apps []GPUApp, sure bool) {
	names := strings.ToLower(gpuNames)
	all := GPUApps()
	for _, app := range all {
		for _, word := range app.keywords {
			if strings.Contains(names, word) {
				apps = append(apps, app)
				break
			}
		}
	}
	if len(apps) == 0 {
		return all, false
	}
	return apps, true
}

// UsesBasicDisplayDriver reports whether Windows is showing the picture with
// its own basic driver, which usually means the graphics card's real driver
// is missing.
func UsesBasicDisplayDriver(gpuNames string) bool {
	return strings.Contains(strings.ToLower(gpuNames), "basic display")
}
