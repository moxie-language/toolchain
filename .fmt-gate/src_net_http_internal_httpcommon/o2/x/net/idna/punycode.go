package idna

import (
	"moxieout/bytes"
	"moxieout/math"
	"moxieout/moxierun"
	"moxieout/unicode/utf8"
)

var base int32 = 36

var damp int32 = 700

var initialBias int32 = 72

var initialN int32 = 128

var skew int32 = 38

var tmax int32 = 26

var tmin int32 = 1

func punyError(s []byte) (out error) { return &labelError{[]byte(s), moxierun.Lit("A3")} }

func decode(encoded []byte) (out []byte, res error) {
	if int32(len(encoded)) == 0 {
		return moxierun.Lit(""), nil
	}
	pos := 1 + bytes.LastIndex([]byte(encoded), moxierun.Lit("-"))
	_ = pos
	if pos == 1 {
		return moxierun.Lit(""), punyError([]byte(encoded))
	}
	if pos == int32(len(encoded)) {
		return []byte(encoded[:int32(len(encoded))-1]), nil
	}
	output := make([]rune, 0, int32(len(encoded)))
	_ = output
	if pos != 0 {
		for _, r := range encoded[:pos-1] {
			_ = r
			output = moxierun.Push(output, rune(r))
		}
	}
	i, n, bias := int32(0), initialN, initialBias
	_ = i
	_ = n
	_ = bias
	overflow := false
	_ = overflow
	for pos < int32(len(encoded)) {
		oldI, w := i, int32(1)
		_ = oldI
		_ = w
		for k := base; ; k += base {
			if pos == int32(len(encoded)) {
				return moxierun.Lit(""), punyError([]byte(encoded))
			}
			digit, ok := decodeDigit(encoded[pos])
			_ = digit
			_ = ok
			if !ok {
				return moxierun.Lit(""), punyError([]byte(encoded))
			}
			pos++
			i, overflow = madd(i, digit, w)
			if overflow {
				return moxierun.Lit(""), punyError([]byte(encoded))
			}
			t := k - bias
			_ = t
			if k <= bias {
				t = tmin
			} else if k >= bias+tmax {
				t = tmax
			}
			if digit < t {
				break
			}
			w, overflow = madd(0, w, base-t)
			if overflow {
				return moxierun.Lit(""), punyError([]byte(encoded))
			}
		}
		if int32(len(output)) >= 1024 {
			return moxierun.Lit(""), punyError([]byte(encoded))
		}
		x := int32(int32(len(output)) + 1)
		_ = x
		bias = adapt(i-oldI, x, oldI == 0)
		n += i / x
		i %= x
		if n < 0 || n > utf8.MaxRune {
			return moxierun.Lit(""), punyError([]byte(encoded))
		}
		output = moxierun.Push(output, 0)
		for k := int32(int32(len(output)) - 1); k > i; k-- {
			output[k] = output[k-1]
		}
		output[i] = n
		i++
	}
	return []byte(string(output)), nil
}

func encode(prefix []byte, s []byte) (out []byte, res error) {
	output := make([]byte, int32(len(prefix)), int32(len(prefix))+1+2*int32(len(s)))
	_ = output
	copy(output, prefix)

	runes := punycodeRunes([]byte(s))
	_ = runes
	delta, n, bias := int32(0), initialN, initialBias
	_ = delta
	_ = n
	_ = bias
	b, remaining := int32(0), int32(0)
	_ = b
	_ = remaining
	for _, r := range runes {
		_ = r
		if r < 0x80 {
			b++
			output = moxierun.Push(output, byte(r))
		} else {
			remaining++
		}
	}
	h := b
	_ = h
	if b > 0 {
		output = moxierun.Push(output, '-')
	}
	overflow := false
	_ = overflow
	for remaining != 0 {
		m := int32(0x7fffffff)
		_ = m
		for _, r := range runes {
			_ = r
			if m > r && r >= n {
				m = r
			}
		}
		delta, overflow = madd(delta, m-n, h+1)
		if overflow {
			return moxierun.Lit(""), punyError([]byte(s))
		}
		n = m
		for _, r := range runes {
			_ = r
			if r < n {
				delta++
				if delta < 0 {
					return moxierun.Lit(""), punyError([]byte(s))
				}
				continue
			}
			if r > n {
				continue
			}
			q := delta
			_ = q
			for k := base; ; k += base {
				t := k - bias
				_ = t
				if k <= bias {
					t = tmin
				} else if k >= bias+tmax {
					t = tmax
				}
				if q < t {
					break
				}
				output = moxierun.Push(output, encodeDigit(t+(q-t)%(base-t)))
				q = (q - t) / (base - t)
			}
			output = moxierun.Push(output, encodeDigit(q))
			bias = adapt(delta, h+1, h == b)
			delta = 0
			h++
			remaining--
		}
		delta++
		n++
	}
	return []byte(output), nil
}

func punycodeRunes(s []byte) (rs []rune) {
	i := int32(0)
	_ = i
	for i < int32(len(s)) {
		r, size := utf8.DecodeRune([]byte(s[i:]))
		_ = r
		_ = size
		rs = moxierun.Push(rs, r)
		i += size
	}
	return rs
}

func madd(a int32, b int32, c int32) (next int32, overflow bool) {
	p := int64(b) * int64(c)
	_ = p
	if p > int64(math.MaxInt32)-int64(a) {
		return 0, true
	}
	return a + int32(p), false
}

func decodeDigit(x byte) (digit int32, ok bool) {
	switch {
	case '0' <= x && x <= '9':
		return int32(x - ('0' - 26)), true
	case 'A' <= x && x <= 'Z':
		return int32(x - 'A'), true
	case 'a' <= x && x <= 'z':
		return int32(x - 'a'), true
	}
	return 0, false
}

func encodeDigit(digit int32) (out byte) {
	switch {
	case 0 <= digit && digit < 26:
		return byte(digit + 'a')
	case 26 <= digit && digit < 36:
		return byte(digit + ('0' - 26))
	}
	moxierun.Fatal(moxierun.Lit("idna: internal error in punycode encoding"))
	panic("moxie: unreachable")
}

func adapt(delta int32, numPoints int32, firstTime bool) (out int32) {
	if firstTime {
		delta /= damp
	} else {
		delta /= 2
	}
	delta += delta / numPoints
	k := int32(0)
	_ = k
	for delta > ((base-tmin)*tmax)/2 {
		delta /= base - tmin
		k += base
	}
	return k + (base-tmin+1)*delta/(delta+skew)
}
