package types

import (
	"moxieout/moxielang.dev/pkg/mxexact"
	"moxieout/moxierun"
	"moxieout/strconv"

	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/runtime"
)

type UniverseState struct {
	Scope         *Scope
	Typ           []*Basic
	Error         *TypeName
	Uintptr       *TypeName
	Registry      *pkgTab
	DirectImports mxutil.StrStrs
	ByName        pkgByName
	byNameSeq     int32
}

type pkgTab struct {
	idx  mxutil.StrTab
	vals []*TCPackage
	dead []uint8
	n    int32
}

func newPkgTab() (t *pkgTab) { return &pkgTab{} }

func (t *pkgTab) SlotOf(k []byte) (i int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgTab).SlotOf called on nil"))
	}
	if v, ok := t.idx.Get([]byte(k)); ok {
		return v
	}
	return -1
}

func (t *pkgTab) Get(k []byte) (v *TCPackage) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgTab).Get called on nil"))
	}
	if slot, ok := t.idx.Get([]byte(k)); ok {
		return t.vals[slot]
	}
	return nil
}

func (t *pkgTab) Set(k []byte, v *TCPackage) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgTab).Set called on nil"))
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			growTCPkgs(&t.vals, v)
			growU8s(&t.dead, 0)
		} else {
			t.vals[t.n] = v
			t.dead[t.n] = 0
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *pkgTab) Len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgTab).Len called on nil"))
	}
	return t.idx.Len()
}

func (t *pkgTab) Slots() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgTab).Slots called on nil"))
	}
	return t.idx.Slots()
}

func (t *pkgTab) KeyAt(i int32) (k []byte, ok bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgTab).KeyAt called on nil"))
	}
	return t.idx.KeyAt(i)
}

func (t *pkgTab) RowAt(i int32) (v *TCPackage) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgTab).RowAt called on nil"))
	}
	return t.vals[i]
}

func (t *pkgTab) DeadAt(i int32) (dead bool) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgTab).DeadAt called on nil"))
	}
	return t.dead[i] != 0
}

func (t *pkgTab) Rows() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgTab).Rows called on nil"))
	}
	return t.n
}

func (t *pkgTab) Del(k []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgTab).Del called on nil"))
	}
	if slot, ok := t.idx.Get([]byte(k)); ok {
		t.dead[slot] = 1
		t.idx.Del([]byte(k))
	}
}

func (t *pkgTab) Clear() {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgTab).Clear called on nil"))
	}
	t.idx.Clear()
	t.vals = nil
	t.dead = nil
	t.n = 0
}

type pkgByName struct {
	idx  mxutil.StrTab
	vals []*TCPackage
	n    int32
}

func (t *pkgByName) slotOf(k []byte) (i int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgByName).slotOf called on nil"))
	}
	if v, ok := t.idx.Get([]byte(k)); ok {
		return v
	}
	return -1
}

func (t *pkgByName) set(k []byte, v *TCPackage) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgByName).set called on nil"))
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			growTCPkgs(&t.vals, v)
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func (t *pkgByName) Len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*pkgByName).Len called on nil"))
	}
	return t.idx.Len()
}

func (u *UniverseState) LookupByName(name []byte) (pkg *TCPackage) {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*UniverseState).LookupByName called on nil"))
	}
	if u.ByName.Len() == 0 || u.byNameSeq != u.Registry.Len() {
		u.rebuildByName()
	}
	var p *TCPackage
	_ = p
	if si := u.ByName.slotOf([]byte(name)); si >= 0 {
		p = u.ByName.vals[si]
	}
	if p == nil {
		return nil
	}

	var reg *TCPackage
	_ = reg
	if si := u.Registry.SlotOf([]byte(p.Path)); si >= 0 {
		reg = u.Registry.RowAt(si)
	}
	if reg != nil && reg == p {
		return p
	}
	u.rebuildByName()
	if si := u.ByName.slotOf([]byte(name)); si >= 0 {
		return u.ByName.vals[si]
	}
	return nil
}

