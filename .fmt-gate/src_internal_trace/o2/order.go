package trace

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/slices"

	"moxieout/internal/trace/tracev2"
	"moxieout/internal/trace/version"
)

var stateGoRunning GoState

var stateGoSyscall GoState

var procRunning tracev2.ProcStatus

var procSyscall tracev2.ProcStatus

func initOrderConsts() {
	stateGoRunning = GoRunning
	stateGoSyscall = GoSyscall
	procRunning = tracev2.ProcRunning
	procSyscall = tracev2.ProcSyscall
}

type ordering struct {
	traceVer    version.Version
	gStates     map[GoID]*gState
	pStates     map[ProcID]*pState
	mStates     map[ThreadID]*mState
	activeTasks map[TaskID]taskState
	gcSeq       uint64
	gcState     gcState
	initialGen  uint64
	queue       queue[Event]
}

func (o *ordering) Advance(ev *baseEvent, evt *evTable, m ThreadID, gen uint64) (adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).Advance called on nil"))
	}
	if o.initialGen == 0 {

		o.initialGen = gen
	}
	var curCtx, newCtx schedCtx
	_ = curCtx
	_ = newCtx
	curCtx.M = m
	newCtx.M = m
	var ms *mState
	_ = ms
	if m == NoThread {
		curCtx.P = NoProc
		curCtx.G = NoGoroutine
		newCtx = curCtx
	} else {

		var ok bool
		_ = ok
		ms, ok = o.mStates[m]
		if !ok {
			ms = &mState{g: NoGoroutine, p: NoProc}
			o.mStates[m] = ms
		}
		curCtx.P = ms.p
		curCtx.G = ms.g
		newCtx = curCtx
	}
	dispatch := _orderingDispatch()
	_ = dispatch
	f := dispatch[ev.typ]
	_ = f
	if f == nil {
		return false, fmt.Errorf(moxierun.Lit("bad event type found while ordering: %v"), ev.typ)
	}
	newCtx, dok, derr := f(o, ev, evt, m, gen, curCtx)
	_ = newCtx
	_ = dok
	_ = derr
	if derr == nil && dok && ms != nil {

		ms.p = newCtx.P
		ms.g = newCtx.G
	}
	return dok, derr
}

func (o *ordering) evName(typ tracev2.EventType) (out []byte) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).evName called on nil"))
	}
	return []byte(o.traceVer.EventName(typ))
}

type orderingHandleFunc func(o *ordering, ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (schedCtx, bool, error)

func (o *ordering) advanceProcStatus(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceProcStatus called on nil"))
	}
	pid := ProcID(ev.args[0])
	_ = pid
	status := tracev2.ProcStatus(ev.args[1])
	_ = status
	procSt := _tracev2ProcStatus2ProcState()
	_ = procSt
	if int32(status) >= int32(len(procSt)) {
		return curCtx, false, fmt.Errorf(moxierun.Lit("invalid status for proc %d: %d"), pid, &status)
	}
	oldState := procSt[status]
	_ = oldState
	if s, ok := o.pStates[pid]; ok {
		if status == tracev2.ProcSyscallAbandoned && s.status == tracev2.ProcSyscall {

			oldState = ProcRunning
			ev.args[1] = uint64(tracev2.ProcSyscall)
		} else if status == tracev2.ProcSyscallAbandoned && s.status == tracev2.ProcSyscallAbandoned {

			oldState = ProcIdle
			ev.args[1] = uint64(tracev2.ProcSyscallAbandoned)
		} else if s.status != status {
			return curCtx, false, fmt.Errorf(moxierun.Lit("inconsistent status for proc %d: old %v vs. new %v"), pid, &s.status, &status)
		}
		s.seq = makeSeq(gen, 0)
	} else {
		o.pStates[pid] = &pState{id: pid, status: status, seq: makeSeq(gen, 0)}
		if gen == o.initialGen {
			oldState = ProcUndetermined
		} else {
			oldState = ProcNotExist
		}
	}
	ev.extra(version.Go122)[0] = uint64(oldState)

	newCtx := curCtx
	_ = newCtx
	if status == tracev2.ProcRunning || status == tracev2.ProcSyscall {
		newCtx.P = pid
	}

	if status == tracev2.ProcSyscallAbandoned && oldState == ProcRunning {

		found := false
		_ = found
		for _, mid := range moxierun.SortedKeys(o.mStates) {
			_ = mid
			ms := o.mStates[mid]
			_ = ms
			if ms.p == pid {
				curCtx.M = mid
				curCtx.P = pid
				curCtx.G = ms.g
				found = true
			}
		}

		if !found {
			return curCtx, false, fmt.Errorf(moxierun.Lit("failed to find sched context for proc %d that's about to be stolen"), pid)
		}
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return newCtx, true, nil
}

func (o *ordering) advanceProcStart(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceProcStart called on nil"))
	}
	pid := ProcID(ev.args[0])
	_ = pid
	seq := makeSeq(gen, ev.args[1])
	_ = seq

	state, ok := o.pStates[pid]
	_ = state
	_ = ok
	if !ok || state.status != tracev2.ProcIdle || !seq.succeeds(state.seq) || curCtx.P != NoProc {

		return curCtx, false, nil
	}

	reqs := schedReqs{M: mustHave, P: mustNotHave, G: mayHave}
	_ = reqs
	if err := validateCtx(curCtx, reqs); err != nil {
		return curCtx, false, err
	}
	state.status = tracev2.ProcRunning
	state.seq = seq
	newCtx := curCtx
	_ = newCtx
	newCtx.P = pid
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return newCtx, true, nil
}

