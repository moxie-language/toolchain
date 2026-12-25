package main

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"

	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/types"
)

func lHasPrefix(s []byte, prefix []byte) (ok bool) {
	if int32(len(s)) < int32(len(prefix)) {
		return false
	}
	for i := int32(0); i < int32(int32(len(prefix))); i++ {
		if s[i] != prefix[i] {
			return false
		}
	}
	return true
}

func hasString(xs [][]byte, s []byte) (ok bool) {
	for i := int32(0); i < int32(len(xs)); i++ {
		if moxierun.BytesEqual([]byte(xs[i]), []byte(s)) {
			return true
		}
	}
	return false
}

func safeSSAName(v SSAValue) (s []byte) {
	if ssaIsNil(v) {
		mxutil.WriteStr(2, moxierun.Lit("BUG: unknown SSAValue type in safeSSAName\n"))
		return moxierun.Lit("UNKNOWN")
	}
	k := ssaKind(v)
	_ = k

	if k >= ValKindNone || k <= instrSelect {
		return []byte((v).SSAName())
	}
	mxutil.WriteStr(2, moxierun.Lit("BUG: unknown SSAValue type in safeSSAName\n"))
	return moxierun.Lit("UNKNOWN")
}

type ibuf []byte

func (s *ibuf) add(v byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ibuf).add called on nil"))
	}
	if int32(len((*s))) == int32(cap((*s))) {
		var n int32 = int32(len((*s))) * 2
		_ = n
		if n < 4 {
			n = 4
		}

		ns := make([]byte, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*s))))
		for i := int32(0); i < int32(len((*s))); i++ {
			ns[i] = (*s)[i]
		}
		(*s) = ns
	}
	(*s) = moxierun.Resize((*s), int32(len((*s)))+1)
	(*s)[int32(len((*s)))-1] = v
}

type ilist []int32

func (s *ilist) add(v int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ilist).add called on nil"))
	}
	if int32(len((*s))) == int32(cap((*s))) {
		var n int32 = int32(len((*s))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([]int32, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*s))))
		for i := int32(0); i < int32(len((*s))); i++ {
			ns[i] = (*s)[i]
		}
		(*s) = ns
	}
	(*s) = moxierun.Resize((*s), int32(len((*s)))+1)
	(*s)[int32(len((*s)))-1] = v
}

type strSet struct {
	keys [][]byte
	used []uint8
	mask int32
	n    int32
}

func newStrSet(a *runtime.Arena, n int32) (s strSet) {
	s.keys = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(a, uintptr(n)*unsafe.Sizeof(moxierun.Lit("")))), n)
	s.used = unsafe.Slice((*uint8)(runtime.ArenaAlloc(a, uintptr(n))), n)
	s.mask = n - 1
	return s
}

func (s *strSet) add(k []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strSet).add called on nil"))
	}
	if moxierun.BytesEqual(s.used, nil) {
		moxierun.Fatal(moxierun.Lit("strSet: add on an uninitialised set"))
	}
	i := int32(factHash([]byte(k))) & s.mask
	_ = i
	for {
		if s.used[i] == 0 {
			s.keys[i] = k
			s.used[i] = 1
			s.n++
			return
		}
		if moxierun.BytesEqual([]byte(s.keys[i]), []byte(k)) {
			return
		}
		i = (i + 1) & s.mask
	}
}

func (s *strSet) has(k []byte) (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strSet).has called on nil"))
	}
	if moxierun.BytesEqual(s.used, nil) {
		return false
	}
	i := int32(factHash([]byte(k))) & s.mask
	_ = i
	for {
		if s.used[i] == 0 {
			return false
		}
		if moxierun.BytesEqual([]byte(s.keys[i]), []byte(k)) {
			return true
		}
		i = (i + 1) & s.mask
	}
	panic("moxie: unreachable")
}

type strSetGrow struct {
	keys [][]byte
	used []uint8
	mask int32
	n    int32
	a    *runtime.Arena
}

func newStrSetGrow(a *runtime.Arena) (s strSetGrow) {
	s.a = a
	s.mask = 63
	s.keys = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(a, uintptr(64)*unsafe.Sizeof(moxierun.Lit("")))), 64)
	s.used = unsafe.Slice((*uint8)(runtime.ArenaAlloc(a, 64)), 64)
	return s
}

