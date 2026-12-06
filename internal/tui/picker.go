package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/GioMonci/FMOS/internal/actions"
	"github.com/GioMonci/FMOS/internal/platform"
)

// pickerState is the screen where the user ticks which apps to install, or
// which apps to update.
type pickerState struct {
	action    actions.Action  // the menu entry that opened it
	updating  bool            // picking apps to update, not to install
	apps      []actions.App   // the apps to pick from; for updates, filled in once checked
	loading   bool            // still checking which apps are installed, or have updates
	installed map[string]bool // lower-case IDs of installed apps
	checkErr  error           // why FMOS could not check
	missing   bool            // the app installer (winget) is not on this computer
	ticked    map[string]bool // IDs the user picked
	cursor    int
	notice    string
}

// pickerLoadedMsg delivers what the pick screen checked in the background:
// which apps are installed, or which apps have updates. actionID says which
// menu entry asked, so a late answer never lands on another pick screen.
type pickerLoadedMsg struct {
	actionID  string
	installed map[string]bool
	apps      []actions.App
	err       error
}

// loadInstalledApps asks the app installer which apps are installed, in the
// background, so the screen opens right away.
func loadInstalledApps() tea.Msg {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	installed, err := actions.InstalledApps(ctx, actions.Apps())
	return pickerLoadedMsg{actionID: actions.InstallAppsID, installed: installed, err: err}
}

// loadAvailableUpdates asks the app installer which apps have updates, in
// the background, so the screen opens right away.
func loadAvailableUpdates() tea.Msg {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	apps, err := actions.AvailableUpdates(ctx)
	return pickerLoadedMsg{actionID: actions.UpdateAppsID, apps: apps, err: err}
}

// openPicker shows the pick screen for a menu entry such as Install apps or
// Update apps. Nothing is ticked to start with.
func (m model) openPicker(action actions.Action) (tea.Model, tea.Cmd) {
	m.picker = &pickerState{
		action:  action,
		loading: true,
		ticked:  map[string]bool{},
	}
	m.screen = pickScreen
	m.notice = ""
	if action.ID == actions.UpdateAppsID {
		m.picker.updating = true
		return m, loadAvailableUpdates
	}
	m.picker.apps = actions.Apps()
	return m, loadInstalledApps
}

// updatePicker records what the background check found.
func (m model) updatePicker(msg pickerLoadedMsg) model {
	p := m.picker
	if p == nil || p.action.ID != msg.actionID {
		return m
	}
	p.loading = false
	p.installed = msg.installed
	if p.updating {
		p.apps = msg.apps
	}
	switch {
	case errors.Is(msg.err, actions.ErrNoPackageManager):
		p.missing = true
	case msg.err != nil:
		p.checkErr = msg.err
	}
	return m
}

// isInstalled reports whether an app is already installed.
func (p *pickerState) isInstalled(app actions.App) bool {
	return p.installed[strings.ToLower(app.ID)]
}

// picked returns the ticked apps, in list order.
func (p *pickerState) picked() []actions.App {
	var apps []actions.App
	for _, app := range p.apps {
		if p.ticked[app.ID] {
			apps = append(apps, app)
		}
	}
	return apps
}

// handlePickerKey handles keys on the pick screen. Space ticks an app,
// Enter goes on to the review screen, which still waits for Y.
func (m model) handlePickerKey(key string) (tea.Model, tea.Cmd) {
	p := m.picker
	p.notice = ""
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = sectionScreen
	case "up", "k", "w":
		p.cursor = max(p.cursor-1, 0)
	case "down", "j", "s":
		p.cursor = max(min(p.cursor+1, len(p.apps)-1), 0)
	case "space", " ":
		if len(p.apps) == 0 {
			break // still checking, or nothing to pick
		}
		switch app := p.apps[p.cursor]; {
		case p.loading || p.missing:
		case p.isInstalled(app):
			p.notice = app.Name + " is already installed. \"Update apps\" will keep it up to date."
		default:
			p.ticked[app.ID] = !p.ticked[app.ID]
		}
	case "enter":
		switch {
		case p.missing:
			if err := platform.OpenURL(actions.AppInstallerStorePage); err != nil {
				p.notice = "Could not open the Microsoft Store: " + err.Error()
			} else {
				p.notice = "Opened the Microsoft Store. Install or update App Installer, then come back here."
			}
		case p.loading:
		case len(p.apps) == 0:
			// Nothing to pick: every app is up to date, or the check failed.
		case len(p.picked()) == 0:
			p.notice = "Tick at least one app with Space first."
		case p.updating:
			return m.openReview(actions.UpdateAction(p.picked())), nil
		default:
			return m.openReview(actions.InstallAction(p.picked())), nil
		}
	}
	return m, nil
}

