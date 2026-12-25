package array

import (
	"moxieout/moxierun"
	"unsafe"
)

type View struct {
	ptr    unsafe.Pointer
	elemSz uintptr
	n      int32
	cur    int32
}

func At(base unsafe.Pointer, elemSz uintptr, n int32) (a View) {
	a.ptr = base
	a.elemSz = elemSz
	a.n = n
	a.cur = 0
	return
}

func (a *View) Len() (n int32) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: array.(*View).Len called on nil"))
	}
	return a.n
}

func (a *View) Current() (p unsafe.Pointer) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: array.(*View).Current called on nil"))
	}
	return unsafe.Add(a.ptr, uintptr(a.cur)*a.elemSz)
}

func (a *View) Ptr(i int32) (p unsafe.Pointer) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: array.(*View).Ptr called on nil"))
	}
	return unsafe.Add(a.ptr, uintptr(i)*a.elemSz)
}

func (a *View) More() (ok bool) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: array.(*View).More called on nil"))
	}
	return a.cur >= 0 && a.cur < a.n
}

func (a *View) Next() {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: array.(*View).Next called on nil"))
	}
	a.cur++
}

func (a *View) Prev() {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: array.(*View).Prev called on nil"))
	}
	a.cur--
}

func (a *View) Seek(i int32) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: array.(*View).Seek called on nil"))
	}
	a.cur = i
}

func (a *View) First() {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: array.(*View).First called on nil"))
	}
	a.cur = 0
}

func (a *View) Last() {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: array.(*View).Last called on nil"))
	}
	a.cur = a.n - 1
}

//mxtogo:generated stringer
func (v View) String() string {
	return string(moxierun.Render(v))
}
