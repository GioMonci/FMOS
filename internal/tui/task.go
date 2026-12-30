package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/GioMonci/FMOS/internal/actions"
	"github.com/GioMonci/FMOS/internal/platform"
	"github.com/GioMonci/FMOS/internal/runner"
)

// task is an action that is running or has finished.
type task struct {
	action  actions.Action
	started time.Time
	now     time.Time          // refreshed every second while running
	lines   []string           // output so far, from every step
	events  chan tea.Msg       // progress from the background run
	stop    context.CancelFunc // stops a read-only action early
	step    int                // index of the step running, or the last one that ran
	results []runner.Result    // one for each step that ran, in order
	done    bool               // true once every step that will run has ended
	showRaw bool               // show the programs' output under a finished result
	top     int                // first line shown in the output or result box
	follow  bool               // keep the newest output in view as it arrives
	notice  string             // short message, such as "Stopping..."
}

// Messages from a running task.
type (
	outputLineMsg struct {
		text         string
		replacesLast bool // the program redrew its last line, such as a progress bar
	}
	stepStartedMsg int           // index of the step that started
	stepDoneMsg    runner.Result // how the step that was running ended
	taskDoneMsg    struct{}      // no more steps will run
	tickMsg        time.Time
)

// stillWorkingAfter is how long a read-only action runs before FMOS says that
// some checks take several minutes, so a slow scan does not look stuck.
const stillWorkingAfter = 10 * time.Second

// startAction checks that an action may run, then runs its steps in the
// background, one after another, and switches to its screen.
func (m model) startAction(action actions.Action) (tea.Model, tea.Cmd) {
	if action.ChangesSystem && !m.logsAvailable() {
		m.notice = "This action changes your system, so FMOS only runs it while " +
			"it can save a log. " + logProblem(m.logErr)
		return m, nil
	}
	if action.NeedsAdmin && !platform.IsAdmin() {
		// Normally the review screen handles this first. This is a safety net,
		// so the text works on every system.
		m.notice = "This action needs administrator permissions, and FMOS does " +
			"not have them, so nothing was run."
		return m, nil
	}

	runCtx, stop := context.WithCancel(context.Background())
	if action.ChangesSystem {
		runCtx = context.Background() // never cut off a repair halfway
	}
	t := &task{
		action:  action,
		started: time.Now(),
		now:     time.Now(),
		events:  make(chan tea.Msg, 100),
		stop:    stop,
		follow:  true,
	}
	go func() {
		defer stop()
		for i, step := range action.Steps {
			t.events <- stepStartedMsg(i)
			result := runner.Run(runCtx, step.Command(), func(line string, replacesLast bool) {
				t.events <- outputLineMsg{text: line, replacesLast: replacesLast}
			})
			if step.Explain != nil && result.Outcome == runner.Finished {
				// The explanation joins the output, so it is in the log too.
				for _, line := range step.Explain(result.Output) {
					result.Output = append(result.Output, line)
					t.events <- outputLineMsg{text: line}
				}
			}
			t.events <- stepDoneMsg(result)
			if !action.ContinueAfter(step, result) {
				break
			}
		}
		t.events <- taskDoneMsg{}
	}()

	m.task = t
	m.screen = taskScreen
	m.notice = ""
	return m, tea.Batch(waitForTaskEvent(t.events), tickEverySecond())
}

// waitForTaskEvent waits for the next message from the running task.
func waitForTaskEvent(events <-chan tea.Msg) tea.Cmd {
	return func() tea.Msg { return <-events }
}

// tickEverySecond refreshes the elapsed time while a task runs.
func tickEverySecond() tea.Cmd {
	return tea.Tick(time.Second, func(now time.Time) tea.Msg { return tickMsg(now) })
}

