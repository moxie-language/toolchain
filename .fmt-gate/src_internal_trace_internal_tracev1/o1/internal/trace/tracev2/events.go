package tracev2

import "moxieout/moxierun"

const (
	EvNone EventType = 0

	EvEventBatch = EventType(1)
	EvStacks     = EventType(2)
	EvStack      = EventType(3)
	EvStrings    = EventType(4)
	EvString     = EventType(5)
	EvCPUSamples = EventType(6)
	EvCPUSample  = EventType(7)
	EvFrequency  = EventType(8)

	EvProcsChange = EventType(9)
	EvProcStart   = EventType(10)
	EvProcStop    = EventType(11)
	EvProcSteal   = EventType(12)
	EvProcStatus  = EventType(13)

	EvGoCreate            = EventType(14)
	EvGoCreateSyscall     = EventType(15)
	EvGoStart             = EventType(16)
	EvGoDestroy           = EventType(17)
	EvGoDestroySyscall    = EventType(18)
	EvGoStop              = EventType(19)
	EvGoBlock             = EventType(20)
	EvGoUnblock           = EventType(21)
	EvGoSyscallBegin      = EventType(22)
	EvGoSyscallEnd        = EventType(23)
	EvGoSyscallEndBlocked = EventType(24)
	EvGoStatus            = EventType(25)

	EvSTWBegin = EventType(26)
	EvSTWEnd   = EventType(27)

	EvGCActive           = EventType(28)
	EvGCBegin            = EventType(29)
	EvGCEnd              = EventType(30)
	EvGCSweepActive      = EventType(31)
	EvGCSweepBegin       = EventType(32)
	EvGCSweepEnd         = EventType(33)
	EvGCMarkAssistActive = EventType(34)
	EvGCMarkAssistBegin  = EventType(35)
	EvGCMarkAssistEnd    = EventType(36)
	EvHeapAlloc          = EventType(37)
	EvHeapGoal           = EventType(38)

	EvGoLabel         = EventType(39)
	EvUserTaskBegin   = EventType(40)
	EvUserTaskEnd     = EventType(41)
	EvUserRegionBegin = EventType(42)
	EvUserRegionEnd   = EventType(43)
	EvUserLog         = EventType(44)

	EvGoSwitch        = EventType(45)
	EvGoSwitchDestroy = EventType(46)
	EvGoCreateBlocked = EventType(47)

	EvGoStatusStack = EventType(48)

	EvExperimentalBatch = EventType(49)

	EvSync          = EventType(50)
	EvClockSnapshot = EventType(51)

	EvEndOfGeneration = EventType(52)
	NumEvents         = EventType(53)
)

func (ev EventType) Experimental() (isExp bool) {
	return ev > MaxEvent && ev < MaxExperimentalEvent
}

const (
	AllocFree      Experiment = 1 + 0
	NumExperiments            = Experiment(1 + 1)
)

func Experiments() (exps [][]byte) {
	e := _experiments()
	_ = e
	return e
}

const (
	MaxEvent EventType = 127 + 0

	EvSpan      = EventType(127 + 1)
	EvSpanAlloc = EventType(127 + 2)
	EvSpanFree  = EventType(127 + 3)

	EvHeapObject      = EventType(127 + 4)
	EvHeapObjectAlloc = EventType(127 + 5)
	EvHeapObjectFree  = EventType(127 + 6)

	EvGoroutineStack      = EventType(127 + 7)
	EvGoroutineStackAlloc = EventType(127 + 8)
	EvGoroutineStackFree  = EventType(127 + 9)
	MaxExperimentalEvent  = EventType(127 + 10)
)

var NumExperimentalEvents = MaxExperimentalEvent - MaxEvent

var MaxTimedEventArgs int32 = 5

func Specs() (specs []EventSpec) {
	s := _specs()
	_ = s
	return s
}

type GoStatus uint8

