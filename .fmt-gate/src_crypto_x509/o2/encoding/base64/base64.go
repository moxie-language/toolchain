package base64

import (
	"moxieout/internal/byteorder"
	"moxieout/io"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/strconv"
)

type Encoding struct {
	encode    []byte
	decodeMap []byte
	padChar   rune
	strict    bool
}

var StdPadding rune = '='

var NoPadding rune = -1

var decodeMapInitialize = []byte(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Lit(""), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")), moxierun.Lit("\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff")))

var invalidIndex = uint8(0xff)

func NewEncoding(alphabet []byte) (enc *Encoding) {
	if int32(len(alphabet)) != 64 {
		moxierun.Fatal(moxierun.Lit("encoding alphabet is not 64-bytes long"))
	}
	e := &Encoding{encode: make([]byte, 64), decodeMap: make([]byte, 256)}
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

func (enc *Encoding) WithPadding(padding rune) (out *Encoding) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).WithPadding called on nil"))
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

func (enc *Encoding) Strict() (out *Encoding) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).Strict called on nil"))
	}
	e := *enc
	_ = e
	e.strict = true
	return &e
}

func StdEncoding() (enc *Encoding) {
	return NewEncoding(moxierun.Lit("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"))
}

func URLEncoding() (enc *Encoding) {
	return NewEncoding(moxierun.Lit("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"))
}

func RawStdEncoding() (enc *Encoding) {
	return func() *Encoding {
		__moxie_recv := StdEncoding()
		_ = __moxie_recv
		return __moxie_recv.WithPadding(NoPadding)
	}()
}

func RawURLEncoding() (enc *Encoding) {
	return func() *Encoding {
		__moxie_recv := URLEncoding()
		_ = __moxie_recv
		return __moxie_recv.WithPadding(NoPadding)
	}()
}

func (enc *Encoding) Encode(dst []byte, src []byte) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).Encode called on nil"))
	}
	enc.EncodeFrom(dst, 0, src, 0, int32(len(src)))
}

func (enc *Encoding) EncodeFrom(dst []byte, doff int32, src []byte, soff int32, n int32) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).EncodeFrom called on nil"))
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
	stop := soff + (n/3)*3
	_ = stop
	for si < stop {

		v3 := uint32(src[si+0])<<16 | uint32(src[si+1])<<8 | uint32(src[si+2])
		_ = v3
		dst[di+0] = enc.encode[v3>>18&0x3F]
		dst[di+1] = enc.encode[v3>>12&0x3F]
		dst[di+2] = enc.encode[v3>>6&0x3F]
		dst[di+3] = enc.encode[v3&0x3F]
		si += 3
		di += 4
	}
	remain := end - si
	_ = remain
	if remain == 0 {
		return
	}

	val := uint32(src[si+0]) << 16
	_ = val
	if remain == 2 {
		val |= uint32(src[si+1]) << 8
	}
	dst[di+0] = enc.encode[val>>18&0x3F]
	dst[di+1] = enc.encode[val>>12&0x3F]
	switch remain {
	case 2:
		dst[di+2] = enc.encode[val>>6&0x3F]
		if enc.padChar != NoPadding {
			dst[di+3] = byte(enc.padChar)
		}
	case 1:
		if enc.padChar != NoPadding {
			dst[di+2] = byte(enc.padChar)
			dst[di+3] = byte(enc.padChar)
		}
	}
}

func (enc *Encoding) AppendEncode(dst []byte, src []byte) (out []byte) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).AppendEncode called on nil"))
	}
	n := enc.EncodedLen(int32(len(src)))
	_ = n
	if int32(cap(dst))-int32(len(dst)) < n {
		dst = moxierun.Push(make([]byte, 0, int32(len(dst))+n), dst...)
	}
	var base int32 = int32(len(dst))
	_ = base
	dst = moxierun.Resize(dst, base+n)
	enc.EncodeFrom(dst, base, src, 0, int32(len(src)))
	return []byte(dst)
}

