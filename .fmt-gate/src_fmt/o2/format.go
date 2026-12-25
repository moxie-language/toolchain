package fmt

import (
	"moxieout/moxierun"
	"moxieout/strconv"
	"moxieout/unicode/utf8"
)

var ldigits = moxierun.Lit("0123456789abcdefx")

var udigits = moxierun.Lit("0123456789ABCDEFX")

var signed = true

var unsigned = false

type fmtFlags struct {
	widPresent  bool
	precPresent bool
	minus       bool
	plus        bool
	sharp       bool
	space       bool
	zero        bool
	plusV       bool
	sharpV      bool
}

type fmt struct {
	buf *[]byte
	fmtFlags
	wid    int32
	prec   int32
	intbuf []byte
}

func (f *fmt) clearflags() {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).clearflags called on nil"))
	}
	f.fmtFlags = fmtFlags{}
	f.wid = 0
	f.prec = 0
}

func (f *fmt) init(buf *[]byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).init called on nil"))
	}
	f.buf = buf
	f.clearflags()
}

func (f *fmt) writePadding(n int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).writePadding called on nil"))
	}
	if n <= 0 {

		return
	}
	buf := *f.buf
	_ = buf
	var oldLen int32 = int32(len(buf))
	_ = oldLen
	var newLen int32 = oldLen + n
	_ = newLen

	if newLen > int32(cap(buf)) {
		buf = make([]byte, int32(cap(buf))*2+n)
		copy(buf, *f.buf)
	}

	padByte := byte(' ')
	_ = padByte

	if f.zero && !f.minus {
		padByte = byte('0')
	}

	buf = moxierun.Resize(buf, newLen)
	for i := int32(oldLen); i < newLen; i++ {
		buf[i] = padByte
	}
	*f.buf = buf
}

func (f *fmt) pad(b []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).pad called on nil"))
	}
	if !f.widPresent || f.wid == 0 {
		*f.buf = bufWrite(*f.buf, b)
		return
	}
	width := f.wid - utf8.RuneCount(b)
	_ = width
	if !f.minus {

		f.writePadding(width)
		*f.buf = bufWrite(*f.buf, b)
	} else {

		*f.buf = bufWrite(*f.buf, b)
		f.writePadding(width)
	}
}

func (f *fmt) padString(s []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).padString called on nil"))
	}
	if !f.widPresent || f.wid == 0 {
		*f.buf = bufWriteString(*f.buf, s)
		return
	}
	width := f.wid - utf8.RuneCountInString(s)
	_ = width
	if !f.minus {

		f.writePadding(width)
		*f.buf = bufWriteString(*f.buf, s)
	} else {

		*f.buf = bufWriteString(*f.buf, s)
		f.writePadding(width)
	}
}

func (f *fmt) fmtBoolean(v bool) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).fmtBoolean called on nil"))
	}
	if v {
		f.padString(moxierun.Lit("true"))
	} else {
		f.padString(moxierun.Lit("false"))
	}
}

func (f *fmt) fmtUnicode(u uint64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).fmtUnicode called on nil"))
	}
	buf := moxierun.Reslice(f.intbuf, int32(0), int32(len(f.intbuf)))
	_ = buf
	var prec int32 = 4
	_ = prec
	if f.precPresent && f.prec > 4 {
		prec = f.prec
		var width int32 = 2 + prec + 2 + utf8.UTFMax + 1
		_ = width
		if width > int32(len(buf)) {
			buf = make([]byte, width)
		}
	}
	var i int32 = int32(len(buf))
	_ = i

	if f.sharp && u <= uint64(utf8.MaxRune) && strconv.IsPrint(rune(u)) {
		i--
		buf[i] = '\''
		i -= utf8.RuneLen(rune(u))
		utf8.EncodeRuneAt(buf, i, rune(u))
		i--
		buf[i] = '\''
		i--
		buf[i] = ' '
	}

	for u >= 16 {
		i--
		buf[i] = udigits[u&0xF]
		prec--
		u >>= 4
	}
	i--
	buf[i] = udigits[u]
	prec--

	for prec > 0 {
		i--
		buf[i] = '0'
		prec--
	}

	i--
	buf[i] = '+'
	i--
	buf[i] = 'U'
	oldZero := f.zero
	_ = oldZero
	f.zero = false
	f.pad(moxierun.Reslice(buf, int32(i), int32(len(buf))))
	f.zero = oldZero
}

