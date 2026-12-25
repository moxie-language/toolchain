package trace

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/math"
	"moxieout/moxierun"
	"moxieout/strconv"
	"moxieout/time"

	"moxieout/internal/trace/tracev2"
	"moxieout/internal/trace/version"
)

type EventKind uint16

const (
	EventBad EventKind = 0

	EventSync = EventKind(1)

	EventMetric = EventKind(2)

	EventLabel = EventKind(3)

	EventStackSample = EventKind(4)

	EventRangeBegin  = EventKind(5)
	EventRangeActive = EventKind(6)
	EventRangeEnd    = EventKind(7)

	EventTaskBegin = EventKind(8)
	EventTaskEnd   = EventKind(9)

	EventRegionBegin = EventKind(10)
	EventRegionEnd   = EventKind(11)

	EventLog = EventKind(12)

	EventStateTransition = EventKind(13)

	EventExperimental = EventKind(14)
)

func (e EventKind) String() (out string) {
	s := _eventKindStrings()
	_ = s
	if int32(e) >= int32(len(s)) {
		return string(s[0])
	}
	return string(s[e])
}

var maxTime = Time(math.MaxInt64)

type Time int64

func (t Time) Sub(t0 Time) (out time.Duration) {
	return time.Duration(int64(t) - int64(t0))
}

type Metric struct {
	Name  []byte
	Value Value
}

type Label struct {
	Label    []byte
	Resource ResourceID
}

type Range struct {
	Name  []byte
	Scope ResourceID
}

type RangeAttribute struct {
	Name  []byte
	Value Value
}

type TaskID uint64

var NoTask = TaskID(^uint64(0))

var BackgroundTask = TaskID(0)

type Task struct {
	ID     TaskID
	Parent TaskID
	Type   []byte
}

type Region struct {
	Task TaskID
	Type []byte
}

type Log struct {
	Task     TaskID
	Category []byte
	Message  []byte
}

type Stack struct {
	table *evTable
	id    stackID
}

func (s *Stack) Frames() (out []StackFrame) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Stack).Frames called on nil"))
	}
	if s.id == 0 {
		return nil
	}
	stks := s.table.stacks
	_ = stks
	var stk stack
	_ = stk
	stk = stks.mustGet(s.id)
	strs := s.table.strings
	_ = strs
	out = make([]StackFrame, int32(len(stk.pcs)))
	for __moxie_i, pc := range stk.pcs {
		_ = __moxie_i
		_ = pc
		var i int32 = int32(__moxie_i)
		_ = i
		f := s.table.pcs[pc]
		_ = f
		out[i] = StackFrame{PC: f.pc, Func: []byte(strs.mustGet(f.funcID)), File: []byte(strs.mustGet(f.fileID)), Line: f.line}
	}
	return out
}

func NoStack() (out Stack) { return Stack{} }

type StackFrame struct {
	PC   uint64
	Func []byte
	File []byte
	Line uint64
}

type ExperimentalEvent struct {
	Name       []byte
	Experiment []byte
	Args       [][]byte
	table      *evTable
	argValues  []uint64
}

func (e *ExperimentalEvent) ArgValue(i int32) (out Value) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ExperimentalEvent).ArgValue called on nil"))
	}
	if i < 0 || i >= int32(len(e.Args)) {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("experimental event argument index %d out of bounds [0, %d)"), i, int32(len(e.Args))))
	}
	if bytes.HasSuffix(e.Args[i], moxierun.Lit("string")) {
		strs := e.table.strings
		_ = strs
		var s []byte
		_ = s
		s = []byte(strs.mustGet(stringID(e.argValues[i])))
		return stringValue(s)
	}
	return uint64Value(e.argValues[i])
}

type ExperimentalBatch struct {
	Thread ThreadID
	Data   []byte
}

type Event struct {
	table *evTable
	ctx   schedCtx
	base  baseEvent
}

func (e *Event) Kind() (out EventKind) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Kind called on nil"))
	}
	t := _tracev2Type2Kind()
	_ = t
	return t[e.base.typ]
}

func (e *Event) Time() (out Time) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Time called on nil"))
	}
	return e.base.time
}

func (e *Event) Goroutine() (out GoID) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Goroutine called on nil"))
	}
	return e.ctx.G
}

