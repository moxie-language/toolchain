package atomic

import (
	"moxieout/moxierun"
	"unsafe"
)

type Int32 struct {
	noCopy noCopy
	value  int32
}

func (i *Int32) Load() (out int32) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Int32).Load called on nil"))
	}
	return Loadint32(&i.value)
}

func (i *Int32) Store(value int32) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Int32).Store called on nil"))
	}
	Storeint32(&i.value, value)
}

func (i *Int32) CompareAndSwap(old int32, new int32) (out bool) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Int32).CompareAndSwap called on nil"))
	}
	return Casint32(&i.value, old, new)
}

func (i *Int32) Swap(new int32) (out int32) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Int32).Swap called on nil"))
	}
	return Xchgint32(&i.value, new)
}

func (i *Int32) Add(delta int32) (out int32) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Int32).Add called on nil"))
	}
	return Xaddint32(&i.value, delta)
}

type Int64 struct {
	noCopy noCopy
	_      align64
	value  int64
}

func (i *Int64) Load() (out int64) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Int64).Load called on nil"))
	}
	return Loadint64(&i.value)
}

func (i *Int64) Store(value int64) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Int64).Store called on nil"))
	}
	Storeint64(&i.value, value)
}

func (i *Int64) CompareAndSwap(old int64, new int64) (out bool) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Int64).CompareAndSwap called on nil"))
	}
	return Casint64(&i.value, old, new)
}

func (i *Int64) Swap(new int64) (out int64) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Int64).Swap called on nil"))
	}
	return Xchgint64(&i.value, new)
}

func (i *Int64) Add(delta int64) (out int64) {
	if i == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Int64).Add called on nil"))
	}
	return Xaddint64(&i.value, delta)
}

type Uint8 struct {
	noCopy noCopy
	value  uint8
}

func (u *Uint8) Load() (out uint8) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint8).Load called on nil"))
	}
	return Load8(&u.value)
}

func (u *Uint8) Store(value uint8) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint8).Store called on nil"))
	}
	Store8(&u.value, value)
}

func (u *Uint8) And(value uint8) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint8).And called on nil"))
	}
	And8(&u.value, value)
}

func (u *Uint8) Or(value uint8) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint8).Or called on nil"))
	}
	Or8(&u.value, value)
}

type Bool struct {
	u Uint8
}

func (b *Bool) Load() (out bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Bool).Load called on nil"))
	}
	return b.u.Load() != 0
}

func (b *Bool) Store(value bool) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Bool).Store called on nil"))
	}
	s := uint8(0)
	_ = s
	if value {
		s = 1
	}
	b.u.Store(s)
}

type Uint32 struct {
	noCopy noCopy
	value  uint32
}

func (u *Uint32) Load() (out uint32) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint32).Load called on nil"))
	}
	return Load(&u.value)
}

func (u *Uint32) LoadAcquire() (out uint32) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint32).LoadAcquire called on nil"))
	}
	return LoadAcq(&u.value)
}

func (u *Uint32) Store(value uint32) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint32).Store called on nil"))
	}
	Store(&u.value, value)
}

func (u *Uint32) StoreRelease(value uint32) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint32).StoreRelease called on nil"))
	}
	StoreRel(&u.value, value)
}

func (u *Uint32) CompareAndSwap(old uint32, new uint32) (out bool) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint32).CompareAndSwap called on nil"))
	}
	return Cas(&u.value, old, new)
}

func (u *Uint32) CompareAndSwapRelease(old uint32, new uint32) (out bool) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint32).CompareAndSwapRelease called on nil"))
	}
	return CasRel(&u.value, old, new)
}

func (u *Uint32) Swap(value uint32) (out uint32) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint32).Swap called on nil"))
	}
	return Xchg(&u.value, value)
}

func (u *Uint32) And(value uint32) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint32).And called on nil"))
	}
	And(&u.value, value)
}

func (u *Uint32) Or(value uint32) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint32).Or called on nil"))
	}
	Or(&u.value, value)
}

func (u *Uint32) Add(delta int32) (out uint32) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint32).Add called on nil"))
	}
	return Xadd(&u.value, delta)
}

type Uint64 struct {
	noCopy noCopy
	_      align64
	value  uint64
}

func (u *Uint64) Load() (out uint64) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint64).Load called on nil"))
	}
	return Load64(&u.value)
}

func (u *Uint64) Store(value uint64) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint64).Store called on nil"))
	}
	Store64(&u.value, value)
}

func (u *Uint64) CompareAndSwap(old uint64, new uint64) (out bool) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint64).CompareAndSwap called on nil"))
	}
	return Cas64(&u.value, old, new)
}

func (u *Uint64) Swap(value uint64) (out uint64) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint64).Swap called on nil"))
	}
	return Xchg64(&u.value, value)
}