func (s *strSetGrow) grow() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strSetGrow).grow called on nil"))
	}
	oldKeys, oldUsed := s.keys, s.used
	_ = oldKeys
	_ = oldUsed
	oldLen := int32(int32(len(oldKeys)))
	_ = oldLen
	n := oldLen * 2
	_ = n
	s.keys = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(s.a, uintptr(n)*unsafe.Sizeof(moxierun.Lit("")))), n)
	s.used = unsafe.Slice((*uint8)(runtime.ArenaAlloc(s.a, uintptr(n))), n)
	s.mask = n - 1
	s.n = 0
	for i := int32(0); i < oldLen; i++ {
		if oldUsed[i] != 0 {
			s.add([]byte(oldKeys[i]))
		}
	}
}

func (s *strSetGrow) add(k []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strSetGrow).add called on nil"))
	}
	if moxierun.BytesEqual(s.used, nil) {
		moxierun.Fatal(moxierun.Lit("strSetGrow: add on an uninitialised set"))
	}
	if (s.n+1)*4 >= int32(int32(len(s.used)))*3 {
		s.grow()
	}
	i := int32(factHash([]byte(k))) & s.mask
	_ = i
	for {
		if s.used[i] == 0 {
			s.keys[i] = k
			s.used[i] = 1
			s.n++
			return
		}
		if moxierun.BytesEqual([]byte(s.keys[i]), []byte(k)) {
			return
		}
		i = (i + 1) & s.mask
	}
}

func (s *strSetGrow) slots() (n int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strSetGrow).slots called on nil"))
	}
	return int32(int32(len(s.keys)))
}

func (s *strSetGrow) liveAt(i int32) (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strSetGrow).liveAt called on nil"))
	}
	return s.used[i] != 0
}

func (s *strSetGrow) keyAt(i int32) (k []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strSetGrow).keyAt called on nil"))
	}
	return []byte(s.keys[i])
}

func (s *strSetGrow) has(k []byte) (ok bool) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strSetGrow).has called on nil"))
	}
	if moxierun.BytesEqual(s.used, nil) {
		return false
	}
	i := int32(factHash([]byte(k))) & s.mask
	_ = i
	for {
		if s.used[i] == 0 {
			return false
		}
		if moxierun.BytesEqual([]byte(s.keys[i]), []byte(k)) {
			return true
		}
		i = (i + 1) & s.mask
	}
	panic("moxie: unreachable")
}

type strStrGrow struct {
	keys   [][]byte
	vals   [][]byte
	used   []uint8
	mask   int32
	n      int32
	a      *runtime.Arena
	noGrow bool
}

func newStrStrGrow(a *runtime.Arena) (t strStrGrow) {
	t.a = a
	t.mask = 63
	t.keys = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(a, uintptr(64)*unsafe.Sizeof(moxierun.Lit("")))), 64)
	t.vals = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(a, uintptr(64)*unsafe.Sizeof(moxierun.Lit("")))), 64)
	t.used = unsafe.Slice((*uint8)(runtime.ArenaAlloc(a, 64)), 64)
	return t
}

func (t *strStrGrow) grow() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strStrGrow).grow called on nil"))
	}
	oldKeys, oldVals, oldUsed := t.keys, t.vals, t.used
	_ = oldKeys
	_ = oldVals
	_ = oldUsed
	oldLen := int32(int32(len(oldKeys)))
	_ = oldLen
	n := oldLen * 2
	_ = n
	t.keys = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(t.a, uintptr(n)*unsafe.Sizeof(moxierun.Lit("")))), n)
	t.vals = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(t.a, uintptr(n)*unsafe.Sizeof(moxierun.Lit("")))), n)
	t.used = unsafe.Slice((*uint8)(runtime.ArenaAlloc(t.a, uintptr(n))), n)
	if n >= 4096 {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    TSG grow to "), []byte(mxutil.SimpleItoa(n)), moxierun.Lit(" keys\n")}))
	}
	t.mask = n - 1
	t.n = 0
	t.noGrow = true
	for i := int32(0); i < oldLen; i++ {
		if oldUsed[i] != 0 {
			t.set([]byte(oldKeys[i]), []byte(oldVals[i]))
		}
	}
	t.noGrow = false
}

func (t *strStrGrow) own(k []byte) (r []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strStrGrow).own called on nil"))
	}
	if int32(len(k)) == 0 {
		return moxierun.Lit("")
	}
	p := runtime.ArenaAlloc(t.a, uintptr(int32(len(k))))
	_ = p
	dst := unsafe.Slice((*byte)(p), int32(len(k)))
	_ = dst
	for i := int32(0); i < int32(int32(len(k))); i++ {
		dst[i] = k[i]
	}
	return []byte(dst)
}

