package big

import (
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/io"
	"moxieout/moxierun"
)

func (x *Int) Text(base int32) (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Text called on nil"))
	}
	if x == nil {
		return moxierun.Lit("<nil>")
	}
	return []byte([]byte(natItoa(x.abs, x.neg, base)))
}

func (x *Int) Append(buf []byte, base int32) (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Append called on nil"))
	}
	if x == nil {
		return []byte(moxierun.Push(buf, moxierun.Lit("<nil>")...))
	}
	return []byte(moxierun.Push(buf, natItoa(x.abs, x.neg, base)...))
}

func (x Int) String() (rs string) { return string(x.Text(10)) }

func writeMultiple(s fmt.State, text []byte, count int32) {
	if int32(len(text)) > 0 {
		b := []byte(text)
		_ = b
		for ; count > 0; count-- {
			s.Write(b)
		}
	}
}

func (x *Int) Format(s fmt.State, ch rune) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Format called on nil"))
	}

	var base int32
	_ = base
	switch ch {
	case 'b':
		base = 2
	case 'o', 'O':
		base = 8
	case 'd', 's', 'v':
		base = 10
	case 'x', 'X':
		base = 16
	default:

		fmt.Fprintf(s, moxierun.Lit("%%!%c(big.Int=%s)"), ch, x.String())
		return
	}
	if x == nil {
		fmt.Fprint(s, moxierun.AsStringer(moxierun.Lit("<nil>")))
		return
	}

	sign := moxierun.Lit("")
	_ = sign
	switch {
	case x.neg:
		sign = moxierun.Lit("-")
	case s.Flag('+'):
		sign = moxierun.Lit("+")
	case s.Flag(' '):
		sign = moxierun.Lit(" ")
	}

	prefix := moxierun.Lit("")
	_ = prefix
	if s.Flag('#') {
		switch ch {
		case 'b':
			prefix = moxierun.Lit("0b")
		case 'o':
			prefix = moxierun.Lit("0")
		case 'x':
			prefix = moxierun.Lit("0x")
		case 'X':
			prefix = moxierun.Lit("0X")
		}
	}
	if ch == 'O' {
		prefix = moxierun.Lit("0o")
	}
	digs := natUtoa(x.abs, base)
	_ = digs
	if ch == 'X' {

		for __moxie_i, d := range digs {
			_ = __moxie_i
			_ = d
			var i int32 = int32(__moxie_i)
			_ = i
			if 'a' <= d && d <= 'z' {
				digs[i] = 'A' + (d - 'a')
			}
		}
	}

	var left int32
	_ = left
	var zeros int32
	_ = zeros
	var right int32
	_ = right

	precision, precisionSet := s.Precision()
	_ = precision
	_ = precisionSet
	if precisionSet {
		switch {
		case int32(len(digs)) < precision:
			zeros = precision - int32(len(digs))
		case int32(len(digs)) == 1 && digs[0] == '0' && precision == 0:
			return
		}
	}
	var length int32 = int32(len(sign)) + int32(len(prefix)) + zeros + int32(len(digs))
	_ = length
	if width, widthSet := s.Width(); widthSet && length < width {

		switch d := width - length; {
		case s.Flag('-'):

			right = d
		case s.Flag('0') && !precisionSet:

			zeros = d
		default:

			left = d
		}
	}

	writeMultiple(s, moxierun.Lit(" "), left)
	writeMultiple(s, sign, 1)
	writeMultiple(s, prefix, 1)
	writeMultiple(s, moxierun.Lit("0"), zeros)
	s.Write(digs)
	writeMultiple(s, moxierun.Lit(" "), right)
}

func (z *Int) scan(r io.ByteScanner, base int32) (rint *Int, rn int32, rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).scan called on nil"))
	}

	neg, err := scanSign(r)
	_ = neg
	_ = err
	if err != nil {
		return nil, 0, err
	}

	z.abs, base, _, err = natScan(z.abs, r, base, false)
	if err != nil {
		return nil, base, err
	}
	z.neg = int32(len(z.abs)) > 0 && neg
	return z, base, nil
}

func scanSign(r io.ByteScanner) (neg bool, err error) {
	var ch byte
	_ = ch
	if ch, err = r.ReadByte(); err != nil {
		return false, err
	}
	switch ch {
	case '-':
		neg = true
	case '+':

	default:
		r.UnreadByte()
	}
	return neg, err
}

type byteReader struct {
	fmt.ScanState
}

func (r *byteReader) ReadByte() (rn byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*byteReader).ReadByte called on nil"))
	}
	ch, size, err := r.ReadRune()
	_ = ch
	_ = size
	_ = err
	if size != 1 && err == nil {
		err = fmt.Errorf(moxierun.Lit("invalid rune %#U"), ch)
	}
	return byte(ch), err
}

func (r *byteReader) UnreadByte() (rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*byteReader).UnreadByte called on nil"))
	}
	return r.UnreadRune()
}

func (z *Int) Scan(s fmt.ScanState, ch rune) (rerr error) {
	if z == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: big.(*Int).Scan called on nil"))
	}
	s.SkipSpace()
	var base int32 = 0
	_ = base
	switch ch {
	case 'b':
		base = 2
	case 'o':
		base = 8
	case 'd':
		base = 10
	case 'x', 'X':
		base = 16
	case 's', 'v':

	default:
		return errors.New(moxierun.Lit("Int.Scan: invalid verb"))
	}
	_, _, err := z.scan(&byteReader{s}, base)
	_ = err
	return err
}

//mxtogo:generated stringer
func (v byteReader) String() string {
	return string(moxierun.Render(v))
}
