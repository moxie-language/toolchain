package hex

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/slices"
)

var hextable = moxierun.Lit("0123456789abcdef")

var reverseHexTable = []byte(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Lit(""), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\x00\x01\x02\x03\x04\x05\x06\x07\x08\x09\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\x0a\x0b\x0c\x0d\x0e\x0f\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\x0a\x0b\x0c\x0d\x0e\x0f\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")))

func EncodedLen(n int32) (out int32) { return n * 2 }

func Encode(dst []byte, src []byte) (n int32) {
	var j int32 = 0
	_ = j
	for _, v := range src {
		_ = v
		dst[j] = hextable[v>>4]
		dst[j+1] = hextable[v&0x0f]
		j += 2
	}
	return int32(len(src)) * 2
}

func AppendEncode(dst []byte, src []byte) (out []byte) {
	var base int32 = int32(len(dst))
	_ = base
	n := EncodedLen(int32(len(src)))
	_ = n
	dst = slices.Grow(dst, n)
	dst = moxierun.Resize(dst, base+n)
	var j int32 = base
	_ = j
	for i := int32(0); i < int32(len(src)); i++ {
		v := src[i]
		_ = v
		dst[j] = hextable[v>>4]
		dst[j+1] = hextable[v&0x0f]
		j += 2
	}
	return []byte(dst)
}

func EncAppend(dst []byte, src []byte) (out []byte) {
	return []byte(AppendEncode(dst, src))
}

var ErrLength error

type InvalidByteError byte

func (e InvalidByteError) Error() (msg string) {
	return string(fmt.Sprintf(moxierun.Lit("encoding/hex: invalid byte: %#U"), rune(e)))
}

func (e InvalidByteError) String() (s string) { return string(e.Error()) }

func invalidByteError(b byte) (err error) {
	e := InvalidByteError(b)
	_ = e
	err = &e
	return
}

func DecodedLen(x int32) (out int32) { return x / 2 }

func Decode(dst []byte, src []byte) (n int32, derr error) {
	return decodeInto(dst, 0, src)
}

func decodeInto(dst []byte, off int32, src []byte) (n int32, derr error) {
	var (
		i int32 = int32(0)
		j int32 = int32(1)
	)
	_ = i
	_ = j
	for ; j < int32(len(src)); j += 2 {
		p := src[j-1]
		_ = p
		q := src[j]
		_ = q
		a := reverseHexTable[p]
		_ = a
		b := reverseHexTable[q]
		_ = b
		if a > 0x0f {
			return i, invalidByteError(p)
		}
		if b > 0x0f {
			return i, invalidByteError(q)
		}
		dst[off+int32(i)] = (a << 4) | b
		i++
	}
	if int32(len(src))%2 == 1 {

		if reverseHexTable[src[j-1]] > 0x0f {
			return i, invalidByteError(src[j-1])
		}
		return i, ErrLength
	}
	return i, nil
}

func AppendDecode(dst []byte, src []byte) (out []byte, derr error) {
	var base int32 = int32(len(dst))
	_ = base
	dst = slices.Grow(dst, DecodedLen(int32(len(src))))
	dst = moxierun.Resize(dst, base+DecodedLen(int32(len(src))))
	n, err := decodeInto(dst, base, src)
	_ = n
	_ = err
	return []byte(moxierun.Resize(dst, base+n)), err
}

func EncodeToString(src []byte) (out []byte) {
	dst := make([]byte, EncodedLen(int32(len(src))))
	_ = dst
	Encode(dst, src)
	return []byte([]byte(dst))
}

func DecodeString(s []byte) (out []byte, derr error) {
	dst := make([]byte, DecodedLen(int32(len(s))))
	_ = dst
	n, err := Decode(dst, []byte(s))
	_ = n
	_ = err
	return []byte(moxierun.Reslice(dst, int32(0), int32(n))), err
}

func Dump(data []byte) (out []byte) {
	if int32(len(data)) == 0 {
		return moxierun.Lit("")
	}
	var buf bytes.Buffer
	_ = buf

	buf.Grow((1 + ((int32(len(data)) - 1) / 16)) * 79)
	d := Dumper(&buf)
	_ = d
	d.Write(data)
	d.Close()
	return []byte(buf.String())
}

var bufferSize int32 = 1024

type encoder struct {
	w   io.Writer
	err error
	out []byte
}

func NewEncoder(w io.Writer) (out io.Writer) {
	return &encoder{w: w, out: make([]byte, bufferSize)}
}

func (e *encoder) Write(p []byte) (n int32, err error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hex.(*encoder).Write called on nil"))
	}
	var chunkSize int32
	_ = chunkSize
	var written int32
	_ = written
	var encoded int32
	_ = encoded
	for int32(len(p)) > 0 && e.err == nil {
		chunkSize = bufferSize / 2
		if int32(len(p)) < chunkSize {
			chunkSize = int32(len(p))
		}
		encoded = Encode(e.out, moxierun.Reslice(p, int32(0), int32(chunkSize)))
		written, e.err = e.w.Write(moxierun.Reslice(e.out, int32(0), int32(encoded)))
		n += written / 2
		p = moxierun.Reslice(p, int32(chunkSize), int32(len(p)))
	}
	return n, e.err
}