func (enc *Encoding) EncodeToString(src []byte) (out []byte) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).EncodeToString called on nil"))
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
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*encoder).Write called on nil"))
	}
	if e.err != nil {
		return 0, e.err
	}

	off := int32(0)
	_ = off

	if e.nbuf > 0 {
		var i int32
		_ = i
		for i = 0; i < int32(len(p)) && e.nbuf < 3; i++ {
			e.buf[e.nbuf] = p[i]
			e.nbuf++
		}
		n += i
		off = i
		if e.nbuf < 3 {
			return n, err
		}
		e.enc.Encode(e.out, e.buf)
		if _, e.err = e.w.Write(moxierun.Reslice(e.out, int32(0), int32(4))); e.err != nil {
			return n, e.err
		}
		e.nbuf = 0
	}

	var nn int32
	_ = nn
	for int32(len(p))-off >= 3 {
		nn = int32(len(e.out)) / 4 * 3
		if nn > int32(len(p))-off {
			nn = int32(len(p)) - off
			nn -= nn % 3
		}
		e.enc.EncodeFrom(e.out, 0, p, off, nn)
		if _, e.err = e.w.Write(moxierun.Reslice(e.out, int32(0), int32(nn/3*4))); e.err != nil {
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
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*encoder).Close called on nil"))
	}

	if e.err == nil && e.nbuf > 0 {
		e.enc.EncodeFrom(e.out, 0, e.buf, 0, e.nbuf)
		_, e.err = e.w.Write(moxierun.Reslice(e.out, int32(0), int32(e.enc.EncodedLen(e.nbuf))))
		e.nbuf = 0
	}
	return e.err
}

func NewEncoder(enc *Encoding, w io.Writer) (out io.WriteCloser) {
	return &encoder{enc: enc, w: w, buf: make([]byte, 3), out: make([]byte, 1024)}
}

func (enc *Encoding) EncodedLen(n int32) (out int32) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).EncodedLen called on nil"))
	}
	if enc.padChar == NoPadding {
		return n/3*4 + (n%3*8+5)/6
	}
	return (n + 2) / 3 * 4
}

type CorruptInputError int64

func (e CorruptInputError) Error() (msg string) {
	return string(moxierun.Concat(moxierun.Lit("illegal base64 data at input byte "), []byte(strconv.FormatInt(int64(e), 10))))
}

func (e CorruptInputError) String() (s string) { return string(e.Error()) }

func corruptInputError(n int32) (cerr error) {
	ce := CorruptInputError(n)
	_ = ce
	cerr = &ce
	return
}

func (enc *Encoding) decodeQuantum(dst []byte, doff int32, src []byte, si int32, sn int32) (nsi int32, n int32, err error) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).decodeQuantum called on nil"))
	}

	dbuf := make([]byte, 4)
	_ = dbuf
	dlen := int32(4)
	_ = dlen

	_ = enc.decodeMap
	for j := int32(0); j < int32(len(dbuf)); j++ {
		if sn == si {
			switch {
			case j == 0:
				return si, 0, nil
			case j == 1, enc.padChar != NoPadding:
				return si, 0, corruptInputError(si - j)
			}
			dlen = j
			break
		}
		in := src[si]
		_ = in
		si++
		out := enc.decodeMap[in]
		_ = out
		if out != 0xff {
			dbuf[j] = out
			continue
		}
		if in == '\n' || in == '\r' {
			j--
			continue
		}
		if rune(in) != enc.padChar {
			return si, 0, corruptInputError(si - 1)
		}

		switch j {
		case 0, 1:

			return si, 0, corruptInputError(si - 1)
		case 2:

			for si < sn && (src[si] == '\n' || src[si] == '\r') {
				si++
			}
			if si == sn {

				return si, 0, corruptInputError(sn)
			}
			if rune(src[si]) != enc.padChar {

				return si, 0, corruptInputError(si - 1)
			}
			si++
		}

		for si < sn && (src[si] == '\n' || src[si] == '\r') {
			si++
		}
		if si < sn {

			err = corruptInputError(si)
		}
		dlen = j
		break
	}

	val := uint32(dbuf[0])<<18 | uint32(dbuf[1])<<12 | uint32(dbuf[2])<<6 | uint32(dbuf[3])
	_ = val
	dbuf[2], dbuf[1], dbuf[0] = byte(val>>0), byte(val>>8), byte(val>>16)
	switch dlen {
	case 4:
		dst[doff+2] = dbuf[2]
		dbuf[2] = 0
		dst[doff+1] = dbuf[1]
		if enc.strict && dbuf[2] != 0 {
			return si, 0, corruptInputError(si - 1)
		}
		dbuf[1] = 0
		dst[doff+0] = dbuf[0]
		if enc.strict && (dbuf[1] != 0 || dbuf[2] != 0) {
			return si, 0, corruptInputError(si - 2)
		}
	case 3:
		dst[doff+1] = dbuf[1]
		if enc.strict && dbuf[2] != 0 {
			return si, 0, corruptInputError(si - 1)
		}
		dbuf[1] = 0
		dst[doff+0] = dbuf[0]
		if enc.strict && (dbuf[1] != 0 || dbuf[2] != 0) {
			return si, 0, corruptInputError(si - 2)
		}
	case 2:
		dst[doff+0] = dbuf[0]
		if enc.strict && (dbuf[1] != 0 || dbuf[2] != 0) {
			return si, 0, corruptInputError(si - 2)
		}
	}
	return si, dlen - 1, err
}

