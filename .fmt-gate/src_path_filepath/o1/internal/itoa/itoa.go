package itoa

import "moxieout/moxierun"

func Itoa(val int32) (res []byte) {
	if val < 0 {
		return []byte(moxierun.Concat(moxierun.Lit("-"), []byte(Uitoa(uint32(-val)))))
	}
	return []byte(Uitoa(uint32(val)))
}

func Uitoa(val uint32) (res []byte) {
	if val == 0 {
		return moxierun.Lit("0")
	}
	buf := make([]byte, 20)
	_ = buf
	var i int32 = int32(len(buf)) - 1
	_ = i
	for val >= 10 {
		q := val / 10
		_ = q
		buf[i] = byte('0' + val - q*10)
		i--
		val = q
	}
	buf[i] = byte('0' + val)
	out := make([]byte, 0, 20-i)
	_ = out
	out = moxierun.Push(out, moxierun.Reslice(buf, int32(i), int32(len(buf)))...)
	return []byte(out)
}

var hex = moxierun.Lit("0123456789abcdef")

func Uitox(val uint32) (res []byte) {
	if val == 0 {
		return moxierun.Lit("0x0")
	}
	buf := make([]byte, 20)
	_ = buf
	var i int32 = int32(len(buf)) - 1
	_ = i
	for val >= 16 {
		q := val / 16
		_ = q
		buf[i] = hex[val%16]
		i--
		val = q
	}
	buf[i] = hex[val%16]
	i--
	buf[i] = 'x'
	i--
	buf[i] = '0'
	return []byte(moxierun.Push([]byte{}, moxierun.Reslice(buf, int32(i), int32(len(buf)))...))
}
