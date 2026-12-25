package tar

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/strconv"
	"moxieout/time"
)

func hasNUL(s []byte) (ok bool) { return bytes.Contains([]byte(s), moxierun.Lit("\x00")) }

func isASCII(s []byte) (ok bool) {
	for _, c := range s {
		_ = c
		if c >= 0x80 || c == 0x00 {
			return false
		}
	}
	return true
}

func toASCII(s []byte) (out []byte) {
	if isASCII(s) {
		return []byte(s)
	}
	b := make([]byte, 0, int32(len(s)))
	_ = b
	for _, c := range s {
		_ = c
		if c < 0x80 && c != 0x00 {
			b = moxierun.Push(b, byte(c))
		}
	}
	return []byte(b)
}

type parser struct {
	err error
}

type formatter struct {
	err error
}

func (*parser) parseString(b []byte) (out []byte) {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		return []byte(moxierun.Reslice(b, int32(0), int32(i)))
	}
	return []byte(b)
}

func (f *formatter) formatString(b []byte, s []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*formatter).formatString called on nil"))
	}
	if int32(len(s)) > int32(len(b)) {
		f.err = ErrFieldTooLong
	}
	copy(b, s)
	if int32(len(s)) < int32(len(b)) {
		b[int32(len(s))] = 0
	}

	if int32(len(s)) > int32(len(b)) && b[int32(len(b))-1] == '/' {
		var n int32 = int32(len(bytes.TrimRight([]byte(s[:int32(len(b))-1]), moxierun.Lit("/"))))
		_ = n
		b[n] = 0
	}
}

func (f *formatter) formatStringASCII(b []byte, s []byte) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*formatter).formatStringASCII called on nil"))
	}
	f.formatString(b, toASCII(s))
}

func fitsInBase256(n int32, x int64) (ok bool) {
	binBits := uint32(n-1) * 8
	_ = binBits
	return n >= 9 || (x >= -1<<binBits && x < 1<<binBits)
}

func (p *parser) parseNumeric(b []byte) (out int64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*parser).parseNumeric called on nil"))
	}

	if int32(len(b)) > 0 && b[0]&0x80 != 0 {

		var inv byte
		_ = inv
		if b[0]&0x40 != 0 {
			inv = 0xff
		}
		var x uint64
		_ = x
		for __moxie_i, c := range b {
			_ = __moxie_i
			_ = c
			var i int32 = int32(__moxie_i)
			_ = i
			c ^= inv
			if i == 0 {
				c &= 0x7f
			}
			if (x >> 56) > 0 {
				p.err = ErrHeader
				return 0
			}
			x = x<<8 | uint64(c)
		}
		if (x >> 63) > 0 {
			p.err = ErrHeader
			return 0
		}
		if inv == 0xff {
			return ^int64(x)
		}
		return int64(x)
	}

	return p.parseOctal(b)
}

func (f *formatter) formatNumeric(b []byte, x int64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*formatter).formatNumeric called on nil"))
	}
	if fitsInOctal(int32(len(b)), x) {
		f.formatOctal(b, x)
		return
	}
	if fitsInBase256(int32(len(b)), x) {
		for i := int32(int32(len(b)) - 1); i >= 0; i-- {
			b[i] = byte(x)
			x >>= 8
		}
		b[0] |= 0x80
		return
	}
	f.formatOctal(b, 0)
	f.err = ErrFieldTooLong
}

func (p *parser) parseOctal(b []byte) (out int64) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*parser).parseOctal called on nil"))
	}

	b = bytes.Trim(b, moxierun.Lit(" \x00"))
	if int32(len(b)) == 0 {
		return 0
	}
	x, perr := strconv.ParseUint([]byte(p.parseString(b)), 8, 64)
	_ = x
	_ = perr
	if perr != nil {
		p.err = ErrHeader
	}
	return int64(x)
}

func (f *formatter) formatOctal(b []byte, x int64) {
	if f == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: tar.(*formatter).formatOctal called on nil"))
	}
	if !fitsInOctal(int32(len(b)), x) {
		x = 0
		f.err = ErrFieldTooLong
	}
	s := strconv.FormatInt(x, 8)
	_ = s

	if n := int32(int32(len(b)) - int32(len(s)) - 1); n > 0 {
		s = moxierun.Concat([]byte(bytes.Repeat(moxierun.Lit("0"), n)), []byte(s))
	}
	f.formatString(b, s)
}

func fitsInOctal(n int32, x int64) (ok bool) {
	octBits := uint32(n-1) * 3
	_ = octBits
	return x >= 0 && (n >= 22 || x < 1<<octBits)
}

