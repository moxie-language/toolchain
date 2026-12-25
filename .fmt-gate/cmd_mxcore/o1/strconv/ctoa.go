package strconv

import "moxieout/moxierun"

func FormatComplex(re float64, im float64, fmt byte, prec int32, bitSize int32) (ret []byte) {
	moxierun.Fatal(moxierun.Lit("moxie: complex numbers not supported"))
	panic("moxie: unreachable")
}
