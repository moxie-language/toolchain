package idna

type info uint16

var catSmallMask info = 0x3

var catBigMask info = 0xF8

var indexShift info = 3

var xorBit info = 0x4

var inlineXOR info = 0xE000

var joinShift int32 = 8

var joinMask int32 = 0x07

var attributesMask info = 0x1800

var viramaModifier info = 0x1800

var modifier info = 0x1000

var rtl info = 0x0800

var mayNeedNorm int32 = 0x2000

type category uint16

var unknown category = 0

var mapped category = 1

var disallowedSTD3Mapped category = 2

var deviation category = 3

var valid category = 0x08

var validNV8 category = 0x18

var validXV8 category = 0x28

var disallowed category = 0x40

var disallowedSTD3Valid category = 0x80

var ignored category = 0xC0

const (
	joiningL = (0 + 1)
	joiningD = (1 + 1)
	joiningT = (2 + 1)
	joiningR = (3 + 1)

	joinZWJ      = (4 + 1)
	joinZWNJ     = (5 + 1)
	joinVirama   = (6 + 1)
	numJoinTypes = (7 + 1)
)

func (c info) isMapped() (out bool) { return c&0x3 != 0 }

func (c info) category() (out category) {
	small := c & catSmallMask
	_ = small
	if small != 0 {
		return category(small)
	}
	return category(c & catBigMask)
}

func (c info) joinType() (out info) {
	if c.isMapped() {
		return 0
	}
	return (c >> info(joinShift)) & info(joinMask)
}

func (c info) isModifier() (out bool) {
	return c&(modifier|catSmallMask) == modifier
}

func (c info) isViramaModifier() (out bool) {
	return c&(attributesMask|catSmallMask) == viramaModifier
}
