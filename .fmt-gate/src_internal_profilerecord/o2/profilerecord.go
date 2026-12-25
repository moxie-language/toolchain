package profilerecord

import "moxieout/moxierun"

type StackRecord struct {
	Stack []uintptr
}

type MemProfileRecord struct {
	AllocBytes   int64
	FreeBytes    int64
	AllocObjects int64
	FreeObjects  int64
	Stack        []uintptr
}

func (r *MemProfileRecord) InUseBytes() (n int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profilerecord.(*MemProfileRecord).InUseBytes called on nil"))
	}
	return r.AllocBytes - r.FreeBytes
}

func (r *MemProfileRecord) InUseObjects() (n int64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: profilerecord.(*MemProfileRecord).InUseObjects called on nil"))
	}
	return r.AllocObjects - r.FreeObjects
}

type BlockProfileRecord struct {
	Count  int64
	Cycles int64
	Stack  []uintptr
}
//mxtogo:generated stringer
func (v StackRecord) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v MemProfileRecord) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v BlockProfileRecord) String() string {
	return string(moxierun.Render(v))
}
