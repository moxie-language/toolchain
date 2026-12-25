package types

import "moxieout/moxierun"

type scopeKey struct {
	id   int32
	name []byte
}

type scopeTab struct {
	keys  []scopeKey
	vals  []Object
	used  []uint8
	mask  int32
	count int32
	next  int32
}

func newScopeTab() (t *scopeTab) {
	t = &scopeTab{}
	scopeTabGrow(t)
	return t
}

func scopeHash(id int32, name []byte) (h uint32) {
	h = 2166136261
	for i := int32(0); i < int32(int32(len(name))); i++ {
		h = h ^ uint32(name[i])
		h = h * 16777619
	}
	h = h ^ (uint32(id) * 2654435761)
	h = h ^ (h >> 13)
	return h
}

func scopeTabGrow(t *scopeTab) {
	if int32(len(t.keys)) == 0 {
		t.keys = make([]scopeKey, 256)
		t.vals = make([]Object, 256)
		t.used = make([]uint8, 256)

		for i := int32(0); i < int32(int32(len(t.used))); i++ {
			t.used[i] = 0
		}
		t.mask = 255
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
	t.keys = make([]scopeKey, n)
	t.vals = make([]Object, n)
	t.used = make([]uint8, n)
	for i := int32(0); i < n; i++ {
		t.used[i] = 0
	}
	t.mask = n - 1
	t.count = 0
	for i := int32(0); i < int32(int32(len(oldKeys))); i++ {
		if oldUsed[i] != 1 {
			continue
		}
		k := oldKeys[i]
		_ = k
		j := int32(scopeHash(k.id, []byte(k.name)) & uint32(t.mask))
		_ = j
		for t.used[j] != 0 {
			j = (j + 1) & t.mask
		}
		t.keys[j] = k
		t.vals[j] = oldVals[i]
		t.used[j] = 1
		t.count++
	}
}

func scopeTabSlotOf(t *scopeTab, id int32, name []byte) (i int32) {
	if (t.count+1)*4 > int32(int32(len(t.keys)))*3 {
		scopeTabGrow(t)
	}
	i = int32(scopeHash(id, []byte(name)) & uint32(t.mask))
	for probe := int32(0); probe <= t.mask; probe++ {
		if t.used[i] == 0 {
			return i
		}
		if t.keys[i].id == id && moxierun.BytesEqual([]byte(t.keys[i].name), []byte(name)) {
			return i
		}
		i = (i + 1) & t.mask
	}
	scopeTabGrow(t)
	return scopeTabSlotOf(t, id, []byte(name))
}

func scopeTabGet(t *scopeTab, id int32, name []byte) (o Object) {
	i := int32(scopeHash(id, []byte(name)) & uint32(t.mask))
	_ = i
	for probe := int32(0); probe <= t.mask; probe++ {
		if t.used[i] == 0 {
			return nil
		}
		if t.keys[i].id == id && moxierun.BytesEqual([]byte(t.keys[i].name), []byte(name)) {
			return t.vals[i]
		}
		i = (i + 1) & t.mask
	}
	return nil
}

func scopeTabSet(t *scopeTab, id int32, name []byte, o Object) {
	i := scopeTabSlotOf(t, id, []byte(name))
	_ = i
	if t.used[i] == 1 {
		t.vals[i] = o
		return
	}
	cp := make([]byte, int32(len(name)))
	_ = cp
	copy(cp, name)
	key := cp
	_ = key
	t.keys[i] = scopeKey{id: id, name: []byte(key)}
	t.vals[i] = o
	t.used[i] = 1
	t.count++
}

type Scope struct {
	parent *Scope
	tab    *scopeTab
	id     int32
	n      int32
}

func NewScope(parent *Scope) (s *Scope) {
	s = &Scope{parent: parent}
	if parent != nil && parent.tab != nil {
		s.tab = parent.tab
	} else {
		s.tab = newScopeTab()
	}
	s.id = s.tab.next
	s.tab.next++
	return s
}

func (s *Scope) Parent() (sv *Scope) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Scope).Parent called on nil"))
	}
	return s.parent
}

func (s *Scope) Len() (n int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Scope).Len called on nil"))
	}
	return s.n
}

func (s *Scope) Release() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Scope).Release called on nil"))
	}
	s.id = -1
	s.n = 0
	s.parent = nil
}

func (s *Scope) Lookup(name []byte) (o Object) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Scope).Lookup called on nil"))
	}
	if s == nil || s.id < 0 {
		return nil
	}
	return scopeTabGet(s.tab, s.id, []byte(name))
}

func (s *Scope) LookupParent(name []byte) (found *Scope, obj Object) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Scope).LookupParent called on nil"))
	}
	for sc := s; sc != nil; sc = sc.parent {
		obj = sc.Lookup([]byte(name))
		if obj != nil {
			return sc, obj
		}
	}
	return nil, nil
}

func (s *Scope) Insert(obj Object) (o Object) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Scope).Insert called on nil"))
	}
	if s == nil || s.id < 0 {
		return nil
	}
	name := []byte(ObjectName(obj))
	_ = name
	if alt := scopeTabGet(s.tab, s.id, []byte(name)); alt != nil {
		return alt
	}
	scopeTabSet(s.tab, s.id, []byte(name), obj)
	s.n++
	return nil
}

func (s *Scope) Names() (ss [][]byte) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Scope).Names called on nil"))
	}
	names := make([][]byte, 0, s.n)
	_ = names
	if s == nil || s.id < 0 {
		return names
	}
	for i := int32(0); i < int32(int32(len(s.tab.keys))); i++ {
		if s.tab.used[i] == 1 && s.tab.keys[i].id == s.id {
			growStrings(&names, []byte(s.tab.keys[i].name))
		}
	}
	SortStrings(names)
	return names
}

func SortStrings(a [][]byte) {
	var n int32 = int32(len(a))
	_ = n
	for i := int32(n/2 - 1); i >= 0; i-- {
		siftDownStrings(a, i, n-1)
	}
	for end := int32(n - 1); end > 0; end-- {
		a[0], a[end] = a[end], a[0]
		siftDownStrings(a, 0, end-1)
	}
}

func siftDownStrings(a [][]byte, root int32, end int32) {
	for root*2+1 <= end {
		child := root*2 + 1
		_ = child
		if child+1 <= end && moxierun.BytesLess([]byte(a[child]), []byte(a[child+1])) {
			child++
		}
		if !(moxierun.BytesLess([]byte(a[root]), []byte(a[child]))) {
			return
		}
		a[root], a[child] = a[child], a[root]
		root = child
	}
}
//mxtogo:generated stringer
func (v scopeKey) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v scopeTab) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Scope) String() string {
	return string(moxierun.Render(v))
}
