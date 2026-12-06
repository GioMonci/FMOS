package tui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/GioMonci/FMOS/internal/settings"
)

// The mascot keeps the user company under the System panel on the main
// screen. It is decoration only: it never says anything that is not also
// on screen somewhere else, and FMOS hides it when there is no room.

// mascotChoice is a mascot the user can pick on the Mascot screen.
type mascotChoice struct {
	id          string // saved in the settings file; never rename it
	name        string
	description string
	credit      string     // who made the art and where it is from, or ""
	art         *mascotArt // nil for None
}

const defaultMascot = "skull"

var mascotChoices = []mascotChoice{
	{
		id:          "skull",
		name:        "Skull",
		description: "A friendly skull that shares PC tips and tells you how your scans went.",
		credit: "\"Skull\" by Daniel C Au, from the ASCII Art Archive:\n" +
			"https://www.asciiart.eu/mythology/skeletons",
		art: &skullArt,
	},
	{
		id:          "devil",
		name:        "Devil",
		description: "A grinning devil with glowing eyes. It needs a wide window.",
		credit: "Untitled, by an unknown artist who signed it eViL, from the\n" +
			"ASCII Art Archive: https://www.asciiart.eu/mythology/devils",
		art: &devilArt,
	},
	{
		id:          "cow",
		name:        "Cow",
		description: "A calm cow that keeps an eye on things.",
		credit:      "Drawn for FMOS.",
		art:         &cowArt,
	},
	{id: "none", name: "None", description: "No mascot. The main screen shows only your PC's details."},
}

// mascotState is what the mascot is doing right now.
type mascotState struct {
	id       string // the chosen mascot, or "none"
	message  string // what it is saying
	shown    int    // how many letters of the message are showing so far
	frame    int    // counts ticks, for movement
	idle     int    // ticks since the message finished appearing
	nextTip  int    // which tip it says next
	saveNote string // the result of saving a new choice, shown on the Mascot screen
}

// mascotTickMsg moves the mascot along by one step.
type mascotTickMsg struct{}

const (
	mascotTick = 100 * time.Millisecond
	// mascotSlowTick is used when the mascot is not on screen, so FMOS does
	// almost no work for it. It still redraws the screen every second, which
	// keeps the clock in the header current.
	mascotSlowTick = time.Second
	// tipEvery is how many ticks a finished message stays before the next tip.
	tipEvery = 100 // about 10 seconds
)

func tickMascot(every time.Duration) tea.Cmd {
	return tea.Tick(every, func(time.Time) tea.Msg { return mascotTickMsg{} })
}

// loadMascot reads the saved mascot choice, using the default when nothing
// valid is saved.
func loadMascot(saved settings.Settings) mascotState {
	state := mascotState{id: defaultMascot,
		message: "Hi! Pick something from the menu, and I'll explain what it does before anything runs."}
	if validMascot(saved.Mascot) {
		state.id = saved.Mascot
	}
	return state
}

// mascotIndex is where a mascot is in mascotChoices.
func mascotIndex(id string) int {
	for i, choice := range mascotChoices {
		if choice.id == id {
			return i
		}
	}
	return 0
}

func validMascot(id string) bool {
	for _, choice := range mascotChoices {
		if choice.id == id {
			return true
		}
	}
	return false
}

// updateMascot moves the mascot along: letters appear a few at a time while
// it talks, and after a while it shares the next tip.
func (m model) updateMascot() (tea.Model, tea.Cmd) {
	if m.intro != nil {
		return m, tickMascot(mascotTick) // it starts talking once the intro ends
	}
	if m.screen != menuScreen || m.mascot.id == "none" {
		return m, tickMascot(mascotSlowTick)
	}
	mascot := &m.mascot
	mascot.frame++
	if mascot.talking() {
		mascot.shown += 3 // about 30 letters a second
		return m, tickMascot(mascotTick)
	}
	mascot.idle++
	if mascot.idle >= tipEvery {
		mascot.say(mascotTips[mascot.nextTip%len(mascotTips)])
		mascot.nextTip++
	}
	return m, tickMascot(mascotTick)
}

// say starts a new message, which appears a few letters at a time.
func (s *mascotState) say(message string) {
	s.message = message
	s.shown = 0
	s.idle = 0
}

// talking reports whether the message is still appearing.
func (s *mascotState) talking() bool {
	return s.shown < len([]rune(s.message))
}