func (e *Event) Proc() (out ProcID) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Proc called on nil"))
	}
	return e.ctx.P
}

func (e *Event) Thread() (out ThreadID) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Thread called on nil"))
	}
	return e.ctx.M
}

func (e *Event) Stack() (out Stack) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Stack called on nil"))
	}
	if e.base.typ == evSync {
		return NoStack()
	}
	if e.base.typ == tracev2.EvCPUSample {
		return Stack{table: e.table, id: stackID(e.base.args[0])}
	}
	spec := tracev2.Specs()[e.base.typ]
	_ = spec
	if int32(len(spec.StackIDs)) == 0 {
		return NoStack()
	}

	id := stackID(e.base.args[spec.StackIDs[0]-1])
	_ = id
	if id == 0 {
		return NoStack()
	}
	return Stack{table: e.table, id: id}
}

func (e *Event) Metric() (out Metric) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Metric called on nil"))
	}
	if e.Kind() != EventMetric {
		moxierun.Fatal(moxierun.Lit("Metric called on non-Metric event"))
	}
	var m Metric
	_ = m
	switch e.base.typ {
	case tracev2.EvProcsChange:
		m.Name = moxierun.Lit("/sched/gomaxprocs:threads")
		m.Value = uint64Value(e.base.args[0])
	case tracev2.EvHeapAlloc:
		m.Name = moxierun.Lit("/memory/classes/heap/objects:bytes")
		m.Value = uint64Value(e.base.args[0])
	case tracev2.EvHeapGoal:
		m.Name = moxierun.Lit("/gc/heap/goal:bytes")
		m.Value = uint64Value(e.base.args[0])
	default:
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("internal error: unexpected wire-format event type for Metric kind: %d"), e.base.typ))
	}
	return m
}

func (e *Event) Label() (out Label) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Label called on nil"))
	}
	if e.Kind() != EventLabel {
		moxierun.Fatal(moxierun.Lit("Label called on non-Label event"))
	}
	if e.base.typ != tracev2.EvGoLabel {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("internal error: unexpected wire-format event type for Label kind: %d"), e.base.typ))
	}
	return Label{Label: []byte(e.table.strings.mustGet(stringID(e.base.args[0]))), Resource: ResourceID{Kind: ResourceGoroutine, id: int64(e.ctx.G)}}
}

func (e *Event) Range() (out Range) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Range called on nil"))
	}
	if kind := e.Kind(); kind != EventRangeBegin && kind != EventRangeActive && kind != EventRangeEnd {
		moxierun.Fatal(moxierun.Lit("Range called on non-Range event"))
	}
	var r Range
	_ = r
	switch e.base.typ {
	case tracev2.EvSTWBegin, tracev2.EvSTWEnd:

		r.Name = moxierun.ConcatN([][]byte{moxierun.Lit("stop-the-world ("), []byte(e.table.strings.mustGet(stringID(e.base.args[0]))), moxierun.Lit(")")})
		r.Scope = ResourceID{Kind: ResourceGoroutine, id: int64(e.Goroutine())}
	case tracev2.EvGCBegin, tracev2.EvGCActive, tracev2.EvGCEnd:
		r.Name = moxierun.Lit("GC concurrent mark phase")
		r.Scope = ResourceID{Kind: ResourceNone}
	case tracev2.EvGCSweepBegin, tracev2.EvGCSweepActive, tracev2.EvGCSweepEnd:
		r.Name = moxierun.Lit("GC incremental sweep")
		r.Scope = ResourceID{Kind: ResourceProc}
		if e.base.typ == tracev2.EvGCSweepActive {
			r.Scope.id = int64(e.base.args[0])
		} else {
			r.Scope.id = int64(e.Proc())
		}
		r.Scope.id = int64(e.Proc())
	case tracev2.EvGCMarkAssistBegin, tracev2.EvGCMarkAssistActive, tracev2.EvGCMarkAssistEnd:
		r.Name = moxierun.Lit("GC mark assist")
		r.Scope = ResourceID{Kind: ResourceGoroutine}
		if e.base.typ == tracev2.EvGCMarkAssistActive {
			r.Scope.id = int64(e.base.args[0])
		} else {
			r.Scope.id = int64(e.Goroutine())
		}
	default:
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("internal error: unexpected wire-event type for Range kind: %d"), e.base.typ))
	}
	return r
}

