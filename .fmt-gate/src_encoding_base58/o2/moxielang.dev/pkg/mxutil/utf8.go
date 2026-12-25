package mxutil

import "moxieout/moxierun"

var RuneError rune = '\uFFFD'

var RuneSelf uint8 = 0x80

var MaxRune rune = '\U0010FFFF'

var UTFMax int32 = 4

var surrogateMin uint32 = 0xD800

var surrogateMax uint32 = 0xDFFF

var t1 int32 = 0b00000000

var tx uint8 = 0b10000000

var t2 uint8 = 0b11000000

var t3 uint8 = 0b11100000

var t4 uint8 = 0b11110000

var t5 int32 = 0b11111000

var maskx uint8 = 0b00111111

var mask2 uint8 = 0b00011111

var mask3 uint8 = 0b00001111

var mask4 uint8 = 0b00000111

var rune1Max uint32 = 1<<7 - 1

var rune2Max uint32 = 1<<11 - 1

var rune3Max uint32 = 1<<16 - 1

var locb uint8 = 0b10000000

var hicb uint8 = 0b10111111

var xx uint8 = 0xF1

var as uint8 = 0xF0

var s1 uint8 = 0x02

var s2 uint8 = 0x13

var s3 uint8 = 0x03

var s4 uint8 = 0x23

var s5 uint8 = 0x34

var s6 uint8 = 0x04

var s7 uint8 = 0x44

var runeErrorByte0 uint8 = t3 | uint8(RuneError>>12)

var runeErrorByte1 uint8 = tx | uint8((RuneError>>6)&0xFF)&maskx

var runeErrorByte2 uint8 = tx | uint8(RuneError&0xFF)&maskx

type acceptRange struct {
	lo uint8
	hi uint8
}

var _firstTable []uint8

var _acceptRangesTable []acceptRange

func init() {
	_firstTable = []uint8{as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, as, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s1, s2, s3, s3, s3, s3, s3, s3, s3, s3, s3, s3, s3, s3, s4, s3, s3, s5, s6, s6, s6, s7, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx, xx}

	_acceptRangesTable = make([]acceptRange, 16)
	_acceptRangesTable[0] = acceptRange{locb, hicb}
	_acceptRangesTable[1] = acceptRange{0xA0, hicb}
	_acceptRangesTable[2] = acceptRange{locb, 0x9F}
	_acceptRangesTable[3] = acceptRange{0x90, hicb}
	_acceptRangesTable[4] = acceptRange{locb, 0x8F}
}

func FullRune(p []byte) (full bool) {
	var n int32 = int32(len(p))
	_ = n
	if n == 0 {
		return false
	}
	x := _firstTable[p[0]]
	_ = x
	if n >= int32(x&7) {
		return true
	}

	accept := _acceptRangesTable[x>>4]
	_ = accept
	if n > 1 && (p[1] < accept.lo || accept.hi < p[1]) {
		return true
	} else if n > 2 && (p[2] < locb || hicb < p[2]) {
		return true
	}
	return false
}

func FullRuneAt(s []byte, i int32, end int32) (full bool) {
	n := end - i
	_ = n
	if n <= 0 {
		return false
	}
	x := _firstTable[s[i]]
	_ = x
	if n >= int32(x&7) {
		return true
	}
	accept := _acceptRangesTable[x>>4]
	_ = accept
	if n > 1 && (s[i+1] < accept.lo || accept.hi < s[i+1]) {
		return true
	} else if n > 2 && (s[i+2] < locb || hicb < s[i+2]) {
		return true
	}
	return false
}

func FullRuneInString(s []byte) (full bool) {
	var n int32 = int32(len(s))
	_ = n
	if n == 0 {
		return false
	}
	x := _firstTable[s[0]]
	_ = x
	if n >= int32(x&7) {
		return true
	}

	accept := _acceptRangesTable[x>>4]
	_ = accept
	if n > 1 && (s[1] < accept.lo || accept.hi < s[1]) {
		return true
	} else if n > 2 && (s[2] < locb || hicb < s[2]) {
		return true
	}
	return false
}

func DecodeRune(p []byte) (r rune, size int32) {
	return DecodeRuneInStringAt(p, 0)
}

func DecodeRuneInStringAt(s []byte, i int32) (r rune, size int32) {
	return DecodeRuneAt(s, i, int32(int32(len(s))))
}

