package norm

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

var maxNonStarters int32 = 30

var maxBufferSize int32 = maxNonStarters + 2

var maxNFCExpansion int32 = 3

var maxNFKCExpansion int32 = 18

var maxByteBufferSize = utf8.UTFMax * maxBufferSize

type ssState int32

const (
	ssSuccess ssState = 0

	ssStarter = ssState(1)

	ssOverflow = ssState(2)
)

type streamSafe uint8

func (ss streamSafe) first(p Properties) {
	ss = streamSafe(p.nTrailingNonStarters())
}

func (ss streamSafe) next(p Properties) (out ssState) {
	if ss > streamSafe(maxNonStarters) {
		moxierun.Fatal(moxierun.Lit("streamSafe was not reset"))
	}
	n := p.nLeadingNonStarters()
	_ = n
	if ss += streamSafe(n); ss > streamSafe(maxNonStarters) {
		ss = 0
		return ssOverflow
	}

	if n == 0 {
		ss = streamSafe(p.nTrailingNonStarters())
		return ssStarter
	}
	return ssSuccess
}

func (ss streamSafe) backwards(p Properties) (out ssState) {
	if ss > streamSafe(maxNonStarters) {
		moxierun.Fatal(moxierun.Lit("streamSafe was not reset"))
	}
	c := ss + streamSafe(p.nTrailingNonStarters())
	_ = c
	if c > streamSafe(maxNonStarters) {
		return ssOverflow
	}
	ss = c
	if p.nLeadingNonStarters() == 0 {
		return ssStarter
	}
	return ssSuccess
}

func (ss streamSafe) isMax() (out bool) {
	return ss == streamSafe(maxNonStarters)
}

var GraphemeJoiner = moxierun.Lit("\u034F")

type reorderBuffer struct {
	rune     []Properties
	byte     []byte
	nbyte    uint8
	ss       streamSafe
	nrune    int32
	f        formInfo
	src      input
	nsrc     int32
	tmpBytes input
	out      []byte
	flushF   flushFunc
}

func (rb *reorderBuffer) allocBuffers() {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).allocBuffers called on nil"))
	}
	rb.rune = make([]Properties, maxBufferSize)
	rb.byte = make([]byte, maxByteBufferSize)
}

func (rb *reorderBuffer) init(f Form, src []byte) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).init called on nil"))
	}
	rb.allocBuffers()
	rb.f = *initFormTable()[f]
	rb.src.setBytes(src)
	rb.nsrc = int32(len(src))
	rb.ss = 0
}

func (rb *reorderBuffer) initString(f Form, src []byte) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).initString called on nil"))
	}
	rb.allocBuffers()
	rb.f = *initFormTable()[f]
	rb.src.setString(src)
	rb.nsrc = int32(len(src))
	rb.ss = 0
}

type flushFunc interface {
	flush(rb *reorderBuffer) bool
}

type plainFlush struct {
	f func(rb *reorderBuffer) bool
}

func (p *plainFlush) flush(rb *reorderBuffer) (out bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*plainFlush).flush called on nil"))
	}
	return p.f(rb)
}

func (rb *reorderBuffer) setFlusher(out []byte, f flushFunc) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).setFlusher called on nil"))
	}
	rb.out = out
	rb.flushF = f
}

func (rb *reorderBuffer) reset() {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).reset called on nil"))
	}
	rb.nrune = 0
	rb.nbyte = 0
}

func (rb *reorderBuffer) doFlush() (out bool) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).doFlush called on nil"))
	}
	if rb.f.composing {
		rb.compose()
	}
	res := rb.flushF.flush(rb)
	_ = res
	rb.reset()
	return res
}

func appendFlush(rb *reorderBuffer) (res bool) {
	for i := int32(0); i < rb.nrune; i++ {
		start := rb.rune[i].pos
		_ = start
		end := start + rb.rune[i].size
		_ = end
		rb.out = moxierun.Push(rb.out, moxierun.Reslice(rb.byte, int32(start), int32(end))...)
	}
	return true
}

func (rb *reorderBuffer) flush(out []byte) (res []byte) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).flush called on nil"))
	}
	for i := int32(0); i < rb.nrune; i++ {
		start := rb.rune[i].pos
		_ = start
		end := start + rb.rune[i].size
		_ = end
		out = moxierun.Push(out, moxierun.Reslice(rb.byte, int32(start), int32(end))...)
	}
	rb.reset()
	return []byte(out)
}

func (rb *reorderBuffer) flushCopy(buf []byte) (out int32) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).flushCopy called on nil"))
	}
	var p int32 = 0
	_ = p
	for i := int32(0); i < rb.nrune; i++ {
		runep := rb.rune[i]
		_ = runep
		p += mxutil.CopyAt(buf, p, moxierun.Reslice(rb.byte, int32(runep.pos), int32(runep.pos+runep.size)))
	}
	rb.reset()
	return p
}

