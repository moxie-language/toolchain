package big

import (
	"moxieout/moxierun"
	"moxieout/strconv"
)

var _RoundingMode_name = moxierun.Lit("ToNearestEvenToNearestAwayToZeroAwayFromZeroToNegativeInfToPositiveInf")

func _RoundingMode_index() (ruint8 []uint8) {
	return []uint8{0, 13, 26, 32, 44, 57, 70}
}

func (i RoundingMode) String() (rs string) {
	idx := _RoundingMode_index()
	_ = idx
	if i >= RoundingMode(int32(len(idx))-1) {
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("RoundingMode("), []byte(strconv.FormatInt(int64(i), 10)), moxierun.Lit(")")}))
	}
	return string(moxierun.Reslice(_RoundingMode_name, int32(idx[i]), int32(idx[i+1])))
}
