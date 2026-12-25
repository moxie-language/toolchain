package trace

import (
	"moxieout/cmp"
	"moxieout/encoding/binary"
	"moxieout/fmt"
	"moxieout/moxierun"

	"moxieout/internal/trace/tracev2"
)

type batchCursor struct {
	m       ThreadID
	lastTs  Time
	idx     int32
	dataOff int32
	ev      baseEvent
}

func (b *batchCursor) nextEvent(batches []batch, freq frequency) (ok bool, rerr error) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*batchCursor).nextEvent called on nil"))
	}

	for b.idx < int32(len(batches)) && int32(len(batches[b.idx].data)) == b.dataOff {
		b.idx++
		b.dataOff = 0
		b.lastTs = 0
	}

	if b.idx == int32(len(batches)) {
		return false, nil
	}

	if b.lastTs == 0 {
		b.lastTs = freq.mul(batches[b.idx].time)
	}

	n, tsdiff, err := readTimedBaseEvent(moxierun.Reslice(batches[b.idx].data, int32(b.dataOff), int32(len(batches[b.idx].data))), &b.ev)
	_ = n
	_ = tsdiff
	_ = err
	if err != nil {
		return false, err
	}

	b.ev.time = freq.mul(tsdiff) + b.lastTs

	b.lastTs = b.ev.time

	b.dataOff += n
	return true, nil
}

func (b *batchCursor) compare(a *batchCursor) (out int32) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: trace.(*batchCursor).compare called on nil"))
	}
	return cmp.Compare(b.ev.time, a.ev.time)
}

func readTimedBaseEvent(b []byte, e *baseEvent) (out int32, tstamp timestamp, rerr error) {

	typ := tracev2.EventType(b[0])
	_ = typ
	specs := tracev2.Specs()
	_ = specs
	if int32(typ) >= int32(len(specs)) {
		return 0, 0, fmt.Errorf(moxierun.Lit("found invalid event type: %v"), typ)
	}
	e.typ = typ

	spec := &specs[typ]
	_ = spec
	if int32(len(spec.Args)) == 0 || !spec.IsTimedEvent {
		return 0, 0, fmt.Errorf(moxierun.Lit("found event without a timestamp: type=%v"), typ)
	}
	var n int32 = 1
	_ = n

	tsv, nread := binary.Uvarint(moxierun.Reslice(b, int32(n), int32(len(b))))
	_ = tsv
	_ = nread
	if nread <= 0 {
		return 0, 0, fmt.Errorf(moxierun.Lit("found invalid uvarint for timestamp"))
	}
	n += nread

	for i := int32(0); i < int32(len(spec.Args))-1; i++ {
		arg, nread2 := binary.Uvarint(moxierun.Reslice(b, int32(n), int32(len(b))))
		_ = arg
		_ = nread2
		if nread2 <= 0 {
			return 0, 0, fmt.Errorf(moxierun.Lit("found invalid uvarint"))
		}
		e.args[i] = arg
		n += nread2
	}
	return n, timestamp(tsv), nil
}

func heapInsert(heap []*batchCursor, bc *batchCursor) (out []*batchCursor) {

	heap = moxierun.Push(heap, bc)

	heapSiftUp(heap, int32(len(heap))-1)
	return heap
}

func heapUpdate(heap []*batchCursor, i int32) {

	if heapSiftUp(heap, i) != i {
		return
	}

	heapSiftDown(heap, i)
}

func heapRemove(heap []*batchCursor, i int32) (out []*batchCursor) {

	for i > 0 {
		heap[(i-1)/2], heap[i] = heap[i], heap[(i-1)/2]
		i = (i - 1) / 2
	}

	heap[0], heap[int32(len(heap))-1] = heap[int32(len(heap))-1], heap[0]
	heap = moxierun.Resize(heap, int32(len(heap))-1)

	heapSiftDown(heap, 0)
	return heap
}

func heapSiftUp(heap []*batchCursor, i int32) (out int32) {
	for i > 0 && heap[(i-1)/2].ev.time > heap[i].ev.time {
		heap[(i-1)/2], heap[i] = heap[i], heap[(i-1)/2]
		i = (i - 1) / 2
	}
	return i
}

func heapSiftDown(heap []*batchCursor, i int32) (out int32) {
	for {
		m := min3(heap, i, 2*i+1, 2*i+2)
		_ = m
		if m == i {

			break
		}
		heap[i], heap[m] = heap[m], heap[i]
		i = m
	}
	return i
}

func min3(b []*batchCursor, i0 int32, i1 int32, i2 int32) (out int32) {
	minIdx := i0
	_ = minIdx
	minT := maxTime
	_ = minT
	if i0 < int32(len(b)) {
		minT = b[i0].ev.time
	}
	if i1 < int32(len(b)) {
		if t := b[i1].ev.time; t < minT {
			minT = t
			minIdx = i1
		}
	}
	if i2 < int32(len(b)) {
		if t := b[i2].ev.time; t < minT {
			minT = t
			minIdx = i2
		}
	}
	return minIdx
}

//mxtogo:generated stringer
func (v batchCursor) String() string {
	return string(moxierun.Render(v))
}