func (rb *reorderBuffer) insertOrdered(info Properties) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).insertOrdered called on nil"))
	}
	n := rb.nrune
	_ = n

	cc := info.ccc
	_ = cc
	if cc > 0 {

		for ; n > 0; n-- {
			if rb.rune[n-1].ccc <= cc {
				break
			}
			rb.rune[n] = rb.rune[n-1]
		}
	}
	rb.nrune += 1
	pos := uint8(rb.nbyte)
	_ = pos
	rb.nbyte += uint8(utf8.UTFMax)
	info.pos = pos
	rb.rune[n] = info
}

type insertErr int32

const (
	iSuccess  insertErr = -0
	iShortDst           = insertErr(-1)
	iShortSrc           = insertErr(-2)
)

func (rb *reorderBuffer) insertFlush(src input, i int32, info Properties) (out insertErr) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).insertFlush called on nil"))
	}
	if r := src.hangul(i); r != 0 {
		rb.decomposeHangul(r)
		return iSuccess
	}
	if info.hasDecomposition() {
		return rb.insertDecomposed(info.Decomposition())
	}
	rb.insertSingle(src, i, info)
	return iSuccess
}

func (rb *reorderBuffer) insertUnsafe(src input, i int32, info Properties) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).insertUnsafe called on nil"))
	}
	if r := src.hangul(i); r != 0 {
		rb.decomposeHangul(r)
	}
	if info.hasDecomposition() {

		rb.insertDecomposed(info.Decomposition())
	} else {
		rb.insertSingle(src, i, info)
	}
}

func (rb *reorderBuffer) insertDecomposed(dcomp []byte) (out insertErr) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).insertDecomposed called on nil"))
	}
	rb.tmpBytes.setBytes(dcomp)

	for i := int32(0); i < int32(len(dcomp)); {
		info := rb.f.info(rb.tmpBytes, i)
		_ = info
		if info.BoundaryBefore() && rb.nrune > 0 && !rb.doFlush() {
			return iShortDst
		}
		i += mxutil.CopyAt(rb.byte, int32(rb.nbyte), moxierun.Reslice(dcomp, int32(i), int32(i+int32(info.size))))
		rb.insertOrdered(info)
	}
	return iSuccess
}

func (rb *reorderBuffer) insertSingle(src input, i int32, info Properties) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).insertSingle called on nil"))
	}
	src.copySliceAt(rb.byte, int32(rb.nbyte), i, i+int32(info.size))
	rb.insertOrdered(info)
}

func (rb *reorderBuffer) insertCGJ() {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).insertCGJ called on nil"))
	}
	rb.insertSingle(input{str: GraphemeJoiner}, 0, Properties{size: uint8(int32(len(GraphemeJoiner)))})
}

func (rb *reorderBuffer) appendRune(r rune) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).appendRune called on nil"))
	}
	bn := rb.nbyte
	_ = bn
	sz := utf8.EncodeRuneAt(rb.byte, int32(bn), rune(r))
	_ = sz
	rb.nbyte += uint8(utf8.UTFMax)
	rb.rune[rb.nrune] = Properties{pos: bn, size: uint8(sz)}
	rb.nrune++
}

func (rb *reorderBuffer) assignRune(pos int32, r rune) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).assignRune called on nil"))
	}
	bn := rb.rune[pos].pos
	_ = bn
	sz := utf8.EncodeRuneAt(rb.byte, int32(bn), rune(r))
	_ = sz
	rb.rune[pos] = Properties{pos: bn, size: uint8(sz)}
}

func (rb *reorderBuffer) runeAt(n int32) (out rune) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).runeAt called on nil"))
	}
	inf := rb.rune[n]
	_ = inf
	r, _ := utf8.DecodeRune(moxierun.Reslice(rb.byte, int32(inf.pos), int32(inf.pos+inf.size)))
	_ = r
	return r
}

func (rb *reorderBuffer) bytesAt(n int32) (out []byte) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).bytesAt called on nil"))
	}
	inf := rb.rune[n]
	_ = inf
	return []byte(moxierun.Reslice(rb.byte, int32(inf.pos), int32(int32(inf.pos)+int32(inf.size))))
}

var hangulBase int32 = 0xAC00

var hangulBase0 byte = 0xEA

var hangulBase1 byte = 0xB0

var hangulBase2 int32 = 0x80

var jamoLVTCount int32 = 19 * 21 * 28

var hangulEnd int32 = hangulBase + jamoLVTCount

var hangulEnd0 byte = 0xED

var hangulEnd1 byte = 0x9E

var hangulEnd2 byte = 0xA4

var jamoLBase int32 = 0x1100

var jamoLBase0 byte = 0xE1

var jamoLBase1 byte = 0x84

var jamoLEnd int32 = 0x1113

var jamoVBase int32 = 0x1161

var jamoVEnd int32 = 0x1176

var jamoTBase int32 = 0x11A7

var jamoTEnd int32 = 0x11C3

var jamoTCount int32 = 28

var jamoVCount int32 = 21

var jamoVTCount int32 = 21 * 28

var hangulUTF8Size int32 = 3

