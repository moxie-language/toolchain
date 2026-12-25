package strconv

import (
	"moxieout/errors"
	"moxieout/internal/stringslite"
	"moxieout/moxierun"
)

func lower(c byte) (ret byte) { return c | ('x' - 'X') }

var ErrRange error

var ErrSyntax error

func init() {
	ErrRange = errors.New(moxierun.Lit("value out of range"))
	ErrSyntax = errors.New(moxierun.Lit("invalid syntax"))
	initPow10()
}

type NumError struct {
	Func []byte
	Num  []byte
	Err  error
}

func (e NumError) Error() (ret string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("strconv."), []byte(e.Func), moxierun.Lit(": "), moxierun.Lit("parsing "), []byte(Quote(e.Num)), moxierun.Lit(": "), []byte(e.Err.Error())}))
}

func (e NumError) String() (ret string) { return string(e.Error()) }

func (e *NumError) Unwrap() (rerr error) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: strconv.(*NumError).Unwrap called on nil"))
	}
	return e.Err
}

func syntaxError(fn []byte, str []byte) (ret *NumError) {
	return &NumError{fn, stringslite.Clone(str), ErrSyntax}
}

func rangeError(fn []byte, str []byte) (ret *NumError) {
	return &NumError{fn, stringslite.Clone(str), ErrRange}
}

func baseError(fn []byte, str []byte, base int32) (ret *NumError) {
	return &NumError{fn, stringslite.Clone(str), errors.New(moxierun.Concat(moxierun.Lit("invalid base "), []byte(Itoa(base))))}
}

func bitSizeError(fn []byte, str []byte, bitSize int32) (ret *NumError) {
	return &NumError{fn, stringslite.Clone(str), errors.New(moxierun.Concat(moxierun.Lit("invalid bit size "), []byte(Itoa(bitSize))))}
}

var intSize int32 = 32

var IntSize int32 = intSize

var maxUint64 uint64 = 1<<64 - 1

func ParseUint(s []byte, base int32, bitSize int32) (ret uint64, rerr error) {
	var fnParseUint = moxierun.Lit("ParseUint")
	_ = fnParseUint
	if int32(len(s)) == 0 {
		return 0, syntaxError(fnParseUint, s)
	}
	base0 := base == 0
	_ = base0
	s0 := s
	_ = s0
	switch {
	case 2 <= base && base <= 36:

	case base == 0:

		base = 10
		if s[0] == '0' {
			switch {
			case int32(len(s)) >= 3 && lower(s[1]) == 'b':
				base = 2
				s = moxierun.Reslice(s, int32(2), int32(len(s)))
			case int32(len(s)) >= 3 && lower(s[1]) == 'o':
				base = 8
				s = moxierun.Reslice(s, int32(2), int32(len(s)))
			case int32(len(s)) >= 3 && lower(s[1]) == 'x':
				base = 16
				s = moxierun.Reslice(s, int32(2), int32(len(s)))
			default:
				base = 8
				s = moxierun.Reslice(s, int32(1), int32(len(s)))
			}
		}
	default:
		return 0, baseError(fnParseUint, s0, base)
	}
	if bitSize == 0 {
		bitSize = IntSize
	} else if bitSize < 0 || bitSize > 64 {
		return 0, bitSizeError(fnParseUint, s0, bitSize)
	}

	var cutoff uint64
	_ = cutoff
	switch base {
	case 10:
		cutoff = maxUint64/10 + 1
	case 16:
		cutoff = maxUint64/16 + 1
	default:
		cutoff = maxUint64/uint64(base) + 1
	}
	maxVal := uint64(1)<<uint32(bitSize) - 1
	_ = maxVal
	underscores := false
	_ = underscores
	var n uint64
	_ = n
	for _, c := range s {
		_ = c
		var d byte
		_ = d
		switch {
		case c == '_' && base0:
			underscores = true
			continue
		case '0' <= c && c <= '9':
			d = c - '0'
		case 'a' <= lower(c) && lower(c) <= 'z':
			d = lower(c) - 'a' + 10
		default:
			return 0, syntaxError(fnParseUint, s0)
		}
		if d >= byte(base) {
			return 0, syntaxError(fnParseUint, s0)
		}
		if n >= cutoff {

			return maxVal, rangeError(fnParseUint, s0)
		}
		n *= uint64(base)
		n1 := n + uint64(d)
		_ = n1
		if n1 < n || n1 > maxVal {

			return maxVal, rangeError(fnParseUint, s0)
		}
		n = n1
	}
	if underscores && !underscoreOK(s0) {
		return 0, syntaxError(fnParseUint, s0)
	}
	return n, nil
}

