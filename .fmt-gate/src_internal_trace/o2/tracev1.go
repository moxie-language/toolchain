package trace

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/internal/trace/internal/tracev1"
	"moxieout/internal/trace/tracev2"
	"moxieout/io"
	"moxieout/moxierun"
)

type traceV1Converter struct {
	trace          tracev1.Trace
	evt            *evTable
	preInit        bool
	createdPreInit map[GoID]struct {
	}
	events    tracev1.Events
	extra     []Event
	extraArr  []Event
	tasks     map[TaskID]taskState
	seenProcs map[ProcID]struct {
	}
	lastTs            Time
	procMs            map[ProcID]ThreadID
	lastStwReason     uint64
	inlineToStringID  []uint64
	builtinToStringID []uint64
}

const (
	sForever        = 0
	sPreempted      = 1
	sGosched        = 2
	sSleep          = 3
	sChanSend       = 4
	sChanRecv       = 5
	sNetwork        = 6
	sSync           = 7
	sSyncCond       = 8
	sSelect         = 9
	sEmpty          = 10
	sMarkAssistWait = 11

	sSTWUnknown                 = 12
	sSTWGCMarkTermination       = 13
	sSTWGCSweepTermination      = 14
	sSTWWriteHeapDump           = 15
	sSTWGoroutineProfile        = 16
	sSTWGoroutineProfileCleanup = 17
	sSTWAllGoroutinesStackTrace = 18
	sSTWReadMemStats            = 19
	sSTWAllThreadsSyscall       = 20
	sSTWGOMAXPROCS              = 21
	sSTWStartTrace              = 22
	sSTWStopTrace               = 23
	sSTWCountPagesInUse         = 24
	sSTWReadMetricsSlow         = 25
	sSTWReadMemStatsSlow        = 26
	sSTWPageCachePagesLeaked    = 27
	sSTWResetDebugLog           = 28
	sLast                       = 29
)

func (it *traceV1Converter) init(pr tracev1.Trace) (rerr error) {
	if it == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*traceV1Converter).init called on nil"))
	}
	it.trace = pr
	it.preInit = true
	it.createdPreInit = map[GoID]struct {
	}{}
	it.evt = &evTable{pcs: map[uint64]frame{}}
	it.events = pr.Events
	it.extraArr = make([]Event, 3)
	it.extra = moxierun.Reslice(it.extraArr, int32(0), int32(0))
	it.tasks = map[TaskID]taskState{}
	it.seenProcs = map[ProcID]struct {
	}{}
	it.procMs = map[ProcID]ThreadID{}
	it.lastTs = -1
	evt := it.evt
	_ = evt

	var maxID uint64
	_ = maxID
	for _, id := range moxierun.SortedKeys(pr.Strings) {
		_ = id
		s := pr.Strings[id]
		_ = s
		evt.strings.insert(stringID(id), s)
		if id > maxID {
			maxID = id
		}
	}

	pr.Strings = nil

	if maxID+uint64(int32(len(pr.InlineStrings))) < maxID {
		return errors.New(moxierun.Lit("trace contains too many strings"))
	}
	var addErr error
	_ = addErr
	var nid uint64
	_ = nid
	for __moxie_i, s := range pr.InlineStrings {
		_ = __moxie_i
		_ = s
		var id int32 = int32(__moxie_i)
		_ = id
		nid = maxID + 1 + uint64(id)
		it.inlineToStringID = moxierun.Push(it.inlineToStringID, nid)
		if ierr := evt.strings.insert(stringID(nid), s); ierr != nil && addErr == nil {
			addErr = ierr
		}
	}
	maxID += uint64(int32(len(pr.InlineStrings)))
	pr.InlineStrings = nil

	if maxID+uint64(sLast) < maxID {
		return errors.New(moxierun.Lit("trace contains too many strings"))
	}
	it.builtinToStringID = make([]uint64, sLast)
	var bnid uint64
	_ = bnid
	for c := int32(0); c < sLast; c++ {
		bnid = maxID + 1 + uint64(c)
		it.builtinToStringID[c] = bnid
		if ierr := evt.strings.insert(stringID(bnid), v1BuiltinStrings[c]); ierr != nil && addErr == nil {
			addErr = ierr
		}
	}
	if addErr != nil {

		return fmt.Errorf(moxierun.Lit("couldn't add strings: %w"), addErr)
	}
	it.evt.strings.compactify()
	for _, id := range moxierun.SortedKeys(pr.Stacks) {
		_ = id
		stk := pr.Stacks[id]
		_ = stk
		evt.stacks.insert(stackID(id), stack{pcs: stk})
	}
	for _, pc := range moxierun.SortedKeys(pr.PCs) {
		_ = pc
		f := pr.PCs[pc]
		_ = f
		evt.pcs[pc] = frame{pc: pc, funcID: stringID(f.Fn), fileID: stringID(f.File), line: uint64(f.Line)}
	}

	pr.Stacks = nil
	pr.PCs = nil
	evt.stacks.compactify()
	return nil
}

