package dwarf

import (
	"moxieout/moxierun"
	"moxieout/strconv"
)

var _Class_name = moxierun.Lit("ClassUnknownClassAddressClassBlockClassConstantClassExprLocClassFlagClassLinePtrClassLocListPtrClassMacPtrClassRangeListPtrClassReferenceClassReferenceSigClassStringClassReferenceAltClassStringAltClassAddrPtrClassLocListClassRngListClassRngListsPtrClassStrOffsetsPtr")

func __Class_index() (_r0 []uint16) {
	return []uint16{0, 12, 24, 34, 47, 59, 68, 80, 95, 106, 123, 137, 154, 165, 182, 196, 208, 220, 232, 248, 266}
}

func (i Class) String() (_r0 string) {
	v := i
	_ = v
	idx := __Class_index()
	_ = idx
	if v < 0 || v >= Class(int32(len(idx))-1) {
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("Class("), []byte(strconv.FormatInt(int64(v), 10)), moxierun.Lit(")")}))
	}
	return string(moxierun.Reslice(_Class_name, int32(idx[v]), int32(idx[v+1])))
}