func parsePAXTime(s []byte) (t time.Time, rerr error) {
	var maxNanoSecondDigits int32 = 9
	_ = maxNanoSecondDigits

	ss, sn, _ := bytes.Cut([]byte(s), moxierun.Lit("."))
	_ = ss
	_ = sn

	secs, err := strconv.ParseInt(ss, 10, 64)
	_ = secs
	_ = err
	if err != nil {
		return time.Time{}, ErrHeader
	}
	if int32(len(sn)) == 0 {
		return time.Unix(secs, 0), nil
	}

	if int32(len(bytes.Trim(sn, moxierun.Lit("0123456789")))) != 0 {
		return time.Time{}, ErrHeader
	}
	if int32(len(sn)) < maxNanoSecondDigits {
		sn = moxierun.Concat([]byte(sn), []byte(bytes.Repeat(moxierun.Lit("0"), maxNanoSecondDigits-int32(len(sn)))))
	} else {
		sn = moxierun.Reslice(sn, int32(0), int32(maxNanoSecondDigits))
	}
	nsecs, _ := strconv.ParseInt(sn, 10, 64)
	_ = nsecs
	if int32(len(ss)) > 0 && ss[0] == '-' {
		return time.Unix(secs, -1*nsecs), nil
	}
	return time.Unix(secs, nsecs), nil
}

func formatPAXTime(ts time.Time) (s []byte) {
	secs, nsecs := ts.Unix(), ts.Nanosecond()
	_ = secs
	_ = nsecs
	if nsecs == 0 {
		return []byte(strconv.FormatInt(secs, 10))
	}

	sign := moxierun.Lit("")
	_ = sign
	if secs < 0 {
		sign = moxierun.Lit("-")
		secs = -(secs + 1)
		nsecs = -(nsecs - 1e9)
	}
	return []byte(bytes.TrimRight(fmt.Sprintf(moxierun.Lit("%s%d.%09d"), sign, secs, nsecs), moxierun.Lit("0")))
}

func parsePAXRecord(s []byte) (k []byte, v []byte, r []byte, err error) {

	nStr, rest, ok := bytes.Cut([]byte(s), moxierun.Lit(" "))
	_ = nStr
	_ = rest
	_ = ok
	if !ok {
		return moxierun.Lit(""), moxierun.Lit(""), []byte(s), ErrHeader
	}

	n, perr := strconv.ParseInt(nStr, 10, 0)
	_ = n
	_ = perr
	if perr != nil || n < 5 || n > int64(int32(len(s))) {
		return moxierun.Lit(""), moxierun.Lit(""), []byte(s), ErrHeader
	}
	n -= int64(int32(len(nStr)) + 1)
	if n <= 0 {
		return moxierun.Lit(""), moxierun.Lit(""), []byte(s), ErrHeader
	}

	rec, nl, rem := moxierun.Reslice(rest, int32(0), int32(n-1)), moxierun.Reslice(rest, int32(n-1), int32(n)), moxierun.Reslice(rest, int32(n), int32(len(rest)))
	_ = rec
	_ = nl
	_ = rem
	if !moxierun.BytesEqual(nl, moxierun.Lit("\n")) {
		return moxierun.Lit(""), moxierun.Lit(""), []byte(s), ErrHeader
	}

	k, v, ok = bytes.Cut(rec, moxierun.Lit("="))
	if !ok {
		return moxierun.Lit(""), moxierun.Lit(""), []byte(s), ErrHeader
	}
	if !validPAXRecord(k, v) {
		return moxierun.Lit(""), moxierun.Lit(""), []byte(s), ErrHeader
	}
	return []byte(k), []byte(v), []byte(rem), nil
}

func formatPAXRecord(k []byte, v []byte) (out []byte, rerr error) {
	if !validPAXRecord(k, v) {
		return moxierun.Lit(""), ErrHeader
	}
	var padding int32 = 3
	_ = padding
	var size int32 = int32(len(k)) + int32(len(v)) + padding
	_ = size
	size += int32(len(strconv.Itoa(size)))
	record := moxierun.ConcatN([][]byte{[]byte(strconv.Itoa(size)), moxierun.Lit(" "), []byte(k), moxierun.Lit("="), []byte(v), moxierun.Lit("\n")})
	_ = record

	if int32(len(record)) != size {
		size = int32(len(record))
		record = moxierun.ConcatN([][]byte{[]byte(strconv.Itoa(size)), moxierun.Lit(" "), []byte(k), moxierun.Lit("="), []byte(v), moxierun.Lit("\n")})
	}
	return []byte(record), nil
}

func validPAXRecord(k []byte, v []byte) (ok bool) {
	if int32(len(k)) == 0 || bytes.Contains([]byte(k), moxierun.Lit("=")) {
		return false
	}
	switch {
	case moxierun.BytesEqual([]byte(k), paxPath), moxierun.BytesEqual([]byte(k), paxLinkpath), moxierun.BytesEqual([]byte(k), paxUname), moxierun.BytesEqual([]byte(k), paxGname):
		return !hasNUL(v)
	default:
		return !hasNUL(k)
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v parser) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v formatter) String() string {
	return string(moxierun.Render(v))
}