func (it *traceV1Converter) next() (out Event, rerr error) {
	if it == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*traceV1Converter).next called on nil"))
	}
	if int32(len(it.extra)) > 0 {
		ev := it.extra[0]
		_ = ev
		it.extra = moxierun.Reslice(it.extra, int32(1), int32(len(it.extra)))
		if int32(len(it.extra)) == 0 {
			it.extraArr = make([]Event, 3)
			it.extra = moxierun.Reslice(it.extraArr, int32(0), int32(0))
		}

		if ev.base.time <= it.lastTs {
			ev.base.time = it.lastTs + 1
		}
		it.lastTs = ev.base.time
		return moxierun.Clone(ev), nil
	}
	oev, ok := it.events.Pop()
	_ = oev
	_ = ok
	if !ok {
		return moxierun.Clone(Event{}), io.EOF
	}
	nev, err := it.convertEvent(oev)
	_ = nev
	_ = err
	if err == errSkip {
		return it.next()
	} else if err != nil {
		return moxierun.Clone(Event{}), err
	}

	if nev.base.time <= it.lastTs {
		nev.base.time = it.lastTs + 1
	}
	it.lastTs = nev.base.time
	return moxierun.Clone(nev), nil
}

var errSkip error

var v1BuiltinStrings [][]byte