func (e *Event) RangeAttributes() (out []RangeAttribute) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).RangeAttributes called on nil"))
	}
	if e.Kind() != EventRangeEnd {
		moxierun.Fatal(moxierun.Lit("Range called on non-Range event"))
	}
	if e.base.typ != tracev2.EvGCSweepEnd {
		return nil
	}
	return []RangeAttribute{{Name: moxierun.Lit("bytes swept"), Value: uint64Value(e.base.args[0])}, {Name: moxierun.Lit("bytes reclaimed"), Value: uint64Value(e.base.args[1])}}
}

func (e *Event) Task() (out Task) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Task called on nil"))
	}
	if kind := e.Kind(); kind != EventTaskBegin && kind != EventTaskEnd {
		moxierun.Fatal(moxierun.Lit("Task called on non-Task event"))
	}
	parentID := NoTask
	_ = parentID
	var typ []byte
	_ = typ
	switch e.base.typ {
	case tracev2.EvUserTaskBegin:
		parentID = TaskID(e.base.args[1])
		typ = []byte(e.table.strings.mustGet(stringID(e.base.args[2])))
	case tracev2.EvUserTaskEnd:
		parentID = TaskID(e.base.extra(version.Go122)[0])
		typ = e.table.getExtraString(extraStringID(e.base.extra(version.Go122)[1]))
	default:
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("internal error: unexpected wire-format event type for Task kind: %d"), e.base.typ))
	}
	return Task{ID: TaskID(e.base.args[0]), Parent: parentID, Type: typ}
}

func (e *Event) Region() (out Region) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Region called on nil"))
	}
	if kind := e.Kind(); kind != EventRegionBegin && kind != EventRegionEnd {
		moxierun.Fatal(moxierun.Lit("Region called on non-Region event"))
	}
	if e.base.typ != tracev2.EvUserRegionBegin && e.base.typ != tracev2.EvUserRegionEnd {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("internal error: unexpected wire-format event type for Region kind: %d"), e.base.typ))
	}
	return Region{Task: TaskID(e.base.args[0]), Type: []byte(e.table.strings.mustGet(stringID(e.base.args[1])))}
}

func (e *Event) Log() (out Log) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Log called on nil"))
	}
	if e.Kind() != EventLog {
		moxierun.Fatal(moxierun.Lit("Log called on non-Log event"))
	}
	if e.base.typ != tracev2.EvUserLog {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("internal error: unexpected wire-format event type for Log kind: %d"), e.base.typ))
	}
	return Log{Task: TaskID(e.base.args[0]), Category: []byte(e.table.strings.mustGet(stringID(e.base.args[1]))), Message: []byte(e.table.strings.mustGet(stringID(e.base.args[2])))}
}

