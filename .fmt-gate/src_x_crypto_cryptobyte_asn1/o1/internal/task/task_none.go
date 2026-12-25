package task

import "moxieout/moxierun"

type state struct {
}

var currentTask Task

func Current() (r0 *Task) { return &currentTask }

func Pause() {
	runtimePanic(moxierun.Lit("deadlock: Pause called in single-threaded domain"))
}

func (t *Task) Resume() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: task.(*Task).Resume called on nil"))
	}
	runtimePanic(moxierun.Lit("deadlock: Resume called in single-threaded domain"))
}

func OnSystemStack() (r0 bool) { return true }

func _panicstr(msg []byte) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname _panicstr is not implemented"))
}

func runtimePanic(str []byte) { _panicstr([]byte(str)) }
//mxtogo:generated stringer
func (v state) String() string {
	return string(moxierun.Render(v))
}
