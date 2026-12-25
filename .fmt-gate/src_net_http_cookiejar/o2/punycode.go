package cookiejar

import (
	"moxieout/bytes"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/net/http/internal/ascii"
	"moxieout/unicode/utf8"
)

var base int32 = 36

var damp int32 = 700

var initialBias int32 = 72

var initialN int32 = 128

var skew int32 = 38

var tmax int32 = 26

var tmin int32 = 1

func encode(prefix []byte, s []byte) (rs []byte, rerr error) {
	output := make([]byte, int32(len(prefix)), int32(len(prefix))+1+2*int32(len(s)))
	_ = output
	copy(output, prefix)
	delta, n, bias := int32(0), initialN, initialBias
	_ = delta
	_ = n
	_ = bias
	b, remaining := int32(0), int32(0)
	_ = b
	_ = remaining
	cps := runesOf(s)
	_ = cps
	for _, r := range cps {
		_ = r
		if r < rune(utf8.RuneSelf) {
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
	for remaining != 0 {
		m := int32(0x7fffffff)
		_ = m
		for _, r := range cps {
			_ = r
			if m > r && r >= n {
				m = r
			}
		}
		delta += (m - n) * (h + 1)
		if delta < 0 {
			return moxierun.Lit(""), fmt.Errorf(moxierun.Lit("cookiejar: invalid label %q"), s)
		}
		n = m
		for _, r := range cps {
			_ = r
			if r < n {
				delta++
				if delta < 0 {
					return moxierun.Lit(""), fmt.Errorf(moxierun.Lit("cookiejar: invalid label %q"), s)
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
				if t < tmin {
					t = tmin
				} else if t > tmax {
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

func runesOf(s []byte) (out []rune) {
	out = make([]rune, 0)
	for i := int32(0); i < int32(len(s)); {
		r, size := utf8.DecodeRuneInStringAt(s, i)
		_ = r
		_ = size
		if size <= 0 {
			break
		}
		out = moxierun.Push(out, r)
		i += size
	}
	return out
}

func encodeDigit(digit int32) (rn byte) {
	switch {
	case 0 <= digit && digit < 26:
		return byte(digit + 'a')
	case 26 <= digit && digit < 36:
		return byte(digit + ('0' - 26))
	}
	moxierun.Fatal(moxierun.Lit("cookiejar: internal error in punycode encoding"))
	panic("moxie: unreachable")
}

func adapt(delta int32, numPoints int32, firstTime bool) (rn int32) {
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

var acePrefix = moxierun.Lit("xn--")

func toASCII(s []byte) (rs []byte, rerr error) {
	if ascii.Is(s) {
		return []byte(s), nil
	}
	labels := bytes.Split([]byte(s), moxierun.Lit("."))
	_ = labels
	for __moxie_i, label := range labels {
		_ = __moxie_i
		_ = label
		var i int32 = int32(__moxie_i)
		_ = i
		if !ascii.Is(label) {
			a, err := encode(acePrefix, label)
			_ = a
			_ = err
			if err != nil {
				return moxierun.Lit(""), err
			}
			labels[i] = []byte(a)
		}
	}
	return []byte(bytes.Join(labels, moxierun.Lit("."))), nil
}