func (t *strStrGrow) set(k []byte, v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strStrGrow).set called on nil"))
	}
	if moxierun.BytesEqual(t.used, nil) {
		moxierun.Fatal(moxierun.ConcatN([][]byte{moxierun.Lit("strStrGrow: set on an uninitialised table, key="), []byte(k), moxierun.Lit(" v="), []byte(v)}))
	}
	if !t.noGrow && (t.n+1)*4 >= int32(int32(len(t.used)))*3 {
		t.grow()
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			t.keys[i] = t.own([]byte(k))
			t.vals[i] = v
			t.used[i] = 1
			t.n++
			return
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			t.vals[i] = v
			return
		}
		i = (i + 1) & t.mask
	}
}

type strStrFix struct {
	keys [][]byte
	vals [][]byte
	used []uint8
	mask int32
	n    int32
	a    *runtime.Arena
}

func newStrStrFix(a *runtime.Arena, n int32) (t strStrFix) {
	t.a = a
	t.mask = n - 1
	t.keys = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(a, uintptr(n)*unsafe.Sizeof(moxierun.Lit("")))), n)
	t.vals = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(a, uintptr(n)*unsafe.Sizeof(moxierun.Lit("")))), n)
	t.used = unsafe.Slice((*uint8)(runtime.ArenaAlloc(a, uintptr(n))), n)
	return t
}

func (t *strStrFix) own(k []byte) (r []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strStrFix).own called on nil"))
	}
	if int32(len(k)) == 0 {
		return moxierun.Lit("")
	}
	p := runtime.ArenaAlloc(t.a, uintptr(int32(len(k))))
	_ = p
	dst := unsafe.Slice((*byte)(p), int32(len(k)))
	_ = dst
	for i := int32(0); i < int32(int32(len(k))); i++ {
		dst[i] = k[i]
	}
	return []byte(dst)
}

func (t *strStrFix) set(k []byte, v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strStrFix).set called on nil"))
	}
	if moxierun.BytesEqual(t.used, nil) {
		moxierun.Fatal(moxierun.Lit("strStrFix: set on an uninitialised table"))
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for probes := int32(0); probes <= t.mask; probes++ {
		if t.used[i] == 0 {
			t.keys[i] = t.own([]byte(k))
			t.vals[i] = v
			t.used[i] = 1
			t.n++
			return
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			t.vals[i] = v
			return
		}
		i = (i + 1) & t.mask
	}
	moxierun.Fatal(moxierun.Lit("strStrFix: table full - raise its capacity"))
}

func (t *strStrFix) get2(k []byte) (v []byte, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strStrFix).get2 called on nil"))
	}
	if moxierun.BytesEqual(t.used, nil) {
		return moxierun.Lit(""), false
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for probes := int32(0); probes <= t.mask; probes++ {
		if t.used[i] == 0 {
			return moxierun.Lit(""), false
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			return []byte(t.vals[i]), true
		}
		i = (i + 1) & t.mask
	}
	return moxierun.Lit(""), false
}

func (t *strStrFix) get(k []byte) (v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strStrFix).get called on nil"))
	}
	v, _ = t.get2([]byte(k))
	return []byte(v)
}

func (t *strStrFix) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strStrFix).len called on nil"))
	}
	if moxierun.BytesEqual(t.used, nil) {
		return 0
	}
	return t.n
}

func (t *strStrGrow) has(k []byte) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strStrGrow).has called on nil"))
	}
	if moxierun.BytesEqual(t.used, nil) {
		return false
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			return false
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			return true
		}
		i = (i + 1) & t.mask
	}
	panic("moxie: unreachable")
}

func (t *strStrGrow) get(k []byte) (v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strStrGrow).get called on nil"))
	}
	v, _ = t.get2([]byte(k))
	return []byte(v)
}

func (t *strStrGrow) get2(k []byte) (v []byte, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strStrGrow).get2 called on nil"))
	}
	if moxierun.BytesEqual(t.used, nil) {
		return moxierun.Lit(""), false
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			return moxierun.Lit(""), false
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			return []byte(t.vals[i]), true
		}
		i = (i + 1) & t.mask
	}
	panic("moxie: unreachable")
}

func (t *strStrGrow) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strStrGrow).len called on nil"))
	}
	if moxierun.BytesEqual(t.used, nil) {
		return 0
	}
	return t.n
}

func (s *strSetGrow) len() (n int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strSetGrow).len called on nil"))
	}
	if moxierun.BytesEqual(s.used, nil) {
		return 0
	}
	return s.n
}

func (s *strSet) len() (n int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strSet).len called on nil"))
	}
	if moxierun.BytesEqual(s.used, nil) {
		return 0
	}
	return s.n
}

type setByStr struct {
	idx  mxutil.StrTab
	sets []strSetGrow
	a    *runtime.Arena
}

func newSetByStr(a *runtime.Arena) (t setByStr) {
	t.a = a
	return t
}

