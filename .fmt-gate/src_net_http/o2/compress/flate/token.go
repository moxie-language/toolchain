package flate

var lengthShift int32 = 22

var offsetMask uint32 = 1<<lengthShift - 1

var typeMask = uint32(3) << 30

var literalType = uint32(0) << 30

var matchType = uint32(1) << 30

type token uint32

func literalToken(literal uint32) (t token) {
	return token(literalType + literal)
}

func matchToken(xlength uint32, xoffset uint32) (t token) {
	return token(matchType + xlength<<lengthShift + xoffset)
}

func (t token) literal() (lit uint32) { return uint32(t) - literalType }

func (t token) offset() (off uint32) { return uint32(t) & offsetMask }

func (t token) length() (n uint32) {
	return (uint32(t) - matchType) >> lengthShift
}

func lengthCode(n uint32) (c uint32) {

	return lengthCodes[n]
}

func offsetCode(off uint32) (c uint32) {
	if off < uint32(int32(len(offsetCodes))) {
		return offsetCodes[off]
	}
	if off>>7 < uint32(int32(len(offsetCodes))) {
		return offsetCodes[off>>7] + 14
	}
	return offsetCodes[off>>14] + 28
}
