package main

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/syntax"
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

type ptrTab struct {
	keys  []unsafe.Pointer
	slots []int32
	used  []uint8
	mask  int32
	count int32
}

func ptrHash(p unsafe.Pointer) (h uint32) {
	h = uint32(uintptr(p)>>3) * 2654435761
	h = h ^ (h >> 13)
	return h
}

func (t *ptrTab) grow() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrTab).grow called on nil"))
	}
	if int32(len(t.keys)) == 0 {
		t.keys = make([]unsafe.Pointer, 8)
		t.slots = make([]int32, 8)
		t.used = make([]uint8, 8)
		t.mask = 7
		return
	}
	oldKeys := t.keys
	_ = oldKeys
	oldSlots := t.slots
	_ = oldSlots
	oldUsed := t.used
	_ = oldUsed
	n := int32(int32(len(oldKeys))) * 2
	_ = n
	t.keys = make([]unsafe.Pointer, n)
	t.slots = make([]int32, n)
	t.used = make([]uint8, n)
	t.mask = n - 1
	t.count = 0
	for i := int32(0); i < int32(int32(len(oldKeys))); i++ {
		if oldUsed[i] == 1 {
			t.Slot(oldKeys[i], oldSlots[i])
		}
	}
}

func (t *ptrTab) Reserve(n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrTab).Reserve called on nil"))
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
	oldSlots := t.slots
	_ = oldSlots
	oldUsed := t.used
	_ = oldUsed
	t.keys = make([]unsafe.Pointer, want)
	t.slots = make([]int32, want)
	t.used = make([]uint8, want)
	t.mask = want - 1
	t.count = 0
	for i := int32(0); i < int32(int32(len(oldKeys))); i++ {
		if oldUsed[i] == 1 {
			t.Slot(oldKeys[i], oldSlots[i])
		}
	}
}

func (t *ptrTab) Slot(k unsafe.Pointer, next int32) (slot int32, isNew bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrTab).Slot called on nil"))
	}
	if int32(len(t.keys)) == 0 || (t.count+1)*4 > int32(int32(len(t.keys)))*3 {
		t.grow()
	}
	i := int32(ptrHash(k) & uint32(t.mask))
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
			t.slots[i] = next
			t.used[i] = 1
			t.count = t.count + 1
			return next, true
		}
		if u == 2 {
			if dead < 0 {
				dead = i
			}
		} else if t.keys[i] == k {
			return t.slots[i], false
		}
		i = (i + 1) & t.mask
	}

	t.grow()
	return t.Slot(k, next)
}

func (t *ptrTab) Add(k unsafe.Pointer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrTab).Add called on nil"))
	}
	t.Slot(k, t.count)
}

func (t *ptrTab) Set(k unsafe.Pointer, v int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrTab).Set called on nil"))
	}
	if slot, isNew := t.Slot(k, v); !isNew {
		t.slots[slot] = v
	}
}

func (t *ptrTab) Get(k unsafe.Pointer) (slot int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrTab).Get called on nil"))
	}
	if int32(len(t.keys)) == 0 {
		return 0, false
	}
	i := int32(ptrHash(k) & uint32(t.mask))
	_ = i
	for probe := int32(0); probe <= t.mask; probe++ {
		u := t.used[i]
		_ = u
		if u == 0 {
			return 0, false
		}
		if u == 1 && t.keys[i] == k {
			return t.slots[i], true
		}
		i = (i + 1) & t.mask
	}
	return 0, false
}

func (t *ptrTab) Has(k unsafe.Pointer) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrTab).Has called on nil"))
	}
	_, ok = t.Get(k)
	return ok
}

func (t *ptrTab) Del(k unsafe.Pointer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrTab).Del called on nil"))
	}
	if int32(len(t.keys)) == 0 {
		return
	}
	i := int32(ptrHash(k) & uint32(t.mask))
	_ = i
	for probe := int32(0); probe <= t.mask; probe++ {
		u := t.used[i]
		_ = u
		if u == 0 {
			return
		}
		if u == 1 && t.keys[i] == k {
			t.used[i] = 2
			t.count = t.count - 1
			return
		}
		i = (i + 1) & t.mask
	}
}