func (f *fmt) fmtInteger(u uint64, base int32, isSigned bool, verb rune, digits []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).fmtInteger called on nil"))
	}
	var prevZero bool
	_ = prevZero
	negative := isSigned && int64(u) < 0
	_ = negative
	if negative {
		u = -u
	}
	buf := moxierun.Reslice(f.intbuf, int32(0), int32(len(f.intbuf)))
	_ = buf

	if f.widPresent || f.precPresent {

		width := 3 + f.wid + f.prec
		_ = width
		if width > int32(len(buf)) {

			buf = make([]byte, width)
		}
	}
	var prec int32 = 0
	_ = prec
	if f.precPresent {
		prec = f.prec

		if prec == 0 && u == 0 {
			prevZero = f.zero
			f.zero = false
			f.writePadding(f.wid)
			f.zero = prevZero
			return
		}
	} else if f.zero && !f.minus && f.widPresent {

		prec = f.wid
		if negative || f.plus || f.space {
			prec--
		}
	}
	var i int32 = int32(len(buf))
	_ = i
	var next uint64
	_ = next

	switch base {
	case 10:
		for u >= 10 {
			i--
			next = u / 10
			buf[i] = byte('0' + u - next*10)
			u = next
		}
	case 16:
		for u >= 16 {
			i--
			buf[i] = digits[u&0xF]
			u >>= 4
		}
	case 8:
		for u >= 8 {
			i--
			buf[i] = byte('0' + u&7)
			u >>= 3
		}
	case 2:
		for u >= 2 {
			i--
			buf[i] = byte('0' + u&1)
			u >>= 1
		}
	default:
		moxierun.Fatal(moxierun.Lit("fmt: unknown base; can't happen"))
	}
	i--
	buf[i] = digits[u]
	for i > 0 && prec > int32(len(buf))-i {
		i--
		buf[i] = '0'
	}

	if f.sharp {
		switch base {
		case 2:

			i--
			buf[i] = 'b'
			i--
			buf[i] = '0'
		case 8:
			if buf[i] != '0' {
				i--
				buf[i] = '0'
			}
		case 16:

			i--
			buf[i] = digits[16]
			i--
			buf[i] = '0'
		}
	}
	if verb == 'O' {
		i--
		buf[i] = 'o'
		i--
		buf[i] = '0'
	}
	if negative {
		i--
		buf[i] = '-'
	} else if f.plus {
		i--
		buf[i] = '+'
	} else if f.space {
		i--
		buf[i] = ' '
	}

	prevZero = f.zero
	f.zero = false
	f.pad(moxierun.Reslice(buf, int32(i), int32(len(buf))))
	f.zero = prevZero
}

func (f *fmt) truncateString(s []byte) (ret []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).truncateString called on nil"))
	}
	if f.precPresent {
		n := f.prec
		_ = n
		for __moxie_i := range s {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			n--
			if n < 0 {
				return []byte(moxierun.Reslice(s, int32(0), int32(i)))
			}
		}
	}
	return []byte(s)
}

func (f *fmt) truncate(b []byte) (ret []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).truncate called on nil"))
	}
	if f.precPresent {
		n := f.prec
		_ = n
		for i := int32(0); i < int32(len(b)); {
			n--
			if n < 0 {
				return []byte(moxierun.Reslice(b, int32(0), int32(i)))
			}
			var wid int32 = 1
			_ = wid
			if b[i] >= utf8.RuneSelf {
				_, wid = utf8.DecodeRune(moxierun.Reslice(b, int32(i), int32(len(b))))
			}
			i += wid
		}
	}
	return []byte(b)
}

func (f *fmt) fmtS(s []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).fmtS called on nil"))
	}
	s = f.truncateString(s)
	f.padString(s)
}

func (f *fmt) fmtBs(b []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).fmtBs called on nil"))
	}
	b = f.truncate(b)
	f.pad(b)
}

func (f *fmt) fmtSbx(s []byte, b []byte, digits []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).fmtSbx called on nil"))
	}
	var length int32 = int32(len(b))
	_ = length
	if moxierun.BytesEqual(b, nil) {

		length = int32(len(s))
	}

	if f.precPresent && f.prec < length {
		length = f.prec
	}
	var width int32 = 2 * length
	_ = width
	if width > 0 {
		if f.space {

			if f.sharp {
				width *= 2
			}

			width += length - 1
		} else if f.sharp {

			width += 2
		}
	} else {

		if f.widPresent {
			f.writePadding(f.wid)
		}
		return
	}

	if f.widPresent && f.wid > width && !f.minus {
		f.writePadding(f.wid - width)
	}

	buf := *f.buf
	_ = buf
	if f.sharp {

		buf = moxierun.Push(buf, '0', digits[16])
	}
	var c byte
	_ = c
	for i := int32(0); i < length; i++ {
		if f.space && i > 0 {

			buf = moxierun.Push(buf, ' ')
			if f.sharp {

				buf = moxierun.Push(buf, '0', digits[16])
			}
		}
		if !moxierun.BytesEqual(b, nil) {
			c = b[i]
		} else {
			c = s[i]
		}

		buf = moxierun.Push(buf, digits[c>>4], digits[c&0xF])
	}
	*f.buf = buf

	if f.widPresent && f.wid > width && f.minus {
		f.writePadding(f.wid - width)
	}
}

