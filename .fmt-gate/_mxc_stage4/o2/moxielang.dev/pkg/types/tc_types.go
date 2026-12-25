package types

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"

	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxielang.dev/pkg/typeapi"
)

func (t *Basic) Type() (x Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Basic).Type called on nil"))
	}
	return typeapi.Of(unsafe.Pointer(t))
}

func (t *Array) Type() (x Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Array).Type called on nil"))
	}
	return typeapi.Of(unsafe.Pointer(t))
}

func (t *Slice) Type() (x Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Slice).Type called on nil"))
	}
	return typeapi.Of(unsafe.Pointer(t))
}

func (t *Pointer) Type() (x Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Pointer).Type called on nil"))
	}
	return typeapi.Of(unsafe.Pointer(t))
}

func (t *TCMap) Type() (x Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCMap).Type called on nil"))
	}
	return typeapi.Of(unsafe.Pointer(t))
}

func (t *TCChan) Type() (x Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCChan).Type called on nil"))
	}
	return typeapi.Of(unsafe.Pointer(t))
}

func (t *TCStruct) Type() (x Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCStruct).Type called on nil"))
	}
	return typeapi.Of(unsafe.Pointer(t))
}

func (t *Tuple) Type() (x Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Tuple).Type called on nil"))
	}
	return typeapi.Of(unsafe.Pointer(t))
}

func (t *Signature) Type() (x Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Signature).Type called on nil"))
	}
	return typeapi.Of(unsafe.Pointer(t))
}

func (t *TCInterface) Type() (x Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCInterface).Type called on nil"))
	}
	return typeapi.Of(unsafe.Pointer(t))
}

func (t *TypeParam) Type() (x Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TypeParam).Type called on nil"))
	}
	return typeapi.Of(unsafe.Pointer(t))
}

func (t *Named) Type() (x Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Named).Type called on nil"))
	}
	return typeapi.Of(unsafe.Pointer(t))
}

func AsBasic(t Type) (v *Basic) {
	if t == nil || t.TypeTag != typeapi.TagBasic {
		return nil
	}
	return (*Basic)(unsafe.Pointer(t))
}

func AsArray(t Type) (v *Array) {
	if t == nil || t.TypeTag != typeapi.TagArray {
		return nil
	}
	return (*Array)(unsafe.Pointer(t))
}

func AsSlice(t Type) (v *Slice) {
	if t == nil || t.TypeTag != typeapi.TagSlice {
		return nil
	}
	return (*Slice)(unsafe.Pointer(t))
}

func AsPointer(t Type) (v *Pointer) {
	if t == nil {
		return nil
	}

	if p := uintptr(unsafe.Pointer(t)); p < 0x10000 {
		moxierun.Println(moxierun.Lit("types.AsPointer: wild type"), uint64(p))
		runtime.SovPrintStackWords(16)
		moxierun.Println(moxierun.Lit(""))
		moxierun.Fatal(moxierun.Lit("types.AsPointer: a Type that is not an address"))
	}
	if t.TypeTag != typeapi.TagPointer {
		return nil
	}
	return (*Pointer)(unsafe.Pointer(t))
}

func AsTCMap(t Type) (v *TCMap) {
	if t == nil || t.TypeTag != typeapi.TagMap {
		return nil
	}
	return (*TCMap)(unsafe.Pointer(t))
}

func AsTCChan(t Type) (v *TCChan) {
	if t == nil || t.TypeTag != typeapi.TagChan {
		return nil
	}
	return (*TCChan)(unsafe.Pointer(t))
}

func AsTCStruct(t Type) (v *TCStruct) {
	if t == nil || t.TypeTag != typeapi.TagStruct {
		return nil
	}
	return (*TCStruct)(unsafe.Pointer(t))
}

func AsTuple(t Type) (v *Tuple) {
	if t == nil || t.TypeTag != typeapi.TagTuple {
		return nil
	}
	return (*Tuple)(unsafe.Pointer(t))
}