func (t *ptrTab) Clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrTab).Clear called on nil"))
	}
	t.keys = nil
	t.slots = nil
	t.used = nil
	t.mask = 0
	t.count = 0
}

func (t *ptrTab) Len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrTab).Len called on nil"))
	}
	return t.count
}

func (t *ptrTab) Slots() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrTab).Slots called on nil"))
	}
	return int32(int32(len(t.keys)))
}

func (t *ptrTab) KeyAt(i int32) (k unsafe.Pointer, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrTab).KeyAt called on nil"))
	}
	if i < 0 || i >= int32(int32(len(t.keys))) || t.used[i] != 1 {
		return nil, false
	}
	return t.keys[i], true
}

type ssaTab struct {
	t ptrTab
}

func (t *ssaTab) Reserve(n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaTab).Reserve called on nil"))
	}
	t.t.Reserve(n)
}

func (t *ssaTab) Slot(k SSAValue, next int32) (slot int32, isNew bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaTab).Slot called on nil"))
	}
	return t.t.Slot(k.p, next)
}

func (t *ssaTab) Add(k SSAValue) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaTab).Add called on nil"))
	}
	t.t.Add(k.p)
}

func (t *ssaTab) Get(k SSAValue) (slot int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaTab).Get called on nil"))
	}
	return t.t.Get(k.p)
}

func (t *ssaTab) Has(k SSAValue) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaTab).Has called on nil"))
	}
	return t.t.Has(k.p)
}

func (t *ssaTab) Del(k SSAValue) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaTab).Del called on nil"))
	}
	t.t.Del(k.p)
}

func (t *ssaTab) Clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaTab).Clear called on nil"))
	}
	t.t.Clear()
}

func (t *ssaTab) Len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaTab).Len called on nil"))
	}
	return t.t.Len()
}

func (t *ssaTab) Slots() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaTab).Slots called on nil"))
	}
	return t.t.Slots()
}

func (t *ssaTab) KeyAt(i int32) (k SSAValue, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaTab).KeyAt called on nil"))
	}
	p, ok := t.t.KeyAt(i)
	_ = p
	_ = ok
	if !ok {
		return SSAValue{}, false
	}
	return SSAValue{p: p}, true
}

type strByType struct {
	idx  ptrTab
	vals [][]byte
	n    int32
}

func (t *strByType) get(k types.Type) (v []byte, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strByType).get called on nil"))
	}
	slot, found := t.idx.Get(unsafe.Pointer(k))
	_ = slot
	_ = found
	if !found {
		return moxierun.Lit(""), false
	}
	return []byte(t.vals[slot]), true
}

func (t *strByType) set(k types.Type, v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strByType).set called on nil"))
	}
	slot, isNew := t.idx.Slot(unsafe.Pointer(k), t.n)
	_ = slot
	_ = isNew
	if isNew {
		if t.n >= int32(int32(len(t.vals))) {
			growStrings(&t.vals, []byte(v))
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *strByType) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strByType).len called on nil"))
	}
	return t.idx.Len()
}

func (t *strByType) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strByType).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type declByStr struct {
	idx  mxutil.StrTab
	vals []*syntax.FuncDecl
	n    int32
	a    *runtime.Arena
}

func (t *declByStr) get(k []byte) (v *syntax.FuncDecl) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*declByStr).get called on nil"))
	}
	slot, found := t.idx.Get([]byte(k))
	_ = slot
	_ = found
	if !found {
		return nil
	}
	return t.vals[slot]
}

func (t *declByStr) has(k []byte) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*declByStr).has called on nil"))
	}
	return t.idx.Has([]byte(k))
}

