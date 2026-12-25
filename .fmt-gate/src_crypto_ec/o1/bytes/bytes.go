package bytes

import (
	"moxieout/internal/bytealg"
	"moxieout/math/bits"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

func Equal(a []byte, b []byte) (okay bool) { return bytealg.Equal(a, b) }

func Repeat(b []byte, count int32) (ret []byte) {
	if count == 0 {
		return []byte([]byte{})
	}

	if count < 0 {
		moxierun.Fatal(moxierun.Lit("bytes: negative Repeat count"))
	}
	hi, lo := bits.Mul(uint32(int32(len(b))), uint32(count))
	_ = hi
	_ = lo
	if hi > 0 || lo > uint32(maxInt) {
		moxierun.Fatal(moxierun.Lit("bytes: Repeat output length overflow"))
	}
	n := int32(lo)
	_ = n
	if int32(len(b)) == 0 {
		return []byte([]byte{})
	}

	var chunkLimit int32 = 8 * 1024
	_ = chunkLimit
	chunkMax := n
	_ = chunkMax
	if chunkMax > chunkLimit {
		chunkMax = chunkLimit / int32(len(b)) * int32(len(b))
		if chunkMax == 0 {
			chunkMax = int32(len(b))
		}
	}
	nb := moxierun.Reslice3(bytealg.MakeNoZero(n), int32(0), int32(n), int32(n))
	_ = nb
	var bp int32 = int32(copy(nb, b))
	_ = bp
	for bp < n {
		var chunk int32 = min(bp, chunkMax)
		_ = chunk
		bp += mxutil.CopyAt(nb, bp, moxierun.Reslice(nb, int32(0), int32(chunk)))
	}
	return []byte(nb)
}

func Compare(a []byte, b []byte) (ret int32) { return bytealg.Compare(a, b) }

func explode(s []byte, n int32) (ret [][]byte) {
	if n <= 0 || n > int32(len(s)) {
		n = int32(len(s))
	}
	a := make([][]byte, n)
	_ = a
	var size int32
	_ = size
	var na int32 = 0
	_ = na
	off := int32(0)
	_ = off
	for off < int32(len(s)) {
		if na+1 >= n {
			a[na] = moxierun.Reslice(s, int32(off), int32(len(s)))
			na++
			break
		}
		_, size = utf8.DecodeRuneInStringAt(s, off)
		a[na] = moxierun.Reslice3(s, int32(off), int32(off+size), int32(off+size))
		off += size
		na++
	}
	return moxierun.Reslice(a, int32(0), int32(na))
}

func Count(s []byte, sep []byte) (ret int32) {

	if int32(len(sep)) == 0 {
		return utf8.RuneCount(s) + 1
	}
	if int32(len(sep)) == 1 {
		return bytealg.Count(s, sep[0])
	}
	var n int32 = 0
	_ = n

	off := int32(0)
	_ = off
	for {
		i := bytealg.IndexFrom(s, sep, off)
		_ = i
		if i == -1 {
			return n
		}
		n++
		off = i + int32(len(sep))
	}
	panic("moxie: unreachable")
}

func Contains(b []byte, subslice []byte) (okay bool) {
	return Index(b, subslice) != -1
}

func ContainsAny(b []byte, chars []byte) (okay bool) {
	return IndexAny(b, chars) >= 0
}

func ContainsRune(b []byte, r rune) (okay bool) { return IndexRune(b, r) >= 0 }

func ContainsFunc(b []byte, f func(rune) bool) (okay bool) {
	return IndexFunc(b, f) >= 0
}

func IndexByte(b []byte, c byte) (ret int32) { return bytealg.IndexByte(b, c) }

func IndexByteFrom(b []byte, from int32, c byte) (ret int32) {
	if from < 0 {
		from = 0
	}
	for i := from; i < int32(len(b)); i++ {
		if b[i] == c {
			return i
		}
	}
	return -1
}

func indexBytePortable(s []byte, c byte) (ret int32) {
	for __moxie_i, b := range s {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		if b == c {
			return i
		}
	}
	return -1
}

func LastIndex(s []byte, sep []byte) (ret int32) {
	var n int32 = int32(len(sep))
	_ = n
	switch {
	case n == 0:
		return int32(len(s))
	case n == 1:
		return bytealg.LastIndexByte(s, sep[0])
	case n == int32(len(s)):
		if Equal(s, sep) {
			return 0
		}
		return -1
	case n > int32(len(s)):
		return -1
	}
	return bytealg.LastIndexRabinKarp(s, sep)
}

func LastIndexByte(s []byte, c byte) (ret int32) {
	return bytealg.LastIndexByte(s, c)
}

func IndexRuneFrom(s []byte, from int32, r rune) (ret int32) {
	if r < rune(utf8.RuneSelf) {
		return IndexByteFrom(s, from, byte(r))
	}
	for i := from; i < int32(len(s)); {
		runeAt, size := utf8.DecodeRuneInStringAt(s, i)
		_ = runeAt
		_ = size
		if runeAt == r {
			return i
		}
		i += size
	}
	return -1
}

func IndexRune(s []byte, r rune) (ret int32) {
	var haveFastIndex = bytealg.MaxBruteForce > 0
	_ = haveFastIndex
	switch {
	case 0 <= r && r < rune(utf8.RuneSelf):
		return IndexByte(s, byte(r))
	case r == utf8.RuneError:
		for i := int32(0); i < int32(len(s)); {
			r1, n := utf8.DecodeRuneInStringAt(s, i)
			_ = r1
			_ = n
			if r1 == utf8.RuneError {
				return i
			}
			i += n
		}
		return -1
	case !utf8.ValidRune(r):
		return -1
	default:

		b := make([]byte, 4)
		n := utf8.EncodeRuneAt(b, 0, r)
		last := n - 1
		i := last
		var fails int32 = 0
		for i < int32(len(s)) {
			if s[i] != b[last] {
				o := IndexByte(moxierun.Reslice(s, int32(i+1), int32(len(s))), b[last])
				_ = o
				if o < 0 {
					return -1
				}
				i += o + 1
			}

			for j := int32(1); j < n; j++ {
				if s[i-j] != b[last-j] {
					goto next
				}
			}
			return i - last
		next:
			fails++
			i++
			if (haveFastIndex && fails > bytealg.Cutover(i)) && i < int32(len(s)) || (!haveFastIndex && fails >= 4+i>>4 && i < int32(len(s))) {
				goto fallback
			}
		}
		return -1
	fallback:
		if haveFastIndex {

			if j := bytealg.Index(moxierun.Reslice(s, int32(i-last), int32(len(s))), moxierun.Reslice(b, int32(0), int32(n))); j >= 0 {
				return i + j - last
			}
		} else {

			c0 := b[last]
			c1 := b[last-1]
		loop:
			for ; i < int32(len(s)); i++ {
				if s[i] == c0 && s[i-1] == c1 {
					for k := int32(2); k < n; k++ {
						if s[i-k] != b[last-k] {
							continue loop
						}
					}
					return i - last
				}
			}
		}
		return -1
	}
	panic("moxie: unreachable")
}

func IndexAnyFrom(s []byte, from int32, chars []byte) (ret int32) {
	if int32(len(chars)) == 0 {
		return -1
	}
	for i := from; i < int32(len(s)); {
		r, size := utf8.DecodeRuneInStringAt(s, i)
		_ = r
		_ = size
		for ci := int32(0); ci < int32(len(chars)); {
			cr, cw := utf8.DecodeRuneInStringAt(chars, ci)
			_ = cr
			_ = cw
			if cr == r {
				return i
			}
			ci += cw
		}
		i += size
	}
	return -1
}

func IndexAny(s []byte, chars []byte) (ret int32) {
	if int32(len(chars)) == 0 {

		return -1
	}
	if int32(len(s)) == 1 {
		r := rune(s[0])
		_ = r
		if r >= rune(utf8.RuneSelf) {

			for ci := int32(0); ci < int32(len(chars)); {
				cr, cw := utf8.DecodeRuneInStringAt(chars, ci)
				_ = cr
				_ = cw
				if cr == utf8.RuneError {
					return 0
				}
				ci += cw
			}
			return -1
		}
		if bytealg.IndexByteString(chars, s[0]) >= 0 {
			return 0
		}
		return -1
	}
	if int32(len(chars)) == 1 {
		r := rune(chars[0])
		_ = r
		if r >= rune(utf8.RuneSelf) {
			r = utf8.RuneError
		}
		return IndexRune(s, r)
	}
	if int32(len(s)) > 8 {
		if as, isASCII := makeASCIISet(chars); isASCII {
			for __moxie_i, c := range s {
				_ = __moxie_i
				_ = c
				var i int32 = int32(__moxie_i)
				_ = i
				if as.contains(c) {
					return i
				}
			}
			return -1
		}
	}
	var width int32
	_ = width
	for i := int32(0); i < int32(len(s)); i += width {
		r := rune(s[i])
		_ = r
		if r < rune(utf8.RuneSelf) {
			if bytealg.IndexByteString(chars, s[i]) >= 0 {
				return i
			}
			width = 1
			continue
		}
		r, width = utf8.DecodeRuneInStringAt(s, i)
		if r != utf8.RuneError {

			if int32(len(chars)) == width {
				if Equal(chars, moxierun.Reslice(s, int32(i), int32(i+width))) {
					return i
				}
				continue
			}

			if bytealg.MaxLen >= width {
				if bytealg.IndexString(chars, moxierun.Reslice(s, int32(i), int32(i+width))) >= 0 {
					return i
				}
				continue
			}
		}
		for ci := int32(0); ci < int32(len(chars)); {
			ch, cw := utf8.DecodeRuneInStringAt(chars, ci)
			_ = ch
			_ = cw
			if r == ch {
				return i
			}
			ci += cw
		}
	}
	return -1
}

func LastIndexAny(s []byte, chars []byte) (ret int32) {
	if int32(len(chars)) == 0 {

		return -1
	}
	if int32(len(s)) > 8 {
		if as, isASCII := makeASCIISet(chars); isASCII {
			for i := int32(int32(len(s)) - 1); i >= 0; i-- {
				if as.contains(s[i]) {
					return i
				}
			}
			return -1
		}
	}
	if int32(len(s)) == 1 {
		r := rune(s[0])
		_ = r
		if r >= rune(utf8.RuneSelf) {
			for ci := int32(0); ci < int32(len(chars)); {
				cr, cw := utf8.DecodeRuneInStringAt(chars, ci)
				_ = cr
				_ = cw
				if cr == utf8.RuneError {
					return 0
				}
				ci += cw
			}
			return -1
		}
		if bytealg.IndexByteString(chars, s[0]) >= 0 {
			return 0
		}
		return -1
	}
	if int32(len(chars)) == 1 {
		cr := rune(chars[0])
		_ = cr
		if cr >= rune(utf8.RuneSelf) {
			cr = utf8.RuneError
		}
		for i := int32(int32(len(s))); i > 0; {
			r, size := utf8.DecodeLastRuneInStringAt(s, i)
			_ = r
			_ = size
			i -= size
			if r == cr {
				return i
			}
		}
		return -1
	}
	for i := int32(int32(len(s))); i > 0; {
		r := rune(s[i-1])
		_ = r
		if r < rune(utf8.RuneSelf) {
			if bytealg.IndexByteString(chars, s[i-1]) >= 0 {
				return i - 1
			}
			i--
			continue
		}
		r, size := utf8.DecodeLastRuneInStringAt(s, i)
		_ = r
		_ = size
		i -= size
		if r != utf8.RuneError {

			if int32(len(chars)) == size {
				if Equal(chars, moxierun.Reslice(s, int32(i), int32(i+size))) {
					return i
				}
				continue
			}

			if bytealg.MaxLen >= size {
				if bytealg.IndexString(chars, moxierun.Reslice(s, int32(i), int32(i+size))) >= 0 {
					return i
				}
				continue
			}
		}
		for ci := int32(0); ci < int32(len(chars)); {
			ch, cw := utf8.DecodeRuneInStringAt(chars, ci)
			_ = ch
			_ = cw
			if r == ch {
				return i
			}
			ci += cw
		}
	}
	return -1
}

func genSplit(s []byte, sep []byte, sepSave int32, n int32) (ret [][]byte) {
	if n == 0 {
		return nil
	}
	if int32(len(sep)) == 0 {
		return explode(s, n)
	}
	if n < 0 {
		n = Count(s, sep) + 1
	}
	if n > int32(len(s))+1 {
		n = int32(len(s)) + 1
	}
	a := make([][]byte, n)
	_ = a
	n--
	var i int32 = 0
	_ = i
	off := int32(0)
	_ = off
	for i < n {
		m := bytealg.IndexFrom(s, sep, off)
		_ = m
		if m < 0 {
			break
		}
		a[i] = moxierun.Reslice3(s, int32(off), int32(m+sepSave), int32(m+sepSave))
		off = m + int32(len(sep))
		i++
	}
	a[i] = moxierun.Reslice(s, int32(off), int32(len(s)))
	return moxierun.Reslice(a, int32(0), int32(i+1))
}

func SplitN(s []byte, sep []byte, n int32) (ret [][]byte) {
	return genSplit(s, sep, 0, n)
}

func SplitAfterN(s []byte, sep []byte, n int32) (ret [][]byte) {
	return genSplit(s, sep, int32(len(sep)), n)
}

func Split(s []byte, sep []byte) (ret [][]byte) {
	return genSplit(s, sep, 0, -1)
}

func SplitAfter(s []byte, sep []byte) (ret [][]byte) {
	return genSplit(s, sep, int32(len(sep)), -1)
}

func _asciiSpace() (ret []uint8) {

	ret = make([]uint8, 256)
	ret['\t'] = 1
	ret['\n'] = 1
	ret['\v'] = 1
	ret['\f'] = 1
	ret['\r'] = 1
	ret[' '] = 1
	return ret
}