func AsSignature(t Type) (v *Signature) {
	if t == nil || t.TypeTag != typeapi.TagSignature {
		return nil
	}
	return (*Signature)(unsafe.Pointer(t))
}

func AsTCInterface(t Type) (v *TCInterface) {
	if t == nil || t.TypeTag != typeapi.TagInterface {
		return nil
	}
	return (*TCInterface)(unsafe.Pointer(t))
}

func AsTypeParam(t Type) (v *TypeParam) {
	if t == nil || t.TypeTag != typeapi.TagParam {
		return nil
	}
	return (*TypeParam)(unsafe.Pointer(t))
}

func AsNamed(t Type) (v *Named) {
	if t == nil || t.TypeTag != typeapi.TagNamed {
		return nil
	}
	return (*Named)(unsafe.Pointer(t))
}

func Underlying(t Type) (u Type) {
	if t == nil {
		return nil
	}
	if t.TypeTag == typeapi.TagNamed {
		return func() Type {
			__moxie_recv := AsNamed(t)
			_ = __moxie_recv
			return __moxie_recv.Underlying()
		}()
	}
	return t
}

type BasicKind int32

const (
	Invalid BasicKind = 0

	Bool = BasicKind(1)

	Int8    = BasicKind(2)
	Int16   = BasicKind(3)
	Int32   = BasicKind(4)
	Int64   = BasicKind(5)
	Uint8   = BasicKind(6)
	Uint16  = BasicKind(7)
	Uint32  = BasicKind(8)
	Uint64  = BasicKind(9)
	Uintptr = BasicKind(10)

	Float32 = BasicKind(11)
	Float64 = BasicKind(12)

	TCString = BasicKind(13)

	UnsafePointer = BasicKind(14)

	UntypedBool   = BasicKind(15)
	UntypedInt    = BasicKind(16)
	UntypedRune   = BasicKind(17)
	UntypedFloat  = BasicKind(18)
	UntypedString = BasicKind(19)
	UntypedNil    = BasicKind(20)
)

type BasicInfo uint32

const (
	IsBoolean  BasicInfo = 1 << 0
	IsInteger            = BasicInfo(1 << 1)
	IsUnsigned           = BasicInfo(1 << 2)
	IsFloat              = BasicInfo(1 << 3)
	IsString             = BasicInfo(1 << 4)
	IsUntyped            = BasicInfo(1 << 5)
	IsOrdered            = BasicInfo(1 << 6)
	IsNumeric            = BasicInfo(1 << 7)
)

type Basic struct {
	TypeTag typeapi.TypeTag
	Kind    BasicKind
	Info    BasicInfo
	Name    []byte
	Methods []*TCFunc
}

func NewBasic(kind BasicKind, info BasicInfo, name []byte) (t *Basic) {
	t = (&Basic{})
	t.TypeTag = typeapi.TagBasic
	t.Kind = kind
	t.Info = info
	t.Name = []byte(name)
	return t
}

func (t Basic) String() (s string) { return string(t.Name) }

func (t *Basic) NumMethods() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Basic).NumMethods called on nil"))
	}
	return int32(len(t.Methods))
}

func (t *Basic) Method(i int32) (tv *TCFunc) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Basic).Method called on nil"))
	}
	return t.Methods[i]
}

func (t *Basic) AddMethod(m *TCFunc) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Basic).AddMethod called on nil"))
	}
	for i := int32(0); i < int32(len(t.Methods)); i++ {
		if moxierun.BytesEqual([]byte(t.Methods[i].Name), []byte(m.Name)) {
			t.Methods[i] = m
			return
		}
	}
	growFuncs(&t.Methods, m)
}