func (t *declByStr) set(k []byte, v *syntax.FuncDecl) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*declByStr).set called on nil"))
	}
	if t.a == nil {
		t.reserve(4096)
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			stsave1 := runtime.CurrentArena()
			_ = stsave1
			if t.a != nil {
				runtime.SetCurrentArena(t.a)
			}
			growFuncDecls(&t.vals, v)
			if t.a != nil {
				runtime.SetCurrentArena(stsave1)
			}
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *declByStr) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*declByStr).len called on nil"))
	}
	return t.idx.Len()
}

func (t *declByStr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*declByStr).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

func (t *declByStr) reserve(rows int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*declByStr).reserve called on nil"))
	}
	t.a = runtime.RootArena()
	stsave2 := runtime.CurrentArena()
	_ = stsave2
	runtime.SetCurrentArena(t.a)
	t.idx.Reserve(rows)
	t.vals = make([]*syntax.FuncDecl, rows)
	runtime.SetCurrentArena(stsave2)
	t.n = 0
}

type scopeByStr struct {
	idx  mxutil.StrTab
	vals []*types.Scope
	n    int32
	a    *runtime.Arena
}

func (t *scopeByStr) get(k []byte) (v *types.Scope) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*scopeByStr).get called on nil"))
	}
	slot, found := t.idx.Get([]byte(k))
	_ = slot
	_ = found
	if !found {
		return nil
	}
	return t.vals[slot]
}

func (t *scopeByStr) set(k []byte, v *types.Scope) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*scopeByStr).set called on nil"))
	}
	if t.a == nil {
		t.reserve(4096)
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			stsave3 := runtime.CurrentArena()
			_ = stsave3
			if t.a != nil {
				runtime.SetCurrentArena(t.a)
			}
			growScopes(&t.vals, v)
			if t.a != nil {
				runtime.SetCurrentArena(stsave3)
			}
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *scopeByStr) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*scopeByStr).len called on nil"))
	}
	return t.idx.Len()
}

func (t *scopeByStr) rowAt(i int32) (k []byte, row int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*scopeByStr).rowAt called on nil"))
	}
	k, ok = t.idx.KeyAt(i)
	if !ok {
		return moxierun.Lit(""), 0, false
	}
	row, ok = t.idx.Get([]byte(k))
	return []byte(k), row, ok
}

func (t *scopeByStr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*scopeByStr).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

func (t *scopeByStr) reserve(rows int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*scopeByStr).reserve called on nil"))
	}
	t.a = runtime.RootArena()
	stsave4 := runtime.CurrentArena()
	_ = stsave4
	runtime.SetCurrentArena(t.a)
	t.idx.Reserve(rows)
	t.vals = make([]*types.Scope, rows)
	runtime.SetCurrentArena(stsave4)
	t.n = 0
}

type embedByStr struct {
	idx  mxutil.StrTab
	vals []*embedInfo
	n    int32
}

func (t *embedByStr) get(k []byte) (v *embedInfo) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*embedByStr).get called on nil"))
	}
	slot, found := t.idx.Get([]byte(k))
	_ = slot
	_ = found
	if !found {
		return nil
	}
	return t.vals[slot]
}

func (t *embedByStr) set(k []byte, v *embedInfo) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*embedByStr).set called on nil"))
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			growEmbedInfos(&t.vals, v)
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *embedByStr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*embedByStr).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type linkDataByStr struct {
	idx  mxutil.StrTab
	vals []*linkDataInfo
	n    int32
}

func (t *linkDataByStr) get(k []byte) (v *linkDataInfo) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*linkDataByStr).get called on nil"))
	}
	slot, found := t.idx.Get([]byte(k))
	_ = slot
	_ = found
	if !found {
		return nil
	}
	return t.vals[slot]
}

func (t *linkDataByStr) set(k []byte, v *linkDataInfo) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*linkDataByStr).set called on nil"))
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			growLinkDataInfos(&t.vals, v)
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *linkDataByStr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*linkDataByStr).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type arenaByStr struct {
	idx  mxutil.StrTab
	vals []*runtime.Arena
	n    int32
	a    *runtime.Arena
}

