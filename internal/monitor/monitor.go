// Package monitor records what is using the computer over time: every few
// seconds it reads each running program's processor, memory, disk, and
// graphics card use, and whether the user was away. It only reads. It never
// ends, suspends, or changes a process. Reading the processes is different
// on each operating system, so that part is in the sampler_*.go files.
package monitor

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// Interval is how often the monitor takes a sample.
	Interval = 5 * time.Second
	// AwayAfter is how long without a key press or mouse movement counts as
	// the user being away.
	AwayAfter = 3 * time.Minute
	// BusyPercent is how much of the processor or graphics card a program
	// must use in a sample to count as busy.
	BusyPercent = 5.0
	// rowsPerMetric is how many of the top programs for each measure go into
	// the CSV for each sample, so an overnight recording stays small.
	rowsPerMetric = 5
)

// ErrNotAvailable means the monitor does not work on this system yet.
var ErrNotAvailable = errors.New("Monitor PC is not available on this system yet")

// Process is one running process in one sample.
type Process struct {
	PID      uint32
	Name     string  // such as "MsMpEng.exe"
	Path     string  // full program path, or "" when it could not be read
	CPU      float64 // percent of the whole processor, all cores together
	MemoryMB float64
	DiskMBps float64 // megabytes read and written per second: files, network, and data passed between programs
	GPU      float64 // percent of the busiest graphics engine it used
}

// Sample is one look at everything that was running.
type Sample struct {
	Time      time.Time
	Away      bool // no keyboard or mouse input for AwayAfter
	Processes []Process
	// Skipped is how many processes could not be read, usually because they
	// belong to Windows or another user and FMOS is not Administrator.
	Skipped int
	// GPUAvailable is false when Windows does not report graphics card use.
	GPUAvailable bool
}

// Metric is one of the things the monitor measures.
type Metric int

const (
	CPU Metric = iota
	GPU
	Memory
	Disk
)

func (p Process) value(metric Metric) float64 {
	switch metric {
	case GPU:
		return p.GPU
	case Memory:
		return p.MemoryMB
	case Disk:
		return p.DiskMBps
	default:
		return p.CPU
	}
}

// Program is one program's use over the whole recording. Every copy of a
// program counts together (a web browser runs many processes), and a
// program that closed and opened again is still the same program.
type Program struct {
	Name string
	Path string

	sum  [4]float64 // per Metric, summed over samples
	peak [4]float64 // per Metric, the highest in any one sample

	busy     [4]int // per Metric (processor and graphics card only), samples where it used at least BusyPercent
	busyAway [4]int // per Metric, the busy samples while the user was away

	// BusyAwaySamples counts the samples where it was busy on the processor
	// or graphics card while the user was away.
	BusyAwaySamples int
}

// Average returns the program's average use of a measure over the whole
// recording, counting samples where it was not running as zero.
func (p Program) Average(metric Metric, samples int) float64 {
	if samples == 0 {
		return 0
	}
	return p.sum[metric] / float64(samples)
}

// Peak returns the program's highest use of a measure in any one sample.
func (p Program) Peak(metric Metric) float64 {
	return p.peak[metric]
}

// Busy returns how long the program used at least BusyPercent of the
// processor or graphics card, and how much of that was while the user was
// away.
func (p Program) Busy(metric Metric) (total, away time.Duration) {
	return time.Duration(p.busy[metric]) * Interval, time.Duration(p.busyAway[metric]) * Interval
}

// Summary is what a recording found: how long it ran and each program's use.
type Summary struct {
	Started      time.Time
	Ended        time.Time
	Samples      int // samples taken, not counting the first one, which only sets a starting point
	AwaySamples  int
	MostSkipped  int  // the most processes that could not be read in one sample
	GPUAvailable bool // Windows reported graphics card use at least once
	programs     map[string]*Program
}

