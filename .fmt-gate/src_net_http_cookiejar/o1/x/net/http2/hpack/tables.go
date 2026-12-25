package hpack

import (
	"moxieout/fmt"
	"moxieout/moxierun"
)

type headerFieldTable struct {
	ents        []HeaderField
	evictCount  uint64
	byName      map[string]uint64
	byNameValue *moxierun.Map[pairNameValue, uint64]
}

type pairNameValue struct {
	name  []byte
	value []byte
}

func (t *headerFieldTable) init() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*headerFieldTable).init called on nil"))
	}
	t.byName = map[string]uint64{}
	t.byNameValue = moxierun.MapLit[pairNameValue, uint64]()
}

func (t *headerFieldTable) len() (out int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*headerFieldTable).len called on nil"))
	}
	return int32(len(t.ents))
}

func (t *headerFieldTable) addEntry(f HeaderField) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*headerFieldTable).addEntry called on nil"))
	}
	id := uint64(t.len()) + t.evictCount + 1
	_ = id
	t.byName[string(f.Name)] = id
	t.byNameValue.Set(pairNameValue{f.Name, f.Value}, id)
	t.ents = moxierun.Push(t.ents, f)
}

func (t *headerFieldTable) evictOldest(n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*headerFieldTable).evictOldest called on nil"))
	}
	if n > t.len() {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("evictOldest(%v) on table with %v entries"), n, t.len()))
	}

	var f HeaderField
	_ = f
	var id uint64
	_ = id
	for k := int32(0); k < n; k++ {
		f = t.ents[k]
		id = t.evictCount + uint64(k) + 1
		if t.byName[string(f.Name)] == id {
			delete(t.byName, string(f.Name))
		}
		if p := (pairNameValue{f.Name, f.Value}); t.byNameValue.Get(p) == id {
			t.byNameValue.Delete(p)
		}
	}
	for k := int32(0); k+n < t.len(); k++ {
		t.ents[k] = t.ents[k+n]
	}
	for k := t.len() - n; k < t.len(); k++ {
		t.ents[k] = HeaderField{}
	}
	t.ents = moxierun.Resize(t.ents, t.len()-n)
	if t.evictCount+uint64(n) < t.evictCount {
		moxierun.Fatal(moxierun.Lit("evictCount overflow"))
	}
	t.evictCount += uint64(n)
}

func (t *headerFieldTable) search(f HeaderField) (i uint64, nameValueMatch bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*headerFieldTable).search called on nil"))
	}
	if !f.Sensitive {
		if id := t.byNameValue.Get(pairNameValue{f.Name, f.Value}); id != 0 {
			return t.idToIndex(id), true
		}
	}
	if id := t.byName[string(f.Name)]; id != 0 {
		return t.idToIndex(id), false
	}
	return 0, false
}

func (t *headerFieldTable) idToIndex(id uint64) (out uint64) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hpack.(*headerFieldTable).idToIndex called on nil"))
	}
	if id <= t.evictCount {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("id (%v) <= evictCount (%v)"), id, t.evictCount))
	}
	k := id - t.evictCount - 1
	_ = k
	if t != initStaticTable() {
		return uint64(t.len()) - k
	}
	return k + 1
}

var huffmanCodesTbl []uint32

var huffmanCodeLenTbl []uint8

func _huffmanCodes() (r []uint32) { return huffmanCodesTbl }

func _huffmanCodeLen() (r []uint8) { return huffmanCodeLenTbl }

//mxtogo:generated stringer
func (v headerFieldTable) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v pairNameValue) String() string {
	return string(moxierun.Render(v))
}