func (t *setByStr) row(k []byte) (si int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*setByStr).row called on nil"))
	}
	if slot, ok := t.idx.Get([]byte(k)); ok {
		return slot
	}
	si = int32(int32(len(t.sets)))
	t.idx.Set([]byte(k), si)
	growStrSets(&t.sets, newStrSetGrow(t.a))
	return si
}

func (t *setByStr) hasRow(k []byte) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*setByStr).hasRow called on nil"))
	}
	_, ok = t.idx.Get([]byte(k))
	return ok
}

func (t *setByStr) add(k []byte, v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*setByStr).add called on nil"))
	}
	si := t.row([]byte(k))
	_ = si
	t.sets[si].add([]byte(v))
}

func (t *setByStr) has(k []byte, v []byte) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*setByStr).has called on nil"))
	}
	si, found := t.idx.Get([]byte(k))
	_ = si
	_ = found
	if !found {
		return false
	}
	return t.sets[si].has([]byte(v))
}

func (t *setByStr) reset(k []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*setByStr).reset called on nil"))
	}
	si := t.row([]byte(k))
	_ = si
	t.sets[si] = newStrSetGrow(t.a)
}

func (t *setByStr) setAt(k []byte) (s *strSetGrow) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*setByStr).setAt called on nil"))
	}
	si, found := t.idx.Get([]byte(k))
	_ = si
	_ = found
	if !found {
		return nil
	}
	return &t.sets[si]
}

func (t *setByStr) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*setByStr).len called on nil"))
	}
	return t.idx.Len()
}

type typeStrTab struct {
	keys [][]byte
	vals []types.Type
	used []uint8
	mask int32
	n    int32
}

func newTypeStrTab(a *runtime.Arena, n int32) (t typeStrTab) {
	t.keys = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(a, uintptr(n)*unsafe.Sizeof(moxierun.Lit("")))), n)
	var zero types.Type
	_ = zero
	t.vals = unsafe.Slice((*types.Type)(runtime.ArenaAlloc(a, uintptr(n)*unsafe.Sizeof(zero))), n)
	t.used = unsafe.Slice((*uint8)(runtime.ArenaAlloc(a, uintptr(n))), n)
	t.mask = n - 1
	return t
}

func tabFromTable(src *typeByStr) (t typeStrTab) {
	need := src.len() * 2
	_ = need
	c := int32(8)
	_ = c
	for c < need {
		c = c * 2
	}
	t = newTypeStrTab(runtime.CurrentArena(), c)
	for si := int32(0); si < src.idx.Slots(); si++ {
		if k, row, okK := src.rowAt(si); okK {
			t.set([]byte(k), src.vals[row])
		}
	}
	return t
}

func (t *typeStrTab) set(k []byte, v types.Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typeStrTab).set called on nil"))
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			t.keys[i] = k
			t.vals[i] = v
			t.used[i] = 1
			t.n++
			return
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			t.vals[i] = v
			return
		}
		i = (i + 1) & t.mask
	}
}

func (t *typeStrTab) get(k []byte) (v types.Type, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typeStrTab).get called on nil"))
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			return nil, false
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			return t.vals[i], true
		}
		i = (i + 1) & t.mask
	}
	panic("moxie: unreachable")
}

func (t *typeStrTab) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typeStrTab).len called on nil"))
	}
	return t.n
}

type strlist [][]byte

type byteList [][]byte

func (l *byteList) add(v []byte) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*byteList).add called on nil"))
	}
	if int32(len((*l))) == int32(cap((*l))) {
		var n int32 = int32(len((*l))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([][]byte, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*l))))
		copy(ns, (*l))
		(*l) = ns
	}
	(*l) = moxierun.Resize((*l), int32(len((*l)))+1)
	(*l)[int32(len((*l)))-1] = v
}

type bytesBuf []byte

func (l *bytesBuf) add(v byte) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*bytesBuf).add called on nil"))
	}
	if int32(len((*l))) == int32(cap((*l))) {
		var n int32 = int32(len((*l))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([]byte, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*l))))
		copy(ns, (*l))
		(*l) = ns
	}
	(*l) = moxierun.Resize((*l), int32(len((*l)))+1)
	(*l)[int32(len((*l)))-1] = v
}

type typeList []types.Type

func (l *typeList) add(v types.Type) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typeList).add called on nil"))
	}
	if int32(len((*l))) == int32(cap((*l))) {
		var n int32 = int32(len((*l))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([]types.Type, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*l))))
		copy(ns, (*l))
		(*l) = ns
	}
	(*l) = moxierun.Resize((*l), int32(len((*l)))+1)
	(*l)[int32(len((*l)))-1] = v
}

