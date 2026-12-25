package trace

import (
	"moxieout/fmt"
	"moxieout/moxierun"
)

type ThreadID int64

var NoThread = ThreadID(-1)

type ProcID int64

var NoProc = ProcID(-1)

type GoID int64

func (g GoID) Kind() (out ResourceKind) { return ResourceGoroutine }

func (p ProcID) Kind() (out ResourceKind) { return ResourceProc }

func (t ThreadID) Kind() (out ResourceKind) { return ResourceThread }

var NoGoroutine = GoID(-1)

type GoState uint8

const (
	GoUndetermined GoState = 0
	GoNotExist             = GoState(1)
	GoRunnable             = GoState(2)
	GoRunning              = GoState(3)
	GoWaiting              = GoState(4)
	GoSyscall              = GoState(5)
)

func (s GoState) Executing() (okay bool) {
	return s == GoRunning || s == GoSyscall
}

func (s GoState) String() (out string) {
	switch s {
	case GoUndetermined:
		return string(moxierun.Lit("Undetermined"))
	case GoNotExist:
		return string(moxierun.Lit("NotExist"))
	case GoRunnable:
		return string(moxierun.Lit("Runnable"))
	case GoRunning:
		return string(moxierun.Lit("Running"))
	case GoWaiting:
		return string(moxierun.Lit("Waiting"))
	case GoSyscall:
		return string(moxierun.Lit("Syscall"))
	}
	return string(moxierun.Lit("Bad"))
}

type ProcState uint8

const (
	ProcUndetermined ProcState = 0
	ProcNotExist               = ProcState(1)
	ProcRunning                = ProcState(2)
	ProcIdle                   = ProcState(3)
)

func (s ProcState) Executing() (okay bool) { return s == ProcRunning }

func (s ProcState) String() (out string) {
	switch s {
	case ProcUndetermined:
		return string(moxierun.Lit("Undetermined"))
	case ProcNotExist:
		return string(moxierun.Lit("NotExist"))
	case ProcRunning:
		return string(moxierun.Lit("Running"))
	case ProcIdle:
		return string(moxierun.Lit("Idle"))
	}
	return string(moxierun.Lit("Bad"))
}

type ResourceKind uint8

const (
	ResourceNone      ResourceKind = 0
	ResourceGoroutine              = ResourceKind(1)
	ResourceProc                   = ResourceKind(2)
	ResourceThread                 = ResourceKind(3)
)

func (r ResourceKind) String() (out string) {
	switch r {
	case ResourceNone:
		return string(moxierun.Lit("None"))
	case ResourceGoroutine:
		return string(moxierun.Lit("Goroutine"))
	case ResourceProc:
		return string(moxierun.Lit("Proc"))
	case ResourceThread:
		return string(moxierun.Lit("Thread"))
	}
	return string(moxierun.Lit("Bad"))
}

type ResourceID struct {
	Kind ResourceKind
	id   int64
}

func MakeResourceID[T interface {
	GoID | ProcID | ThreadID
	Kind() ResourceKind
}](id T) (out ResourceID) {
	var rd ResourceID
	_ = rd
	rd.Kind = id.Kind()
	rd.id = int64(id)
	return rd
}

func (r *ResourceID) Goroutine() (out GoID) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ResourceID).Goroutine called on nil"))
	}
	if r.Kind != ResourceGoroutine {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("attempted to get GoID from %s resource ID"), &r.Kind))
	}
	return GoID(r.id)
}

func (r *ResourceID) Proc() (out ProcID) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ResourceID).Proc called on nil"))
	}
	if r.Kind != ResourceProc {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("attempted to get ProcID from %s resource ID"), &r.Kind))
	}
	return ProcID(r.id)
}

func (r *ResourceID) Thread() (out ThreadID) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*ResourceID).Thread called on nil"))
	}
	if r.Kind != ResourceThread {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("attempted to get ThreadID from %s resource ID"), &r.Kind))
	}
	return ThreadID(r.id)
}

func (r ResourceID) String() (out string) {
	if r.Kind == ResourceNone {
		return string(r.Kind.String())
	}
	return string(fmt.Sprintf(moxierun.Lit("%s(%d)"), &r.Kind, r.id))
}

type StateTransition struct {
	Resource ResourceID
	Reason   []byte
	Stack    Stack
	id       int64
	oldState uint8
	newState uint8
}

func goStateTransition(id GoID, from GoState, to GoState) (out StateTransition) {
	return StateTransition{Resource: ResourceID{Kind: ResourceGoroutine, id: int64(id)}, oldState: uint8(from), newState: uint8(to)}
}

func procStateTransition(id ProcID, from ProcState, to ProcState) (out StateTransition) {
	return StateTransition{Resource: ResourceID{Kind: ResourceProc, id: int64(id)}, oldState: uint8(from), newState: uint8(to)}
}

func (d *StateTransition) Goroutine() (from GoState, to GoState) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*StateTransition).Goroutine called on nil"))
	}
	if d.Resource.Kind != ResourceGoroutine {
		moxierun.Fatal(moxierun.Lit("Goroutine called on non-Goroutine state transition"))
	}
	return GoState(d.oldState), GoState(d.newState)
}

func (d *StateTransition) Proc() (from ProcState, to ProcState) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*StateTransition).Proc called on nil"))
	}
	if d.Resource.Kind != ResourceProc {
		moxierun.Fatal(moxierun.Lit("Proc called on non-Proc state transition"))
	}
	return ProcState(d.oldState), ProcState(d.newState)
}

//mxtogo:generated stringer
func (v StateTransition) String() string {
	return string(moxierun.Render(v))
}
