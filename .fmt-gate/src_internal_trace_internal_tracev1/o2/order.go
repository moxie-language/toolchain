package tracev1

import (
	"moxieout/errors"
	"moxieout/moxierun"
)

type orderEvent struct {
	ev   Event
	proc *proc
}

type gStatus int32

type gState struct {
	seq    uint64
	status gStatus
}

const (
	gDead     gStatus = 0
	gRunnable         = gStatus(1)
	gRunning          = gStatus(2)
	gWaiting          = gStatus(3)
)

var unordered = ^uint64(0)

var garbage = ^uint64(0) - 1

var noseq = ^uint64(0)

var seqinc = ^uint64(0) - 1

func stateTransition(ev *Event) (g uint64, istate gState, next gState) {

	switch ev.Type {
	case EvGoCreate:
		g = ev.Arg(0)
		istate = gState{0, gDead}
		next = gState{1, gRunnable}
		return g, istate, next
	case EvGoWaiting, EvGoInSyscall:
		g = ev.G
		istate = gState{1, gRunnable}
		next = gState{2, gWaiting}
		return g, istate, next
	case EvGoStart, EvGoStartLabel:
		g = ev.G
		istate = gState{ev.Arg(1), gRunnable}
		next = gState{ev.Arg(1) + 1, gRunning}
		return g, istate, next
	case EvGoStartLocal:

		g = ev.G
		istate = gState{noseq, gRunnable}
		next = gState{seqinc, gRunning}
		return g, istate, next
	case EvGoBlock, EvGoBlockSend, EvGoBlockRecv, EvGoBlockSelect, EvGoBlockSync, EvGoBlockCond, EvGoBlockNet, EvGoSleep, EvGoSysBlock, EvGoBlockGC:
		g = ev.G
		istate = gState{noseq, gRunning}
		next = gState{noseq, gWaiting}
		return g, istate, next
	case EvGoSched, EvGoPreempt:
		g = ev.G
		istate = gState{noseq, gRunning}
		next = gState{noseq, gRunnable}
		return g, istate, next
	case EvGoUnblock, EvGoSysExit:
		g = ev.Arg(0)
		istate = gState{ev.Arg(1), gWaiting}
		next = gState{ev.Arg(1) + 1, gRunnable}
		return g, istate, next
	case EvGoUnblockLocal, EvGoSysExitLocal:
		g = ev.Arg(0)
		istate = gState{noseq, gWaiting}
		next = gState{seqinc, gRunnable}
		return g, istate, next
	case EvGCStart:
		g = garbage
		istate = gState{ev.Arg(0), gDead}
		next = gState{ev.Arg(0) + 1, gDead}
		return g, istate, next
	default:

		g = unordered
		return g, istate, next
	}
	panic("moxie: unreachable")
}

func transitionReady(g uint64, curr gState, istate gState) (ready bool) {
	return g == unordered || (istate.seq == noseq || istate.seq == curr.seq) && istate.status == curr.status
}

func transition(gs map[uint64]gState, g uint64, istate gState, next gState) (rerr error) {
	if g == unordered {
		return nil
	}
	curr := gs[g]
	_ = curr
	if !transitionReady(g, curr, istate) {

		return errors.New(moxierun.Lit("encountered impossible goroutine state transition"))
	}
	switch next.seq {
	case noseq:
		next.seq = curr.seq
	case seqinc:
		next.seq = curr.seq + 1
	}
	gs[g] = next
	return nil
}

func orderEventLess(l []orderEvent, i int32, j int32) (less bool) {
	return l[i].ev.Ts < l[j].ev.Ts
}

func orderEventPush(h []orderEvent, x orderEvent) (out []orderEvent) {
	out = moxierun.Push(h, x)
	heapUp(out, int32(len(out))-1)
	return out
}

func orderEventPop(h []orderEvent) (out []orderEvent, x orderEvent) {
	var n int32 = int32(len(h)) - 1
	_ = n
	h[0], h[n] = h[n], h[0]
	heapDown(h, 0, n)
	x = h[int32(len(h))-1]
	out = moxierun.Reslice(h, int32(0), int32(int32(len(h))-1))
	return moxierun.Clone(out), x
}

func heapUp(h []orderEvent, j int32) {
	for {
		i := (j - 1) / 2
		_ = i
		if i == j || !orderEventLess(h, j, i) {
			break
		}
		h[i], h[j] = h[j], h[i]
		j = i
	}
}

func heapDown(h []orderEvent, i0 int32, n int32) (moved bool) {
	i := i0
	_ = i
	for {
		j1 := 2*i + 1
		_ = j1
		if j1 >= n || j1 < 0 {

			break
		}
		j := j1
		_ = j
		if j2 := j1 + 1; j2 < n && orderEventLess(h, j2, j1) {
			j = j2
		}
		if !orderEventLess(h, j, i) {
			break
		}
		h[i], h[j] = h[j], h[i]
		i = j
	}
	return i > i0
}

//mxtogo:generated stringer
func (v orderEvent) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v gState) String() string {
	return string(moxierun.Render(v))
}
