package sort

import (
	"moxieout/math/bits"
	"moxieout/moxierun"
	"moxieout/slices"
)

type Interface interface {
	Len() int32
	Less(i int32, j int32) bool
	Swap(i int32, j int32)
}

func Sort(data Interface) {
	n := data.Len()
	_ = n
	if n <= 1 {
		return
	}
	limit := bits.Len(uint32(n))
	_ = limit
	pdqsort(data, 0, n, limit)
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
	shift := uint32(bits.Len(uint32(length)))
	_ = shift
	return uint32(1 << shift)
}

type lessSwap struct {
	Less func(i int32, j int32) bool
	Swap func(i int32, j int32)
}

type reverse struct {
	Interface
}

func (r *reverse) Less(i int32, j int32) (less bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: sort.(*reverse).Less called on nil"))
	}
	return r.Interface.Less(j, i)
}

func Reverse(data Interface) (out Interface) { return &reverse{data} }

func IsSorted(data Interface) (sorted bool) {
	n := data.Len()
	_ = n
	for i := n - 1; i > 0; i-- {
		if data.Less(i, i-1) {
			return false
		}
	}
	return true
}

func compareByteSlices(a []byte, b []byte) (c int32) {
	if moxierun.BytesLess(a, b) {
		return -1
	}
	if moxierun.BytesLess(b, a) {
		return 1
	}
	return 0
}

func Ints(x []int32) { slices.Sort(x) }

func Float64s(x []float64) { slices.Sort(x) }

func Strings(x [][]byte) { slices.SortFunc(x, compareByteSlices) }

func IntsAreSorted(x []int32) (sorted bool) { return slices.IsSorted(x) }

func Float64sAreSorted(x []float64) (sorted bool) { return slices.IsSorted(x) }

func StringsAreSorted(x [][]byte) (sorted bool) {
	return slices.IsSortedFunc(x, compareByteSlices)
}

func Stable(data Interface) { stable(data, data.Len()) }

//mxtogo:generated stringer
func (v lessSwap) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v reverse) String() string {
	return string(moxierun.Render(v))
}
