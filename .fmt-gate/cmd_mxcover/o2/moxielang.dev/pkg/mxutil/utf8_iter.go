package mxutil

import "moxieout/moxierun"

type RuneIter struct {
	src   []byte
	pos   int32
	start int32
	r     rune
	size  int32
}

func Iter(s []byte) (it RuneIter) { return RuneIter{src: s} }

func (it *RuneIter) Next() (ok bool) {
	if it == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*RuneIter).Next called on nil"))
	}
	if it.pos >= int32(int32(len(it.src))) {
		return false
	}
	it.start = it.pos
	r, sz := DecodeRune(moxierun.Reslice(it.src, int32(it.pos), int32(len(it.src))))
	_ = r
	_ = sz
	it.r = r
	it.size = int32(sz)
	return true
}

func (it *RuneIter) Rune() (r rune) {
	if it == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*RuneIter).Rune called on nil"))
	}
	return it.r
}

func (it *RuneIter) Advance() {
	if it == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*RuneIter).Advance called on nil"))
	}
	it.pos += it.size
}

func (it *RuneIter) Pos() (pos int32) {
	if it == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*RuneIter).Pos called on nil"))
	}
	return it.start
}

func (it *RuneIter) Size() (size int32) {
	if it == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: mxutil.(*RuneIter).Size called on nil"))
	}
	return it.size
}
//mxtogo:generated stringer
func (v RuneIter) String() string {
	return string(moxierun.Render(v))
}