type pkgList []*pkgInfo

func (l *pkgList) add(v *pkgInfo) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*pkgList).add called on nil"))
	}
	if int32(len((*l))) == int32(cap((*l))) {
		var n int32 = int32(len((*l))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([]*pkgInfo, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*l))))
		copy(ns, (*l))
		(*l) = ns
	}
	(*l) = moxierun.Resize((*l), int32(len((*l)))+1)
	(*l)[int32(len((*l)))-1] = v
}

type ifaceMethodList []*types.IfaceMethod

func (l *ifaceMethodList) add(v *types.IfaceMethod) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ifaceMethodList).add called on nil"))
	}
	if int32(len((*l))) == int32(cap((*l))) {
		var n int32 = int32(len((*l))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([]*types.IfaceMethod, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*l))))
		copy(ns, (*l))
		(*l) = ns
	}
	(*l) = moxierun.Resize((*l), int32(len((*l)))+1)
	(*l)[int32(len((*l)))-1] = v
}

type int32List []int32

func (l *int32List) add(v int32) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*int32List).add called on nil"))
	}
	if int32(len((*l))) == int32(cap((*l))) {
		var n int32 = int32(len((*l))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([]int32, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*l))))
		copy(ns, (*l))
		(*l) = ns
	}
	(*l) = moxierun.Resize((*l), int32(len((*l)))+1)
	(*l)[int32(len((*l)))-1] = v
}

type strPairList []strPair

func (l *strPairList) add(v strPair) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strPairList).add called on nil"))
	}
	if int32(len((*l))) == int32(cap((*l))) {
		var n int32 = int32(len((*l))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([]strPair, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*l))))
		copy(ns, (*l))
		(*l) = ns
	}
	(*l) = moxierun.Resize((*l), int32(len((*l)))+1)
	(*l)[int32(len((*l)))-1] = v
}

type instrList []SSAInstruction

func (l *instrList) add(v SSAInstruction) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*instrList).add called on nil"))
	}
	if int32(len((*l))) == int32(cap((*l))) {
		var n int32 = int32(len((*l))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([]SSAInstruction, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*l))))
		copy(ns, (*l))
		(*l) = ns
	}
	(*l) = moxierun.Resize((*l), int32(len((*l)))+1)
	(*l)[int32(len((*l)))-1] = v
}

type recvWalkList []recvWalkItem

func (l *recvWalkList) add(v recvWalkItem) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*recvWalkList).add called on nil"))
	}
	if int32(len((*l))) == int32(cap((*l))) {
		var n int32 = int32(len((*l))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([]recvWalkItem, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*l))))
		copy(ns, (*l))
		(*l) = ns
	}
	(*l) = moxierun.Resize((*l), int32(len((*l)))+1)
	(*l)[int32(len((*l)))-1] = v
}

type allocList [][]*SSAAlloc

func (l *allocList) add(v []*SSAAlloc) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*allocList).add called on nil"))
	}
	if int32(len((*l))) == int32(cap((*l))) {
		var n int32 = int32(len((*l))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([][]*SSAAlloc, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*l))))
		copy(ns, (*l))
		(*l) = ns
	}
	(*l) = moxierun.Resize((*l), int32(len((*l)))+1)
	(*l)[int32(len((*l)))-1] = v
}

type varList []*types.TCVar

func (l *varList) add(v *types.TCVar) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*varList).add called on nil"))
	}
	if int32(len((*l))) == int32(cap((*l))) {
		var n int32 = int32(len((*l))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([]*types.TCVar, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*l))))
		copy(ns, (*l))
		(*l) = ns
	}
	(*l) = moxierun.Resize((*l), int32(len((*l)))+1)
	(*l)[int32(len((*l)))-1] = v
}

type ssaList []SSAValue

func (l *ssaList) add(v SSAValue) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaList).add called on nil"))
	}
	if int32(len((*l))) == int32(cap((*l))) {
		var n int32 = int32(len((*l))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([]SSAValue, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*l))))
		copy(ns, (*l))
		(*l) = ns
	}
	(*l) = moxierun.Resize((*l), int32(len((*l)))+1)
	(*l)[int32(len((*l)))-1] = v
}

func (s *strlist) add(v []byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strlist).add called on nil"))
	}
	if int32(len((*s))) == int32(cap((*s))) {
		var n int32 = int32(len((*s))) * 2
		_ = n
		if n < 4 {
			n = 4
		}
		ns := make([][]byte, 0, n)
		_ = ns
		ns = moxierun.Resize(ns, int32(len((*s))))
		for i := int32(0); i < int32(len((*s))); i++ {
			ns[i] = (*s)[i]
		}
		(*s) = ns
	}
	(*s) = moxierun.Resize((*s), int32(len((*s)))+1)
	(*s)[int32(len((*s)))-1] = v
}

