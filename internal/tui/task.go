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
	action   actions.Action
	started  time.Time
	now      time.Time          // refreshed every second while running
	lines    []string           // output so far, from every step
	events   chan tea.Msg       // progress from the background run
	stop     context.CancelFunc // stops a read-only action early
	step     int                // index of the step running, or the last one that ran
	results  []runner.Result    // one for each step that ran, in order
	done     bool               // true once every step that will run has ended
	showRaw  bool               // show the programs' output under a finished result
	scrollUp int                // lines scrolled up from the newest output
	notice   string             // short message, such as "Stopping..."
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
	}
	go func() {
		defer stop()
		for i, step := range action.Steps {
			t.events <- stepStartedMsg(i)
			result := runner.Run(runCtx, step.Command(), func(line string, replacesLast bool) {
				t.events <- outputLineMsg{text: line, replacesLast: replacesLast}
			})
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
	return "the step before it did not succeed, and this step depends on it."
}

// stepTitle names a step for the screen, such as "Step 2 of 3: DISM full scan".
func (t *task) stepTitle(step int) string {
	return fmt.Sprintf("Step %d of %d: %s", step+1, len(t.action.Steps), t.action.Steps[step].Name)
}

// handleTaskKey handles keys on the task screen. While an action runs, FMOS
// stays on this screen so every run finishes and is logged. Read-only actions
// can be stopped with Esc; system-changing ones cannot.
func (m model) handleTaskKey(key string) (tea.Model, tea.Cmd) {
	t := m.task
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
	case "o":
		if t.action.HasFindings() {
			t.showRaw = !t.showRaw
			t.scrollUp = 0
		}
	case "up", "k", "w":
		t.scrollUp++
	case "down", "j", "s":
		t.scrollUp--
	case "pgup":
		t.scrollUp += m.outputHeight()
	case "pgdown":
		t.scrollUp -= m.outputHeight()
	case "home":
		t.scrollUp = len(t.lines)
	case "end":
		t.scrollUp = 0
	}
	t.scrollUp = max(min(t.scrollUp, m.maxScrollUp()), 0)
	return m, nil
}

// renderTask draws the full-width screen for a running or finished action.
func (m model) renderTask(width int) string {
	contentWidth := width - panelStyle.GetHorizontalFrameSize()
	body := m.statusBlock(width) + "\n\n"
	if m.task.hidesOutput() {
		body += mutedStyle.Render("Press O to see what each program printed. " +
			"It is also in this session's log.")
	} else {
		body += m.visibleOutput(contentWidth)
	}
	return panel(m.task.action.Name, body, width, 0)
}

// hidesOutput reports whether the screen shows only the result. Once an
// action that can explain its results has finished, the programs' output is
// hidden, so the result is the first thing the user reads. Actions without
// Findings, such as network details, always show their output, because the
// output is the result.
func (t *task) hidesOutput() bool {
	return t.done && t.action.HasFindings() && !t.showRaw
}

// statusBlock is the task's status text, wrapped to fit inside the panel.
func (m model) statusBlock(width int) string {
	contentWidth := width - panelStyle.GetHorizontalFrameSize()
	return lipgloss.NewStyle().Width(contentWidth).Render(m.taskStatus())
}

// taskStatus says what is happening, or how the run ended, in plain English.
func (m model) taskStatus() string {
	t := m.task
	status := t.runningStatus()
	if t.done {
		status = m.finishedStatus()
	}
	if t.notice != "" {
		status += "\n" + t.notice
	}
	return status
}

// runningStatus says which step is running and for how long.
func (t *task) runningStatus() string {
	elapsed := t.now.Sub(t.started)
	command := shortCommand(t.action.Steps[t.step].Command())
	status := fmt.Sprintf("Running %s (%s so far)...", command, formatElapsed(elapsed))
	if len(t.action.Steps) > 1 {
		status = t.stepTitle(t.step) + ". " + status
	}
	switch {
	case t.action.ChangesSystem:
		status += "\nThis may take a while. Do not close this window."
	case elapsed >= stillWorkingAfter:
		status += "\nStill working. Some checks take several minutes."
	}
	return status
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
		return fmt.Sprintf("Did not finish successfully. It stopped with exit code %d after %s.",
			result.ExitCode, took)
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

// visibleOutput returns the output lines that fit on the screen: the newest
// ones, or older ones after scrolling up. Long lines are cut at the edge.
func (m model) visibleOutput(contentWidth int) string {
	t := m.task
	if len(t.lines) == 0 {
		if !t.done {
			return mutedStyle.Render("Waiting for output...")
		}
		return mutedStyle.Render("The program printed nothing.")
	}
	start, end := m.outputRange()
	shown := strings.Join(t.lines[start:end], "\n")
	return lipgloss.NewStyle().MaxWidth(contentWidth).Render(shown)
}

// outputRange returns which output lines are on screen, as a slice range.
func (m model) outputRange() (start, end int) {
	end = len(m.task.lines) - min(m.task.scrollUp, m.maxScrollUp())
	start = max(end-m.outputHeight(), 0)
	return start, end
}

// maxScrollUp is how far the output can scroll up before reaching the top.
func (m model) maxScrollUp() int {
	return max(len(m.task.lines)-m.outputHeight(), 0)
}

// outputHeight is how many output lines fit on the task screen.
func (m model) outputHeight() int {
	width := min(m.width, maxWidth)
	used := 1 + 1 // header and key hints
	used += 2     // panel border
	used += 2     // title and the blank line under it
	used += 1     // blank line between the status and the output
	used += lipgloss.Height(m.statusBlock(width))
	if m.logErr != nil {
		used += lipgloss.Height(m.warning(width))
	}
	return max(m.height-used, 3)
}

func (m model) taskKeyHints() string {
	t := m.task
	switch {
	case !t.done && t.action.ChangesSystem:
		return "please wait until it finishes"
	case !t.done:
		return "esc stop"
	case t.hidesOutput():
		return "o show output • esc back • q quit"
	case t.action.HasFindings() && len(t.lines) > m.outputHeight():
		start, end := m.outputRange()
		return fmt.Sprintf("↑/↓ or w/s scroll (lines %d–%d of %d) • o hide output • esc back • q quit",
			start+1, end, len(t.lines))
	case t.action.HasFindings():
		return "o hide output • esc back • q quit"
	case len(t.lines) > m.outputHeight():
		start, end := m.outputRange()
		return fmt.Sprintf("↑/↓ or w/s scroll (lines %d–%d of %d) • esc back • q quit",
			start+1, end, len(t.lines))
	default:
		return "esc back • q quit"
	}
}

// stepCommands lists the commands an action runs, without their folders,
// numbered when there is more than one.
func stepCommands(action actions.Action) []string {
	commands := make([]string, 0, len(action.Steps))
	for i, step := range action.Steps {
		command := shortCommand(step.Command())
		if len(action.Steps) > 1 {
			command = fmt.Sprintf("%d. %s", i+1, command)
		}
		commands = append(commands, command)
	}
	return commands
}

// shortCommand shows a command without its folder, such as "ipconfig.exe /all".
func shortCommand(command runner.Command) string {
	command.Program = filepath.Base(command.Program)
	return command.String()
}

// formatElapsed returns text like "less than a second", "12s", or "3m 05s".
func formatElapsed(elapsed time.Duration) string {
	switch {
	case elapsed < time.Second:
		return "less than a second"
	case elapsed < time.Minute:
		return fmt.Sprintf("%ds", int(elapsed.Seconds()))
	default:
		return fmt.Sprintf("%dm %02ds", int(elapsed.Minutes()), int(elapsed.Seconds())%60)
	}
}
