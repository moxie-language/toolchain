package gover

import (
	"moxieout/moxierun"
)

type Version struct {
	Major []byte
	Minor []byte
	Patch []byte
	Kind  []byte
	Pre   []byte
}

func Compare(x []byte, y []byte) (res int32) {
	vx := Parse(x)
	_ = vx
	vy := Parse(y)
	_ = vy
	if c := CmpInt(vx.Major, vy.Major); c != 0 {
		return c
	}
	if c := CmpInt(vx.Minor, vy.Minor); c != 0 {
		return c
	}
	if c := CmpInt(vx.Patch, vy.Patch); c != 0 {
		return c
	}
	if c := moxierun.CompareText(vx.Kind, vy.Kind); c != 0 {

		return c
	}
	if c := CmpInt(vx.Pre, vy.Pre); c != 0 {
		return c
	}
	return 0
}

func Max(x []byte, y []byte) (res []byte) {
	if Compare(x, y) < 0 {
		return []byte(y)
	}
	return []byte(x)
}

func isZero(v Version) (okay bool) {
	return int32(len(v.Major)) == 0 && int32(len(v.Minor)) == 0 && int32(len(v.Patch)) == 0 && int32(len(v.Kind)) == 0 && int32(len(v.Pre)) == 0
}

func IsLang(x []byte) (okay bool) {
	v := Parse(x)
	_ = v
	return !isZero(v) && int32(len(v.Patch)) == 0 && int32(len(v.Kind)) == 0 && int32(len(v.Pre)) == 0
}

func Lang(x []byte) (res []byte) {
	v := Parse(x)
	_ = v
	if int32(len(v.Minor)) == 0 || moxierun.BytesEqual(v.Major, moxierun.Lit("1")) && moxierun.BytesEqual(v.Minor, moxierun.Lit("0")) {
		return []byte(v.Major)
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(v.Major), moxierun.Lit("."), []byte(v.Minor)}))
}

func IsValid(x []byte) (okay bool) { return !isZero(Parse(x)) }

func Parse(x []byte) (out Version) {
	var v Version
	_ = v

	var ok bool
	_ = ok
	v.Major, x, ok = cutInt(x)
	if !ok {
		return Version{}
	}
	if int32(len(x)) == 0 {

		v.Minor = moxierun.Lit("0")
		v.Patch = moxierun.Lit("0")
		return v
	}

	if x[0] != '.' {
		return Version{}
	}

	v.Minor, x, ok = cutInt(moxierun.Reslice(x, int32(1), int32(len(x))))
	if !ok {
		return Version{}
	}
	if int32(len(x)) == 0 {

		if CmpInt(v.Minor, moxierun.Lit("21")) < 0 {
			v.Patch = moxierun.Lit("0")
		}
		return v
	}

	if x[0] == '.' {
		v.Patch, x, ok = cutInt(moxierun.Reslice(x, int32(1), int32(len(x))))
		if !ok || int32(len(x)) != 0 {

			return Version{}
		}
		return v
	}
	var i int32 = 0
	_ = i
	for i < int32(len(x)) && (x[i] < '0' || '9' < x[i]) {
		if x[i] < 'a' || 'z' < x[i] {
			return Version{}
		}
		i++
	}
	if i == 0 {
		return Version{}
	}
	v.Kind, x = moxierun.Reslice(x, int32(0), int32(i)), moxierun.Reslice(x, int32(i), int32(len(x)))
	if int32(len(x)) == 0 {
		return v
	}
	v.Pre, x, ok = cutInt(x)
	if !ok || int32(len(x)) != 0 {
		return Version{}
	}
	return v
}

func cutInt(x []byte) (n []byte, rest []byte, ok bool) {
	var i int32 = 0
	_ = i
	for i < int32(len(x)) && '0' <= x[i] && x[i] <= '9' {
		i++
	}
	if i == 0 || x[0] == '0' && i != 1 {

		return moxierun.Lit(""), moxierun.Lit(""), false
	}
	return []byte(moxierun.Reslice(x, int32(0), int32(i))), []byte(moxierun.Reslice(x, int32(i), int32(len(x)))), true
}

func CmpInt(x []byte, y []byte) (res int32) {
	if moxierun.BytesEqual(x, y) {
		return 0
	}
	if int32(len(x)) < int32(len(y)) {
		return -1
	}
	if int32(len(x)) > int32(len(y)) {
		return +1
	}
	if moxierun.BytesLess(x, y) {
		return -1
	} else {
		return +1
	}
	panic("moxie: unreachable")
}

func DecInt(decimal []byte) (out []byte) {

	digits := []byte(decimal)
	_ = digits
	var i int32 = int32(len(digits)) - 1
	_ = i
	for ; i >= 0 && digits[i] == '0'; i-- {
		digits[i] = '9'
	}
	if i < 0 {

		return moxierun.Lit("")
	}
	if i == 0 && digits[i] == '1' && int32(len(digits)) > 1 {
		digits = moxierun.Reslice(digits, int32(1), int32(len(digits)))
	} else {
		digits[i]--
	}
	return []byte([]byte(digits))
}

//mxtogo:generated stringer
func (v Version) String() string {
	return string(moxierun.Render(v))
}
