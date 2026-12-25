package strconv

import (
	"moxieout/internal/runtime/math"
)

func Atoi64(s []byte) (out int64, res bool) {
	if int32(len(s)) == 0 {
		return 0, false
	}
	neg := false
	_ = neg
	if s[0] == '-' {
		neg = true
		s = []byte(s[1:])
	}
	un := uint64(0)
	_ = un
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if c < '0' || c > '9' {
			return 0, false
		}
		if un > math.MaxUint64/10 {

			return 0, false
		}
		un *= 10
		un1 := un + uint64(c) - '0'
		_ = un1
		if un1 < un {

			return 0, false
		}
		un = un1
	}
	if !neg && un > uint64(math.MaxInt64) {
		return 0, false
	}
	if neg && un > uint64(math.MaxInt64)+1 {
		return 0, false
	}
	n := int64(un)
	_ = n
	if neg {
		n = -n
	}
	return n, true
}

func Atoi(s []byte) (out int32, res bool) {
	if n, ok := Atoi64([]byte(s)); n == int64(int32(n)) {
		return int32(n), ok
	}
	return 0, false
}

func Atoi32(s []byte) (out int32, res bool) {
	if n, ok := Atoi64([]byte(s)); n == int64(int32(n)) {
		return int32(n), ok
	}
	return 0, false
}
