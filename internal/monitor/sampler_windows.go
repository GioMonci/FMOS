package monitor

import (
	"errors"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows functions that x/sys/windows does not wrap. They are loaded from
// System32 only.
var (
	kernel32                    = windows.NewLazySystemDLL("kernel32.dll")
	user32                      = windows.NewLazySystemDLL("user32.dll")
	procGetProcessMemoryInfo    = kernel32.NewProc("K32GetProcessMemoryInfo")
	procGetProcessIoCounters    = kernel32.NewProc("GetProcessIoCounters")
	procGetTickCount            = kernel32.NewProc("GetTickCount")
	procSetThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
	procGetLastInputInfo        = user32.NewProc("GetLastInputInfo")
)

// processMemoryCounters is Windows' PROCESS_MEMORY_COUNTERS.
type processMemoryCounters struct {
	cb                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
}

// lastInputInfo is Windows' LASTINPUTINFO.
type lastInputInfo struct {
	cbSize uint32
	dwTime uint32
}

// processID tells processes apart even when Windows reuses a PID for a new
// process: the start time differs.
type processID struct {
	pid     uint32
	started uint64
}

// counters are a process's running totals, which the sampler compares
// between samples to work out its use.
type counters struct {
	cpuTime uint64 // processor time used so far, in 100-nanosecond units
	ioBytes uint64 // bytes read and written so far
}

// sampler reads every running process on Windows. It needs no PowerShell:
// the process list, processor time, memory, disk, and program path come
// straight from Windows. Without Administrator, Windows' own protected
// processes and other users' processes cannot be read; they are counted as
// skipped.
type sampler struct {
	cpus  int
	last  map[processID]counters
	paths map[processID]string
	when  time.Time
	gpu   *gpuCounter // nil when Windows does not report graphics card use
}

func newSampler() (*sampler, error) {
	return &sampler{
		cpus:  max(runtime.NumCPU(), 1),
		last:  map[processID]counters{},
		paths: map[processID]string{},
		gpu:   newGPUCounter(),
	}, nil
}

func (s *sampler) close() {
	if s.gpu != nil {
		s.gpu.close()
	}
}

// take reads every process once. Processor and disk use are worked out
// from the change since the last sample, so a process seen for the first
// time shows none yet.
func (s *sampler) take() (Sample, time.Duration, error) {
	now := time.Now()
	elapsed := now.Sub(s.when)
	first := s.when.IsZero()
	s.when = now

	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return Sample{}, 0, err
	}
	defer windows.CloseHandle(snapshot)

	var gpuUse map[uint32]float64
	if s.gpu != nil {
		gpuUse = s.gpu.read()
	}
	sample := Sample{Time: now, GPUAvailable: gpuUse != nil}
	current := make(map[processID]counters, len(s.last))
	paths := make(map[processID]string, len(s.paths))

	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if entry.ProcessID == 0 {
			continue // the System Idle Process is the processor's free time, not a program
		}
		process, id, totals, ok := s.read(entry)
		if !ok {
			sample.Skipped++
			// Windows reports graphics card use for every process, even one
			// FMOS cannot open, such as the desktop window manager.
			if use := gpuUse[process.PID]; use > 0 {
				process.GPU = use
				sample.Processes = append(sample.Processes, process)
			}
			continue
		}
		current[id] = totals
		paths[id] = process.Path
		if before, seen := s.last[id]; seen && !first && elapsed > 0 {
			ticks := float64(elapsed) / 100 // 100-nanosecond units, like the processor time
			process.CPU = min(float64(totals.cpuTime-min(before.cpuTime, totals.cpuTime))*100/(ticks*float64(s.cpus)), 100)
			process.DiskMBps = float64(totals.ioBytes-min(before.ioBytes, totals.ioBytes)) / 1e6 / elapsed.Seconds()
		}
		process.GPU = gpuUse[process.PID]
		sample.Processes = append(sample.Processes, process)
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return Sample{}, 0, err
	}
	s.last, s.paths = current, paths

	idle, idleErr := idleTime()
	sample.Away = idleErr == nil && idle >= AwayAfter
	return sample, idle, nil
}

// read opens one process just long enough to read its numbers. ok is false
// when Windows does not let FMOS read it.
func (s *sampler) read(entry windows.ProcessEntry32) (Process, processID, counters, bool) {
	process := Process{PID: entry.ProcessID, Name: windows.UTF16ToString(entry.ExeFile[:])}
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, entry.ProcessID)
	if err != nil {
		return process, processID{}, counters{}, false
	}
	defer windows.CloseHandle(handle)

	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(handle, &created, &exited, &kernel, &user); err != nil {
		return process, processID{}, counters{}, false
	}
	id := processID{pid: entry.ProcessID, started: fileTime(created)}
	now := counters{cpuTime: fileTime(kernel) + fileTime(user)}

	var io windows.IO_COUNTERS
	if r, _, _ := procGetProcessIoCounters.Call(uintptr(handle), uintptr(unsafe.Pointer(&io))); r != 0 {
		now.ioBytes = io.ReadTransferCount + io.WriteTransferCount
	}
	memory := processMemoryCounters{cb: uint32(unsafe.Sizeof(processMemoryCounters{}))}
	if r, _, _ := procGetProcessMemoryInfo.Call(uintptr(handle), uintptr(unsafe.Pointer(&memory)),
		uintptr(memory.cb)); r != 0 {
		process.MemoryMB = float64(memory.WorkingSetSize) / (1024 * 1024)
	}

	path, known := s.paths[id]
	if !known {
		path = imagePath(handle)
	}
	process.Path = path
	return process, id, now, true
}

// imagePath returns a process's full program path, or "" when Windows does
// not say.
func imagePath(handle windows.Handle) string {
	buffer := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(buffer))
	if err := windows.QueryFullProcessImageName(handle, 0, &buffer[0], &size); err != nil {
		return ""
	}
	return windows.UTF16ToString(buffer[:size])
}

func fileTime(t windows.Filetime) uint64 {
	return uint64(t.HighDateTime)<<32 | uint64(t.LowDateTime)
}

// idleTime returns how long since the last key press or mouse movement in
// this Windows session.
func idleTime() (time.Duration, error) {
	info := lastInputInfo{cbSize: uint32(unsafe.Sizeof(lastInputInfo{}))}
	if r, _, err := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&info))); r == 0 {
		return 0, err
	}
	now, _, _ := procGetTickCount.Call()
	// Both are milliseconds since Windows started, in 32 bits; subtracting
	// them as 32-bit numbers stays right when the count wraps after 49 days.
	return time.Duration(uint32(now)-info.dwTime) * time.Millisecond, nil
}

const (
	esContinuous     = 0x80000000
	esSystemRequired = 0x00000001
)

// keepAwake asks Windows not to go to sleep on its own while a recording
// runs, because a sleeping PC runs nothing that could be recorded. The
// screen can still turn off, and closing a laptop's lid or choosing Sleep
// still works. It changes no settings. Windows ties the request to one
// thread, so a goroutine holds that thread until release is called; if FMOS
// closes, Windows ends the request by itself.
func keepAwake() (release func()) {
	done := make(chan struct{})
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		procSetThreadExecutionState.Call(esContinuous | esSystemRequired)
		close(ready)
		<-done
		procSetThreadExecutionState.Call(esContinuous)
	}()
	<-ready
	return sync.OnceFunc(func() { close(done) })
}