func (t *arenaByStr) get(k []byte) (v *runtime.Arena) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*arenaByStr).get called on nil"))
	}
	slot, found := t.idx.Get([]byte(k))
	_ = slot
	_ = found
	if !found {
		return nil
	}
	return t.vals[slot]
}

func (t *arenaByStr) set(k []byte, v *runtime.Arena) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*arenaByStr).set called on nil"))
	}
	if t.a == nil {
		t.reserve(4096)
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			stsave5 := runtime.CurrentArena()
			_ = stsave5
			if t.a != nil {
				runtime.SetCurrentArena(t.a)
			}
			growArenas(&t.vals, v)
			if t.a != nil {
				runtime.SetCurrentArena(stsave5)
			}
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *arenaByStr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*arenaByStr).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

func (t *arenaByStr) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*arenaByStr).len called on nil"))
	}
	return t.idx.Len()
}

func (t *arenaByStr) rowAt(i int32) (k []byte, row int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*arenaByStr).rowAt called on nil"))
	}
	k, ok = t.idx.KeyAt(i)
	if !ok {
		return moxierun.Lit(""), 0, false
	}
	row, ok = t.idx.Get([]byte(k))
	return []byte(k), row, ok
}

func (t *arenaByStr) reserve(rows int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*arenaByStr).reserve called on nil"))
	}
	t.a = runtime.RootArena()
	stsave6 := runtime.CurrentArena()
	_ = stsave6
	runtime.SetCurrentArena(t.a)
	t.idx.Reserve(rows)
	t.vals = make([]*runtime.Arena, rows)
	runtime.SetCurrentArena(stsave6)
	t.n = 0
}

type freeVarByStr struct {
	idx  mxutil.StrTab
	vals []*SSAFreeVar
	n    int32
}

func (t *freeVarByStr) get(k []byte) (v *SSAFreeVar) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*freeVarByStr).get called on nil"))
	}
	slot, found := t.idx.Get([]byte(k))
	_ = slot
	_ = found
	if !found {
		return nil
	}
	return t.vals[slot]
}

func (t *freeVarByStr) has(k []byte) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*freeVarByStr).has called on nil"))
	}
	return t.idx.Has([]byte(k))
}

func (t *freeVarByStr) set(k []byte, v *SSAFreeVar) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*freeVarByStr).set called on nil"))
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			growFreeVars(&t.vals, v)
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *freeVarByStr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*freeVarByStr).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type pkgByStr struct {
	idx  mxutil.StrTab
	vals []*SSAPackage
	n    int32
}

func (t *pkgByStr) get(k []byte) (v *SSAPackage) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*pkgByStr).get called on nil"))
	}
	slot, found := t.idx.Get([]byte(k))
	_ = slot
	_ = found
	if !found {
		return nil
	}
	return t.vals[slot]
}

func (t *pkgByStr) set(k []byte, v *SSAPackage) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*pkgByStr).set called on nil"))
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			growPkgs(&t.vals, v)
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *pkgByStr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*pkgByStr).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type scopeByPtr struct {
	idx  ptrTab
	vals []*types.Scope
	n    int32
}

func (t *scopeByPtr) get(k unsafe.Pointer) (v *types.Scope) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*scopeByPtr).get called on nil"))
	}
	slot, found := t.idx.Get(k)
	_ = slot
	_ = found
	if !found {
		return nil
	}
	return t.vals[slot]
}

func (t *scopeByPtr) set(k unsafe.Pointer, v *types.Scope) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*scopeByPtr).set called on nil"))
	}
	slot, isNew := t.idx.Get(k)
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set(k, slot)
		if t.n >= int32(int32(len(t.vals))) {
			growScopes(&t.vals, v)
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *scopeByPtr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*scopeByPtr).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type typeByType struct {
	idx  ptrTab
	vals []types.Type
	n    int32
}

func (t *typeByType) get(k types.Type) (v types.Type, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typeByType).get called on nil"))
	}
	slot, found := t.idx.Get(unsafe.Pointer(k))
	_ = slot
	_ = found
	if !found {
		return nil, false
	}
	return t.vals[slot], true
}

