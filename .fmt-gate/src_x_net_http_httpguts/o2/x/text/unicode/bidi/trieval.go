package bidi

type Class uint32

const (
	L        Class = 0
	R              = Class(1)
	EN             = Class(2)
	ES             = Class(3)
	ET             = Class(4)
	AN             = Class(5)
	CS             = Class(6)
	B              = Class(7)
	S              = Class(8)
	WS             = Class(9)
	ON             = Class(10)
	BN             = Class(11)
	NSM            = Class(12)
	AL             = Class(13)
	Control        = Class(14)
	numClass       = Class(15)
	LRO            = Class(16)
	RLO            = Class(17)
	LRE            = Class(18)
	RLE            = Class(19)
	PDF            = Class(20)
	LRI            = Class(21)
	RLI            = Class(22)
	FSI            = Class(23)
	PDI            = Class(24)
)

var unknownClass Class = ^Class(0)

var openMask int32 = 0x10

var xorMaskShift int32 = 5
