package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/GioMonci/FMOS/internal/actions"
	"github.com/GioMonci/FMOS/internal/platform"
)

// The pages screen lists official web pages to open in the browser, such as
// the download page for the graphics card maker's app. It runs nothing, so
// it needs no review screen.

// pagesState is the pages screen while it is open.
type pagesState struct {
	action actions.Action // the menu entry that opened it
	cursor int
}

// openPages shows the pages screen for a menu entry such as Graphics card app.
func (m model) openPages(action actions.Action) model {
	m.pages = pagesState{action: action}
	m.screen = pagesScreen
	m.notice = ""
	return m
}

// gpuApps returns the apps for this PC's graphics cards, and whether FMOS
// could tell which maker made them. Until the system details arrive, it
// offers every app.
func (m model) gpuApps() (apps []actions.GPUApp, sure bool) {
	if !m.infoLoaded {
		return actions.GPUApps(), false
	}
	return actions.MatchGPUApps(m.info.GPU)
}

// handlePagesKey handles keys on the pages screen. Enter opens the selected
// page in the browser and notes it in the session log.
func (m model) handlePagesKey(key string) (tea.Model, tea.Cmd) {
	apps, _ := m.gpuApps()
	p := &m.pages
	p.cursor = min(p.cursor, max(len(apps)-1, 0))
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = sectionScreen
		m.notice = ""
	case "up", "k", "w":
		p.cursor = max(p.cursor-1, 0)
		m.notice = ""
	case "down", "j", "s":
		p.cursor = min(p.cursor+1, max(len(apps)-1, 0))
		m.notice = ""
	case "enter":
		if len(apps) == 0 {
			return m, nil
		}
		app := apps[p.cursor]
		if err := platform.OpenURL(app.Page); err != nil {
			m.notice = "Could not open your web browser: " + err.Error() +
				". You can type the address into your browser instead."
			m.writeNote("Graphics card app: could not open " + app.Page + ": " + err.Error())
			return m, nil
		}
		m.notice = "Opened " + app.Name + "'s page in your web browser. Download it from " +
			"there, then open the file to install it."
		m.writeNote("Graphics card app: opened " + app.Page)
	}
	return m, nil
}

// renderPages draws the pages screen: which graphics cards this PC has, the
// matching apps to choose from, and what to know before downloading.
func (m model) renderPages(width, height int) string {
	textWidth, rows := boxInner(width, height)
	apps, sure := m.gpuApps()
	cursor := min(m.pages.cursor, max(len(apps)-1, 0))

	var lines []string
	add := func(text string) { lines = append(lines, wrapLines(text, textWidth)...) }
	muted := func(text string) {
		for _, line := range wrapLines(text, textWidth-4) {
			lines = append(lines, "    "+mutedStyle.Render(line))
		}
	}

	switch {
	case !m.infoLoaded:
		add("FMOS is still reading your PC's details, so here are all three for now. " +
			"Pick the one whose name matches your graphics card.")
	case !sure:
		add("Your graphics: " + valueOrUnknown(m.info.GPU))
		lines = append(lines, "")
		add("FMOS could not tell who made your graphics card from its name, so here " +
			"are all three. Pick the one whose name matches your graphics card.")
	case len(apps) == 1:
		add("Your graphics: " + m.info.GPU)
		lines = append(lines, "")
		add("Its maker's own app installs and updates its drivers:")
	default:
		add("Your graphics: " + m.info.GPU)
		lines = append(lines, "")
		add("Your PC has graphics from more than one maker. Each maker's app updates " +
			"its own drivers, so you may want both:")
	}
	if m.infoLoaded && actions.UsesBasicDisplayDriver(m.info.GPU) {
		lines = append(lines, "")
		add(lipgloss.NewStyle().Foreground(attention).Render("Windows is using its basic " +
			"display driver, which usually means your graphics card's own driver is missing. " +
			"Installing the app below should fix that."))
	}

	selectedLine := 0
	for i, app := range apps {
		lines = append(lines, "")
		if i == cursor {
			selectedLine = len(lines)
			lines = append(lines, selectedStyle.Render("> Open "+app.Name+"'s page"))
		} else {
			lines = append(lines, "  Open "+app.Name+"'s page")
		}
		muted(app.Description)
		lines = append(lines, "    "+commandStyle.Render(app.Page))
	}

	lines = append(lines, "")
	add(mutedStyle.Render("The page opens in your web browser. FMOS does not download or " +
		"install anything itself. Download only from the maker's own page, not from ads " +
		"or other sites."))
	lines = append(lines, "")
	add(mutedStyle.Render("On a laptop, the laptop maker's support page may have drivers " +
		"made for that model. Use those if the app says your graphics card is not supported."))
	if m.notice != "" {
		lines = append(lines, "")
		add(titleStyle.Render(m.notice))
	}

	// When the window is too short for everything, scroll just enough to keep
	// the selected button and the line under it on screen.
	top := clampTop(selectedLine+2-rows, len(lines), rows)
	return box(m.pages.action.Name, scrollArea(lines, textWidth, rows, top), width, height, accent)
}

// pagesKeyHints are the keys that work on the pages screen.
func (m model) pagesKeyHints() []hint {
	return []hint{{key: "↑↓", does: "move"}, {key: "enter", does: "open page"},
		{key: "esc", does: "back"}, {key: "q", does: "quit"}}
}

// pagesDetailLines lists what the selected menu entry would open, for the
// details box in its section.
func (m model) pagesDetailLines(width int) []string {
	apps, sure := m.gpuApps()
	var lines []string
	lines = append(lines, "", headingStyle.Render("WHAT IT OPENS"))
	if !sure {
		lines = append(lines, wrapLines(mutedStyle.Render("One of these, once you pick the one that "+
			"matches your graphics card:"), width)...)
	}
	for _, app := range apps {
		lines = append(lines, app.Name)
		for _, line := range wrapLines(app.Page, width-3) {
			lines = append(lines, "   "+commandStyle.Render(line))
		}
	}
	return lines
}

// valueOrUnknown shows "Unknown" for a detail FMOS could not read.
func valueOrUnknown(value string) string {
	if strings.TrimSpace(value) == "" {
		return "Unknown"
	}
	return value
}