// add counts one sample.
func (s *Summary) add(sample Sample) {
	if s.programs == nil {
		s.programs = map[string]*Program{}
	}
	s.Samples++
	if sample.Away {
		s.AwaySamples++
	}
	s.MostSkipped = max(s.MostSkipped, sample.Skipped)
	s.GPUAvailable = s.GPUAvailable || sample.GPUAvailable

	// Add up every copy of each program in this sample first, so a browser's
	// many processes count as one program.
	totals := map[string]*Process{}
	for _, process := range sample.Processes {
		key := programKey(process)
		total, ok := totals[key]
		if !ok {
			total = &Process{Name: process.Name, Path: process.Path}
			totals[key] = total
		}
		total.CPU += process.CPU
		total.MemoryMB += process.MemoryMB
		total.DiskMBps += process.DiskMBps
		total.GPU = max(total.GPU, process.GPU)
	}
	for key, total := range totals {
		program, ok := s.programs[key]
		if !ok {
			program = &Program{Name: total.Name, Path: total.Path}
			s.programs[key] = program
		}
		for _, metric := range []Metric{CPU, GPU, Memory, Disk} {
			value := total.value(metric)
			program.sum[metric] += value
			program.peak[metric] = max(program.peak[metric], value)
		}
		for _, metric := range []Metric{CPU, GPU} {
			if total.value(metric) >= BusyPercent {
				program.busy[metric]++
				if sample.Away {
					program.busyAway[metric]++
				}
			}
		}
		if sample.Away && (total.CPU >= BusyPercent || total.GPU >= BusyPercent) {
			program.BusyAwaySamples++
		}
	}
}

// programKey groups processes by program: by full path when it is known,
// otherwise by name.
func programKey(process Process) string {
	if process.Path != "" {
		return strings.ToLower(process.Path)
	}
	return "name:" + strings.ToLower(process.Name)
}

// Duration is how long the recording ran.
func (s *Summary) Duration() time.Duration {
	return s.Ended.Sub(s.Started)
}

// Top returns the n programs with the highest average use of a measure,
// leaving out programs that barely used it.
func (s *Summary) Top(metric Metric, n int) []Program {
	var list []Program
	for _, program := range s.programs {
		if program.Peak(metric) > 0 && program.Average(metric, s.Samples) >= minAverage(metric) {
			list = append(list, *program)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i].Average(metric, s.Samples), list[j].Average(metric, s.Samples)
		if a != b {
			return a > b
		}
		return list[i].Name < list[j].Name
	})
	return list[:min(n, len(list))]
}

// TopAway returns the n programs that were busy for longest while the user
// was away.
func (s *Summary) TopAway(n int) []Program {
	var list []Program
	for _, program := range s.programs {
		if program.BusyAwaySamples > 0 {
			list = append(list, *program)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].BusyAwaySamples != list[j].BusyAwaySamples {
			return list[i].BusyAwaySamples > list[j].BusyAwaySamples
		}
		return list[i].Name < list[j].Name
	})
	return list[:min(n, len(list))]
}

// minAverage is the least average use worth listing: less than this is
// background noise.
func minAverage(metric Metric) float64 {
	switch metric {
	case Memory:
		return 1 // megabytes
	case Disk:
		return 0.05 // megabytes per second
	default:
		return 0.1 // percent
	}
}

// Update is what the screen shows while a recording runs.
type Update struct {
	Samples      int
	Away         bool
	Idle         time.Duration // how long since the last key press or mouse movement
	Top          []Process     // the busiest processes in the latest sample
	Skipped      int
	GPUAvailable bool
	Err          error // why a sample failed, if it did; the recording goes on
}

// Recorder takes a sample every Interval until it is stopped, writes the
// busiest processes of each sample to a CSV file as it goes, and keeps the
// totals for the summary.
type Recorder struct {
	Updates <-chan Update

	cancel  context.CancelFunc
	done    chan struct{}
	mu      sync.Mutex
	summary Summary
	csvErr  error
	stopped bool
}

