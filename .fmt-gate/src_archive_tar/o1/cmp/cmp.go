package cmp

import "moxieout/moxierun"

type Ordered interface {
	~int32 | ~int8 | ~int16 | ~int64 | ~uint32 | ~uint8 | ~uint16 | ~uint64 | ~uintptr | ~float32 | ~float64 | ~string
}

func Less[T Ordered](x T, y T) (less bool) {
	return (isNaN(x) && !isNaN(y)) || x < y
}

func Compare[T Ordered](x T, y T) (c int32) {
	xNaN := isNaN(x)
	_ = xNaN
	yNaN := isNaN(y)
	_ = yNaN
	if xNaN {
		if yNaN {
			return 0
		}
		return -1
	}
	if yNaN {
		return +1
	}
	if x < y {
		return -1
	}
	if x > y {
		return +1
	}
	return 0
}

func isNaN[T Ordered](x T) (nan bool) { return !moxierun.Equal(x, x) }

func Or[T any](vals ...T) (v T) {
	var zero T
	_ = zero
	for _, val := range vals {
		_ = val
		if !moxierun.Equal(val, zero) {
			return val
		}
	}
	return zero
}