func (u *Uint64) Add(delta int64) (out uint64) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint64).Add called on nil"))
	}
	return Xadd64(&u.value, delta)
}

type Uintptr struct {
	noCopy noCopy
	value  uintptr
}

func (u *Uintptr) Load() (out uintptr) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uintptr).Load called on nil"))
	}
	return Loaduintptr(&u.value)
}

func (u *Uintptr) LoadAcquire() (out uintptr) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uintptr).LoadAcquire called on nil"))
	}
	return LoadAcquintptr(&u.value)
}

func (u *Uintptr) Store(value uintptr) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uintptr).Store called on nil"))
	}
	Storeuintptr(&u.value, value)
}

func (u *Uintptr) StoreRelease(value uintptr) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uintptr).StoreRelease called on nil"))
	}
	StoreReluintptr(&u.value, value)
}

func (u *Uintptr) CompareAndSwap(old uintptr, new uintptr) (out bool) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uintptr).CompareAndSwap called on nil"))
	}
	return Casuintptr(&u.value, old, new)
}

func (u *Uintptr) Swap(value uintptr) (out uintptr) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uintptr).Swap called on nil"))
	}
	return Xchguintptr(&u.value, value)
}

func (u *Uintptr) Add(delta uintptr) (out uintptr) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uintptr).Add called on nil"))
	}
	return Xadduintptr(&u.value, delta)
}

type Float64 struct {
	u Uint64
}

func (f *Float64) Load() (out float64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Float64).Load called on nil"))
	}
	r := f.u.Load()
	_ = r
	return *(*float64)(unsafe.Pointer(&r))
}

func (f *Float64) Store(value float64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Float64).Store called on nil"))
	}
	f.u.Store(*(*uint64)(unsafe.Pointer(&value)))
}

type UnsafePointer struct {
	noCopy noCopy
	value  unsafe.Pointer
}

func (u *UnsafePointer) Load() (out unsafe.Pointer) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*UnsafePointer).Load called on nil"))
	}
	return Loadp(unsafe.Pointer(&u.value))
}

func (u *UnsafePointer) StoreNoWB(value unsafe.Pointer) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*UnsafePointer).StoreNoWB called on nil"))
	}
	StorepNoWB(unsafe.Pointer(&u.value), value)
}

func (u *UnsafePointer) Store(value unsafe.Pointer) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*UnsafePointer).Store called on nil"))
	}
	storePointer(&u.value, value)
}

func storePointer(ptr *unsafe.Pointer, new unsafe.Pointer) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname storePointer is not implemented"))
}

func (u *UnsafePointer) CompareAndSwapNoWB(old unsafe.Pointer, new unsafe.Pointer) (out bool) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*UnsafePointer).CompareAndSwapNoWB called on nil"))
	}
	return Casp1(&u.value, old, new)
}

func (u *UnsafePointer) CompareAndSwap(old unsafe.Pointer, new unsafe.Pointer) (out bool) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*UnsafePointer).CompareAndSwap called on nil"))
	}
	return casPointer(&u.value, old, new)
}

func casPointer(ptr *unsafe.Pointer, old unsafe.Pointer, new unsafe.Pointer) (out bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname casPointer is not implemented"))
	panic("moxie: unreachable")
}

type Pointer[T any] struct {
	u UnsafePointer
}

func (p *Pointer[T]) Load() (out *T) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Pointer[T]).Load called on nil"))
	}
	return (*T)(p.u.Load())
}

func (p *Pointer[T]) StoreNoWB(value *T) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Pointer[T]).StoreNoWB called on nil"))
	}
	p.u.StoreNoWB(unsafe.Pointer(value))
}

func (p *Pointer[T]) Store(value *T) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Pointer[T]).Store called on nil"))
	}
	p.u.Store(unsafe.Pointer(value))
}

func (p *Pointer[T]) CompareAndSwapNoWB(old *T, new *T) (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Pointer[T]).CompareAndSwapNoWB called on nil"))
	}
	return p.u.CompareAndSwapNoWB(unsafe.Pointer(old), unsafe.Pointer(new))
}

func (p *Pointer[T]) CompareAndSwap(old *T, new *T) (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Pointer[T]).CompareAndSwap called on nil"))
	}
	return p.u.CompareAndSwap(unsafe.Pointer(old), unsafe.Pointer(new))
}

type noCopy struct {
}

func (*noCopy) Lock() {
}

func (*noCopy) Unlock() {
}

type align64 struct {
}

//mxtogo:generated stringer
func (v Int32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Int64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Uint8) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Bool) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Uint32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Uint64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Uintptr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Float64) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v UnsafePointer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v noCopy) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v align64) String() string {
	return string(moxierun.Render(v))
}