func (o *ordering) advanceProcStop(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceProcStop called on nil"))
	}

	state, ok := o.pStates[curCtx.P]
	_ = state
	_ = ok
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("event %s for proc (%v) that doesn't exist"), o.evName(ev.typ), curCtx.P)
	}
	if state.status != tracev2.ProcRunning && state.status != tracev2.ProcSyscall {
		return curCtx, false, fmt.Errorf(moxierun.Lit("%s event for proc that's not %s or %s"), o.evName(ev.typ), &procRunning, &procSyscall)
	}
	reqs := schedReqs{M: mustHave, P: mustHave, G: mayHave}
	_ = reqs
	if err := validateCtx(curCtx, reqs); err != nil {
		return curCtx, false, err
	}
	state.status = tracev2.ProcIdle
	newCtx := curCtx
	_ = newCtx
	newCtx.P = NoProc
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return newCtx, true, nil
}

func (o *ordering) advanceProcSteal(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceProcSteal called on nil"))
	}
	pid := ProcID(ev.args[0])
	_ = pid
	seq := makeSeq(gen, ev.args[1])
	_ = seq
	state, ok := o.pStates[pid]
	_ = state
	_ = ok
	if !ok || (state.status != tracev2.ProcSyscall && state.status != tracev2.ProcSyscallAbandoned) || !seq.succeeds(state.seq) {

		return curCtx, false, nil
	}

	reqs := schedReqs{M: mustHave, P: mayHave, G: mayHave}
	_ = reqs
	if err := validateCtx(curCtx, reqs); err != nil {
		return curCtx, false, err
	}

	oldStatus := state.status
	_ = oldStatus
	ev.extra(version.Go122)[0] = uint64(oldStatus)

	state.status = tracev2.ProcIdle
	state.seq = seq

	if oldStatus == tracev2.ProcSyscallAbandoned {
		o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
		return curCtx, true, nil
	}

	mid := ThreadID(ev.args[2])
	_ = mid
	newCtx := curCtx
	_ = newCtx
	if mid == curCtx.M {

		if curCtx.P != pid {
			return curCtx, false, fmt.Errorf(moxierun.Lit("tried to self-steal proc %d (thread %d), but got proc %d instead"), pid, mid, curCtx.P)
		}
		newCtx.P = NoProc
		o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
		return newCtx, true, nil
	}

	ms, ok := o.mStates[mid]
	_ = ms
	_ = ok
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("stole proc from non-existent thread %d"), mid)
	}

	if ms.p != pid {
		return curCtx, false, fmt.Errorf(moxierun.Lit("tried to steal proc %d from thread %d, but got proc %d instead"), pid, mid, ms.p)
	}

	ms.p = NoProc
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return newCtx, true, nil
}

func (o *ordering) advanceGoStatus(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoStatus called on nil"))
	}
	gid := GoID(ev.args[0])
	_ = gid
	mid := ThreadID(ev.args[1])
	_ = mid
	status := tracev2.GoStatus(ev.args[2])
	_ = status
	goSt := _tracev2GoStatus2GoState()
	_ = goSt
	if int32(status) >= int32(len(goSt)) {
		return curCtx, false, fmt.Errorf(moxierun.Lit("invalid status for goroutine %d: %d"), gid, &status)
	}
	oldState := goSt[status]
	_ = oldState
	if s, ok := o.gStates[gid]; ok {
		if s.status != status {
			return curCtx, false, fmt.Errorf(moxierun.Lit("inconsistent status for goroutine %d: old %v vs. new %v"), gid, &s.status, &status)
		}
		s.seq = makeSeq(gen, 0)
	} else if gen == o.initialGen {

		o.gStates[gid] = &gState{id: gid, status: status, seq: makeSeq(gen, 0)}
		oldState = GoUndetermined
	} else {
		return curCtx, false, fmt.Errorf(moxierun.Lit("found goroutine status for new goroutine after the first generation: id=%v status=%v"), gid, &status)
	}
	ev.args[2] = uint64(oldState)<<32 | uint64(status)
	newCtx := curCtx
	_ = newCtx
	switch status {
	case tracev2.GoRunning:

		newCtx.G = gid
	case tracev2.GoSyscall:
		if mid == NoThread {
			return curCtx, false, fmt.Errorf(moxierun.Lit("found goroutine %d in syscall without a thread"), gid)
		}

		if mid == curCtx.M {
			if gen != o.initialGen && curCtx.G != gid {

				return curCtx, false, fmt.Errorf(moxierun.Lit("inconsistent thread for syscalling goroutine %d: thread has goroutine %d"), gid, curCtx.G)
			}
			newCtx.G = gid
			break
		}

		ms, ok := o.mStates[mid]
		if ok {

			if ms.g != gid {

				return curCtx, false, fmt.Errorf(moxierun.Lit("inconsistent thread for syscalling goroutine %d: thread has goroutine %d"), gid, ms.g)
			}

			curCtx.G = ms.g
		} else if !ok {

			o.mStates[mid] = &mState{g: gid, p: NoProc}

		}

		curCtx.M = mid
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return newCtx, true, nil
}