func (enc *Encoding) AppendDecode(dst []byte, src []byte) (out []byte, derr error) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).AppendDecode called on nil"))
	}
	var n int32 = int32(len(src))
	_ = n
	for n > 0 && rune(src[n-1]) == enc.padChar {
		n--
	}
	n = decodedLen(n, NoPadding)
	if int32(cap(dst))-int32(len(dst)) < n {
		dst = moxierun.Push(make([]byte, 0, int32(len(dst))+n), dst...)
	}
	var base int32 = int32(len(dst))
	_ = base
	dst = moxierun.Resize(dst, base+n)
	n, err := enc.DecodeAt(dst, base, src)
	_ = n
	_ = err
	return []byte(moxierun.Reslice(dst, int32(0), int32(base+n))), err
}

func (enc *Encoding) DecodeString(s []byte) (out []byte, derr error) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).DecodeString called on nil"))
	}
	dbuf := make([]byte, enc.DecodedLen(int32(len(s))))
	_ = dbuf
	n, err := enc.Decode(dbuf, []byte(s))
	_ = n
	_ = err
	return []byte(moxierun.Reslice(dbuf, int32(0), int32(n))), err
}

type decoder struct {
	err     error
	readErr error
	enc     *Encoding
	r       io.Reader
	buf     []byte
	nbuf    int32
	out     []byte
	outOff  int32
	outbuf  []byte
}

func (d *decoder) Read(p []byte) (n int32, err error) {
	if d == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*decoder).Read called on nil"))
	}

	if d.outOff < int32(len(d.out)) {
		n = mxutil.CopyFrom(p, d.out, d.outOff)
		d.outOff += n
		return n, nil
	}
	if d.err != nil {
		return 0, d.err
	}

	var nn int32
	_ = nn
	for d.nbuf < 4 && d.readErr == nil {
		nn = int32(len(p)) / 3 * 4
		if nn < 4 {
			nn = 4
		}
		if nn > int32(len(d.buf)) {
			nn = int32(len(d.buf))
		}
		nn, d.readErr = d.r.Read(moxierun.Reslice(d.buf, int32(d.nbuf), int32(nn)))
		d.nbuf += nn
	}
	if d.nbuf < 4 {
		if d.enc.padChar == NoPadding && d.nbuf > 0 {

			var fw int32
			_ = fw
			fw, d.err = d.enc.Decode(d.outbuf, moxierun.Reslice(d.buf, int32(0), int32(d.nbuf)))
			d.nbuf = 0
			d.out = moxierun.Reslice(d.outbuf, int32(0), int32(fw))
			d.outOff = 0
			n = mxutil.CopyFrom(p, d.out, d.outOff)
			d.outOff += n
			if n > 0 || int32(len(p)) == 0 && int32(len(d.out))-d.outOff > 0 {
				return n, nil
			}
			if d.err != nil {
				return 0, d.err
			}
		}
		d.err = d.readErr
		if d.err == io.EOF && d.nbuf > 0 {
			d.err = io.ErrUnexpectedEOF
		}
		return 0, d.err
	}

	nr := d.nbuf / 4 * 4
	_ = nr
	nw := d.nbuf / 4 * 3
	_ = nw
	if nw > int32(len(p)) {
		nw, d.err = d.enc.decodeAtLen(d.outbuf, 0, d.buf, nr)
		d.out = moxierun.Reslice(d.outbuf, int32(0), int32(nw))
		d.outOff = 0
		n = mxutil.CopyFrom(p, d.out, d.outOff)
		d.outOff += n
	} else {
		n, d.err = d.enc.decodeAtLen(p, 0, d.buf, nr)
	}
	d.nbuf -= nr

	for k := int32(0); k < d.nbuf; k++ {
		d.buf[k] = d.buf[nr+k]
	}
	return n, d.err
}

func (enc *Encoding) Decode(dst []byte, src []byte) (n int32, err error) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).Decode called on nil"))
	}
	return enc.DecodeAt(dst, 0, src)
}