func irEscapeString(s []byte) (sv []byte) {
	var buf ibuf
	_ = buf
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if c >= 32 && c < 127 && c != '\\' && c != '"' {
			buf.add(c)
		} else {
			buf.add('\\')
			buf.add(moxierun.Lit("0123456789ABCDEF")[c>>4])
			buf.add(moxierun.Lit("0123456789ABCDEF")[c&0xf])
		}
	}
	return buf
}

func irNeedsQuote(s []byte) (ok bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '_' || c == '$' {
			continue
		}
		return true
	}
	return false
}

func irGlobalSymbol(pkg []byte, name []byte) (s []byte) {
	sym := moxierun.ConcatN([][]byte{[]byte(pkg), moxierun.Lit("."), []byte(name)})
	_ = sym
	if irNeedsQuote(sym) {
		return []byte(irQuoteName(sym))
	}
	return []byte(moxierun.Concat(moxierun.Lit("@"), []byte(sym)))
}

func irSymbolSuffix(sym []byte, suffix []byte) (s []byte) {
	name := []byte(sym)
	_ = name
	if int32(len(name)) > 0 && name[0] == '@' {
		name = []byte(name[1:])
	}
	if int32(len(name)) >= 2 && name[0] == '"' && name[int32(len(name))-1] == '"' {
		name = []byte(name[1 : int32(len(name))-1])
	}
	name = moxierun.Concat([]byte(name), []byte(suffix))
	if irNeedsQuote([]byte(name)) {
		return []byte(irQuoteName([]byte(name)))
	}
	return []byte(moxierun.Concat(moxierun.Lit("@"), []byte(name)))
}

func irQuoteName(name []byte) (s []byte) {
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("@\""), []byte(irEscapeString([]byte(name))), moxierun.Lit("\"")}))
}

func needsSret(retType []byte) (ok bool) {
	return false
}

func parseStructFields(s []byte) (ss [][]byte) {
	if int32(len(s)) < 2 || s[0] != '{' || s[int32(len(s))-1] != '}' {
		return nil
	}
	inner := []byte(s[1 : int32(len(s))-1])
	_ = inner
	var fields strlist
	_ = fields
	var depth int32 = 0
	_ = depth
	start := int32(0)
	_ = start
	inTag := false
	_ = inTag
	for i := int32(0); i < int32(int32(len(inner))); i++ {
		ch := inner[i]
		_ = ch
		if ch == '`' {

			inTag = !inTag
			continue
		}
		if inTag {
			continue
		}
		if ch == '{' {
			depth++
		} else if ch == '}' {
			depth--
		} else if ch == ',' && depth == 0 {
			fv := []byte(llvmTrimSpace([]byte(inner[start:i])))
			_ = fv
			fields.add([]byte(fv))
			start = i + 1
		}
	}
	f := []byte(llvmTrimSpace([]byte(inner[start:])))
	_ = f
	if int32(len(f)) != 0 {
		fields.add([]byte(f))
	}
	return [][]byte(fields)
}

func llvmTrimSpace(s []byte) (sv []byte) {
	i := int32(0)
	_ = i
	for i < int32(int32(len(s))) && s[i] == ' ' {
		i++
	}
	j := int32(int32(len(s)))
	_ = j
	for j > i && s[j-1] == ' ' {
		j--
	}
	return []byte(s[i:j])
}

func looksLikeFloat(s []byte) (ok bool) {
	if int32(len(s)) == 0 {
		return false
	}
	if s[0] != '-' && s[0] != '+' && (s[0] < '0' || s[0] > '9') {
		return false
	}
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] == '.' || s[i] == 'e' || s[i] == 'E' {
			return true
		}
	}
	return false
}

