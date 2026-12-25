package atomic

import "moxieout/moxierun"

func (u *Uint64) LoadAcquire() (out uint64) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint64).LoadAcquire called on nil"))
	}
	return LoadAcq64(&u.value)
}

func (u *Uint64) StoreRelease(value uint64) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: atomic.(*Uint64).StoreRelease called on nil"))
	}
	StoreRel64(&u.value, value)
}
