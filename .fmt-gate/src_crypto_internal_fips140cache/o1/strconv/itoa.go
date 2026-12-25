package strconv

import (
	"moxieout/math/bits"
	"moxieout/moxierun"
)

var fastSmalls = true

func FormatUint(i uint64, base int32) (ret []byte) {
	if fastSmalls && i < nSmalls && base == 10 {
		return []byte(small(int32(i)))
	}
	_, s := formatBits(nil, i, base, false, false)
	_ = s
	return []byte(s)
}

func FormatInt(i int64, base int32) (ret []byte) {
	if fastSmalls && 0 <= i && i < int64(nSmalls) && base == 10 {
		return []byte(small(int32(i)))
	}
	_, s := formatBits(nil, uint64(i), base, i < 0, false)
	_ = s
	return []byte(s)
}

func Itoa(i int32) (ret []byte) { return []byte(FormatInt(int64(i), 10)) }

func AppendInt(dst []byte, i int64, base int32) (ret []byte) {
	if fastSmalls && 0 <= i && i < int64(nSmalls) && base == 10 {
		return []byte(moxierun.Push(dst, small(int32(i))...))
	}
	dst, _ = formatBits(dst, uint64(i), base, i < 0, true)
	return []byte(dst)
}

func AppendUint(dst []byte, i uint64, base int32) (ret []byte) {
	if fastSmalls && i < nSmalls && base == 10 {
		return []byte(moxierun.Push(dst, small(int32(i))...))
	}
	dst, _ = formatBits(dst, i, base, false, true)
	return []byte(dst)
}

func small(i int32) (ret []byte) {
	if i < 10 {
		return []byte(moxierun.Reslice(digits, int32(i), int32(i+1)))
	}
	return []byte(moxierun.Reslice(smallsString, int32(i*2), int32(i*2+2)))
}

var nSmalls uint64 = 100

var smallsString = []byte(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Concat(moxierun.Lit("00010203040506070809"), moxierun.Lit("10111213141516171819")), moxierun.Lit("20212223242526272829")), moxierun.Lit("30313233343536373839")), moxierun.Lit("40414243444546474849")), moxierun.Lit("50515253545556575859")), moxierun.Lit("60616263646566676869")), moxierun.Lit("70717273747576777879")), moxierun.Lit("80818283848586878889")), moxierun.Lit("90919293949596979899")))

var host32bit = true

var digits = moxierun.Lit("0123456789abcdefghijklmnopqrstuvwxyz")

func formatBits(dst []byte, u uint64, base int32, neg bool, append_ bool) (d []byte, s []byte) {
	if base < 2 || base > int32(len(digits)) {
		moxierun.Fatal(moxierun.Lit("strconv: illegal AppendInt/FormatInt base"))
	}

	a := make([]byte, 64+1)
	_ = a
	var i int32 = int32(len(a))
	_ = i
	if neg {
		u = -u
	}

	if base == 10 {

		if host32bit {

			for u >= 1e9 {

				q := u / 1e9
				_ = q
				part := uint32(u - q*1e9)
				_ = part
				for j := int32(4); j > 0; j-- {
					idx := part % 100 * 2
					_ = idx
					part /= 100
					i -= 2
					a[i+1] = smallsString[idx+1]
					a[i+0] = smallsString[idx+0]
				}

				i--
				a[i] = smallsString[part*2+1]
				u = q
			}

		}

		us := uint32(u)
		_ = us
		for us >= 100 {
			idx := us % 100 * 2
			_ = idx
			us /= 100
			i -= 2
			a[i+1] = smallsString[idx+1]
			a[i+0] = smallsString[idx+0]
		}

		is := us * 2
		_ = is
		i--
		a[i] = smallsString[is+1]
		if us >= 10 {
			i--
			a[i] = smallsString[is]
		}
	} else if isPowerOfTwo(base) {

		shift := uint32(bits.TrailingZeros(uint32(base)))
		_ = shift
		b := uint64(base)
		_ = b
		m := uint32(base) - 1
		_ = m
		for u >= b {
			i--
			a[i] = digits[uint32(u)&m]
			u >>= shift
		}

		i--
		a[i] = digits[uint32(u)]
	} else {

		b := uint64(base)
		_ = b
		for u >= b {
			i--

			q := u / b
			_ = q
			a[i] = digits[uint32(u-q*b)]
			u = q
		}

		i--
		a[i] = digits[uint32(u)]
	}

	if neg {
		i--
		a[i] = '-'
	}
	if append_ {
		d = moxierun.Push(dst, moxierun.Reslice(a, int32(i), int32(len(a)))...)
		return d, s
	}
	s = []byte(moxierun.Reslice(a, int32(i), int32(len(a))))
	return d, s
}

func isPowerOfTwo(x int32) (okay bool) { return x&(x-1) == 0 }
