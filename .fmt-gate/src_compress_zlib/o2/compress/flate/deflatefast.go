package flate

import (
	"moxieout/math"
	"moxieout/moxierun"
)

var tableBits int32 = 14

var tableSize int32 = 1 << tableBits

var tableMask uint32 = uint32(tableSize - 1)

var tableShift int32 = 32 - tableBits

var bufferReset int32 = math.MaxInt32 - maxStoreBlockSize*2

func load32(b []byte, i int32) (v uint32) {
	return uint32(b[i]) | uint32(b[i+1])<<8 | uint32(b[i+2])<<16 | uint32(b[i+3])<<24
}

func load64(b []byte, i int32) (v uint64) {
	return uint64(b[i]) | uint64(b[i+1])<<8 | uint64(b[i+2])<<16 | uint64(b[i+3])<<24 | uint64(b[i+4])<<32 | uint64(b[i+5])<<40 | uint64(b[i+6])<<48 | uint64(b[i+7])<<56
}

func hash(u uint32) (h uint32) { return (u * 0x1e35a7bd) >> tableShift }

var inputMargin int32 = 16 - 1

var minNonLiteralBlockSize int32 = 1 + 1 + inputMargin

type tableEntry struct {
	val    uint32
	offset int32
}

type deflateFast struct {
	table []tableEntry
	prev  []byte
	cur   int32
}

func newDeflateFast() (e *deflateFast) {
	return &deflateFast{cur: maxStoreBlockSize}
}

func (e *deflateFast) ensureBuffers() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*deflateFast).ensureBuffers called on nil"))
	}
	if moxierun.BytesEqual(e.prev, nil) {
		e.prev = make([]byte, 0, maxStoreBlockSize)
	}
	if e.table == nil {
		e.table = make([]tableEntry, tableSize)
	}
}

func (e *deflateFast) encode(dst []token, src []byte) (out []token) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*deflateFast).encode called on nil"))
	}
	e.ensureBuffers()

	if e.cur >= bufferReset {
		e.shiftOffsets()
	}

	if int32(len(src)) < minNonLiteralBlockSize {
		e.cur += maxStoreBlockSize
		e.prev = moxierun.Resize(e.prev, 0)
		return emitLiteral(dst, src)
	}

	sLimit := int32(int32(len(src)) - inputMargin)
	_ = sLimit

	nextEmit := int32(0)
	_ = nextEmit
	s := int32(0)
	_ = s
	cv := load32(src, s)
	_ = cv
	nextHash := hash(cv)
	_ = nextHash

	var skip int32
	_ = skip
	var nextS int32
	_ = nextS
	var candidate tableEntry
	_ = candidate
	var bytesBetweenHashLookups int32
	_ = bytesBetweenHashLookups
	var now uint32
	_ = now
	var offset int32
	_ = offset
	var t int32
	_ = t
	var l int32
	_ = l
	var x uint64
	_ = x
	var prevHash uint32
	_ = prevHash
	var currHash uint32
	_ = currHash
	for {

		skip = int32(32)
		nextS = s
		for {
			s = nextS
			bytesBetweenHashLookups = skip >> 5
			nextS = s + bytesBetweenHashLookups
			skip += bytesBetweenHashLookups
			if nextS > sLimit {
				goto emitRemainder
			}
			candidate = e.table[nextHash&tableMask]
			now = load32(src, nextS)
			e.table[nextHash&tableMask] = tableEntry{offset: s + e.cur, val: cv}
			nextHash = hash(now)
			offset = s - (candidate.offset - e.cur)
			if offset > maxMatchOffset || cv != candidate.val {

				cv = now
				continue
			}
			break
		}

		dst = emitLiteral(dst, moxierun.Reslice(src, int32(nextEmit), int32(s)))

		for {

			s += 4
			t = candidate.offset - e.cur + 4
			l = e.matchLen(s, t, src)

			dst = moxierun.Push(dst, matchToken(uint32(l+4-baseMatchLength), uint32(s-t-baseMatchOffset)))
			s += l
			nextEmit = s
			if s >= sLimit {
				goto emitRemainder
			}

			x = load64(src, s-1)
			prevHash = hash(uint32(x))
			e.table[prevHash&tableMask] = tableEntry{offset: e.cur + s - 1, val: uint32(x)}
			x >>= 8
			currHash = hash(uint32(x))
			candidate = e.table[currHash&tableMask]
			e.table[currHash&tableMask] = tableEntry{offset: e.cur + s, val: uint32(x)}
			offset = s - (candidate.offset - e.cur)
			if offset > maxMatchOffset || uint32(x) != candidate.val {
				cv = uint32(x >> 8)
				nextHash = hash(cv)
				s++
				break
			}
		}
	}
