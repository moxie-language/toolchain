package bytealg

import "moxieout/moxierun"

var MaxLen = int32(-1) >> 31

var MaxBruteForce = MaxLen

func Compare(a []byte, b []byte) (res int32) {

	for i := int32(0); i < int32(len(a)) && i < int32(len(b)); i++ {
		switch {
		case a[i] < b[i]:
			return -1
		case a[i] > b[i]:
			return 1
		}
	}

	switch {
	case int32(len(a)) > int32(len(b)):
		return 1
	case int32(len(a)) < int32(len(b)):
		return -1
	default:
		return 0
	}
	panic("moxie: unreachable")
}

func CompareString(a []byte, b []byte) (res int32) {
	var l int32 = int32(len(a))
	_ = l
	if int32(len(b)) < l {
		l = int32(len(b))
	}
	for i := int32(0); i < l; i++ {
		c1, c2 := a[i], b[i]
		_ = c1
		_ = c2
		if c1 < c2 {
			return -1
		}
		if c1 > c2 {
			return +1
		}
	}
	if int32(len(a)) < int32(len(b)) {
		return -1
	}
	if int32(len(a)) > int32(len(b)) {
		return +1
	}
	return 0
}

func Count(b []byte, c byte) (count int32) {
	var n int32 = 0
	_ = n
	for _, v := range b {
		_ = v
		if v == c {
			n++
		}
	}
	return n
}

func CountString(s []byte, c byte) (count int32) {
	var n int32 = 0
	_ = n
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] == c {
			n++
		}
	}
	return n
}

func Cutover(n int32) (res int32) {
	moxierun.Fatal(moxierun.Lit("cutover is unreachable"))
	panic("moxie: unreachable")
}

func Equal(a []byte, b []byte) (okay bool) {
	if int32(len(a)) != int32(len(b)) {
		return false
	}
	for __moxie_i, v := range a {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if v != b[i] {
			return false
		}
	}
	return true
}

func Index(a []byte, b []byte) (res int32) {
	var n int32 = int32(len(b))
	_ = n
	for i := int32(0); i <= int32(len(a))-n; i++ {
		j := int32(0)
		_ = j
		for j < n && a[i+j] == b[j] {
			j++
		}
		if j == n {
			return i
		}
	}
	return -1
}

func IndexFrom(a []byte, b []byte, from int32) (res int32) {
	var n int32 = int32(len(b))
	_ = n
	for i := from; i <= int32(len(a))-n; i++ {
		j := int32(0)
		_ = j
		for j < n && a[i+j] == b[j] {
			j++
		}
		if j == n {
			return i
		}
	}
	return -1
}

func IndexByte(b []byte, c byte) (res int32) {
	for __moxie_i, v := range b {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if v == c {
			return i
		}
	}
	return -1
}

func IndexByteString(s []byte, c byte) (res int32) {
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}

func IndexByteFrom(s []byte, from int32, c byte) (res int32) {
	return IndexByteFromTo(s, from, int32(int32(len(s))), c)
}

func IndexByteFromTo(s []byte, from int32, to int32, c byte) (res int32) {
	for i := from; i < to; i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}

func IndexString(str []byte, sub []byte) (res int32) {
	var n int32 = int32(len(sub))
	_ = n
	for i := int32(0); i <= int32(len(str))-n; i++ {
		j := int32(0)
		_ = j
		for j < n && str[i+j] == sub[j] {
			j++
		}
		if j == n {
			return i
		}
	}
	return -1
}

var PrimeRK uint32 = 16777619

func HashStrBytes(sep []byte) (hsh uint32, pw uint32) {
	hash := uint32(0)
	_ = hash
	for i := int32(0); i < int32(len(sep)); i++ {
		hash = hash*PrimeRK + uint32(sep[i])
	}
	var pow, sq uint32 = 1, PrimeRK
	_ = pow
	_ = sq
	for i := int32(int32(len(sep))); i > 0; i >>= 1 {
		if i&1 != 0 {
			pow *= sq
		}
		sq *= sq
	}
	return hash, pow
}

func HashStr(sep []byte) (hsh uint32, pw uint32) {
	hash := uint32(0)
	_ = hash
	for i := int32(0); i < int32(len(sep)); i++ {
		hash = hash*PrimeRK + uint32(sep[i])
	}
	var pow, sq uint32 = 1, PrimeRK
	_ = pow
	_ = sq
	for i := int32(int32(len(sep))); i > 0; i >>= 1 {
		if i&1 != 0 {
			pow *= sq
		}
		sq *= sq
	}
	return hash, pow
}