func (t *Named) AddMethod(m *TCFunc) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Named).AddMethod called on nil"))
	}
	for i := int32(0); i < int32(len(t.Methods)); i++ {
		if moxierun.BytesEqual([]byte(t.Methods[i].Name), []byte(m.Name)) {
			t.Methods[i] = m
			return
		}
	}
	var n int32 = int32(len(t.Methods))
	_ = n
	if n >= int32(cap(t.Methods)) {
		oldBuf := t.Methods
		_ = oldBuf

		saved := runtime.CurrentArena()
		_ = saved
		runtime.SetCurrentArena(runtime.RootArena())
		t.Methods = make([]*TCFunc, n, n+4)
		runtime.SetCurrentArena(saved)
		for j := int32(0); j < n; j++ {
			t.Methods[j] = oldBuf[j]
		}
	}
	t.Methods = moxierun.Resize(t.Methods, n+1)
	t.Methods[n] = m
}

func UntypedToTyped(b *Basic) (t Type) {
	switch b.Kind {
	case UntypedBool:
		return Typ[Bool].Type()
	case UntypedInt:
		return Typ[Int64].Type()
	case UntypedRune:
		if Universe != nil {
			obj := Universe.Lookup(moxierun.Lit("rune"))
			_ = obj
			if tn := AsTypeName(obj); tn != nil {
				return tn.Typ
			}
		}
		return Typ[Int32].Type()
	case UntypedFloat:
		return Typ[Float64].Type()
	case UntypedString:
		return Typ[TCString].Type()
	}
	return nil
}

type Array struct {
	TypeTag typeapi.TypeTag
	Len     int64
	Elem    Type
}

func NewArray(elem Type, n int64) (a *Array) {
	saved := enterTypeAlloc()
	_ = saved
	a = (&Array{})
	a.TypeTag = typeapi.TagArray
	a.Len = n
	a.Elem = elem
	leaveTypeAlloc(saved)
	return a
}

func (t Array) String() (s string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(token.Itoa64(t.Len)), moxierun.Lit("]"), []byte(typeString(t.Elem))}))
}

type typeAllocState struct {
	arena *runtime.Arena
}

var typeAlloc *typeAllocState = &typeAllocState{}

func SetTypeArena(a *runtime.Arena) { typeAlloc.arena = a }

func enterTypeAlloc() (saved *runtime.Arena) {
	a := typeAlloc.arena
	_ = a
	if a == nil {
		return nil
	}
	saved = runtime.CurrentArena()
	runtime.SetCurrentArena(a)
	return saved
}

func leaveTypeAlloc(saved *runtime.Arena) {
	if saved != nil {
		runtime.SetCurrentArena(saved)
	}
}

type Slice struct {
	TypeTag typeapi.TypeTag
	Elem    Type
}

func NewSlice(elem Type) (s *Slice) {
	saved := enterTypeAlloc()
	_ = saved
	s = (&Slice{})
	s.TypeTag = typeapi.TagSlice
	s.Elem = elem
	leaveTypeAlloc(saved)
	return s
}

func (t Slice) String() (s string) {
	return string(moxierun.Concat(moxierun.Lit("[]"), []byte(typeString(t.Elem))))
}

type Pointer struct {
	TypeTag typeapi.TypeTag
	Base    Type
}

func NewPointer(base Type) (p *Pointer) {
	saved := enterTypeAlloc()
	_ = saved
	p = (&Pointer{})
	p.TypeTag = typeapi.TagPointer
	p.Base = base
	leaveTypeAlloc(saved)
	return p
}

func (t *Pointer) Elem() (tv Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Pointer).Elem called on nil"))
	}
	return t.Base
}

func (t Pointer) String() (s string) {
	return string(moxierun.Concat(moxierun.Lit("*"), []byte(typeString(t.Base))))
}

type TCMap struct {
	TypeTag typeapi.TypeTag
	Key     Type
	Elem    Type
}

func NewTCMap(key Type, elem Type) (t *TCMap) {
	saved := enterTypeAlloc()
	_ = saved
	t = (&TCMap{})
	t.TypeTag = typeapi.TagMap
	t.Key = key
	t.Elem = elem
	leaveTypeAlloc(saved)
	return t
}

func (t TCMap) String() (s string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("map["), []byte(typeString(t.Key)), moxierun.Lit("]"), []byte(typeString(t.Elem))}))
}

