package main

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"

	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/types"
)

var EdgeDeclares int32 = 0

var EdgeImplements int32 = 1

var EdgeFieldOf int32 = 2

var EdgeAlias int32 = 3

var EdgeEmbed int32 = 4

var edgeKindCount int32 = 5

type TypeFact struct {
	Key     []byte
	Pkg     []byte
	Name    []byte
	Kind    []byte
	Under   []byte
	Sig     []byte
	Hash    []byte
	Version []byte
}

type TypeDB struct {
	facts        factTab
	fwd          []strsTab
	rev          []strsTab
	cnt          []strIntTab
	versions     verTab
	pkgFacts     strsTab
	byHash       strsTab
	pkgIface     strsTab
	ifaceMethods strsTab
	arena        *runtime.Arena
}

var factTabCap int32 = 65536

type factTab struct {
	keys [][]byte
	vals []*TypeFact
	used []uint8
	mask int32
	n    int32
}

var verTabCap int32 = 16384

type verTab struct {
	keys [][]byte
	vals [][]byte
	used []uint8
	mask int32
	n    int32
}

func newVerTab() (t verTab) {
	a := runtime.RootArena()
	_ = a
	t.keys = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(a, uintptr(verTabCap)*unsafe.Sizeof(moxierun.Lit("")))), verTabCap)
	t.vals = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(a, uintptr(verTabCap)*unsafe.Sizeof(moxierun.Lit("")))), verTabCap)
	t.used = unsafe.Slice((*uint8)(runtime.ArenaAlloc(a, uintptr(verTabCap))), verTabCap)
	t.mask = verTabCap - 1
	return t
}

func (t *verTab) set(k []byte, v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*verTab).set called on nil"))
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

func (t *verTab) find(k []byte) (v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*verTab).find called on nil"))
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			return moxierun.Lit("")
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			return []byte(t.vals[i])
		}
		i = (i + 1) & t.mask
	}
	panic("moxie: unreachable")
}

func (t *verTab) del(k []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*verTab).del called on nil"))
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			return
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			break
		}
		i = (i + 1) & t.mask
	}
	t.used[i] = 0
	t.keys[i] = moxierun.Lit("")
	t.vals[i] = moxierun.Lit("")
	t.n--
	j := (i + 1) & t.mask
	_ = j
	for t.used[j] != 0 {
		k2 := []byte(t.keys[j])
		_ = k2
		v2 := []byte(t.vals[j])
		_ = v2
		t.used[j] = 0
		t.keys[j] = moxierun.Lit("")
		t.vals[j] = moxierun.Lit("")
		t.n--
		t.set([]byte(k2), []byte(v2))
		j = (j + 1) & t.mask
	}
}

func (t *verTab) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*verTab).len called on nil"))
	}
	return t.n
}

var strsTabCap int32 = 64

type strsTab struct {
	keys [][]byte
	vals [][][]byte
	used []uint8
	mask int32
	n    int32
	a    *runtime.Arena
}

func newStrsTab(a *runtime.Arena) (t strsTab) {
	t.a = a
	t.alloc(strsTabCap)
	return t
}

func (t *strsTab) alloc(n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strsTab).alloc called on nil"))
	}
	tsave1 := runtime.CurrentArena()
	_ = tsave1
	runtime.SetCurrentArena(t.a)
	t.keys = make([][]byte, n)
	t.vals = make([][][]byte, n)
	t.used = make([]uint8, n)
	runtime.SetCurrentArena(tsave1)
	t.mask = n - 1
	t.n = 0
}

func (t *strsTab) grow() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strsTab).grow called on nil"))
	}
	oldKeys := t.keys
	_ = oldKeys
	oldVals := t.vals
	_ = oldVals
	oldUsed := t.used
	_ = oldUsed
	oldLen := int32(int32(len(oldKeys)))
	_ = oldLen
	if oldLen == 0 {
		t.alloc(strsTabCap)
		return
	}
	t.alloc(oldLen * 2)
	for i := int32(0); i < oldLen; i++ {
		if oldUsed[i] == 1 {
			t.set([]byte(oldKeys[i]), oldVals[i])
		}
	}
}

func (t *strsTab) set(k []byte, v [][]byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strsTab).set called on nil"))
	}
	if (t.n+1)*4 >= int32(int32(len(t.keys)))*3 {
		t.grow()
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

func (t *strsTab) find(k []byte) (v [][]byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strsTab).find called on nil"))
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			return nil
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			return t.vals[i]
		}
		i = (i + 1) & t.mask
	}
	panic("moxie: unreachable")
}

