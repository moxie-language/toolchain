package types

import (
	"moxieout/moxierun"
	"unsafe"
)

type ObjKind int32

const (
	ObjInvalid  ObjKind = 0
	ObjTypeName         = ObjKind(1)
	ObjFunc             = ObjKind(2)
	ObjConst            = ObjKind(3)
	ObjVar              = ObjKind(4)
	ObjPkgName          = ObjKind(5)
	ObjBuiltin          = ObjKind(6)
	ObjLabel            = ObjKind(7)
)

type ONode struct {
	Kind ObjKind
}

type Object *ONode

func (o *object) Object() (x Object) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*object).Object called on nil"))
	}
	return Object(unsafe.Pointer(o))
}

func AsTypeName(o Object) (v *TypeName) {
	if o == nil || o.Kind != ObjTypeName {
		return nil
	}
	return (*TypeName)(unsafe.Pointer(o))
}

func AsTCFunc(o Object) (v *TCFunc) {
	if o == nil || o.Kind != ObjFunc {
		return nil
	}
	return (*TCFunc)(unsafe.Pointer(o))
}

func AsTCConst(o Object) (v *TCConst) {
	if o == nil || o.Kind != ObjConst {
		return nil
	}
	return (*TCConst)(unsafe.Pointer(o))
}

func AsTCVar(o Object) (v *TCVar) {
	if o == nil || o.Kind != ObjVar {
		return nil
	}
	return (*TCVar)(unsafe.Pointer(o))
}

func AsPkgName(o Object) (v *PkgName) {
	if o == nil || o.Kind != ObjPkgName {
		return nil
	}
	return (*PkgName)(unsafe.Pointer(o))
}

func AsBuiltin(o Object) (v *Builtin) {
	if o == nil || o.Kind != ObjBuiltin {
		return nil
	}
	return (*Builtin)(unsafe.Pointer(o))
}

func AsLabel(o Object) (v *Label) {
	if o == nil || o.Kind != ObjLabel {
		return nil
	}
	return (*Label)(unsafe.Pointer(o))
}

type object struct {
	Kind ObjKind
	Pkg  *TCPackage
	Name []byte
	Typ  Type
}

func (o *object) Exported() (ok bool) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*object).Exported called on nil"))
	}
	return int32(len(o.Name)) > 0 && o.Name[0] >= 'A' && o.Name[0] <= 'Z'
}

func ObjectType(o Object) (t Type) {
	if o == nil {
		return nil
	}
	switch o.Kind {
	case ObjTypeName, ObjFunc, ObjConst, ObjVar, ObjPkgName, ObjBuiltin, ObjLabel:
		return (*object)(unsafe.Pointer(o)).Typ
	}
	return nil
}

func ObjectName(o Object) (s []byte) {
	if o == nil {
		return moxierun.Lit("")
	}
	return []byte((*object)(unsafe.Pointer(o)).Name)
}

func ObjectPkg(o Object) (pkg *TCPackage) {
	if o == nil {
		return nil
	}
	return (*object)(unsafe.Pointer(o)).Pkg
}

func ObjectExported(o Object) (ok bool) {
	n := []byte(ObjectName(o))
	_ = n
	return int32(len(n)) > 0 && n[0] >= 'A' && n[0] <= 'Z'
}

type TypeName struct {
	object
}

func NewTypeName(pkg *TCPackage, name []byte, typ Type) (t *TypeName) {
	t = (&TypeName{})
	t.Kind = ObjTypeName
	t.Pkg = pkg
	t.Name = []byte(name)
	t.Typ = typ
	return t
}

func (o TypeName) String() (s string) {
	return string(moxierun.Concat(moxierun.Lit("type "), []byte(o.Name)))
}

type TCFunc struct {
	object
	PtrRecv bool
}

func NewTCFunc(pkg *TCPackage, name []byte, sig Type) (t *TCFunc) {
	t = (&TCFunc{})
	t.Kind = ObjFunc
	t.Pkg = pkg
	t.Name = []byte(name)
	t.Typ = sig
	return t
}

func (o *TCFunc) Signature() (s *Signature) {
	if o == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCFunc).Signature called on nil"))
	}
	if sig := AsSignature(o.Typ); sig != nil {
		return sig
	}
	return nil
}

func (o TCFunc) String() (s string) {
	return string(moxierun.Concat(moxierun.Lit("func "), []byte(o.Name)))
}

type TCConst struct {
	object
	Val ConstVal
}

func NewTCConst(pkg *TCPackage, name []byte, typ Type, val ConstVal) (t *TCConst) {
	t = (&TCConst{})
	t.Kind = ObjConst
	t.Pkg = pkg
	t.Name = []byte(name)
	t.Typ = typ
	t.Val = val
	return t
}

func (o TCConst) String() (s string) {
	v := moxierun.Lit("")
	_ = v
	if o.Val != nil {
		v = []byte(ConstText(o.Val))
	}
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("const "), []byte(o.Name), moxierun.Lit(" = "), []byte(v)}))
}

type ConstKind int32

const (
	ConstInvalid   ConstKind = 0
	ConstBoolKind            = ConstKind(1)
	ConstStrKind             = ConstKind(2)
	ConstIntKind             = ConstKind(3)
	ConstFloatKind           = ConstKind(4)
	ConstNilKind             = ConstKind(5)
)

type CNode struct {
	Kind ConstKind
}

type ConstVal unsafe.Pointer