// updateTask handles output, the elapsed-time tick, and each step's result.
func (m model) updateTask(msg tea.Msg) (tea.Model, tea.Cmd) {
	t := m.task
	if t == nil {
		return m, nil
	}
	switch msg := msg.(type) {
	case stepStartedMsg:
		t.step = int(msg)
		if len(t.action.Steps) > 1 {
			if len(t.lines) > 0 {
				t.lines = append(t.lines, "")
			}
			t.lines = append(t.lines, "== "+t.stepTitle(t.step)+" ==")
		}
		return m, waitForTaskEvent(t.events)
	case outputLineMsg:
		if msg.replacesLast && len(t.lines) > 0 {
			t.lines[len(t.lines)-1] = msg.text
		} else {
			t.lines = append(t.lines, msg.text)
		}
		return m, waitForTaskEvent(t.events)
	case stepDoneMsg:
		result := runner.Result(msg)
		t.results = append(t.results, result)
		if m.log != nil {
			if err := m.log.LogStep(t.action, t.step, result); err != nil {
				m.logErr = err
			}
		}
		return m, waitForTaskEvent(t.events)
	case taskDoneMsg:
		t.done = true
		t.notice = ""
		if t.hidesOutput() {
			t.top, t.follow = 0, false // show the result from its first line
		}
		m.mascot.say(t.mascotReaction())
		m = m.logSkippedSteps()
	case tickMsg:
		if !t.done {
			t.now = time.Time(msg)
			return m, tickEverySecond()
		}
	}
	return m, nil
}

// logSkippedSteps records the steps that did not run, and why.
func (m model) logSkippedSteps() model {
	t := m.task
	if m.log == nil {
		return m
	}
	for i := len(t.results); i < len(t.action.Steps); i++ {
		if err := m.log.LogSkipped(t.action, i, t.skipReason()); err != nil {
			m.logErr = err
		}
	}
	return m
}

// skipReason explains why the steps after the last one that ran did not run.
func (t *task) skipReason() string {
	if len(t.results) > 0 && t.results[len(t.results)-1].Outcome == runner.Stopped {
		return "you stopped it before this step."
	}
	return "an earlier step did not succeed, and this step depends on it."
}

// stepTitle names a step for the screen, such as "Step 2 of 3: DISM full scan".
func (t *task) stepTitle(step int) string {
	return fmt.Sprintf("Step %d of %d: %s", step+1, len(t.action.Steps), t.action.Steps[step].Name)
}

// handleTaskKey handles keys on the task screen. While an action runs, FMOS
// stays on this screen so every run finishes and is logged. Read-only actions
// can be stopped with Esc; system-changing ones cannot. The output can be
// scrolled at any time.
func (m model) handleTaskKey(key string) (tea.Model, tea.Cmd) {
	t := m.task
	if m.scrollTask(key) {
		return m, nil
	}
	if !t.done {
		switch {
		case t.action.ChangesSystem && (key == "esc" || key == "q" || key == "ctrl+c"):
			t.notice = "Please wait. Stopping this halfway could leave your system in a worse state."
		case key == "esc":
			t.stop()
			t.notice = "Stopping..."
		case key == "q" || key == "ctrl+c":
			t.notice = "Press Esc to stop it before quitting."
		}
		return m, nil
	}

	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = sectionScreen
	case "o", "O":
		if t.action.HasFindings() {
			t.showRaw = !t.showRaw
			t.top, t.follow = 0, !t.hidesOutput()
		}
	}
	return m, nil
}

// scrollTask scrolls the output or result box. It reports whether the key
// was a scrolling key. Scrolling to the bottom of the output follows new
// output again.
func (m model) scrollTask(key string) bool {
	t := m.task
	total, rows := m.taskMainSize()
	maxTop := max(total-rows, 0)
	top := t.top
	if t.follow {
		top = maxTop
	}
	switch key {
	case "up", "k", "w":
		top--
	case "down", "j", "s":
		top++
	case "pgup":
		top -= rows
	case "pgdown":
		top += rows
	case "home":
		top = 0
	case "end":
		top = maxTop
	default:
		return false
	}
	t.top = max(min(top, maxTop), 0)
	t.follow = t.top == maxTop && !t.hidesOutput()
	return true
}

// taskLayout is where the step list and the output or result box go.
type taskLayout struct {
	stacked                 bool // the step list is above the output, not beside it
	stepsWidth, stepsHeight int
	mainWidth, mainHeight   int
}