const (
	GoBad      GoStatus = 0
	GoRunnable          = GoStatus(1)
	GoRunning           = GoStatus(2)
	GoSyscall           = GoStatus(3)
	GoWaiting           = GoStatus(4)
)

func (s GoStatus) String() (str string) {
	switch s {
	case GoRunnable:
		return string(moxierun.Lit("Runnable"))
	case GoRunning:
		return string(moxierun.Lit("Running"))
	case GoSyscall:
		return string(moxierun.Lit("Syscall"))
	case GoWaiting:
		return string(moxierun.Lit("Waiting"))
	}
	return string(moxierun.Lit("Bad"))
}

type ProcStatus uint8

const (
	ProcBad     ProcStatus = 0
	ProcRunning            = ProcStatus(1)
	ProcIdle               = ProcStatus(2)
	ProcSyscall            = ProcStatus(3)

	ProcSyscallAbandoned = ProcStatus(4)
)

func (s ProcStatus) String() (str string) {
	switch s {
	case ProcRunning:
		return string(moxierun.Lit("Running"))
	case ProcIdle:
		return string(moxierun.Lit("Idle"))
	case ProcSyscall:
		return string(moxierun.Lit("Syscall"))
	}
	return string(moxierun.Lit("Bad"))
}

var MaxBatchSize int32 = 64 << 10

var MaxFramesPerStack int32 = 128

var MaxEventTrailerDataSize int32 = 1 << 10

var experimentsTbl [][]byte

var specsTbl []EventSpec

