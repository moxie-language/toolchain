package lzw

import (
	"moxieout/bufio"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
)

type Order int32

const (
	LSB Order = 0

	MSB = Order(1)
)

var maxWidth uint32 = 12

var decoderInvalidCode uint16 = 0xffff

var maxCodes int32 = 1 << 12

var flushBuffer int32 = maxCodes

type Reader struct {
	r        io.ByteReader
	bits     uint32
	nBits    uint32
	width    uint32
	read     func(*Reader) (uint16, error)
	litWidth int32
	err      error
	clear    uint16
	eof      uint16
	hi       uint16
	overflow uint16
	last     uint16
	suffix   []uint8
	prefix   []uint16
	output   []byte
	o        int32
	toRead   []byte
}

func (r *Reader) readLSB() (out uint16, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Reader).readLSB called on nil"))
	}

	var x byte
	_ = x
	for r.nBits < r.width {
		x, err = r.r.ReadByte()
		if err != nil {
			return 0, err
		}
		r.bits |= uint32(x) << r.nBits
		r.nBits += 8
	}
	code := uint16(r.bits & (1<<r.width - 1))
	_ = code
	r.bits >>= r.width
	r.nBits -= r.width
	return code, nil
}

func (r *Reader) readMSB() (out uint16, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Reader).readMSB called on nil"))
	}

	var x byte
	_ = x
	for r.nBits < r.width {
		x, err = r.r.ReadByte()
		if err != nil {
			return 0, err
		}
		r.bits |= uint32(x) << (24 - r.nBits)
		r.nBits += 8
	}
	code := uint16(r.bits >> (32 - r.width))
	_ = code
	r.bits <<= r.width
	r.nBits -= r.width
	return code, nil
}

func (r *Reader) Read(b []byte) (n int32, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Reader).Read called on nil"))
	}

	for {
		if int32(len(r.toRead)) > 0 {
			n = int32(copy(b, r.toRead))
			r.toRead = moxierun.Reslice(r.toRead, int32(n), int32(len(r.toRead)))
			return n, nil
		}
		if r.err != nil {
			return 0, r.err
		}
		r.decode()
	}
	panic("moxie: unreachable")
}

func (r *Reader) decode() {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Reader).decode called on nil"))
	}

	var code uint16
	_ = code
	var err error
	_ = err
	var c uint16
	_ = c
	var i int32
	_ = i
loop:
	for {
		code, err = r.read(r)
		if err != nil {
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			r.err = err
			break
		}
		switch {
		case code < r.clear:

			r.output[r.o] = uint8(code)
			r.o++
			if r.last != decoderInvalidCode {

				r.suffix[r.hi] = uint8(code)
				r.prefix[r.hi] = r.last
			}
		case code == r.clear:
			r.width = 1 + uint32(r.litWidth)
			r.hi = r.eof
			r.overflow = 1 << r.width
			r.last = decoderInvalidCode
			continue
		case code == r.eof:
			r.err = io.EOF
			break loop
		case code <= r.hi:
			c, i = code, int32(len(r.output))-1
			if code == r.hi && r.last != decoderInvalidCode {

				c = r.last
				for c >= r.clear {
					c = r.prefix[c]
				}
				r.output[i] = uint8(c)
				i--
				c = r.last
			}

			for c >= r.clear {
				r.output[i] = r.suffix[c]
				i--
				c = r.prefix[c]
			}
			r.output[i] = uint8(c)
			r.o += mxutil.CopyAt(r.output, r.o, moxierun.Reslice(r.output, int32(i), int32(len(r.output))))
			if r.last != decoderInvalidCode {

				r.suffix[r.hi] = uint8(c)
				r.prefix[r.hi] = r.last
			}
		default:
			r.err = errors.New(moxierun.Lit("lzw: invalid code"))
			break loop
		}
		r.last, r.hi = code, r.hi+1
		if r.hi >= r.overflow {
			if r.hi > r.overflow {
				moxierun.Fatal(moxierun.Lit("unreachable"))
			}
			if r.width == maxWidth {
				r.last = decoderInvalidCode

				r.hi--
			} else {
				r.width++
				r.overflow = 1 << r.width
			}
		}
		if r.o >= flushBuffer {
			break
		}
	}

	r.toRead = moxierun.Reslice(r.output, int32(0), int32(r.o))
	r.o = 0
}

var errClosed error

func (r *Reader) Close() (err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Reader).Close called on nil"))
	}
	r.err = errClosed
	return nil
}

func (r *Reader) Reset(src io.Reader, order Order, litWidth int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Reader).Reset called on nil"))
	}
	*r = Reader{}
	r.init(src, order, litWidth)
}

func NewReader(r io.Reader, order Order, litWidth int32) (rc io.ReadCloser) {
	return newReader(r, order, litWidth)
}

func newReader(src io.Reader, order Order, litWidth int32) (out *Reader) {
	r := &Reader{}
	_ = r
	r.init(src, order, litWidth)
	return r
}

func (r *Reader) init(src io.Reader, order Order, litWidth int32) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: lzw.(*Reader).init called on nil"))
	}

	r.suffix = make([]uint8, maxCodes)
	r.prefix = make([]uint16, maxCodes)
	r.output = make([]byte, 2*maxCodes)
	switch order {
	case LSB:
		r.read = (*Reader).readLSB
	case MSB:
		r.read = (*Reader).readMSB
	default:
		r.err = errors.New(moxierun.Lit("lzw: unknown order"))
		return
	}
	if litWidth < 2 || 8 < litWidth {
		r.err = fmt.Errorf(moxierun.Lit("lzw: litWidth %d out of range"), litWidth)
		return
	}
	br, ok := src.(io.ByteReader)
	_ = br
	_ = ok
	if !ok && src != nil {
		br = bufio.NewReader(src)
	}
	r.r = br
	r.litWidth = litWidth
	r.width = 1 + uint32(litWidth)
	r.clear = uint16(1) << uint32(litWidth)
	r.eof, r.hi = r.clear+1, r.clear+1
	r.overflow = uint16(1) << r.width
	r.last = decoderInvalidCode
}

func init() {
	errClosed = errors.New(moxierun.Lit("lzw: reader/writer is closed"))
	errOutOfCodes = errors.New(moxierun.Lit("lzw: out of codes"))
}

//mxtogo:generated stringer
func (v Reader) String() string {
	return string(moxierun.Render(v))
}