func (it *traceV1Converter) convertEvent(ev *tracev1.Event) (OUT Event, ERR error) {
	if it == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*traceV1Converter).convertEvent called on nil"))
	}
	var mappedType tracev2.EventType
	_ = mappedType
	mappedArgs := make(timedEventArgs, tracev2.MaxTimedEventArgs-1)
	_ = mappedArgs
	mappedArgs[0] = ev.Arg(0)
	mappedArgs[1] = ev.Arg(1)
	mappedArgs[2] = ev.Arg(2)
	mappedArgs[3] = ev.Arg(3)
	switch ev.Type {
	case tracev1.EvGomaxprocs:
		mappedType = tracev2.EvProcsChange
		if it.preInit {

			it.preInit = false
			for _, gid := range moxierun.SortedKeys(it.createdPreInit) {
				_ = gid

				it.extra = moxierun.Push(it.extra, Event{ctx: schedCtx{G: NoGoroutine, P: NoProc, M: NoThread}, table: it.evt, base: baseEvent{typ: tracev2.EvGoStatus, time: Time(ev.Ts), args: timedEventArgs{uint64(gid), ^uint64(0), uint64(tracev2.GoRunnable)}}})
			}

			it.createdPreInit = nil
			return moxierun.Clone(Event{}), errSkip
		}
	case tracev1.EvProcStart:
		it.procMs[ProcID(ev.P)] = ThreadID(ev.Arg(0))
		if _, ok := it.seenProcs[ProcID(ev.P)]; ok {
			mappedType = tracev2.EvProcStart
			mappedArgs = timedEventArgs{uint64(ev.P)}
		} else {
			it.seenProcs[ProcID(ev.P)] = struct {
			}{}
			mappedType = tracev2.EvProcStatus
			mappedArgs = timedEventArgs{uint64(ev.P), uint64(tracev2.ProcRunning)}
		}
	case tracev1.EvProcStop:
		if _, ok := it.seenProcs[ProcID(ev.P)]; ok {
			mappedType = tracev2.EvProcStop
			mappedArgs = timedEventArgs{uint64(ev.P)}
		} else {
			it.seenProcs[ProcID(ev.P)] = struct {
			}{}
			mappedType = tracev2.EvProcStatus
			mappedArgs = timedEventArgs{uint64(ev.P), uint64(tracev2.ProcIdle)}
		}
	case tracev1.EvGCStart:
		mappedType = tracev2.EvGCBegin
	case tracev1.EvGCDone:
		mappedType = tracev2.EvGCEnd
	case tracev1.EvSTWStart:
		sid := it.builtinToStringID[sSTWUnknown+it.trace.STWReason(ev.Arg(0))]
		it.lastStwReason = sid
		mappedType = tracev2.EvSTWBegin
		mappedArgs = timedEventArgs{uint64(sid)}
	case tracev1.EvSTWDone:
		mappedType = tracev2.EvSTWEnd
		mappedArgs = timedEventArgs{it.lastStwReason}
	case tracev1.EvGCSweepStart:
		mappedType = tracev2.EvGCSweepBegin
	case tracev1.EvGCSweepDone:
		mappedType = tracev2.EvGCSweepEnd
	case tracev1.EvGoCreate:
		if it.preInit {
			it.createdPreInit[GoID(ev.Arg(0))] = struct {
			}{}
			return moxierun.Clone(Event{}), errSkip
		}
		mappedType = tracev2.EvGoCreate
	case tracev1.EvGoStart:
		if it.preInit {
			mappedType = tracev2.EvGoStatus
			mappedArgs = timedEventArgs{ev.Arg(0), ^uint64(0), uint64(tracev2.GoRunning)}
			delete(it.createdPreInit, GoID(ev.Arg(0)))
		} else {
			mappedType = tracev2.EvGoStart
		}
	case tracev1.EvGoStartLabel:
		it.extra = []Event{{ctx: schedCtx{G: GoID(ev.G), P: ProcID(ev.P), M: it.procMs[ProcID(ev.P)]}, table: it.evt, base: baseEvent{typ: tracev2.EvGoLabel, time: Time(ev.Ts), args: timedEventArgs{ev.Arg(2)}}}}
		return moxierun.Clone(Event{ctx: schedCtx{G: GoID(ev.G), P: ProcID(ev.P), M: it.procMs[ProcID(ev.P)]}, table: it.evt, base: baseEvent{typ: tracev2.EvGoStart, time: Time(ev.Ts), args: mappedArgs}}), nil
	case tracev1.EvGoEnd:
		mappedType = tracev2.EvGoDestroy
	case tracev1.EvGoStop:
		mappedType = tracev2.EvGoBlock
		mappedArgs = timedEventArgs{uint64(it.builtinToStringID[sForever]), uint64(ev.StkID)}
	case tracev1.EvGoSched:
		mappedType = tracev2.EvGoStop
		mappedArgs = timedEventArgs{uint64(it.builtinToStringID[sGosched]), uint64(ev.StkID)}
	case tracev1.EvGoPreempt:
		mappedType = tracev2.EvGoStop
		mappedArgs = timedEventArgs{uint64(it.builtinToStringID[sPreempted]), uint64(ev.StkID)}
	case tracev1.EvGoSleep:
		mappedType = tracev2.EvGoBlock
		mappedArgs = timedEventArgs{uint64(it.builtinToStringID[sSleep]), uint64(ev.StkID)}
	case tracev1.EvGoBlock:
		mappedType = tracev2.EvGoBlock
		mappedArgs = timedEventArgs{uint64(it.builtinToStringID[sEmpty]), uint64(ev.StkID)}
	case tracev1.EvGoUnblock:
		mappedType = tracev2.EvGoUnblock
	case tracev1.EvGoBlockSend:
		mappedType = tracev2.EvGoBlock
		mappedArgs = timedEventArgs{uint64(it.builtinToStringID[sChanSend]), uint64(ev.StkID)}
	case tracev1.EvGoBlockRecv:
		mappedType = tracev2.EvGoBlock
		mappedArgs = timedEventArgs{uint64(it.builtinToStringID[sChanRecv]), uint64(ev.StkID)}
	case tracev1.EvGoBlockSelect:
		mappedType = tracev2.EvGoBlock
		mappedArgs = timedEventArgs{uint64(it.builtinToStringID[sSelect]), uint64(ev.StkID)}
	case tracev1.EvGoBlockSync:
		mappedType = tracev2.EvGoBlock
		mappedArgs = timedEventArgs{uint64(it.builtinToStringID[sSync]), uint64(ev.StkID)}
	case tracev1.EvGoBlockCond:
		mappedType = tracev2.EvGoBlock
		mappedArgs = timedEventArgs{uint64(it.builtinToStringID[sSyncCond]), uint64(ev.StkID)}
	case tracev1.EvGoBlockNet:
		mappedType = tracev2.EvGoBlock
		mappedArgs = timedEventArgs{uint64(it.builtinToStringID[sNetwork]), uint64(ev.StkID)}
	case tracev1.EvGoBlockGC:
		mappedType = tracev2.EvGoBlock
		mappedArgs = timedEventArgs{uint64(it.builtinToStringID[sMarkAssistWait]), uint64(ev.StkID)}
	case tracev1.EvGoSysCall:

		blocked := false
		var nev *tracev1.Event
		for i := int32(0); i < it.events.Len(); i++ {
			nev = it.events.Ptr(i)
			if nev.G != ev.G {
				continue
			}

			if nev.Type == tracev1.EvGoSysBlock {
				blocked = true
			}
			break
		}
		if blocked {
			mappedType = tracev2.EvGoSyscallBegin
			mappedArgs = timedEventArgs{1: uint64(ev.StkID)}
		} else {

			out1 := Event{ctx: schedCtx{G: GoID(ev.G), P: ProcID(ev.P), M: it.procMs[ProcID(ev.P)]}, table: it.evt, base: baseEvent{typ: tracev2.EvGoSyscallBegin, time: Time(ev.Ts), args: timedEventArgs{1: uint64(ev.StkID)}}}
			_ = out1
			out2 := Event{ctx: out1.ctx, table: it.evt, base: baseEvent{typ: tracev2.EvGoSyscallEnd, time: Time(ev.Ts + 1), args: timedEventArgs{}}}
			_ = out2
			it.extra = moxierun.Push(it.extra, out2)
			return moxierun.Clone(out1), nil
		}
	case tracev1.EvGoSysExit:
		mappedType = tracev2.EvGoSyscallEndBlocked
	case tracev1.EvGoSysBlock:
		return moxierun.Clone(Event{}), errSkip
	case tracev1.EvGoWaiting:
		mappedType = tracev2.EvGoStatus
		mappedArgs = timedEventArgs{ev.Arg(0), ^uint64(0), uint64(tracev2.GoWaiting)}
		delete(it.createdPreInit, GoID(ev.Arg(0)))
	case tracev1.EvGoInSyscall:
		mappedType = tracev2.EvGoStatus

		mappedArgs = timedEventArgs{ev.Arg(0), ^uint64(0), uint64(tracev2.GoSyscall)}
		delete(it.createdPreInit, GoID(ev.Arg(0)))
	case tracev1.EvHeapAlloc:
		mappedType = tracev2.EvHeapAlloc
	case tracev1.EvHeapGoal:
		mappedType = tracev2.EvHeapGoal
	case tracev1.EvGCMarkAssistStart:
		mappedType = tracev2.EvGCMarkAssistBegin
	case tracev1.EvGCMarkAssistDone:
		mappedType = tracev2.EvGCMarkAssistEnd
	case tracev1.EvUserTaskCreate:
		mappedType = tracev2.EvUserTaskBegin
		parent := ev.Arg(1)
		if parent == 0 {
			parent = uint64(NoTask)
		}
		mappedArgs = timedEventArgs{ev.Arg(0), parent, ev.Arg(2), uint64(ev.StkID)}
		strs := it.evt.strings
		var name []byte
		name, _ = strs.get(stringID(ev.Arg(2)))
		it.tasks[TaskID(ev.Arg(0))] = taskState{name: name, parentID: TaskID(ev.Arg(1))}
	case tracev1.EvUserTaskEnd:
		mappedType = tracev2.EvUserTaskEnd

		ts, ok := it.tasks[TaskID(ev.Arg(0))]
		if ok {
			delete(it.tasks, TaskID(ev.Arg(0)))
			mappedArgs = timedEventArgs{ev.Arg(0), ev.Arg(1), uint64(ts.parentID), uint64(it.evt.addExtraString(ts.name))}
		} else {
			mappedArgs = timedEventArgs{ev.Arg(0), ev.Arg(1), uint64(NoTask), uint64(it.evt.addExtraString(moxierun.Lit("")))}
		}
	case tracev1.EvUserRegion:
		switch ev.Arg(1) {
		case 0:
			mappedType = tracev2.EvUserRegionBegin
		case 1:
			mappedType = tracev2.EvUserRegionEnd
		}
		mappedArgs = timedEventArgs{ev.Arg(0), ev.Arg(2), uint64(ev.StkID)}
	case tracev1.EvUserLog:
		mappedType = tracev2.EvUserLog
		mappedArgs = timedEventArgs{ev.Arg(0), ev.Arg(1), it.inlineToStringID[ev.Arg(3)], uint64(ev.StkID)}
	case tracev1.EvCPUSample:
		mappedType = tracev2.EvCPUSample

		mappedArgs = timedEventArgs{uint64(ev.StkID), ^uint64(0), uint64(ev.P), ev.G}
	default:
		return moxierun.Clone(Event{}), fmt.Errorf(moxierun.Lit("unexpected event type %v"), ev.Type)
	}
	ed := tracev1.EventDescriptions()
	_ = ed
	if ed[ev.Type].Stack {
		if stackIDs := tracev2.Specs()[mappedType].StackIDs; int32(len(stackIDs)) > 0 {
			mappedArgs[stackIDs[0]-1] = uint64(ev.StkID)
		}
	}
	m := NoThread
	_ = m
	if ev.P != -1 && ev.Type != tracev1.EvCPUSample {
		if t, ok := it.procMs[ProcID(ev.P)]; ok {
			m = ThreadID(t)
		}
	}
	if ev.Type == tracev1.EvProcStop {
		delete(it.procMs, ProcID(ev.P))
	}
	g := GoID(ev.G)
	_ = g
	if g == 0 {
		g = NoGoroutine
	}
	out := Event{ctx: schedCtx{G: GoID(g), P: ProcID(ev.P), M: m}, table: it.evt, base: baseEvent{typ: mappedType, time: Time(ev.Ts), args: mappedArgs}}
	_ = out
	return moxierun.Clone(out), nil
}

func convertV1Trace(pr tracev1.Trace) (out *traceV1Converter) {
	it := &traceV1Converter{}
	_ = it
	it.init(pr)
	return it
}

//mxtogo:generated stringer
func (v traceV1Converter) String() string {
	return string(moxierun.Render(v))
}
