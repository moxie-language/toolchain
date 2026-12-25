package strconv

import (
	"moxieout/internal/stringslite"
	"moxieout/moxierun"
)

var fnParseComplex = moxierun.Lit("ParseComplex")

func convErr(err error, s []byte) (syntax error, range_ error) {
	if x, ok := err.(*NumError); ok {
		x.Func = fnParseComplex
		x.Num = stringslite.Clone(s)
		if x.Err == ErrRange {
			return nil, x
		}
	}
	return err, nil
}

func ParseComplex(s []byte, bitSize int32) (ret float64, ret1 float64, rerr error) {
	moxierun.Fatal(moxierun.Lit("moxie: complex numbers not supported"))
	panic("moxie: unreachable")
}