type TCChanDir int32

const (
	TCSendRecv TCChanDir = 0
	TCSendOnly           = TCChanDir(1)
	TCRecvOnly           = TCChanDir(2)
)

type TCChan struct {
	TypeTag typeapi.TypeTag
	Dir     TCChanDir
	Elem    Type
}

func NewTCChan(dir TCChanDir, elem Type) (t *TCChan) {
	saved := enterTypeAlloc()
	_ = saved
	t = (&TCChan{})
	t.TypeTag = typeapi.TagChan
	t.Dir = dir
	t.Elem = elem
	leaveTypeAlloc(saved)
	return t
}

func (t TCChan) String() (s string) {
	switch t.Dir {
	case TCSendOnly:
		return string(moxierun.Concat(moxierun.Lit("chan<- "), []byte(typeString(t.Elem))))
	case TCRecvOnly:
		return string(moxierun.Concat(moxierun.Lit("<-chan "), []byte(typeString(t.Elem))))
	}
	return string(moxierun.Concat(moxierun.Lit("chan "), []byte(typeString(t.Elem))))
}

type TCVar struct {
	Kind      ObjKind
	Pkg       *TCPackage
	Name      []byte
	Typ       Type
	Anonymous bool
	Used      bool
	Pos       interface {
	}
}

func NewTCVar(pkg *TCPackage, name []byte, typ Type) (t *TCVar) {
	saved := enterTypeAlloc()
	_ = saved
	t = (&TCVar{})
	t.Kind = ObjVar
	t.Pkg = pkg
	t.Name = []byte(name)
	t.Typ = typ
	leaveTypeAlloc(saved)
	return t
}

func NewTCField(pkg *TCPackage, name []byte, typ Type, anonymous bool) (t *TCVar) {
	saved := enterTypeAlloc()
	_ = saved
	t = (&TCVar{})
	t.Kind = ObjVar
	t.Pkg = pkg
	t.Name = []byte(name)
	t.Typ = typ
	t.Anonymous = anonymous
	leaveTypeAlloc(saved)
	return t
}

func (v *TCVar) Object() (x Object) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCVar).Object called on nil"))
	}
	return Object(unsafe.Pointer(v))
}

func (v *TCVar) Exported() (ok bool) {
	if v == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCVar).Exported called on nil"))
	}
	return int32(len(v.Name)) > 0 && v.Name[0] >= 'A' && v.Name[0] <= 'Z'
}

func (v TCVar) String() (s string) { return string(v.Name) }

type TCStruct struct {
	TypeTag typeapi.TypeTag
	Fields  []*TCVar
	Tags    [][]byte
}

func NewTCStruct(fields []*TCVar, tags [][]byte) (t *TCStruct) {
	saved := enterTypeAlloc()
	_ = saved
	t = (&TCStruct{})
	t.TypeTag = typeapi.TagStruct
	t.Fields = fields
	t.Tags = tags
	leaveTypeAlloc(saved)
	return t
}

func TagText(lit []byte) (s []byte) {
	if int32(len(lit)) >= 2 && lit[0] == '`' && lit[int32(len(lit))-1] == '`' {
		return []byte(lit[1 : int32(len(lit))-1])
	}
	return []byte(lit)
}

func (t *TCStruct) NumFields() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCStruct).NumFields called on nil"))
	}
	if t == nil {
		return 0
	}
	return int32(len(t.Fields))
}

func (t *TCStruct) Field(i int32) (tv *TCVar) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCStruct).Field called on nil"))
	}
	if t == nil {
		return nil
	}
	return t.Fields[i]
}

func (t *TCStruct) Tag(i int32) (s []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCStruct).Tag called on nil"))
	}
	if i < int32(len(t.Tags)) {
		return []byte(t.Tags[i])
	}
	return moxierun.Lit("")
}

func (t *TCStruct) Underlying() (tv Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCStruct).Underlying called on nil"))
	}
	return t.Type()
}