func (t *strsTab) add(k []byte, v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strsTab).add called on nil"))
	}
	if (t.n+1)*4 >= int32(int32(len(t.keys)))*3 {
		t.grow()
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			tsave2 := runtime.CurrentArena()
			_ = tsave2
			runtime.SetCurrentArena(t.a)
			tmpGrow := t.vals[i]
			_ = tmpGrow
			growStrings(&tmpGrow, []byte(v))
			t.vals[i] = tmpGrow
			runtime.SetCurrentArena(tsave2)
			t.keys[i] = k
			t.used[i] = 1
			t.n++
			return
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			for _, x := range t.vals[i] {
				_ = x
				if moxierun.BytesEqual([]byte(x), []byte(v)) {
					return
				}
			}
			tsave3 := runtime.CurrentArena()
			_ = tsave3
			runtime.SetCurrentArena(t.a)
			tmpGrow := t.vals[i]
			_ = tmpGrow
			growStrings(&tmpGrow, []byte(v))
			t.vals[i] = tmpGrow
			runtime.SetCurrentArena(tsave3)
			return
		}
		i = (i + 1) & t.mask
	}
}

func (t *strsTab) del(k []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strsTab).del called on nil"))
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			return
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			break
		}
		i = (i + 1) & t.mask
	}
	t.used[i] = 0
	t.keys[i] = moxierun.Lit("")
	t.vals[i] = nil
	t.n--
	j := (i + 1) & t.mask
	_ = j
	for t.used[j] != 0 {
		k2 := []byte(t.keys[j])
		_ = k2
		v2 := t.vals[j]
		_ = v2
		t.used[j] = 0
		t.keys[j] = moxierun.Lit("")
		t.vals[j] = nil
		t.n--
		t.set([]byte(k2), v2)
		j = (j + 1) & t.mask
	}
}

func (t *strsTab) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strsTab).len called on nil"))
	}
	return t.n
}

func (t *strsTab) clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strsTab).clear called on nil"))
	}
	t.keys = nil
	t.vals = nil
	t.used = nil
	t.mask = 0
	t.n = 0
}

func (t *strsTab) slotOf(k []byte) (i int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strsTab).slotOf called on nil"))
	}
	i = int32(factHash([]byte(k))) & t.mask
	for {
		if t.used[i] == 0 {
			return -1
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			return i
		}
		i = (i + 1) & t.mask
	}
	panic("moxie: unreachable")
}

func (t *strsTab) append(k []byte, v []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strsTab).append called on nil"))
	}
	if (t.n+1)*4 >= int32(int32(len(t.keys)))*3 {
		t.grow()
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			tsave4 := runtime.CurrentArena()
			_ = tsave4
			runtime.SetCurrentArena(t.a)
			tmpGrow := t.vals[i]
			_ = tmpGrow
			growStrings(&tmpGrow, []byte(v))
			t.vals[i] = tmpGrow
			runtime.SetCurrentArena(tsave4)
			t.keys[i] = k
			t.used[i] = 1
			t.n++
			return
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			tsave5 := runtime.CurrentArena()
			_ = tsave5
			runtime.SetCurrentArena(t.a)
			tmpGrow := t.vals[i]
			_ = tmpGrow
			growStrings(&tmpGrow, []byte(v))
			t.vals[i] = tmpGrow
			runtime.SetCurrentArena(tsave5)
			return
		}
		i = (i + 1) & t.mask
	}
}

type strIntTab struct {
	keys [][]byte
	vals []int32
	used []uint8
	mask int32
	n    int32
	a    *runtime.Arena
}

func newStrIntTab(a *runtime.Arena) (t strIntTab) {
	t.a = a
	t.alloc(strsTabCap)
	return t
}

func (t *strIntTab) alloc(n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strIntTab).alloc called on nil"))
	}
	tsave6 := runtime.CurrentArena()
	_ = tsave6
	runtime.SetCurrentArena(t.a)
	t.keys = make([][]byte, n)
	t.vals = make([]int32, n)
	t.used = make([]uint8, n)
	runtime.SetCurrentArena(tsave6)
	t.mask = n - 1
	t.n = 0
}

func (t *strIntTab) grow() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strIntTab).grow called on nil"))
	}
	oldKeys := t.keys
	_ = oldKeys
	oldVals := t.vals
	_ = oldVals
	oldUsed := t.used
	_ = oldUsed
	oldLen := int32(int32(len(oldKeys)))
	_ = oldLen
	t.alloc(oldLen * 2)
	for i := int32(0); i < oldLen; i++ {
		if oldUsed[i] == 1 {
			t.set([]byte(oldKeys[i]), oldVals[i])
		}
	}
}

func (t *strIntTab) set(k []byte, v int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strIntTab).set called on nil"))
	}
	if (t.n+1)*4 >= int32(int32(len(t.keys)))*3 {
		t.grow()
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

func (t *strIntTab) find(k []byte) (v int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strIntTab).find called on nil"))
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			return 0
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			return t.vals[i]
		}
		i = (i + 1) & t.mask
	}
	panic("moxie: unreachable")
}