func (t *typeByType) set(k types.Type, v types.Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typeByType).set called on nil"))
	}
	slot, isNew := t.idx.Get(unsafe.Pointer(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set(unsafe.Pointer(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			growTypes(&t.vals, v)
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

type int64ByStr struct {
	idx  mxutil.StrTab
	vals []int64
	n    int32
	a    *runtime.Arena
}

func (t *int64ByStr) get(k []byte) (v int64, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*int64ByStr).get called on nil"))
	}
	slot, found := t.idx.Get([]byte(k))
	_ = slot
	_ = found
	if !found {
		return 0, false
	}
	return t.vals[slot], true
}

func (t *int64ByStr) set(k []byte, v int64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*int64ByStr).set called on nil"))
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			stsave7 := runtime.CurrentArena()
			_ = stsave7
			if t.a != nil {
				runtime.SetCurrentArena(t.a)
			}
			growI64s(&t.vals, v)
			if t.a != nil {
				runtime.SetCurrentArena(stsave7)
			}
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *int64ByStr) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*int64ByStr).len called on nil"))
	}
	return t.idx.Len()
}

func (t *int64ByStr) reserve(rows int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*int64ByStr).reserve called on nil"))
	}
	t.a = runtime.CurrentArena()
	t.idx.Reserve(rows)
	t.vals = make([]int64, rows)
	t.n = 0
}

func (t *int64ByStr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*int64ByStr).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type i32Tab struct {
	keys  []int32
	slots []int32
	used  []uint8
	mask  int32
	count int32
}

func i32Hash(k int32) (h uint32) {
	h = uint32(k) * 2654435761
	h = h ^ (h >> 13)
	return h
}

func (t *i32Tab) grow() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*i32Tab).grow called on nil"))
	}
	if int32(len(t.keys)) == 0 {
		t.keys = make([]int32, 8)
		t.slots = make([]int32, 8)
		t.used = make([]uint8, 8)
		t.mask = 7
		return
	}
	oldKeys := t.keys
	_ = oldKeys
	oldSlots := t.slots
	_ = oldSlots
	oldUsed := t.used
	_ = oldUsed
	n := int32(int32(len(oldKeys))) * 2
	_ = n
	t.keys = make([]int32, n)
	t.slots = make([]int32, n)
	t.used = make([]uint8, n)
	t.mask = n - 1
	t.count = 0
	for i := int32(0); i < int32(int32(len(oldKeys))); i++ {
		if oldUsed[i] == 1 {
			t.Slot(oldKeys[i], oldSlots[i])
		}
	}
}

func (t *i32Tab) Slot(k int32, next int32) (slot int32, isNew bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*i32Tab).Slot called on nil"))
	}
	if int32(len(t.keys)) == 0 || (t.count+1)*4 > int32(int32(len(t.keys)))*3 {
		t.grow()
	}
	i := int32(i32Hash(k) & uint32(t.mask))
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
			t.slots[i] = next
			t.used[i] = 1
			t.count = t.count + 1
			return next, true
		}
		if u == 2 {
			if dead < 0 {
				dead = i
			}
		} else if t.keys[i] == k {
			return t.slots[i], false
		}
		i = (i + 1) & t.mask
	}
	t.grow()
	return t.Slot(k, next)
}

func (t *i32Tab) Add(k int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*i32Tab).Add called on nil"))
	}
	t.Slot(k, t.count)
}

func (t *i32Tab) Set(k int32, v int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*i32Tab).Set called on nil"))
	}
	if slot, isNew := t.Slot(k, v); !isNew {
		t.slots[slot] = v
	}
}

func (t *i32Tab) Get(k int32) (slot int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*i32Tab).Get called on nil"))
	}
	if int32(len(t.keys)) == 0 {
		return 0, false
	}
	i := int32(i32Hash(k) & uint32(t.mask))
	_ = i
	for probe := int32(0); probe <= t.mask; probe++ {
		u := t.used[i]
		_ = u
		if u == 0 {
			return 0, false
		}
		if u == 1 && t.keys[i] == k {
			return t.slots[i], true
		}
		i = (i + 1) & t.mask
	}
	return 0, false
}

