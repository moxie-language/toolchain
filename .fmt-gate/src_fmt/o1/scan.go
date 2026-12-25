package fmt

import (
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

type ScanState interface {
	ReadRune() (r rune, size int32, err error)
	UnreadRune() error
	SkipSpace()
	Token(skipSpace bool, f func(rune) bool) (token []byte, err error)
	Width() (wid int32, ok bool)
	Read(buf []byte) (n int32, err error)
}

type Scanner interface {
	Scan(state ScanState, verb rune) error
}

var errComplex error

var errBool error

var floatVerbs = moxierun.Lit("beEfFgGv")

var hugeWid int32 = 1 << 30

var intBits int32 = 32 << (^uint32(0) >> 63)

var eof int32 = -1

type spaceRange struct {
	lo uint16
	hi uint16
}

var spaceRanges []spaceRange

func isSpace(r rune) (okay bool) {
	if r >= 1<<16 {
		return false
	}
	rx := uint16(r)
	_ = rx
	for _, rng := range spaceRanges {
		_ = rng
		if rx < rng.lo {
			return false
		}
		if rx <= rng.hi {
			return true
		}
	}
	return false
}

func notSpace(r rune) (okay bool) { return !isSpace(r) }

func indexRune(s []byte, r rune) (ret int32) {
	for i := int32(0); i < int32(len(s)); {
		c, w := utf8.DecodeRune(moxierun.Reslice(s, int32(i), int32(len(s))))
		_ = c
		_ = w
		if c == r {
			return i
		}
		i += w
	}
	return -1
}

func hexDigit(d rune) (ret int32, okay bool) {
	digit := int32(d)
	_ = digit
	switch digit {
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return digit - '0', true
	case 'a', 'b', 'c', 'd', 'e', 'f':
		return 10 + digit - 'a', true
	case 'A', 'B', 'C', 'D', 'E', 'F':
		return 10 + digit - 'A', true
	}
	return -1, false
}

func init() {
	errComplex = errors.New(moxierun.Lit("syntax error scanning complex number"))
	errBool = errors.New(moxierun.Lit("syntax error scanning boolean"))
	spaceRanges = []spaceRange{{0x0009, 0x000d}, {0x0020, 0x0020}, {0x0085, 0x0085}, {0x00a0, 0x00a0}, {0x1680, 0x1680}, {0x2000, 0x200a}, {0x2028, 0x2029}, {0x202f, 0x202f}, {0x205f, 0x205f}, {0x3000, 0x3000}}
}

//mxtogo:generated stringer
func (v spaceRange) String() string {
	return string(moxierun.Render(v))
}