func (t *strIntTab) del(k []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strIntTab).del called on nil"))
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			return
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			break
		}
		i = (i + 1) & t.mask
	}
	t.used[i] = 0
	t.keys[i] = moxierun.Lit("")
	t.vals[i] = 0
	t.n--
	j := (i + 1) & t.mask
	_ = j
	for t.used[j] != 0 {
		k2 := []byte(t.keys[j])
		_ = k2
		v2 := t.vals[j]
		_ = v2
		t.used[j] = 0
		t.keys[j] = moxierun.Lit("")
		t.vals[j] = 0
		t.n--
		t.set([]byte(k2), v2)
		j = (j + 1) & t.mask
	}
}

func (t *strIntTab) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*strIntTab).len called on nil"))
	}
	return t.n
}

func newFactTab() (t factTab) {
	a := runtime.RootArena()
	_ = a
	t.keys = unsafe.Slice((*[]byte)(runtime.ArenaAlloc(a, uintptr(factTabCap)*unsafe.Sizeof(moxierun.Lit("")))), factTabCap)
	t.vals = unsafe.Slice((**TypeFact)(runtime.ArenaAlloc(a, uintptr(factTabCap)*unsafe.Sizeof((*TypeFact)(nil)))), factTabCap)
	t.used = unsafe.Slice((*uint8)(runtime.ArenaAlloc(a, uintptr(factTabCap))), factTabCap)
	t.mask = factTabCap - 1
	return t
}

func factHash(k []byte) (h uint32) {
	h = 2166136261
	for i := int32(0); i < int32(int32(len(k))); i++ {
		h = h ^ uint32(k[i])
		h = h * 16777619
	}
	return h
}

func (t *factTab) set(k []byte, v *TypeFact) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*factTab).set called on nil"))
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

func (t *factTab) find(k []byte) (v *TypeFact) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*factTab).find called on nil"))
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			return nil
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			return t.vals[i]
		}
		i = (i + 1) & t.mask
	}
	panic("moxie: unreachable")
}

func (t *factTab) del(k []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*factTab).del called on nil"))
	}
	i := int32(factHash([]byte(k))) & t.mask
	_ = i
	for {
		if t.used[i] == 0 {
			return
		}
		if moxierun.BytesEqual([]byte(t.keys[i]), []byte(k)) {
			break
		}
		i = (i + 1) & t.mask
	}
	t.used[i] = 0
	t.keys[i] = moxierun.Lit("")
	t.vals[i] = nil
	t.n--
	j := (i + 1) & t.mask
	_ = j
	for t.used[j] != 0 {
		k2 := []byte(t.keys[j])
		_ = k2
		v2 := t.vals[j]
		_ = v2
		t.used[j] = 0
		t.keys[j] = moxierun.Lit("")
		t.vals[j] = nil
		t.n--
		t.set([]byte(k2), v2)
		j = (j + 1) & t.mask
	}
}

func (t *factTab) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*factTab).len called on nil"))
	}
	return t.n
}

func typeDBNew() (db *TypeDB) {
	db = &TypeDB{}
	db.arena = runtime.RootArena()
	db.facts = newFactTab()
	db.versions = newVerTab()
	db.pkgFacts = newStrsTab(db.arena)
	db.byHash = newStrsTab(db.arena)
	db.pkgIface = newStrsTab(db.arena)
	db.ifaceMethods = newStrsTab(db.arena)
	for i := int32(0); i < edgeKindCount; i++ {
		growStrsTabs(&db.fwd, newStrsTab(db.arena))
		growStrsTabs(&db.rev, newStrsTab(db.arena))
		growStrIntTabs(&db.cnt, newStrIntTab(db.arena))
	}
	return db
}

func typeDBKey(pkg []byte, name []byte) (k []byte) {
	return []byte(moxierun.ConcatN([][]byte{[]byte(pkg), moxierun.Lit("|"), []byte(name)}))
}

func typeDBDescKey(text []byte) (k []byte) {
	return []byte(moxierun.Concat(moxierun.Lit("desc:"), []byte(text)))
}

func typeDBCopy(db *TypeDB, v []byte) (out []byte) {
	if db == nil || int32(len(v)) == 0 || db.arena == nil {
		return []byte(v)
	}
	save := runtime.CurrentArena()
	_ = save
	runtime.SetCurrentArena(db.arena)
	b := make([]byte, int32(len(v)))
	_ = b
	for i := int32(0); i < int32(int32(len(v))); i++ {
		b[i] = v[i]
	}
	out = b
	runtime.SetCurrentArena(save)
	return []byte(out)
}

func typeDBOwnFact(db *TypeDB, f *TypeFact) {
	f.Key = []byte(typeDBCopy(db, []byte(f.Key)))
	f.Pkg = []byte(typeDBCopy(db, []byte(f.Pkg)))
	f.Name = []byte(typeDBCopy(db, []byte(f.Name)))
	f.Under = []byte(typeDBCopy(db, []byte(f.Under)))
	f.Sig = []byte(typeDBCopy(db, []byte(f.Sig)))
	f.Hash = []byte(typeDBCopy(db, []byte(f.Hash)))
	f.Version = []byte(typeDBCopy(db, []byte(f.Version)))
}

