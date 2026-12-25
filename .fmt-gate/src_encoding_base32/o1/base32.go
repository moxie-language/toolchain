package base32

import (
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/slices"
	"moxieout/strconv"
)

type Encoding struct {
	encode    []byte
	decodeMap []byte
	padChar   rune
}

var StdPadding rune = '='

var NoPadding rune = -1

var decodeMapInitialize = []byte(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Lit(""), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")))

var invalidIndex byte = '\xff'

func NewEncoding(alphabet []byte) (enc *Encoding) {
	if int32(len(alphabet)) != 32 {
		moxierun.Fatal(moxierun.Lit("encoding alphabet is not 32-bytes long"))
	}
	e := &Encoding{encode: make([]byte, 32), decodeMap: make([]byte, 256)}
	_ = e
	e.padChar = StdPadding
	copy(e.encode, alphabet)
	copy(e.decodeMap, decodeMapInitialize)
	for i := int32(0); i < int32(len(alphabet)); i++ {

		switch {
		case alphabet[i] == '\n' || alphabet[i] == '\r':
			moxierun.Fatal(moxierun.Lit("encoding alphabet contains newline character"))
		case e.decodeMap[alphabet[i]] != invalidIndex:
			moxierun.Fatal(moxierun.Lit("encoding alphabet includes duplicate symbols"))
		}
		e.decodeMap[alphabet[i]] = uint8(i)
	}
	return e
}

func StdEncoding() (enc *Encoding) {
	return NewEncoding(moxierun.Lit("ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"))
}

func HexEncoding() (enc *Encoding) {
	return NewEncoding(moxierun.Lit("0123456789ABCDEFGHIJKLMNOPQRSTUV"))
}

func (enc *Encoding) WithPadding(padding rune) (out *Encoding) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*Encoding).WithPadding called on nil"))
	}
	switch {
	case padding < NoPadding || padding == '\r' || padding == '\n' || padding > 0xff:
		moxierun.Fatal(moxierun.Lit("invalid padding"))
	case padding != NoPadding && enc.decodeMap[byte(padding)] != invalidIndex:
		moxierun.Fatal(moxierun.Lit("padding contained in alphabet"))
	}
	e := *enc
	_ = e
	e.padChar = padding
	return &e
}

func (enc *Encoding) Encode(dst []byte, src []byte) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*Encoding).Encode called on nil"))
	}
	enc.EncodeFrom(dst, 0, src, 0, int32(len(src)))
}

func (enc *Encoding) EncodeFrom(dst []byte, doff int32, src []byte, soff int32, n int32) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*Encoding).EncodeFrom called on nil"))
	}
	if n == 0 {
		return
	}

	_ = enc.encode
	di, si := doff, soff
	_ = di
	_ = si
	end := soff + n
	_ = end
	stop := soff + (n/5)*5
	_ = stop
	for si < stop {

		hi := uint32(src[si+0])<<24 | uint32(src[si+1])<<16 | uint32(src[si+2])<<8 | uint32(src[si+3])
		_ = hi
		lo := hi<<8 | uint32(src[si+4])
		_ = lo
		dst[di+0] = enc.encode[(hi>>27)&0x1F]
		dst[di+1] = enc.encode[(hi>>22)&0x1F]
		dst[di+2] = enc.encode[(hi>>17)&0x1F]
		dst[di+3] = enc.encode[(hi>>12)&0x1F]
		dst[di+4] = enc.encode[(hi>>7)&0x1F]
		dst[di+5] = enc.encode[(hi>>2)&0x1F]
		dst[di+6] = enc.encode[(lo>>5)&0x1F]
		dst[di+7] = enc.encode[(lo)&0x1F]
		si += 5
		di += 8
	}

	remain := end - si
	_ = remain
	if remain == 0 {
		return
	}

	val := uint32(0)
	_ = val
	switch remain {
	case 4:
		val |= uint32(src[si+3])
		dst[di+6] = enc.encode[val<<3&0x1F]
		dst[di+5] = enc.encode[val>>2&0x1F]
		val |= uint32(src[si+2]) << 8
		dst[di+4] = enc.encode[val>>7&0x1F]
		val |= uint32(src[si+1]) << 16
		dst[di+3] = enc.encode[val>>12&0x1F]
		dst[di+2] = enc.encode[val>>17&0x1F]
		val |= uint32(src[si+0]) << 24
		dst[di+1] = enc.encode[val>>22&0x1F]
		dst[di+0] = enc.encode[val>>27&0x1F]
	case 3:
		val |= uint32(src[si+2]) << 8
		dst[di+4] = enc.encode[val>>7&0x1F]
		val |= uint32(src[si+1]) << 16
		dst[di+3] = enc.encode[val>>12&0x1F]
		dst[di+2] = enc.encode[val>>17&0x1F]
		val |= uint32(src[si+0]) << 24
		dst[di+1] = enc.encode[val>>22&0x1F]
		dst[di+0] = enc.encode[val>>27&0x1F]
	case 2:
		val |= uint32(src[si+1]) << 16
		dst[di+3] = enc.encode[val>>12&0x1F]
		dst[di+2] = enc.encode[val>>17&0x1F]
		val |= uint32(src[si+0]) << 24
		dst[di+1] = enc.encode[val>>22&0x1F]
		dst[di+0] = enc.encode[val>>27&0x1F]
	case 1:
		val |= uint32(src[si+0]) << 24
		dst[di+1] = enc.encode[val>>22&0x1F]
		dst[di+0] = enc.encode[val>>27&0x1F]
	}

	if enc.padChar != NoPadding {
		nPad := (remain * 8 / 5) + 1
		_ = nPad
		for i := nPad; i < 8; i++ {
			dst[di+i] = byte(enc.padChar)
		}
	}
}