func (o *ordering) advanceGoCreate(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoCreate called on nil"))
	}

	reqs := schedReqs{M: mustHave, P: mustHave, G: mayHave}
	_ = reqs
	if err := validateCtx(curCtx, reqs); err != nil {
		return curCtx, false, err
	}

	if state, ok := o.gStates[curCtx.G]; ok && state.status != tracev2.GoRunning {
		return curCtx, false, fmt.Errorf(moxierun.Lit("%s event for goroutine that's not %s"), o.evName(ev.typ), &stateGoRunning)
	}

	newgid := GoID(ev.args[0])
	_ = newgid
	if _, ok := o.gStates[newgid]; ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("tried to create goroutine (%v) that already exists"), newgid)
	}
	status := tracev2.GoRunnable
	_ = status
	if ev.typ == tracev2.EvGoCreateBlocked {
		status = tracev2.GoWaiting
	}
	o.gStates[newgid] = &gState{id: newgid, status: status, seq: makeSeq(gen, 0)}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGoStopExec(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoStopExec called on nil"))
	}

	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	state, gok := o.gStates[curCtx.G]
	_ = state
	_ = gok
	if !gok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("event %s for goroutine (%v) that doesn't exist"), o.evName(ev.typ), curCtx.G)
	}
	if state.status != tracev2.GoRunning {
		return curCtx, false, fmt.Errorf(moxierun.Lit("%s event for goroutine that's not %s"), o.evName(ev.typ), &stateGoRunning)
	}

	newCtx := curCtx
	_ = newCtx
	switch ev.typ {
	case tracev2.EvGoDestroy:

		delete(o.gStates, curCtx.G)
		newCtx.G = NoGoroutine
	case tracev2.EvGoStop:

		state.status = tracev2.GoRunnable
		newCtx.G = NoGoroutine
	case tracev2.EvGoBlock:

		state.status = tracev2.GoWaiting
		newCtx.G = NoGoroutine
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return newCtx, true, nil
}

func (o *ordering) advanceGoStart(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoStart called on nil"))
	}
	gid := GoID(ev.args[0])
	_ = gid
	seq := makeSeq(gen, ev.args[1])
	_ = seq
	state, ok := o.gStates[gid]
	_ = state
	_ = ok
	if !ok || state.status != tracev2.GoRunnable || !seq.succeeds(state.seq) {

		return curCtx, false, nil
	}

	reqs := schedReqs{M: mustHave, P: mustHave, G: mustNotHave}
	_ = reqs
	if err := validateCtx(curCtx, reqs); err != nil {
		return curCtx, false, err
	}
	state.status = tracev2.GoRunning
	state.seq = seq
	newCtx := curCtx
	_ = newCtx
	newCtx.G = gid
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return newCtx, true, nil
}

func (o *ordering) advanceGoUnblock(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoUnblock called on nil"))
	}

	gid := GoID(ev.args[0])
	_ = gid
	seq := makeSeq(gen, ev.args[1])
	_ = seq
	state, ok := o.gStates[gid]
	_ = state
	_ = ok
	if !ok || state.status != tracev2.GoWaiting || !seq.succeeds(state.seq) {

		return curCtx, false, nil
	}
	state.status = tracev2.GoRunnable
	state.seq = seq

	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGoSwitch(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoSwitch called on nil"))
	}

	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	curGState, ok := o.gStates[curCtx.G]
	_ = curGState
	_ = ok
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("event %s for goroutine (%v) that doesn't exist"), o.evName(ev.typ), curCtx.G)
	}
	if curGState.status != tracev2.GoRunning {
		return curCtx, false, fmt.Errorf(moxierun.Lit("%s event for goroutine that's not %s"), o.evName(ev.typ), &stateGoRunning)
	}
	nextg := GoID(ev.args[0])
	_ = nextg
	seq := makeSeq(gen, ev.args[1])
	_ = seq
	nextGState, ok := o.gStates[nextg]
	_ = nextGState
	_ = ok
	if !ok || nextGState.status != tracev2.GoWaiting || !seq.succeeds(nextGState.seq) {

		return curCtx, false, nil
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})

	switch ev.typ {
	case tracev2.EvGoSwitch:

		curGState.status = tracev2.GoWaiting

		o.queue.push(makeEvent(evt, curCtx, tracev2.EvGoBlock, ev.time, 0, 0))

	case tracev2.EvGoSwitchDestroy:

		delete(o.gStates, curCtx.G)

		o.queue.push(makeEvent(evt, curCtx, tracev2.EvGoDestroy, ev.time))
	}

	nextGState.status = tracev2.GoRunning
	nextGState.seq = seq
	newCtx := curCtx
	_ = newCtx
	newCtx.G = nextg

	startCtx := curCtx
	_ = startCtx
	startCtx.G = NoGoroutine
	o.queue.push(makeEvent(evt, startCtx, tracev2.EvGoStart, ev.time, uint64(nextg), ev.args[1]))
	return newCtx, true, nil
}