func typeDBStrAddUnique(xs [][]byte, v []byte) (out strlist) {
	for _, x := range xs {
		_ = x
		if moxierun.BytesEqual([]byte(x), []byte(v)) {
			return strlist(xs)
		}
	}
	out = strlist(xs)
	out.add([]byte(v))
	return out
}

func typeDBTrimLeft(s []byte) (out []byte) {
	i := int32(0)
	_ = i
	for i < int32(int32(len(s))) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\r') {
		i++
	}
	return []byte(s[i:])
}

func typeDBHash(s []byte) (h []byte) {
	var x uint64 = 14695981039346656037
	_ = x
	for i := int32(0); i < int32(int32(len(s))); i++ {
		x ^= uint64(s[i])
		x *= 1099511628211
	}
	return []byte(typeDBHex64(x))
}

func typeDBHex64(v uint64) (s []byte) {
	var hex = moxierun.Lit("0123456789abcdef")
	_ = hex
	b := make([]byte, 16)
	_ = b
	for i := int32(15); i >= 0; i-- {
		b[i] = hex[v&0xf]
		v >>= 4
	}
	return []byte(b)
}

func typeDBRecvName(r []byte) (s []byte) {
	r = []byte(typeDBTrimLeft([]byte(r)))
	if int32(len(r)) >= 2 && r[0] == '(' && r[int32(len(r))-1] == ')' {
		r = []byte(r[1 : int32(len(r))-1])
	}
	if int32(len(r)) > 0 && r[0] == '*' {
		r = []byte(r[1:])
	}
	return []byte(r)
}

func typeDBTypeRef(selfPkg []byte, text []byte) (k []byte) {
	text = []byte(typeDBTrimLeft([]byte(text)))
	if int32(len(text)) == 0 {
		return []byte(typeDBDescKey([]byte(text)))
	}
	base := []byte(text)
	_ = base
	for int32(len(base)) > 0 && (base[0] == '*' || base[0] == '[' || base[0] == ']' || base[0] == '(' || base[0] == ')') {
		base = []byte(base[1:])
	}
	dot := int32(-1)
	_ = dot
	for i := int32(0); i < int32(int32(len(base))); i++ {
		if base[i] == '.' {
			dot = i
			break
		}
	}
	if dot > 0 {
		return []byte(typeDBKey([]byte(base[:dot]), []byte(base[dot+1:])))
	}
	if !moxierun.BytesEqual([]byte(base), []byte(text)) || text[0] == '*' || text[0] == '[' {
		return []byte(typeDBDescKey([]byte(text)))
	}
	return []byte(typeDBKey([]byte(selfPkg), []byte(base)))
}

func typeDBEdgeAdd(db *TypeDB, kind int32, from []byte, to []byte) {
	if db == nil || kind < 0 || kind >= edgeKindCount || int32(len(from)) == 0 || int32(len(to)) == 0 {
		return
	}
	from = []byte(typeDBCopy(db, []byte(from)))
	to = []byte(typeDBCopy(db, []byte(to)))
	save := runtime.CurrentArena()
	_ = save
	if db.arena != nil {
		runtime.SetCurrentArena(db.arena)
	}
	db.fwd[kind].add([]byte(from), []byte(to))
	if kind != EdgeDeclares {
		db.rev[kind].add([]byte(to), []byte(from))
	}
	k := moxierun.ConcatN([][]byte{[]byte(from), moxierun.Lit("|"), []byte(to)})
	_ = k
	db.cnt[kind].set(k, db.cnt[kind].find(k)+1)
	runtime.SetCurrentArena(save)
}

func typeDBEdgeExists(db *TypeDB, kind int32, from []byte, to []byte) (ok bool) {
	if db == nil || kind < 0 || kind >= edgeKindCount {
		return false
	}
	for _, t := range db.fwd[kind].find([]byte(from)) {
		_ = t
		if moxierun.BytesEqual([]byte(t), []byte(to)) {
			return true
		}
	}
	return false
}

func typeDBEdgeCount(db *TypeDB, kind int32, from []byte) (n int32) {
	if db == nil || kind < 0 || kind >= edgeKindCount {
		return 0
	}
	return int32(int32(len(db.fwd[kind].find([]byte(from)))))
}

func typeDBEdgeCountTo(db *TypeDB, kind int32, to []byte) (n int32) {
	if db == nil || kind < 0 || kind >= edgeKindCount {
		return 0
	}
	return int32(int32(len(db.rev[kind].find([]byte(to)))))
}