func (t *i32Tab) Has(k int32) (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*i32Tab).Has called on nil"))
	}
	_, ok = t.Get(k)
	return ok
}

func (t *i32Tab) Len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*i32Tab).Len called on nil"))
	}
	return t.count
}

func (t *i32Tab) Slots() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*i32Tab).Slots called on nil"))
	}
	return int32(int32(len(t.keys)))
}

func (t *i32Tab) KeyAt(i int32) (k int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*i32Tab).KeyAt called on nil"))
	}
	if i < 0 || i >= int32(int32(len(t.keys))) || t.used[i] != 1 {
		return 0, false
	}
	return t.keys[i], true
}

func (t *i32Tab) Clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*i32Tab).Clear called on nil"))
	}
	t.keys = nil
	t.slots = nil
	t.used = nil
	t.mask = 0
	t.count = 0
}

type strByI32 struct {
	idx  i32Tab
	vals [][]byte
	n    int32
}

func (t *strByI32) get(k int32) (v []byte, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strByI32).get called on nil"))
	}
	slot, found := t.idx.Get(k)
	_ = slot
	_ = found
	if !found {
		return moxierun.Lit(""), false
	}
	return []byte(t.vals[slot]), true
}

func (t *strByI32) set(k int32, v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strByI32).set called on nil"))
	}
	slot, isNew := t.idx.Get(k)
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set(k, slot)
		if t.n >= int32(int32(len(t.vals))) {
			growStrings(&t.vals, []byte(v))
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *strByI32) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strByI32).len called on nil"))
	}
	return t.idx.Len()
}

func (t *strByI32) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strByI32).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type ptrsByStr struct {
	idx  mxutil.StrTab
	vals [][]unsafe.Pointer
	n    int32
}

func (t *ptrsByStr) slotOf(k []byte) (i int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrsByStr).slotOf called on nil"))
	}
	if v, ok := t.idx.Get([]byte(k)); ok {
		return v
	}
	return -1
}

func (t *ptrsByStr) append(k []byte, v unsafe.Pointer) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrsByStr).append called on nil"))
	}
	si, isNew := t.idx.Get([]byte(k))
	_ = si
	_ = isNew
	if !isNew {
		si = t.n
		t.idx.Set([]byte(k), si)
		growPtrSlices(&t.vals, []unsafe.Pointer{v})
		t.n++
		return
	}
	tmpGrow := t.vals[si]
	_ = tmpGrow
	growPtrs(&tmpGrow, v)
	t.vals[si] = tmpGrow
}

func (t *ptrsByStr) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrsByStr).len called on nil"))
	}
	return t.idx.Len()
}

func (t *ptrsByStr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ptrsByStr).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type implByStr struct {
	idx  mxutil.StrTab
	vals [][]ifaceImpl
	n    int32
}

func (t *implByStr) slotOf(k []byte) (i int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*implByStr).slotOf called on nil"))
	}
	if v, ok := t.idx.Get([]byte(k)); ok {
		return v
	}
	return -1
}

func (t *implByStr) set(k []byte, v []ifaceImpl) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*implByStr).set called on nil"))
	}
	si, isNew := t.idx.Get([]byte(k))
	_ = si
	_ = isNew
	if !isNew {
		si = t.n
		t.idx.Set([]byte(k), si)
		growImplLists(&t.vals, v)
		t.n++
		return
	}
	t.vals[si] = v
}

func (t *implByStr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*implByStr).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type typeByStr struct {
	idx  mxutil.StrTab
	vals []types.Type
	n    int32
	a    *runtime.Arena
}

func (t *typeByStr) get(k []byte) (v types.Type, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typeByStr).get called on nil"))
	}
	slot, found := t.idx.Get([]byte(k))
	_ = slot
	_ = found
	if !found {
		return nil, false
	}
	return t.vals[slot], true
}