func (u *UniverseState) rebuildByName() {
	if u == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*UniverseState).rebuildByName called on nil"))
	}

	saved := runtime.CurrentArena()
	_ = saved
	runtime.SetCurrentArena(runtime.RootArena())
	u.ByName = pkgByName{}

	var cur *TCPackage
	_ = cur
	for rsi := int32(0); rsi < u.Registry.Len(); rsi++ {
		p := u.Registry.RowAt(rsi)
		_ = p
		if p == nil {
			continue
		}
		cur = nil
		if si := u.ByName.slotOf([]byte(p.Name)); si >= 0 {
			cur = u.ByName.vals[si]
		}
		if cur == nil || betterPkgName(p, cur) {
			u.ByName.set([]byte(p.Name), p)
		}
	}
	u.byNameSeq = u.Registry.Len()
	runtime.SetCurrentArena(saved)
}

func betterPkgName(a *TCPackage, b *TCPackage) (ok bool) {
	if int32(len(a.Path)) != int32(len(b.Path)) {
		return int32(len(a.Path)) < int32(len(b.Path))
	}
	return moxierun.BytesLess([]byte(a.Path), []byte(b.Path))
}

var Universe *Scope

var Typ []*Basic

var universeError *TypeName

func InitUniverse() (u *UniverseState) {
	if Universe != nil {
		return &UniverseState{Scope: Universe, Typ: Typ, Error: universeError, Registry: ImportRegistry, DirectImports: PkgDirectImports}
	}

	u = buildUniverse()
	return u
}

func SetUniverseGlobals(u *UniverseState) {
	initUniverseGlobals(u)

	if u != nil && u.Scope != nil && u.Scope.Lookup(moxierun.Lit("Edge")) == nil && u.Uintptr != nil {
		installChannelOwnershipTypes(u.Scope, u.Uintptr.Typ)
	}
}

func initUniverseGlobals(u *UniverseState) {
	Universe = u.Scope
	Typ = u.Typ
	universeError = u.Error
	ImportRegistry = u.Registry
	PkgDirectImports = u.DirectImports
}

