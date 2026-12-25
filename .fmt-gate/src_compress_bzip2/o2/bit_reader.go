package bzip2

import (
	"moxieout/bufio"
	"moxieout/io"
	"moxieout/moxierun"
)

type bitReader struct {
	r    io.ByteReader
	n    uint64
	bits uint32
	err  error
}

func newBitReader(r io.Reader) (br bitReader) {
	byter, ok := r.(io.ByteReader)
	_ = byter
	_ = ok
	if !ok {
		byter = bufio.NewReader(r)
	}
	return bitReader{r: byter}
}

func (br *bitReader) ReadBits64(bits uint32) (n uint64) {
	if br == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bzip2.(*bitReader).ReadBits64 called on nil"))
	}

	var b byte
	_ = b
	var err error
	_ = err
	for bits > br.bits {
		b, err = br.r.ReadByte()
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		if err != nil {
			br.err = err
			return 0
		}
		br.n <<= 8
		br.n |= uint64(b)
		br.bits += 8
	}

	n = (br.n >> (br.bits - bits)) & ((1 << bits) - 1)
	br.bits -= bits
	return
}

func (br *bitReader) ReadBits(bits uint32) (n int32) {
	if br == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bzip2.(*bitReader).ReadBits called on nil"))
	}
	n64 := br.ReadBits64(bits)
	_ = n64
	return int32(n64)
}

func (br *bitReader) ReadBit() (b bool) {
	if br == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bzip2.(*bitReader).ReadBit called on nil"))
	}
	n := br.ReadBits(1)
	_ = n
	return n != 0
}

func (br *bitReader) Err() (err error) {
	if br == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: bzip2.(*bitReader).Err called on nil"))
	}
	return br.err
}

//mxtogo:generated stringer
func (v bitReader) String() string {
	return string(moxierun.Render(v))
}
