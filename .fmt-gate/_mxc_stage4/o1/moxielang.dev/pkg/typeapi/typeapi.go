package typeapi

import (
	"moxieout/moxierun"
	"unsafe"
)

type TypeTag int32

const (
	TagInvalid   TypeTag = 0
	TagBasic             = TypeTag(1)
	TagArray             = TypeTag(2)
	TagSlice             = TypeTag(3)
	TagPointer           = TypeTag(4)
	TagMap               = TypeTag(5)
	TagChan              = TypeTag(6)
	TagStruct            = TypeTag(7)
	TagTuple             = TypeTag(8)
	TagSignature         = TypeTag(9)
	TagInterface         = TypeTag(10)
	TagParam             = TypeTag(11)
	TagNamed             = TypeTag(12)
)

type TNode struct {
	TypeTag TypeTag
}

type Type *TNode

func Of(p unsafe.Pointer) (t Type) { return Type(p) }

//mxtogo:generated stringer
func (v TNode) String() string {
	return string(moxierun.Render(v))
}
