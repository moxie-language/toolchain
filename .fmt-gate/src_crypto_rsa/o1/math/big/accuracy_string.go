package big

import (
	"moxieout/moxierun"
	"moxieout/strconv"
)

var _Accuracy_name = moxierun.Lit("BelowExactAbove")

func _Accuracy_index() (ruint8 []uint8) { return []uint8{0, 5, 10, 15} }

func (i Accuracy) String() (rs string) {
	i += 1
	idx := _Accuracy_index()
	_ = idx
	if i < 0 || i >= Accuracy(int32(len(idx))-1) {
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("Accuracy("), []byte(strconv.FormatInt(int64(i-1), 10)), moxierun.Lit(")")}))
	}
	return string(moxierun.Reslice(_Accuracy_name, int32(idx[i]), int32(idx[i+1])))
}