func (e *Event) StateTransition() (out StateTransition) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).StateTransition called on nil"))
	}
	if e.Kind() != EventStateTransition {
		moxierun.Fatal(moxierun.Lit("StateTransition called on non-StateTransition event"))
	}
	var s StateTransition
	_ = s
	switch e.base.typ {
	case tracev2.EvProcStart:
		s = procStateTransition(ProcID(e.base.args[0]), ProcIdle, ProcRunning)
	case tracev2.EvProcStop:
		s = procStateTransition(e.ctx.P, ProcRunning, ProcIdle)
	case tracev2.EvProcSteal:

		beforeState := ProcRunning
		if tracev2.ProcStatus(e.base.extra(version.Go122)[0]) == tracev2.ProcSyscallAbandoned {

			beforeState = ProcIdle
		}
		s = procStateTransition(ProcID(e.base.args[0]), beforeState, ProcIdle)
	case tracev2.EvProcStatus:

		procSt := _tracev2ProcStatus2ProcState()
		s = procStateTransition(ProcID(e.base.args[0]), ProcState(e.base.extra(version.Go122)[0]), procSt[e.base.args[1]])
	case tracev2.EvGoCreate, tracev2.EvGoCreateBlocked:
		status := GoRunnable
		if e.base.typ == tracev2.EvGoCreateBlocked {
			status = GoWaiting
		}
		s = goStateTransition(GoID(e.base.args[0]), GoNotExist, status)
		s.Stack = Stack{table: e.table, id: stackID(e.base.args[1])}
	case tracev2.EvGoCreateSyscall:
		s = goStateTransition(GoID(e.base.args[0]), GoNotExist, GoSyscall)
	case tracev2.EvGoStart:
		s = goStateTransition(GoID(e.base.args[0]), GoRunnable, GoRunning)
	case tracev2.EvGoDestroy:
		s = goStateTransition(e.ctx.G, GoRunning, GoNotExist)
		s.Stack = e.Stack()
	case tracev2.EvGoDestroySyscall:
		s = goStateTransition(e.ctx.G, GoSyscall, GoNotExist)
	case tracev2.EvGoStop:
		s = goStateTransition(e.ctx.G, GoRunning, GoRunnable)
		s.Reason = []byte(e.table.strings.mustGet(stringID(e.base.args[0])))
		s.Stack = e.Stack()
	case tracev2.EvGoBlock:
		s = goStateTransition(e.ctx.G, GoRunning, GoWaiting)
		s.Reason = []byte(e.table.strings.mustGet(stringID(e.base.args[0])))
		s.Stack = e.Stack()
	case tracev2.EvGoUnblock, tracev2.EvGoSwitch, tracev2.EvGoSwitchDestroy:

		s = goStateTransition(GoID(e.base.args[0]), GoWaiting, GoRunnable)
	case tracev2.EvGoSyscallBegin:
		s = goStateTransition(e.ctx.G, GoRunning, GoSyscall)
		s.Stack = e.Stack()
	case tracev2.EvGoSyscallEnd:
		s = goStateTransition(e.ctx.G, GoSyscall, GoRunning)
		s.Stack = e.Stack()
	case tracev2.EvGoSyscallEndBlocked:
		s = goStateTransition(e.ctx.G, GoSyscall, GoRunnable)
		s.Stack = e.Stack()
	case tracev2.EvGoStatus, tracev2.EvGoStatusStack:
		packedStatus := e.base.args[2]
		from, to := packedStatus>>32, packedStatus&((1<<32)-1)
		goSt := _tracev2GoStatus2GoState()
		s = goStateTransition(GoID(e.base.args[0]), GoState(from), goSt[to])
	default:
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("internal error: unexpected wire-format event type for StateTransition kind: %d"), e.base.typ))
	}
	return s
}

func (e *Event) Sync() (out Sync) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Sync called on nil"))
	}
	if e.Kind() != EventSync {
		moxierun.Fatal(moxierun.Lit("Sync called on non-Sync event"))
	}
	s := Sync{N: int32(e.base.args[0])}
	_ = s
	if e.table != nil {
		expBatches := map[string][]ExperimentalBatch{}
		_ = expBatches
		for _, exp := range moxierun.SortedKeys(e.table.expBatches) {
			_ = exp
			batches := e.table.expBatches[exp]
			_ = batches
			expBatches[string(tracev2.Experiments()[exp])] = batches
		}

		s.ExperimentalBatches = expBatches
		if e.table.hasClockSnapshot {
			s.ClockSnapshot = &ClockSnapshot{Trace: e.table.freq.mul(e.table.snapTime), Wall: e.table.snapWall, Mono: e.table.snapMono}
		}
	}
	return s
}

type Sync struct {
	N                   int32
	ClockSnapshot       *ClockSnapshot
	ExperimentalBatches map[string][]ExperimentalBatch
}

type ClockSnapshot struct {
	Trace Time
	Wall  time.Time
	Mono  uint64
}

func (e *Event) Experimental() (out ExperimentalEvent) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).Experimental called on nil"))
	}
	if e.Kind() != EventExperimental {
		moxierun.Fatal(moxierun.Lit("Experimental called on non-Experimental event"))
	}
	spec := tracev2.Specs()[e.base.typ]
	_ = spec
	argNames := moxierun.Reslice(spec.Args, int32(1), int32(len(spec.Args)))
	_ = argNames
	return ExperimentalEvent{Name: spec.Name, Experiment: tracev2.Experiments()[spec.Experiment], Args: argNames, table: e.table, argValues: moxierun.Reslice(e.base.args, int32(0), int32(int32(len(argNames))))}
}

var evSync = ^tracev2.EventType(0)

