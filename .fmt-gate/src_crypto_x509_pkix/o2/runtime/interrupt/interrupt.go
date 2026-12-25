package interrupt

import (
	"moxieout/moxierun"
	"unsafe"
)

type Interrupt struct {
	num int32
}

func New(id int32, handler func(Interrupt)) (r0 Interrupt) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname New is not implemented"))
	panic("moxie: unreachable")
}

type handle struct {
	context unsafe.Pointer
	funcPtr uintptr
	Interrupt
}

//mxtogo:generated stringer
func (v Interrupt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v handle) String() string {
	return string(moxierun.Render(v))
}