func (enc *Encoding) AppendEncode(dst []byte, src []byte) (out []byte) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*Encoding).AppendEncode called on nil"))
	}
	n := enc.EncodedLen(int32(len(src)))
	_ = n
	dst = slices.Grow(dst, n)
	var base int32 = int32(len(dst))
	_ = base
	dst = moxierun.Resize(dst, base+n)
	enc.EncodeFrom(dst, base, src, 0, int32(len(src)))
	return []byte(dst)
}

func (enc *Encoding) EncodeToString(src []byte) (out []byte) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*Encoding).EncodeToString called on nil"))
	}
	buf := make([]byte, enc.EncodedLen(int32(len(src))))
	_ = buf
	enc.Encode(buf, src)
	return []byte([]byte(buf))
}

type encoder struct {
	err  error
	enc  *Encoding
	w    io.Writer
	buf  []byte
	nbuf int32
	out  []byte
}

func (e *encoder) Write(p []byte) (n int32, err error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*encoder).Write called on nil"))
	}
	if e.err != nil {
		return 0, e.err
	}

	off := int32(0)
	_ = off

	if e.nbuf > 0 {
		var i int32
		_ = i
		for i = 0; i < int32(len(p)) && e.nbuf < 5; i++ {
			e.buf[e.nbuf] = p[i]
			e.nbuf++
		}
		n += i
		off = i
		if e.nbuf < 5 {
			return n, err
		}
		e.enc.Encode(e.out, e.buf)
		if _, e.err = e.w.Write(moxierun.Reslice(e.out, int32(0), int32(8))); e.err != nil {
			return n, e.err
		}
		e.nbuf = 0
	}

	var nn int32
	_ = nn
	for int32(len(p))-off >= 5 {
		nn = int32(len(e.out)) / 8 * 5
		if nn > int32(len(p))-off {
			nn = int32(len(p)) - off
			nn -= nn % 5
		}
		e.enc.EncodeFrom(e.out, 0, p, off, nn)
		if _, e.err = e.w.Write(moxierun.Reslice(e.out, int32(0), int32(nn/5*8))); e.err != nil {
			return n, e.err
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
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*encoder).Close called on nil"))
	}

	if e.err == nil && e.nbuf > 0 {
		e.enc.EncodeFrom(e.out, 0, e.buf, 0, e.nbuf)
		encodedLen := e.enc.EncodedLen(e.nbuf)
		_ = encodedLen
		e.nbuf = 0
		_, e.err = e.w.Write(moxierun.Reslice(e.out, int32(0), int32(encodedLen)))
	}
	return e.err
}

func NewEncoder(enc *Encoding, w io.Writer) (out io.WriteCloser) {
	return &encoder{enc: enc, w: w, buf: make([]byte, 5), out: make([]byte, 1024)}
}

func (enc *Encoding) EncodedLen(n int32) (out int32) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*Encoding).EncodedLen called on nil"))
	}
	if enc.padChar == NoPadding {
		return n/5*8 + (n%5*8+4)/5
	}
	return (n + 4) / 5 * 8
}

type CorruptInputError int64

func (e CorruptInputError) Error() (msg string) {
	return string(moxierun.Concat(moxierun.Lit("illegal base32 data at input byte "), []byte(strconv.FormatInt(int64(e), 10))))
}

func (e CorruptInputError) String() (s string) { return string(e.Error()) }

func corruptInputError(n int32) (cerr error) {
	ce := CorruptInputError(n)
	_ = ce
	cerr = &ce
	return
}