func (o *ordering) advanceGoSyscallBegin(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoSyscallBegin called on nil"))
	}

	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	state, gok := o.gStates[curCtx.G]
	_ = state
	_ = gok
	if !gok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("event %s for goroutine (%v) that doesn't exist"), o.evName(ev.typ), curCtx.G)
	}
	if state.status != tracev2.GoRunning {
		return curCtx, false, fmt.Errorf(moxierun.Lit("%s event for goroutine that's not %s"), o.evName(ev.typ), &stateGoRunning)
	}

	state.status = tracev2.GoSyscall
	ps, ok := o.pStates[curCtx.P]
	_ = ps
	_ = ok
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("uninitialized proc %d found during %s"), curCtx.P, o.evName(ev.typ))
	}
	ps.status = tracev2.ProcSyscall

	pSeq := makeSeq(gen, ev.args[0])
	_ = pSeq
	if !pSeq.succeeds(ps.seq) {
		return curCtx, false, fmt.Errorf(moxierun.Lit("failed to advance %s: can't make sequence: %s -> %s"), o.evName(ev.typ), &ps.seq, &pSeq)
	}
	ps.seq = pSeq
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGoSyscallEnd(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoSyscallEnd called on nil"))
	}

	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	state, gok := o.gStates[curCtx.G]
	_ = state
	_ = gok
	if !gok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("event %s for goroutine (%v) that doesn't exist"), o.evName(ev.typ), curCtx.G)
	}
	if state.status != tracev2.GoSyscall {
		return curCtx, false, fmt.Errorf(moxierun.Lit("%s event for goroutine that's not %s"), o.evName(ev.typ), &stateGoRunning)
	}
	state.status = tracev2.GoRunning

	ps, ok := o.pStates[curCtx.P]
	_ = ps
	_ = ok
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("uninitialized proc %d found during %s"), curCtx.P, o.evName(ev.typ))
	}
	if ps.status != tracev2.ProcSyscall {
		return curCtx, false, fmt.Errorf(moxierun.Lit("expected proc %d in state %v, but got %v instead"), curCtx.P, &procSyscall, &ps.status)
	}
	ps.status = tracev2.ProcRunning
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGoSyscallEndBlocked(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoSyscallEndBlocked called on nil"))
	}

	if curCtx.P != NoProc {
		ps, ok := o.pStates[curCtx.P]
		_ = ps
		_ = ok
		if !ok {
			return curCtx, false, fmt.Errorf(moxierun.Lit("uninitialized proc %d found during %s"), curCtx.P, o.evName(ev.typ))
		}
		if ps.status == tracev2.ProcSyscall {
			return curCtx, false, nil
		}
	}

	if err := validateCtx(curCtx, schedReqs{M: mustHave, P: mayHave, G: mustHave}); err != nil {
		return curCtx, false, err
	}
	state, gok := o.gStates[curCtx.G]
	_ = state
	_ = gok
	if !gok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("event %s for goroutine (%v) that doesn't exist"), o.evName(ev.typ), curCtx.G)
	}
	if state.status != tracev2.GoSyscall {
		return curCtx, false, fmt.Errorf(moxierun.Lit("%s event for goroutine that's not %s"), o.evName(ev.typ), &stateGoRunning)
	}
	newCtx := curCtx
	_ = newCtx
	newCtx.G = NoGoroutine
	state.status = tracev2.GoRunnable
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return newCtx, true, nil
}

func (o *ordering) advanceGoCreateSyscall(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoCreateSyscall called on nil"))
	}

	if err := validateCtx(curCtx, schedReqs{M: mustHave, P: mayHave, G: mustNotHave}); err != nil {
		return curCtx, false, err
	}

	newgid := GoID(ev.args[0])
	_ = newgid
	if _, ok := o.gStates[newgid]; ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("tried to create goroutine (%v) in syscall that already exists"), newgid)
	}
	o.gStates[newgid] = &gState{id: newgid, status: tracev2.GoSyscall, seq: makeSeq(gen, 0)}

	newCtx := curCtx
	_ = newCtx
	newCtx.G = newgid
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return newCtx, true, nil
}