func typeDBIndexFact(db *TypeDB, f *TypeFact) {
	if db == nil || f == nil {
		return
	}
	db.pkgFacts.add([]byte(f.Pkg), []byte(f.Key))
	if int32(len(f.Hash)) != 0 {
		db.byHash.add([]byte(f.Hash), []byte(f.Key))
	}
}

func typeDBRemoveStr(xs [][]byte, v []byte) (out [][]byte) {
	for i := int32(0); i < int32(int32(len(xs))); i++ {
		if moxierun.BytesEqual([]byte(xs[i]), []byte(v)) {
			out = make([][]byte, int32(len(xs))-1)
			j := int32(0)
			_ = j
			for a := int32(0); a < int32(int32(len(xs))); a++ {
				if moxierun.BytesEqual([]byte(xs[a]), []byte(v)) {
					continue
				}
				out[j] = xs[a]
				j++
			}
			return out
		}
	}
	return xs
}

func typeDBRemoveEdge(db *TypeDB, kind int32, from []byte, to []byte) {
	db.fwd[kind].set([]byte(from), typeDBRemoveStr(db.fwd[kind].find([]byte(from)), []byte(to)))
	if kind != EdgeDeclares {
		db.rev[kind].set([]byte(to), typeDBRemoveStr(db.rev[kind].find([]byte(to)), []byte(from)))
	}
	k := moxierun.ConcatN([][]byte{[]byte(from), moxierun.Lit("|"), []byte(to)})
	_ = k
	if c := db.cnt[kind].find(k); c > 1 {
		db.cnt[kind].set(k, c-1)
	} else {
		db.cnt[kind].del(k)
	}
}

func typeDBDeletePkg(db *TypeDB, pkg []byte) {
	save := runtime.CurrentArena()
	_ = save
	if db != nil && db.arena != nil {
		runtime.SetCurrentArena(db.arena)
	}
	typeDBDeletePkgInner(db, []byte(pkg))
	runtime.SetCurrentArena(save)
}

func typeDBDeletePkgInner(db *TypeDB, pkg []byte) {
	if db == nil {
		return
	}
	keys := db.pkgFacts.find([]byte(pkg))
	_ = keys
	for _, key := range keys {
		_ = key
		f := db.facts.find([]byte(key))
		_ = f
		if f != nil && int32(len(f.Hash)) != 0 {
			db.byHash.set([]byte(f.Hash), typeDBRemoveStr(db.byHash.find([]byte(f.Hash)), []byte(key)))
		}
		db.facts.del([]byte(key))
		for kind := int32(0); kind < edgeKindCount; kind++ {

			tos := db.fwd[kind].find([]byte(key))
			_ = tos
			for _, to := range tos {
				_ = to
				typeDBRemoveEdge(db, kind, []byte(key), []byte(to))
			}

			froms := db.rev[kind].find([]byte(key))
			_ = froms
			for _, from := range froms {
				_ = from
				typeDBRemoveEdge(db, kind, []byte(from), []byte(key))
			}
		}
	}
	db.pkgFacts.del([]byte(pkg))
	db.versions.del([]byte(pkg))
	db.pkgIface.del([]byte(pkg))
}

func typeDBLoadMxh(db *TypeDB, data []byte) (n int32) {
	save := runtime.CurrentArena()
	_ = save
	if db != nil && db.arena != nil {
		runtime.SetCurrentArena(db.arena)
	}
	n = typeDBLoadMxhInner(db, data)
	runtime.SetCurrentArena(save)
	return n
}

