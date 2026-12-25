package unsafeheader

import (
	"moxieout/moxierun"
	"unsafe"
)

type Slice struct {
	Data unsafe.Pointer
	Len  int32
	Cap  int32
}

type String struct {
	Data unsafe.Pointer
	Len  int32
	Cap  int32
}

//mxtogo:generated stringer
func (v Slice) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v String) String() string {
	return string(moxierun.Render(v))
}