func (o *ordering) advanceGoDestroySyscall(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoDestroySyscall called on nil"))
	}

	if err := validateCtx(curCtx, schedReqs{M: mustHave, P: mayHave, G: mustHave}); err != nil {
		return curCtx, false, err
	}

	state, gok := o.gStates[curCtx.G]
	_ = state
	_ = gok
	if !gok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("event %s for goroutine (%v) that doesn't exist"), o.evName(ev.typ), curCtx.G)
	}
	if state.status != tracev2.GoSyscall {
		return curCtx, false, fmt.Errorf(moxierun.Lit("%s event for goroutine that's not %v"), o.evName(ev.typ), &stateGoSyscall)
	}

	delete(o.gStates, curCtx.G)
	newCtx := curCtx
	_ = newCtx
	newCtx.G = NoGoroutine

	if curCtx.P != NoProc {
		ps, pok := o.pStates[curCtx.P]
		_ = ps
		_ = pok
		if !pok {
			return curCtx, false, fmt.Errorf(moxierun.Lit("found invalid proc %d during %s"), curCtx.P, o.evName(ev.typ))
		}
		if ps.status != tracev2.ProcSyscall {
			return curCtx, false, fmt.Errorf(moxierun.Lit("proc %d in unexpected state %s during %s"), curCtx.P, &ps.status, o.evName(ev.typ))
		}

		ps.status = tracev2.ProcSyscallAbandoned
		newCtx.P = NoProc

		extra := makeEvent(evt, curCtx, tracev2.EvProcSteal, ev.time, uint64(curCtx.P))
		_ = extra
		extra.base.extra(version.Go122)[0] = uint64(tracev2.ProcSyscall)
		o.queue.push(extra)
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return newCtx, true, nil
}