func typeDBLoadMxhInner(db *TypeDB, data []byte) (n int32) {
	if db == nil || int32(len(data)) == 0 {
		return 0
	}
	d := data
	_ = d
	ls, le, pos := mxhNextLine([]byte(d), 0)
	_ = ls
	_ = le
	_ = pos
	if !mxhHasPrefix([]byte(d), ls, le, moxierun.Lit("package ")) {
		return 0
	}
	ws, we := mxhNextWord([]byte(d), ls+8, le)
	_ = ws
	_ = we
	if ws == we {
		return 0
	}
	pkg := []byte(d[ws:we])
	_ = pkg
	ver := []byte(typeDBHash([]byte(d)))
	_ = ver
	db.versions.set([]byte(typeDBCopy(db, []byte(pkg))), []byte(typeDBCopy(db, []byte(ver))))
	pos = 0
	for pos < int32(int32(len(d))) {
		ls2, le2, next := mxhNextLine([]byte(d), pos)
		_ = ls2
		_ = le2
		_ = next
		pos = next
		switch {
		case mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("type ")):
			ns, ne := mxhNextWord([]byte(d), ls2+5, le2)
			if ns == ne {
				continue
			}
			name := []byte(d[ns:ne])
			f := &TypeFact{Key: []byte(typeDBKey([]byte(pkg), []byte(name))), Pkg: []byte(pkg), Name: []byte(name), Kind: moxierun.Lit("type"), Under: []byte(typeDBTrimLeft([]byte(d[ne:le2]))), Version: []byte(ver)}
			f.Hash = []byte(typeDBHash(moxierun.ConcatN([][]byte{[]byte(f.Kind), moxierun.Lit("|"), []byte(f.Under)})))
			typeDBOwnFact(db, f)
			db.facts.set([]byte(f.Key), f)
			typeDBIndexFact(db, f)
			n++
		case mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("alias ")):
			ns, ne := mxhNextWord([]byte(d), ls2+6, le2)
			if ns == ne {
				continue
			}
			name := []byte(d[ns:ne])
			f := &TypeFact{Key: []byte(typeDBKey([]byte(pkg), []byte(name))), Pkg: []byte(pkg), Name: []byte(name), Kind: moxierun.Lit("alias"), Under: []byte(typeDBTrimLeft([]byte(d[ne:le2]))), Version: []byte(ver)}
			f.Hash = []byte(typeDBHash(moxierun.ConcatN([][]byte{[]byte(f.Kind), moxierun.Lit("|"), []byte(f.Under)})))
			db.facts.set([]byte(f.Key), f)
			typeDBEdgeAdd(db, EdgeAlias, []byte(f.Key), []byte(typeDBTypeRef([]byte(pkg), []byte(f.Under))))
			n++
		case mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("iface ")):
			ns, ne := mxhNextWord([]byte(d), ls2+6, le2)
			if ns == ne {
				continue
			}
			name := []byte(d[ns:ne])
			f := &TypeFact{Key: []byte(typeDBKey([]byte(pkg), []byte(name))), Pkg: []byte(pkg), Name: []byte(name), Kind: moxierun.Lit("iface"), Sig: []byte(typeDBTrimLeft([]byte(d[ne:le2]))), Version: []byte(ver)}
			f.Hash = []byte(typeDBHash(moxierun.ConcatN([][]byte{[]byte(f.Kind), moxierun.Lit("|"), []byte(f.Sig)})))
			typeDBOwnFact(db, f)
			db.facts.set([]byte(f.Key), f)
			typeDBIndexFact(db, f)
			n++
		case mxhHasPrefix([]byte(d), ls2, le2, moxierun.Lit("method ")):
			rs, re := mxhNextWord([]byte(d), ls2+7, le2)
			if rs == re {
				continue
			}
			ms, me := mxhNextWord([]byte(d), re, le2)
			if ms == me {
				continue
			}
			recv := []byte(typeDBRecvName([]byte(d[rs:re])))
			mname := []byte(d[ms:me])
			tkey := []byte(typeDBKey([]byte(pkg), []byte(recv)))
			typeDBEdgeAdd(db, EdgeDeclares, []byte(tkey), []byte(mname))
			if db.facts.find([]byte(tkey)) == nil {
				f := &TypeFact{Key: []byte(tkey), Pkg: []byte(pkg), Name: []byte(recv), Kind: moxierun.Lit("methodrecv"), Version: []byte(ver)}
				_ = f
				f.Hash = []byte(typeDBHash(moxierun.ConcatN([][]byte{[]byte(f.Kind), moxierun.Lit("|"), []byte(recv)})))
				typeDBOwnFact(db, f)
				db.facts.set([]byte(tkey), f)
				typeDBIndexFact(db, f)
			}
			n++
		}
	}
	return n
}

func typeDBTypePkg(k []byte) (pkg []byte) {
	bar := int32(-1)
	_ = bar
	for i := int32(0); i < int32(int32(len(k))); i++ {
		if k[i] == '|' {
			bar = i
			break
		}
	}
	if bar < 0 {
		return moxierun.Lit("")
	}
	head := []byte(k[:bar])
	_ = head
	if !mxutil.HasPrefix([]byte(head), moxierun.Lit("desc:")) {
		return []byte(head)
	}
	colon := int32(-1)
	_ = colon
	for i := int32(int32(len(head))) - 1; i >= 5; i-- {
		if head[i] == ':' {
			colon = i
			break
		}
	}
	if colon < 0 || colon+1 >= int32(int32(len(head))) {
		return moxierun.Lit("")
	}
	return []byte(head[colon+1:])
}

func typeDBActualPkgsForMethod(db *TypeDB, method []byte) (pkgs [][]byte) {
	if db == nil || int32(len(method)) == 0 {
		return nil
	}
	for mi := int32(0); mi < int32(int32(len(db.ifaceMethods.keys))); mi++ {
		if db.ifaceMethods.used[mi] != 1 {
			continue
		}
		iface := []byte(db.ifaceMethods.keys[mi])
		_ = iface
		ms := db.ifaceMethods.vals[mi]
		_ = ms
		has := false
		_ = has
		for _, m := range ms {
			_ = m
			if moxierun.BytesEqual([]byte(m), []byte(method)) {
				has = true
				break
			}
		}
		if !has {
			continue
		}
		for _, tkey := range db.fwd[EdgeImplements].find([]byte(iface)) {
			_ = tkey
			p := []byte(typeDBTypePkg([]byte(tkey)))
			_ = p
			if int32(len(p)) != 0 {
				pkgs = typeDBStrAddUnique(pkgs, []byte(p))
			}
		}
	}
	return pkgs
}

