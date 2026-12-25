package debug

import (
	"moxieout/moxierun"
	"moxieout/time"
)

type GCStats struct {
	LastGC         time.Time
	NumGC          int64
	PauseTotal     time.Duration
	Pause          []time.Duration
	PauseEnd       []time.Time
	PauseQuantiles []time.Duration
}

func ReadGCStats(stats *GCStats) {
}

func FreeOSMemory() {
}

func SetMaxThreads(threads int32) (out int32) { return threads }

func SetPanicOnFault(enabled bool) (out bool) { return enabled }

func WriteHeapDump(fd uintptr) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname WriteHeapDump is not implemented"))
}

func SetTraceback(level []byte) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname SetTraceback is not implemented"))
}

func SetMemoryLimit(limit int64) (out int64) { return limit }

//mxtogo:generated stringer
func (v GCStats) String() string {
	return string(moxierun.Render(v))
}
