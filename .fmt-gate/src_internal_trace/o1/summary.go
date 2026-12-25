package trace

import (
	"moxieout/bytes"
	"moxieout/cmp"
	"moxieout/moxierun"
	"moxieout/slices"
	"moxieout/time"
)

type Summary struct {
	Goroutines map[GoID]*GoroutineSummary
	Tasks      map[TaskID]*UserTaskSummary
}

type GoroutineSummary struct {
	ID           GoID
	Name         []byte
	PC           uint64
	CreationTime Time
	StartTime    Time
	EndTime      Time
	Regions      []*UserRegionSummary
	GoroutineExecStats
	*goroutineSummary
}

type UserTaskSummary struct {
	ID         TaskID
	Name       []byte
	Parent     *UserTaskSummary
	Children   []*UserTaskSummary
	Start      *Event
	End        *Event
	Logs       []*Event
	Regions    []*UserRegionSummary
	Goroutines map[GoID]*GoroutineSummary
}

func (s *UserTaskSummary) Complete() (okay bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*UserTaskSummary).Complete called on nil"))
	}
	return s.Start != nil && s.End != nil
}

func (s *UserTaskSummary) Descendents() (out []*UserTaskSummary) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*UserTaskSummary).Descendents called on nil"))
	}
	descendents := []*UserTaskSummary{s}
	_ = descendents
	for _, child := range s.Children {
		_ = child
		descendents = moxierun.Push(descendents, child.Descendents()...)
	}
	return descendents
}

type UserRegionSummary struct {
	TaskID TaskID
	Name   []byte
	Start  *Event
	End    *Event
	GoroutineExecStats
}

type GoroutineExecStats struct {
	ExecTime          time.Duration
	SchedWaitTime     time.Duration
	BlockTimeByReason map[string]time.Duration
	SyscallTime       time.Duration
	SyscallBlockTime  time.Duration
	TotalTime         time.Duration
	RangeTime         map[string]time.Duration
}

func (s *GoroutineExecStats) NonOverlappingStats() (out map[string]time.Duration) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*GoroutineExecStats).NonOverlappingStats called on nil"))
	}
	stats := map[string]time.Duration{"Execution time": s.ExecTime, "Sched wait time": s.SchedWaitTime, "Syscall execution time": s.SyscallTime, "Block time (syscall)": s.SyscallBlockTime, "Unknown time": s.UnknownTime()}
	_ = stats
	for _, reason := range moxierun.SortedKeys(s.BlockTimeByReason) {
		_ = reason
		dt := s.BlockTimeByReason[reason]
		_ = dt
		stats[string(moxierun.ConcatN([][]byte{moxierun.Lit("Block time ("), []byte(reason), moxierun.Lit(")")}))] += dt
	}

	return stats
}

func (s *GoroutineExecStats) UnknownTime() (out time.Duration) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*GoroutineExecStats).UnknownTime called on nil"))
	}
	sum := s.ExecTime + s.SchedWaitTime + s.SyscallTime + s.SyscallBlockTime
	_ = sum
	for _, __moxie_key := range moxierun.SortedKeys(s.BlockTimeByReason) {
		_ = __moxie_key
		dt := s.BlockTimeByReason[__moxie_key]
		_ = dt
		sum += dt
	}

	if sum < s.TotalTime {
		return s.TotalTime - sum
	}
	return 0
}

func (s *GoroutineExecStats) sub(v GoroutineExecStats) (r GoroutineExecStats) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*GoroutineExecStats).sub called on nil"))
	}
	r = s.clone()
	r.ExecTime -= v.ExecTime
	r.SchedWaitTime -= v.SchedWaitTime
	for _, reason := range moxierun.SortedKeys(s.BlockTimeByReason) {
		_ = reason
		r.BlockTimeByReason[string(reason)] -= v.BlockTimeByReason[string(reason)]
	}

	r.SyscallTime -= v.SyscallTime
	r.SyscallBlockTime -= v.SyscallBlockTime
	r.TotalTime -= v.TotalTime
	for _, name := range moxierun.SortedKeys(s.RangeTime) {
		_ = name
		r.RangeTime[string(name)] -= v.RangeTime[string(name)]
	}
	return r
}

func (s *GoroutineExecStats) clone() (r GoroutineExecStats) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*GoroutineExecStats).clone called on nil"))
	}
	r = *s
	r.BlockTimeByReason = map[string]time.Duration{}
	for _, reason := range moxierun.SortedKeys(s.BlockTimeByReason) {
		_ = reason
		dt := s.BlockTimeByReason[reason]
		_ = dt
		r.BlockTimeByReason[string(reason)] = dt
	}

	r.RangeTime = map[string]time.Duration{}
	for _, name := range moxierun.SortedKeys(s.RangeTime) {
		_ = name
		dt := s.RangeTime[name]
		_ = dt
		r.RangeTime[string(name)] = dt
	}
	return r
}