func (c *ConstBool) Const() (x ConstVal) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*ConstBool).Const called on nil"))
	}
	return ConstVal(unsafe.Pointer(c))
}

func (c *ConstInt) Const() (x ConstVal) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*ConstInt).Const called on nil"))
	}
	return ConstVal(unsafe.Pointer(c))
}

func (c *ConstFloat) Const() (x ConstVal) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*ConstFloat).Const called on nil"))
	}
	return ConstVal(unsafe.Pointer(c))
}

func (c *ConstStr) Const() (x ConstVal) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*ConstStr).Const called on nil"))
	}
	return ConstVal(unsafe.Pointer(c))
}

func (c *ConstNil) Const() (x ConstVal) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*ConstNil).Const called on nil"))
	}
	return ConstVal(unsafe.Pointer(c))
}

func AsConstBool(c ConstVal) (v *ConstBool) {
	if c == nil || (*CNode)(c).Kind != ConstBoolKind {
		return nil
	}
	return (*ConstBool)(unsafe.Pointer(c))
}

func AsConstInt(c ConstVal) (v *ConstInt) {
	if c == nil || (*CNode)(c).Kind != ConstIntKind {
		return nil
	}
	return (*ConstInt)(unsafe.Pointer(c))
}

func AsConstFloat(c ConstVal) (v *ConstFloat) {
	if c == nil || (*CNode)(c).Kind != ConstFloatKind {
		return nil
	}
	return (*ConstFloat)(unsafe.Pointer(c))
}

func AsConstStr(c ConstVal) (v *ConstStr) {
	if c == nil || (*CNode)(c).Kind != ConstStrKind {
		return nil
	}
	return (*ConstStr)(unsafe.Pointer(c))
}

func AsConstNil(c ConstVal) (v *ConstNil) {
	if c == nil || (*CNode)(c).Kind != ConstNilKind {
		return nil
	}
	return (*ConstNil)(unsafe.Pointer(c))
}

func ConstKindOf(c ConstVal) (k ConstKind) {
	if c == nil {
		return ConstInvalid
	}
	return (*CNode)(c).Kind
}

func ConstText(c ConstVal) (s []byte) {
	if c == nil {
		return moxierun.Lit("")
	}
	switch (*CNode)(c).Kind {
	case ConstBoolKind:
		return []byte(func() string {
			__moxie_recv := AsConstBool(c)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case ConstStrKind:
		return []byte(func() string {
			__moxie_recv := AsConstStr(c)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case ConstIntKind:
		return []byte(func() string {
			__moxie_recv := AsConstInt(c)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case ConstFloatKind:
		return []byte(func() string {
			__moxie_recv := AsConstFloat(c)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case ConstNilKind:
		return []byte(func() string {
			__moxie_recv := AsConstNil(c)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	}
	return moxierun.Lit("")
}

type PkgName struct {
	object
	Imported *TCPackage
}

func NewPkgName(pkg *TCPackage, name []byte, imported *TCPackage) (p *PkgName) {
	p = (&PkgName{})
	p.Kind = ObjPkgName
	p.Pkg = pkg
	p.Name = []byte(name)
	p.Imported = imported
	return p
}

func (o PkgName) String() (s string) {
	return string(moxierun.Concat(moxierun.Lit("package "), []byte(o.Name)))
}

type BuiltinID int32

const (
	BuiltinCap       BuiltinID = 0
	BuiltinClear               = BuiltinID(1)
	BuiltinClose               = BuiltinID(2)
	BuiltinComplex             = BuiltinID(3)
	BuiltinCopy                = BuiltinID(4)
	BuiltinDelete              = BuiltinID(5)
	BuiltinImag                = BuiltinID(6)
	BuiltinLen                 = BuiltinID(7)
	BuiltinMake                = BuiltinID(8)
	BuiltinNew                 = BuiltinID(9)
	BuiltinPanic               = BuiltinID(10)
	BuiltinPrint               = BuiltinID(11)
	BuiltinPrintln             = BuiltinID(12)
	BuiltinReal                = BuiltinID(13)
	BuiltinRecover             = BuiltinID(14)
	BuiltinSpawn               = BuiltinID(15)
	BuiltinMin                 = BuiltinID(16)
	BuiltinMax                 = BuiltinID(17)
	BuiltinPut                 = BuiltinID(18)
	BuiltinPush                = BuiltinID(19)
	BuiltinPop                 = BuiltinID(20)
	BuiltinResize              = BuiltinID(21)
	BuiltinShutdown            = BuiltinID(22)
	BuiltinEdgeAlloc           = BuiltinID(23)
)

type Builtin struct {
	object
	Id BuiltinID
}

func newBuiltin(name []byte, id BuiltinID) (b *Builtin) {
	b = (&Builtin{})
	b.Kind = ObjBuiltin
	b.Name = []byte(name)
	b.Id = id
	return b
}

func (o Builtin) String() (s string) {
	return string(moxierun.Concat(moxierun.Lit("builtin "), []byte(o.Name)))
}

type Label struct {
	object
	Used bool
}

func NewLabel(pkg *TCPackage, name []byte) (l *Label) {
	l = (&Label{})
	l.Kind = ObjLabel
	l.Pkg = pkg
	l.Name = []byte(name)
	return l
}

func (o Label) String() (s string) {
	return string(moxierun.Concat(moxierun.Lit("label "), []byte(o.Name)))
}

//mxtogo:generated stringer
func (v ONode) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v object) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v CNode) String() string {
	return string(moxierun.Render(v))
}