func (t TCStruct) String() (s string) {
	var sb strbuf
	_ = sb
	sb.WriteString(moxierun.Lit("struct{"))
	for __moxie_i, f := range t.Fields {
		_ = __moxie_i
		_ = f
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			sb.WriteString(moxierun.Lit("; "))
		}
		if !f.Anonymous {
			sb.WriteString([]byte(f.Name))
			sb.WriteByte(' ')
		}
		sb.WriteString([]byte(typeString(f.Typ)))
		if tag := []byte(t.Tag(i)); int32(len(tag)) != 0 {
			sb.WriteString(moxierun.Lit(" \""))
			sb.WriteString([]byte(tag))
			sb.WriteByte('"')
		}
	}
	sb.WriteByte('}')
	return string(sb.String())
}

type Tuple struct {
	TypeTag typeapi.TypeTag
	Vars    []*TCVar
}

func NewTuple(vars ...*TCVar) (t *Tuple) {
	saved := enterTypeAlloc()
	_ = saved
	t = (&Tuple{})
	t.TypeTag = typeapi.TagTuple
	t.Vars = vars
	leaveTypeAlloc(saved)
	return t
}

func NewTupleOf(vars []*TCVar) (t *Tuple) {
	saved := enterTypeAlloc()
	_ = saved
	t = (&Tuple{})
	t.TypeTag = typeapi.TagTuple
	t.Vars = vars
	leaveTypeAlloc(saved)
	return t
}

func (t *Tuple) Len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Tuple).Len called on nil"))
	}
	return int32(len(t.Vars))
}

func (t *Tuple) At(i int32) (tv *TCVar) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Tuple).At called on nil"))
	}
	return t.Vars[i]
}

func (t *Tuple) Underlying() (tv Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Tuple).Underlying called on nil"))
	}
	return t.Type()
}

func (t *Tuple) String() (s string) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Tuple).String called on nil"))
	}
	if t == nil || int32(len(t.Vars)) == 0 {
		return string(moxierun.Lit("()"))
	}
	var sb strbuf
	_ = sb
	sb.WriteByte('(')
	for __moxie_i, v := range t.Vars {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			sb.WriteString(moxierun.Lit(", "))
		}
		sb.WriteString([]byte(typeString(v.Typ)))
	}
	sb.WriteByte(')')
	return string(sb.String())
}

type Signature struct {
	TypeTag        typeapi.TypeTag
	TargetDeclared bool
	Recv           *TCVar
	Params         *Tuple
	Results        *Tuple
	Variadic       bool
}

func NewSignature(recv *TCVar, params *Tuple, results *Tuple, variadic bool) (s *Signature) {

	if params == nil {
		params = NewTuple()
	}
	if results == nil {
		results = NewTuple()
	}
	saved := enterTypeAlloc()
	_ = saved
	s = (&Signature{})
	s.TypeTag = typeapi.TagSignature
	s.Recv = recv
	s.Params = params
	s.Results = results
	s.Variadic = variadic
	leaveTypeAlloc(saved)
	return s
}

func (t *Signature) Underlying() (tv Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Signature).Underlying called on nil"))
	}
	return t.Type()
}

func (t Signature) String() (s string) {
	var sb strbuf
	_ = sb
	sb.WriteString(moxierun.Lit("func"))
	if t.Params != nil {
		writeParams(&sb, t.Params, t.Variadic)
	} else {
		sb.WriteString(moxierun.Lit("()"))
	}
	if t.Results != nil && t.Results.Len() > 0 {
		sb.WriteByte(' ')
		if t.Results.Len() == 1 && int32(len(t.Results.At(0).Name)) == 0 {
			sb.WriteString([]byte(typeString(t.Results.At(0).Typ)))
		} else {
			writeParams(&sb, t.Results, false)
		}
	}
	return string(sb.String())
}