func (t *typeByStr) set(k []byte, v types.Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typeByStr).set called on nil"))
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			stsave8 := runtime.CurrentArena()
			_ = stsave8
			if t.a != nil {
				runtime.SetCurrentArena(t.a)
			}
			growTypes(&t.vals, v)
			if t.a != nil {
				runtime.SetCurrentArena(stsave8)
			}
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *typeByStr) reserve(rows int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typeByStr).reserve called on nil"))
	}
	t.a = runtime.CurrentArena()
	t.idx.Reserve(rows)
	t.vals = make([]types.Type, rows)
	t.n = 0
}

func (t *typeByStr) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typeByStr).len called on nil"))
	}
	return t.idx.Len()
}

func (t *typeByStr) rowAt(i int32) (k []byte, row int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typeByStr).rowAt called on nil"))
	}
	k, ok = t.idx.KeyAt(i)
	if !ok {
		return moxierun.Lit(""), 0, false
	}
	row, ok = t.idx.Get([]byte(k))
	return []byte(k), row, ok
}

func (t *typeByStr) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typeByStr).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type strByTypeName struct {
	idx  ptrTab
	vals [][]byte
	n    int32
}

func (t *strByTypeName) get(k *types.TypeName) (v []byte, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strByTypeName).get called on nil"))
	}
	slot, found := t.idx.Get(unsafe.Pointer(k))
	_ = slot
	_ = found
	if !found {
		return moxierun.Lit(""), false
	}
	return []byte(t.vals[slot]), true
}

func (t *strByTypeName) set(k *types.TypeName, v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strByTypeName).set called on nil"))
	}
	slot, isNew := t.idx.Slot(unsafe.Pointer(k), t.n)
	_ = slot
	_ = isNew
	if isNew {
		if t.n >= int32(int32(len(t.vals))) {
			growStrings(&t.vals, []byte(v))
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *strByTypeName) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strByTypeName).len called on nil"))
	}
	return t.idx.Len()
}

func (t *strByTypeName) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strByTypeName).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type intByConst struct {
	idx  ptrTab
	vals []int32
	n    int32
}

func (t *intByConst) get(k *SSAConst) (v int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*intByConst).get called on nil"))
	}
	slot, found := t.idx.Get(unsafe.Pointer(k))
	_ = slot
	_ = found
	if !found {
		return 0, false
	}
	return t.vals[slot], true
}

func (t *intByConst) set(k *SSAConst, v int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*intByConst).set called on nil"))
	}
	slot, isNew := t.idx.Slot(unsafe.Pointer(k), t.n)
	_ = slot
	_ = isNew
	if isNew {
		if t.n >= int32(int32(len(t.vals))) {
			growI32s(&t.vals, v)
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *intByConst) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*intByConst).len called on nil"))
	}
	return t.idx.Len()
}

func (t *intByConst) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*intByConst).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

type ssaBySSA struct {
	idx  ssaTab
	vals []SSAValue
	n    int32
}

func (t *ssaBySSA) get(k SSAValue) (v SSAValue, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaBySSA).get called on nil"))
	}
	slot, found := t.idx.Get(k)
	_ = slot
	_ = found
	if !found {
		return SSAValue{}, false
	}
	return t.vals[slot], true
}

func (t *ssaBySSA) set(k SSAValue, v SSAValue) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaBySSA).set called on nil"))
	}
	slot, isNew := t.idx.Slot(k, t.n)
	_ = slot
	_ = isNew
	if isNew {
		if t.n >= int32(int32(len(t.vals))) {
			growValues(&t.vals, v)
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

type ssaByObj struct {
	idx  ptrTab
	objs []types.Object
	vals []SSAValue
	dead []uint8
	n    int32
}

func (t *ssaByObj) slotOf(o types.Object) (i int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaByObj).slotOf called on nil"))
	}
	if slot, ok := t.idx.Get(unsafe.Pointer(o)); ok {
		return slot
	}
	return -1
}

