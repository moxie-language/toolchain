package zlib

import (
	"moxieout/bufio"
	"moxieout/compress/flate"
	"moxieout/encoding/binary"
	"moxieout/errors"
	"moxieout/hash"
	"moxieout/hash/adler32"
	"moxieout/io"
	"moxieout/moxierun"
)

var zlibDeflate byte = 8

var zlibMaxWindow byte = 7

type reader struct {
	r            flate.Reader
	decompressor io.ReadCloser
	digest       hash.Hash32
	err          error
}

type Resetter interface {
	Reset(r io.Reader, dict []byte) error
}

func NewReader(r io.Reader) (rc io.ReadCloser, werr error) {
	return NewReaderDict(r, nil)
}

func NewReaderDict(r io.Reader, dict []byte) (rc io.ReadCloser, werr error) {
	z := &reader{}
	_ = z
	err := z.Reset(r, dict)
	_ = err
	if err != nil {
		return nil, err
	}
	return z, nil
}

func (z *reader) Read(p []byte) (n int32, rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zlib.(*reader).Read called on nil"))
	}
	if z.err != nil {
		return 0, z.err
	}
	n, z.err = z.decompressor.Read(p)
	z.digest.Write(moxierun.Reslice(p, int32(0), int32(n)))
	if z.err != io.EOF {

		return n, z.err
	}

	trailer, terr := z.readIntoScratch(4)
	_ = trailer
	_ = terr
	if terr != nil {
		if terr == io.EOF {
			terr = io.ErrUnexpectedEOF
		}
		z.err = terr
		return n, z.err
	}

	checksum := func() uint32 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint32(trailer)
	}()
	_ = checksum
	if checksum != z.digest.Sum32() {
		z.err = ErrChecksum
		return n, z.err
	}
	return n, io.EOF
}

func (z *reader) Close() (err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zlib.(*reader).Close called on nil"))
	}
	if z.err != nil && z.err != io.EOF {
		return z.err
	}
	z.err = z.decompressor.Close()
	return z.err
}

func (z *reader) readIntoScratch(n int32) (b []byte, err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zlib.(*reader).readIntoScratch called on nil"))
	}
	b = make([]byte, n)
	_, err = io.ReadFull(z.r, b)
	return []byte(b), err
}

func (z *reader) Reset(r io.Reader, dict []byte) (err error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: zlib.(*reader).Reset called on nil"))
	}
	*z = reader{decompressor: z.decompressor}

	z.r = bufio.NewReader(r)

	hdrB, hdrErr := z.readIntoScratch(2)
	_ = hdrB
	_ = hdrErr
	if hdrErr != nil {
		if hdrErr == io.EOF {
			hdrErr = io.ErrUnexpectedEOF
		}
		z.err = hdrErr
		return z.err
	}
	h := func() uint16 {
		__moxie_recv := binary.BigEndian()
		_ = __moxie_recv
		return __moxie_recv.Uint16(hdrB)
	}()
	_ = h
	if (hdrB[0]&0x0f != zlibDeflate) || (hdrB[0]>>4 > zlibMaxWindow) || (h%31 != 0) {
		z.err = ErrHeader
		return z.err
	}
	haveDict := hdrB[1]&0x20 != 0
	_ = haveDict
	if haveDict {
		dictB, dictErr := z.readIntoScratch(4)
		_ = dictB
		_ = dictErr
		if dictErr != nil {
			if dictErr == io.EOF {
				dictErr = io.ErrUnexpectedEOF
			}
			z.err = dictErr
			return z.err
		}
		checksum := func() uint32 {
			__moxie_recv := binary.BigEndian()
			_ = __moxie_recv
			return __moxie_recv.Uint32(dictB)
		}()
		_ = checksum
		if checksum != adler32.Checksum(dict) {
			z.err = ErrDictionary
			return z.err
		}
	}
	if z.decompressor == nil {
		if haveDict {
			z.decompressor = flate.NewReaderDict(z.r, dict)
		} else {
			z.decompressor = flate.NewReader(z.r)
		}
	} else {
		z.decompressor.(flate.Resetter).Reset(z.r, dict)
	}
	z.digest = adler32.New()
	return nil
}

var ErrChecksum error

var ErrDictionary error

var ErrHeader error

func init() {
	ErrChecksum = errors.New(moxierun.Lit("zlib: invalid checksum"))
	ErrDictionary = errors.New(moxierun.Lit("zlib: invalid dictionary"))
	ErrHeader = errors.New(moxierun.Lit("zlib: invalid header"))
}

//mxtogo:generated stringer
func (v reader) String() string {
	return string(moxierun.Render(v))
}
