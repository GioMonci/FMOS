package tui

import (
	"errors"

	tea "charm.land/bubbletea/v2"

	"github.com/GioMonci/FMOS/internal/actions"
	"github.com/GioMonci/FMOS/internal/platform"
)

// chooseAction runs a read-only action that needs nothing special right
// away. Anything else goes to the review screen first.
func (m model) chooseAction(action actions.Action) (tea.Model, tea.Cmd) {
	if action.Picker {
		return m.openPicker(action)
	}
	if action.WebPages {
		return m.openPages(action), nil
	}
	if action.Link != "" {
		return m.openLink(action), nil
	}
	if action.NeedsReview(platform.IsAdmin()) {
		return m.openReview(action), nil
	}
	if action.Monitor {
		return m.startMonitor(action)
	}
	return m.startAction(action)
}

// openLink opens a menu entry's fixed address, such as a Microsoft Store
// page, and notes it in the session log. The section screen stays, with a
// note under the entry's details saying what to do next.
func (m model) openLink(action actions.Action) model {
	if err := platform.OpenURL(action.Link); err != nil {
		m.notice = "Could not open it: " + err.Error() + "."
		m.writeNote(action.Name + ": could not open " + action.Link + ": " + err.Error())
		return m
	}
	m.notice = action.Opened
	m.writeNote(action.Name + ": opened " + action.Link)
	return m
}

// openReview shows the review screen for an action, with the menu behind it
// pointing at the action's section.
func (m model) openReview(action actions.Action) model {
	m.pointAt(action)
	m.review = action
	m.screen = reviewScreen
	m.showCommands = false
	m.detailTop = 0
	m.notice = ""
	return m
}

// handleReviewKey handles keys on the review screen. Only "y" goes ahead, so
// pressing Enter twice by accident never starts anything.
func (m model) handleReviewKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = sectionScreen
		if m.picker != nil && m.review.ID == m.picker.action.ID {
			m.screen = pickScreen // back to the ticked apps
		}
		m.detailTop = 0
		m.notice = ""
	case "up", "k", "w":
		m.detailTop = max(m.detailTop-1, 0)
	case "down", "j", "s":
		m.detailTop = min(m.detailTop+1, m.reviewMaxTop())
	case "pgup":
		m.detailTop = max(m.detailTop-5, 0)
	case "pgdown":
		m.detailTop = min(m.detailTop+5, m.reviewMaxTop())
	case "o":
		if len(m.review.Steps) == 0 {
			return m, nil
		}
		m.showCommands = !m.showCommands
		m.detailTop = min(m.detailTop, m.reviewMaxTop())
	case "y":
		if m.needsAdminRestart() && m.updates.installing {
			// Restarting closes this copy, which must not happen while an
			// update is replacing the program file.
			m.notice = "FMOS is installing an update. Wait for it to finish, " +
				"then press Y again."
			return m, nil
		}
		if m.needsAdminRestart() {
			return m.restartAsAdmin()
		}
		if m.review.Monitor {
			return m.startMonitor(m.review)
		}
		return m.startAction(m.review)
	}
	return m, nil
}

// needsAdminRestart reports whether the reviewed action needs Administrator
// rights that this copy of FMOS does not have.
func (m model) needsAdminRestart() bool {
	return m.review.NeedsAdmin && !platform.IsAdmin()
}

// restartAsAdmin opens a new copy of FMOS as Administrator on this review
// screen, then closes this one. The new copy never runs the action on its
// own; the user confirms again there.
func (m model) restartAsAdmin() (tea.Model, tea.Cmd) {
	err := platform.RestartAsAdmin([]string{"--open", m.review.ID})
	switch {
	case err == nil:
		m.writeNote("Restarted FMOS as Administrator to run " + m.review.Name +
			". The new window keeps its own log.")
		m.restartedAsAdmin = true
		return m, tea.Quit
	case errors.Is(err, platform.ErrElevationDeclined):
		m.writeNote("The Administrator request was declined, so " + m.review.Name + " was not run.")
		m.notice = "Windows did not give FMOS Administrator permissions, so " + m.review.Name +
			" was not run. Press Y to ask again, or Esc to go back."
	default:
		m.notice = "Could not restart FMOS as Administrator: " + err.Error() + "."
	}
	return m, nil
}

