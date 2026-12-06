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
	credit      string // who made the art and where it is from, or ""
}

const defaultMascot = "skull"

var mascotChoices = []mascotChoice{
	{
		id:          "skull",
		name:        "Skull",
		description: "A friendly skull that shares PC tips and tells you how your scans went.",
		credit: "\"Skull\" by Daniel C Au, from the ASCII Art Archive:\n" +
			"https://www.asciiart.eu/mythology/skeletons",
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
	tipEvery = 180 // about 18 seconds
)

func tickMascot(every time.Duration) tea.Cmd {
	return tea.Tick(every, func(time.Time) tea.Msg { return mascotTickMsg{} })
}

// loadMascot reads the saved mascot choice, using the default when nothing
// valid is saved.
func loadMascot() mascotState {
	state := mascotState{id: defaultMascot,
		message: "Hi! Pick something from the menu, and I'll explain what it does before anything runs."}
	saved, err := settings.Load()
	if err == nil && validMascot(saved.Mascot) {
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

// skullArt is a skull picture. Every line is width columns wide. The
// eye row is drawn in code, so the eyes can look around, and the gap line
// goes between the upper teeth and the jaw while the skull talks.
type skullArt struct {
	width  int
	top    []string                // above the eye row
	eyes   func(look int) []string // the eye row in pieces: bone, eye, bone, eye, bone
	middle []string                // below the eye row, down to the upper teeth
	gap    string                  // the open mouth
	jaw    []string                // the lower jaw, which drops while talking

	signature string // the artist's initials, shown beside the chin
}

// height is the art's height with its mouth open, the tallest it gets.
func (a skullArt) height() int {
	return len(a.top) + 1 + len(a.middle) + 1 + len(a.jaw)
}

// fullSkull is a skull by Daniel C. Au (dcau) from an ASCII art archive,
// with its anatomy labels taken off. The archive asks that artists'
// initials stay on their work, so it carries his signature.
var fullSkull = skullArt{
	width:     33,
	signature: "-dcau",
	top: []string{
		"          _,.---,---.,_          ",
		"      ,;~'             '~;,      ",
		"    ,;                     ;,    ",
		"   ;                         ;   ",
		"  ,'                         ',  ",
		" ,;                           ;, ",
		" ; ;      .           .      ; | ",
		" | ;   ______       ______   ; | ",
		" |  '/~\"     ~\" . \"~     \"~\\'  | ",
		" |  ~  ,-~~~^~, | ,~^~~~-,  ~  | ",
	},
	eyes: func(look int) []string {
		left := []string{"  o     ", "    o   ", "      o "}[look+1]
		right := []string{" o      ", "   o    ", "     o  "}[look+1]
		return []string{"  |   |", left, "}:{", right, "|   |  "}
	},
	middle: []string{
		"  |   l       / | \\       !   |  ",
		"  .~  (__,.--\" .^. \"--.,__)  ~.  ",
		"  |    ----;' / | \\ `;----    |  ",
		"   \\__.       \\/^\\/       .__/   ",
		"    V| \\                 / |V    ",
		"     | |T~\\___!___!___/~T| |     ",
		"     | |`IIII_I_I_I_IIII'| |     ",
	},
	gap: "     | |                 | |     ",
	jaw: []string{
		"     |  \\,III I I I III,/  |     ",
		"      \\   `~~~~~~~~~~'    /      ",
		"        \\   .       .   /        ",
		"          \\.    ^    ./          ",
		"            ^~~~^~~~^            ",
	},
}

// lines draws the skull in colour. look is -1, 0, or 1 for where its eyes
// point; open drops its jaw by one line. It always returns height() lines,
// so the layout does not jump while the skull talks.
func (a skullArt) lines(look int, open bool) []string {
	bone := lipgloss.NewStyle().Foreground(lipgloss.BrightWhite)
	eye := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.BrightRed)

	var lines []string
	for _, line := range a.top {
		lines = append(lines, bone.Render(line))
	}
	pieces := a.eyes(look)
	eyeRow := ""
	for i, piece := range pieces {
		if i%2 == 1 {
			piece = strings.Replace(piece, "o", eye.Render("o"), 1)
		} else {
			piece = bone.Render(piece)
		}
		eyeRow += piece
	}
	lines = append(lines, eyeRow)
	for _, line := range a.middle {
		lines = append(lines, bone.Render(line))
	}
	if open {
		lines = append(lines, bone.Render(a.gap))
	}
	for i, line := range a.jaw {
		if i == len(a.jaw)-1 && a.signature != "" {
			cut := a.width - len(a.signature) - 2
			lines = append(lines, bone.Render(line[:cut])+mutedStyle.Render(a.signature)+"  ")
			continue
		}
		lines = append(lines, bone.Render(line))
	}
	for len(lines) < a.height() {
		lines = append(lines, strings.Repeat(" ", a.width))
	}
	return lines
}

// mascotColumnWidth is the width of the main screen's mascot column: the
// skull and a column of space on each side.
const mascotColumnWidth = 35

// mascotColumn draws the skull for its own column on the right of the main
// screen. It returns false when the skull is taller than rows.
func (m model) mascotColumn(rows int) (string, bool) {
	mascot := m.mascot
	art := fullSkull
	if mascot.id == "none" || art.height() > rows {
		return "", false
	}
	look := []int{0, -1, 0, 1}[(mascot.frame/30)%4]
	open := mascot.talking() && mascot.frame%2 == 0
	// Centred from top to bottom when the window is taller than the skull.
	lines := make([]string, (rows-art.height())/2)
	for _, line := range art.lines(look, open) {
		lines = append(lines, " "+line)
	}
	return lipgloss.NewStyle().Width(mascotColumnWidth).Render(strings.Join(lines, "\n")), true
}

// mascotBubble is what the skull is saying, for under the PC details, with
// its tail pointing right at the skull's column. It is width columns wide.
func (m model) mascotBubble(width int) []string {
	return speechBubble(m.mascot.message, m.mascot.shown, width, tailRight)
}

// mascotBlock is the mascot for windows too small for its column: only the
// speech bubble, with a tip on how to see the skull, under the System
// panel. It returns "" when even that does not fit in rows lines.
func (m model) mascotBlock(width, rows int) string {
	mascot := m.mascot
	if mascot.id == "none" {
		return ""
	}
	lines := speechBubble(mascot.message, mascot.shown, min(width, 50), tailNone)
	lines = append(lines, mutedStyle.Width(min(width, 50)).Render(
		"Make the window bigger, or press Ctrl and - to zoom out, to see the skull."))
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
)

// speechBubble draws the message in a box width columns wide, wrapped to
// fit. Only the first shown letters are visible, but the box is sized for
// the whole message so it does not grow while the mascot talks. A tail on
// the right takes the last three columns.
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
	return append(lines, border.Render("└"+strings.Repeat("─", textWidth+2)+"┘")+pad)
}

// mascotSectionBody is the Mascot screen, fitted to width columns and rows
// lines: the choices, what the selected one is and who made it, and a still
// picture of it on the right when there is room.
func (m model) mascotSectionBody(width, rows int) string {
	names := make([]string, 0, len(mascotChoices))
	for _, choice := range mascotChoices {
		name := choice.name
		if choice.id == m.mascot.id {
			name += " (in use)"
		}
		names = append(names, name)
	}
	chosen := mascotChoices[m.actionCursor]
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
	art := fullSkull
	textWidth := width - art.width - gap
	if chosen.id != "skull" || textWidth < 30 || art.height()-1 > rows {
		return lipgloss.NewStyle().Width(width).Render(text)
	}
	picture := strings.Join(art.lines(0, false)[:art.height()-1], "\n")
	return lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(textWidth).Render(text),
		strings.Repeat(" ", gap),
		picture,
	)
}

// chooseMascot switches to the selected mascot and saves the choice.
func (m model) chooseMascot() model {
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
