package zstd

import (
	"moxieout/math/bits"
	"moxieout/moxierun"
)

type bitReader struct {
	r    *Reader
	data []byte
	off  uint32
	bits uint32
	cnt  uint32
}

func (r *Reader) makeBitReader(data []byte, off int32) (br bitReader) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).makeBitReader called on nil"))
	}
	return bitReader{r: r, data: data, off: uint32(off)}
}

func (br *bitReader) moreBits() (rerr error) {
	if br == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*bitReader).moreBits called on nil"))
	}

	var c byte
	_ = c
	for br.cnt < 16 {
		if br.off >= uint32(int32(len(br.data))) {
			return br.r.makeEOFError(int32(br.off))
		}
		c = br.data[br.off]
		br.off++
		br.bits |= uint32(c) << br.cnt
		br.cnt += 8
	}
	return nil
}

func (br *bitReader) val(b uint8) (v uint32) {
	if br == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*bitReader).val called on nil"))
	}
	r := br.bits & ((1 << b) - 1)
	_ = r
	br.bits >>= b
	br.cnt -= uint32(b)
	return r
}

func (br *bitReader) backup() {
	if br == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*bitReader).backup called on nil"))
	}
	for br.cnt >= 8 {
		br.off--
		br.cnt -= 8
	}
}

func (br *bitReader) makeError(msg []byte) (rerr error) {
	if br == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*bitReader).makeError called on nil"))
	}
	return br.r.makeError(int32(br.off), msg)
}

type reverseBitReader struct {
	r     *Reader
	data  []byte
	off   uint32
	start uint32
	bits  uint32
	cnt   uint32
}

func (r *Reader) makeReverseBitReader(data []byte, off int32, start int32) (br reverseBitReader, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*Reader).makeReverseBitReader called on nil"))
	}
	streamStart := data[off]
	_ = streamStart
	if streamStart == 0 {
		return moxierun.Clone(reverseBitReader{}), r.makeError(off, moxierun.Lit("zero byte at reverse bit stream start"))
	}
	rbr := reverseBitReader{r: r, data: data, off: uint32(off), start: uint32(start), bits: uint32(streamStart), cnt: uint32(7 - bits.LeadingZeros8(streamStart))}
	_ = rbr
	return moxierun.Clone(rbr), nil
}

func (rbr *reverseBitReader) val(b uint8) (out uint32, rerr error) {
	if rbr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*reverseBitReader).val called on nil"))
	}
	if !rbr.fetch(b) {
		return 0, rbr.r.makeEOFError(int32(rbr.off))
	}
	rbr.cnt -= uint32(b)
	v := (rbr.bits >> rbr.cnt) & ((1 << b) - 1)
	_ = v
	return v, nil
}

func (rbr *reverseBitReader) fetch(b uint8) (okay bool) {
	if rbr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*reverseBitReader).fetch called on nil"))
	}

	var c byte
	_ = c
	for rbr.cnt < uint32(b) {
		if rbr.off <= rbr.start {
			return false
		}
		rbr.off--
		c = rbr.data[rbr.off]
		rbr.bits <<= 8
		rbr.bits |= uint32(c)
		rbr.cnt += 8
	}
	return true
}

func (rbr *reverseBitReader) makeError(msg []byte) (rerr error) {
	if rbr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zstd.(*reverseBitReader).makeError called on nil"))
	}
	return rbr.r.makeError(int32(rbr.off), msg)
}

//mxtogo:generated stringer
func (v bitReader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v reverseBitReader) String() string {
	return string(moxierun.Render(v))
}
