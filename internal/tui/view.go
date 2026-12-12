package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/GioMonci/FMOS/internal/actions"
	"github.com/GioMonci/FMOS/internal/platform"
)

const (
	// maxWidth keeps the layout readable on very wide terminals.
	maxWidth = 120
	// sideBySideMinWidth is the narrowest terminal that fits two boxes next
	// to each other. Narrower terminals stack them instead.
	sideBySideMinWidth = 72
	// headerHeight is the top line and the rule under it.
	headerHeight = 2
)

// labelWidth fits the longest System panel label ("Uptime:") plus a space.
const labelWidth = 8

func (m model) View() tea.View {
	content := m.render()
	if m.intro != nil {
		content = m.renderIntro()
	}
	v := tea.NewView(content)
	v.AltScreen = true
	v.WindowTitle = "FMOS"
	return v
}

// layoutWidth is how wide FMOS draws itself.
func (m model) layoutWidth() int {
	return max(min(m.width, maxWidth), 30)
}

// bodyHeight is how many rows the screen's main area has between the header
// and the key hints. Every screen fits in it, so nothing runs off the bottom
// of the window; longer content scrolls instead.
func (m model) bodyHeight() int {
	used := headerHeight + lipgloss.Height(m.hintsLine())
	if m.logErr != nil {
		used += lipgloss.Height(m.warning(m.layoutWidth()))
	}
	return max(m.height-used, 8)
}

