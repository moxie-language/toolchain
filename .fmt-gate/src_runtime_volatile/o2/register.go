package volatile

import "moxieout/moxierun"

type Register8 struct {
	Reg uint8
}

//go:inline
func (r *Register8) Get() (out uint8) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register8).Get called on nil"))
	}
	return LoadUint8(&r.Reg)
}

//go:inline
func (r *Register8) Set(value uint8) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register8).Set called on nil"))
	}
	StoreUint8(&r.Reg, value)
}

//go:inline
func (r *Register8) SetBits(value uint8) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register8).SetBits called on nil"))
	}
	StoreUint8(&r.Reg, LoadUint8(&r.Reg)|value)
}

//go:inline
func (r *Register8) ClearBits(value uint8) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register8).ClearBits called on nil"))
	}
	StoreUint8(&r.Reg, LoadUint8(&r.Reg)&^value)
}

//go:inline
func (r *Register8) HasBits(value uint8) (out bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register8).HasBits called on nil"))
	}
	return (r.Get() & value) > 0
}

//go:inline
func (r *Register8) ReplaceBits(value uint8, mask uint8, pos uint8) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register8).ReplaceBits called on nil"))
	}
	StoreUint8(&r.Reg, LoadUint8(&r.Reg)&^(mask<<pos)|value<<pos)
}

type Register16 struct {
	Reg uint16
}

//go:inline
func (r *Register16) Get() (out uint16) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register16).Get called on nil"))
	}
	return LoadUint16(&r.Reg)
}

//go:inline
func (r *Register16) Set(value uint16) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register16).Set called on nil"))
	}
	StoreUint16(&r.Reg, value)
}

//go:inline
func (r *Register16) SetBits(value uint16) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register16).SetBits called on nil"))
	}
	StoreUint16(&r.Reg, LoadUint16(&r.Reg)|value)
}

//go:inline
func (r *Register16) ClearBits(value uint16) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register16).ClearBits called on nil"))
	}
	StoreUint16(&r.Reg, LoadUint16(&r.Reg)&^value)
}

//go:inline
func (r *Register16) HasBits(value uint16) (out bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register16).HasBits called on nil"))
	}
	return (r.Get() & value) > 0
}

//go:inline
func (r *Register16) ReplaceBits(value uint16, mask uint16, pos uint8) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register16).ReplaceBits called on nil"))
	}
	StoreUint16(&r.Reg, LoadUint16(&r.Reg)&^(mask<<pos)|value<<pos)
}

type Register32 struct {
	Reg uint32
}

//go:inline
func (r *Register32) Get() (out uint32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register32).Get called on nil"))
	}
	return LoadUint32(&r.Reg)
}

//go:inline
func (r *Register32) Set(value uint32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register32).Set called on nil"))
	}
	StoreUint32(&r.Reg, value)
}

//go:inline
func (r *Register32) SetBits(value uint32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register32).SetBits called on nil"))
	}
	StoreUint32(&r.Reg, LoadUint32(&r.Reg)|value)
}

//go:inline
func (r *Register32) ClearBits(value uint32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register32).ClearBits called on nil"))
	}
	StoreUint32(&r.Reg, LoadUint32(&r.Reg)&^value)
}

//go:inline
func (r *Register32) HasBits(value uint32) (out bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register32).HasBits called on nil"))
	}
	return (r.Get() & value) > 0
}

//go:inline
func (r *Register32) ReplaceBits(value uint32, mask uint32, pos uint8) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register32).ReplaceBits called on nil"))
	}
	StoreUint32(&r.Reg, LoadUint32(&r.Reg)&^(mask<<pos)|value<<pos)
}

type Register64 struct {
	Reg uint64
}

//go:inline
func (r *Register64) Get() (out uint64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register64).Get called on nil"))
	}
	return LoadUint64(&r.Reg)
}

//go:inline
func (r *Register64) Set(value uint64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register64).Set called on nil"))
	}
	StoreUint64(&r.Reg, value)
}

//go:inline
func (r *Register64) SetBits(value uint64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register64).SetBits called on nil"))
	}
	StoreUint64(&r.Reg, LoadUint64(&r.Reg)|value)
}

//go:inline
func (r *Register64) ClearBits(value uint64) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register64).ClearBits called on nil"))
	}
	StoreUint64(&r.Reg, LoadUint64(&r.Reg)&^value)
}

//go:inline
func (r *Register64) HasBits(value uint64) (out bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register64).HasBits called on nil"))
	}
	return (r.Get() & value) > 0
}

//go:inline
func (r *Register64) ReplaceBits(value uint64, mask uint64, pos uint8) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: volatile.(*Register64).ReplaceBits called on nil"))
	}
	StoreUint64(&r.Reg, LoadUint64(&r.Reg)&^(mask<<pos)|value<<pos)
}

func (v Register8) String() string {
	return string(moxierun.Render(v))
}

func (v Register16) String() string {
	return string(moxierun.Render(v))
}

func (v Register32) String() string {
	return string(moxierun.Render(v))
}

func (v Register64) String() string {
	return string(moxierun.Render(v))
}
