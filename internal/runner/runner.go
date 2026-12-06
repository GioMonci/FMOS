// Package runner runs external programs for FMOS. It passes their output on
// line by line as it arrives and reports clearly how each run ended.
package runner

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// waitDelay bounds how long Run waits for output after the program exits,
// in case a helper program it started keeps the output pipe open.
const waitDelay = 10 * time.Second

// Command is one program to run, with arguments passed exactly as written.
// Program must be a full path, so FMOS never runs whatever happens to be
// first on PATH.
type Command struct {
	Program string
	Args    []string
}

// String returns the command the way it would be typed, for screens and logs.
func (c Command) String() string {
	parts := []string{quoteIfNeeded(c.Program)}
	for _, arg := range c.Args {
		parts = append(parts, quoteIfNeeded(arg))
	}
	return strings.Join(parts, " ")
}

func quoteIfNeeded(text string) string {
	if strings.ContainsAny(text, " \t") {
		return `"` + text + `"`
	}
	return text
}

// Outcome says how a run ended.
type Outcome int

const (
	Finished      Outcome = iota // ran and exited with code 0
	Failed                       // ran and exited with another code
	NotFound                     // the program does not exist
	FailedToStart                // the program exists but could not start
	Stopped                      // the user stopped it before it finished
)

// String returns a short plain-English name for the outcome.
func (o Outcome) String() string {
	switch o {
	case Finished:
		return "Finished"
	case Failed:
		return "Failed"
	case NotFound:
		return "Program not found"
	case FailedToStart:
		return "Could not start"
	case Stopped:
		return "Stopped"
	default:
		return "Unknown"
	}
}

// Result describes one run.
type Result struct {
	Command  Command
	Started  time.Time
	Duration time.Duration
	ExitCode int      // -1 when the program did not run to completion
	Output   []string // every line printed (normal output and errors), in order
	Outcome  Outcome
	Err      error // what went wrong, when Outcome is not Finished
}

// Run runs cmd and waits for it to finish. Each line the program prints is
// passed to onLine as soon as it arrives. replacesLast is true when the
// program redrew its previous line, such as DISM's progress bar, so the
// screen should overwrite that line instead of adding one. Cancelling ctx
// stops the program, so only pass a cancellable ctx for actions that are safe
// to stop.
func Run(ctx context.Context, cmd Command, onLine func(line string, replacesLast bool)) Result {
	result := Result{Command: cmd, Started: time.Now(), ExitCode: -1}
	name := filepath.Base(cmd.Program)
	if !filepath.IsAbs(cmd.Program) {
		result.Outcome = NotFound
		result.Err = fmt.Errorf("%s was not found (FMOS needs its full path)", name)
		return finish(result)
	}
	if _, err := os.Stat(cmd.Program); err != nil {
		result.Outcome = NotFound
		result.Err = fmt.Errorf("%s was not found at %s", name, cmd.Program)
		return finish(result)
	}

	process := exec.CommandContext(ctx, cmd.Program, cmd.Args...)
	detachFromConsole(process)
	process.WaitDelay = waitDelay

	// Normal output and error output share one pipe, so lines stay in the
	// order the program printed them.
	reader, writer := io.Pipe()
	process.Stdout = writer
	process.Stderr = writer

	if err := process.Start(); err != nil {
		result.Outcome = FailedToStart
		result.Err = fmt.Errorf("could not start %s: %w", name, err)
		if ctx.Err() != nil { // the user stopped it before it began
			result.Outcome = Stopped
			result.Err = errors.New("stopped before it started")
		}
		return finish(result)
	}

	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		scanner := bufio.NewScanner(readableOutput(reader))
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		scanner.Split(scanLines)
		redrawNext := false      // the last line ended with a lone "\r", so the next one redraws it
		startedAtCR := false     // this line began with a lone "\r"
		lastStartedAtCR := false // the last line kept in Output began with a lone "\r"
		for scanner.Scan() {
			text := scanner.Text()
			if text == "\r" && !redrawNext {
				// A lone "\r" at the start of a new line. When its output goes
				// to a program, DISM writes each progress update as
				// "\r[bar]\r\n", so a line that starts this way right after
				// another one redraws it.
				startedAtCR = true
				continue
			}
			line := strings.TrimRight(text, " \t\r")
			replacesLast := (redrawNext || startedAtCR && lastStartedAtCR) && len(result.Output) > 0
			redrawNext = strings.HasSuffix(text, "\r")
			switch {
			case replacesLast && line == "":
				// Only moved back to the start of the line. Like a terminal,
				// keep showing what was there.
			case replacesLast:
				result.Output[len(result.Output)-1] = line
				lastStartedAtCR = startedAtCR
				onLine(line, true)
			default:
				result.Output = append(result.Output, line)
				lastStartedAtCR = startedAtCR
				onLine(line, false)
			}
			startedAtCR = false
		}
		if err := scanner.Err(); err != nil {
			// Note why the output stops here, then keep emptying the pipe.
			// Otherwise the program blocks on its next write and never exits.
			line := "(FMOS could not show the rest of this program's output: " + readProblem(err) + ")"
			result.Output = append(result.Output, line)
			onLine(line, false)
			// The rest is discarded; a read error here only means the pipe closed.
			_, _ = io.Copy(io.Discard, reader)
		}
	}()

	waitErr := process.Wait()
	writer.Close() // lets the reader above finish
	<-readDone

	if process.ProcessState != nil {
		result.ExitCode = process.ProcessState.ExitCode()
	}
	switch {
	case ctx.Err() != nil:
		result.Outcome = Stopped
		result.Err = errors.New("stopped before it finished")
	case waitErr != nil && !(errors.Is(waitErr, exec.ErrWaitDelay) && result.ExitCode == 0):
		result.Outcome = Failed
		result.Err = waitErr
	default:
		result.Outcome = Finished
	}
	return finish(result)
}

// readProblem explains in plain English why output could not be read.
func readProblem(err error) string {
	if errors.Is(err, bufio.ErrTooLong) {
		return "it printed a line longer than 1 MB"
	}
	return err.Error()
}

// ExitCodeText is the exit code the way people look it up: small codes as
// numbers, such as "1602", and Windows error codes in hexadecimal, such as
// "0x8A15010C", which is how Microsoft documents them. Shown as a plain
// number, 0x8A15010C would read 2316632332.
func (r Result) ExitCodeText() string {
	if code := uint32(r.ExitCode); code >= 0x80000000 {
		return fmt.Sprintf("0x%08X", code)
	}
	return fmt.Sprint(r.ExitCode)
}

// finish records how long the run took. Run calls it on every return.
func finish(result Result) Result {
	result.Duration = time.Since(result.Started)
	return result
}

// scanLines splits output into lines at "\n", "\r\n", or a lone "\r".
// Windows tools such as SFC and DISM redraw progress lines with a lone "\r".
// A line ending in a lone "\r" keeps the "\r", so Run can tell that the next
// line redraws it.
func scanLines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		if data[i] == '\n' {
			return i + 1, data[:i], nil
		}
		// A "\r": check whether a "\n" follows before deciding.
		if i+1 < len(data) {
			if data[i+1] == '\n' {
				return i + 2, data[:i], nil
			}
			return i + 1, data[:i+1], nil
		}
		if atEOF {
			return i + 1, data[:i+1], nil
		}
		return 0, nil, nil // need more data
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}
