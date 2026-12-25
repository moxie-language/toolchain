package asn1

type Tag uint8

var classConstructed int32 = 0x20

var classContextSpecific int32 = 0x80

func (t Tag) Constructed() (out Tag) { return t | Tag(classConstructed) }

func (t Tag) ContextSpecific() (out Tag) {
	return t | Tag(classContextSpecific)
}

var BOOLEAN = Tag(1)

var INTEGER = Tag(2)

var BIT_STRING = Tag(3)

var OCTET_STRING = Tag(4)

var NULL = Tag(5)

var OBJECT_IDENTIFIER = Tag(6)

var ENUM = Tag(10)

var UTF8String = Tag(12)

var SEQUENCE = Tag(16 | classConstructed)

var SET = Tag(17 | classConstructed)

var PrintableString = Tag(19)

var T61String = Tag(20)

var IA5String = Tag(22)

var UTCTime = Tag(23)

var GeneralizedTime = Tag(24)

var GeneralString = Tag(27)