// taskLayout sizes the step list and the output box to fit the screen.
func (m model) taskLayout(width, height int) taskLayout {
	steps := m.task.action.Steps
	longest := 0
	for _, step := range steps {
		longest = max(longest, lipgloss.Width(step.Name))
	}
	if width < sideBySideMinWidth {
		textWidth, _ := boxInner(width, height)
		stepsLines := len(m.stepListLines(textWidth, true))
		stepsHeight := min(stepsLines+boxFrameHeight+2, height/2)
		return taskLayout{true, width, stepsHeight, width, height - stepsHeight}
	}
	stepsWidth := min(max(longest+5+boxFrameWidth+2, 32), width*2/5)
	return taskLayout{false, stepsWidth, height, width - stepsWidth - 1, height}
}

// taskMainSize returns how many lines the output or result box holds, and
// how many fit on screen.
func (m model) taskMainSize() (total, rows int) {
	layout := m.taskLayout(m.layoutWidth(), m.bodyHeightWithoutHints())
	innerWidth, rows := boxInner(layout.mainWidth, layout.mainHeight)
	return len(m.taskMainLines(innerWidth)), rows
}

// renderTask draws a running or finished action: its steps on the left, and
// the programs' output (or, once finished, the result) on the right.
func (m model) renderTask(width, height int) string {
	t := m.task
	layout := m.taskLayout(width, height)

	stepsInner, stepsRows := boxInner(layout.stepsWidth, layout.stepsHeight)
	steps := box("Steps", scrollArea(m.stepListLines(stepsInner, layout.stacked), stepsInner, stepsRows, 0),
		layout.stepsWidth, layout.stepsHeight, lipgloss.BrightBlack)

	mainInner, mainRows := boxInner(layout.mainWidth, layout.mainHeight)
	lines := m.taskMainLines(mainInner)
	top := t.top
	if t.follow {
		top = len(lines) - mainRows
	}
	top = clampTop(top, len(lines), mainRows)

	title, border := "Output", accent
	if t.hidesOutput() {
		title = "Result"
		border = lipgloss.Red
		if t.allGood() {
			border = lipgloss.Green
		}
	}
	if len(lines) > mainRows {
		title += fmt.Sprintf("  (lines %d-%d of %d)", top+1, min(top+mainRows, len(lines)), len(lines))
	}
	main := box(title, scrollArea(lines, mainInner, mainRows, top), layout.mainWidth, layout.mainHeight, border)

	if layout.stacked {
		return steps + "\n" + main
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, steps, " ", main)
}

// taskMainLines is what the big box shows: the result once an action that
// can explain its results has finished, otherwise the programs' output.
// Output lines are cut at the edge, not wrapped, as the programs drew them.
func (m model) taskMainLines(width int) []string {
	t := m.task
	if t.hidesOutput() {
		return wrapLines(m.finishedStatus()+"\n\n"+mutedStyle.Render("Press the letter O to see what each "+
			"program printed. It is also in this session's log."), width)
	}
	if len(t.lines) == 0 {
		if !t.done {
			return []string{mutedStyle.Render("Waiting for output...")}
		}
		return []string{mutedStyle.Render("The program printed nothing.")}
	}
	return t.lines
}

// stepListLines lists each step with a marker that does not rely on color
// alone, followed by what is happening now and what the user can do. The
// compact form, for narrow windows, puts each step's state on its own line.
func (m model) stepListLines(width int, compact bool) []string {
	t := m.task
	var lines []string
	for i, step := range t.action.Steps {
		if compact {
			lines = append(lines, t.stepMarker(i)+" "+step.Name+mutedStyle.Render(", "+t.stepState(i)))
			continue
		}
		lines = append(lines, t.stepMarker(i)+" "+step.Name)
		lines = append(lines, "     "+mutedStyle.Render(t.stepState(i)))
	}

	var notes []string
	if t.done {
		notes = append(notes, t.overallSummary())
		if !t.action.HasFindings() && m.logsAvailable() {
			notes = append(notes, mutedStyle.Render("The full output is in this session's log (Logs > Open logs folder)."))
		}
	} else {
		elapsed := t.now.Sub(t.started)
		notes = append(notes, "Running for "+formatElapsed(elapsed)+".")
		switch {
		case t.action.ChangesSystem:
			notes = append(notes, mutedStyle.Render("This may take a while. Do not close this window; "+
				"it cannot be stopped halfway, so it finishes safely."))
		case elapsed >= stillWorkingAfter:
			notes = append(notes, mutedStyle.Render("Still working. Some checks take several minutes. "+
				"Esc stops it."))
		default:
			notes = append(notes, mutedStyle.Render("It changes nothing. Esc stops it."))
		}
	}
	if t.notice != "" {
		notes = append(notes, lipgloss.NewStyle().Bold(true).Foreground(attention).Render(t.notice))
	}
	for _, note := range notes {
		lines = append(lines, "")
		lines = append(lines, wrapLines(note, width)...)
	}
	return lines
}

