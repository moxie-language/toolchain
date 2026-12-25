package mxutil

import "moxieout/moxierun"

type StrStrs struct {
	keys  [][]byte
	vals  [][][]byte
	used  []uint8
	mask  int32
	count int32
}

func (t *StrStrs) grow() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrStrs).grow called on nil"))
	}
	if int32(len(t.keys)) == 0 {
		t.keys = make([][]byte, 8)
		t.vals = make([][][]byte, 8)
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
	t.vals = make([][][]byte, n)
	t.used = make([]uint8, n)
	t.mask = n - 1
	t.count = 0
	for i := int32(0); i < int32(int32(len(oldKeys))); i++ {
		if oldUsed[i] == 1 {
			t.Set([]byte(oldKeys[i]), oldVals[i])
		}
	}
}

func (t *StrStrs) Set(k []byte, v [][]byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrStrs).Set called on nil"))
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
	moxierun.Fatal(moxierun.Lit("mxutil.StrStrs.Set: no free slot"))
}

func (t *StrStrs) Get(k []byte) (v [][]byte, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrStrs).Get called on nil"))
	}
	if int32(len(t.keys)) == 0 {
		return nil, false
	}
	i := int32(strHash([]byte(k)) & uint32(t.mask))
	_ = i
	for probe := int32(0); probe <= t.mask; probe++ {
		u := t.used[i]
		_ = u
		if u == 0 {
			return nil, false
		}
		if u == 1 && moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			return moxierun.Clone(t.vals[i]), true
		}
		i = (i + 1) & t.mask
	}
	return nil, false
}

func (t *StrStrs) Has(k []byte) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrStrs).Has called on nil"))
	}
	_, ok = t.Get([]byte(k))
	return ok
}

func (t *StrStrs) Del(k []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrStrs).Del called on nil"))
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
			t.keys[i] = moxierun.Lit("")
			t.vals[i] = nil
			t.count = t.count - 1
			return
		}
		i = (i + 1) & t.mask
	}
}

func (t *StrStrs) Len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrStrs).Len called on nil"))
	}
	return t.count
}

func (t *StrStrs) Slots() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrStrs).Slots called on nil"))
	}
	return int32(int32(len(t.keys)))
}

func (t *StrStrs) KeyAt(i int32) (k []byte, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrStrs).KeyAt called on nil"))
	}
	if i < 0 || i >= int32(int32(len(t.keys))) || t.used[i] != 1 {
		return moxierun.Lit(""), false
	}
	return []byte(t.keys[i]), true
}

func (t *StrStrs) ValAt(i int32) (v [][]byte, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrStrs).ValAt called on nil"))
	}
	if i < 0 || i >= int32(int32(len(t.vals))) || t.used[i] != 1 {
		return nil, false
	}
	return moxierun.Clone(t.vals[i]), true
}

func (t *StrStrs) Clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*StrStrs).Clear called on nil"))
	}
	for i := int32(0); i < int32(int32(len(t.used))); i++ {
		t.used[i] = 0
		t.keys[i] = moxierun.Lit("")
		t.vals[i] = nil
	}
	t.count = 0
}
//mxtogo:generated stringer
func (v StrStrs) String() string {
	return string(moxierun.Render(v))
}