func (enc *Encoding) decode(dst []byte, doff int32, src []byte, sn int32) (n int32, end bool, err error) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*Encoding).decode called on nil"))
	}

	_ = enc.decodeMap

	dsti := doff
	_ = dsti
	si := int32(0)
	_ = si
	olen := sn
	_ = olen
	for si < sn && !end {

		dbuf := make([]byte, 8)
		_ = dbuf
		var dlen int32 = 8
		_ = dlen
		for j := int32(0); j < 8; {
			if si == sn {
				if enc.padChar != NoPadding {

					return n, false, corruptInputError(olen - (sn - si) - j)
				}

				dlen, end = j, true
				break
			}
			in := src[si]
			_ = in
			si++
			if in == byte(enc.padChar) && j >= 2 && sn-si < 8 {

				if sn-si+j < 8-1 {

					return n, false, corruptInputError(olen)
				}
				for k := int32(0); k < 8-1-j; k++ {
					if sn-si > k && src[si+k] != byte(enc.padChar) {

						return n, false, corruptInputError(olen - (sn - si) + k - 1)
					}
				}
				dlen, end = j, true

				if dlen == 1 || dlen == 3 || dlen == 6 {
					return n, false, corruptInputError(olen - (sn - si) - 1)
				}
				break
			}
			dbuf[j] = enc.decodeMap[in]
			if dbuf[j] == 0xFF {
				return n, false, corruptInputError(olen - (sn - si) - 1)
			}
			j++
		}

		switch dlen {
		case 8:
			dst[dsti+4] = dbuf[6]<<5 | dbuf[7]
			n++
			dst[dsti+3] = dbuf[4]<<7 | dbuf[5]<<2 | dbuf[6]>>3
			n++
			dst[dsti+2] = dbuf[3]<<4 | dbuf[4]>>1
			n++
			dst[dsti+1] = dbuf[1]<<6 | dbuf[2]<<1 | dbuf[3]>>4
			n++
			dst[dsti+0] = dbuf[0]<<3 | dbuf[1]>>2
			n++
		case 7:
			dst[dsti+3] = dbuf[4]<<7 | dbuf[5]<<2 | dbuf[6]>>3
			n++
			dst[dsti+2] = dbuf[3]<<4 | dbuf[4]>>1
			n++
			dst[dsti+1] = dbuf[1]<<6 | dbuf[2]<<1 | dbuf[3]>>4
			n++
			dst[dsti+0] = dbuf[0]<<3 | dbuf[1]>>2
			n++
		case 5:
			dst[dsti+2] = dbuf[3]<<4 | dbuf[4]>>1
			n++
			dst[dsti+1] = dbuf[1]<<6 | dbuf[2]<<1 | dbuf[3]>>4
			n++
			dst[dsti+0] = dbuf[0]<<3 | dbuf[1]>>2
			n++
		case 4:
			dst[dsti+1] = dbuf[1]<<6 | dbuf[2]<<1 | dbuf[3]>>4
			n++
			dst[dsti+0] = dbuf[0]<<3 | dbuf[1]>>2
			n++
		case 2:
			dst[dsti+0] = dbuf[0]<<3 | dbuf[1]>>2
			n++
		}
		dsti += 5
	}
	return n, end, nil
}

func (enc *Encoding) Decode(dst []byte, src []byte) (n int32, err error) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*Encoding).Decode called on nil"))
	}
	return enc.DecodeAt(dst, 0, src)
}

func (enc *Encoding) DecodeAt(dst []byte, doff int32, src []byte) (n int32, err error) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*Encoding).DecodeAt called on nil"))
	}
	buf := make([]byte, int32(len(src)))
	_ = buf
	l := stripNewlines(buf, src)
	_ = l
	n, _, err = enc.decode(dst, doff, buf, l)
	return n, err
}

func (enc *Encoding) AppendDecode(dst []byte, src []byte) (out []byte, derr error) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*Encoding).AppendDecode called on nil"))
	}
	var n int32 = int32(len(src))
	_ = n
	for n > 0 && rune(src[n-1]) == enc.padChar {
		n--
	}
	n = decodedLen(n, NoPadding)
	dst = slices.Grow(dst, n)
	var base int32 = int32(len(dst))
	_ = base
	dst = moxierun.Resize(dst, base+n)
	n, derr = enc.DecodeAt(dst, base, src)
	return []byte(moxierun.Reslice(dst, int32(0), int32(base+n))), derr
}

func (enc *Encoding) DecodeString(s []byte) (out []byte, derr error) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*Encoding).DecodeString called on nil"))
	}

	buf := make([]byte, int32(len(s)))
	_ = buf
	l := stripNewlines(buf, s)
	_ = l
	dbuf := make([]byte, enc.DecodedLen(l))
	_ = dbuf
	n, _, err := enc.decode(dbuf, 0, buf, l)
	_ = n
	_ = err
	return []byte(moxierun.Reslice(dbuf, int32(0), int32(n))), err
}

