package trace

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/math"
	"moxieout/moxierun"

	"moxieout/internal/trace/tracev2"
	"moxieout/internal/trace/version"
)

type timedEventArgs []uint64

type baseEvent struct {
	typ  tracev2.EventType
	time Time
	args timedEventArgs
}

func (e *baseEvent) extra(v version.Version) (out []uint64) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*baseEvent).extra called on nil"))
	}
	switch v {
	case version.Go122:
		return moxierun.Reslice(e.args, int32(int32(len(tracev2.Specs()[e.typ].Args))-1), int32(len(e.args)))
	}
	moxierun.Fatal(fmt.Sprintf(moxierun.Lit("unsupported version: go 1.%d"), v))
	panic("moxie: unreachable")
}

type evTable struct {
	sync
	strings        dataTable[stringID, string]
	stacks         dataTable[stackID, stack]
	pcs            map[uint64]frame
	extraStrings   [][]byte
	extraStringIDs map[string]extraStringID
	nextExtra      extraStringID
	expBatches     map[tracev2.Experiment][]ExperimentalBatch
}

func (t *evTable) addExtraString(s []byte) (eid extraStringID) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*evTable).addExtraString called on nil"))
	}
	if int32(len(s)) == 0 {
		return 0
	}
	if t.extraStringIDs == nil {
		t.extraStringIDs = map[string]extraStringID{}
	}
	if xid, ok := t.extraStringIDs[string(s)]; ok {
		return xid
	}
	t.nextExtra++
	nid := t.nextExtra
	_ = nid
	t.extraStrings = moxierun.Push(t.extraStrings, s)
	t.extraStringIDs[string(s)] = nid
	return nid
}

func (t *evTable) getExtraString(id extraStringID) (out []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*evTable).getExtraString called on nil"))
	}
	if id == 0 {
		return moxierun.Lit("")
	}
	return []byte(t.extraStrings[id-1])
}

type dataTable[EI ~uint64, E any] struct {
	present []uint8
	dense   []E
	sparse  map[EI]E
}

func (d *dataTable[EI, E]) insert(id EI, data E) (err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*dataTable[EI, E]).insert called on nil"))
	}
	if d.sparse == nil {
		d.sparse = map[EI]E{}
	}
	if existing, ok := d.get(id); ok {

		return fmt.Errorf(moxierun.Lit("multiple entries with the same ID: id=%d"), uint64(id))
	}
	d.sparse[id] = data
	return nil
}

func (d *dataTable[EI, E]) compactify() {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*dataTable[EI, E]).compactify called on nil"))
	}
	if d.sparse == nil || int32(len(d.dense)) != 0 {

		return
	}

	maxID := EI(0)
	_ = maxID
	minID := ^EI(0)
	_ = minID
	for _, id := range moxierun.SortedKeys(d.sparse) {
		_ = id
		if id > maxID {
			maxID = id
		}
		if id < minID {
			minID = id
		}
	}

	if uint64(maxID) >= uint64(math.MaxInt) {

		return
	}

	if int32(maxID-minID) > max(int32(len(d.sparse)), 2*int32(len(d.sparse))) {
		return
	}
	if int32(minID) > int32(len(d.sparse)) {
		return
	}
	size := int32(maxID) + 1
	_ = size
	d.present = make([]uint8, (size+7)/8)
	d.dense = make([]E, size)
	for _, id := range moxierun.SortedKeys(d.sparse) {
		_ = id
		data := d.sparse[id]
		_ = data
		d.dense[id] = data
		d.present[id/8] |= uint8(1) << (id % 8)
	}

	d.sparse = nil
}

func (d *dataTable[EI, E]) get(id EI) (val E, okay bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*dataTable[EI, E]).get called on nil"))
	}
	var zero E
	_ = zero
	if moxierun.Equal(id, 0) {
		return moxierun.Clone(zero), true
	}
	if uint64(id) < uint64(int32(len(d.dense))) {
		if d.present[id/8]&(uint8(1)<<(id%8)) != 0 {
			return moxierun.Clone(d.dense[id]), true
		}
	} else if d.sparse != nil {
		if data, ok := d.sparse[id]; ok {
			return moxierun.Clone(data), true
		}
	}
	return moxierun.Clone(zero), false
}

func (d *dataTable[EI, E]) forEach(yield func(EI, E) bool) (out bool) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*dataTable[EI, E]).forEach called on nil"))
	}
	for __moxie_i, value := range d.dense {
		_ = __moxie_i
		_ = value
		var id int32 = int32(__moxie_i)
		_ = id
		if d.present[id/8]&(uint8(1)<<(id%8)) == 0 {
			continue
		}
		if !yield(EI(id), value) {
			return false
		}
	}
	if d.sparse == nil {
		return true
	}
	for _, id := range moxierun.SortedKeys(d.sparse) {
		_ = id
		value := d.sparse[id]
		_ = value
		if !yield(id, value) {
			return false
		}
	}

	return true
}

func (d *dataTable[EI, E]) mustGet(id EI) (val E) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*dataTable[EI, E]).mustGet called on nil"))
	}
	data, ok := d.get(id)
	_ = data
	_ = ok
	if !ok {
		moxierun.Fatal(fmt.Sprintf(moxierun.Lit("expected id %d in table"), uint64(id)))
	}
	return data
}

type frequency float64

func (f frequency) mul(t timestamp) (out Time) {
	return Time(float64(t) * float64(f))
}

type stringID uint64

type extraStringID uint64

type stackID uint64

type cpuSample struct {
	schedCtx
	time  Time
	stack stackID
}

func (s *cpuSample) asEvent(table *evTable) (out Event) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*cpuSample).asEvent called on nil"))
	}

	e := Event{table: table, ctx: s.schedCtx, base: baseEvent{typ: tracev2.EvCPUSample, time: s.time}}
	_ = e
	e.base.args[0] = uint64(s.stack)
	return e
}

type stack struct {
	pcs []uint64
}

func (s stack) String() (out string) {
	var sb bytes.Buffer
	_ = sb
	for _, fr := range s.pcs {
		_ = fr
		fmt.Fprintf(&sb, moxierun.Lit("\t%#v\n"), fr)
	}
	return string(sb.String())
}

type frame struct {
	pc     uint64
	funcID stringID
	fileID stringID
	line   uint64
}

//mxtogo:generated stringer
func (v baseEvent) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v evTable) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v cpuSample) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v frame) String() string {
	return string(moxierun.Render(v))
}