// render draws the whole screen: header, the screen showing, a warning when
// logs cannot be saved, and key hints.
func (m model) render() string {
	width, height := m.layoutWidth(), m.bodyHeight()
	var body string
	switch m.screen {
	case taskScreen:
		body = m.renderTask(width, height)
	case reviewScreen:
		body = m.renderReview(width, height)
	case pickScreen:
		body = m.renderPicker(width, height)
	case pagesScreen:
		body = m.renderPages(width, height)
	case monitorScreen:
		body = m.renderMonitor(width, height)
	case sectionScreen:
		body = m.renderSection(width, height)
	default:
		body = m.renderMenu(width, height)
	}
	parts := []string{m.header(width), body}
	if m.logErr != nil {
		parts = append(parts, m.warning(width))
	}
	parts = append(parts, m.hintsLine())
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

// header is the top line: FMOS and its version, where the user is, and on
// the right an update notice or whether FMOS is running as Administrator.
func (m model) header(width int) string {
	left := headingStyle.Render("FMOS") + " " + mutedStyle.Render(m.version)
	if crumbs := m.breadcrumb(); crumbs != "" {
		left += "   " + crumbs
	} else {
		left = headingStyle.Render("FMOS (Fix My OS)") + "  " + mutedStyle.Render("version "+m.version)
	}

	right := mutedStyle.Render("Admin: No")
	if platform.IsAdmin() {
		right = mutedStyle.Render("Admin: Yes")
	}
	if badge := m.updateBadge(); badge != "" {
		right = lipgloss.NewStyle().Bold(true).Foreground(attention).Render(badge)
	}
	// The clock: FMOS redraws at least once a second, so it stays current.
	right += mutedStyle.Render(" · ") + titleStyle.Render(time.Now().Format("3:04 PM"))

	line := left
	if gap := width - lipgloss.Width(left) - lipgloss.Width(right); gap >= 2 {
		line = left + strings.Repeat(" ", gap) + right
	}
	return lipgloss.NewStyle().MaxWidth(width).Render(line) + "\n" +
		mutedStyle.Render(strings.Repeat("─", width))
}

// breadcrumb says where the user is, such as "Home › OS Repair".
func (m model) breadcrumb() string {
	crumbs := []string{mutedStyle.Render("Home")}
	switch m.screen {
	case sectionScreen:
		crumbs = append(crumbs, titleStyle.Render(m.section().title))
	case reviewScreen:
		crumbs = append(crumbs, mutedStyle.Render(m.section().title), titleStyle.Render(m.review.Name))
	case taskScreen:
		crumbs = append(crumbs, mutedStyle.Render(m.section().title), titleStyle.Render(m.task.action.Name))
	case pickScreen:
		crumbs = append(crumbs, mutedStyle.Render(m.section().title), titleStyle.Render(m.picker.action.Name))
	case pagesScreen:
		crumbs = append(crumbs, mutedStyle.Render(m.section().title), titleStyle.Render(m.pages.action.Name))
	case monitorScreen:
		crumbs = append(crumbs, mutedStyle.Render(m.section().title), titleStyle.Render(m.monitor.action.Name))
	default:
		return ""
	}
	return strings.Join(crumbs, mutedStyle.Render(" › "))
}

// warning explains that logs cannot be saved.
func (m model) warning(width int) string {
	return warningStyle.Width(width).Render("Warning: " + logProblem(m.logErr))
}

// hintsLine is the key hints at the bottom of the screen.
func (m model) hintsLine() string {
	return renderHints(m.keyHints(), m.layoutWidth())
}

// renderMenu places the System panel and the menu side by side, or stacks
// them when the terminal is too narrow.
func (m model) renderMenu(width, height int) string {
	titles := make([]string, 0, len(menuItems))
	for _, item := range menuItems {
		titles = append(titles, item.title)
	}

	if width < sideBySideMinWidth {
		innerWidth, _ := boxInner(width, height)
		menuBody := choiceList(titles, m.cursor) + "\n\n" +
			mutedStyle.Width(innerWidth).Render(m.section().description)
		menuHeight := min(lipgloss.Height(menuBody)+boxFrameHeight+2, height)
		menu := box("Menu", menuBody, width, menuHeight, lipgloss.BrightBlack)
		if height-menuHeight < 6 {
			return menu
		}
		systemHeight := height - menuHeight
		systemWidth, systemRows := boxInner(width, systemHeight)
		return menu + "\n" + box("System", m.systemWithMascot(systemWidth, systemRows), width, systemHeight, lipgloss.BrightBlack)
	}

	if layout, ok := m.menuWithMascot(titles, width, height); ok {
		return layout
	}

	systemWidth := width * 3 / 5
	menuWidth := width - systemWidth - 1 // one column of space between the boxes
	systemInner, systemRows := boxInner(systemWidth, height)
	menuInner, _ := boxInner(menuWidth, height)
	menuBody := choiceList(titles, m.cursor) + "\n\n" +
		mutedStyle.Width(menuInner).Render(m.section().description)
	return lipgloss.JoinHorizontal(lipgloss.Top,
		box("System", m.systemWithMascot(systemInner, systemRows), systemWidth, height, lipgloss.BrightBlack),
		" ",
		box("Menu", menuBody, menuWidth, height, accent),
	)
}

const (
	// menuColumnWidth is the menu box's width next to the mascot.
	menuColumnWidth = 24
	// minSystemWidth keeps the PC details from wrapping badly next to the mascot.
	minSystemWidth = 50
	// minStackedWidth is the narrowest the menu and System panel get when
	// they are stacked next to a wide mascot.
	minStackedWidth = 56
	// minBubbleColumn is the narrowest speech bubble above a mascot.
	minBubbleColumn = 34
)

// menuWithMascot is the main screen with the mascot, in whichever of two
// layouts fits: a tall, narrow mascot (the skull) gets a column beside the
// PC details, with its speech bubble under them; a wide, short one (the
// devil) goes on the right with its bubble above it, and the menu and PC
// details stack on the left. It returns false when neither fits.
func (m model) menuWithMascot(titles []string, width, height int) (string, bool) {
	art := m.mascot.art()
	if art == nil {
		return "", false
	}
	if layout, ok := m.mascotBesideDetails(titles, art, width, height); ok {
		return layout, true
	}
	return m.mascotBesideStack(titles, art, width, height)
}

// mascotBesideDetails is the menu on the left, the PC details in the middle
// with the speech bubble under them, and the mascot in a column on the right.
func (m model) mascotBesideDetails(titles []string, art *mascotArt, width, height int) (string, bool) {
	columnWidth := art.width + 2
	systemWidth := width - menuColumnWidth - 1 - columnWidth
	if systemWidth < minSystemWidth {
		return "", false
	}
	column, ok := m.mascotColumn(columnWidth, height, false)
	if !ok {
		return "", false
	}

	menuInner, _ := boxInner(menuColumnWidth, height)
	menuBody := choiceList(titles, m.cursor) + "\n\n" +
		mutedStyle.Width(menuInner).Render(m.section().description)

	systemInner, systemRows := boxInner(systemWidth, height)
	body := m.systemPanelBody(systemInner)
	// The bubble reaches the box's right edge, so its tail points across at
	// the mascot. It is left out when there is no room for it.
	bubble := m.mascotBubble(systemInner + 2)
	if lipgloss.Height(body)+1+len(bubble) <= systemRows {
		body += "\n\n" + strings.Join(bubble, "\n")
	}
	return lipgloss.JoinHorizontal(lipgloss.Top,
		box("Menu", menuBody, menuColumnWidth, height, accent),
		" ",
		box("System", body, systemWidth, height, lipgloss.BrightBlack),
		column,
	), true
}

// mascotBesideStack is the menu above the PC details on the left, and the
// mascot on the right with its speech bubble above it.
func (m model) mascotBesideStack(titles []string, art *mascotArt, width, height int) (string, bool) {
	columnWidth := max(art.width, minBubbleColumn) + 1
	leftWidth := width - columnWidth - 1
	if leftWidth < minStackedWidth {
		return "", false
	}
	column, ok := m.mascotColumn(columnWidth, height, true)
	if !ok {
		return "", false
	}

	// The menu box is sized for its longest description, so the System
	// panel below it does not jump as the selection moves.
	menuInner, _ := boxInner(leftWidth, height)
	descriptionLines := 0
	for _, item := range menuItems {
		descriptionLines = max(descriptionLines, len(wrapLines(item.description, menuInner)))
	}
	menuHeight := len(titles) + 1 + descriptionLines + boxFrameHeight + 2
	systemHeight := height - menuHeight
	systemInner, systemRows := boxInner(leftWidth, systemHeight)
	details := m.systemPanelBody(systemInner)
	if systemHeight < 6 || lipgloss.Height(details) > systemRows {
		return "", false // the PC details would be cut off
	}
	menuBody := choiceList(titles, m.cursor) + "\n\n" +
		mutedStyle.Width(menuInner).Render(m.section().description)
	left := box("Menu", menuBody, leftWidth, menuHeight, accent) + "\n" +
		box("System", details, leftWidth, systemHeight, lipgloss.BrightBlack)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, " ", column), true
}

