package asn1

import (
	"moxieout/bytes"
	"moxieout/moxierun"
	"moxieout/strconv"
)

var TagBoolean int32 = 1

var TagInteger int32 = 2

var TagBitString int32 = 3

var TagOctetString int32 = 4

var TagNull int32 = 5

var TagOID int32 = 6

var TagEnum int32 = 10

var TagUTF8String int32 = 12

var TagSequence int32 = 16

var TagSet int32 = 17

var TagNumericString int32 = 18

var TagPrintableString int32 = 19

var TagT61String int32 = 20

var TagIA5String int32 = 22

var TagUTCTime int32 = 23

var TagGeneralizedTime int32 = 24

var TagGeneralString int32 = 27

var TagBMPString int32 = 30

var ClassUniversal int32 = 0

var ClassApplication int32 = 1

var ClassContextSpecific int32 = 2

var ClassPrivate int32 = 3

type tagAndLength struct {
	class      int32
	tag        int32
	length     int32
	isCompound bool
}

func (t tagAndLength) String() (s string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("{class:"), []byte(moxierun.Text(t.class)), moxierun.Lit(" tag:"), []byte(moxierun.Text(t.tag)), moxierun.Lit(" length:"), []byte(moxierun.Text(t.length)), moxierun.Lit(" isCompound:"), []byte(moxierun.Text(t.isCompound)), moxierun.Lit("}")}))
}

type fieldParameters struct {
	optional     bool
	explicit     bool
	application  bool
	private      bool
	defaultValue int64
	hasDefault   bool
	tag          int32
	hasTag       bool
	stringType   int32
	stringLike   bool
	timeType     int32
	set          bool
	omitEmpty    bool
}

func (p fieldParameters) String() (s string) {
	def := moxierun.Lit("<nil>")
	_ = def
	if p.hasDefault {
		def = moxierun.Text(p.defaultValue)
	}
	tag := moxierun.Lit("<nil>")
	_ = tag
	if p.hasTag {
		tag = moxierun.Text(p.tag)
	}
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("{optional:"), []byte(moxierun.Text(p.optional)), moxierun.Lit(" explicit:"), []byte(moxierun.Text(p.explicit)), moxierun.Lit(" application:"), []byte(moxierun.Text(p.application)), moxierun.Lit(" private:"), []byte(moxierun.Text(p.private)), moxierun.Lit(" defaultValue:"), []byte(def), moxierun.Lit(" tag:"), []byte(tag), moxierun.Lit(" stringType:"), []byte(moxierun.Text(p.stringType)), moxierun.Lit(" stringLike:"), []byte(moxierun.Text(p.stringLike)), moxierun.Lit(" timeType:"), []byte(moxierun.Text(p.timeType)), moxierun.Lit(" set:"), []byte(moxierun.Text(p.set)), moxierun.Lit(" omitEmpty:"), []byte(moxierun.Text(p.omitEmpty)), moxierun.Lit("}")}))
}

func parseFieldParameters(str []byte) (ret fieldParameters) {
	var part []byte
	_ = part
	for int32(len(str)) > 0 {
		part, str, _ = bytes.Cut(str, moxierun.Lit(","))
		switch {
		case moxierun.BytesEqual(part, moxierun.Lit("optional")):
			ret.optional = true
		case moxierun.BytesEqual(part, moxierun.Lit("explicit")):
			ret.explicit = true
			if !ret.hasTag {
				ret.tag = 0
				ret.hasTag = true
			}
		case moxierun.BytesEqual(part, moxierun.Lit("generalized")):
			ret.timeType = TagGeneralizedTime
		case moxierun.BytesEqual(part, moxierun.Lit("utc")):
			ret.timeType = TagUTCTime
		case moxierun.BytesEqual(part, moxierun.Lit("ia5")):
			ret.stringType = TagIA5String
		case moxierun.BytesEqual(part, moxierun.Lit("printable")):
			ret.stringType = TagPrintableString
		case moxierun.BytesEqual(part, moxierun.Lit("numeric")):
			ret.stringType = TagNumericString
		case moxierun.BytesEqual(part, moxierun.Lit("utf8")):
			ret.stringType = TagUTF8String
		case moxierun.BytesEqual(part, moxierun.Lit("string")):

			ret.stringLike = true
		case bytes.HasPrefix(part, moxierun.Lit("default:")):
			i, err := strconv.ParseInt(moxierun.Reslice(part, int32(8), int32(len(part))), 10, 64)
			if err == nil {
				ret.defaultValue = i
				ret.hasDefault = true
			}
		case bytes.HasPrefix(part, moxierun.Lit("tag:")):
			i, err := strconv.Atoi(moxierun.Reslice(part, int32(4), int32(len(part))))
			if err == nil {
				ret.tag = i
				ret.hasTag = true
			}
		case moxierun.BytesEqual(part, moxierun.Lit("set")):
			ret.set = true
		case moxierun.BytesEqual(part, moxierun.Lit("application")):
			ret.application = true
			if !ret.hasTag {
				ret.tag = 0
				ret.hasTag = true
			}
		case moxierun.BytesEqual(part, moxierun.Lit("private")):
			ret.private = true
			if !ret.hasTag {
				ret.tag = 0
				ret.hasTag = true
			}
		case moxierun.BytesEqual(part, moxierun.Lit("omitempty")):
			ret.omitEmpty = true
		}
	}
	return
}

func getUniversalType(t *_rawType) (matchAny bool, tagNumber int32, isCompound bool, ok bool) {
	switch t {
	case _rawValueTC():
		return true, -1, false, true
	case _objectIdentifierTC():
		return false, TagOID, false, true
	case _bitStringTC():
		return false, TagBitString, false, true
	case _timeTC():
		return false, TagUTCTime, false, true
	case _enumeratedTC():
		return false, TagEnum, false, true
	case _bigIntPtrTC():
		return false, TagInteger, false, true
	}
	switch t.kind() {
	case akBool:
		return false, TagBoolean, false, true
	case akInt, akInt8, akInt16, akInt32, akInt64:
		return false, TagInteger, false, true
	case akStruct:
		return false, TagSequence, true, true
	case akSlice:
		if func() aKind {
			__moxie_recv := t.elem()
			_ = __moxie_recv
			return __moxie_recv.kind()
		}() == akUint8 {
			return false, TagOctetString, false, true
		}
		if bytes.HasSuffix(t.typeName(), moxierun.Lit("SET")) {
			return false, TagSet, true, true
		}
		return false, TagSequence, true, true
	case akBytes:

		return false, TagOctetString, false, true
	}
	return false, 0, false, false
}
