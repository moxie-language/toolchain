package stringslite

import (
	"moxieout/internal/bytealg"
	"moxieout/moxierun"
	"unsafe"
)

func HasPrefix(s []byte, prefix []byte) (okay bool) {
	return int32(len(s)) >= int32(len(prefix)) && moxierun.BytesEqual(moxierun.Reslice(s, int32(0), int32(int32(len(prefix)))), prefix)
}

func HasSuffix(s []byte, suffix []byte) (okay bool) {
	return int32(len(s)) >= int32(len(suffix)) && moxierun.BytesEqual(moxierun.Reslice(s, int32(int32(len(s))-int32(len(suffix))), int32(len(s))), suffix)
}

func IndexByte(s []byte, c byte) (res int32) {
	return bytealg.IndexByteString(s, c)
}

func Index(s []byte, substr []byte) (res int32) {
	var n int32 = int32(len(substr))
	_ = n
	switch {
	case n == 0:
		return 0
	case n == 1:
		return IndexByte(s, substr[0])
	case n == int32(len(s)):
		if moxierun.BytesEqual(substr, s) {
			return 0
		}
		return -1
	case n > int32(len(s)):
		return -1
	case n <= bytealg.MaxLen:

		if int32(len(s)) <= bytealg.MaxBruteForce {
			return bytealg.IndexString(s, substr)
		}
		b0 := substr[0]
		b1 := substr[1]
		var bi int32 = 0
		var bt int32 = int32(len(s)) - n + 1
		var bfails int32 = 0
		for bi < bt {
			if s[bi] != b0 {

				o := IndexByte(moxierun.Reslice(s, int32(bi+1), int32(bt)), b0)
				_ = o
				if o < 0 {
					return -1
				}
				bi += o + 1
			}
			if s[bi+1] == b1 && moxierun.BytesEqual(moxierun.Reslice(s, int32(bi), int32(bi+n)), substr) {
				return bi
			}
			bfails++
			bi++

			if bfails > bytealg.Cutover(bi) {
				r := bytealg.IndexString(moxierun.Reslice(s, int32(bi), int32(len(s))), substr)
				_ = r
				if r >= 0 {
					return r + bi
				}
				return -1
			}
		}
		return -1
	}
	c0 := substr[0]
	_ = c0
	c1 := substr[1]
	_ = c1
	var i int32 = 0
	_ = i
	var t int32 = int32(len(s)) - n + 1
	_ = t
	var fails int32 = 0
	_ = fails
	for i < t {
		if s[i] != c0 {
			o := IndexByte(moxierun.Reslice(s, int32(i+1), int32(t)), c0)
			_ = o
			if o < 0 {
				return -1
			}
			i += o + 1
		}
		if s[i+1] == c1 && moxierun.BytesEqual(moxierun.Reslice(s, int32(i), int32(i+n)), substr) {
			return i
		}
		i++
		fails++
		if fails >= 4+i>>4 && i < t {

			j := bytealg.IndexRabinKarp(moxierun.Reslice(s, int32(i), int32(len(s))), substr)
			_ = j
			if j < 0 {
				return -1
			}
			return i + j
		}
	}
	return -1
}

func Cut(s []byte, sep []byte) (before []byte, after []byte, found bool) {
	if i := Index(s, sep); i >= 0 {
		return []byte(moxierun.Reslice(s, int32(0), int32(i))), []byte(moxierun.Reslice(s, int32(i+int32(len(sep))), int32(len(s)))), true
	}
	return []byte(s), moxierun.Lit(""), false
}

func CutPrefix(s []byte, prefix []byte) (after []byte, found bool) {
	if !HasPrefix(s, prefix) {
		return []byte(s), false
	}
	return []byte(moxierun.Reslice(s, int32(int32(len(prefix))), int32(len(s)))), true
}

func CutSuffix(s []byte, suffix []byte) (before []byte, found bool) {
	if !HasSuffix(s, suffix) {
		return []byte(s), false
	}
	return []byte(moxierun.Reslice(s, int32(0), int32(int32(len(s))-int32(len(suffix))))), true
}

func TrimPrefix(s []byte, prefix []byte) (out []byte) {
	if HasPrefix(s, prefix) {
		return []byte(moxierun.Reslice(s, int32(int32(len(prefix))), int32(len(s))))
	}
	return []byte(s)
}

func TrimSuffix(s []byte, suffix []byte) (out []byte) {
	if HasSuffix(s, suffix) {
		return []byte(moxierun.Reslice(s, int32(0), int32(int32(len(s))-int32(len(suffix)))))
	}
	return []byte(s)
}

func Clone(s []byte) (out []byte) {
	if int32(len(s)) == 0 {
		return moxierun.Lit("")
	}
	b := make([]byte, int32(len(s)))
	_ = b
	copy(b, s)
	return []byte(unsafe.String(&b[0], int32(len(b))))
}