// choiceList draws a list where the selected entry is highlighted and marked
// with ">", so it does not rely on color alone.
func choiceList(entries []string, selected int) string {
	lines := make([]string, 0, len(entries))
	for i, entry := range entries {
		if i == selected {
			lines = append(lines, selectedStyle.Render("> "+entry))
		} else {
			lines = append(lines, "  "+entry)
		}
	}
	return strings.Join(lines, "\n")
}

// renderSection shows an open section: its actions with the selected one's
// details, or the Logs, Updates, or "Coming soon" screen in one box.
func (m model) renderSection(width, height int) string {
	section := m.section()
	sectionActions := actions.InSection(section.id)
	if section.id == "mascot" {
		innerWidth, rows := boxInner(width, height)
		return box(section.title, m.mascotSectionBody(innerWidth, rows), width, height, accent)
	}
	if len(sectionActions) == 0 || section.id == "logs" || section.id == "updates" {
		innerWidth, _ := boxInner(width, height)
		return box(section.title, lipgloss.NewStyle().Width(innerWidth).Render(m.sectionBody()), width, height, accent)
	}

	layout := m.sectionLayout(width, height)
	listInner, listRows := boxInner(layout.listWidth, layout.listHeight)
	listLines, selectedLine := actionListLines(sectionActions, m.actionCursor)
	list := box("Actions", scrollArea(listLines, listInner, listRows, selectedLine-listRows+1),
		layout.listWidth, layout.listHeight, lipgloss.BrightBlack)

	chosen := sectionActions[m.actionCursor]
	detailInner, detailRows := boxInner(layout.detailWidth, layout.detailHeight)
	details := box(chosen.Name, scrollArea(m.actionDetailLines(chosen, detailInner), detailInner, detailRows, m.detailTop),
		layout.detailWidth, layout.detailHeight, accent)

	boxes := lipgloss.JoinHorizontal(lipgloss.Top, list, " ", details)
	if layout.stacked {
		boxes = list + "\n" + details
	}
	if layout.intro == "" {
		return boxes
	}
	return layout.intro + "\n\n" + boxes
}

// sectionLayout is where the parts of a section screen go.
type sectionLayout struct {
	intro                     string // the section's intro, wrapped, or ""
	stacked                   bool   // the list is above the details, not beside them
	listWidth, listHeight     int
	detailWidth, detailHeight int
}