// stepMarker marks a step: [OK] good, [!!] needs attention, [..] running,
// [  ] waiting, [--] did not run or was stopped.
func (t *task) stepMarker(step int) string {
	if step >= len(t.results) {
		switch {
		case t.done:
			return mutedStyle.Render("[--]")
		case step == t.step:
			return headingStyle.Render("[..]")
		default:
			return mutedStyle.Render("[  ]")
		}
	}
	result := t.results[step]
	findings := len(t.action.Steps[step].Findings) > 0
	switch {
	case result.Outcome == runner.Stopped:
		return mutedStyle.Render("[--]")
	case findings && t.action.Steps[step].Good(result):
		return goodStyle.Render("[OK]")
	case !findings && result.Outcome == runner.Finished:
		return goodStyle.Render("[OK]")
	default:
		return warningStyle.Render("[!!]")
	}
}

// stepState says in a few words where a step is: running, how long it took,
// or that it did not run.
func (t *task) stepState(step int) string {
	switch {
	case step < len(t.results) && t.results[step].Outcome == runner.Stopped:
		return "stopped after " + formatElapsed(t.results[step].Duration)
	case step < len(t.results):
		return "took " + formatElapsed(t.results[step].Duration)
	case t.done:
		return "not run"
	case step == t.step:
		return "running..."
	default:
		return "waiting"
	}
}

// hidesOutput reports whether the screen shows only the result. Once an
// action that can explain its results has finished, the programs' output is
// hidden, so the result is the first thing the user reads. Actions without
// Findings, such as network details, always show their output, because the
// output is the result.
func (t *task) hidesOutput() bool {
	return t.done && t.action.HasFindings() && !t.showRaw
}