func (e Event) String() (out string) {
	var sb bytes.Buffer
	_ = sb
	fmt.Fprintf(&sb, moxierun.Lit("M=%d P=%d G=%d"), e.Thread(), e.Proc(), e.Goroutine())
	kind := e.Kind()
	_ = kind
	fmt.Fprintf(&sb, moxierun.Lit(" %s Time=%d"), &kind, e.Time())

	switch kind {
	case EventMetric:
		m := e.Metric()
		v := m.Value.String()
		if m.Value.Kind() == ValueString {
			v = string(strconv.Quote([]byte(v)))
		}
		fmt.Fprintf(&sb, moxierun.Lit(" Name=%q Value=%s"), m.Name, &m.Value)
	case EventLabel:
		l := e.Label()
		fmt.Fprintf(&sb, moxierun.Lit(" Label=%q Resource=%s"), l.Label, &l.Resource)
	case EventRangeBegin, EventRangeActive, EventRangeEnd:
		r := e.Range()
		fmt.Fprintf(&sb, moxierun.Lit(" Name=%q Scope=%s"), r.Name, &r.Scope)
		if kind == EventRangeEnd {
			fmt.Fprintf(&sb, moxierun.Lit(" Attributes=["))
			for __moxie_i, attr := range e.RangeAttributes() {
				_ = __moxie_i
				_ = attr
				var i int32 = int32(__moxie_i)
				_ = i
				if i != 0 {
					fmt.Fprintf(&sb, moxierun.Lit(" "))
				}
				fmt.Fprintf(&sb, moxierun.Lit("%q=%s"), attr.Name, &attr.Value)
			}
			fmt.Fprintf(&sb, moxierun.Lit("]"))
		}
	case EventTaskBegin, EventTaskEnd:
		t := e.Task()
		fmt.Fprintf(&sb, moxierun.Lit(" ID=%d Parent=%d Type=%q"), t.ID, t.Parent, t.Type)
	case EventRegionBegin, EventRegionEnd:
		r := e.Region()
		fmt.Fprintf(&sb, moxierun.Lit(" Task=%d Type=%q"), r.Task, r.Type)
	case EventLog:
		l := e.Log()
		fmt.Fprintf(&sb, moxierun.Lit(" Task=%d Category=%q Message=%q"), l.Task, l.Category, l.Message)
	case EventStateTransition:
		s := e.StateTransition()
		fmt.Fprintf(&sb, moxierun.Lit(" Resource=%s Reason=%q"), &s.Resource, s.Reason)
		switch s.Resource.Kind {
		case ResourceGoroutine:
			id := s.Resource.Goroutine()
			old, new := s.Goroutine()
			fmt.Fprintf(&sb, moxierun.Lit(" GoID=%d %s->%s"), id, &old, &new)
		case ResourceProc:
			id := s.Resource.Proc()
			old, new := s.Proc()
			fmt.Fprintf(&sb, moxierun.Lit(" ProcID=%d %s->%s"), id, &old, &new)
		}
		if s.Stack != NoStack() {
			fmt.Fprintln(&sb)
			fmt.Fprintln(&sb, moxierun.AsStringer(moxierun.Lit("TransitionStack=")))
			for _, f := range s.Stack.Frames() {
				_ = f
				fmt.Fprintf(&sb, moxierun.Lit("\t%s @ 0x%x\n"), f.Func, f.PC)
				fmt.Fprintf(&sb, moxierun.Lit("\t\t%s:%d\n"), f.File, f.Line)
			}
		}
	case EventExperimental:
		r := e.Experimental()
		fmt.Fprintf(&sb, moxierun.Lit(" Name=%s Args=["), r.Name)
		for __moxie_i, arg := range r.Args {
			_ = __moxie_i
			_ = arg
			var i int32 = int32(__moxie_i)
			_ = i
			if i != 0 {
				fmt.Fprintf(&sb, moxierun.Lit(", "))
			}
			av := r.ArgValue(i)
			_ = av
			fmt.Fprintf(&sb, moxierun.Lit("%s=%s"), arg, av.String())
		}
		fmt.Fprintf(&sb, moxierun.Lit("]"))
	case EventSync:
		s := e.Sync()
		fmt.Fprintf(&sb, moxierun.Lit(" N=%d"), s.N)
		if s.ClockSnapshot != nil {
			fmt.Fprintf(&sb, moxierun.Lit(" Trace=%d Mono=%d Wall=%s"), s.ClockSnapshot.Trace, s.ClockSnapshot.Mono, s.ClockSnapshot.Wall.Format(time.RFC3339))
		}
	}
	if stk := e.Stack(); stk != NoStack() {
		fmt.Fprintln(&sb)
		fmt.Fprintln(&sb, moxierun.AsStringer(moxierun.Lit("Stack=")))
		for _, f := range stk.Frames() {
			_ = f
			fmt.Fprintf(&sb, moxierun.Lit("\t%s @ 0x%x\n"), f.Func, f.PC)
			fmt.Fprintf(&sb, moxierun.Lit("\t\t%s:%d\n"), f.File, f.Line)
		}
	}
	return string(sb.String())
}

