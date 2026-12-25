package utf16

import "moxieout/moxierun"

var replacementChar = '\uFFFD'

var maxRune = '\U0010FFFF'

var surr1 int32 = 0xd800

var surr2 int32 = 0xdc00

var surr3 int32 = 0xe000

var surrSelf int32 = 0x10000

func IsSurrogate(r rune) (ok bool) { return surr1 <= r && r < surr3 }

func DecodeRune(r1 rune, r2 rune) (r rune) {
	if surr1 <= r1 && r1 < surr2 && surr2 <= r2 && r2 < surr3 {
		return (r1-surr1)<<10 | (r2 - surr2) + surrSelf
	}
	return replacementChar
}

func EncodeRune(r rune) (r1 rune, r2 rune) {
	if r < surrSelf || r > maxRune {
		return replacementChar, replacementChar
	}
	r -= surrSelf
	return surr1 + (r>>10)&0x3ff, surr2 + r&0x3ff
}

func RuneLen(r rune) (n int32) {
	switch {
	case 0 <= r && r < surr1, surr3 <= r && r < surrSelf:
		return 1
	case surrSelf <= r && r <= maxRune:
		return 2
	default:
		return -1
	}
	panic("moxie: unreachable")
}

func Encode(s []rune) (out []uint16) {
	var n int32 = int32(len(s))
	_ = n
	for _, v := range s {
		_ = v
		if v >= surrSelf {
			n++
		}
	}
	a := make([]uint16, n)
	_ = a
	n = 0
	for _, v := range s {
		_ = v
		switch RuneLen(v) {
		case 1:
			a[n] = uint16(v)
			n++
		case 2:
			r1, r2 := EncodeRune(v)
			a[n] = uint16(r1)
			a[n+1] = uint16(r2)
			n += 2
		default:
			a[n] = uint16(replacementChar)
			n++
		}
	}
	return moxierun.Reslice(a, int32(0), int32(n))
}

func AppendRune(a []uint16, r rune) (out []uint16) {

	switch {
	case 0 <= r && r < surr1, surr3 <= r && r < surrSelf:

		return moxierun.Push(a, uint16(r))
	case surrSelf <= r && r <= maxRune:

		r1, r2 := EncodeRune(r)
		return moxierun.Push(a, uint16(r1), uint16(r2))
	}
	return moxierun.Push(a, uint16(replacementChar))
}

func Decode(s []uint16) (out []rune) {

	buf := make([]rune, 0, 64)
	_ = buf
	return decode(s, buf)
}

func decode(s []uint16, buf []rune) (out []rune) {
	for i := int32(0); i < int32(len(s)); i++ {
		var ar rune
		_ = ar
		switch r := s[i]; {
		case r < uint16(surr1), uint16(surr3) <= r:

			ar = rune(r)
		case uint16(surr1) <= r && r < uint16(surr2) && i+1 < int32(len(s)) && uint16(surr2) <= s[i+1] && s[i+1] < uint16(surr3):

			ar = DecodeRune(rune(r), rune(s[i+1]))
			i++
		default:

			ar = replacementChar
		}
		buf = moxierun.Push(buf, ar)
	}
	return buf
}