// mascotTips are short, plain-English tips the mascot shares while idle.
var mascotTips = []string{
	"Restart your PC once in a while. It fixes more than you'd think.",
	"Windows acting strange? \"Scan Windows for damage\" checks it and changes nothing.",
	"Back up your important files. Future you will be grateful.",
	"Keep some space free on drive C:. Windows needs room to update.",
	"Slow PC or missing files? \"Check drive health\" takes a few seconds.",
	"Nothing that changes your PC runs until you press Y.",
	"Logs > Open logs folder shows everything FMOS has run.",
	"Install Windows updates. Most of them fix security holes.",
	"A pop-up says your PC is infected and gives a phone number? It's a scam. Close the tab.",
	"Never install a \"PC cleaner\" from an ad.",
	"Dust makes a PC hot and loud. Cleaning the fans helps.",
	"Only press Yes on an Administrator prompt when you started what asked for it.",
}

// art is the chosen mascot's picture, or nil when there is no mascot.
func (s mascotState) art() *mascotArt {
	for _, choice := range mascotChoices {
		if choice.id == s.id {
			return choice.art
		}
	}
	return nil
}

// mascotLook and mascotOpen are where the mascot's eyes point and whether
// its mouth is open in the current frame.
func (s mascotState) look() int  { return []int{0, -1, 0, 1}[(s.frame/30)%4] }
func (s mascotState) open() bool { return s.talking() && s.frame%2 == 0 }

// blinking reports whether the mascot's eyes are shut in the current frame:
// two short blinks every 11 seconds, unevenly spaced so they look natural.
func (s mascotState) blinking() bool {
	at := s.frame % 110
	return at == 38 || at == 39 || at == 95 || at == 96
}

// mascotColumn draws the mascot in a column width columns wide and rows
// lines tall, centred from top to bottom, with the speech bubble above it
// when withBubble is true. It returns false when it does not fit.
func (m model) mascotColumn(width, rows int, withBubble bool) (string, bool) {
	art := m.mascot.art()
	if art == nil || art.width+1 > width {
		return "", false
	}
	var bubble []string
	if withBubble {
		bubble = speechBubble(m.mascot.message, m.mascot.shown, width-1, tailDown)
	}
	if len(bubble)+art.height() > rows {
		return "", false
	}

	lines := make([]string, (rows-len(bubble)-art.height())/2)
	for _, line := range bubble {
		lines = append(lines, " "+line)
	}
	indent := strings.Repeat(" ", 1+(width-1-art.width)/2)
	for _, line := range art.lines(m.mascot.look(), m.mascot.open(), m.mascot.blinking()) {
		lines = append(lines, indent+line)
	}
	return lipgloss.NewStyle().Width(width).Render(strings.Join(lines, "\n")), true
}

// mascotBubble is what the mascot is saying, for under the PC details, with
// its tail pointing right at the mascot's column. It is width columns wide.
func (m model) mascotBubble(width int) []string {
	return speechBubble(m.mascot.message, m.mascot.shown, width, tailRight)
}

// mascotBlock is the mascot for windows too small to show it: only the
// speech bubble, with a tip on how to see the mascot, under the System
// panel. It returns "" when even that does not fit in rows lines.
func (m model) mascotBlock(width, rows int) string {
	if m.mascot.id == "none" {
		return ""
	}
	lines := speechBubble(m.mascot.message, m.mascot.shown, min(width, 50), tailNone)
	lines = append(lines, mutedStyle.Width(min(width, 50)).Render(
		"Make the window bigger, or press Ctrl and - to zoom out, to see the mascot."))
	if lipgloss.Height(strings.Join(lines, "\n")) > rows {
		return ""
	}
	return strings.Join(lines, "\n")
}

// bubbleTail is where a speech bubble's tail points.
type bubbleTail int

const (
	tailNone  bubbleTail = iota
	tailRight            // from the right edge, at the mascot beside it
	tailDown             // from the bottom edge, down at the mascot below
)