func typeString(t Type) (s []byte) {
	if t == nil {
		return moxierun.Lit("<unresolved>")
	}
	switch t.TypeTag {
	case typeapi.TagBasic:
		return []byte(func() string {
			__moxie_recv := AsBasic(t)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case typeapi.TagArray:
		return []byte(func() string {
			__moxie_recv := AsArray(t)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case typeapi.TagSlice:
		return []byte(func() string {
			__moxie_recv := AsSlice(t)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case typeapi.TagPointer:
		return []byte(func() string {
			__moxie_recv := AsPointer(t)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case typeapi.TagMap:
		return []byte(func() string {
			__moxie_recv := AsTCMap(t)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case typeapi.TagChan:
		return []byte(func() string {
			__moxie_recv := AsTCChan(t)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case typeapi.TagStruct:
		return []byte(func() string {
			__moxie_recv := AsTCStruct(t)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case typeapi.TagTuple:
		return []byte(func() string {
			__moxie_recv := AsTuple(t)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case typeapi.TagSignature:
		return []byte(func() string {
			__moxie_recv := AsSignature(t)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case typeapi.TagInterface:
		return []byte(func() string {
			__moxie_recv := AsTCInterface(t)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case typeapi.TagParam:
		return []byte(func() string {
			__moxie_recv := AsTypeParam(t)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	case typeapi.TagNamed:
		return []byte(func() string {
			__moxie_recv := AsNamed(t)
			_ = __moxie_recv
			return __moxie_recv.String()
		}())
	}
	return moxierun.Lit("<unknown type>")
}

func TypeString(t Type) (s []byte) { return []byte(typeString(t)) }

func writeParams(sb *strbuf, t *Tuple, variadic bool) {
	sb.WriteByte('(')
	for __moxie_i, v := range t.Vars {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			sb.WriteString(moxierun.Lit(", "))
		}
		if int32(len(v.Name)) != 0 {
			sb.WriteString([]byte(v.Name))
			sb.WriteByte(' ')
		}
		if variadic && i == int32(len(t.Vars))-1 {
			if sl := AsSlice(v.Typ); sl != nil {
				sb.WriteString(moxierun.Lit("..."))
				sb.WriteString([]byte(typeString(sl.Elem)))
				continue
			}
		}
		sb.WriteString([]byte(typeString(v.Typ)))
	}
	sb.WriteByte(')')
}

type IfaceMethod struct {
	Name []byte
	Sig  *Signature
}

func NewTCIfaceMethod(name []byte, sig *Signature) (i *IfaceMethod) {
	saved := enterTypeAlloc()
	_ = saved
	i = (&IfaceMethod{})
	i.Name = []byte(name)
	i.Sig = sig
	leaveTypeAlloc(saved)
	return i
}

type TCInterface struct {
	TypeTag    typeapi.TypeTag
	XMethods   []*IfaceMethod
	Embeds     []Type
	Completed  bool
	AllMethods []*IfaceMethod
}

func NewTCInterface(methods []*IfaceMethod, embeds []Type) (t *TCInterface) {
	saved := enterTypeAlloc()
	_ = saved
	t = (&TCInterface{})
	t.TypeTag = typeapi.TagInterface
	t.XMethods = methods
	t.Embeds = embeds
	leaveTypeAlloc(saved)
	return t
}

func (t *TCInterface) NumMethods() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCInterface).NumMethods called on nil"))
	}
	return int32(len(t.AllMethods))
}

func (t *TCInterface) Method(i int32) (i2 *IfaceMethod) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCInterface).Method called on nil"))
	}
	return t.AllMethods[i]
}

func (t *TCInterface) NumExplicitMethods() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCInterface).NumExplicitMethods called on nil"))
	}
	return int32(len(t.XMethods))
}

func (t *TCInterface) ExplicitMethod(i int32) (i2 *IfaceMethod) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCInterface).ExplicitMethod called on nil"))
	}
	return t.XMethods[i]
}

func (t *TCInterface) NumEmbeddeds() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCInterface).NumEmbeddeds called on nil"))
	}
	return int32(len(t.Embeds))
}

func (t *TCInterface) EmbeddedType(i int32) (tv Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCInterface).EmbeddedType called on nil"))
	}
	return t.Embeds[i]
}

func (t *TCInterface) IsEmpty() (ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCInterface).IsEmpty called on nil"))
	}
	return int32(len(t.AllMethods)) == 0
}

func (t *TCInterface) Underlying() (tv Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCInterface).Underlying called on nil"))
	}
	return t.Type()
}