// sectionLayout sizes the action list and the details box to fit the
// screen. Key handling uses it too, to know how far the details scroll.
func (m model) sectionLayout(width, height int) sectionLayout {
	var layout sectionLayout
	section := m.section()
	if section.intro != "" {
		layout.intro = lipgloss.NewStyle().Width(width).Render(section.intro)
		height -= lipgloss.Height(layout.intro) + 1
	}

	sectionActions := actions.InSection(section.id)
	listLines, _ := actionListLines(sectionActions, 0)
	longest := 0
	for _, line := range listLines {
		longest = max(longest, lipgloss.Width(line))
	}

	if width < sideBySideMinWidth {
		layout.stacked = true
		layout.listWidth, layout.detailWidth = width, width
		layout.listHeight = min(len(listLines)+boxFrameHeight+2, height/2)
		layout.detailHeight = height - layout.listHeight
		return layout
	}
	layout.listWidth = min(max(longest+boxFrameWidth+2, 30), width*2/5)
	layout.detailWidth = width - layout.listWidth - 1
	layout.listHeight, layout.detailHeight = height, height
	return layout
}

// actionListLines lists a section's actions under their group headings.
// It returns the lines and which line holds the selected action.
func actionListLines(sectionActions []actions.Action, selected int) (lines []string, selectedLine int) {
	group := ""
	for i, action := range sectionActions {
		if action.Group != group {
			if len(lines) > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, headingStyle.Render(strings.ToUpper(action.Group)))
			group = action.Group
		}
		line := "  " + action.Name
		if i == selected {
			line = selectedStyle.Render("> " + action.Name)
			selectedLine = len(lines)
		}
		if action.ChangesSystem {
			line += " " + lipgloss.NewStyle().Foreground(attention).Render("[changes]")
		}
		lines = append(lines, line)
	}
	return lines, selectedLine
}

// actionDetailLines explains the selected action: what kind it is, what it
// does, and what it runs, wrapped to width.
func (m model) actionDetailLines(action actions.Action, width int) []string {
	var lines []string
	lines = append(lines, wrapLines(tags(action), width)...)
	lines = append(lines, "")
	lines = append(lines, wrapLines(action.Description, width)...)
	if action.WebPages {
		return append(lines, m.pagesDetailLines(width)...)
	}
	if action.Monitor {
		lines = append(lines, monitorDetailLines(width)...)
		return append(lines, m.noticeLines(width)...)
	}
	if action.Link != "" {
		lines = append(lines, "", headingStyle.Render("WHAT IT OPENS"))
		for _, line := range wrapLines(action.Link, width) {
			lines = append(lines, commandStyle.Render(line))
		}
		return append(lines, m.noticeLines(width)...)
	}
	lines = append(lines, "", headingStyle.Render("WHAT IT RUNS"))

	usesLabel := false
	for i, step := range action.Steps {
		command := shortCommand(step.Command())
		if step.Label != "" {
			command = step.Label
			usesLabel = true
		}
		lines = append(lines, mutedStyle.Render(stepNumber(i))+step.Name)
		for _, line := range wrapLines(command, width-3) {
			lines = append(lines, "   "+commandStyle.Render(line))
		}
	}
	switch {
	case usesLabel && action.NeedsReview(platform.IsAdmin()):
		lines = append(lines, "", mutedStyle.Render("The full command is on the review screen (letter O), and saved in the log."))
	case usesLabel:
		lines = append(lines, "", mutedStyle.Render("The full command is saved in this session's log."))
	}
	return append(lines, m.noticeLines(width)...)
}

// noticeLines shows the latest notice, such as why an action did not start,
// under the selected action's details.
func (m model) noticeLines(width int) []string {
	if m.notice == "" {
		return nil
	}
	return append([]string{""}, wrapLines(titleStyle.Render(m.notice), width)...)
}

// stepNumber is a step's number with the space after it, such as "1  ".
func stepNumber(step int) string {
	return fmt.Sprintf("%-3d", step+1)
}

// sectionBody is the text of a section that has no actions: the Logs or
// Updates screen, or a "Coming soon" note.
func (m model) sectionBody() string {
	section := m.section()
	switch section.id {
	case "logs":
		return m.logsBody()
	case "updates":
		return m.updatesBody()
	}
	return section.description + "\n\n" +
		mutedStyle.Render("Coming soon. This part of FMOS has not been built yet.")
}

// logProblem explains why logs cannot be saved and what to do about it.
func logProblem(err error) string {
	reason := "the reason is unknown"
	if err != nil {
		reason = err.Error()
	}
	return "FMOS cannot save logs (" + reason + "). Check that your disk has free " +
		"space, then close FMOS and open it again."
}