func DecodeRuneAt(s []byte, i int32, end int32) (r rune, size int32) {
	n := end - i
	_ = n
	if n < 1 {
		return RuneError, 0
	}
	p0 := s[i]
	_ = p0
	x := _firstTable[p0]
	_ = x
	if x >= as {

		mask := rune(x) << 31 >> 31
		_ = mask
		return rune(p0)&^mask | RuneError&mask, 1
	}
	sz := int32(x & 7)
	_ = sz
	accept := _acceptRangesTable[x>>4]
	_ = accept
	if n < sz {
		return RuneError, 1
	}
	b1 := s[i+1]
	_ = b1
	if b1 < accept.lo || accept.hi < b1 {
		return RuneError, 1
	}
	if sz <= 2 {

		return rune(p0&mask2)<<6 | rune(b1&maskx), 2
	}
	b2 := s[i+2]
	_ = b2
	if b2 < locb || hicb < b2 {
		return RuneError, 1
	}
	if sz <= 3 {
		return rune(p0&mask3)<<12 | rune(b1&maskx)<<6 | rune(b2&maskx), 3
	}
	b3 := s[i+3]
	_ = b3
	if b3 < locb || hicb < b3 {
		return RuneError, 1
	}
	return rune(p0&mask4)<<18 | rune(b1&maskx)<<12 | rune(b2&maskx)<<6 | rune(b3&maskx), 4
}

func DecodeRuneInString(s []byte) (r rune, size int32) {
	return DecodeRuneInStringAt(s, 0)
}

func DecodeLastRune(p []byte) (r rune, size int32) {
	return DecodeLastRuneInStringAt(p, int32(len(p)))
}

func DecodeLastRuneInString(s []byte) (r rune, size int32) {
	return DecodeLastRuneInStringAt(s, int32(len(s)))
}

func DecodeLastRuneInStringAt(s []byte, end int32) (r rune, size int32) {
	if end == 0 {
		return RuneError, 0
	}
	start := end - 1
	_ = start
	r = rune(s[start])
	if r < rune(RuneSelf) {
		return r, 1
	}

	lim := end - UTFMax
	_ = lim
	if lim < 0 {
		lim = 0
	}
	for start--; start >= lim; start-- {
		if RuneStart(s[start]) {
			break
		}
	}
	if start < 0 {
		start = 0
	}
	r, size = DecodeRuneInStringAt(s, start)
	if start+size != end {
		return RuneError, 1
	}
	return r, size
}

func RuneLen(r rune) (n int32) {
	switch {
	case r < 0:
		return -1
	case r <= rune(rune1Max):
		return 1
	case r <= rune(rune2Max):
		return 2
	case rune(surrogateMin) <= r && r <= rune(surrogateMax):
		return -1
	case r <= rune(rune3Max):
		return 3
	case r <= MaxRune:
		return 4
	}
	return -1
}

func EncodeRune(p []byte, r rune) (n int32) { return EncodeRuneAt(p, 0, r) }

func EncodeRuneAt(p []byte, off int32, r rune) (n int32) {

	if uint32(r) <= rune1Max {
		p[off] = byte(r)
		return 1
	}
	return encodeRuneAtNonASCII(p, off, r)
}

func encodeRuneAtNonASCII(p []byte, off int32, r rune) (n int32) {

	switch i := uint32(r); {
	case i <= rune2Max:
		_ = p[off+1]
		p[off+0] = t2 | byte(r>>6)
		p[off+1] = tx | byte(r)&maskx
		return 2
	case i < surrogateMin, surrogateMax < i && i <= rune3Max:
		_ = p[off+2]
		p[off+0] = t3 | byte(r>>12)
		p[off+1] = tx | byte(r>>6)&maskx
		p[off+2] = tx | byte(r)&maskx
		return 3
	case i > rune3Max && i <= uint32(MaxRune):
		_ = p[off+3]
		p[off+0] = t4 | byte(r>>18)
		p[off+1] = tx | byte(r>>12)&maskx
		p[off+2] = tx | byte(r>>6)&maskx
		p[off+3] = tx | byte(r)&maskx
		return 4
	default:
		_ = p[off+2]
		p[off+0] = runeErrorByte0
		p[off+1] = runeErrorByte1
		p[off+2] = runeErrorByte2
		return 3
	}
	panic("moxie: unreachable")
}

func AppendRune(p []byte, r rune) (out []byte) {

	if int32(len(p))+utf8RuneLen(r) > int32(cap(p)) {
		var need int32 = (int32(len(p)) + utf8RuneLen(r)) * 2
		_ = need
		if need < 8 {
			need = 8
		}
		nb := make([]byte, need)
		_ = nb
		for k := int32(0); k < int32(len(p)); k++ {
			nb[k] = p[k]
		}
		p = moxierun.Resize(nb, int32(len(p)))
	}

	if uint32(r) <= rune1Max {
		n := int32(int32(len(p)))
		_ = n
		p = moxierun.Resize(p, n+1)
		p[n] = byte(r)
		return []byte(p)
	}
	return []byte(appendRuneNonASCII(p, r))
}

func utf8RuneLen(r rune) (n int32) {
	switch i := uint32(r); {
	case i <= rune1Max:
		return 1
	case i <= rune2Max:
		return 2
	case i < surrogateMin, surrogateMax < i && i <= rune3Max:
		return 3
	default:
		return 4
	}
	panic("moxie: unreachable")
}