func (t TCInterface) String() (s string) {
	if t.IsEmpty() {
		return string(moxierun.Lit("__any"))
	}
	var sb strbuf
	_ = sb
	sb.WriteString(moxierun.Lit("interface{"))
	for __moxie_i, m := range t.AllMethods {
		_ = __moxie_i
		_ = m
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			sb.WriteString(moxierun.Lit("; "))
		}
		sb.WriteString([]byte(m.Name))
		sig := m.Sig
		_ = sig
		if sig.Params != nil {
			writeParams(&sb, sig.Params, sig.Variadic)
		} else {
			sb.WriteString(moxierun.Lit("()"))
		}
		if sig.Results != nil && sig.Results.Len() > 0 {
			sb.WriteByte(' ')
			if sig.Results.Len() == 1 {
				sb.WriteString([]byte(typeString(sig.Results.At(0).Typ)))
			} else {
				writeParams(&sb, sig.Results, false)
			}
		}
	}
	sb.WriteByte('}')
	return string(sb.String())
}

func (t *TCInterface) Complete() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCInterface).Complete called on nil"))
	}
	t.completeAt(0)
}

func (t *TCInterface) completeAt(depth int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCInterface).completeAt called on nil"))
	}
	if t.Completed {
		return
	}
	if depth > completeDepthMax {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("complete-cycle depth "), []byte(token.Itoa(depth)), moxierun.Lit(" xm "), []byte(token.Itoa(int32(int32(len(t.XMethods))))), moxierun.Lit(" em "), []byte(token.Itoa(int32(int32(len(t.Embeds)))))}))
		for _, em := range t.Embeds {
			_ = em
			mxutil.WriteStr(2, moxierun.Concat(moxierun.Lit(" embed "), []byte(TypeString(em))))
		}
		mxutil.WriteStr(2, moxierun.Lit("\n"))
		return
	}
	seen := mxutil.StrTab{}
	_ = seen
	t.AllMethods = moxierun.ConcatSlice(t.AllMethods, t.XMethods)
	for _, m := range t.XMethods {
		_ = m
		seen.Set([]byte(m.Name), 1)
	}
	var u Type
	_ = u
	var iface *TCInterface
	_ = iface
	for _, embed := range t.Embeds {
		_ = embed
		if embed == nil {
			continue
		}
		u = SafeUnderlying(embed)
		if u == nil {
			continue
		}
		iface = AsTCInterface(u)
		if iface != nil {
			iface.completeAt(depth + 1)
			for _, m := range iface.AllMethods {
				_ = m
				if !seen.Has([]byte(m.Name)) {
					growMethods(&t.AllMethods, m)
					seen.Set([]byte(m.Name), 1)
				}
			}
		}
	}
	t.Completed = true
}

var completeDepthMax int32 = 64

type TypeParam struct {
	TypeTag    typeapi.TypeTag
	Id         int32
	Obj        *TypeName
	Constraint Type
}

func NewTypeParam(obj *TypeName, constraint Type) (t *TypeParam) {
	saved := enterTypeAlloc()
	_ = saved
	t = (&TypeParam{})
	t.TypeTag = typeapi.TagParam
	t.Obj = obj
	t.Constraint = constraint
	leaveTypeAlloc(saved)
	return t
}

func (t *TypeParam) Underlying() (tv Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TypeParam).Underlying called on nil"))
	}
	return t.Type()
}

func (t TypeParam) String() (s string) {
	if t.Obj != nil {
		return string(t.Obj.Name)
	}
	return string(moxierun.Concat(moxierun.Lit("T"), []byte(token.Itoa(t.Id))))
}

