package slices

import (
	"moxieout/cmp"
	"moxieout/math/bits"
	"moxieout/moxierun"
)

func Sort[S ~[]E, E cmp.Ordered](x S) {
	var n int32 = int32(len(x))
	_ = n
	pdqsortOrdered(x, 0, n, bits.Len(uint32(n)))
}

func SortFunc[S ~[]E, E any](x S, less func(ea E, eb E) int32) {
	var n int32 = int32(len(x))
	_ = n
	pdqsortCmpFunc(x, 0, n, bits.Len(uint32(n)), less)
}

func SortStableFunc[S ~[]E, E any](x S, less func(ea E, eb E) int32) {
	stableCmpFunc(x, int32(len(x)), less)
}

func IsSorted[S ~[]E, E cmp.Ordered](x S) (sorted bool) {
	for i := int32(int32(len(x)) - 1); i > 0; i-- {
		if cmp.Less(x[i], x[i-1]) {
			return false
		}
	}
	return true
}

func IsSortedFunc[S ~[]E, E any](x S, less func(ea E, eb E) int32) (sorted bool) {
	for i := int32(int32(len(x)) - 1); i > 0; i-- {
		if less(x[i], x[i-1]) < 0 {
			return false
		}
	}
	return true
}

func Min[S ~[]E, E cmp.Ordered](x S) (out E) {
	if int32(len(x)) < 1 {
		moxierun.Fatal(moxierun.Lit("slices.Min: empty list"))
	}
	m := x[0]
	_ = m
	for i := int32(1); i < int32(len(x)); i++ {
		m = min(m, x[i])
	}
	return m
}

func MinFunc[S ~[]E, E any](x S, less func(ea E, eb E) int32) (out E) {
	if int32(len(x)) < 1 {
		moxierun.Fatal(moxierun.Lit("slices.MinFunc: empty list"))
	}
	m := x[0]
	_ = m
	for i := int32(1); i < int32(len(x)); i++ {
		if less(x[i], m) < 0 {
			m = x[i]
		}
	}
	return m
}

func Max[S ~[]E, E cmp.Ordered](x S) (out E) {
	if int32(len(x)) < 1 {
		moxierun.Fatal(moxierun.Lit("slices.Max: empty list"))
	}
	m := x[0]
	_ = m
	for i := int32(1); i < int32(len(x)); i++ {
		m = max(m, x[i])
	}
	return m
}

func MaxFunc[S ~[]E, E any](x S, less func(ea E, eb E) int32) (out E) {
	if int32(len(x)) < 1 {
		moxierun.Fatal(moxierun.Lit("slices.MaxFunc: empty list"))
	}
	m := x[0]
	_ = m
	for i := int32(1); i < int32(len(x)); i++ {
		if less(x[i], m) > 0 {
			m = x[i]
		}
	}
	return m
}

func BinarySearch[S ~[]E, E cmp.Ordered](x S, target E) (idx int32, found bool) {
	var n int32 = int32(len(x))
	_ = n
	var (
		i int32 = int32(0)
		j int32 = int32(n)
	)
	_ = i
	_ = j
	for i < j {
		h := int32(uint32(i+j) >> 1)
		_ = h

		if cmp.Less(x[h], target) {
			i = h + 1
		} else {
			j = h
		}
	}

	return i, i < n && (moxierun.Equal(x[i], target) || (isNaN(x[i]) && isNaN(target)))
}

func BinarySearchFunc[S ~[]E, E any, T any](x S, target T, less func(E, T) int32) (idx int32, found bool) {
	var n int32 = int32(len(x))
	_ = n
	var (
		i int32 = int32(0)
		j int32 = int32(n)
	)
	_ = i
	_ = j
	for i < j {
		h := int32(uint32(i+j) >> 1)
		_ = h

		if less(x[h], target) < 0 {
			i = h + 1
		} else {
			j = h
		}
	}

	return i, i < n && less(x[i], target) == 0
}

type sortedHint int32

const (
	unknownHint    sortedHint = 0
	increasingHint            = sortedHint(1)
	decreasingHint            = sortedHint(2)
)

type xorshift uint64

func (r xorshift) Next() (v uint64) {
	r ^= r <<
		13
	r ^= r >>
		7
	r ^= r <<
		17
	return uint64(r)
}

func nextPowerOfTwo(length int32) (n uint32) {
	return 1 << bits.Len(uint32(length))
}

func isNaN[T cmp.Ordered](x T) (nan bool) { return !moxierun.Equal(x, x) }