// renderPicker draws the pick screen: the apps under their headings, with
// a [x] for ticked ones and a note on the ones already installed.
func (m model) renderPicker(width, height int) string {
	p := m.picker
	textWidth, rows := boxInner(width, height)

	var lines []string
	intro := "Tick the apps you want with Space, then press Enter to review. " +
		"Nothing installs until you press Y on the next screen."
	if p.updating {
		intro = "Tick the apps you want to update with Space, then press Enter to review. " +
			"Nothing is ticked for you, and nothing updates until you press Y on the next screen."
	}
	lines = append(lines, wrapLines(intro, textWidth)...)
	lines = append(lines, "")

	if p.missing {
		missing := "winget, Windows' own app installer, is not on this PC. It comes " +
			"with the App Installer app from the Microsoft Store. Press Enter to open " +
			"its Store page, install or update it, then come back here."
		lines = append(lines, wrapLines(missing, textWidth)...)
		if p.notice != "" {
			lines = append(lines, "")
			lines = append(lines, wrapLines(titleStyle.Render(p.notice), textWidth)...)
		}
		return box(p.action.Name, scrollArea(lines, textWidth, rows, 0), width, height, accent)
	}

	// One status line above the list, so it is never scrolled out of view.
	status := mutedStyle.Render("Nothing picked yet.")
	switch {
	case p.notice != "":
		status = titleStyle.Render(p.notice)
	case p.updating && p.loading:
		status = mutedStyle.Render("Checking which apps have updates. This can take a minute...")
	case p.updating && p.checkErr != nil:
		status = "FMOS could not check for app updates (" + p.checkErr.Error() + "). Check " +
			"your internet connection, then press Esc and open Update apps again."
	case p.updating && len(p.apps) == 0:
		status = goodStyle.Render("All good! Every app winget knows about is up to date.") + " " +
			mutedStyle.Render("Apps from the Microsoft Store, and apps that update themselves, "+
				"are not listed here.")
	case p.loading:
		status = mutedStyle.Render("Checking which apps you already have...")
	case p.checkErr != nil:
		status = mutedStyle.Render("FMOS could not check which apps you already have (" +
			p.checkErr.Error() + "). You can still pick apps.")
	case len(p.picked()) > 0:
		status = titleStyle.Render(fmt.Sprintf("%d picked.", len(p.picked())))
	}
	lines = append(lines, wrapLines(status, textWidth)...)
	lines = append(lines, "")

	// Long names, such as "Microsoft Visual C++ 2015-2022 Redistributable
	// (x64) - 14.38.33135", are shortened so the rest of the line still fits.
	const maxNameWidth = 40
	nameWidth := 0
	for _, app := range p.apps {
		nameWidth = min(max(nameWidth, len([]rune(app.Name))), maxNameWidth)
	}
	category, selectedLine := "", 0
	for i, app := range p.apps {
		if app.Category != category {
			if category != "" {
				lines = append(lines, "")
			}
			lines = append(lines, headingStyle.Render(strings.ToUpper(app.Category)))
			category = app.Category
		}
		mark := "[ ]"
		if p.ticked[app.ID] {
			mark = "[x]"
		}
		// Installing shows each app's ID, and its description when selected.
		// Updating shows the version change, and the ID when selected.
		after, more := "  "+mutedStyle.Render(app.ID), app.Description
		if p.updating {
			after, more = "  "+app.Description, app.ID
		}
		if p.isInstalled(app) {
			mark = "[-]"
			after = "  " + goodStyle.Render("installed")
		}
		name := app.Name
		if runes := []rune(name); len(runes) > nameWidth {
			name = string(runes[:nameWidth-1]) + "…"
		}
		item := mark + " " + fmt.Sprintf("%-*s", nameWidth, name)
		if i == p.cursor {
			item = selectedStyle.Render("> " + item)
			after += mutedStyle.Render("  " + more)
			selectedLine = len(lines)
		} else {
			item = "  " + item
		}
		lines = append(lines, item+after)
	}
	return box(p.action.Name, scrollArea(lines, textWidth, rows, selectedLine-rows+4), width, height,
		lipgloss.BrightBlack)
}

func (m model) pickerKeyHints() []hint {
	p := m.picker
	if p.missing {
		return []hint{{key: "enter", does: "open the Microsoft Store"}, {key: "esc", does: "back"}, {key: "q", does: "quit"}}
	}
	if !p.loading && len(p.apps) == 0 {
		return []hint{{key: "esc", does: "back"}, {key: "q", does: "quit"}}
	}
	return []hint{
		{key: "↑↓", does: "move"},
		{key: "space", does: "tick"},
		{key: "enter", does: "review"},
		{key: "esc", does: "back"},
		{key: "q", does: "quit"},
	}
}
