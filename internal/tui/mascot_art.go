package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// mascotArt is a mascot's picture. Every line is width columns wide. The
// eye row is drawn in code, so the eyes can glow and look around, and the
// gap line goes between the mouth and the jaw while the mascot talks.
type mascotArt struct {
	width  int
	top    []string                // above the eye row
	eyes   func(look int) []string // the eye row in pieces: art, eye, art, eye, art
	pupil  string                  // the character in each eye piece that glows red, or "" for the whole piece
	blink  string                  // what each pupil (or one-character eye) becomes while it blinks, or "" if it never blinks
	middle []string                // below the eye row, down to the mouth
	gap    string                  // the open mouth
	jaw    []string                // the lower jaw, which drops while talking

	// signature is the artist's initials or name, exactly as it appears in
	// the art. It is drawn in gray, and never removed.
	signature string
}

// height is the art's height with its mouth open, the tallest it gets.
func (a mascotArt) height() int {
	return len(a.top) + 1 + len(a.middle) + 1 + len(a.jaw)
}

// plainLines is the art with its mouth closed and its eyes looking ahead,
// without colour.
func (a mascotArt) plainLines() []string {
	var lines []string
	lines = append(lines, a.top...)
	lines = append(lines, strings.Join(a.eyes(0), ""))
	lines = append(lines, a.middle...)
	return append(lines, a.jaw...)
}

// lines draws the art in colour. look is -1, 0, or 1 for where its eyes
// point; open drops its jaw by one line; blinking shuts its eyes, if it
// blinks. It always returns height() lines, so the layout does not jump
// while the mascot talks.
func (a mascotArt) lines(look int, open, blinking bool) []string {
	bone := lipgloss.NewStyle().Foreground(lipgloss.BrightWhite)
	eye := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.BrightRed)
	draw := func(line string) string {
		if a.signature != "" && strings.Contains(line, a.signature) {
			before, after, _ := strings.Cut(line, a.signature)
			return bone.Render(before) + mutedStyle.Render(a.signature) + bone.Render(after)
		}
		return bone.Render(line)
	}

	var lines []string
	for _, line := range a.top {
		lines = append(lines, draw(line))
	}
	eyeRow := ""
	for i, piece := range a.eyes(look) {
		switch {
		case i%2 == 1 && blinking && a.blink != "":
			// The eye shuts where it was looking. Shut eyes do not glow.
			closed := a.blink
			if a.pupil != "" {
				closed = strings.Replace(piece, a.pupil, a.blink, 1)
			}
			eyeRow += bone.Render(closed)
		case i%2 == 1 && a.pupil == "":
			eyeRow += eye.Render(piece)
		case i%2 == 1:
			eyeRow += strings.Replace(piece, a.pupil, eye.Render(a.pupil), 1)
		default:
			eyeRow += bone.Render(piece)
		}
	}
	lines = append(lines, eyeRow)
	for _, line := range a.middle {
		lines = append(lines, draw(line))
	}
	if open {
		lines = append(lines, draw(a.gap))
	}
	for _, line := range a.jaw {
		lines = append(lines, draw(line))
	}
	for len(lines) < a.height() {
		lines = append(lines, strings.Repeat(" ", a.width))
	}
	return lines
}

// skullArt is "Skull" by Daniel C Au (dcau) from the ASCII Art Archive,
// with its anatomy labels taken off. The archive asks that artists'
// initials stay on their work, so it carries his signature.
var skullArt = mascotArt{
	width:     33,
	signature: "-dcau",
	pupil:     "o",
	blink:     "-",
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
		"            ^~~~^~~~^     -dcau  ",
	},
}

// devilArt is an untitled devil by an unknown artist who signed it "eViL",
// from the ASCII Art Archive (mythology/devils). The signature stays on the art.
var devilArt = mascotArt{
	width:     60,
	signature: "eViL",
	pupil:     "", // its eyes are one character each, and change with its mood
	blink:     "-",
	top: []string{
		"                            ,-.                             ",
		"       ___,---.__          /'|`\\          __,---,___        ",
		"    ,-'    \\`    `-.____,-'  |  `-.____,-'    //    `-.     ",
		"  ,'        |           ~'\\     /`~           |        `.   ",
		" /      ___//              `. ,'          ,  , \\___      \\  ",
		"|    ,-'   `-.__   _         |        ,    __,-'   `-.    | ",
		"|   /          /\\_  `   .    |    ,      _/\\          \\   | ",
		"\\  |           \\ \\`-.___ \\   |   / ___,-'/ /           |  / ",
	},
	// Its eyes sit in the gaps inside its eye sockets. They glow and change
	// instead of moving: a grin (^ ^) looking ahead, and arrows (< < or > >)
	// when it looks to the side. Now and then it blinks (- -).
	eyes: func(look int) []string {
		eye := []string{"<", "^", ">"}[look+1]
		return []string{" \\  \\           | `._ ", eye, " `\\\\  |  //' ", eye, " _,' |           /  /  "}
	},
	middle: []string{
		"  `-.\\         /'  _ `---'' , . ``---' _  `\\         /,-'   ",
		"     ``       /     \\    ,='/ \\`=.    /     \\       ''      ",
		"             |__   /|\\_,--.,-.--,--._/|\\   __|              ",
		"             /  `./  \\\\`\\ |  |  | /,//' \\,'  \\              ",
		"eViL        /   /     ||--+--|--+-/-|     \\   \\             ",
	},
	gap: "           |   |                           |   |            ",
	jaw: []string{
		"           |   |     /'\\_\\_\\ | /_/_/`\\     |   |            ",
		"            \\   \\__, \\_     `~'     _/ .__/   /             ",
		"             `-._,-'   `-._______,-'   `-._,-'              ",
	},
}

// cowArt was drawn for FMOS.
var cowArt = mascotArt{
	width: 32,
	pupil: "o",
	blink: "-",
	top: []string{
		"   (\\                     /)    ",
		"    \\\\    ___________    //     ",
		"     \\\\.-'           '-.//      ",
		" .--. /                 \\ .--.  ",
		"(    |                   |    ) ",
		" '--'|   .--.     .--.   |'--'  ",
	},
	eyes: func(look int) []string {
		left := []string{"o   ", " o  ", "   o"}[look+1]
		right := []string{"o   ", "  o ", "   o"}[look+1]
		return []string{"     |  (", left, ")   (", right, ")  |      "}
	},
	middle: []string{
		"     |   '--'     '--'   |      ",
		"     |    @@        @    |      ",
		"      \\  .-----------.  /       ",
		"       |/   ()   ()   \\|        ",
	},
	gap: "       |               |        ",
	jaw: []string{
		"       |\\             /|        ",
		"        \\'-----------'/         ",
		"         '-----------'          ",
	},
}
