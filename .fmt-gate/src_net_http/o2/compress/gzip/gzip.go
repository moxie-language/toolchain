package gzip

import (
	"moxieout/compress/flate"
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/hash/crc32"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/time"
)

var NoCompression int32 = flate.NoCompression

var BestSpeed int32 = flate.BestSpeed

var BestCompression int32 = flate.BestCompression

var DefaultCompression int32 = flate.DefaultCompression

var HuffmanOnly int32 = flate.HuffmanOnly

var gzipHeaderLen int32 = 10

type Writer struct {
	Header
	w           io.Writer
	level       int32
	wroteHeader bool
	closed      bool
	buf         []byte
	compressor  *flate.Writer
	digest      uint32
	size        uint32
	err         error
	cc          *crc32.CRC32
}

func NewWriter(w io.Writer) (out *Writer) {
	z, _ := NewWriterLevel(w, DefaultCompression)
	_ = z
	return z
}

func NewWriterLevel(w io.Writer, level int32) (out *Writer, werr error) {
	if level < HuffmanOnly || level > BestCompression {
		return nil, fmt.Errorf(moxierun.Lit("gzip: invalid compression level: %d"), level)
	}
	z := &Writer{}
	_ = z
	z.init(w, level)
	return z, nil
}

func (z *Writer) init(w io.Writer, level int32) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Writer).init called on nil"))
	}
	compressor := z.compressor
	_ = compressor
	if compressor != nil {
		compressor.Reset(w)
	}
	cc := z.cc
	_ = cc
	if cc == nil {
		cc = crc32.NewCRC32()
	}
	*z = Writer{Header: Header{OS: 255}, w: w, level: level, compressor: compressor, cc: cc, buf: make([]byte, gzipHeaderLen)}

	if compressor == nil {
		z.compressor, _ = flate.NewWriter(w, level)
	}
}

func (z *Writer) Reset(w io.Writer) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Writer).Reset called on nil"))
	}
	z.init(w, z.level)
}

func (z *Writer) writeBytes(b []byte) (werr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Writer).writeBytes called on nil"))
	}
	if int32(len(b)) > 0xffff {
		return errors.New(moxierun.Lit("gzip.Write: Extra data is too large"))
	}
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint16At(z.buf, 0, uint16(int32(len(b))))
	}()
	_, err := z.w.Write(moxierun.Reslice(z.buf, int32(0), int32(2)))
	_ = err
	if err != nil {
		return err
	}
	_, err = z.w.Write(b)
	return err
}

func (z *Writer) writeString(s []byte) (err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Writer).writeString called on nil"))
	}

	needconv := false
	_ = needconv
	for _, v := range s {
		_ = v
		if v == 0 || v > 0xff {
			return errors.New(moxierun.Lit("gzip.Write: non-Latin-1 header string"))
		}
		if v > 0x7f {
			needconv = true
		}
	}
	if needconv {
		b := make([]byte, 0, int32(len(s)))
		_ = b
		for _, v := range s {
			_ = v
			b = moxierun.Push(b, byte(v))
		}
		_, err = z.w.Write(b)
	} else {
		_, err = z.w.Write(s)
	}
	if err != nil {
		return err
	}

	z.buf[0] = 0
	_, err = z.w.Write(moxierun.Reslice(z.buf, int32(0), int32(1)))
	return err
}

func (z *Writer) Write(p []byte) (n int32, rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Writer).Write called on nil"))
	}
	if z.err != nil {
		return 0, z.err
	}

	if !z.wroteHeader {
		z.wroteHeader = true
		for __moxie_i := range z.buf {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			z.buf[i] = 0
		}
		z.buf[0] = gzipID1
		z.buf[1] = gzipID2
		z.buf[2] = gzipDeflate
		if !moxierun.BytesEqual(z.Extra, nil) {
			z.buf[3] |= 0x04
		}
		if int32(len(z.Name)) != 0 {
			z.buf[3] |= 0x08
		}
		if int32(len(z.Comment)) != 0 {
			z.buf[3] |= 0x10
		}
		if z.ModTime.After(time.Unix(0, 0)) {
			func() {
				__moxie_recv := binary.LittleEndian()
				_ = __moxie_recv
				__moxie_recv.PutUint32At(z.buf, 4, uint32(z.ModTime.Unix()))
			}()
		}
		if z.level == BestCompression {
			z.buf[8] = 2
		} else if z.level == BestSpeed {
			z.buf[8] = 4
		}
		z.buf[9] = z.OS
		_, z.err = z.w.Write(moxierun.Reslice(z.buf, int32(0), int32(10)))
		if z.err != nil {
			return 0, z.err
		}
		if !moxierun.BytesEqual(z.Extra, nil) {
			z.err = z.writeBytes(z.Extra)
			if z.err != nil {
				return 0, z.err
			}
		}
		if int32(len(z.Name)) != 0 {
			z.err = z.writeString(z.Name)
			if z.err != nil {
				return 0, z.err
			}
		}
		if int32(len(z.Comment)) != 0 {
			z.err = z.writeString(z.Comment)
			if z.err != nil {
				return 0, z.err
			}
		}
		if z.compressor == nil {
			z.compressor, _ = flate.NewWriter(z.w, z.level)
		}
	}
	z.size += uint32(int32(len(p)))
	z.digest = z.cc.Update(z.digest, z.cc.IEEETable(), p)
	n, z.err = z.compressor.Write(p)
	return n, z.err
}

func (z *Writer) Flush() (err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Writer).Flush called on nil"))
	}
	if z.err != nil {
		return z.err
	}
	if z.closed {
		return nil
	}
	if !z.wroteHeader {
		z.Write(nil)
		if z.err != nil {
			return z.err
		}
	}
	z.err = z.compressor.Flush()
	return z.err
}

func (z *Writer) Close() (err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Writer).Close called on nil"))
	}
	if z.err != nil {
		return z.err
	}
	if z.closed {
		return nil
	}
	z.closed = true
	if !z.wroteHeader {
		z.Write(nil)
		if z.err != nil {
			return z.err
		}
	}
	z.err = z.compressor.Close()
	if z.err != nil {
		return z.err
	}
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(z.buf, 0, z.digest)
	}()
	func() {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		__moxie_recv.PutUint32At(z.buf, 4, z.size)
	}()
	_, z.err = z.w.Write(moxierun.Reslice(z.buf, int32(0), int32(8)))
	return z.err
}

//mxtogo:generated stringer
func (v Writer) String() string {
	return string(moxierun.Render(v))
}
