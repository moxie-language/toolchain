package subtle

import "moxieout/crypto/internal/fips140/subtle"

func ConstantTimeCompare(x []byte, y []byte) (okay int32) {
	return subtle.ConstantTimeCompare(x, y)
}

func ConstantTimeSelect(v int32, x int32, y int32) (n int32) {
	return subtle.ConstantTimeSelect(v, x, y)
}

func ConstantTimeByteEq(x uint8, y uint8) (n int32) {
	return subtle.ConstantTimeByteEq(x, y)
}

func ConstantTimeEq(x int32, y int32) (n int32) {
	return subtle.ConstantTimeEq(x, y)
}

func ConstantTimeCopy(v int32, x []byte, y []byte) {
	subtle.ConstantTimeCopy(v, x, y)
}

func ConstantTimeLessOrEq(x int32, y int32) (n int32) {
	return subtle.ConstantTimeLessOrEq(x, y)
}