// speechBubble draws the message in a box width columns wide, wrapped to
// fit. Only the first shown letters are visible, but the box is sized for
// the whole message so it does not grow while the mascot talks. A tail on
// the right takes the last three columns; a tail down adds a line.
func speechBubble(message string, shown, width int, tail bubbleTail) []string {
	boxWidth := width
	if tail == tailRight {
		boxWidth = width - 3
	}
	textWidth := boxWidth - 4 // two borders and two spaces
	wrapped := wrapLines(message, textWidth)
	border := mutedStyle
	text := lipgloss.NewStyle().Foreground(lipgloss.BrightWhite)

	pad := ""
	if tail == tailRight {
		pad = "   "
	}
	lines := []string{border.Render("┌"+strings.Repeat("─", textWidth+2)+"┐") + pad}
	left := 0
	for i, line := range wrapped {
		line = strings.TrimRight(line, " ")
		runes := []rune(line)
		visible := string(runes[:min(max(shown-left, 0), len(runes))])
		left += len(runes) + 1 // the space or line break that wrapping removed
		edge := border.Render(" │") + pad
		if i == 0 && tail == tailRight {
			edge = border.Render(" ├───")
		}
		lines = append(lines, border.Render("│ ")+text.Render(visible)+
			strings.Repeat(" ", textWidth-lipgloss.Width(visible))+edge)
	}
	if tail != tailDown {
		return append(lines, border.Render("└"+strings.Repeat("─", textWidth+2)+"┘")+pad)
	}
	at := boxWidth / 2
	bottom := "└" + strings.Repeat("─", at-1) + "┬" + strings.Repeat("─", boxWidth-at-2) + "┘"
	return append(lines, border.Render(bottom), border.Render(strings.Repeat(" ", at)+"│"))
}

// mascotSectionBody is the Mascot screen, fitted to width columns and rows
// lines: the choices, what the selected one is and who made it, and a still
// picture of it on the right when there is room.
func (m model) mascotSectionBody(width, rows int) string {
	names := make([]string, 0, len(mascotChoices)+1)
	for _, choice := range mascotChoices {
		name := choice.name
		if choice.id == m.mascot.id {
			name += " (in use)"
		}
		names = append(names, name)
	}
	introSwitch := "Intro animation: On"
	if m.skipIntro {
		introSwitch = "Intro animation: Off"
	}
	names = append(names, introSwitch)

	var chosen mascotChoice
	if m.actionCursor < len(mascotChoices) {
		chosen = mascotChoices[m.actionCursor]
	} else {
		action := "turn it off"
		if m.skipIntro {
			action = "turn it on"
		}
		chosen.description = "A short animation when FMOS opens. Any key skips it. " +
			"Press Enter to " + action + "."
	}
	text := "Pick who keeps you company on the main screen.\n\n" +
		choiceList(names, m.actionCursor) + "\n\n" + chosen.description
	if chosen.credit != "" {
		text += "\n\n" + chosen.credit
	}
	text += "\n\n" + mutedStyle.Render("Make the terminal window larger to see the full mascot.")
	if m.mascot.saveNote != "" {
		text += "\n\n" + mutedStyle.Render(m.mascot.saveNote)
	}

	const gap = 4
	art := chosen.art
	if art == nil || width-art.width-gap < 30 || art.height()-1 > rows {
		return lipgloss.NewStyle().Width(width).Render(text)
	}
	picture := strings.Join(art.lines(0, false, false)[:art.height()-1], "\n")
	return lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(width-art.width-gap).Render(text),
		strings.Repeat(" ", gap),
		picture,
	)
}

// chooseMascot switches to the selected mascot and saves the choice.
func (m model) chooseMascot() model {
	if m.actionCursor == len(mascotChoices) {
		return m.toggleIntro()
	}
	choice := mascotChoices[m.actionCursor]
	m.mascot.id = choice.id
	saved, _ := settings.Load() // keep any other saved choices; a damaged file is replaced
	saved.Mascot = choice.id
	if err := settings.Save(saved); err != nil {
		m.mascot.saveNote = "Using " + choice.name + " for now, but FMOS could not save the " +
			"choice for next time: " + err.Error()
		return m
	}
	m.mascot.saveNote = "Saved. FMOS will remember this next time."
	return m
}

// toggleIntro turns the opening animation on or off, and saves the choice.
func (m model) toggleIntro() model {
	m.skipIntro = !m.skipIntro
	state := "on"
	if m.skipIntro {
		state = "off"
	}
	saved, _ := settings.Load() // keep any other saved choices; a damaged file is replaced
	saved.SkipIntro = m.skipIntro
	if err := settings.Save(saved); err != nil {
		m.mascot.saveNote = "The intro is " + state + " for now, but FMOS could not save the " +
			"choice for next time: " + err.Error()
		return m
	}
	m.mascot.saveNote = "Saved. The intro is " + state + "."
	return m
}