func typeDBTypeKey(t types.Type) (k []byte) {
	if t == nil {
		return []byte(typeDBDescKey(moxierun.Lit("invalid")))
	}
	if n := types.AsNamed(t); n != nil {
		if n != nil && n.Obj != nil && n.Obj.Pkg != nil && int32(len(n.Obj.Pkg.Path)) != 0 {
			return []byte(typeDBKey([]byte(n.Obj.Pkg.Path), []byte(n.Obj.Name)))
		}
		if n != nil && n.Obj != nil {
			return []byte(typeDBDescKey(moxierun.Concat(moxierun.Lit("named:"), []byte(n.Obj.Name))))
		}
		return []byte(typeDBDescKey(moxierun.Lit("named:?")))
	}
	if p := types.AsPointer(t); p != nil {
		return []byte(typeDBDescKey(moxierun.Concat(moxierun.Lit("pointer:"), []byte(typeDBTypeKey(p.Base)))))
	}
	if s := types.AsSlice(t); s != nil {
		return []byte(typeDBDescKey(moxierun.Concat(moxierun.Lit("slice:"), []byte(typeDBTypeKey(s.Elem)))))
	}
	if b := types.AsBasic(t); b != nil {
		return []byte(typeDBDescKey(moxierun.Concat(moxierun.Lit("basic:"), []byte(b.Name))))
	}
	return []byte(typeDBDescKey(moxierun.Lit("other")))
}

func typeDBIfaceAddMethod(db *TypeDB, iface []byte, method []byte) {
	if int32(len(iface)) == 0 || int32(len(method)) == 0 {
		return
	}
	save := runtime.CurrentArena()
	_ = save
	if db.arena != nil {
		runtime.SetCurrentArena(db.arena)
	}
	iface = []byte(typeDBCopy(db, []byte(iface)))
	method = []byte(typeDBCopy(db, []byte(method)))
	db.ifaceMethods.add([]byte(iface), []byte(method))
	runtime.SetCurrentArena(save)
}

func typeDBRecordIface(db *TypeDB, iface types.Type, typeKey []byte, sitePkg []byte) {
	if db == nil || iface == nil {
		return
	}
	ik := []byte(typeDBTypeKey(iface))
	_ = ik
	if u := types.SafeUnderlying(iface); u != nil {
		if ci := types.AsTCInterface(u); ci != nil {
			for i := int32(0); i < ci.NumMethods(); i++ {
				if m := ci.Method(i); m != nil {
					typeDBIfaceAddMethod(db, []byte(ik), []byte(m.Name))
				}
			}
		}
	}
	typeDBAddConversion(db, []byte(ik), []byte(typeKey), []byte(sitePkg))
}

func typeDBAddConversion(db *TypeDB, iface []byte, typeKey []byte, sitePkg []byte) {
	iface = []byte(typeDBCopy(db, []byte(iface)))
	typeKey = []byte(typeDBCopy(db, []byte(typeKey)))
	sitePkg = []byte(typeDBCopy(db, []byte(sitePkg)))
	typeDBEdgeAdd(db, EdgeImplements, []byte(iface), []byte(typeKey))
	if int32(len(sitePkg)) != 0 {
		k := []byte(typeDBCopy(db, moxierun.ConcatN([][]byte{[]byte(iface), moxierun.Lit("|"), []byte(typeKey)})))
		_ = k
		save := runtime.CurrentArena()
		_ = save
		if db.arena != nil {
			runtime.SetCurrentArena(db.arena)
		}
		db.pkgIface.add([]byte(sitePkg), []byte(k))
		runtime.SetCurrentArena(save)
	}
}

func typeDBActualImpls(db *TypeDB, iface []byte) (ts [][]byte) {
	if db == nil {
		return nil
	}
	return db.fwd[EdgeImplements].find([]byte(iface))
}

func typeDBImplCount(db *TypeDB, iface []byte) (n int32) {
	return typeDBEdgeCount(db, EdgeImplements, []byte(iface))
}

func typeDBMethodsOf(db *TypeDB, pkg []byte, name []byte) (ms [][]byte) {
	if db == nil {
		return nil
	}
	return db.fwd[EdgeDeclares].find([]byte(typeDBKey([]byte(pkg), []byte(name))))
}