func buildUniverse() (u *UniverseState) {
	u = &UniverseState{}

	u.Typ = make([]*Basic, UntypedNil+1)
	u.Registry = newPkgTab()
	u.DirectImports = mxutil.StrStrs{}
	u.Scope = NewScope(nil)

	infos := []struct {
		kind BasicKind
		info BasicInfo
		name []byte
	}{{Invalid, 0, moxierun.Lit("invalid type")}, {Bool, IsBoolean, moxierun.Lit("bool")}, {Int8, IsInteger | IsOrdered | IsNumeric, moxierun.Lit("int8")}, {Int16, IsInteger | IsOrdered | IsNumeric, moxierun.Lit("int16")}, {Int32, IsInteger | IsOrdered | IsNumeric, moxierun.Lit("int32")}, {Int64, IsInteger | IsOrdered | IsNumeric, moxierun.Lit("int64")}, {Uint8, IsInteger | IsUnsigned | IsOrdered | IsNumeric, moxierun.Lit("uint8")}, {Uint16, IsInteger | IsUnsigned | IsOrdered | IsNumeric, moxierun.Lit("uint16")}, {Uint32, IsInteger | IsUnsigned | IsOrdered | IsNumeric, moxierun.Lit("uint32")}, {Uint64, IsInteger | IsUnsigned | IsOrdered | IsNumeric, moxierun.Lit("uint64")}, {Uintptr, IsInteger | IsUnsigned | IsOrdered, moxierun.Lit("uintptr")}, {Float32, IsFloat | IsOrdered | IsNumeric, moxierun.Lit("float32")}, {Float64, IsFloat | IsOrdered | IsNumeric, moxierun.Lit("float64")}, {TCString, IsString | IsOrdered, moxierun.Lit("string")}, {UnsafePointer, 0, moxierun.Lit("Pointer")}, {UntypedBool, IsBoolean | IsUntyped, moxierun.Lit("untyped bool")}, {UntypedInt, IsInteger | IsNumeric | IsUntyped, moxierun.Lit("untyped int32")}, {UntypedRune, IsInteger | IsNumeric | IsUntyped, moxierun.Lit("untyped rune")}, {UntypedFloat, IsFloat | IsNumeric | IsUntyped, moxierun.Lit("untyped float")}, {UntypedString, IsString | IsUntyped, moxierun.Lit("untyped string")}, {UntypedNil, IsUntyped, moxierun.Lit("untyped nil")}}
	_ = infos

	for __moxie_i, info := range infos {
		_ = __moxie_i
		_ = info
		var i int32 = int32(__moxie_i)
		_ = i
		u.Typ[i] = NewBasic(info.kind, info.info, []byte(info.name))
	}
	s := u.Scope
	_ = s
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("bool"), u.Typ[Bool].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("int8"), u.Typ[Int8].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("int16"), u.Typ[Int16].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("int32"), u.Typ[Int32].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("int64"), u.Typ[Int64].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("uint8"), u.Typ[Uint8].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("uint16"), u.Typ[Uint16].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("uint32"), u.Typ[Uint32].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("uint64"), u.Typ[Uint64].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("float32"), u.Typ[Float32].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("float64"), u.Typ[Float64].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("string"), u.Typ[TCString].Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	for _, b := range []*Basic{u.Typ[Bool], u.Typ[Int8], u.Typ[Int16], u.Typ[Int32], u.Typ[Int64], u.Typ[Uint8], u.Typ[Uint16], u.Typ[Uint32], u.Typ[Uint64], u.Typ[Float32], u.Typ[Float64], u.Typ[TCString]} {
		_ = b
		addBasicStringMethod(b, u.Typ[TCString])
	}

	byteType := NewNamed(NewTypeName(nil, moxierun.Lit("byte"), nil), u.Typ[Uint8].Type())
	_ = byteType
	s.Insert(byteType.Obj.Object())
	byteType.Obj.Typ = byteType.Type()
	addStringMethod(byteType, u.Typ[TCString])
	runeType := NewNamed(NewTypeName(nil, moxierun.Lit("rune"), nil), u.Typ[Int32].Type())
	_ = runeType
	s.Insert(runeType.Obj.Object())
	runeType.Obj.Typ = runeType.Type()
	addStringMethod(runeType, u.Typ[TCString])
	uintptrUnderlying := u.Typ[Uint64]
	_ = uintptrUnderlying
	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
		uintptrUnderlying = u.Typ[Uint32]
	}
	uintptrType := NewNamed(NewTypeName(nil, moxierun.Lit("uintptr"), nil), uintptrUnderlying.Type())
	_ = uintptrType
	s.Insert(uintptrType.Obj.Object())
	uintptrType.Obj.Typ = uintptrType.Type()
	u.Uintptr = uintptrType.Obj
	addStringMethod(uintptrType, u.Typ[TCString])
	errSig := NewSignature(nil, nil, NewTuple(NewTCVar(nil, moxierun.Lit(""), u.Typ[TCString].Type())), false)
	_ = errSig
	strMeth := &IfaceMethod{Name: moxierun.Lit("String"), Sig: errSig}
	_ = strMeth
	errMeth := &IfaceMethod{Name: moxierun.Lit("Error"), Sig: errSig}
	_ = errMeth
	errIface := NewTCInterface([]*IfaceMethod{errMeth, strMeth}, nil)
	_ = errIface
	errIface.Complete()
	u.Error = NewTypeName(nil, moxierun.Lit("error"), errIface.Type())
	s.Insert(u.Error.Object())
	comparableIface := NewTCInterface(nil, nil)
	_ = comparableIface
	comparableIface.Complete()
	s.Insert(func() Object {
		__moxie_recv := NewTypeName(nil, moxierun.Lit("comparable"), comparableIface.Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTCConst(nil, moxierun.Lit("true"), u.Typ[UntypedBool].Type(), untypedBool(true))
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTCConst(nil, moxierun.Lit("false"), u.Typ[UntypedBool].Type(), untypedBool(false))
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTCConst(nil, moxierun.Lit("iota"), u.Typ[UntypedInt].Type(), untypedInt(0))
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := NewTCConst(nil, moxierun.Lit("nil"), u.Typ[UntypedNil].Type(), untypedNil())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	builtinNames := [][]byte{0: moxierun.Lit("cap"), BuiltinClear: moxierun.Lit("clear"), BuiltinClose: moxierun.Lit("close"), BuiltinComplex: moxierun.Lit("complex"), BuiltinCopy: moxierun.Lit("copy"), BuiltinDelete: moxierun.Lit("delete"), BuiltinImag: moxierun.Lit("imag"), BuiltinLen: moxierun.Lit("len"), BuiltinMake: moxierun.Lit("__slicealloc"), BuiltinNew: moxierun.Lit("__ptralloc"), BuiltinPanic: moxierun.Lit("panic"), BuiltinPrint: moxierun.Lit("print"), BuiltinPrintln: moxierun.Lit("println"), BuiltinReal: moxierun.Lit("real"), BuiltinRecover: moxierun.Lit("recover"), BuiltinSpawn: moxierun.Lit("spawn")}
	_ = builtinNames
	for __moxie_i, name := range builtinNames {
		_ = __moxie_i
		_ = name
		var id int32 = int32(__moxie_i)
		_ = id

		if BuiltinID(id) == BuiltinComplex || BuiltinID(id) == BuiltinReal || BuiltinID(id) == BuiltinImag {
			continue
		}
		s.Insert(func() Object {
			__moxie_recv := newBuiltin([]byte(name), BuiltinID(id))
			_ = __moxie_recv
			return __moxie_recv.Object()
		}())
	}
	s.Insert(func() Object {
		__moxie_recv := newBuiltin(moxierun.Lit("min"), BuiltinMin)
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := newBuiltin(moxierun.Lit("max"), BuiltinMax)
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := newBuiltin(moxierun.Lit("put"), BuiltinPut)
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := newBuiltin(moxierun.Lit("push"), BuiltinPush)
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := newBuiltin(moxierun.Lit("pop"), BuiltinPop)
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := newBuiltin(moxierun.Lit("resize"), BuiltinResize)
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := newBuiltin(moxierun.Lit("__shutdown"), BuiltinShutdown)
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	s.Insert(func() Object {
		__moxie_recv := newBuiltin(moxierun.Lit("__edgealloc"), BuiltinEdgeAlloc)
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
	return u
}

func newOwnershipEnd(s *Scope, name []byte, dir TCChanDir) (n *Named) {
	tp := NewTypeParam(NewTypeName(nil, moxierun.Lit("T"), nil), nil)
	_ = tp
	tn := NewTypeName(nil, []byte(name), nil)
	_ = tn
	n = NewNamed(tn, nil)
	n.TParams = []*TypeParam{tp}
	n.Under = func() Type {
		__moxie_recv := NewTCChan(dir, tp.Type())
		_ = __moxie_recv
		return __moxie_recv.Type()
	}()
	s.Insert(tn.Object())
	return
}

func installChannelOwnershipTypes(s *Scope, pairWord Type) {
	sender := newOwnershipEnd(s, moxierun.Lit("Sender"), TCSendOnly)
	_ = sender
	receiver := newOwnershipEnd(s, moxierun.Lit("Receiver"), TCRecvOnly)
	_ = receiver
	in := NewTypeParam(NewTypeName(nil, moxierun.Lit("In"), nil), nil)
	_ = in
	out := NewTypeParam(NewTypeName(nil, moxierun.Lit("Out"), nil), nil)
	_ = out
	edgeName := NewTypeName(nil, moxierun.Lit("Edge"), nil)
	_ = edgeName
	edge := NewNamed(edgeName, nil)
	_ = edge
	edge.TParams = []*TypeParam{in, out}

	recvIn := NewNamed(receiver.Obj, receiver.Under)
	_ = recvIn
	recvIn.TParams = receiver.TParams
	recvIn.TArgs = []Type{in.Type()}
	sendOut := NewNamed(sender.Obj, sender.Under)
	_ = sendOut
	sendOut.TParams = sender.TParams
	sendOut.TArgs = []Type{out.Type()}

	edge.Under = func() Type {
		__moxie_recv := NewTCStruct([]*TCVar{NewTCField(nil, moxierun.Lit("Recv"), recvIn.Type(), false), NewTCField(nil, moxierun.Lit("Send"), sendOut.Type(), false), NewTCField(nil, moxierun.Lit("pair"), pairWord, false)}, [][]byte{moxierun.Lit(""), moxierun.Lit(""), moxierun.Lit("")})
		_ = __moxie_recv
		return __moxie_recv.Type()
	}()
	s.Insert(edgeName.Object())
}

func addStringMethod(named *Named, strType *Basic) {
	stringSig := NewSignature(NewTCVar(nil, moxierun.Lit(""), named.Type()), nil, NewTuple(NewTCVar(nil, moxierun.Lit(""), strType.Type())), false)
	_ = stringSig
	stringFn := NewTCFunc(nil, moxierun.Lit("String"), stringSig.Type())
	_ = stringFn
	if named.Methods == nil {
		named.Methods = make([]*TCFunc, 0, 1)
	}
	named.AddMethod(stringFn)
}

func addBasicStringMethod(b *Basic, strType *Basic) {
	stringSig := NewSignature(NewTCVar(nil, moxierun.Lit(""), b.Type()), nil, NewTuple(NewTCVar(nil, moxierun.Lit(""), strType.Type())), false)
	_ = stringSig
	stringFn := NewTCFunc(nil, moxierun.Lit("String"), stringSig.Type())
	_ = stringFn
	if b.Methods == nil {
		b.Methods = make([]*TCFunc, 0, 1)
	}
	b.AddMethod(stringFn)
}

type ConstBool struct {
	Kind ConstKind
	V    bool
}

type ConstInt struct {
	Kind     ConstKind
	V        int64
	Unsigned bool
	Exact    *mxexact.Int
}

type ConstFloat struct {
	Kind  ConstKind
	V     float64
	Lit   []byte
	Exact *mxexact.Rat
}

type ConstStr struct {
	Kind ConstKind
	S    []byte
}

type ConstNil struct {
	Kind ConstKind
}

func untypedBool(v bool) (c ConstVal) {
	return func() ConstVal {
		__moxie_recv := (&ConstBool{Kind: ConstBoolKind, V: v})
		_ = __moxie_recv
		return __moxie_recv.Const()
	}()
}

func untypedInt(v int64) (c ConstVal) {
	return func() ConstVal {
		__moxie_recv := (&ConstInt{Kind: ConstIntKind, V: v})
		_ = __moxie_recv
		return __moxie_recv.Const()
	}()
}

func untypedNil() (c ConstVal) {
	return func() ConstVal {
		__moxie_recv := (&ConstNil{Kind: ConstNilKind})
		_ = __moxie_recv
		return __moxie_recv.Const()
	}()
}

func (c ConstBool) String() (s string) {
	if c.V {
		return string(moxierun.Lit("true"))
	}
	return string(moxierun.Lit("false"))
}

func (c ConstInt) String() (s string) {

	if c.Exact != nil {
		return string(c.Exact.String())
	}

	if c.Unsigned && c.V < 0 {
		return string(uint64Str(uint64(c.V)))
	}
	return string(int64Str(c.V))
}

func uint64Str(u uint64) (s []byte) {
	if u == 0 {
		return moxierun.Lit("0")
	}
	buf := make([]byte, 0, 20)
	_ = buf
	for u > 0 {
		growU8s(&buf, byte('0'+u%10))
		u /= 10
	}
	for i, j := int32(0), int32(int32(len(buf))-1); i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return []byte(buf)
}

func int64Str(n int64) (s []byte) {
	if n == 0 {
		return moxierun.Lit("0")
	}
	neg := n < 0
	_ = neg
	if neg {
		n = -n
		if n < 0 {
			return moxierun.Lit("-9223372036854775808")
		}
	}
	buf := make([]byte, 0, 20)
	_ = buf
	for n > 0 {
		growU8s(&buf, byte('0'+n%10))
		n /= 10
	}
	if neg {
		growU8s(&buf, '-')
	}
	for i, j := int32(0), int32(int32(len(buf))-1); i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return []byte(buf)
}

func (c *ConstFloat) MxhText() (s []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*ConstFloat).MxhText called on nil"))
	}
	if c.Exact != nil {
		return []byte(c.Exact.RatString())
	}
	if int32(len(c.Lit)) != 0 {
		return []byte(c.Lit)
	}
	if c.V == 0.0 {
		return moxierun.Lit("0.0")
	}
	return []byte(strconv.FormatFloat(c.V, 'g', -1, 64))
}

func (c ConstFloat) String() (s string) {

	if int32(len(c.Lit)) != 0 {
		return string(c.Lit)
	}
	if c.V == 0.0 {
		return string(moxierun.Lit("0.0"))
	}
	return string(strconv.FormatFloat(c.V, 'g', -1, 64))
}

func (c ConstStr) String() (s string) { return string(c.S) }

func (c ConstNil) String() (s string) { return string(moxierun.Lit("nil")) }

func llvmFloatBits(f float64) (sv []byte) {
	digits := moxierun.Lit("0123456789abcdef")
	_ = digits
	bits := mxutil.Float64bits(f)
	_ = bits
	buf := make([]byte, 16)
	_ = buf
	for i := int32(15); i >= 0; i-- {
		buf[i] = digits[bits&0xF]
		bits >>= 4
	}
	return []byte(moxierun.Concat(moxierun.Lit("0x"), []byte(buf)))
}

func llvmSpecialFloat(neg bool) (sv []byte) {
	if neg {
		return []byte(llvmFloatBits(mxutil.Inf(-1)))
	}
	return []byte(llvmFloatBits(mxutil.Inf(1)))
}

func isSpecialFloatText(s []byte) (neg bool, ok bool) {
	var i int32 = 0
	_ = i
	neg = false
	if int32(len(s)) > 0 && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		i = 1
	}
	rest := []byte(s[i:])
	_ = rest
	if int32(len(rest)) == 0 {
		return false, false
	}
	if rest[0] == 'I' || rest[0] == 'i' {

		return neg, true
	}
	if rest[0] == 'N' || rest[0] == 'n' {

		return false, true
	}
	return false, false
}

func NormalizeLLVMFloat(s []byte) (sv []byte) {
	if int32(len(s)) == 0 {
		return moxierun.Lit("0.0")
	}
	if neg, special := isSpecialFloatText([]byte(s)); special {
		return []byte(llvmSpecialFloat(neg))
	}
	var hexStart int32 = 0
	_ = hexStart
	if s[0] == '-' || s[0] == '+' {
		hexStart = 1
	}
	if hexStart+1 < int32(len(s)) && s[hexStart] == '0' && (s[hexStart+1] == 'x' || s[hexStart+1] == 'X') {
		f, err := strconv.ParseFloat([]byte(s), 64)
		_ = f
		_ = err
		if err != nil {
			return moxierun.Lit("0.0")
		}
		return []byte(llvmFloatBits(f))
	}
	var start int32 = 0
	_ = start
	if s[0] == '-' || s[0] == '+' {
		start = 1
	}
	hasDot := false
	_ = hasDot
	var ePos int32 = -1
	_ = ePos
	for i := int32(start); i < int32(len(s)); i++ {
		if s[i] == '.' {
			hasDot = true
		}
		if s[i] == 'e' || s[i] == 'E' {
			ePos = i
			break
		}
	}
	if !hasDot {
		if ePos >= 0 {
			return []byte(moxierun.ConcatN([][]byte{[]byte(s[:ePos]), moxierun.Lit(".0"), []byte(s[ePos:])}))
		}
		return []byte(moxierun.Concat([]byte(s), moxierun.Lit(".0")))
	}
	var dotIdx int32 = -1
	_ = dotIdx
	for i := int32(start); i < int32(len(s)); i++ {
		if s[i] == '.' {
			dotIdx = i
			break
		}
	}
	if dotIdx == start {
		s = moxierun.ConcatN([][]byte{[]byte(s[:start]), moxierun.Lit("0"), []byte(s[start:])})
		dotIdx++
	}
	var afterDot int32 = dotIdx + 1
	_ = afterDot
	if afterDot >= int32(len(s)) || s[afterDot] == 'e' || s[afterDot] == 'E' {
		s = moxierun.ConcatN([][]byte{[]byte(s[:afterDot]), moxierun.Lit("0"), []byte(s[afterDot:])})
	}
	return []byte(s)
}

func Predeclared(name []byte) (o Object) { return Universe.Lookup([]byte(name)) }

//mxtogo:generated stringer
func (v UniverseState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v pkgTab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v pkgByName) String() string {
	return string(moxierun.Render(v))
}