func (g *GoroutineSummary) snapshotStat(lastTs Time) (ret GoroutineExecStats) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*GoroutineSummary).snapshotStat called on nil"))
	}
	ret = g.GoroutineExecStats.clone()
	if g.goroutineSummary == nil {
		return ret
	}

	if g.TotalTime == 0 {
		ret.TotalTime = lastTs.Sub(g.CreationTime)
	}

	if g.lastStartTime != 0 {
		ret.ExecTime += lastTs.Sub(g.lastStartTime)
	}
	if g.lastRunnableTime != 0 {
		ret.SchedWaitTime += lastTs.Sub(g.lastRunnableTime)
	}
	if g.lastBlockTime != 0 {
		ret.BlockTimeByReason[string(g.lastBlockReason)] += lastTs.Sub(g.lastBlockTime)
	}
	if g.lastSyscallTime != 0 {
		ret.SyscallTime += lastTs.Sub(g.lastSyscallTime)
	}
	if g.lastSyscallBlockTime != 0 {
		ret.SchedWaitTime += lastTs.Sub(g.lastSyscallBlockTime)
	}
	for _, name := range moxierun.SortedKeys(g.lastRangeTime) {
		_ = name
		ts := g.lastRangeTime[name]
		_ = ts
		ret.RangeTime[string(name)] += lastTs.Sub(ts)
	}

	return ret
}

func (g *GoroutineSummary) finalize(lastTs Time, trigger *Event) {
	if g == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*GoroutineSummary).finalize called on nil"))
	}
	if trigger != nil {
		g.EndTime = trigger.Time()
	}
	finalStat := g.snapshotStat(lastTs)
	_ = finalStat
	g.GoroutineExecStats = finalStat

	if !IsSystemGoroutine(g.Name) {
		for _, s := range g.activeRegions {
			_ = s
			s.End = trigger
			s.GoroutineExecStats = finalStat.sub(s.GoroutineExecStats)
			g.Regions = moxierun.Push(g.Regions, s)
		}
	}
	*(g.goroutineSummary) = goroutineSummary{}
}

type goroutineSummary struct {
	lastStartTime        Time
	lastRunnableTime     Time
	lastBlockTime        Time
	lastBlockReason      []byte
	lastSyscallTime      Time
	lastSyscallBlockTime Time
	lastRangeTime        map[string]Time
	activeRegions        []*UserRegionSummary
}

type Summarizer struct {
	gs          map[GoID]*GoroutineSummary
	tasks       map[TaskID]*UserTaskSummary
	syscallingP map[ProcID]GoID
	syscallingG map[GoID]ProcID
	rangesP     *moxierun.Map[rangeP, GoID]
	lastTs      Time
	syncTs      Time
}

func NewSummarizer() (out *Summarizer) {
	return &Summarizer{gs: map[GoID]*GoroutineSummary{}, tasks: map[TaskID]*UserTaskSummary{}, syscallingP: map[ProcID]GoID{}, syscallingG: map[GoID]ProcID{}, rangesP: moxierun.MapLit[rangeP, GoID]()}
}

type rangeP struct {
	id   ProcID
	name []byte
}