func isHangul(b []byte) (out bool) {
	if int32(len(b)) < hangulUTF8Size {
		return false
	}
	b0 := b[0]
	_ = b0
	if b0 < hangulBase0 {
		return false
	}
	b1 := b[1]
	_ = b1
	switch {
	case b0 == hangulBase0:
		return b1 >= hangulBase1
	case b0 < hangulEnd0:
		return true
	case b0 > hangulEnd0:
		return false
	case b1 < hangulEnd1:
		return true
	}
	return b1 == hangulEnd1 && b[2] < hangulEnd2
}

func isHangulString(b []byte) (out bool) {
	if int32(len(b)) < hangulUTF8Size {
		return false
	}
	b0 := b[0]
	_ = b0
	if b0 < hangulBase0 {
		return false
	}
	b1 := b[1]
	_ = b1
	switch {
	case b0 == hangulBase0:
		return b1 >= hangulBase1
	case b0 < hangulEnd0:
		return true
	case b0 > hangulEnd0:
		return false
	case b1 < hangulEnd1:
		return true
	}
	return b1 == hangulEnd1 && b[2] < hangulEnd2
}

func isJamoVT(b []byte) (out bool) {

	return b[0] == jamoLBase0 && (b[1]&0xFC) == jamoLBase1
}

func isHangulWithoutJamoT(b []byte) (out bool) {
	c, _ := utf8.DecodeRune(b)
	_ = c
	c -= hangulBase
	return c < jamoLVTCount && c%jamoTCount == 0
}

func decomposeHangul(buf []byte, r rune) (out int32) {
	var JamoUTF8Len int32 = 3
	_ = JamoUTF8Len
	r -= hangulBase
	x := r % jamoTCount
	_ = x
	r /= jamoTCount
	utf8.EncodeRune(buf, jamoLBase+r/jamoVCount)
	utf8.EncodeRune(moxierun.Reslice(buf, int32(JamoUTF8Len), int32(len(buf))), jamoVBase+r%jamoVCount)
	if x != 0 {
		utf8.EncodeRune(moxierun.Reslice(buf, int32(2*JamoUTF8Len), int32(len(buf))), jamoTBase+x)
		return 3 * JamoUTF8Len
	}
	return 2 * JamoUTF8Len
}

func (rb *reorderBuffer) decomposeHangul(r rune) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).decomposeHangul called on nil"))
	}
	r -= hangulBase
	x := r % jamoTCount
	_ = x
	r /= jamoTCount
	rb.appendRune(jamoLBase + r/jamoVCount)
	rb.appendRune(jamoVBase + r%jamoVCount)
	if x != 0 {
		rb.appendRune(jamoTBase + x)
	}
}

func (rb *reorderBuffer) combineHangul(s int32, i int32, k int32) {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).combineHangul called on nil"))
	}
	bn := rb.nrune
	_ = bn

	var cccB uint8
	_ = cccB
	var cccC uint8
	_ = cccC
	var l rune
	_ = l
	var v rune
	_ = v
	for ; i < bn; i++ {
		cccB = rb.rune[k-1].ccc
		cccC = rb.rune[i].ccc
		if cccB == 0 {
			s = k - 1
		}
		if s != k-1 && cccB >= cccC {

			rb.rune[k] = rb.rune[i]
			k++
		} else {
			l = rb.runeAt(s)
			v = rb.runeAt(i)
			switch {
			case jamoLBase <= l && l < jamoLEnd && jamoVBase <= v && v < jamoVEnd:

				rb.assignRune(s, hangulBase+(l-jamoLBase)*jamoVTCount+(v-jamoVBase)*jamoTCount)
			case hangulBase <= l && l < hangulEnd && jamoTBase < v && v < jamoTEnd && ((l-hangulBase)%jamoTCount) == 0:

				rb.assignRune(s, l+v-jamoTBase)
			default:
				rb.rune[k] = rb.rune[i]
				k++
			}
		}
	}
	rb.nrune = k
}

func (rb *reorderBuffer) compose() {
	if rb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: norm.(*reorderBuffer).compose called on nil"))
	}

	if !recompMapDone.done {
		recompMapDone.done = true
		initRecompMap()
	}

	bn := rb.nrune
	_ = bn
	if bn == 0 {
		return
	}
	var k int32 = 1
	_ = k

	var ii Properties
	_ = ii
	var cccB uint8
	_ = cccB
	var cccC uint8
	_ = cccC
	var blocked bool
	_ = blocked
	var combined rune
	_ = combined
	for s, i := int32(0), int32(1); i < bn; i++ {
		if isJamoVT(rb.bytesAt(i)) {

			rb.combineHangul(s, i, k)
			return
		}
		ii = rb.rune[i]

		if ii.combinesBackward() {
			cccB = rb.rune[k-1].ccc
			cccC = ii.ccc
			blocked = false
			if cccB == 0 {
				s = k - 1
			} else {
				blocked = s != k-1 && cccB >= cccC
			}
			if !blocked {
				combined = combine(rb.runeAt(s), rb.runeAt(i))
				if combined != 0 {
					rb.assignRune(s, combined)
					continue
				}
			}
		}
		rb.rune[k] = rb.rune[i]
		k++
	}
	rb.nrune = k
}

//mxtogo:generated stringer
func (v reorderBuffer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v plainFlush) String() string {
	return string(moxierun.Render(v))
}