// finishedStatus explains how the action ended: how long it took, the overall
// verdict, and what each step found.
func (m model) finishedStatus() string {
	t := m.task
	lines := []string{t.overallSummary()}
	if t.action.HasFindings() {
		if t.allGood() {
			lines = append(lines, goodStyle.Render(t.action.AllGood))
		} else {
			lines = append(lines, warningStyle.Render(t.action.NotAllGood))
		}
		lines = append(lines, "")
	}
	if len(t.action.Steps) == 1 {
		if meaning := t.action.Steps[0].Meaning(t.results[0]); meaning != "" {
			lines = append(lines, meaning)
		}
	} else {
		for i := range t.action.Steps {
			lines = append(lines, t.stepLine(i))
		}
		lines = append(lines, "")
	}
	last := t.results[len(t.results)-1]
	if !t.action.HasFindings() && last.Outcome == runner.Finished && t.action.MayNeedRestart {
		lines = append(lines, "Your computer may need a restart to finish. Restart it "+
			"when it suits you; FMOS never restarts it by itself.")
	}
	if m.logsAvailable() {
		lines = append(lines, "The full output is in this session's log (Logs > Open logs folder).")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// overallSummary says how the whole action ended and how long it took.
func (t *task) overallSummary() string {
	if len(t.action.Steps) == 1 {
		return resultSummary(t.results[0])
	}
	var total time.Duration
	for _, result := range t.results {
		total += result.Duration
	}
	if t.results[len(t.results)-1].Outcome == runner.Stopped {
		return "Stopped after " + formatElapsed(total) + ", as you asked."
	}
	return "Finished in " + formatElapsed(total) + "."
}

// stepLine is one step's result, marked so it does not rely on color alone:
// [OK] for a good result, [!!] for anything that needs attention, and [--]
// for a step that did not run.
func (t *task) stepLine(step int) string {
	text := t.action.Steps[step].Name + ": " + t.stepResult(step)
	switch {
	case step >= len(t.results):
		return mutedStyle.Render("[--] " + text)
	case t.action.Steps[step].Good(t.results[step]):
		return goodStyle.Render("[OK]") + " " + text
	default:
		return warningStyle.Render("[!!]") + " " + text
	}
}

// stepResult explains in one line what a step found, or why it did not run.
func (t *task) stepResult(step int) string {
	if step >= len(t.results) {
		return "Not run, because " + t.skipReason()
	}
	result := t.results[step]
	if meaning := t.action.Steps[step].Meaning(result); meaning != "" {
		return meaning
	}
	return resultSummary(result)
}

// allGood reports whether every step ran and gave a good result.
func (t *task) allGood() bool {
	if len(t.results) != len(t.action.Steps) {
		return false
	}
	for i, step := range t.action.Steps {
		if !step.Good(t.results[i]) {
			return false
		}
	}
	return true
}

// resultSummary explains in plain English how a run ended.
func resultSummary(result runner.Result) string {
	took := formatElapsed(result.Duration)
	switch result.Outcome {
	case runner.Finished:
		return "Finished in " + took + "."
	case runner.Failed:
		return fmt.Sprintf("Did not finish successfully. It stopped with exit code %s after %s.",
			result.ExitCodeText(), took)
	case runner.NotFound:
		return "FMOS could not find the program it needs: " + result.Err.Error() + "."
	case runner.FailedToStart:
		return "The program could not start: " + result.Err.Error() + "."
	case runner.Stopped:
		return "Stopped after " + took + ", as you asked."
	default:
		return "Ended in an unexpected way after " + took + "."
	}
}

func (m model) taskKeyHints() []hint {
	t := m.task
	var hints []hint
	if total, rows := m.taskMainSize(); total > rows {
		hints = append(hints, hint{key: "↑↓ pgup pgdn", does: "scroll"})
	}
	switch {
	case !t.done && t.action.ChangesSystem:
		return append(hints, hint{does: "please wait until it finishes"})
	case !t.done:
		return append(hints, hint{key: "esc", does: "stop"})
	case t.hidesOutput():
		hints = append(hints, hint{key: "letter O", does: "show output"})
	case t.action.HasFindings():
		hints = append(hints, hint{key: "letter O", does: "show result"})
	}
	return append(hints, hint{key: "esc", does: "back"}, hint{key: "q", does: "quit"})
}

// shortCommand shows a command without its folder, such as "ipconfig.exe /all".
func shortCommand(command runner.Command) string {
	command.Program = filepath.Base(command.Program)
	return command.String()
}

// formatElapsed returns text like "less than a second", "12s", "3m 05s", or
// "1h 20m 05s" (a full virus scan can take hours).
func formatElapsed(elapsed time.Duration) string {
	switch {
	case elapsed < time.Second:
		return "less than a second"
	case elapsed < time.Minute:
		return fmt.Sprintf("%ds", int(elapsed.Seconds()))
	case elapsed < time.Hour:
		return fmt.Sprintf("%dm %02ds", int(elapsed.Minutes()), int(elapsed.Seconds())%60)
	default:
		return fmt.Sprintf("%dh %02dm %02ds", int(elapsed.Hours()), int(elapsed.Minutes())%60, int(elapsed.Seconds())%60)
	}
}

// mascotReaction is what the mascot says about a finished action when the
// user comes back to the main screen. It only repeats what the result
// screen already said.
func (t *task) mascotReaction() string {
	last := t.results[len(t.results)-1]
	switch {
	case last.Outcome == runner.Stopped:
		return "You stopped " + t.action.Name + ". Nothing was changed."
	case t.action.HasFindings() && t.allGood():
		return t.action.Name + ": all good! Nothing to fix."
	case t.action.HasFindings():
		return t.action.Name + " found something that needs attention. The details are in the log."
	case last.Outcome == runner.Finished:
		return t.action.Name + " finished. The output is saved in the log."
	default:
		return t.action.Name + " did not finish. The log says what went wrong."
	}
}