func floatLitToInt(s []byte) (v int64, ok bool) {
	if int32(len(s)) == 0 {
		return 0, false
	}
	var i int32 = 0
	_ = i
	neg := false
	_ = neg
	if s[0] == '-' {
		neg = true
		i = 1
	} else if s[0] == '+' {
		i = 1
	}
	var intPart int64
	_ = intPart
	for ; i < int32(len(s)); i++ {
		ch := s[i]
		_ = ch
		if ch == '_' {
			continue
		}
		if ch < '0' || ch > '9' {
			break
		}
		intPart = intPart*10 + int64(ch-'0')
	}
	var fracDigits int32
	_ = fracDigits
	if i < int32(len(s)) && s[i] == '.' {
		i++
		for ; i < int32(len(s)); i++ {
			ch := s[i]
			_ = ch
			if ch == '_' {
				continue
			}
			if ch < '0' || ch > '9' {
				break
			}
			if ch != '0' {
				return 0, false
			}
			fracDigits++
		}
	}
	_ = fracDigits
	var exp int32 = 0
	_ = exp
	if i < int32(len(s)) && (s[i] == 'e' || s[i] == 'E') {
		i++
		expNeg := false
		_ = expNeg
		if i < int32(len(s)) && s[i] == '-' {
			expNeg = true
			i++
		} else if i < int32(len(s)) && s[i] == '+' {
			i++
		}
		for ; i < int32(len(s)); i++ {
			ch := s[i]
			_ = ch
			if ch < '0' || ch > '9' {
				break
			}
			exp = exp*10 + int32(ch-'0')
		}
		if expNeg {
			return 0, false
		}
	}
	result := intPart
	_ = result
	for j := int32(0); j < exp; j++ {
		result = result * 10
		if result < 0 {
			return 0, false
		}
	}
	if neg {
		result = -result
	}
	if result == 0 {
		return 0, false
	}
	return result, true
}

func isConstOperand(s []byte) (ok bool) {
	if int32(len(s)) == 0 {
		return false
	}
	return s[0] != '%' && s[0] != '@'
}

func ensureFloatLit(s []byte) (sv []byte) {
	if int32(len(s)) == 0 || s[0] == '%' || s[0] == '@' {
		return []byte(s)
	}
	var hs int32 = 0
	_ = hs
	if s[0] == '-' || s[0] == '+' {
		hs = 1
	}
	if hs+1 < int32(len(s)) && s[hs] == '0' && (s[hs+1] == 'x' || s[hs+1] == 'X') {
		return []byte(s)
	}
	hasDecimal := false
	_ = hasDecimal
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] == '.' || s[i] == 'e' || s[i] == 'E' {
			hasDecimal = true
			break
		}
	}
	if !hasDecimal {
		return []byte(moxierun.Concat([]byte(s), moxierun.Lit(".0")))
	}
	return []byte(s)
}

func isBareLiteral(s []byte) (ok bool) {
	if int32(len(s)) == 0 {
		return false
	}
	return s[0] >= '0' && s[0] <= '9'
}

func parseArrayType(lt []byte) (count int32, elem []byte) {
	if int32(len(lt)) < 5 || lt[0] != '[' {
		return 0, moxierun.Lit("")
	}
	var i int32 = 1
	_ = i
	for i < int32(len(lt)) && lt[i] >= '0' && lt[i] <= '9' {
		i++
	}
	var n int32 = 0
	_ = n
	for j := int32(1); j < i; j++ {
		n = n*10 + int32(lt[j]-'0')
	}
	if i+3 >= int32(len(lt)) || lt[i] != ' ' || lt[i+1] != 'x' || lt[i+2] != ' ' {
		return 0, moxierun.Lit("")
	}
	et := []byte(lt[i+3 : int32(len(lt))-1])
	_ = et
	return n, []byte(et)
}

func isNumericLiteral(s []byte) (ok bool) {
	if int32(len(s)) == 0 {
		return false
	}
	c := s[0]
	_ = c
	if c == '-' && int32(len(s)) > 1 {
		c = s[1]
	}
	return c >= '0' && c <= '9'
}

func isComparisonOp(op SSAOp) (ok bool) {
	return op == OpEql || op == OpNeq || op == OpLss || op == OpLeq || op == OpGtr || op == OpGeq
}

func extractTupleField(tupType []byte, index int32) (s []byte) {
	if int32(len(tupType)) < 3 || tupType[0] != '{' {
		return moxierun.Lit("")
	}
	inner := []byte(tupType[1 : int32(len(tupType))-1])
	_ = inner
	var depth int32 = 0
	_ = depth
	var field int32 = 0
	_ = field
	var start int32 = 0
	_ = start
	for i := int32(0); i < int32(len(inner)); i++ {
		c := inner[i]
		_ = c
		if c == '{' {
			depth++
		} else if c == '}' {
			depth--
		} else if c == ',' && depth == 0 {
			if field == index {
				sv := []byte(inner[start:i])
				_ = sv
				for int32(len(sv)) > 0 && sv[0] == ' ' {
					sv = []byte(sv[1:])
				}
				for int32(len(sv)) > 0 && sv[int32(len(sv))-1] == ' ' {
					sv = []byte(sv[:int32(len(sv))-1])
				}
				return []byte(sv)
			}
			field++
			start = i + 1
		}
	}
	if field == index {
		sv := []byte(inner[start:])
		_ = sv
		for int32(len(sv)) > 0 && sv[0] == ' ' {
			sv = []byte(sv[1:])
		}
		for int32(len(sv)) > 0 && sv[int32(len(sv))-1] == ' ' {
			sv = []byte(sv[:int32(len(sv))-1])
		}
		return []byte(sv)
	}
	return moxierun.Lit("")
}