// keyHints lists the keys that work on the screen showing.
func (m model) keyHints() []hint {
	back := hint{key: "esc", does: "back"}
	quit := hint{key: "q", does: "quit"}
	switch {
	case m.screen == taskScreen:
		return m.taskKeyHints()
	case m.screen == reviewScreen:
		return m.reviewKeyHints()
	case m.screen == pickScreen:
		return m.pickerKeyHints()
	case m.screen == pagesScreen:
		return m.pagesKeyHints()
	case m.screen == monitorScreen:
		return m.monitorKeyHints()
	case m.screen == sectionScreen && m.section().id == "logs" && m.logsAvailable():
		return m.logsKeyHints()
	case m.screen == sectionScreen && m.section().id == "updates" && m.updates.installing:
		return []hint{back, {does: "please wait for the update to finish before quitting"}}
	case m.screen == sectionScreen && m.section().id == "updates" && m.updatesButton() != "":
		return []hint{{key: "enter", does: m.updatesButton()}, back, quit}
	case m.screen == sectionScreen && m.section().id == "mascot":
		return []hint{{key: "↑↓", does: "move"}, {key: "enter", does: "choose"}, back, quit}
	case m.screen == sectionScreen && len(actions.InSection(m.section().id)) > 0:
		chosen := actions.InSection(m.section().id)[m.actionCursor]
		enter := hint{key: "enter", does: "run"}
		switch {
		case chosen.WebPages || chosen.Link != "":
			enter.does = "open"
		case chosen.NeedsReview(platform.IsAdmin()):
			enter.does = "review"
		case chosen.Monitor:
			enter.does = "start"
		}
		hints := []hint{{key: "↑↓", does: "move"}, enter}
		if m.detailScrolls() {
			hints = append(hints, hint{key: "pgup pgdn", does: "scroll details"})
		}
		return append(hints, back, quit)
	case m.screen == sectionScreen:
		return []hint{back, quit}
	default:
		return []hint{{key: "↑↓", does: "move"}, {key: "enter", does: "select"}, quit}
	}
}

// detailScrolls reports whether the selected action's details are taller
// than their box, and how far they can scroll.
func (m model) detailScrolls() bool {
	return m.detailMaxTop() > 0
}

// detailMaxTop is the furthest the details box can scroll down.
func (m model) detailMaxTop() int {
	sectionActions := actions.InSection(m.section().id)
	if len(sectionActions) == 0 {
		return 0
	}
	layout := m.sectionLayout(m.layoutWidth(), m.bodyHeightWithoutHints())
	innerWidth, rows := boxInner(layout.detailWidth, layout.detailHeight)
	lines := m.actionDetailLines(sectionActions[m.actionCursor], innerWidth)
	return max(len(lines)-rows, 0)
}

// bodyHeightWithoutHints is bodyHeight for code that the key hints depend
// on, assuming the hints take one line, so the two do not call each other.
func (m model) bodyHeightWithoutHints() int {
	used := headerHeight + 1
	if m.logErr != nil {
		used += lipgloss.Height(m.warning(m.layoutWidth()))
	}
	return max(m.height-used, 8)
}

// systemWithMascot is the System panel with the mascot under it, when there
// is room for it.
func (m model) systemWithMascot(width, rows int) string {
	body := m.systemPanelBody(width)
	if block := m.mascotBlock(width, rows-lipgloss.Height(body)-1); block != "" {
		body += "\n\n" + block
	}
	return body
}

// systemPanelBody shows the system details as label and value rows, fitted
// to the given width. Long values wrap inside their own column so the labels
// stay lined up.
func (m model) systemPanelBody(width int) string {
	if !m.infoLoaded {
		return mutedStyle.Render("Loading system info...")
	}

	var rows []row
	for _, field := range m.info.Fields() {
		value := field.Value
		if value == "" {
			value = mutedStyle.Render("Unknown")
		}
		rows = append(rows, row{field.Label + ":", value})
	}
	lines := []string{labeledRows(rows, labelWidth, width)}
	for _, problem := range m.info.Problems {
		lines = append(lines, "", mutedStyle.Width(width).Render(problem))
	}
	return strings.Join(lines, "\n")
}

// row is one label and its value, such as "CPU:" and the processor name.
type row struct{ label, value string }

// labeledRows draws label and value rows fitted to width. Long values wrap
// inside their own column so the labels stay lined up.
func labeledRows(rows []row, labelWidth, width int) string {
	labelStyle := lipgloss.NewStyle().Width(labelWidth)
	valueStyle := lipgloss.NewStyle().Width(max(width-labelWidth, 10))
	lines := make([]string, 0, len(rows))
	for _, r := range rows {
		lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Top,
			labelStyle.Render(r.label), valueStyle.Render(r.value)))
	}
	return strings.Join(lines, "\n")
}