func (s *Summarizer) Event(ev *Event) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Summarizer).Event called on nil"))
	}
	if s.syncTs == 0 {
		s.syncTs = ev.Time()
	}
	s.lastTs = ev.Time()
	nowTs := ev.Time()
	_ = nowTs
	switch ev.Kind() {

	case EventSync:
		s.syncTs = ev.Time()

	case EventStateTransition:
		st := ev.StateTransition()
		switch st.Resource.Kind {

		case ResourceGoroutine:
			id := st.Resource.Goroutine()
			old, new := st.Goroutine()
			if old == new {

				break
			}

			g := s.gs[id]
			switch old {
			case GoUndetermined, GoNotExist:
				g = &GoroutineSummary{ID: id, goroutineSummary: &goroutineSummary{}}

				if old == GoUndetermined {
					g.CreationTime = s.syncTs
				} else {
					g.CreationTime = ev.Time()
				}

				g.lastRangeTime = map[string]Time{}
				g.BlockTimeByReason = map[string]time.Duration{}
				g.RangeTime = map[string]time.Duration{}

				if creatorG := s.gs[ev.Goroutine()]; creatorG != nil && int32(len(creatorG.activeRegions)) > 0 {
					regions := creatorG.activeRegions
					_ = regions
					lastRegion := regions[int32(len(regions))-1]
					_ = lastRegion
					g.activeRegions = []*UserRegionSummary{{TaskID: lastRegion.TaskID, Start: ev}}
				}
				s.gs[g.ID] = g
			case GoRunning:

				g.ExecTime += nowTs.Sub(g.lastStartTime)
				g.lastStartTime = 0
			case GoWaiting:

				if g.lastBlockTime != 0 {
					g.BlockTimeByReason[string(g.lastBlockReason)] += nowTs.Sub(g.lastBlockTime)
					g.lastBlockTime = 0
				}
			case GoRunnable:

				if g.lastRunnableTime != 0 {
					g.SchedWaitTime += nowTs.Sub(g.lastRunnableTime)
					g.lastRunnableTime = 0
				}
			case GoSyscall:

				if g.lastSyscallTime != 0 {
					if g.lastSyscallBlockTime != 0 {
						g.SyscallBlockTime += nowTs.Sub(g.lastSyscallBlockTime)
						g.SyscallTime += g.lastSyscallBlockTime.Sub(g.lastSyscallTime)
					} else {
						g.SyscallTime += nowTs.Sub(g.lastSyscallTime)
					}
					g.lastSyscallTime = 0
					g.lastSyscallBlockTime = 0

					delete(s.syscallingP, s.syscallingG[id])
					delete(s.syscallingG, id)
				}
			}

			if int32(len(g.Name)) == 0 {
				for _, fr := range st.Stack.Frames() {
					_ = fr

					g.PC = fr.PC
					g.Name = fr.Func
				}
			}

			switch new {
			case GoRunning:

				g.lastStartTime = ev.Time()
				if g.StartTime == 0 {
					g.StartTime = ev.Time()
				}
			case GoRunnable:
				g.lastRunnableTime = ev.Time()
			case GoWaiting:
				if !bytes.Equal(st.Reason, moxierun.Lit("forever")) {
					g.lastBlockTime = ev.Time()
					g.lastBlockReason = st.Reason
					break
				}

				g.finalize(ev.Time(), ev)
			case GoNotExist:
				g.finalize(ev.Time(), ev)
			case GoSyscall:
				s.syscallingP[ev.Proc()] = id
				s.syscallingG[id] = ev.Proc()
				g.lastSyscallTime = ev.Time()
			}

		case ResourceProc:
			id := st.Resource.Proc()
			old, new := st.Proc()
			if old != new && new == ProcIdle {
				if goid, ok := s.syscallingP[id]; ok {
					g := s.gs[goid]
					_ = g
					g.lastSyscallBlockTime = ev.Time()
					delete(s.syscallingP, id)
				}
			}
		}

	case EventRangeBegin, EventRangeActive:
		r := ev.Range()
		var g *GoroutineSummary
		switch r.Scope.Kind {
		case ResourceGoroutine:

			g = s.gs[r.Scope.Goroutine()]
		case ResourceProc:

			g = s.gs[ev.Goroutine()]
			if g != nil {
				s.rangesP.Set(rangeP{id: r.Scope.Proc(), name: r.Name}, ev.Goroutine())
			}
		}
		if g == nil {
			break
		}
		if ev.Kind() == EventRangeActive {
			if ts := g.lastRangeTime[string(r.Name)]; ts != 0 {
				g.RangeTime[string(r.Name)] += s.syncTs.Sub(ts)
			}
			g.lastRangeTime[string(r.Name)] = s.syncTs
		} else {
			g.lastRangeTime[string(r.Name)] = ev.Time()
		}
	case EventRangeEnd:
		r := ev.Range()
		var g *GoroutineSummary
		switch r.Scope.Kind {
		case ResourceGoroutine:
			g = s.gs[r.Scope.Goroutine()]
		case ResourceProc:
			rp := rangeP{id: r.Scope.Proc(), name: r.Name}
			if goid, ok := s.rangesP.GetOK(rp); ok {
				if goid == ev.Goroutine() {

					g = s.gs[goid]
				}
				s.rangesP.Delete(rp)
			}
		}
		if g == nil {
			break
		}
		ts := g.lastRangeTime[string(r.Name)]
		if ts == 0 {
			break
		}
		g.RangeTime[string(r.Name)] += nowTs.Sub(ts)
		delete(g.lastRangeTime, string(r.Name))

	case EventRegionBegin:
		g := s.gs[ev.Goroutine()]
		r := ev.Region()
		region := &UserRegionSummary{Name: r.Type, TaskID: r.Task, Start: ev, GoroutineExecStats: g.snapshotStat(ev.Time())}
		g.activeRegions = moxierun.Push(g.activeRegions, region)

		task := s.getOrAddTask(r.Task)
		task.Regions = moxierun.Push(task.Regions, region)
		task.Goroutines[g.ID] = g
	case EventRegionEnd:
		g := s.gs[ev.Goroutine()]
		r := ev.Region()
		var sd *UserRegionSummary
		if regionStk := g.activeRegions; int32(len(regionStk)) > 0 {
			var n int32 = int32(len(regionStk))
			_ = n
			sd = regionStk[n-1]
			regionStk = moxierun.Resize(regionStk, n-1)
			g.activeRegions = regionStk

		} else {

			sd = &UserRegionSummary{Name: r.Type, TaskID: r.Task}

			task := s.getOrAddTask(r.Task)
			_ = task
			task.Goroutines[g.ID] = g
			task.Regions = moxierun.Push(task.Regions, sd)
		}
		st := g.snapshotStat(ev.Time())
		sd.GoroutineExecStats = st.sub(sd.GoroutineExecStats)
		sd.End = ev
		g.Regions = moxierun.Push(g.Regions, sd)

	case EventTaskBegin, EventTaskEnd:

		t := ev.Task()
		task := s.getOrAddTask(t.ID)
		task.Name = t.Type
		task.Goroutines[ev.Goroutine()] = s.gs[ev.Goroutine()]
		if ev.Kind() == EventTaskBegin {
			task.Start = ev
		} else {
			task.End = ev
		}

		if t.Parent != NoTask && task.Parent == nil {
			parent := s.getOrAddTask(t.Parent)
			_ = parent
			task.Parent = parent
			parent.Children = moxierun.Push(parent.Children, task)
		}
	case EventLog:
		log := ev.Log()

		task := s.getOrAddTask(log.Task)
		task.Goroutines[ev.Goroutine()] = s.gs[ev.Goroutine()]
		task.Logs = moxierun.Push(task.Logs, ev)
	}
}