func fnv1a64(s []byte) (h uint64) {
	h = 14695981039346656037
	for i := int32(0); i < int32(len(s)); i++ {
		h = h ^ uint64(s[i])
		h = h * 1099511628211
	}
	return h
}

func underlyingBasic(t types.Type) (b *types.Basic) {
	if t == nil {
		return nil
	}
	u := types.SafeUnderlying(t)
	_ = u
	if u == nil {
		return nil
	}
	b = types.AsBasic(u)
	ok := b != nil
	_ = ok
	if !ok {
		return nil
	}
	return b
}

func newTCPackageWithUniverse(path []byte, name []byte) (t *types.TCPackage) {
	return &types.TCPackage{Path: []byte(path),
		Name:  []byte(name),
		Scope: types.NewScope(types.Universe),
	}
}

func irParseIntWidth(t []byte) (n int32) {
	if int32(len(t)) < 2 || t[0] != 'i' {
		return 0
	}
	n = 0
	for i := int32(1); i < int32(len(t)); i++ {
		if t[i] < '0' || t[i] > '9' {
			return 0
		}
		n = n*10 + int32(t[i]-'0')
	}
	return n
}

func irItoa(n int32) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	neg := n < 0
	_ = neg
	if neg {
		n = -n
	}
	buf := ibuf(make([]byte, 0, 20))
	_ = buf
	for n > 0 {
		buf.add(byte('0' + n%10))
		n /= 10
	}
	if neg {
		buf.add('-')
	}
	for i, j := int32(0), int32(int32(len(buf))-1); i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return buf
}

func irItoa64(n int64) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	neg := n < 0
	_ = neg
	if neg {
		n = -n
	}
	if n < 0 {
		return moxierun.Lit("-9223372036854775808")
	}
	buf := ibuf(make([]byte, 0, 20))
	_ = buf
	for n > 0 {
		buf.add(byte('0' + n%10))
		n /= 10
	}
	if neg {
		buf.add('-')
	}
	for i, j := int32(0), int32(int32(len(buf))-1); i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return buf
}

func irHex64(v uint64) (s []byte) {
	digits := moxierun.Lit("0123456789ABCDEF")
	_ = digits
	buf := make([]byte, 16)
	_ = buf
	for i := int32(15); i >= 0; i-- {
		buf[i] = digits[v&0xf]
		v >>= 4
	}
	return []byte(buf)
}

func irParseInt64(s []byte) (n int64) {
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int64(c-'0')
	}
	return n
}

func runeToUTF8(r rune) (s []byte) {
	if r < 0 || r > 0x10FFFF {
		r = 0xFFFD
	}
	var out ibuf
	_ = out
	if r <= 0x7F {
		out.add(byte(r))
	} else if r <= 0x7FF {
		out.add(byte(0xC0 | (r >> 6)))
		out.add(byte(0x80 | (r & 0x3F)))
	} else if r <= 0xFFFF {
		out.add(byte(0xE0 | (r >> 12)))
		out.add(byte(0x80 | ((r >> 6) & 0x3F)))
		out.add(byte(0x80 | (r & 0x3F)))
	} else {
		out.add(byte(0xF0 | (r >> 18)))
		out.add(byte(0x80 | ((r >> 12) & 0x3F)))
		out.add(byte(0x80 | ((r >> 6) & 0x3F)))
		out.add(byte(0x80 | (r & 0x3F)))
	}
	return out
}

func simpleItoa(n int32) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	neg := n < 0
	_ = neg
	if neg {
		n = -n
	}
	buf := ibuf(make([]byte, 0, 20))
	_ = buf
	for n > 0 {
		buf.add(byte('0' + n%10))
		n /= 10
	}
	if neg {
		buf.add('-')
	}
	for i, j := int32(0), int32(int32(len(buf))-1); i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return buf
}

func simpleItoa64(n int64) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	neg := n < 0
	_ = neg
	if neg {
		n = -n
	}
	buf := ibuf(make([]byte, 0, 20))
	_ = buf
	for n > 0 {
		buf.add(byte('0' + n%10))
		n /= 10
	}
	if neg {
		buf.add('-')
	}
	for i, j := int32(0), int32(int32(len(buf))-1); i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return buf
}

//mxtogo:generated stringer
func (v strSet) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v strSetGrow) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v strStrGrow) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v strStrFix) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v setByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v typeStrTab) String() string {
	return string(moxierun.Render(v))
}