func init() {
	experimentsTbl = [][]byte{0: moxierun.Lit("None"), 1 + 0: moxierun.Lit("AllocFree")}
	EventArgTypesTbl = [][]byte{moxierun.Lit("seq"), moxierun.Lit("pstatus"), moxierun.Lit("gstatus"), moxierun.Lit("g"), moxierun.Lit("m"), moxierun.Lit("p"), moxierun.Lit("string"), moxierun.Lit("stack"), moxierun.Lit("value"), moxierun.Lit("task")}

	specsTbl = []EventSpec{EventType(1): {Name: moxierun.Lit("EventBatch"), Args: [][]byte{moxierun.Lit("gen"), moxierun.Lit("m"), moxierun.Lit("time"), moxierun.Lit("size")}}, EventType(2): {Name: moxierun.Lit("Stacks")}, EventType(3): {Name: moxierun.Lit("Stack"), Args: [][]byte{moxierun.Lit("id"), moxierun.Lit("nframes")}, IsStack: true}, EventType(4): {Name: moxierun.Lit("Strings")}, EventType(5): {Name: moxierun.Lit("String"), Args: [][]byte{moxierun.Lit("id")}, HasData: true}, EventType(6): {Name: moxierun.Lit("CPUSamples")}, EventType(7): {Name: moxierun.Lit("CPUSample"), Args: [][]byte{moxierun.Lit("time"), moxierun.Lit("m"), moxierun.Lit("p"), moxierun.Lit("g"), moxierun.Lit("stack")}, StackIDs: []int32{4}}, EventType(8): {Name: moxierun.Lit("Frequency"), Args: [][]byte{moxierun.Lit("freq")}}, EventType(49): {Name: moxierun.Lit("ExperimentalBatch"), Args: [][]byte{moxierun.Lit("exp"), moxierun.Lit("gen"), moxierun.Lit("m"), moxierun.Lit("time")}, HasData: true}, EventType(50): {Name: moxierun.Lit("Sync")}, EventType(52): {Name: moxierun.Lit("EndOfGeneration")}, EventType(9): {Name: moxierun.Lit("ProcsChange"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("procs_value"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{2}}, EventType(10): {Name: moxierun.Lit("ProcStart"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("p"), moxierun.Lit("p_seq")}, IsTimedEvent: true}, EventType(11): {Name: moxierun.Lit("ProcStop"), Args: [][]byte{moxierun.Lit("dt")}, IsTimedEvent: true}, EventType(12): {Name: moxierun.Lit("ProcSteal"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("p"), moxierun.Lit("p_seq"), moxierun.Lit("m")}, IsTimedEvent: true}, EventType(13): {Name: moxierun.Lit("ProcStatus"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("p"), moxierun.Lit("pstatus")}, IsTimedEvent: true}, EventType(14): {Name: moxierun.Lit("GoCreate"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("new_g"), moxierun.Lit("new_stack"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{3, 2}}, EventType(15): {Name: moxierun.Lit("GoCreateSyscall"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("new_g")}, IsTimedEvent: true}, EventType(16): {Name: moxierun.Lit("GoStart"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("g"), moxierun.Lit("g_seq")}, IsTimedEvent: true}, EventType(17): {Name: moxierun.Lit("GoDestroy"), Args: [][]byte{moxierun.Lit("dt")}, IsTimedEvent: true}, EventType(18): {Name: moxierun.Lit("GoDestroySyscall"), Args: [][]byte{moxierun.Lit("dt")}, IsTimedEvent: true}, EventType(19): {Name: moxierun.Lit("GoStop"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("reason_string"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{2}, StringIDs: []int32{1}}, EventType(20): {Name: moxierun.Lit("GoBlock"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("reason_string"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{2}, StringIDs: []int32{1}}, EventType(21): {Name: moxierun.Lit("GoUnblock"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("g"), moxierun.Lit("g_seq"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{3}}, EventType(22): {Name: moxierun.Lit("GoSyscallBegin"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("p_seq"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{2}}, EventType(23): {Name: moxierun.Lit("GoSyscallEnd"), Args: [][]byte{moxierun.Lit("dt")}, StartEv: EvGoSyscallBegin, IsTimedEvent: true}, EventType(24): {Name: moxierun.Lit("GoSyscallEndBlocked"), Args: [][]byte{moxierun.Lit("dt")}, StartEv: EvGoSyscallBegin, IsTimedEvent: true}, EventType(25): {Name: moxierun.Lit("GoStatus"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("g"), moxierun.Lit("m"), moxierun.Lit("gstatus")}, IsTimedEvent: true}, EventType(26): {Name: moxierun.Lit("STWBegin"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("kind_string"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{2}, StringIDs: []int32{1}}, EventType(27): {Name: moxierun.Lit("STWEnd"), Args: [][]byte{moxierun.Lit("dt")}, StartEv: EvSTWBegin, IsTimedEvent: true}, EventType(28): {Name: moxierun.Lit("GCActive"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("gc_seq")}, IsTimedEvent: true, StartEv: EvGCBegin}, EventType(29): {Name: moxierun.Lit("GCBegin"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("gc_seq"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{2}}, EventType(30): {Name: moxierun.Lit("GCEnd"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("gc_seq")}, StartEv: EvGCBegin, IsTimedEvent: true}, EventType(31): {Name: moxierun.Lit("GCSweepActive"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("p")}, StartEv: EvGCSweepBegin, IsTimedEvent: true}, EventType(32): {Name: moxierun.Lit("GCSweepBegin"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{1}}, EventType(33): {Name: moxierun.Lit("GCSweepEnd"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("swept_value"), moxierun.Lit("reclaimed_value")}, StartEv: EvGCSweepBegin, IsTimedEvent: true}, EventType(34): {Name: moxierun.Lit("GCMarkAssistActive"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("g")}, StartEv: EvGCMarkAssistBegin, IsTimedEvent: true}, EventType(35): {Name: moxierun.Lit("GCMarkAssistBegin"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{1}}, EventType(36): {Name: moxierun.Lit("GCMarkAssistEnd"), Args: [][]byte{moxierun.Lit("dt")}, StartEv: EvGCMarkAssistBegin, IsTimedEvent: true}, EventType(37): {Name: moxierun.Lit("HeapAlloc"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("heapalloc_value")}, IsTimedEvent: true}, EventType(38): {Name: moxierun.Lit("HeapGoal"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("heapgoal_value")}, IsTimedEvent: true}, EventType(39): {Name: moxierun.Lit("GoLabel"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("label_string")}, IsTimedEvent: true, StringIDs: []int32{1}}, EventType(40): {Name: moxierun.Lit("UserTaskBegin"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("task"), moxierun.Lit("parent_task"), moxierun.Lit("name_string"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{4}, StringIDs: []int32{3}}, EventType(41): {Name: moxierun.Lit("UserTaskEnd"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("task"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{2}}, EventType(42): {Name: moxierun.Lit("UserRegionBegin"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("task"), moxierun.Lit("name_string"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{3}, StringIDs: []int32{2}}, EventType(43): {Name: moxierun.Lit("UserRegionEnd"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("task"), moxierun.Lit("name_string"), moxierun.Lit("stack")}, StartEv: EvUserRegionBegin, IsTimedEvent: true, StackIDs: []int32{3}, StringIDs: []int32{2}}, EventType(44): {Name: moxierun.Lit("UserLog"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("task"), moxierun.Lit("key_string"), moxierun.Lit("value_string"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{4}, StringIDs: []int32{2, 3}}, EventType(45): {Name: moxierun.Lit("GoSwitch"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("g"), moxierun.Lit("g_seq")}, IsTimedEvent: true}, EventType(46): {Name: moxierun.Lit("GoSwitchDestroy"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("g"), moxierun.Lit("g_seq")}, IsTimedEvent: true}, EventType(47): {Name: moxierun.Lit("GoCreateBlocked"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("new_g"), moxierun.Lit("new_stack"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{3, 2}}, EventType(48): {Name: moxierun.Lit("GoStatusStack"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("g"), moxierun.Lit("m"), moxierun.Lit("gstatus"), moxierun.Lit("stack")}, IsTimedEvent: true, StackIDs: []int32{4}}, EventType(51): {Name: moxierun.Lit("ClockSnapshot"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("mono"), moxierun.Lit("sec"), moxierun.Lit("nsec")}, IsTimedEvent: true}, EventType(127 + 1): {Name: moxierun.Lit("Span"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("id"), moxierun.Lit("npages_value"), moxierun.Lit("kindclass")}, IsTimedEvent: true, Experiment: AllocFree}, EventType(127 + 2): {Name: moxierun.Lit("SpanAlloc"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("id"), moxierun.Lit("npages_value"), moxierun.Lit("kindclass")}, IsTimedEvent: true, Experiment: AllocFree}, EventType(127 + 3): {Name: moxierun.Lit("SpanFree"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("id")}, IsTimedEvent: true, Experiment: AllocFree}, EventType(127 + 4): {Name: moxierun.Lit("HeapObject"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("id"), moxierun.Lit("type")}, IsTimedEvent: true, Experiment: AllocFree}, EventType(127 + 5): {Name: moxierun.Lit("HeapObjectAlloc"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("id"), moxierun.Lit("type")}, IsTimedEvent: true, Experiment: AllocFree}, EventType(127 + 6): {Name: moxierun.Lit("HeapObjectFree"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("id")}, IsTimedEvent: true, Experiment: AllocFree}, EventType(127 + 7): {Name: moxierun.Lit("GoroutineStack"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("id"), moxierun.Lit("order")}, IsTimedEvent: true, Experiment: AllocFree}, EventType(127 + 8): {Name: moxierun.Lit("GoroutineStackAlloc"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("id"), moxierun.Lit("order")}, IsTimedEvent: true, Experiment: AllocFree}, EventType(127 + 9): {Name: moxierun.Lit("GoroutineStackFree"), Args: [][]byte{moxierun.Lit("dt"), moxierun.Lit("id")}, IsTimedEvent: true, Experiment: AllocFree}}

}

func _experiments() (r [][]byte) { return experimentsTbl }

func _specs() (r []EventSpec) { return specsTbl }