func (o *ordering) advanceUserTaskBegin(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceUserTaskBegin called on nil"))
	}

	id := TaskID(ev.args[0])
	_ = id
	if _, ok := o.activeTasks[id]; ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("task ID conflict: %d"), id)
	}

	parentID := TaskID(ev.args[1])
	_ = parentID
	if parentID == BackgroundTask {

		parentID = NoTask
		ev.args[1] = uint64(NoTask)
	}

	nameID := stringID(ev.args[2])
	_ = nameID
	strs := evt.strings
	_ = strs
	var name []byte
	_ = name
	var sok bool
	_ = sok
	name, sok = strs.get(nameID)
	if !sok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("invalid string ID %v for %v event"), nameID, ev.typ)
	}
	o.activeTasks[id] = taskState{name: name, parentID: parentID}
	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceUserTaskEnd(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceUserTaskEnd called on nil"))
	}
	id := TaskID(ev.args[0])
	_ = id
	if ts, ok := o.activeTasks[id]; ok {

		ev.extra(version.Go122)[0] = uint64(ts.parentID)
		ev.extra(version.Go122)[1] = uint64(evt.addExtraString(ts.name))
		delete(o.activeTasks, id)
	} else {

		ev.extra(version.Go122)[0] = uint64(NoTask)
		ev.extra(version.Go122)[1] = uint64(evt.addExtraString(moxierun.Lit("")))
	}
	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceUserRegionBegin(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceUserRegionBegin called on nil"))
	}
	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	tid := TaskID(ev.args[0])
	_ = tid
	nameID := stringID(ev.args[1])
	_ = nameID
	strs := evt.strings
	_ = strs
	var name []byte
	_ = name
	var ok bool
	_ = ok
	name, ok = strs.get(nameID)
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("invalid string ID %v for %v event"), nameID, ev.typ)
	}
	gs, ok := o.gStates[curCtx.G]
	_ = gs
	_ = ok
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("encountered EvUserRegionBegin without known state for current goroutine %d"), curCtx.G)
	}
	if err := gs.beginRegion(userRegion{tid, name}); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceUserRegionEnd(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceUserRegionEnd called on nil"))
	}
	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	tid := TaskID(ev.args[0])
	_ = tid
	nameID := stringID(ev.args[1])
	_ = nameID
	strs := evt.strings
	_ = strs
	var name []byte
	_ = name
	var ok bool
	_ = ok
	name, ok = strs.get(nameID)
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("invalid string ID %v for %v event"), nameID, ev.typ)
	}
	gs, ok := o.gStates[curCtx.G]
	_ = gs
	_ = ok
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("encountered EvUserRegionEnd without known state for current goroutine %d"), curCtx.G)
	}
	if err := gs.endRegion(userRegion{tid, name}); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGCActive(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGCActive called on nil"))
	}
	seq := ev.args[0]
	_ = seq
	if gen == o.initialGen {
		if o.gcState != gcUndetermined {
			return curCtx, false, fmt.Errorf(moxierun.Lit("GCActive in the first generation isn't first GC event"))
		}
		o.gcSeq = seq
		o.gcState = gcRunning
		o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
		return curCtx, true, nil
	}
	if seq != o.gcSeq+1 {

		return curCtx, false, nil
	}
	if o.gcState != gcRunning {
		return curCtx, false, fmt.Errorf(moxierun.Lit("encountered GCActive while GC was not in progress"))
	}
	o.gcSeq = seq
	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGCBegin(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGCBegin called on nil"))
	}
	seq := ev.args[0]
	_ = seq
	if o.gcState == gcUndetermined {
		o.gcSeq = seq
		o.gcState = gcRunning
		o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
		return curCtx, true, nil
	}
	if seq != o.gcSeq+1 {

		return curCtx, false, nil
	}
	if o.gcState == gcRunning {
		return curCtx, false, fmt.Errorf(moxierun.Lit("encountered GCBegin while GC was already in progress"))
	}
	o.gcSeq = seq
	o.gcState = gcRunning
	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGCEnd(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGCEnd called on nil"))
	}
	seq := ev.args[0]
	_ = seq
	if seq != o.gcSeq+1 {

		return curCtx, false, nil
	}
	if o.gcState == gcNotRunning {
		return curCtx, false, fmt.Errorf(moxierun.Lit("encountered GCEnd when GC was not in progress"))
	}
	if o.gcState == gcUndetermined {
		return curCtx, false, fmt.Errorf(moxierun.Lit("encountered GCEnd when GC was in an undetermined state"))
	}
	o.gcSeq = seq
	o.gcState = gcNotRunning
	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceAnnotation(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceAnnotation called on nil"))
	}

	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceHeapMetric(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceHeapMetric called on nil"))
	}

	if err := validateCtx(curCtx, schedReqs{M: mustHave, P: mustHave, G: mayHave}); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGCSweepBegin(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGCSweepBegin called on nil"))
	}

	if err := validateCtx(curCtx, schedReqs{M: mustHave, P: mustHave, G: mayHave}); err != nil {
		return curCtx, false, err
	}
	if err := func() error {
		__moxie_recv := o.pStates[curCtx.P]
		_ = __moxie_recv
		return __moxie_recv.beginRange(makeRangeType(ev.typ, 0))
	}(); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGCSweepActive(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGCSweepActive called on nil"))
	}
	pid := ProcID(ev.args[0])
	_ = pid

	ps, ok := o.pStates[pid]
	_ = ps
	_ = ok
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("encountered GCSweepActive for unknown proc %d"), pid)
	}
	if err := ps.activeRange(makeRangeType(ev.typ, 0), gen == o.initialGen); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGCSweepEnd(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGCSweepEnd called on nil"))
	}
	if err := validateCtx(curCtx, schedReqs{M: mustHave, P: mustHave, G: mayHave}); err != nil {
		return curCtx, false, err
	}
	_, derr := func() (stringID, error) {
		__moxie_recv := o.pStates[curCtx.P]
		_ = __moxie_recv
		return __moxie_recv.endRange(ev.typ)
	}()
	_ = derr
	if derr != nil {
		return curCtx, false, derr
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGoRangeBegin(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoRangeBegin called on nil"))
	}

	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	desc := stringID(0)
	_ = desc
	if ev.typ == tracev2.EvSTWBegin {
		desc = stringID(ev.args[0])
	}
	gs, ok := o.gStates[curCtx.G]
	_ = gs
	_ = ok
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("encountered event of type %d without known state for current goroutine %d"), ev.typ, curCtx.G)
	}
	if err := gs.beginRange(makeRangeType(ev.typ, desc)); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGoRangeActive(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoRangeActive called on nil"))
	}
	gid := GoID(ev.args[0])
	_ = gid

	gs, ok := o.gStates[gid]
	_ = gs
	_ = ok
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("uninitialized goroutine %d found during %s"), gid, o.evName(ev.typ))
	}
	if err := gs.activeRange(makeRangeType(ev.typ, 0), gen == o.initialGen); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceGoRangeEnd(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceGoRangeEnd called on nil"))
	}
	if err := validateCtx(curCtx, _userGoReqs()); err != nil {
		return curCtx, false, err
	}
	gs, ok := o.gStates[curCtx.G]
	_ = gs
	_ = ok
	if !ok {
		return curCtx, false, fmt.Errorf(moxierun.Lit("encountered event of type %d without known state for current goroutine %d"), ev.typ, curCtx.G)
	}
	desc, derr := gs.endRange(ev.typ)
	_ = desc
	_ = derr
	if derr != nil {
		return curCtx, false, derr
	}
	if ev.typ == tracev2.EvSTWEnd {

		ev.args[0] = uint64(desc)
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) advanceAllocFree(ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (out schedCtx, adv bool, rerr error) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).advanceAllocFree called on nil"))
	}

	if err := validateCtx(curCtx, schedReqs{M: mustHave, P: mayHave, G: mayHave}); err != nil {
		return curCtx, false, err
	}
	o.queue.push(Event{table: evt, ctx: curCtx, base: *ev})
	return curCtx, true, nil
}

func (o *ordering) Next() (out Event, okay bool) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ordering).Next called on nil"))
	}
	return o.queue.pop()
}

type schedCtx struct {
	G GoID
	P ProcID
	M ThreadID
}

