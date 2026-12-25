package gzip

import (
	"moxieout/bufio"
	"moxieout/compress/flate"
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/hash/crc32"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/time"
)

var gzipID1 byte = 0x1f

var gzipID2 byte = 0x8b

var gzipDeflate byte = 8

var flagText byte = 1 << 0

var flagHdrCrc byte = 1 << 1

var flagExtra byte = 1 << 2

var flagName byte = 1 << 3

var flagComment byte = 1 << 4

var headerBufSize int32 = 512

func noEOF(err error) (rerr error) {
	if err == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return err
}

type Header struct {
	Comment []byte
	Extra   []byte
	ModTime time.Time
	Name    []byte
	OS      byte
}

type Reader struct {
	Header
	r            flate.Reader
	decompressor io.ReadCloser
	digest       uint32
	size         uint32
	buf          []byte
	err          error
	multistream  bool
	cc           *crc32.CRC32
}

func NewReader(r io.Reader) (out *Reader, werr error) {
	z := &Reader{cc: crc32.NewCRC32()}
	_ = z
	if err := z.Reset(r); err != nil {
		return nil, err
	}
	return z, nil
}

func (z *Reader) Reset(r io.Reader) (rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Reader).Reset called on nil"))
	}
	cc := z.cc
	_ = cc
	if cc == nil {
		cc = crc32.NewCRC32()
	}
	buf := z.buf
	_ = buf
	if int32(len(buf)) < headerBufSize {
		buf = make([]byte, headerBufSize)
	}
	*z = Reader{decompressor: z.decompressor, multistream: true, cc: cc, buf: buf}

	z.r = bufio.NewReader(r)
	z.Header, z.err = z.readHeader()
	return z.err
}

func (z *Reader) Multistream(ok bool) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Reader).Multistream called on nil"))
	}
	z.multistream = ok
}

func (z *Reader) readIntoBuf(n int32) (b []byte, err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Reader).readIntoBuf called on nil"))
	}
	b = make([]byte, n)
	_, err = io.ReadFull(z.r, b)
	return []byte(b), err
}

func (z *Reader) readString() (out []byte, rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Reader).readString called on nil"))
	}

	var err error
	_ = err
	var s []rune
	_ = s
	needConv := false
	_ = needConv
	for i := int32(0); ; i++ {
		if i >= int32(len(z.buf)) {
			return nil, ErrHeader
		}
		z.buf[i], err = z.r.ReadByte()
		if err != nil {
			return nil, err
		}
		if z.buf[i] > 0x7f {
			needConv = true
		}
		if z.buf[i] == 0 {

			z.digest = z.cc.Update(z.digest, z.cc.IEEETable(), moxierun.Reslice(z.buf, int32(0), int32(i+1)))

			if needConv {
				s = make([]rune, 0, i)
				for _, v := range moxierun.Reslice(z.buf, int32(0), int32(i)) {
					_ = v
					s = moxierun.Push(s, rune(v))
				}
				return []byte([]byte(string(s))), nil
			}
			return []byte(moxierun.Push([]byte(nil), moxierun.Reslice(z.buf, int32(0), int32(i))...)), nil
		}
	}
	panic("moxie: unreachable")
}

func (z *Reader) readHeader() (hdr Header, err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Reader).readHeader called on nil"))
	}

	head := make([]byte, 10)
	_ = head
	if _, err = io.ReadFull(z.r, head); err != nil {

		return moxierun.Clone(hdr), err
	}
	for i := int32(0); i < 10; i++ {
		z.buf[i] = head[i]
	}
	if z.buf[0] != gzipID1 || z.buf[1] != gzipID2 || z.buf[2] != gzipDeflate {
		return moxierun.Clone(hdr), ErrHeader
	}
	flg := z.buf[3]
	_ = flg
	if t := int64(func() uint32 {
		__moxie_recv := binary.LittleEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(moxierun.Reslice(z.buf, int32(4), int32(8)))
	}()); t > 0 {

		hdr.ModTime = time.Unix(t, 0)
	}

	hdr.OS = z.buf[9]
	z.digest = z.cc.ChecksumIEEE(moxierun.Reslice(z.buf, int32(0), int32(10)))
	if flg&flagExtra != 0 {
		lenB, lenErr := z.readIntoBuf(2)
		_ = lenB
		_ = lenErr
		if lenErr != nil {
			return moxierun.Clone(hdr), noEOF(lenErr)
		}
		z.digest = z.cc.Update(z.digest, z.cc.IEEETable(), lenB)
		dataLen := int32(func() uint16 {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint16(lenB)
		}())
		_ = dataLen
		data := make([]byte, dataLen)
		_ = data
		if _, err = io.ReadFull(z.r, data); err != nil {
			return moxierun.Clone(hdr), noEOF(err)
		}
		z.digest = z.cc.Update(z.digest, z.cc.IEEETable(), data)
		hdr.Extra = data
	}
	var s []byte
	_ = s
	if flg&flagName != 0 {
		if s, err = z.readString(); err != nil {
			return moxierun.Clone(hdr), noEOF(err)
		}
		hdr.Name = s
	}
	if flg&flagComment != 0 {
		if s, err = z.readString(); err != nil {
			return moxierun.Clone(hdr), noEOF(err)
		}
		hdr.Comment = s
	}
	if flg&flagHdrCrc != 0 {
		crcB, crcErr := z.readIntoBuf(2)
		_ = crcB
		_ = crcErr
		if crcErr != nil {
			return moxierun.Clone(hdr), noEOF(crcErr)
		}
		digest := func() uint16 {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint16(crcB)
		}()
		_ = digest
		if digest != uint16(z.digest) {
			return moxierun.Clone(hdr), ErrHeader
		}
	}
	z.digest = 0
	if z.decompressor == nil {
		z.decompressor = flate.NewReader(z.r)
	} else {
		z.decompressor.(flate.Resetter).Reset(z.r, nil)
	}
	return moxierun.Clone(hdr), nil
}

func (z *Reader) Read(p []byte) (n int32, rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Reader).Read called on nil"))
	}
	if z.err != nil {
		return 0, z.err
	}

	var digest uint32
	_ = digest
	var size uint32
	_ = size
	for n == 0 {
		n, z.err = z.decompressor.Read(p)
		z.digest = z.cc.Update(z.digest, z.cc.IEEETable(), moxierun.Reslice(p, int32(0), int32(n)))
		z.size += uint32(n)
		if z.err != io.EOF {

			return n, z.err
		}

		trailer, terr := z.readIntoBuf(8)
		_ = trailer
		_ = terr
		if terr != nil {
			z.err = noEOF(terr)
			return n, z.err
		}
		digest = func() uint32 {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint32(moxierun.Reslice(trailer, int32(0), int32(4)))
		}()
		size = func() uint32 {
			__moxie_recv := binary.LittleEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint32(moxierun.Reslice(trailer, int32(4), int32(8)))
		}()
		if digest != z.digest || size != z.size {
			z.err = ErrChecksum
			return n, z.err
		}
		z.digest, z.size = 0, 0

		if !z.multistream {
			return n, io.EOF
		}
		z.err = nil
		if _, z.err = z.readHeader(); z.err != nil {
			return n, z.err
		}
	}
	return n, nil
}

func (z *Reader) Close() (err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: gzip.(*Reader).Close called on nil"))
	}
	return z.decompressor.Close()
}

var ErrChecksum error

var ErrHeader error

func init() {
	ErrChecksum = errors.New(moxierun.Lit("gzip: invalid checksum"))
	ErrHeader = errors.New(moxierun.Lit("gzip: invalid header"))
}

//mxtogo:generated stringer
func (v Header) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}