func (f *fmt) fmtSx(s []byte, digits []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).fmtSx called on nil"))
	}
	f.fmtSbx(s, nil, digits)
}

func (f *fmt) fmtBx(b []byte, digits []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).fmtBx called on nil"))
	}
	f.fmtSbx(moxierun.Lit(""), b, digits)
}

func (f *fmt) fmtQ(s []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).fmtQ called on nil"))
	}
	s = f.truncateString(s)
	if f.sharp && strconv.CanBackquote(s) {
		f.padString(moxierun.ConcatN([][]byte{moxierun.Lit("`"), []byte(s), moxierun.Lit("`")}))
		return
	}
	buf := moxierun.Resize(f.intbuf, 0)
	_ = buf
	if f.plus {
		f.pad(strconv.AppendQuoteToASCII(buf, s))
	} else {
		f.pad(strconv.AppendQuote(buf, s))
	}
}

func (f *fmt) fmtC(c uint64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).fmtC called on nil"))
	}

	r := rune(c)
	_ = r
	if c > uint64(utf8.MaxRune) {
		r = utf8.RuneError
	}
	buf := moxierun.Resize(f.intbuf, 0)
	_ = buf
	f.pad(utf8.AppendRune(buf, r))
}

func (f *fmt) fmtQc(c uint64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).fmtQc called on nil"))
	}
	r := rune(c)
	_ = r
	if c > uint64(utf8.MaxRune) {
		r = utf8.RuneError
	}
	buf := moxierun.Resize(f.intbuf, 0)
	_ = buf
	if f.plus {
		f.pad(strconv.AppendQuoteRuneToASCII(buf, r))
	} else {
		f.pad(strconv.AppendQuoteRune(buf, r))
	}
}

func (f *fmt) fmtFloat(v float64, size int32, verb rune, prec int32) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: fmt.(*fmt).fmtFloat called on nil"))
	}

	if f.precPresent {
		prec = f.prec
	}

	num := strconv.AppendFloat(moxierun.Reslice(f.intbuf, int32(0), int32(1)), v, byte(verb), prec, size)
	_ = num
	if num[1] == '-' || num[1] == '+' {
		num = moxierun.Reslice(num, int32(1), int32(len(num)))
	} else {
		num[0] = '+'
	}

	if f.space && num[0] == '+' && !f.plus {
		num[0] = ' '
	}

	if num[1] == 'I' || num[1] == 'N' {
		oldZero := f.zero
		_ = oldZero
		f.zero = false

		if num[1] == 'N' && !f.space && !f.plus {
			num = moxierun.Reslice(num, int32(1), int32(len(num)))
		}
		f.pad(num)
		f.zero = oldZero
		return
	}

	if f.sharp && verb != 'b' {
		var digits int32 = 0
		_ = digits
		switch verb {
		case 'v', 'g', 'G', 'x':
			digits = prec

			if digits == -1 {
				digits = 6
			}
		}

		tail := make([]byte, 0, 6)
		_ = tail
		hasDecimalPoint := false
		_ = hasDecimalPoint
		sawNonzeroDigit := false
		_ = sawNonzeroDigit

		for i := int32(1); i < int32(len(num)); i++ {
			switch num[i] {
			case '.':
				hasDecimalPoint = true
			case 'p', 'P':
				tail = moxierun.Push(tail, moxierun.Reslice(num, int32(i), int32(len(num)))...)
				num = moxierun.Resize(num, i)
			case 'e', 'E':
				if verb != 'x' && verb != 'X' {
					tail = moxierun.Push(tail, moxierun.Reslice(num, int32(i), int32(len(num)))...)
					num = moxierun.Resize(num, i)
				} else {
					if num[i] != '0' {
						sawNonzeroDigit = true
					}
					if sawNonzeroDigit {
						digits--
					}
				}
			default:
				if num[i] != '0' {
					sawNonzeroDigit = true
				}

				if sawNonzeroDigit {
					digits--
				}
			}
		}
		if !hasDecimalPoint {

			if int32(len(num)) == 2 && num[1] == '0' {
				digits--
			}
			num = moxierun.Push(num, '.')
		}
		for digits > 0 {
			num = moxierun.Push(num, '0')
			digits--
		}
		num = moxierun.Push(num, tail...)
	}

	if f.plus || num[0] != '+' {

		if f.zero && !f.minus && f.widPresent && f.wid > int32(len(num)) {
			*f.buf = bufWriteByte(*f.buf, num[0])
			f.writePadding(f.wid - int32(len(num)))
			*f.buf = bufWrite(*f.buf, moxierun.Reslice(num, int32(1), int32(len(num))))
			return
		}
		f.pad(num)
		return
	}

	f.pad(moxierun.Reslice(num, int32(1), int32(len(num))))
}

//mxtogo:generated stringer
func (v fmtFlags) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v fmt) String() string {
	return string(moxierun.Render(v))
}
