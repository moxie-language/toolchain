package mxutil

import (
	"moxieout/moxierun"
	"unsafe"
)

type StrTab struct {
	keys  [][]byte
	vals  []int32
	used  []uint8
	mask  int32
	count int32
}

func strHash(s []byte) (h uint32) {

	if int32(len(s)) > (1 << 24) {
		moxierun.Println(moxierun.Lit("strHash: corrupt string header len="), int32(len(s)))
		moxierun.Fatal(moxierun.Lit("strHash: corrupt string header"))
	}
	h = 2166136261
	for i := int32(0); i < int32(len(s)); i++ {
		h = h ^ uint32(s[i])
		h = h * 16777619
	}
	return h
}

func (t *StrTab) grow() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrTab).grow called on nil"))
	}
	if int32(len(t.keys)) == 0 {
		t.keys = make([][]byte, 8)
		t.vals = make([]int32, 8)
		t.used = make([]uint8, 8)
		t.mask = 7
		return
	}
	oldKeys := t.keys
	_ = oldKeys
	oldVals := t.vals
	_ = oldVals
	oldUsed := t.used
	_ = oldUsed
	n := int32(int32(len(oldKeys))) * 2
	_ = n
	t.keys = make([][]byte, n)
	t.vals = make([]int32, n)
	t.used = make([]uint8, n)
	t.mask = n - 1
	t.count = 0
	for i := int32(0); i < int32(int32(len(oldKeys))); i++ {
		if oldUsed[i] == 1 {
			t.Set([]byte(oldKeys[i]), oldVals[i])
		}
	}
}

func (t *StrTab) Set(k []byte, v int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrTab).Set called on nil"))
	}

	if int32(len(k)) > (1 << 24) {
		moxierun.Println(moxierun.Lit("STBAD table="), uint64(uintptr(unsafe.Pointer(t))), moxierun.Lit("len="), int32(len(k)))
	}
	if int32(len(t.keys)) == 0 || (t.count+1)*4 > int32(int32(len(t.keys)))*3 {
		t.grow()
	}
	i := int32(strHash([]byte(k)) & uint32(t.mask))
	_ = i
	dead := int32(-1)
	_ = dead
	for probe := int32(0); probe <= t.mask; probe++ {
		u := t.used[i]
		_ = u
		if u == 0 {
			if dead >= 0 {
				i = dead
			}
			t.keys[i] = k
			t.vals[i] = v
			t.used[i] = 1
			t.count = t.count + 1
			return
		}
		if u == 2 {
			if dead < 0 {
				dead = i
			}
		} else if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			t.vals[i] = v
			return
		}
		i = (i + 1) & t.mask
	}
	moxierun.Fatal(moxierun.Lit("mxutil.StrTab.Set: no free slot"))
}

func (t *StrTab) Get(k []byte) (v int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrTab).Get called on nil"))
	}
	if int32(len(t.keys)) == 0 {
		return 0, false
	}

	if int32(len(k)) > (1 << 24) {
		moxierun.Println(moxierun.Lit("STBAD get table="), uint64(uintptr(unsafe.Pointer(t))), moxierun.Lit("len="), int32(len(k)))
	}
	i := int32(strHash([]byte(k)) & uint32(t.mask))
	_ = i
	for probe := int32(0); probe <= t.mask; probe++ {
		u := t.used[i]
		_ = u
		if u == 0 {
			return 0, false
		}
		if u == 1 && moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			return t.vals[i], true
		}
		i = (i + 1) & t.mask
	}
	return 0, false
}

func (t *StrTab) Has(k []byte) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrTab).Has called on nil"))
	}
	if int32(len(k)) > (1 << 24) {
		moxierun.Println(moxierun.Lit("STBAD has table="), uint64(uintptr(unsafe.Pointer(t))), moxierun.Lit("len="), int32(len(k)))
	}
	_, ok = t.Get([]byte(k))
	return ok
}

func (t *StrTab) Del(k []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrTab).Del called on nil"))
	}
	if int32(len(t.keys)) == 0 {
		return
	}
	i := int32(strHash([]byte(k)) & uint32(t.mask))
	_ = i
	for probe := int32(0); probe <= t.mask; probe++ {
		u := t.used[i]
		_ = u
		if u == 0 {
			return
		}
		if u == 1 && moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			t.used[i] = 2
			t.count = t.count - 1
			return
		}
		i = (i + 1) & t.mask
	}
}

func (t *StrTab) Clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrTab).Clear called on nil"))
	}
	t.keys = nil
	t.vals = nil
	t.used = nil
	t.mask = 0
	t.count = 0
}

func (t *StrTab) Reserve(n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrTab).Reserve called on nil"))
	}
	want := int32(8)
	_ = want
	for want*3 < n*4 {
		want = want * 2
	}
	if int32(int32(len(t.keys))) >= want {
		return
	}
	oldKeys := t.keys
	_ = oldKeys
	oldVals := t.vals
	_ = oldVals
	oldUsed := t.used
	_ = oldUsed
	t.keys = make([][]byte, want)
	t.vals = make([]int32, want)
	t.used = make([]uint8, want)
	t.mask = want - 1
	t.count = 0
	for i := int32(0); i < int32(int32(len(oldKeys))); i++ {
		if oldUsed[i] == 1 {
			t.Set([]byte(oldKeys[i]), oldVals[i])
		}
	}
}

func (t *StrTab) Len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrTab).Len called on nil"))
	}
	return t.count
}

func (t *StrTab) Slots() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrTab).Slots called on nil"))
	}
	return int32(int32(len(t.keys)))
}

func (t *StrTab) KeyAt(i int32) (k []byte, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrTab).KeyAt called on nil"))
	}
	if i < 0 || i >= int32(int32(len(t.keys))) || t.used[i] != 1 {
		return moxierun.Lit(""), false
	}
	return []byte(t.keys[i]), true
}

//mxtogo:generated stringer
func (v StrTab) String() string {
	return string(moxierun.Render(v))
}