func ParseInt(s []byte, base int32, bitSize int32) (i int64, err error) {
	var fnParseInt = moxierun.Lit("ParseInt")
	_ = fnParseInt
	if int32(len(s)) == 0 {
		return 0, syntaxError(fnParseInt, s)
	}

	s0 := s
	_ = s0
	neg := false
	_ = neg
	switch s[0] {
	case '+':
		s = moxierun.Reslice(s, int32(1), int32(len(s)))
	case '-':
		s = moxierun.Reslice(s, int32(1), int32(len(s)))
		neg = true
	}

	var un uint64
	_ = un
	un, err = ParseUint(s, base, bitSize)
	if err != nil && err.(*NumError).Err != ErrRange {
		err.(*NumError).Func = fnParseInt
		err.(*NumError).Num = stringslite.Clone(s0)
		return 0, err
	}
	if bitSize == 0 {
		bitSize = IntSize
	}
	cutoff := uint64(1 << uint32(bitSize-1))
	_ = cutoff
	if !neg && un >= cutoff {
		return int64(cutoff - 1), rangeError(fnParseInt, s0)
	}
	if neg && un > cutoff {
		return -int64(cutoff), rangeError(fnParseInt, s0)
	}
	n := int64(un)
	_ = n
	if neg {
		n = -n
	}
	return n, nil
}

func Atoi(s []byte) (ret int32, rerr error) {
	var fnAtoi = moxierun.Lit("Atoi")
	_ = fnAtoi
	var sLen int32 = int32(len(s))
	_ = sLen
	if intSize == 32 && (0 < sLen && sLen < 10) || intSize == 64 && (0 < sLen && sLen < 19) {

		s0 := s
		_ = s0
		if s[0] == '-' || s[0] == '+' {
			s = moxierun.Reslice(s, int32(1), int32(len(s)))
			if int32(len(s)) < 1 {
				return 0, syntaxError(fnAtoi, s0)
			}
		}
		var n int32 = 0
		_ = n
		for _, ch := range s {
			_ = ch
			ch -= '0'
			if ch > 9 {
				return 0, syntaxError(fnAtoi, s0)
			}
			n = n*10 + int32(ch)
		}
		if s0[0] == '-' {
			n = -n
		}
		return n, nil
	}

	i64, err := ParseInt(s, 10, 0)
	_ = i64
	_ = err
	if nerr, ok := err.(*NumError); ok {
		nerr.Func = fnAtoi
	}
	return int32(i64), err
}

func underscoreOK(s []byte) (okay1 bool) {

	saw := '^'
	_ = saw
	var i int32 = 0
	_ = i

	if int32(len(s)) >= 1 && (s[0] == '-' || s[0] == '+') {
		s = moxierun.Reslice(s, int32(1), int32(len(s)))
	}

	hex := false
	_ = hex
	if int32(len(s)) >= 2 && s[0] == '0' && (lower(s[1]) == 'b' || lower(s[1]) == 'o' || lower(s[1]) == 'x') {
		i = 2
		saw = '0'
		hex = lower(s[1]) == 'x'
	}

	for ; i < int32(len(s)); i++ {

		if '0' <= s[i] && s[i] <= '9' || hex && 'a' <= lower(s[i]) && lower(s[i]) <= 'f' {
			saw = '0'
			continue
		}

		if s[i] == '_' {
			if saw != '0' {
				return false
			}
			saw = '_'
			continue
		}

		if saw == '_' {
			return false
		}

		saw = '!'
	}
	return saw != '_'
}