func (enc *Encoding) DecodeAt(dst []byte, doff int32, src []byte) (n int32, err error) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).DecodeAt called on nil"))
	}
	return enc.decodeAtLen(dst, doff, src, int32(len(src)))
}

func (enc *Encoding) decodeAtLen(dst []byte, doff int32, src []byte, sn int32) (n int32, err error) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).decodeAtLen called on nil"))
	}
	if sn == 0 {
		return 0, nil
	}

	_ = enc.decodeMap

	n = doff
	var si int32 = 0
	_ = si
	for strconv.IntSize >= 64 && sn-si >= 8 && int32(len(dst))-n >= 8 {
		if dn, ok := assemble64(enc.decodeMap[src[si+0]], enc.decodeMap[src[si+1]], enc.decodeMap[src[si+2]], enc.decodeMap[src[si+3]], enc.decodeMap[src[si+4]], enc.decodeMap[src[si+5]], enc.decodeMap[src[si+6]], enc.decodeMap[src[si+7]]); ok {
			byteorder.BEPutUint64At(dst, n, dn)
			n += 6
			si += 8
		} else {
			var ninc int32
			_ = ninc
			si, ninc, err = enc.decodeQuantum(dst, n, src, si, sn)
			n += ninc
			if err != nil {
				return n - doff, err
			}
		}
	}
	for sn-si >= 4 && int32(len(dst))-n >= 4 {
		if dn, ok := assemble32(enc.decodeMap[src[si+0]], enc.decodeMap[src[si+1]], enc.decodeMap[src[si+2]], enc.decodeMap[src[si+3]]); ok {
			byteorder.BEPutUint32At(dst, n, dn)
			n += 3
			si += 4
		} else {
			var ninc int32
			_ = ninc
			si, ninc, err = enc.decodeQuantum(dst, n, src, si, sn)
			n += ninc
			if err != nil {
				return n - doff, err
			}
		}
	}
	for si < sn {
		var ninc int32
		_ = ninc
		si, ninc, err = enc.decodeQuantum(dst, n, src, si, sn)
		n += ninc
		if err != nil {
			return n - doff, err
		}
	}
	return n - doff, err
}

func assemble32(n1 byte, n2 byte, n3 byte, n4 byte) (dn uint32, ok bool) {

	if n1|n2|n3|n4 == 0xff {
		return 0, false
	}
	return uint32(n1)<<26 | uint32(n2)<<20 | uint32(n3)<<14 | uint32(n4)<<8, true
}

func assemble64(n1 byte, n2 byte, n3 byte, n4 byte, n5 byte, n6 byte, n7 byte, n8 byte) (dn uint64, ok bool) {

	if n1|n2|n3|n4|n5|n6|n7|n8 == 0xff {
		return 0, false
	}
	return uint64(n1)<<58 | uint64(n2)<<52 | uint64(n3)<<46 | uint64(n4)<<40 | uint64(n5)<<34 | uint64(n6)<<28 | uint64(n7)<<22 | uint64(n8)<<16, true
}

type newlineFilteringReader struct {
	wrapped io.Reader
}

func (r *newlineFilteringReader) Read(p []byte) (nread int32, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*newlineFilteringReader).Read called on nil"))
	}
	n, err := r.wrapped.Read(p)
	_ = n
	_ = err
	for n > 0 {
		var offset int32 = 0
		_ = offset
		for __moxie_i, b := range moxierun.Reslice(p, int32(0), int32(n)) {
			_ = __moxie_i
			_ = b
			var i int32 = int32(__moxie_i)
			_ = i
			if b != '\r' && b != '\n' {
				if i != offset {
					p[offset] = b
				}
				offset++
			}
		}
		if offset > 0 {
			return offset, err
		}

		n, err = r.wrapped.Read(p)
	}
	return n, err
}

func NewDecoder(enc *Encoding, r io.Reader) (dec io.Reader) {
	return &decoder{enc: enc, r: &newlineFilteringReader{r}, buf: make([]byte, 1024), outbuf: make([]byte, 768)}
}

func (enc *Encoding) DecodedLen(n int32) (out int32) {
	if enc == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: base64.(*Encoding).DecodedLen called on nil"))
	}
	return decodedLen(n, enc.padChar)
}

func decodedLen(n int32, padChar rune) (out int32) {
	if padChar == NoPadding {

		return n/4*3 + n%4*6/8
	}

	return n / 4 * 3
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