type Named struct {
	TypeTag typeapi.TypeTag
	Obj     *TypeName
	Under   Type
	Methods []*TCFunc
	TParams []*TypeParam
	TArgs   []Type
}

func NewNamed(obj *TypeName, underlying Type) (n *Named) {
	n = (&Named{})
	n.TypeTag = typeapi.TagNamed
	n.Obj = obj
	n.Under = underlying
	if obj != nil {
		obj.Typ = n.Type()
	}
	return n
}

func NewNamedFull(obj *TypeName, under Type, methods []*TCFunc, tparams []*TypeParam, targs []Type) (n *Named) {
	n = (&Named{})
	n.TypeTag = typeapi.TagNamed
	n.Obj = obj
	n.Under = under
	n.Methods = methods
	n.TParams = tparams
	n.TArgs = targs
	return n
}

func (t *Named) NumMethods() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Named).NumMethods called on nil"))
	}
	return int32(len(t.Methods))
}

func (t *Named) Method(i int32) (tv *TCFunc) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Named).Method called on nil"))
	}
	return t.Methods[i]
}

func (t *Named) RawUnderlying() (tv Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Named).RawUnderlying called on nil"))
	}
	if t == nil {
		return nil
	}
	return t.Under
}

func (t *Named) Underlying() (tv Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Named).Underlying called on nil"))
	}
	if t == nil {
		return nil
	}
	cur := t.Type()
	_ = cur
	for depth := int32(0); depth < 20; depth++ {
		n := AsNamed(cur)
		_ = n
		if n == nil {
			return cur
		}
		if n.Under == nil || n.Under == n.Type() {
			return n.Type()
		}
		cur = n.Under
	}
	return cur
}

func (t *Named) String() (s string) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*Named).String called on nil"))
	}
	if t == nil {
		return string(moxierun.Lit("<nil Named>"))
	}
	if t.Obj != nil {
		name := []byte(t.Obj.Name)
		_ = name
		if t.Obj.Pkg != nil {
			name = moxierun.ConcatN([][]byte{[]byte(t.Obj.Pkg.Path), moxierun.Lit("."), []byte(t.Obj.Name)})
		}

		if int32(len(t.TArgs)) > 0 {
			name = moxierun.Concat([]byte(name), moxierun.Lit("["))
			for i := int32(0); i < int32(int32(len(t.TArgs))); i++ {
				if i > 0 {
					name = moxierun.Concat([]byte(name), moxierun.Lit(", "))
				}
				name = moxierun.Concat([]byte(name), []byte(typeString(t.TArgs[i])))
			}
			name = moxierun.Concat([]byte(name), moxierun.Lit("]"))
		}
		return string(name)
	}
	return string(moxierun.Lit("<unnamed>"))
}

func SafeUnderlying(t Type) (tv Type) {
	if t == nil {
		return nil
	}
	n := AsNamed(t)
	_ = n
	if n != nil {
		u := n.Underlying()
		_ = u
		if u != nil && u != n.Type() {
			return u
		}
		if n.Obj != nil && n.Obj.Pkg != nil && ImportRegistry != nil {
			var pkg *TCPackage
			_ = pkg
			if si := ImportRegistry.SlotOf([]byte(n.Obj.Pkg.Path)); si >= 0 {
				pkg = ImportRegistry.RowAt(si)
			}
			if pkg != nil && pkg.Scope != nil {
				obj := pkg.Scope.Lookup([]byte(n.Obj.Name))
				_ = obj
				if obj != nil {
					ot := ObjectType(obj)
					_ = ot
					if ot != nil && ot != n.Type() {
						return SafeUnderlying(ot)
					}
				}
			}
		}
		return n.Type()
	}
	return Underlying(t)
}

//mxtogo:generated stringer
func (v typeAllocState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v IfaceMethod) String() string {
	return string(moxierun.Render(v))
}