// renderReview draws the review screen: what kind of action this is, what
// it does, each step it runs (with its full command after the letter O), and
// what Y will do. It scrolls
// when it is taller than the screen.
func (m model) renderReview(width, height int) string {
	border := accent
	if m.review.ChangesSystem {
		border = attention
	}
	innerWidth, rows := boxInner(width, height)
	return box("Review before running", scrollArea(m.reviewLines(innerWidth), innerWidth, rows, m.detailTop),
		width, height, border)
}

// reviewLines is the review screen's text, wrapped to width.
func (m model) reviewLines(width int) []string {
	action := m.review
	var lines []string
	lines = append(lines, wrapLines(tags(action), width)...)
	lines = append(lines, "")
	lines = append(lines, wrapLines(action.Description, width)...)

	if action.Monitor {
		lines = append(lines, monitorDetailLines(width)...)
	} else {
		lines = append(lines, m.stepLines(width)...)
	}

	notes := append([]string{}, action.Notes...)
	if !action.ChangesSystem {
		notes = append(notes, "It only reads information and changes nothing.")
	}
	if action.MayNeedRestart {
		notes = append(notes, "Your computer may need a restart afterwards. FMOS never "+
			"restarts it by itself.")
	}
	switch {
	case m.needsAdminRestart() && action.Monitor:
		notes = append(notes, "FMOS is not running as Administrator. Press Y to restart "+
			"FMOS as Administrator: Windows asks you to confirm, then FMOS opens again "+
			"and starts recording.")
	case m.needsAdminRestart():
		notes = append(notes, "FMOS is not running as Administrator. Press Y to restart "+
			"FMOS as Administrator: Windows asks you to confirm, then FMOS opens again "+
			"on this screen. Nothing runs until you press Y there.")
	case action.NeedsAdmin:
		notes = append(notes, "FMOS is running as Administrator.")
	}
	for _, note := range notes {
		lines = append(lines, "")
		lines = append(lines, wrapLines(headingStyle.Render("[i]")+" "+note, width)...)
	}
	if m.notice != "" {
		lines = append(lines, "")
		lines = append(lines, wrapLines(titleStyle.Render(m.notice), width)...)
	}
	return lines
}

// stepLines lists the reviewed action's steps, with their commands after the
// letter O.
func (m model) stepLines(width int) []string {
	action := m.review
	lines := []string{"", headingStyle.Render("STEPS")}
	for i, step := range action.Steps {
		lines = append(lines, mutedStyle.Render(stepNumber(i))+step.Name)
		if !m.showCommands {
			continue
		}
		for _, line := range wrapLines(shortCommand(step.Command()), width-3) {
			lines = append(lines, "   "+commandStyle.Render(line))
		}
	}
	if !m.showCommands {
		lines = append(lines, mutedStyle.Render("Press the letter O to see the exact command for each step."))
	}
	switch {
	case action.Independent && len(action.Steps) > 1:
		lines = append(lines, mutedStyle.Render("If one fails, FMOS still runs the others."))
	case action.ChangesSystem && len(action.Steps) > 1 && !action.HasKeepGoing():
		lines = append(lines, mutedStyle.Render("Each step only runs if the one before it succeeds."))
	}
	return lines
}

// reviewMaxTop is the furthest the review screen can scroll down.
func (m model) reviewMaxTop() int {
	innerWidth, rows := boxInner(m.layoutWidth(), m.bodyHeightWithoutHints())
	return max(len(m.reviewLines(innerWidth))-rows, 0)
}

func (m model) reviewKeyHints() []hint {
	yes := hint{key: "Y", does: "run", main: true}
	if m.review.Monitor {
		yes.does = "start recording"
	}
	if m.needsAdminRestart() {
		yes.does = "restart as Administrator"
	}
	hints := []hint{yes}
	if len(m.review.Steps) > 0 {
		commands := hint{key: "letter O", does: "show commands"}
		if m.showCommands {
			commands.does = "hide commands"
		}
		hints = append(hints, commands)
	}
	hints = append(hints, hint{key: "esc", does: "back"})
	if m.reviewMaxTop() > 0 {
		hints = append(hints, hint{key: "↑↓", does: "scroll"})
	}
	return append(hints, hint{key: "q", does: "quit"})
}

// pointAt moves the menu and section cursors to an action, so Esc goes back
// to the section it is in.
func (m *model) pointAt(action actions.Action) {
	for i, item := range menuItems {
		if item.id == action.Section {
			m.cursor = i
		}
	}
	for i, sectionAction := range actions.InSection(action.Section) {
		if sectionAction.ID == action.ID {
			m.actionCursor = i
		}
	}
}
