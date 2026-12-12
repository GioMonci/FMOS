package monitor

import (
	"runtime"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows' performance counter functions (PDH), loaded from System32. They
// report graphics card use per process, which no simpler Windows function
// does.
var (
	pdh                             = windows.NewLazySystemDLL("pdh.dll")
	procPdhOpenQuery                = pdh.NewProc("PdhOpenQueryW")
	procPdhAddEnglishCounter        = pdh.NewProc("PdhAddEnglishCounterW")
	procPdhCollectQueryData         = pdh.NewProc("PdhCollectQueryData")
	procPdhGetFormattedCounterArray = pdh.NewProc("PdhGetFormattedCounterArrayW")
	procPdhCloseQuery               = pdh.NewProc("PdhCloseQuery")
)

const (
	pdhFmtDouble   = 0x00000200
	pdhFmtNoCap100 = 0x00008000
	pdhMoreData    = 0x800007D2
	pdhNoData      = 0x800007D5

	pdhCStatusValidData = 0x00000000
	pdhCStatusNewData   = 0x00000001

	// gpuCounterPath is one counter per graphics engine per process, such as
	// "pid_1234_luid_0x00000000_0x0000D1A3_phys_0_eng_3_engtype_3D". Its
	// English name works on every Windows language.
	gpuCounterPath = `\GPU Engine(*)\Utilization Percentage`

	// gpuRefreshReads is how often the list of processes using the graphics
	// card is rebuilt, so programs that start during a recording are picked up.
	gpuRefreshReads = 12
)

// pdhItem is Windows' PDH_FMT_COUNTERVALUE_ITEM_W holding a double, as laid
// out on 64-bit Windows.
type pdhItem struct {
	name   *uint16
	status uint32
	_      uint32
	value  float64
}

// gpuCounter reads each process's graphics card use. It needs Windows 10
// from late 2017 or newer with a current graphics driver; elsewhere,
// newGPUCounter returns nil and the monitor records everything else.
type gpuCounter struct {
	query   uintptr
	counter uintptr
	reads   int
}

func newGPUCounter() *gpuCounter {
	g := &gpuCounter{}
	if !g.open() {
		return nil
	}
	return g
}

// open starts a new query and takes its first reading. Utilization is
// measured between two readings, so the next read has the numbers.
func (g *gpuCounter) open() bool {
	if procPdhOpenQuery.Find() != nil {
		return false
	}
	var query uintptr
	if r, _, _ := procPdhOpenQuery.Call(0, 0, uintptr(unsafe.Pointer(&query))); r != 0 {
		return false
	}
	path, err := windows.UTF16PtrFromString(gpuCounterPath)
	if err != nil {
		procPdhCloseQuery.Call(query)
		return false
	}
	var counter uintptr
	if r, _, _ := procPdhAddEnglishCounter.Call(query, uintptr(unsafe.Pointer(path)), 0,
		uintptr(unsafe.Pointer(&counter))); r != 0 {
		procPdhCloseQuery.Call(query)
		return false
	}
	procPdhCollectQueryData.Call(query)
	g.query, g.counter = query, counter
	return true
}

func (g *gpuCounter) close() {
	if g.query != 0 {
		procPdhCloseQuery.Call(g.query)
		g.query = 0
	}
}

// read returns each process's graphics card use since the last read, by
// PID: the busiest engine it used, like Task Manager's GPU column. It
// returns nil when Windows does not answer.
func (g *gpuCounter) read() map[uint32]float64 {
	if g.query == 0 {
		return nil
	}
	use := g.collect()
	g.reads++
	if g.reads%gpuRefreshReads == 0 {
		// Rebuild after reading, so the next read still has numbers.
		g.close()
		g.open()
	}
	return use
}

func (g *gpuCounter) collect() map[uint32]float64 {
	if r, _, _ := procPdhCollectQueryData.Call(g.query); r != 0 {
		return nil
	}
	const format = pdhFmtDouble | pdhFmtNoCap100
	var size, count uint32
	r, _, _ := procPdhGetFormattedCounterArray.Call(g.counter, format,
		uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
	switch {
	case uint32(r) == pdhNoData || (r == 0 && count == 0):
		return map[uint32]float64{} // nothing is using the graphics card
	case uint32(r) != pdhMoreData || size == 0:
		return nil
	}
	buffer := make([]uint64, (size+7)/8) // 8-byte aligned, as the items need
	r, _, _ = procPdhGetFormattedCounterArray.Call(g.counter, format,
		uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buffer[0])))
	if r != 0 {
		return nil
	}
	use := map[uint32]float64{}
	for _, item := range unsafe.Slice((*pdhItem)(unsafe.Pointer(&buffer[0])), count) {
		if item.status != pdhCStatusValidData && item.status != pdhCStatusNewData {
			continue
		}
		pid, ok := gpuInstancePID(windows.UTF16PtrToString(item.name))
		if !ok || pid == 0 {
			continue
		}
		use[pid] = min(max(use[pid], item.value), 100)
	}
	runtime.KeepAlive(buffer) // the item names point into it
	return use
}

// gpuInstancePID reads the process ID from a counter instance name such as
// "pid_1234_luid_0x00000000_0x0000D1A3_phys_0_eng_3_engtype_3D".
func gpuInstancePID(name string) (uint32, bool) {
	rest, ok := strings.CutPrefix(strings.ToLower(name), "pid_")
	if !ok {
		return 0, false
	}
	digits, _, _ := strings.Cut(rest, "_")
	pid, err := strconv.ParseUint(digits, 10, 32)
	return uint32(pid), err == nil
}