func (e *Event) validateTableIDs() (err error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Event).validateTableIDs called on nil"))
	}
	if e.base.typ == evSync {
		return nil
	}
	spec := tracev2.Specs()[e.base.typ]
	_ = spec

	for _, i := range spec.StackIDs {
		_ = i
		id := stackID(e.base.args[i-1])
		_ = id
		_, ok := e.table.stacks.get(id)
		_ = ok
		if !ok {
			return fmt.Errorf(moxierun.Lit("found invalid stack ID %d for event %s"), id, spec.Name)
		}
	}

	for _, i := range spec.StringIDs {
		_ = i
		id := stringID(e.base.args[i-1])
		_ = id
		_, ok := e.table.strings.get(id)
		_ = ok
		if !ok {
			return fmt.Errorf(moxierun.Lit("found invalid string ID %d for event %s"), id, spec.Name)
		}
	}
	return nil
}

func syncEvent(table *evTable, ts Time, n int32) (out Event) {
	ev := Event{table: table, ctx: schedCtx{G: NoGoroutine, P: NoProc, M: NoThread}, base: baseEvent{typ: evSync, time: ts}}
	_ = ev
	ev.base.args[0] = uint64(n)
	return ev
}

var eventKindStringsTbl [][]byte

var tracev2Type2KindTbl []EventKind

var tracev2GoStatus2GoStateTbl []GoState

var tracev2ProcStatus2ProcStateTbl []ProcState