func HashStrRevBytes(sep []byte) (hsh uint32, pw uint32) {
	hash := uint32(0)
	_ = hash
	for i := int32(int32(len(sep)) - 1); i >= 0; i-- {
		hash = hash*PrimeRK + uint32(sep[i])
	}
	var pow, sq uint32 = 1, PrimeRK
	_ = pow
	_ = sq
	for i := int32(int32(len(sep))); i > 0; i >>= 1 {
		if i&1 != 0 {
			pow *= sq
		}
		sq *= sq
	}
	return hash, pow
}

func HashStrRev(sep []byte) (hsh uint32, pw uint32) {
	hash := uint32(0)
	_ = hash
	for i := int32(int32(len(sep)) - 1); i >= 0; i-- {
		hash = hash*PrimeRK + uint32(sep[i])
	}
	var pow, sq uint32 = 1, PrimeRK
	_ = pow
	_ = sq
	for i := int32(int32(len(sep))); i > 0; i >>= 1 {
		if i&1 != 0 {
			pow *= sq
		}
		sq *= sq
	}
	return hash, pow
}

func IndexRabinKarpBytes(s []byte, sep []byte) (res int32) {

	hashsep, pow := HashStrBytes(sep)
	_ = hashsep
	_ = pow
	var n int32 = int32(len(sep))
	_ = n
	var h uint32
	_ = h
	for i := int32(0); i < n; i++ {
		h = h*PrimeRK + uint32(s[i])
	}
	if h == hashsep && Equal(moxierun.Reslice(s, int32(0), int32(n)), sep) {
		return 0
	}
	for i := int32(n); i < int32(len(s)); {
		h *= PrimeRK
		h += uint32(s[i])
		h -= pow * uint32(s[i-n])
		i++
		if h == hashsep && Equal(moxierun.Reslice(s, int32(i-n), int32(i)), sep) {
			return i - n
		}
	}
	return -1
}

func IndexRabinKarp(s []byte, sep []byte) (res int32) {

	hashss, pow := HashStr(sep)
	_ = hashss
	_ = pow
	var n int32 = int32(len(sep))
	_ = n
	var h uint32
	_ = h
	for i := int32(0); i < n; i++ {
		h = h*PrimeRK + uint32(s[i])
	}
	if h == hashss && Equal([]byte(moxierun.Reslice(s, int32(0), int32(n))), []byte(sep)) {
		return 0
	}
	for i := int32(n); i < int32(len(s)); {
		h *= PrimeRK
		h += uint32(s[i])
		h -= pow * uint32(s[i-n])
		i++
		if h == hashss && Equal([]byte(moxierun.Reslice(s, int32(i-n), int32(i))), []byte(sep)) {
			return i - n
		}
	}
	return -1
}

func MakeNoZero(n int32) (out []byte) {

	return make([]byte, n)
}

func LastIndexByte(s []byte, c byte) (res int32) {
	for i := int32(int32(len(s)) - 1); i >= 0; i-- {
		if s[i] == c {
			return i
		}
	}
	return -1
}

func LastIndexByteString(s []byte, c byte) (res int32) {
	for i := int32(int32(len(s)) - 1); i >= 0; i-- {
		if s[i] == c {
			return i
		}
	}
	return -1
}

func LastIndexRabinKarp(s []byte, sep []byte) (res int32) {

	hashss, pow := HashStrRev(sep)
	_ = hashss
	_ = pow
	var n int32 = int32(len(sep))
	_ = n
	var last int32 = int32(len(s)) - n
	_ = last
	var h uint32
	_ = h
	for i := int32(int32(len(s)) - 1); i >= last; i-- {
		h = h*PrimeRK + uint32(s[i])
	}
	if h == hashss && Equal([]byte(moxierun.Reslice(s, int32(last), int32(len(s)))), []byte(sep)) {
		return last
	}
	for i := int32(last - 1); i >= 0; i-- {
		h *= PrimeRK
		h += uint32(s[i])
		h -= pow * uint32(s[i+n])
		if h == hashss && Equal([]byte(moxierun.Reslice(s, int32(i), int32(i+n))), []byte(sep)) {
			return i
		}
	}
	return -1
}
