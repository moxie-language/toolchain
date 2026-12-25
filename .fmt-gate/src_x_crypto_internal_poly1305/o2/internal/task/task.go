package task

import (
	"moxieout/moxierun"
	"unsafe"
)

type Task struct {
	Next          *Task
	Ptr           unsafe.Pointer
	Data          uint64
	state         state
	FipsIndicator uint8
	DeferFrame    unsafe.Pointer
}

func (t *Task) DataUint32() (r0 uint32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: task.(*Task).DataUint32 called on nil"))
	}
	return *(*uint32)(unsafe.Pointer(&t.Data))
}

func (t *Task) SetDataUint32(val uint32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: task.(*Task).SetDataUint32 called on nil"))
	}
	*(*uint32)(unsafe.Pointer(&t.Data)) = val
}

func (t *Task) CompareAndSwapDataUint32(old uint32, new uint32) (r0 bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: task.(*Task).CompareAndSwapDataUint32 called on nil"))
	}
	p := (*uint32)(unsafe.Pointer(&t.Data))
	_ = p
	if *p == old {
		*p = new
		return true
	}
	return false
}

//mxtogo:generated stringer
func (v Task) String() string {
	return string(moxierun.Render(v))
}