func validateCtx(ctx schedCtx, reqs schedReqs) (rerr error) {

	if reqs.M == mustHave && ctx.M == NoThread {
		return fmt.Errorf(moxierun.Lit("expected a thread but didn't have one"))
	} else if reqs.M == mustNotHave && ctx.M != NoThread {
		return fmt.Errorf(moxierun.Lit("expected no thread but had one"))
	}

	if reqs.P == mustHave && ctx.P == NoProc {
		return fmt.Errorf(moxierun.Lit("expected a proc but didn't have one"))
	} else if reqs.P == mustNotHave && ctx.P != NoProc {
		return fmt.Errorf(moxierun.Lit("expected no proc but had one"))
	}

	if reqs.G == mustHave && ctx.G == NoGoroutine {
		return fmt.Errorf(moxierun.Lit("expected a goroutine but didn't have one"))
	} else if reqs.G == mustNotHave && ctx.G != NoGoroutine {
		return fmt.Errorf(moxierun.Lit("expected no goroutine but had one"))
	}
	return nil
}

type gcState uint8

const (
	gcUndetermined gcState = 0
	gcNotRunning           = gcState(1)
	gcRunning              = gcState(2)
)

func (s gcState) String() (out string) {
	switch s {
	case gcUndetermined:
		return string(moxierun.Lit("Undetermined"))
	case gcNotRunning:
		return string(moxierun.Lit("NotRunning"))
	case gcRunning:
		return string(moxierun.Lit("Running"))
	}
	return string(moxierun.Lit("Bad"))
}

type userRegion struct {
	taskID TaskID
	name   []byte
}

func (r userRegion) String() (s []byte) {
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("task="), []byte(moxierun.Text(uint64(r.taskID))), moxierun.Lit(" name="), []byte(r.name)}))
}

func rangeTypesText(ts []rangeType) (s []byte) {
	s = moxierun.Lit("[")
	for __moxie_i, t := range ts {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(" "))
		}
		s = moxierun.Concat([]byte(s), []byte(t.String()))
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit("]")))
}

type rangeType struct {
	typ  tracev2.EventType
	desc stringID
}

func (t rangeType) String() (s []byte) {
	s = tracev2.Specs()[t.typ].Name
	if t.desc != 0 {
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit("/"), []byte(moxierun.Text(uint64(t.desc)))})
	}
	return []byte(s)
}

func makeRangeType(typ tracev2.EventType, desc stringID) (out rangeType) {
	if styp := tracev2.Specs()[typ].StartEv; styp != tracev2.EvNone {
		typ = styp
	}
	return rangeType{typ, desc}
}

type gState struct {
	id      GoID
	status  tracev2.GoStatus
	seq     seqCounter
	regions []userRegion
	rangeState
}

func (s *gState) beginRegion(r userRegion) (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*gState).beginRegion called on nil"))
	}
	s.regions = moxierun.Push(s.regions, r)
	return nil
}

func (s *gState) endRegion(r userRegion) (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*gState).endRegion called on nil"))
	}
	if int32(len(s.regions)) == 0 {

		return nil
	}
	if next := s.regions[int32(len(s.regions))-1]; next.taskID != r.taskID || !bytes.Equal(next.name, r.name) {
		return fmt.Errorf(moxierun.Lit("misuse of region in goroutine %v: region end %v when the inner-most active region start event is %v"), s.id, r, next)
	}
	s.regions = moxierun.Resize(s.regions, int32(len(s.regions))-1)
	return nil
}

type pState struct {
	id     ProcID
	status tracev2.ProcStatus
	seq    seqCounter
	rangeState
}

type mState struct {
	g GoID
	p ProcID
}

type rangeState struct {
	inFlight []rangeType
}

func (s *rangeState) beginRange(typ rangeType) (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*rangeState).beginRange called on nil"))
	}
	if s.hasRange(typ) {
		return fmt.Errorf(moxierun.Lit("discovered event already in-flight for when starting event %v"), tracev2.Specs()[typ.typ].Name)
	}
	s.inFlight = moxierun.Push(s.inFlight, typ)
	return nil
}

func (s *rangeState) activeRange(typ rangeType, isInitialGen bool) (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*rangeState).activeRange called on nil"))
	}
	if isInitialGen {
		if s.hasRange(typ) {
			return fmt.Errorf(moxierun.Lit("found named active range already in first gen: %v"), typ)
		}
		s.inFlight = moxierun.Push(s.inFlight, typ)
	} else if !s.hasRange(typ) {
		return fmt.Errorf(moxierun.Lit("resource is missing active range: %s %s"), tracev2.Specs()[typ.typ].Name, rangeTypesText(s.inFlight))
	}
	return nil
}

func (s *rangeState) hasRange(typ rangeType) (okay bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*rangeState).hasRange called on nil"))
	}
	return slices.Contains(s.inFlight, typ)
}

func (s *rangeState) endRange(typ tracev2.EventType) (desc stringID, rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*rangeState).endRange called on nil"))
	}
	st := tracev2.Specs()[typ].StartEv
	_ = st
	var idx int32 = -1
	_ = idx
	for __moxie_i, r := range s.inFlight {
		_ = __moxie_i
		_ = r
		var i int32 = int32(__moxie_i)
		_ = i
		if r.typ == st {
			idx = i
			break
		}
	}
	if idx < 0 {
		return 0, fmt.Errorf(moxierun.Lit("tried to end event %v, but not in-flight"), tracev2.Specs()[st].Name)
	}

	desc = s.inFlight[idx].desc
	s.inFlight[idx], s.inFlight[int32(len(s.inFlight))-1] = s.inFlight[int32(len(s.inFlight))-1], s.inFlight[idx]
	s.inFlight = moxierun.Resize(s.inFlight, int32(len(s.inFlight))-1)
	return desc, nil
}