func (s *Summarizer) getOrAddTask(id TaskID) (out *UserTaskSummary) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Summarizer).getOrAddTask called on nil"))
	}
	task := s.tasks[id]
	_ = task
	if task == nil {
		task = &UserTaskSummary{ID: id, Goroutines: map[GoID]*GoroutineSummary{}}
		s.tasks[id] = task
	}
	return task
}

func (s *Summarizer) Finalize() (out *Summary) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*Summarizer).Finalize called on nil"))
	}
	for _, __moxie_key := range moxierun.SortedKeys(s.gs) {
		_ = __moxie_key
		g := s.gs[__moxie_key]
		_ = g
		g.finalize(s.lastTs, nil)

		slices.SortFunc(g.Regions, func(a *UserRegionSummary, b *UserRegionSummary) int32 {
			x := a.Start
			_ = x
			y := b.Start
			_ = y
			if x == nil {
				if y == nil {
					return 0
				}
				return -1
			}
			if y == nil {
				return +1
			}
			return cmp.Compare(x.Time(), y.Time())
		})
		g.goroutineSummary = nil
	}

	return &Summary{Goroutines: s.gs, Tasks: s.tasks}
}

func RelatedGoroutinesV2(events []Event, goid GoID) (out map[GoID]struct {
}) {

	type unblockEdge struct {
		operator GoID
		operand  GoID
	}

	var unblockEdges []unblockEdge
	_ = unblockEdges
	for _, ev := range events {
		_ = ev
		if ev.Goroutine() == NoGoroutine {
			continue
		}
		if ev.Kind() != EventStateTransition {
			continue
		}
		st := ev.StateTransition()
		_ = st
		if st.Resource.Kind != ResourceGoroutine {
			continue
		}
		id := st.Resource.Goroutine()
		_ = id
		old, new := st.Goroutine()
		_ = old
		_ = new
		if old == new || old != GoWaiting {
			continue
		}
		unblockEdges = moxierun.Push(unblockEdges, unblockEdge{operator: ev.Goroutine(), operand: id})
	}

	gmap := map[GoID]struct {
	}{}
	_ = gmap
	gmap[goid] = struct {
	}{}
	for i := int32(0); i < 2; i++ {

		gmap1 := map[GoID]struct {
		}{}
		_ = gmap1
		for _, g := range moxierun.SortedKeys(gmap) {
			_ = g
			gmap1[g] = struct {
			}{}
		}
		for _, ed := range unblockEdges {
			_ = ed
			if _, ok := gmap[ed.operand]; ok {
				gmap1[ed.operator] = struct {
				}{}
			}
		}
		gmap = gmap1
	}
	return gmap
}

func IsSystemGoroutine(entryFn []byte) (okay bool) {

	return int32(len(entryFn)) == 0 || !bytes.Equal(entryFn, moxierun.Lit("runtime.main")) && bytes.HasPrefix(entryFn, moxierun.Lit("runtime."))
}

//mxtogo:generated stringer
func (v Summary) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v GoroutineSummary) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v UserTaskSummary) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v UserRegionSummary) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v GoroutineExecStats) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v goroutineSummary) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Summarizer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v rangeP) String() string {
	return string(moxierun.Render(v))
}