emitRemainder:
	if int32(nextEmit) < int32(len(src)) {
		dst = emitLiteral(dst, moxierun.Reslice(src, int32(nextEmit), int32(len(src))))
	}
	e.cur += int32(int32(len(src)))
	e.prev = moxierun.Resize(e.prev, int32(len(src)))
	copy(e.prev, src)
	return dst
}

func emitLiteral(dst []token, lit []byte) (out []token) {
	for _, v := range lit {
		_ = v
		dst = moxierun.Push(dst, literalToken(uint32(v)))
	}
	return dst
}

func (e *deflateFast) matchLen(s int32, t int32, src []byte) (matched int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*deflateFast).matchLen called on nil"))
	}
	s1 := int32(s) + maxMatchLength - 4
	_ = s1
	if s1 > int32(len(src)) {
		s1 = int32(len(src))
	}

	if t >= 0 {
		mt := moxierun.Reslice(src, int32(t), int32(len(src)))
		_ = mt
		cur := moxierun.Reslice(src, int32(s), int32(s1))
		_ = cur
		mt = moxierun.Resize(mt, int32(len(cur)))

		for __moxie_i := range cur {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			if cur[i] != mt[i] {
				return int32(i)
			}
		}
		return int32(int32(len(cur)))
	}

	tp := int32(int32(len(e.prev))) + t
	_ = tp
	if tp < 0 {
		return 0
	}

	a := moxierun.Reslice(src, int32(s), int32(s1))
	_ = a
	b := moxierun.Reslice(e.prev, int32(tp), int32(len(e.prev)))
	_ = b
	if int32(len(b)) > int32(len(a)) {
		b = moxierun.Resize(b, int32(len(a)))
	}
	a = moxierun.Resize(a, int32(len(b)))
	for __moxie_i := range b {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if a[i] != b[i] {
			return int32(i)
		}
	}

	n := int32(int32(len(b)))
	_ = n
	if int32(s+n) == s1 {
		return n
	}

	a = moxierun.Reslice(src, int32(s+n), int32(s1))
	b = moxierun.Reslice(src, int32(0), int32(int32(len(a))))
	for __moxie_i := range a {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if a[i] != b[i] {
			return int32(i) + n
		}
	}
	return int32(int32(len(a))) + n
}

func (e *deflateFast) reset() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*deflateFast).reset called on nil"))
	}
	e.prev = moxierun.Resize(e.prev, 0)

	e.cur += maxMatchOffset

	if e.cur >= bufferReset {
		e.shiftOffsets()
	}
}

func (e *deflateFast) shiftOffsets() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: flate.(*deflateFast).shiftOffsets called on nil"))
	}
	if int32(len(e.prev)) == 0 {

		clear(e.table)
		e.cur = maxMatchOffset + 1
		return
	}

	var v int32
	_ = v
	for __moxie_i := range e.table {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		v = e.table[i].offset - e.cur + maxMatchOffset + 1
		if v < 0 {

			v = 0
		}
		e.table[i].offset = v
	}
	e.cur = maxMatchOffset + 1
}

//mxtogo:generated stringer
func (v tableEntry) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v deflateFast) String() string {
	return string(moxierun.Render(v))
}