type decoder struct {
	r   io.Reader
	err error
	in  []byte
	arr []byte
}

func NewDecoder(r io.Reader) (out io.Reader) {
	return &decoder{r: r, arr: make([]byte, bufferSize)}
}

func (d *decoder) Read(p []byte) (n int32, rerr error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hex.(*decoder).Read called on nil"))
	}

	if int32(len(d.in)) < 2 && d.err == nil {
		var numCopy, numRead int32
		_ = numCopy
		_ = numRead
		numCopy = int32(copy(d.arr, d.in))
		numRead, d.err = d.r.Read(moxierun.Reslice(d.arr, int32(numCopy), int32(len(d.arr))))
		d.in = moxierun.Reslice(d.arr, int32(0), int32(numCopy+numRead))
		if d.err == io.EOF && int32(len(d.in))%2 != 0 {
			if a := reverseHexTable[d.in[int32(len(d.in))-1]]; a > 0x0f {
				d.err = invalidByteError(d.in[int32(len(d.in))-1])
			} else {
				d.err = io.ErrUnexpectedEOF
			}
		}
	}

	if numAvail := int32(int32(len(d.in)) / 2); int32(len(p)) > numAvail {
		p = moxierun.Resize(p, numAvail)
	}
	numDec, derr := Decode(p, moxierun.Reslice(d.in, int32(0), int32(int32(len(p))*2)))
	_ = numDec
	_ = derr
	d.in = moxierun.Reslice(d.in, int32(2*numDec), int32(len(d.in)))
	if derr != nil {
		d.in, d.err = nil, derr
	}
	if int32(len(d.in)) < 2 {
		return numDec, d.err
	}
	return numDec, nil
}

func Dumper(w io.Writer) (out io.WriteCloser) {
	return &dumper{w: w, rightChars: make([]byte, 18), buf: make([]byte, 14)}
}

type dumper struct {
	w          io.Writer
	rightChars []byte
	buf        []byte
	used       int32
	n          uint32
	closed     bool
}

func toChar(b byte) (out byte) {
	if b < 32 || b > 126 {
		return '.'
	}
	return b
}

func (h *dumper) Write(data []byte) (n int32, err error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hex.(*dumper).Write called on nil"))
	}
	if h.closed {
		return 0, errors.New(moxierun.Lit("encoding/hex: dumper closed"))
	}

	var l int32
	_ = l
	for __moxie_i := range data {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		if h.used == 0 {

			h.buf[0] = byte(h.n >> 24)
			h.buf[1] = byte(h.n >> 16)
			h.buf[2] = byte(h.n >> 8)
			h.buf[3] = byte(h.n)
			Encode(moxierun.Reslice(h.buf, int32(4), int32(len(h.buf))), moxierun.Reslice(h.buf, int32(0), int32(4)))
			h.buf[12] = ' '
			h.buf[13] = ' '
			_, err = h.w.Write(moxierun.Reslice(h.buf, int32(4), int32(len(h.buf))))
			if err != nil {
				return n, err
			}
		}
		Encode(h.buf, moxierun.Reslice(data, int32(i), int32(i+1)))
		h.buf[2] = ' '
		l = 3
		if h.used == 7 {

			h.buf[3] = ' '
			l = 4
		} else if h.used == 15 {

			h.buf[3] = ' '
			h.buf[4] = '|'
			l = 5
		}
		_, err = h.w.Write(moxierun.Reslice(h.buf, int32(0), int32(l)))
		if err != nil {
			return n, err
		}
		n++
		h.rightChars[h.used] = toChar(data[i])
		h.used++
		h.n++
		if h.used == 16 {
			h.rightChars[16] = '|'
			h.rightChars[17] = '\n'
			_, err = h.w.Write(h.rightChars)
			if err != nil {
				return n, err
			}
			h.used = 0
		}
	}
	return n, err
}

func (h *dumper) Close() (err error) {
	if h == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: hex.(*dumper).Close called on nil"))
	}

	if h.closed {
		return
	}
	h.closed = true
	if h.used == 0 {
		return
	}
	h.buf[0] = ' '
	h.buf[1] = ' '
	h.buf[2] = ' '
	h.buf[3] = ' '
	h.buf[4] = '|'
	nBytes := h.used
	_ = nBytes
	var l int32
	_ = l
	for h.used < 16 {
		l = 3
		if h.used == 7 {
			l = 4
		} else if h.used == 15 {
			l = 5
		}
		_, err = h.w.Write(moxierun.Reslice(h.buf, int32(0), int32(l)))
		if err != nil {
			return
		}
		h.used++
	}
	h.rightChars[nBytes] = '|'
	h.rightChars[nBytes+1] = '\n'
	_, err = h.w.Write(moxierun.Reslice(h.rightChars, int32(0), int32(nBytes+2)))
	return
}

func init() { ErrLength = errors.New(moxierun.Lit("encoding/hex: odd length hex string")) }

//mxtogo:generated stringer
func (v encoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v decoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v dumper) String() string {
	return string(moxierun.Render(v))
}