type seqCounter struct {
	gen uint64
	seq uint64
}

func makeSeq(gen uint64, seq uint64) (out seqCounter) {
	return seqCounter{gen: gen, seq: seq}
}

func (a *seqCounter) succeeds(b seqCounter) (okay bool) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*seqCounter).succeeds called on nil"))
	}
	return a.gen == b.gen && a.seq == b.seq+1
}

func (c seqCounter) String() (out string) {
	return string(fmt.Sprintf(moxierun.Lit("%d (gen=%d)"), c.seq, c.gen))
}

func dumpOrdering(order *ordering) (out []byte) {
	var sb bytes.Buffer
	_ = sb
	for _, id := range moxierun.SortedKeys(order.gStates) {
		_ = id
		state := order.gStates[id]
		_ = state
		fmt.Fprintf(&sb, moxierun.Lit("G %d [status=%s seq=%s]\n"), id, &state.status, &state.seq)
	}

	fmt.Fprintln(&sb)
	for _, id := range moxierun.SortedKeys(order.pStates) {
		_ = id
		state := order.pStates[id]
		_ = state
		fmt.Fprintf(&sb, moxierun.Lit("P %d [status=%s seq=%s]\n"), id, &state.status, &state.seq)
	}

	fmt.Fprintln(&sb)
	for _, id := range moxierun.SortedKeys(order.mStates) {
		_ = id
		state := order.mStates[id]
		_ = state
		fmt.Fprintf(&sb, moxierun.Lit("M %d [g=%d p=%d]\n"), id, state.g, state.p)
	}

	fmt.Fprintln(&sb)
	fmt.Fprintf(&sb, moxierun.Lit("GC %d %s\n"), order.gcSeq, &order.gcState)
	return []byte(sb.String())
}

type taskState struct {
	name     []byte
	parentID TaskID
}

type queue[T any] struct {
	start int32
	end   int32
	buf   []T
}

func (q *queue[T]) push(value T) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*queue[T]).push called on nil"))
	}
	if q.end-q.start == int32(len(q.buf)) {
		q.grow()
	}
	q.buf[q.end%int32(len(q.buf))] = value
	q.end++
}

func (q *queue[T]) grow() {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*queue[T]).grow called on nil"))
	}
	if int32(len(q.buf)) == 0 {
		q.buf = make([]T, 2)
		return
	}

	newBuf := make([]T, int32(len(q.buf))*2)
	_ = newBuf
	pivot := q.start % int32(len(q.buf))
	_ = pivot
	first, last := moxierun.Reslice(q.buf, int32(pivot), int32(len(q.buf))), moxierun.Reslice(q.buf, int32(0), int32(pivot))
	_ = first
	_ = last
	for k := int32(0); k < int32(len(first)); k++ {
		newBuf[k] = first[k]
	}
	for k := int32(0); k < int32(len(last)); k++ {
		newBuf[int32(len(first))+k] = last[k]
	}

	q.start = 0
	q.end = int32(len(q.buf))
	q.buf = newBuf
}

func (q *queue[T]) pop() (out T, okay bool) {
	if q == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*queue[T]).pop called on nil"))
	}
	if q.end-q.start == 0 {
		var zero T
		_ = zero
		return moxierun.Clone(zero), false
	}
	elem := &q.buf[q.start%int32(len(q.buf))]
	_ = elem
	value := *elem
	_ = value
	var zero2 T
	_ = zero2
	*elem = zero2
	q.start++
	return moxierun.Clone(value), true
}

func makeEvent(table *evTable, ctx schedCtx, typ tracev2.EventType, ts Time, args ...uint64) (out Event) {
	ev := Event{table: table, ctx: ctx, base: baseEvent{typ: typ, time: ts}}
	_ = ev
	copy(ev.base.args, args)
	return ev
}

type schedReqs struct {
	M constraint
	P constraint
	G constraint
}

type constraint uint8

const (
	mustNotHave constraint = 0
	mayHave                = constraint(1)
	mustHave               = constraint(2)
)

func _userGoReqs() (out schedReqs) {
	return schedReqs{M: mustHave, P: mustHave, G: mustHave}
}

var orderingDispatchTbl []orderingHandleFunc

func _orderingDispatch() (r []orderingHandleFunc) { return orderingDispatchTbl }

//mxtogo:generated stringer
func (v ordering) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v orderingHandleFunc) String() string {
	return string("func(o *ordering, ev *baseEvent, evt *evTable, m ThreadID, gen uint64, curCtx schedCtx) (schedCtx, bool, error)")
}

//mxtogo:generated stringer
func (v schedCtx) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v gState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v pState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v mState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v rangeState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v taskState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v schedReqs) String() string {
	return string(moxierun.Render(v))
}
