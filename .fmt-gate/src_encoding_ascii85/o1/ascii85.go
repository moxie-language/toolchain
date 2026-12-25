package ascii85

import (
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/strconv"
)

func Encode(dst []byte, src []byte) (nout int32) {
	return EncodeFrom(dst, src, 0, int32(len(src)))
}

func EncodeFrom(dst []byte, src []byte, off int32, n int32) (nout int32) {
	dp, sp := int32(0), off
	_ = dp
	_ = sp
	end := off + n
	_ = end
	for sp < end {
		var dp2 int32
		_ = dp2
		dp2, sp = encodeBlock(dst, dp, src, sp, end)
		nout += dp2 - dp
		dp = dp2
	}
	return
}

func encodeBlock(dst []byte, dp int32, src []byte, sp int32, end int32) (dnext int32, snext int32) {
	dst[dp+0] = 0
	dst[dp+1] = 0
	dst[dp+2] = 0
	dst[dp+3] = 0
	dst[dp+4] = 0

	var v uint32
	_ = v
	rem := end - sp
	_ = rem
	switch rem {
	default:
		v |= uint32(src[sp+3])
		v |= uint32(src[sp+2]) << 8
		v |= uint32(src[sp+1]) << 16
		v |= uint32(src[sp+0]) << 24
	case 3:
		v |= uint32(src[sp+2]) << 8
		v |= uint32(src[sp+1]) << 16
		v |= uint32(src[sp+0]) << 24
	case 2:
		v |= uint32(src[sp+1]) << 16
		v |= uint32(src[sp+0]) << 24
	case 1:
		v |= uint32(src[sp+0]) << 24
	}

	if v == 0 && rem >= 4 {
		dst[dp] = 'z'
		return dp + 1, sp + 4
	}

	for i := int32(4); i >= 0; i-- {
		dst[dp+i] = '!' + byte(v%85)
		v /= 85
	}

	if rem < 4 {
		return dp + 5 - (4 - rem), end
	}
	return dp + 5, sp + 4
}

func MaxEncodedLen(n int32) (out int32) { return (n + 3) / 4 * 5 }

func NewEncoder(w io.Writer) (enc io.WriteCloser) {
	return &encoder{w: w, buf: make([]byte, 4), out: make([]byte, 1024)}
}

type encoder struct {
	err  error
	w    io.Writer
	buf  []byte
	nbuf int32
	out  []byte
}

func (e *encoder) Write(p []byte) (n int32, err error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ascii85.(*encoder).Write called on nil"))
	}
	if e.err != nil {
		return 0, e.err
	}

	off := int32(0)
	_ = off

	if e.nbuf > 0 {
		var i int32
		_ = i
		for i = 0; i < int32(len(p)) && e.nbuf < 4; i++ {
			e.buf[e.nbuf] = p[i]
			e.nbuf++
		}
		n += i
		off = i
		if e.nbuf < 4 {
			return n, err
		}
		nout := Encode(e.out, e.buf)
		_ = nout
		if _, e.err = e.w.Write(moxierun.Reslice(e.out, int32(0), int32(nout))); e.err != nil {
			return n, e.err
		}
		e.nbuf = 0
	}

	var nn int32
	_ = nn
	var chunkOut int32
	_ = chunkOut
	for int32(len(p))-off >= 4 {
		nn = int32(len(e.out)) / 5 * 4
		if nn > int32(len(p))-off {
			nn = int32(len(p)) - off
		}
		nn -= nn % 4
		if nn > 0 {
			chunkOut = EncodeFrom(e.out, p, off, nn)
			if _, e.err = e.w.Write(moxierun.Reslice(e.out, int32(0), int32(chunkOut))); e.err != nil {
				return n, e.err
			}
		}
		n += nn
		off += nn
	}
	var rest int32 = int32(len(p)) - off
	_ = rest
	for k := int32(0); k < rest; k++ {
		e.buf[k] = p[off+k]
	}
	e.nbuf = rest
	n += rest
	return n, err
}

func (e *encoder) Close() (err error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ascii85.(*encoder).Close called on nil"))
	}

	if e.err == nil && e.nbuf > 0 {
		nout := EncodeFrom(e.out, e.buf, 0, e.nbuf)
		_ = nout
		e.nbuf = 0
		_, e.err = e.w.Write(moxierun.Reslice(e.out, int32(0), int32(nout)))
	}
	return e.err
}