func (t *ssaByObj) get(o types.Object) (v SSAValue, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaByObj).get called on nil"))
	}
	if slot, found := t.idx.Get(unsafe.Pointer(o)); found {
		return t.vals[slot], true
	}
	return SSAValue{}, false
}

func (t *ssaByObj) set(o types.Object, v SSAValue) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaByObj).set called on nil"))
	}
	slot, isNew := t.idx.Slot(unsafe.Pointer(o), t.n)
	_ = slot
	_ = isNew
	if isNew {
		if t.n >= int32(int32(len(t.vals))) {
			growValues(&t.vals, v)
			growObjects(&t.objs, o)
			growU8s(&t.dead, 0)
		} else {
			t.vals[t.n] = v
			t.objs[t.n] = o
			t.dead[t.n] = 0
		}
		t.n++
		return
	}
	t.vals[slot] = v
	t.objs[slot] = o
}

func (t *ssaByObj) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaByObj).len called on nil"))
	}
	return t.idx.Len()
}

func (t *ssaByObj) del(o types.Object) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaByObj).del called on nil"))
	}
	if slot, ok := t.idx.Get(unsafe.Pointer(o)); ok {
		t.dead[slot] = 1
		t.idx.Del(unsafe.Pointer(o))
	}
}

type intByObj struct {
	idx  ptrTab
	objs []types.Object
	vals []int32
	dead []uint8
	n    int32
}

func (t *intByObj) get(o types.Object) (v int32, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*intByObj).get called on nil"))
	}
	if slot, found := t.idx.Get(unsafe.Pointer(o)); found {
		return t.vals[slot], true
	}
	return 0, false
}

func (t *intByObj) set(o types.Object, v int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*intByObj).set called on nil"))
	}
	slot, isNew := t.idx.Slot(unsafe.Pointer(o), t.n)
	_ = slot
	_ = isNew
	if isNew {
		if t.n >= int32(int32(len(t.vals))) {
			growI32s(&t.vals, v)
			growObjects(&t.objs, o)
			growU8s(&t.dead, 0)
		} else {
			t.vals[t.n] = v
			t.objs[t.n] = o
			t.dead[t.n] = 0
		}
		t.n++
		return
	}
	t.vals[slot] = v
	t.objs[slot] = o
}

func (t *intByObj) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*intByObj).len called on nil"))
	}
	return t.idx.Len()
}

func (t *intByObj) del(o types.Object) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*intByObj).del called on nil"))
	}
	if slot, ok := t.idx.Get(unsafe.Pointer(o)); ok {
		t.dead[slot] = 1
		t.idx.Del(unsafe.Pointer(o))
	}
}

type strBySSA struct {
	idx  ssaTab
	vals [][]byte
	n    int32
}

func (t *strBySSA) get(k SSAValue) (v []byte, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strBySSA).get called on nil"))
	}
	slot, found := t.idx.Get(k)
	_ = slot
	_ = found
	if !found {
		return moxierun.Lit(""), false
	}
	return []byte(t.vals[slot]), true
}

func (t *strBySSA) set(k SSAValue, v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strBySSA).set called on nil"))
	}
	slot, isNew := t.idx.Slot(k, t.n)
	_ = slot
	_ = isNew
	if isNew {
		if t.n >= int32(int32(len(t.vals))) {
			growStrings(&t.vals, []byte(v))
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *strBySSA) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strBySSA).len called on nil"))
	}
	return t.idx.Len()
}

func (t *strBySSA) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strBySSA).clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.n = 0
}

//mxtogo:generated stringer
func (v ptrTab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ssaTab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v strByType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v declByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v scopeByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v embedByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v linkDataByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v arenaByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v freeVarByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v pkgByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v scopeByPtr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v typeByType) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v int64ByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v i32Tab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v strByI32) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ptrsByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v implByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v typeByStr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v strByTypeName) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v intByConst) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ssaBySSA) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ssaByObj) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v intByObj) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v strBySSA) String() string {
	return string(moxierun.Render(v))
}
