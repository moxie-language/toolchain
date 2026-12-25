package sort

import (
	"moxieout/moxierun"
	"moxieout/slices"
)

func Search(n int32, f func(int32) bool) (idx int32) {
	var (
		i int32 = int32(0)
		j       = n
	)
	_ = i
	_ = j
	for i < j {
		h := int32(uint32(i+j) >> 1)
		_ = h

		if !f(h) {
			i = h + 1
		} else {
			j = h
		}
	}

	return i
}

func Find(n int32, cmp func(int32) int32) (i int32, found bool) {

	i, j := 0, n
	_ = i
	_ = j
	for i < j {
		h := int32(uint32(i+j) >> 1)
		_ = h

		if cmp(h) > 0 {
			i = h + 1
		} else {
			j = h
		}
	}

	return i, i < n && cmp(i) == 0
}

func SearchInts(a []int32, x int32) (idx int32) {
	idx, _ = slices.BinarySearch(a, x)
	return
}

func SearchFloat64s(a []float64, x float64) (idx int32) {
	idx, _ = slices.BinarySearch(a, x)
	return
}

func SearchStrings(a [][]byte, x []byte) (idx int32) {
	var (
		i int32 = int32(0)
		j int32 = int32(int32(len(a)))
	)
	_ = i
	_ = j
	for i < j {
		h := int32(uint32(i+j) >> 1)
		_ = h
		if moxierun.BytesLess([]byte(a[h]), []byte(x)) {
			i = h + 1
		} else {
			j = h
		}
	}
	return i
}