type decoder struct {
	err    error
	enc    *Encoding
	r      io.Reader
	end    bool
	buf    []byte
	nbuf   int32
	out    []byte
	outOff int32
	outbuf []byte
}

func readEncodedData(r io.Reader, buf []byte, minLen int32, expectsPadding bool) (n int32, err error) {
	for n < minLen && err == nil {
		var nn int32
		_ = nn
		nn, err = io.ReadIntoN(r, buf, n)
		n += nn
	}

	if n < minLen && n > 0 && err == io.EOF {
		err = io.ErrUnexpectedEOF
	}

	if expectsPadding && minLen < 8 && n == 0 && err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

func (d *decoder) Read(p []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*decoder).Read called on nil"))
	}

	if d.outOff < int32(len(d.out)) {
		n = mxutil.CopyFrom(p, d.out, d.outOff)
		d.outOff += n
		if d.outOff == int32(len(d.out)) {
			return n, d.err
		}
		return n, nil
	}
	if d.err != nil {
		return 0, d.err
	}
	var nn int32 = (int32(len(p)) + 4) / 5 * 8
	_ = nn
	if nn < 8 {
		nn = 8
	}
	if nn > int32(len(d.buf)) {
		nn = int32(len(d.buf))
	}

	var minLen int32
	_ = minLen
	var expectsPadding bool
	_ = expectsPadding
	if d.enc.padChar == NoPadding {
		minLen = 1
		expectsPadding = false
	} else {
		minLen = 8 - d.nbuf
		expectsPadding = true
	}
	nn, d.err = readEncodedData(d.r, moxierun.Reslice(d.buf, int32(d.nbuf), int32(nn)), minLen, expectsPadding)
	d.nbuf += nn
	if d.nbuf < minLen {
		return 0, d.err
	}
	if nn > 0 && d.end {
		return 0, corruptInputError(0)
	}

	var nr int32
	_ = nr
	if d.enc.padChar == NoPadding {
		nr = d.nbuf
	} else {
		nr = d.nbuf / 8 * 8
	}
	nw := d.enc.DecodedLen(d.nbuf)
	_ = nw
	if nw > int32(len(p)) {
		nw, d.end, err = d.enc.decode(d.outbuf, 0, d.buf, nr)
		d.out = moxierun.Reslice(d.outbuf, int32(0), int32(nw))
		d.outOff = 0
		n = mxutil.CopyFrom(p, d.out, d.outOff)
		d.outOff += n
	} else {
		n, d.end, err = d.enc.decode(p, 0, d.buf, nr)
	}
	d.nbuf -= nr
	for i := int32(0); i < d.nbuf; i++ {
		d.buf[i] = d.buf[i+nr]
	}
	if err != nil && (d.err == nil || d.err == io.EOF) {
		d.err = err
	}
	if d.outOff < int32(len(d.out)) {

		return n, nil
	}
	return n, d.err
}

type newlineFilteringReader struct {
	wrapped io.Reader
}

func stripNewlines(dst []byte, src []byte) (n int32) {
	var offset int32 = 0
	_ = offset
	for _, b := range src {
		_ = b
		if b == '\r' || b == '\n' {
			continue
		}
		dst[offset] = b
		offset++
	}
	return offset
}

func (r *newlineFilteringReader) Read(p []byte) (n int32, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*newlineFilteringReader).Read called on nil"))
	}
	var err error
	_ = err
	n, err = r.wrapped.Read(p)
	for n > 0 {
		s := moxierun.Reslice(p, int32(0), int32(n))
		_ = s
		offset := stripNewlines(s, s)
		_ = offset
		if err != nil || offset > 0 {
			return offset, err
		}

		n, err = r.wrapped.Read(p)
	}
	return n, err
}

func NewDecoder(enc *Encoding, r io.Reader) (dec io.Reader) {
	return &decoder{enc: enc, r: &newlineFilteringReader{r}, buf: make([]byte, 1024), outbuf: make([]byte, 640)}
}

func (enc *Encoding) DecodedLen(n int32) (out int32) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base32.(*Encoding).DecodedLen called on nil"))
	}
	return decodedLen(n, enc.padChar)
}

func decodedLen(n int32, padChar rune) (out int32) {
	if padChar == NoPadding {
		return n/8*5 + n%8*5/8
	}
	return n / 8 * 5
}

//mxtogo:generated stringer
func (v Encoding) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v encoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v decoder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v newlineFilteringReader) String() string {
	return string(moxierun.Render(v))
}
