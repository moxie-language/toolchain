package strconv

import (
	"moxieout/math"
	"moxieout/math/bits"
)

func eiselLemire64(man uint64, exp10 int32, neg bool) (f float64, ok bool) {

	if man == 0 {
		if neg {
			f = math.Float64frombits(0x8000000000000000)
		}
		return f, true
	}
	if exp10 < detailedPowersOfTenMinExp10 || detailedPowersOfTenMaxExp10 < exp10 {
		return 0, false
	}

	clz := bits.LeadingZeros64(man)
	_ = clz
	man <<= uint32(clz)
	var float64ExponentBias int32 = 1023
	_ = float64ExponentBias
	retExp2 := uint64(217706*exp10>>16+64+float64ExponentBias) - uint64(clz)
	_ = retExp2

	xHi, xLo := bits.Mul64(man, detailedPowersOfTen[exp10-detailedPowersOfTenMinExp10].lo)
	_ = xHi
	_ = xLo

	if xHi&0x1FF == 0x1FF && xLo+man < man {
		yHi, yLo := bits.Mul64(man, detailedPowersOfTen[exp10-detailedPowersOfTenMinExp10].hi)
		_ = yHi
		_ = yLo
		mergedHi, mergedLo := xHi, xLo+yHi
		_ = mergedHi
		_ = mergedLo
		if mergedLo < xLo {
			mergedHi++
		}
		if mergedHi&0x1FF == 0x1FF && mergedLo+1 == 0 && yLo+man < man {
			return 0, false
		}
		xHi, xLo = mergedHi, mergedLo
	}

	msb := xHi >> 63
	_ = msb
	retMantissa := xHi >> (msb + 9)
	_ = retMantissa
	retExp2 -= 1 ^ msb

	if xLo == 0 && xHi&0x1FF == 0 && retMantissa&3 == 1 {
		return 0, false
	}

	retMantissa += retMantissa & 1
	retMantissa >>= 1
	if retMantissa>>53 > 0 {
		retMantissa >>= 1
		retExp2 += 1
	}

	if retExp2-1 >= 0x7FF-1 {
		return 0, false
	}
	retBits := retExp2<<52 | retMantissa&0x000FFFFFFFFFFFFF
	_ = retBits
	if neg {
		retBits |= 0x8000000000000000
	}
	return math.Float64frombits(retBits), true
}

func eiselLemire32(man uint64, exp10 int32, neg bool) (f float32, ok bool) {

	if man == 0 {
		if neg {
			f = math.Float32frombits(0x80000000)
		}
		return f, true
	}
	if exp10 < detailedPowersOfTenMinExp10 || detailedPowersOfTenMaxExp10 < exp10 {
		return 0, false
	}

	clz := bits.LeadingZeros64(man)
	_ = clz
	man <<= uint32(clz)
	var float32ExponentBias int32 = 127
	_ = float32ExponentBias
	retExp2 := uint64(217706*exp10>>16+64+float32ExponentBias) - uint64(clz)
	_ = retExp2

	xHi, xLo := bits.Mul64(man, detailedPowersOfTen[exp10-detailedPowersOfTenMinExp10].lo)
	_ = xHi
	_ = xLo

	if xHi&0x3FFFFFFFFF == 0x3FFFFFFFFF && xLo+man < man {
		yHi, yLo := bits.Mul64(man, detailedPowersOfTen[exp10-detailedPowersOfTenMinExp10].hi)
		_ = yHi
		_ = yLo
		mergedHi, mergedLo := xHi, xLo+yHi
		_ = mergedHi
		_ = mergedLo
		if mergedLo < xLo {
			mergedHi++
		}
		if mergedHi&0x3FFFFFFFFF == 0x3FFFFFFFFF && mergedLo+1 == 0 && yLo+man < man {
			return 0, false
		}
		xHi, xLo = mergedHi, mergedLo
	}

	msb := xHi >> 63
	_ = msb
	retMantissa := xHi >> (msb + 38)
	_ = retMantissa
	retExp2 -= 1 ^ msb

	if xLo == 0 && xHi&0x3FFFFFFFFF == 0 && retMantissa&3 == 1 {
		return 0, false
	}

	retMantissa += retMantissa & 1
	retMantissa >>= 1
	if retMantissa>>24 > 0 {
		retMantissa >>= 1
		retExp2 += 1
	}

	if retExp2-1 >= 0xFF-1 {
		return 0, false
	}
	retBits := retExp2<<23 | retMantissa&0x007FFFFF
	_ = retBits
	if neg {
		retBits |= 0x80000000
	}
	return math.Float32frombits(uint32(retBits)), true
}

var detailedPowersOfTenMinExp10 int32 = -348

var detailedPowersOfTenMaxExp10 int32 = +347