func typeDBCheck(db *TypeDB) (shared int32) {
	for kind := int32(0); kind < edgeKindCount; kind++ {
		if kind == EdgeDeclares {
			continue
		}
		for fi := int32(0); fi < int32(int32(len(db.fwd[kind].keys))); fi++ {
			if db.fwd[kind].used[fi] != 1 {
				continue
			}
			from := []byte(db.fwd[kind].keys[fi])
			_ = from
			for _, to := range db.fwd[kind].vals[fi] {
				_ = to
				ok := false
				_ = ok
				for _, f := range db.rev[kind].find([]byte(to)) {
					_ = f
					if moxierun.BytesEqual([]byte(f), []byte(from)) {
						ok = true
						break
					}
				}
				if !ok {
					moxierun.Fatal(moxierun.ConcatN([][]byte{moxierun.Lit("typedb: reverse edge missing for kind "), []byte(typeDBItoa(kind)), moxierun.Lit(" "), []byte(from), moxierun.Lit(" -> "), []byte(to)}))
				}
			}
		}
	}
	seen := newVerTab()
	_ = seen
	for si719 := int32(0); si719 < factTabCap; si719++ {
		if db.facts.used[si719] == 0 {
			continue
		}
		k := []byte(db.facts.keys[si719])
		_ = k
		f := db.facts.vals[si719]
		_ = f
		if !moxierun.BytesEqual([]byte(k), []byte(typeDBKey([]byte(f.Pkg), []byte(f.Name)))) {
			moxierun.Fatal(moxierun.Concat(moxierun.Lit("typedb: nominal key does not match its fact: "), []byte(k)))
		}

		prev := []byte(seen.find([]byte(f.Hash)))
		_ = prev
		if int32(len(prev)) != 0 && !moxierun.BytesEqual([]byte(prev), []byte(k)) {
			shared++
		} else {
			seen.set([]byte(f.Hash), []byte(k))
		}
	}
	return shared
}

func typeDBItoa(n int32) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	b := make([]byte, 12)
	_ = b
	i := int32(12)
	_ = i
	neg := n < 0
	_ = neg
	if neg {
		n = -n
	}
	for n > 0 && i > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg && i > 0 {
		i--
		b[i] = '-'
	}
	return []byte(moxierun.Reslice(b, int32(i), int32(len(b))))
}

func typeDBFactCount(db *TypeDB) (n int32) {
	if db == nil {
		return 0
	}
	return db.facts.len()
}

func typeDBMethodCount(db *TypeDB) (n int32) {
	if db == nil {
		return 0
	}
	seen := mxutil.StrTab{}
	_ = seen
	for di := int32(0); di < int32(int32(len(db.fwd[EdgeDeclares].keys))); di++ {
		if db.fwd[EdgeDeclares].used[di] != 1 {
			continue
		}
		for _, m := range db.fwd[EdgeDeclares].vals[di] {
			_ = m
			seen.Set([]byte(m), 1)
		}
	}
	return seen.Len()
}

func typeDBConvCount(db *TypeDB) (n int32) {
	if db == nil {
		return 0
	}
	return db.cnt[EdgeImplements].len()
}

func cmdTypeDB(fs [][]byte) {
	if int32(len(fs)) < 1 {
		mxutil.WriteStr(2, moxierun.Lit("usage: mxc typedb <file.mxh>...\n"))
		return
	}
	db := typeDBNew()
	_ = db
	for i := int32(0); i < int32(len(fs)); i++ {
		data, ok := mxutil.ReadFile([]byte(fs[i]))
		_ = data
		_ = ok
		if !ok {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("typedb: cannot read "), []byte(fs[i]), moxierun.Lit("\n")}))
			continue
		}
		typeDBLoadMxh(db, data)
	}
	shared := typeDBCheck(db)
	_ = shared
	mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("typedb: facts="), []byte(simpleItoa(typeDBFactCount(db))), moxierun.Lit(" methods="), []byte(simpleItoa(typeDBMethodCount(db))), moxierun.Lit(" versions="), []byte(simpleItoa(db.versions.len())), moxierun.Lit(" shared="), []byte(simpleItoa(shared)), moxierun.Lit("\n")}))

	delPkg := moxierun.Lit("")
	_ = delPkg
	for si811 := int32(0); si811 < factTabCap; si811++ {
		if db.facts.used[si811] == 0 {
			continue
		}
		f := db.facts.vals[si811]
		_ = f
		delPkg = []byte(f.Pkg)
		break
	}
	if int32(len(delPkg)) != 0 {
		typeDBDeletePkg(db, delPkg)
		typeDBCheck(db)
		mxutil.WriteStr(1, moxierun.ConcatN([][]byte{moxierun.Lit("typedb: after delete "), []byte(delPkg), moxierun.Lit(": facts="), []byte(simpleItoa(typeDBFactCount(db))), moxierun.Lit(" methods="), []byte(simpleItoa(typeDBMethodCount(db))), moxierun.Lit("\n")}))
	}
}

//mxtogo:generated stringer
func (v TypeFact) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v TypeDB) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v factTab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v verTab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v strsTab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v strIntTab) String() string {
	return string(moxierun.Render(v))
}