func init() {
	eventKindStringsTbl = [][]byte{0: moxierun.Lit("Bad"), EventKind(1): moxierun.Lit("Sync"), EventKind(2): moxierun.Lit("Metric"), EventKind(3): moxierun.Lit("Label"), EventKind(4): moxierun.Lit("StackSample"), EventKind(5): moxierun.Lit("RangeBegin"), EventKind(6): moxierun.Lit("RangeActive"), EventKind(7): moxierun.Lit("RangeEnd"), EventKind(8): moxierun.Lit("TaskBegin"), EventKind(9): moxierun.Lit("TaskEnd"), EventKind(10): moxierun.Lit("RegionBegin"), EventKind(11): moxierun.Lit("RegionEnd"), EventKind(12): moxierun.Lit("Log"), EventKind(13): moxierun.Lit("StateTransition"), EventKind(14): moxierun.Lit("Experimental")}
	tracev2Type2KindTbl = []EventKind{tracev2.EvCPUSample: EventStackSample, tracev2.EvProcsChange: EventMetric, tracev2.EvProcStart: EventStateTransition, tracev2.EvProcStop: EventStateTransition, tracev2.EvProcSteal: EventStateTransition, tracev2.EvProcStatus: EventStateTransition, tracev2.EvGoCreate: EventStateTransition, tracev2.EvGoCreateSyscall: EventStateTransition, tracev2.EvGoStart: EventStateTransition, tracev2.EvGoDestroy: EventStateTransition, tracev2.EvGoDestroySyscall: EventStateTransition, tracev2.EvGoStop: EventStateTransition, tracev2.EvGoBlock: EventStateTransition, tracev2.EvGoUnblock: EventStateTransition, tracev2.EvGoSyscallBegin: EventStateTransition, tracev2.EvGoSyscallEnd: EventStateTransition, tracev2.EvGoSyscallEndBlocked: EventStateTransition, tracev2.EvGoStatus: EventStateTransition, tracev2.EvSTWBegin: EventRangeBegin, tracev2.EvSTWEnd: EventRangeEnd, tracev2.EvGCActive: EventRangeActive, tracev2.EvGCBegin: EventRangeBegin, tracev2.EvGCEnd: EventRangeEnd, tracev2.EvGCSweepActive: EventRangeActive, tracev2.EvGCSweepBegin: EventRangeBegin, tracev2.EvGCSweepEnd: EventRangeEnd, tracev2.EvGCMarkAssistActive: EventRangeActive, tracev2.EvGCMarkAssistBegin: EventRangeBegin, tracev2.EvGCMarkAssistEnd: EventRangeEnd, tracev2.EvHeapAlloc: EventMetric, tracev2.EvHeapGoal: EventMetric, tracev2.EvGoLabel: EventLabel, tracev2.EvUserTaskBegin: EventTaskBegin, tracev2.EvUserTaskEnd: EventTaskEnd, tracev2.EvUserRegionBegin: EventRegionBegin, tracev2.EvUserRegionEnd: EventRegionEnd, tracev2.EvUserLog: EventLog, tracev2.EvGoSwitch: EventStateTransition, tracev2.EvGoSwitchDestroy: EventStateTransition, tracev2.EvGoCreateBlocked: EventStateTransition, tracev2.EvGoStatusStack: EventStateTransition, tracev2.EvSpan: EventExperimental, tracev2.EvSpanAlloc: EventExperimental, tracev2.EvSpanFree: EventExperimental, tracev2.EvHeapObject: EventExperimental, tracev2.EvHeapObjectAlloc: EventExperimental, tracev2.EvHeapObjectFree: EventExperimental, tracev2.EvGoroutineStack: EventExperimental, tracev2.EvGoroutineStackAlloc: EventExperimental, tracev2.EvGoroutineStackFree: EventExperimental, ^tracev2.EventType(0): EventSync}
	tracev2GoStatus2GoStateTbl = []GoState{tracev2.GoRunnable: GoRunnable, tracev2.GoRunning: GoRunning, tracev2.GoWaiting: GoWaiting, tracev2.GoSyscall: GoSyscall}
	tracev2ProcStatus2ProcStateTbl = []ProcState{tracev2.ProcRunning: ProcRunning, tracev2.ProcIdle: ProcIdle, tracev2.ProcSyscall: ProcRunning, tracev2.ProcSyscallAbandoned: ProcIdle}

	errSkip = errors.New(moxierun.Lit("skip event"))
	initOrderConsts()
	v1BuiltinStrings = [][]byte{moxierun.Lit("forever"), moxierun.Lit("preempted"), moxierun.Lit("runtime.Gosched"), moxierun.Lit("sleep"), moxierun.Lit("chan send"), moxierun.Lit("chan receive"), moxierun.Lit("network"), moxierun.Lit("sync"), moxierun.Lit("sync.(*Cond).Wait"), moxierun.Lit("select"), moxierun.Lit(""), moxierun.Lit("GC mark assist wait for work"), moxierun.Lit(""), moxierun.Lit("GC mark termination"), moxierun.Lit("GC sweep termination"), moxierun.Lit("write heap dump"), moxierun.Lit("goroutine profile"), moxierun.Lit("goroutine profile cleanup"), moxierun.Lit("all goroutine stack trace"), moxierun.Lit("read mem stats"), moxierun.Lit("AllThreadsSyscall"), moxierun.Lit("GOMAXPROCS"), moxierun.Lit("start trace"), moxierun.Lit("stop trace"), moxierun.Lit("CountPagesInUse (test)"), moxierun.Lit("ReadMetricsSlow (test)"), moxierun.Lit("ReadMemStatsSlow (test)"), moxierun.Lit("PageCachePagesLeaked (test)"), moxierun.Lit("ResetDebugLog (test)")}
	orderingDispatchTbl = []orderingHandleFunc{tracev2.EvProcsChange: (*ordering).advanceAnnotation, tracev2.EvProcStart: (*ordering).advanceProcStart, tracev2.EvProcStop: (*ordering).advanceProcStop, tracev2.EvProcSteal: (*ordering).advanceProcSteal, tracev2.EvProcStatus: (*ordering).advanceProcStatus, tracev2.EvGoCreate: (*ordering).advanceGoCreate, tracev2.EvGoCreateSyscall: (*ordering).advanceGoCreateSyscall, tracev2.EvGoStart: (*ordering).advanceGoStart, tracev2.EvGoDestroy: (*ordering).advanceGoStopExec, tracev2.EvGoDestroySyscall: (*ordering).advanceGoDestroySyscall, tracev2.EvGoStop: (*ordering).advanceGoStopExec, tracev2.EvGoBlock: (*ordering).advanceGoStopExec, tracev2.EvGoUnblock: (*ordering).advanceGoUnblock, tracev2.EvGoSyscallBegin: (*ordering).advanceGoSyscallBegin, tracev2.EvGoSyscallEnd: (*ordering).advanceGoSyscallEnd, tracev2.EvGoSyscallEndBlocked: (*ordering).advanceGoSyscallEndBlocked, tracev2.EvGoStatus: (*ordering).advanceGoStatus, tracev2.EvSTWBegin: (*ordering).advanceGoRangeBegin, tracev2.EvSTWEnd: (*ordering).advanceGoRangeEnd, tracev2.EvGCActive: (*ordering).advanceGCActive, tracev2.EvGCBegin: (*ordering).advanceGCBegin, tracev2.EvGCEnd: (*ordering).advanceGCEnd, tracev2.EvGCSweepActive: (*ordering).advanceGCSweepActive, tracev2.EvGCSweepBegin: (*ordering).advanceGCSweepBegin, tracev2.EvGCSweepEnd: (*ordering).advanceGCSweepEnd, tracev2.EvGCMarkAssistActive: (*ordering).advanceGoRangeActive, tracev2.EvGCMarkAssistBegin: (*ordering).advanceGoRangeBegin, tracev2.EvGCMarkAssistEnd: (*ordering).advanceGoRangeEnd, tracev2.EvHeapAlloc: (*ordering).advanceHeapMetric, tracev2.EvHeapGoal: (*ordering).advanceHeapMetric, tracev2.EvGoLabel: (*ordering).advanceAnnotation, tracev2.EvUserTaskBegin: (*ordering).advanceUserTaskBegin, tracev2.EvUserTaskEnd: (*ordering).advanceUserTaskEnd, tracev2.EvUserRegionBegin: (*ordering).advanceUserRegionBegin, tracev2.EvUserRegionEnd: (*ordering).advanceUserRegionEnd, tracev2.EvUserLog: (*ordering).advanceAnnotation, tracev2.EvGoSwitch: (*ordering).advanceGoSwitch, tracev2.EvGoSwitchDestroy: (*ordering).advanceGoSwitch, tracev2.EvGoCreateBlocked: (*ordering).advanceGoCreate, tracev2.EvGoStatusStack: (*ordering).advanceGoStatus, tracev2.EvSpan: (*ordering).advanceAllocFree, tracev2.EvSpanAlloc: (*ordering).advanceAllocFree, tracev2.EvSpanFree: (*ordering).advanceAllocFree, tracev2.EvHeapObject: (*ordering).advanceAllocFree, tracev2.EvHeapObjectAlloc: (*ordering).advanceAllocFree, tracev2.EvHeapObjectFree: (*ordering).advanceAllocFree, tracev2.EvGoroutineStack: (*ordering).advanceAllocFree, tracev2.EvGoroutineStackAlloc: (*ordering).advanceAllocFree, tracev2.EvGoroutineStackFree: (*ordering).advanceAllocFree}

}

func _eventKindStrings() (r [][]byte) { return eventKindStringsTbl }

func _tracev2Type2Kind() (r []EventKind) { return tracev2Type2KindTbl }

func _tracev2GoStatus2GoState() (r []GoState) {
	return tracev2GoStatus2GoStateTbl
}

func _tracev2ProcStatus2ProcState() (r []ProcState) {
	return tracev2ProcStatus2ProcStateTbl
}

//mxtogo:generated stringer
func (v Metric) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Label) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Range) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v RangeAttribute) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Task) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Region) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Log) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Stack) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v StackFrame) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ExperimentalEvent) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ExperimentalBatch) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Sync) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ClockSnapshot) String() string {
	return string(moxierun.Render(v))
}