func appendRuneNonASCII(p []byte, r rune) (out []byte) {

	switch i := uint32(r); {
	case i <= rune2Max:
		n := int32(int32(len(p)))
		p = moxierun.Resize(p, n+2)
		p[n] = t2 | byte(r>>6)
		p[n+1] = tx | byte(r)&maskx
		return []byte(p)
	case i < surrogateMin, surrogateMax < i && i <= rune3Max:
		n := int32(int32(len(p)))
		p = moxierun.Resize(p, n+3)
		p[n] = t3 | byte(r>>12)
		p[n+1] = tx | byte(r>>6)&maskx
		p[n+2] = tx | byte(r)&maskx
		return []byte(p)
	case i > rune3Max && i <= uint32(MaxRune):
		n := int32(int32(len(p)))
		p = moxierun.Resize(p, n+4)
		p[n] = t4 | byte(r>>18)
		p[n+1] = tx | byte(r>>12)&maskx
		p[n+2] = tx | byte(r>>6)&maskx
		p[n+3] = tx | byte(r)&maskx
		return []byte(p)
	default:
		n := int32(int32(len(p)))
		p = moxierun.Resize(p, n+3)
		p[n] = runeErrorByte0
		p[n+1] = runeErrorByte1
		p[n+2] = runeErrorByte2
		return []byte(p)
	}
	panic("moxie: unreachable")
}

func RuneCount(p []byte) (count int32) {
	var np int32 = int32(len(p))
	_ = np
	var n int32
	_ = n
	for ; n < np; n++ {
		if c := p[n]; c >= RuneSelf {

			return n + RuneCountInString([]byte(moxierun.Reslice(p, int32(n), int32(len(p)))))
		}
	}
	return n
}

func RuneCountInString(s []byte) (n int32) {
	for int32(len(s)) > 0 {
		_, size := DecodeRune(s)
		_ = size
		s = moxierun.Reslice(s, int32(size), int32(len(s)))
		n++
	}
	return n
}

func RuneStart(b byte) (start bool) { return b&0xC0 != 0x80 }

func Valid(p []byte) (valid bool) {

	p = moxierun.Reslice3(p, int32(0), int32(int32(len(p))), int32(int32(len(p))))

	for int32(len(p)) >= 8 {

		first32 := uint32(p[0]) | uint32(p[1])<<8 | uint32(p[2])<<16 | uint32(p[3])<<24
		_ = first32
		second32 := uint32(p[4]) | uint32(p[5])<<8 | uint32(p[6])<<16 | uint32(p[7])<<24
		_ = second32
		if (first32|second32)&0x80808080 != 0 {

			break
		}
		p = moxierun.Reslice(p, int32(8), int32(len(p)))
	}
	var n int32 = int32(len(p))
	_ = n
	for i := int32(0); i < n; {
		pi := p[i]
		_ = pi
		if pi < RuneSelf {
			i++
			continue
		}
		x := _firstTable[pi]
		_ = x
		if x == xx {
			return false
		}
		size := int32(x & 7)
		_ = size
		if i+size > n {
			return false
		}
		accept := _acceptRangesTable[x>>4]
		_ = accept
		if c1 := p[i+1]; c1 < accept.lo || accept.hi < c1 {
			return false
		} else if size == 2 {
		} else if c2 := p[i+2]; c2 < locb || hicb < c2 {
			return false
		} else if size == 3 {
		} else if c3 := p[i+3]; c3 < locb || hicb < c3 {
			return false
		}
		i += size
	}
	return true
}

func ValidString(s []byte) (valid bool) {

	for int32(len(s)) >= 8 {

		first32 := uint32(s[0]) | uint32(s[1])<<8 | uint32(s[2])<<16 | uint32(s[3])<<24
		_ = first32
		second32 := uint32(s[4]) | uint32(s[5])<<8 | uint32(s[6])<<16 | uint32(s[7])<<24
		_ = second32
		if (first32|second32)&0x80808080 != 0 {

			break
		}
		s = moxierun.Reslice(s, int32(8), int32(len(s)))
	}
	var n int32 = int32(len(s))
	_ = n
	for i := int32(0); i < n; {
		si := s[i]
		_ = si
		if si < RuneSelf {
			i++
			continue
		}
		x := _firstTable[si]
		_ = x
		if x == xx {
			return false
		}
		size := int32(x & 7)
		_ = size
		if i+size > n {
			return false
		}
		accept := _acceptRangesTable[x>>4]
		_ = accept
		if c1 := s[i+1]; c1 < accept.lo || accept.hi < c1 {
			return false
		} else if size == 2 {
		} else if c2 := s[i+2]; c2 < locb || hicb < c2 {
			return false
		} else if size == 3 {
		} else if c3 := s[i+3]; c3 < locb || hicb < c3 {
			return false
		}
		i += size
	}
	return true
}

func ValidRune(r rune) (valid bool) {
	switch {
	case 0 <= r && r < rune(surrogateMin):
		return true
	case rune(surrogateMax) < r && r <= MaxRune:
		return true
	}
	return false
}
//mxtogo:generated stringer
func (v acceptRange) String() string {
	return string(moxierun.Render(v))
}