// Start begins a recording. csvFile receives the samples and is closed when
// the recording stops; it may be nil when logs cannot be saved. While the
// recording runs, the computer is kept from going to sleep on its own.
func Start(csvFile io.WriteCloser) (*Recorder, error) {
	sampler, err := newSampler()
	if err != nil {
		if csvFile != nil {
			csvFile.Close()
		}
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	updates := make(chan Update, 1)
	r := &Recorder{
		Updates: updates,
		cancel:  cancel,
		done:    make(chan struct{}),
		summary: Summary{Started: time.Now()},
	}
	release := keepAwake()
	go r.run(ctx, sampler, csvFile, updates, release)
	return r, nil
}

// run is the recording loop. The first sample only sets a starting point
// for the processor and disk use, which are measured between samples.
func (r *Recorder) run(ctx context.Context, sampler *sampler, csvFile io.WriteCloser,
	updates chan Update, release func()) {
	defer close(r.done)
	defer release()
	defer sampler.close()

	var writer *csv.Writer
	if csvFile != nil {
		defer func() {
			if err := csvFile.Close(); err != nil {
				r.setCSVErr(err)
			}
		}()
		writer = csv.NewWriter(csvFile)
		_, err := io.WriteString(csvFile, "\xef\xbb\xbf") // so Excel reads names in any language correctly
		if err == nil {
			err = writeRow(writer, []string{"Time", "User away", "PID", "Name", "Path",
				"CPU %", "Memory MB", "Reads and writes MB/s", "GPU %"})
		}
		r.setCSVErr(err)
	}

	sampler.take() // the starting point
	ticker := time.NewTicker(Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		sample, idle, err := sampler.take()
		if err != nil {
			send(updates, Update{Err: err})
			continue
		}
		r.mu.Lock()
		r.summary.add(sample)
		count := r.summary.Samples
		r.mu.Unlock()
		if writer != nil {
			r.setCSVErr(writeSample(writer, sample))
		}
		send(updates, Update{
			Samples:      count,
			Away:         sample.Away,
			Idle:         idle,
			Top:          busiest(sample.Processes, CPU, 5),
			Skipped:      sample.Skipped,
			GPUAvailable: sample.GPUAvailable,
		})
	}
}

// send replaces an update the screen has not picked up yet, so a busy
// screen never holds up the recording. Only the recording loop sends, so
// after dropping the old update there is always room for the new one.
func send(updates chan Update, update Update) {
	select {
	case updates <- update:
		return
	default:
	}
	select {
	case <-updates:
	default:
	}
	select {
	case updates <- update:
	default:
	}
}

// Stop ends the recording, waits for the last sample to be saved, and
// returns the summary and any problem saving the CSV file. It is safe to
// call more than once.
func (r *Recorder) Stop() (Summary, error) {
	r.cancel()
	<-r.done
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.stopped {
		r.summary.Ended = time.Now()
		r.stopped = true
	}
	return r.summary, r.csvErr
}

func (r *Recorder) setCSVErr(err error) {
	if err == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.csvErr == nil {
		r.csvErr = err
	}
}

// writeSample writes the busiest processes of one sample: the top few for
// each measure, each process once.
func writeSample(writer *csv.Writer, sample Sample) error {
	seen := map[uint32]bool{}
	var rows []Process
	for _, metric := range []Metric{CPU, GPU, Memory, Disk} {
		for _, process := range busiest(sample.Processes, metric, rowsPerMetric) {
			if !seen[process.PID] {
				seen[process.PID] = true
				rows = append(rows, process)
			}
		}
	}
	away := "no"
	if sample.Away {
		away = "yes"
	}
	when := sample.Time.Format("2006-01-02 15:04:05")
	for _, process := range rows {
		gpu := ""
		if sample.GPUAvailable {
			gpu = number(process.GPU)
		}
		writer.Write([]string{when, away, strconv.FormatUint(uint64(process.PID), 10),
			process.Name, process.Path, number(process.CPU), number(process.MemoryMB),
			number(process.DiskMBps), gpu})
	}
	writer.Flush() // saved as it goes, so closing the window keeps what was recorded
	return writer.Error()
}

func writeRow(writer *csv.Writer, row []string) error {
	writer.Write(row)
	writer.Flush()
	return writer.Error()
}

// number writes a measurement with one decimal place.
func number(value float64) string {
	return strconv.FormatFloat(value, 'f', 1, 64)
}

// busiest returns the n processes using the most of a measure, leaving out
// those that use none of it.
func busiest(processes []Process, metric Metric, n int) []Process {
	var list []Process
	for _, process := range processes {
		if process.value(metric) > 0 {
			list = append(list, process)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].value(metric) > list[j].value(metric)
	})
	return list[:min(n, len(list))]
}

// FormatMB shows megabytes as "850 MB" or "1.2 GB".
func FormatMB(mb float64) string {
	if mb >= 1024 {
		return fmt.Sprintf("%.1f GB", mb/1024)
	}
	return fmt.Sprintf("%.0f MB", mb)
}
