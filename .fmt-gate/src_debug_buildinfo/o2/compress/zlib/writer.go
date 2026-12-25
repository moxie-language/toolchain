package zlib

import (
	"moxieout/compress/flate"
	"moxieout/encoding/binary"
	"moxieout/fmt"
	"moxieout/hash"
	"moxieout/hash/adler32"
	"moxieout/io"
	"moxieout/moxierun"
)

var NoCompression int32 = flate.NoCompression

var BestSpeed int32 = flate.BestSpeed

var BestCompression int32 = flate.BestCompression

var DefaultCompression int32 = flate.DefaultCompression

var HuffmanOnly int32 = flate.HuffmanOnly

type Writer struct {
	w           io.Writer
	level       int32
	dict        []byte
	compressor  *flate.Writer
	digest      hash.Hash32
	err         error
	scratch     []byte
	wroteHeader bool
}

func NewWriter(w io.Writer) (out *Writer) {
	z, _ := NewWriterLevelDict(w, DefaultCompression, nil)
	_ = z
	return z
}

func NewWriterLevel(w io.Writer, level int32) (out *Writer, werr error) {
	return NewWriterLevelDict(w, level, nil)
}

func NewWriterLevelDict(w io.Writer, level int32, dict []byte) (out *Writer, werr error) {
	if level < HuffmanOnly || level > BestCompression {
		return nil, fmt.Errorf(moxierun.Lit("zlib: invalid compression level: %d"), level)
	}
	z := &Writer{w: w, level: level, dict: dict, scratch: make([]byte, 4)}
	_ = z

	if err := z.startCompressor(); err != nil {
		return nil, err
	}
	return z, nil
}

func (z *Writer) startCompressor() (err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zlib.(*Writer).startCompressor called on nil"))
	}
	z.compressor, err = flate.NewWriterDict(z.w, z.level, z.dict)
	if err != nil {
		return err
	}
	z.digest = adler32.New()
	return nil
}

func (z *Writer) Reset(w io.Writer) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zlib.(*Writer).Reset called on nil"))
	}
	z.w = w

	if z.compressor != nil {
		z.compressor.Reset(w)
	} else {
		z.startCompressor()
	}
	if z.digest != nil {
		z.digest.Reset()
	}
	z.err = nil
	for __moxie_i := range z.scratch {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		z.scratch[i] = 0
	}
	z.wroteHeader = false
}

func (z *Writer) writeHeader() (err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zlib.(*Writer).writeHeader called on nil"))
	}
	z.wroteHeader = true

	z.scratch[0] = 0x78

	switch z.level {
	case -2, 0, 1:
		z.scratch[1] = 0 << 6
	case 2, 3, 4, 5:
		z.scratch[1] = 1 << 6
	case 6, -1:
		z.scratch[1] = 2 << 6
	case 7, 8, 9:
		z.scratch[1] = 3 << 6
	default:
		moxierun.Fatal(moxierun.Lit("unreachable"))
	}
	if !moxierun.BytesEqual(z.dict, nil) {
		z.scratch[1] |= 1 << 5
	}
	z.scratch[1] += uint8(31 - func() uint16 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint16(moxierun.Reslice(z.scratch, int32(0), int32(2)))
	}()%31)
	if _, err = z.w.Write(moxierun.Reslice(z.scratch, int32(0), int32(2))); err != nil {
		return err
	}
	if !moxierun.BytesEqual(z.dict, nil) {
		func() {
			__moxie_recv := binary.BigEndian()
			_ = __moxie_recv
			__moxie_recv.PutUint32At(z.scratch, 0, adler32.Checksum(z.dict))
		}()
		if _, err = z.w.Write(moxierun.Reslice(z.scratch, int32(0), int32(4))); err != nil {
			return err
		}
	}
	if z.compressor == nil {

		z.compressor, err = flate.NewWriterDict(z.w, z.level, z.dict)
		if err != nil {
			return err
		}
		z.digest = adler32.New()
	}
	return nil
}

func (z *Writer) Write(p []byte) (n int32, err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zlib.(*Writer).Write called on nil"))
	}
	if !z.wroteHeader {
		z.err = z.writeHeader()
	}
	if z.err != nil {
		return 0, z.err
	}
	if int32(len(p)) == 0 {
		return 0, nil
	}
	n, err = z.compressor.Write(p)
	if err != nil {
		z.err = err
		return n, err
	}
	z.digest.Write(p)
	return n, err
}

func (z *Writer) Flush() (err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zlib.(*Writer).Flush called on nil"))
	}
	if !z.wroteHeader {
		z.err = z.writeHeader()
	}
	if z.err != nil {
		return z.err
	}
	z.err = z.compressor.Flush()
	return z.err
}

func (z *Writer) Close() (err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zlib.(*Writer).Close called on nil"))
	}
	if !z.wroteHeader {
		z.err = z.writeHeader()
	}
	if z.err != nil {
		return z.err
	}
	z.err = z.compressor.Close()
	if z.err != nil {
		return z.err
	}
	checksum := z.digest.Sum32()
	_ = checksum
	func() {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(z.scratch, 0, checksum)
	}()
	_, z.err = z.w.Write(moxierun.Reslice(z.scratch, int32(0), int32(4)))
	return z.err
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}
