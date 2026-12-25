package idna

import "moxieout/moxierun"

type valueRange struct {
	value uint16
	lo    byte
	hi    byte
}

type sparseBlocks struct {
	values []valueRange
	offset []uint16
}

func _idnaSparse() (out sparseBlocks) {

	v := _idnaSparseValues()
	_ = v
	o := _idnaSparseOffset()
	_ = o
	return sparseBlocks{values: moxierun.Reslice(v, int32(0), int32(len(v))), offset: moxierun.Reslice(o, int32(0), int32(len(o)))}
}

func _trie() (out *idnaTrie) { return &idnaTrie{} }

func (t *sparseBlocks) lookup(n uint32, b byte) (out uint16) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: idna.(*sparseBlocks).lookup called on nil"))
	}
	offset := t.offset[n]
	_ = offset
	header := t.values[offset]
	_ = header
	lo := offset + 1
	_ = lo
	hi := lo + uint16(header.lo)
	_ = hi
	for lo < hi {
		m := lo + (hi-lo)/2
		_ = m
		r := t.values[m]
		_ = r
		if r.lo <= b && b <= r.hi {
			return r.value + uint16(b-r.lo)*header.value
		}
		if b < r.lo {
			hi = m
		} else {
			lo = m + 1
		}
	}
	return 0
}
//mxtogo:generated stringer
func (v valueRange) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v sparseBlocks) String() string {
	return string(moxierun.Render(v))
}
