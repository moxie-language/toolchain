package zstd

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type window struct {
	size int32
	data []byte
	off  int32
}

func (w *window) reset(size int32) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*window).reset called on nil"))
	}
	b := moxierun.Resize(w.data, 0)
	_ = b
	if int32(cap(b)) < size {
		b = make([]byte, 0, size)
	}
	w.data = b
	w.off = 0
	w.size = size
}

func (w *window) len() (n uint32) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*window).len called on nil"))
	}
	return uint32(int32(len(w.data)))
}

func (w *window) save(buf []byte) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*window).save called on nil"))
	}
	if w.size == 0 {
		return
	}
	if int32(len(buf)) == 0 {
		return
	}
	if int32(len(buf)) >= w.size {
		var from int32 = int32(len(buf)) - w.size
		_ = from
		w.data = moxierun.Push(moxierun.Resize(w.data, 0), moxierun.Reslice(buf, int32(from), int32(len(buf)))...)
		w.off = 0
		return
	}

	free := w.size - int32(len(w.data))
	_ = free
	if free == 0 {
		n := mxutil.CopyAt(w.data, w.off, buf)
		_ = n
		if n == int32(len(buf)) {
			w.off += n
		} else {
			w.off = mxutil.CopyFrom(w.data, buf, n)
		}
	} else {
		if free >= int32(len(buf)) {
			w.data = moxierun.Push(w.data, buf...)
		} else {
			w.data = moxierun.Push(w.data, moxierun.Reslice(buf, int32(0), int32(free))...)
			w.off = mxutil.CopyFrom(w.data, buf, free)
		}
	}
}

func (w *window) appendTo(buf []byte, from uint32, to uint32) (out []byte) {
	if w == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*window).appendTo called on nil"))
	}
	dataLen := uint32(int32(len(w.data)))
	_ = dataLen
	from += uint32(w.off)
	to += uint32(w.off)
	wrap := false
	_ = wrap
	if from > dataLen {
		from -= dataLen
		wrap = !wrap
	}
	if to > dataLen {
		to -= dataLen
		wrap = !wrap
	}
	if wrap {
		buf = moxierun.Push(buf, moxierun.Reslice(w.data, int32(from), int32(len(w.data)))...)
		return []byte(moxierun.Push(buf, moxierun.Reslice(w.data, int32(0), int32(to))...))
	} else {
		return []byte(moxierun.Push(buf, moxierun.Reslice(w.data, int32(from), int32(to))...))
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v window) String() string {
	return string(moxierun.Render(v))
}