type CorruptInputError int64

func (e CorruptInputError) Error() (msg string) {
	return string(moxierun.Concat(moxierun.Lit("illegal ascii85 data at input byte "), []byte(strconv.FormatInt(int64(e), 10))))
}

func (e CorruptInputError) String() (s string) { return string(e.Error()) }

func corruptInputError(n int32) (cerr error) {
	ce := CorruptInputError(n)
	_ = ce
	cerr = &ce
	return
}

func Decode(dst []byte, src []byte, flush bool) (ndst int32, nsrc int32, err error) {
	return DecodeFrom(dst, src, int32(len(src)), flush)
}

func DecodeFrom(dst []byte, src []byte, sn int32, flush bool) (ndst int32, nsrc int32, err error) {
	var v uint32
	_ = v
	var nb int32
	_ = nb
	for i := int32(0); i < sn; i++ {
		b := src[i]
		_ = b
		if int32(len(dst))-ndst < 4 {
			return ndst, nsrc, err
		}
		switch {
		case b <= ' ':
			continue
		case b == 'z' && nb == 0:
			nb = 5
			v = 0
		case '!' <= b && b <= 'u':
			v = v*85 + uint32(b-'!')
			nb++
		default:
			return 0, 0, corruptInputError(i)
		}
		if nb == 5 {
			nsrc = i + 1
			dst[ndst] = byte(v >> 24)
			dst[ndst+1] = byte(v >> 16)
			dst[ndst+2] = byte(v >> 8)
			dst[ndst+3] = byte(v)
			ndst += 4
			nb = 0
			v = 0
		}
	}
	if flush {
		nsrc = sn
		if nb > 0 {

			if nb == 1 {
				return 0, 0, corruptInputError(sn)
			}
			for i := nb; i < 5; i++ {

				v = v*85 + 84
			}
			for i := int32(0); i < nb-1; i++ {
				dst[ndst] = byte(v >> 24)
				v <<= 8
				ndst++
			}
		}
	}
	return ndst, nsrc, err
}

func NewDecoder(r io.Reader) (dec io.Reader) {
	return &decoder{r: r, buf: make([]byte, 1024), outbuf: make([]byte, 1024)}
}

type decoder struct {
	err     error
	readErr error
	r       io.Reader
	buf     []byte
	nbuf    int32
	out     []byte
	outOff  int32
	outbuf  []byte
}

func (d *decoder) Read(p []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: ascii85.(*decoder).Read called on nil"))
	}
	if int32(len(p)) == 0 {
		return 0, nil
	}
	if d.err != nil {
		return 0, d.err
	}

	var nn int32
	_ = nn
	var nsrc int32
	_ = nsrc
	var ndst int32
	_ = ndst
	var off int32
	_ = off
	var rest int32
	_ = rest
	for {

		if d.outOff < int32(len(d.out)) {
			n = mxutil.CopyFrom(p, d.out, d.outOff)
			d.outOff += n
			return n, err
		}

		if d.nbuf > 0 {
			ndst, nsrc, d.err = DecodeFrom(d.outbuf, d.buf, d.nbuf, d.readErr != nil)
			if ndst > 0 {
				d.out = moxierun.Reslice(d.outbuf, int32(0), int32(ndst))
				d.outOff = 0

				rest = d.nbuf - nsrc
				for k := int32(0); k < rest; k++ {
					d.buf[k] = d.buf[nsrc+k]
				}
				d.nbuf = rest
				continue
			}
			if ndst == 0 && d.err == nil {

				off = 0
				for i := int32(0); i < d.nbuf; i++ {
					if d.buf[i] > ' ' {
						d.buf[off] = d.buf[i]
						off++
					}
				}
				d.nbuf = off
			}
		}

		if d.err != nil {
			return 0, d.err
		}
		if d.readErr != nil {
			d.err = d.readErr
			return 0, d.err
		}

		nn, d.readErr = d.r.Read(moxierun.Reslice(d.buf, int32(d.nbuf), int32(len(d.buf))))
		d.nbuf += nn
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v encoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v decoder) String() string {
	return string(moxierun.Render(v))
}
