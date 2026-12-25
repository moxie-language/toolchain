package main

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"unsafe"
)

func (e *irEmitter) emitMakeInterface(m *SSAMakeInterface) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitMakeInterface called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(m))))
	_ = reg
	val := []byte(e.operand(m.X))
	_ = val
	valType := []byte(e.llvmType((m.X).SSAType()))
	_ = valType
	ity := []byte(e.ifaceType())
	_ = ity
	if m.IType != nil {
		e.keepIfaceImpls(m.IType)
	}
	if moxierun.BytesEqual([]byte(valType), moxierun.Lit("void")) {
		ipt := []byte(e.intptrType())
		_ = ipt
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = insertvalue "))
		e.w([]byte(ity))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" zeroinitializer, "), []byte(ipt), moxierun.Lit(" 0, 0\n")}))
		return
	}
	if (*SSAAlloc)(asSSAAlloc(m.X)) == nil {
		if (*SSAIndexAddr)(asSSAIndexAddr(m.X)) == nil {
			if at, ok := e.allocTypes.get(m.X); ok && !moxierun.BytesEqual([]byte(at), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(at), moxierun.Lit("void")) {
				valType = []byte(at)
			}
		}
	}
	if moxierun.BytesEqual([]byte(valType), []byte(ity)) {
		tp := []byte(e.nextReg2(moxierun.Lit("mi")))
		_ = tp
		e.w(moxierun.Lit("  "))
		e.w([]byte(tp))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(ity))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", 0\n"))
		dp := []byte(e.nextReg2(moxierun.Lit("mi")))
		_ = dp
		e.w(moxierun.Lit("  "))
		e.w([]byte(dp))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(ity))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", 1\n"))
		t1a := []byte(e.nextReg2(moxierun.Lit("mi")))
		_ = t1a
		ipt := []byte(e.intptrType())
		_ = ipt
		e.w(moxierun.Lit("  "))
		e.w([]byte(t1a))
		e.w(moxierun.Lit(" = insertvalue "))
		e.w([]byte(ity))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" undef, "), []byte(ipt), moxierun.Lit(" ")}))
		e.w([]byte(tp))
		e.w(moxierun.Lit(", 0\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = insertvalue "))
		e.w([]byte(ity))
		e.w(moxierun.Lit(" "))
		e.w([]byte(t1a))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(dp))
		e.w(moxierun.Lit(", 1\n"))
		return
	}
	var valPtr []byte
	_ = valPtr
	if moxierun.BytesEqual([]byte(valType), moxierun.Lit("ptr")) {
		valPtr = []byte(val)
	} else if e.ifaceInlineSize((m.X).SSAType()) > 0 {

		valPtr = []byte(e.emitIfacePack([]byte(valType), []byte(val), moxierun.Lit("mi")))
	} else {
		ipt := []byte(e.intptrType())
		_ = ipt
		sz := []byte(e.nextReg2(moxierun.Lit("ha")))
		_ = sz
		e.w(moxierun.Lit("  "))
		e.w([]byte(sz))
		e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
		e.w([]byte(valType))
		e.w(moxierun.Lit(", ptr null, i32 1) to "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit("\n"))
		valPtr = []byte(e.nextReg2(moxierun.Lit("mi")))
		e.w(moxierun.Lit("  "))
		e.w([]byte(valPtr))
		e.w(moxierun.Lit(" = call ptr @runtime.alloc("))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(sz))
		e.w(moxierun.Lit(", ptr null, ptr null, ptr null)\n"))
		e.w(moxierun.Lit("  store "))
		e.w([]byte(valType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(valPtr))
		e.w(moxierun.Lit("\n"))
		e.declareRuntime(moxierun.Lit("runtime.alloc"), moxierun.Lit("ptr"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, ptr")))
	}
	typeid := []byte(e.typeIDHash((m.X).SSAType()))
	_ = typeid
	t1 := []byte(e.nextReg2(moxierun.Lit("mi")))
	_ = t1
	e.w(moxierun.Lit("  "))
	e.w([]byte(t1))
	e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = insertvalue "), []byte(e.ifaceType()), moxierun.Lit(" undef, "), []byte(e.intptrType()), moxierun.Lit(" ")}))
	e.w([]byte(typeid))
	e.w(moxierun.Lit(", 0\n"))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = insertvalue "), []byte(e.ifaceType()), moxierun.Lit(" ")}))
	e.w([]byte(t1))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(valPtr))
	e.w(moxierun.Lit(", 1\n"))
}

func (e *irEmitter) ifaceInlineWidth(lt []byte) (bits int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).ifaceInlineWidth called on nil"))
	}
	if moxierun.BytesEqual([]byte(lt), moxierun.Lit("float")) {
		return 32
	}
	if moxierun.BytesEqual([]byte(lt), moxierun.Lit("double")) {
		return 64
	}
	ib := e.intBits([]byte(lt))
	_ = ib
	return ib
}

func (e *irEmitter) emitInlineToPtr(lt []byte, val []byte, prefix []byte) (reg []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitInlineToPtr called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	reg = []byte(e.nextReg2([]byte(prefix)))
	if moxierun.BytesEqual([]byte(lt), moxierun.Lit("float")) && e.intBits([]byte(ipt)) >= 32 {
		ib := []byte(e.nextReg2([]byte(prefix)))
		_ = ib
		e.w(moxierun.Lit("  "))
		e.w([]byte(ib))
		e.w(moxierun.Lit(" = bitcast float "))
		e.w([]byte(val))
		e.w(moxierun.Lit(" to i32\n"))
		ext := []byte(ib)
		_ = ext
		if e.intBits([]byte(ipt)) > 32 {
			ext = []byte(e.nextReg2([]byte(prefix)))
			e.w(moxierun.Lit("  "))
			e.w([]byte(ext))
			e.w(moxierun.Lit(" = zext i32 "))
			e.w([]byte(ib))
			e.w(moxierun.Lit(" to "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit("\n"))
		}
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = inttoptr "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(ext))
		e.w(moxierun.Lit(" to ptr\n"))
		return []byte(reg)
	}
	if moxierun.BytesEqual([]byte(lt), moxierun.Lit("double")) && e.intBits([]byte(ipt)) >= 64 {
		ib := []byte(e.nextReg2([]byte(prefix)))
		_ = ib
		e.w(moxierun.Lit("  "))
		e.w([]byte(ib))
		e.w(moxierun.Lit(" = bitcast double "))
		e.w([]byte(val))
		e.w(moxierun.Lit(" to "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = inttoptr "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(ib))
		e.w(moxierun.Lit(" to ptr\n"))
		return []byte(reg)
	}
	if e.intBits([]byte(lt)) == e.intBits([]byte(ipt)) {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = inttoptr "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(" to ptr\n"))
		return []byte(reg)
	}
	extw := []byte(e.nextReg2([]byte(prefix)))
	_ = extw
	e.w(moxierun.Lit("  "))
	e.w([]byte(extw))
	e.w(moxierun.Lit(" = zext "))
	e.w([]byte(lt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(val))
	e.w(moxierun.Lit(" to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = inttoptr "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(extw))
	e.w(moxierun.Lit(" to ptr\n"))
	return []byte(reg)
}

func (e *irEmitter) emitInlineFromPtr(lt []byte, valPtr []byte, prefix []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitInlineFromPtr called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	iv := []byte(e.nextReg2([]byte(prefix)))
	_ = iv
	e.w(moxierun.Lit("  "))
	e.w([]byte(iv))
	e.w(moxierun.Lit(" = ptrtoint ptr "))
	e.w([]byte(valPtr))
	e.w(moxierun.Lit(" to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	if moxierun.BytesEqual([]byte(lt), moxierun.Lit("float")) && e.intBits([]byte(ipt)) >= 32 {
		t32 := []byte(iv)
		_ = t32
		if e.intBits([]byte(ipt)) > 32 {
			t32 = []byte(e.nextReg2([]byte(prefix)))
			e.w(moxierun.Lit("  "))
			e.w([]byte(t32))
			e.w(moxierun.Lit(" = trunc "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(iv))
			e.w(moxierun.Lit(" to i32\n"))
		}
		s = []byte(e.nextReg2([]byte(prefix)))
		e.w(moxierun.Lit("  "))
		e.w([]byte(s))
		e.w(moxierun.Lit(" = bitcast i32 "))
		e.w([]byte(t32))
		e.w(moxierun.Lit(" to float\n"))
		return []byte(s)
	}
	if moxierun.BytesEqual([]byte(lt), moxierun.Lit("double")) && e.intBits([]byte(ipt)) >= 64 {
		s = []byte(e.nextReg2([]byte(prefix)))
		e.w(moxierun.Lit("  "))
		e.w([]byte(s))
		e.w(moxierun.Lit(" = bitcast "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(iv))
		e.w(moxierun.Lit(" to double\n"))
		return []byte(s)
	}
	if e.intBits([]byte(lt)) == e.intBits([]byte(ipt)) {
		return []byte(iv)
	}
	s = []byte(e.nextReg2([]byte(prefix)))
	e.w(moxierun.Lit("  "))
	e.w([]byte(s))
	e.w(moxierun.Lit(" = trunc "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(iv))
	e.w(moxierun.Lit(" to "))
	e.w([]byte(lt))
	e.w(moxierun.Lit("\n"))
	return []byte(s)
}

func (e *irEmitter) ifaceInlineSize(t types.Type) (sz int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).ifaceInlineSize called on nil"))
	}
	if t == nil {
		return 0
	}
	if types.AsPointer(types.SafeUnderlying(t)) != nil {
		return 0
	}
	if types.AsTCInterface(types.SafeUnderlying(t)) != nil {
		return 0
	}
	sz = typeDescSize(t)
	if sz <= 0 || sz > descPtrSize() {
		return 0
	}
	return sz
}

func (e *irEmitter) ifaceInlineScalar(lt []byte) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).ifaceInlineScalar called on nil"))
	}
	return moxierun.BytesEqual([]byte(lt), moxierun.Lit("float")) || moxierun.BytesEqual([]byte(lt), moxierun.Lit("double")) || e.intBits([]byte(lt)) > 0
}

func (e *irEmitter) emitIfacePack(lt []byte, val []byte, prefix []byte) (reg []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitIfacePack called on nil"))
	}
	if e.ifaceInlineScalar([]byte(lt)) {
		return []byte(e.emitInlineToPtr([]byte(lt), []byte(val), []byte(prefix)))
	}
	raw := []byte(e.nextReg2([]byte(prefix)))
	_ = raw
	e.w(moxierun.Lit("  "))
	e.w([]byte(raw))
	e.w(moxierun.Lit(" = alloca ptr\n"))
	e.w(moxierun.Lit("  store ptr zeroinitializer, ptr "))
	e.w([]byte(raw))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(lt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(val))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(raw))
	e.w(moxierun.Lit("\n"))
	reg = []byte(e.nextReg2([]byte(prefix)))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = load ptr, ptr "))
	e.w([]byte(raw))
	e.w(moxierun.Lit("\n"))
	return []byte(reg)
}

func (e *irEmitter) emitIfaceUnpack(lt []byte, valPtr []byte, prefix []byte) (val []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitIfaceUnpack called on nil"))
	}
	if e.ifaceInlineScalar([]byte(lt)) {
		return []byte(e.emitInlineFromPtr([]byte(lt), []byte(valPtr), []byte(prefix)))
	}
	raw := []byte(e.nextReg2([]byte(prefix)))
	_ = raw
	e.w(moxierun.Lit("  "))
	e.w([]byte(raw))
	e.w(moxierun.Lit(" = alloca ptr\n"))
	e.w(moxierun.Lit("  store ptr "))
	e.w([]byte(valPtr))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(raw))
	e.w(moxierun.Lit("\n"))
	val = []byte(e.nextReg2([]byte(prefix)))
	e.w(moxierun.Lit("  "))
	e.w([]byte(val))
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(lt))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(raw))
	e.w(moxierun.Lit("\n"))
	return []byte(val)
}

func (e *irEmitter) materializeIfaceValue(t types.Type, valPtr []byte) (reg []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).materializeIfaceValue called on nil"))
	}
	if t == nil {
		return []byte(valPtr)
	}
	if e.ifaceInlineSize(t) <= 0 {
		return []byte(valPtr)
	}
	lt := []byte(e.llvmType(t))
	_ = lt
	v := []byte(e.emitIfaceUnpack([]byte(lt), []byte(valPtr), moxierun.Lit("ifv")))
	_ = v
	reg = []byte(e.nextReg2(moxierun.Lit("ifa")))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(lt))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(lt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(v))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(reg))
	e.w(moxierun.Lit("\n"))
	return []byte(reg)
}

func (e *irEmitter) typeIDHash(t types.Type) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).typeIDHash called on nil"))
	}
	if t == nil {
		return []byte(moxierun.Concat([]byte(e.intptrType()), moxierun.Lit(" 0")))
	}
	tail := []byte(e.typeDescName(t))
	_ = tail
	if types.AsTCInterface(t) == nil {
		e.collectTypeDesc(t)
	}
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("ptrtoint (ptr "), []byte(irQuoteName(moxierun.Concat(moxierun.Lit("reflect/types.type:"), []byte(tail)))), moxierun.Lit(" to "), []byte(e.intptrType()), moxierun.Lit(")")}))
}

func (e *irEmitter) typeIDHashI64(t types.Type) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).typeIDHashI64 called on nil"))
	}
	return []byte(e.typeIDHash(t))
}

func builtinStringerTypes() (ts []types.Type) {
	ts = typeList{types.Typ[types.Bool].Type(),
		types.Typ[types.Int8].Type(), types.Typ[types.Int16].Type(), types.Typ[types.Int32].Type(), types.Typ[types.Int64].Type(),
		types.Typ[types.Uint8].Type(), types.Typ[types.Uint16].Type(), types.Typ[types.Uint32].Type(), types.Typ[types.Uint64].Type(),
		types.Typ[types.Float32].Type(), types.Typ[types.Float64].Type(),
		types.Typ[types.TCString].Type(),
	}
	if types.Universe == nil {
		return ts
	}

	for _, n := range [][]byte{moxierun.Lit("byte"), moxierun.Lit("rune"), moxierun.Lit("uintptr")} {
		_ = n
		obj := types.Universe.Lookup([]byte(n))
		_ = obj
		if obj == nil {
			continue
		}
		tn := types.AsTypeName(obj)
		_ = tn
		ok := tn != nil
		_ = ok
		if !ok || tn.Typ == nil {
			continue
		}
		growTypes(&ts, tn.Typ)
	}
	return ts
}

func builtinAliasName(name []byte) (s []byte) {
	switch {
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("byte")):
		return moxierun.Lit("uint8")
	case moxierun.BytesEqual([]byte(name), moxierun.Lit("rune")):
		return moxierun.Lit("int32")
	}
	return []byte(name)
}

func builtinStringSig(t types.Type) (s *types.Signature) {
	if tt := types.AsBasic(t); tt != nil {
		for i := int32(0); i < tt.NumMethods(); i++ {
			if m := tt.Method(i); moxierun.BytesEqual([]byte(m.Name), moxierun.Lit("String")) {
				return m.Signature()
			}
		}
	}
	if tt := types.AsNamed(t); tt != nil {
		for i := int32(0); i < tt.NumMethods(); i++ {
			if m := tt.Method(i); moxierun.BytesEqual([]byte(m.Name), moxierun.Lit("String")) {
				return m.Signature()
			}
		}
	}
	return nil
}

func normalizePkgPath(pkgPath []byte) (s []byte) {

	prefix := moxierun.Lit("moxielang.dev/")
	_ = prefix
	if mxutil.HasPrefix([]byte(pkgPath), prefix) {
		return []byte(pkgPath[int32(len(prefix)):])
	}
	return []byte(pkgPath)
}

func (e *irEmitter) reflectTypeName(t types.Type) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).reflectTypeName called on nil"))
	}
	return []byte(moxierun.Concat(moxierun.Lit("reflect/types.type:"), []byte(e.typeDescName(t))))
}

func (e *irEmitter) keepIfaceImpls(ifaceType types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).keepIfaceImpls called on nil"))
	}
	it := types.AsTCInterface(types.SafeUnderlying(ifaceType))
	_ = it
	ok := it != nil
	_ = ok
	if !ok || it.IsEmpty() || it.NumMethods() == 0 {
		return
	}

	growTypes(&e.pendKeepIface, durableForMember(ifaceType))
}

func (e *irEmitter) emitKeepIfaceUsed() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitKeepIfaceUsed called on nil"))
	}
	if int32(len(e.keepIfaceTypes)) == 0 {
		return
	}
	seenIf := mxutil.StrTab{}
	_ = seenIf
	var sigs []*types.Signature
	_ = sigs
	var syms strlist
	_ = syms
	seenSym := mxutil.StrTab{}
	_ = seenSym
	for _, ift := range e.keepIfaceTypes {
		_ = ift
		it := types.AsTCInterface(types.SafeUnderlying(ift))
		_ = it
		ok := it != nil
		_ = ok
		if !ok || it.IsEmpty() || it.NumMethods() == 0 {
			continue
		}
		key := []byte(e.typeDescName(ift))
		_ = key
		if seenIf.Has([]byte(key)) {
			continue
		}
		seenIf.Set([]byte(key), 1)
		for mi := int32(0); mi < it.NumMethods(); mi++ {
			im := it.Method(mi)
			_ = im
			if im == nil || im.Sig == nil {
				continue
			}
			growSignatures(&sigs, im.Sig)
		}
	}
	if int32(len(sigs)) == 0 {
		return
	}
	for mi7 := int32(0); mi7 < e.pkg.Members.n; mi7++ {
		mv := e.pkg.Members.vals[mi7]
		_ = mv
		fn := (*SSAFunction)(memberFunc(mv))
		_ = fn
		if fn == nil || fn.Signature == nil {
			continue
		}
		if fn.object == nil {
			continue
		}
		matched := false
		_ = matched
		for _, sig := range sigs {
			_ = sig
			if e.sigMatchesIfaceMethod(fn.Signature, sig) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		sym := []byte(e.funcSymbol(fn))
		_ = sym
		if mxutil.HasPrefix([]byte(sym), moxierun.Lit("@__mxc_nil_func")) || seenSym.Has([]byte(sym)) {
			continue
		}
		seenSym.Set([]byte(sym), 1)
		syms.add([]byte(sym))
	}
	if int32(len(syms)) == 0 {
		return
	}
	e.w(moxierun.ConcatN([][]byte{moxierun.Lit("\n@llvm.used = appending global ["), []byte(irItoa(int32(len(syms)))), moxierun.Lit(" x ptr] [")}))
	for __moxie_i, s2 := range syms {
		_ = __moxie_i
		_ = s2
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			e.w(moxierun.Lit(", "))
		}
		e.w(moxierun.Lit("ptr "))
		e.w([]byte(s2))
	}
	e.w(moxierun.Lit("]\n"))
}

func (e *irEmitter) sigMatchesIfaceMethod(cand *types.Signature, sig *types.Signature) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).sigMatchesIfaceMethod called on nil"))
	}
	if cand == nil || sig == nil {
		return false
	}
	if !moxierun.BytesEqual([]byte(e.llvmType(cand.Results.Type())), []byte(e.llvmType(sig.Results.Type()))) {
		return false
	}
	in := int32(0)
	_ = in
	if sig.Params != nil {
		in = int32(sig.Params.Len())
	}
	cn := int32(0)
	_ = cn
	if cand.Params != nil {
		cn = int32(cand.Params.Len())
	}
	if cn != in {
		return false
	}
	for pi := int32(0); pi < in; pi++ {
		if !moxierun.BytesEqual([]byte(e.llvmType(sig.Params.At(pi).Typ)), []byte(e.llvmType(cand.Params.At(pi).Typ))) {
			return false
		}
	}
	return true
}

type invokeArgList []invokeArg

func (l *invokeArgList) add(v invokeArg) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*invokeArgList).add called on nil"))
	}
	growInvokeArgList(&(*l), v)
}

func (e *irEmitter) findIfaceImpls(methodName []byte) (ss []ifaceImpl) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).findIfaceImpls called on nil"))
	}

	if !e.fingerprintOnly {
		if si := e.dispCache.slotOf([]byte(methodName)); si >= 0 {
			return e.dispCache.vals[si]
		}
	}
	if pi, haveP := cctx.dispProvIndex.Get([]byte(methodName)); haveP {
		providers := cctx.dispProviders[pi].pkgs
		_ = providers
		for _, p := range providers {
			_ = p
			ensurePkgClosure([]byte(p))
		}
	}
	var impls implList
	_ = impls
	hasType := mxutil.StrTab{}
	_ = hasType
	var mkeys strlist
	_ = mkeys
	for mi8 := int32(0); mi8 < e.pkg.Members.n; mi8++ {
		k := []byte(e.pkg.Members.keys[mi8])
		_ = k
		mkeys.add([]byte(k))
	}
	types.SortStrings([][]byte(mkeys))
	for mki := int32(0); mki < int32(len(mkeys)); mki++ {
		mname := []byte(mkeys[mki])
		_ = mname
		fn := (*SSAFunction)(e.pkg.Members.funcOf([]byte(mname)))
		_ = fn
		if fn == nil {
			continue
		}
		var dotIdx int32 = -1
		_ = dotIdx
		for i := int32(int32(len(mname)) - 1); i >= 0; i-- {
			if mname[i] == '.' {
				dotIdx = i
				break
			}
		}
		if dotIdx < 0 {
			continue
		}
		mpart := []byte(mname[dotIdx+1:])
		_ = mpart
		if !moxierun.BytesEqual([]byte(mpart), []byte(methodName)) {
			continue
		}
		tname := []byte(mname[:dotIdx])
		_ = tname

		if int32(len(tname)) >= 3 && tname[0] == '(' && tname[int32(len(tname))-1] == ')' {
			inner := []byte(tname[1 : int32(len(tname))-1])
			_ = inner
			if int32(len(inner)) >= 1 && inner[0] == '*' {
				tname = []byte(inner[1:])
			} else {
				tname = []byte(inner)
			}
		}
		looked := e.pkg.Pkg.Scope.Lookup([]byte(tname))
		_ = looked
		if looked == nil {
			continue
		}
		tn := types.AsTypeName(looked)
		_ = tn
		ok2 := tn != nil
		_ = ok2
		if !ok2 || tn.Typ == nil {
			continue
		}
		if gn := types.AsNamed(tn.Typ); gn != nil && (int32(len(gn.TParams)) > 0) {
			continue
		}
		isPtrRecv := fn.object != nil && fn.object.PtrRecv
		_ = isPtrRecv
		recvT := tn.Typ
		_ = recvT
		if isPtrRecv {
			recvT = func() types.Type {
				__moxie_recv := types.NewPointer(recvT)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
		impls.add(ifaceImpl{fn: fn, recvType: recvT, ptrRecv: isPtrRecv})
		if !isPtrRecv {

			impls.add(ifaceImpl{fn: fn, recvType: func() types.Type {
				__moxie_recv := types.NewPointer(tn.Typ)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}(), ptrRecv: false})
		} else {

			impls.add(ifaceImpl{fn: fn, recvType: tn.Typ, ptrRecv: false})
		}
		hasType.Set([]byte(tname), 1)
	}
	scopeNames := e.pkg.Pkg.Scope.Names()
	_ = scopeNames
	for sni := int32(0); sni < int32(len(scopeNames)); sni++ {
		sname := []byte(scopeNames[sni])
		_ = sname
		tn2 := types.AsTypeName(e.pkg.Pkg.Scope.Lookup([]byte(sname)))
		_ = tn2
		ok4 := tn2 != nil
		_ = ok4
		if !ok4 || tn2.Typ == nil {
			continue
		}
		if gn2 := types.AsNamed(tn2.Typ); gn2 != nil && (int32(len(gn2.TParams)) > 0) {
			continue
		}
		if hasType.Has([]byte(sname)) {
			continue
		}
		chain, fn, embedT := e.findEmbedMethod(tn2.Typ, []byte(methodName), 0)
		_ = chain
		_ = fn
		_ = embedT
		if fn != nil {
			isPtrRecv := fn.object != nil && fn.object.PtrRecv
			_ = isPtrRecv
			impls.add(ifaceImpl{fn: fn,
				recvType: func() types.Type {
					__moxie_recv := types.NewPointer(tn2.Typ)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}(),
				ptrRecv:    isPtrRecv,
				embedField: chain[0],
				embedType:  embedT,
				embedChain: chain,
			})

			impls.add(ifaceImpl{fn: fn,
				recvType:   tn2.Typ,
				ptrRecv:    false,
				embedField: chain[0],
				embedType:  embedT,
				embedChain: chain,
			})
			hasType.Set([]byte(sname), 1)
		} else if chain2, ifaceT2, isig2 := findEmbedIfaceMethod(tn2.Typ, []byte(methodName), 0); isig2 != nil {
			impls.add(ifaceImpl{recvType: func() types.Type {
				__moxie_recv := types.NewPointer(tn2.Typ)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}(),
				ptrRecv:    true,
				embedField: chain2[0],
				embedType:  ifaceT2.Type(),
				embedChain: chain2,
				embedIface: true,
				extSig:     isig2,
			})
			impls.add(ifaceImpl{recvType: tn2.Typ,
				ptrRecv:    false,
				embedField: chain2[0],
				embedType:  ifaceT2.Type(),
				embedChain: chain2,
				embedIface: true,
				extSig:     isig2,
			})
			hasType.Set([]byte(sname), 1)
		}
	}

	for mki2 := int32(0); mki2 < int32(len(mkeys)); mki2++ {
		mname2 := []byte(mkeys[mki2])
		_ = mname2
		fn2 := (*SSAFunction)(e.pkg.Members.funcOf([]byte(mname2)))
		_ = fn2
		okf := fn2 != nil
		_ = okf
		if !okf || fn2 == nil || fn2.Signature == nil || fn2.Signature.Recv == nil {
			continue
		}
		if !strContains([]byte(mname2), moxierun.ConcatN([][]byte{moxierun.Lit("."), []byte(methodName), moxierun.Lit("__")})) {
			continue
		}
		recvT, _ := cctx.genericMethodInsts.get(moxierun.ConcatN([][]byte{[]byte(e.pkg.Pkg.Path), moxierun.Lit("|"), []byte(mname2)}))
		_ = recvT
		if recvT == nil {
			continue
		}
		impls.add(ifaceImpl{fn: fn2, recvType: recvT, ptrRecv: true})
	}
	selfPath := []byte(normalizePkgPath([]byte(e.pkg.Pkg.Path)))
	_ = selfPath
	var importedPkgs []*types.TCPackage
	_ = importedPkgs
	seenPkg := mxutil.StrTab{}
	_ = seenPkg

	for _, ip := range e.pkg.Pkg.Imports {
		_ = ip
		if seenPkg.Has([]byte(ip.Path)) {
			continue
		}
		growTCPackages(&importedPkgs, ip)
		seenPkg.Set([]byte(ip.Path), 1)
	}
	scopeNames2 := e.pkg.Pkg.Scope.Names()
	_ = scopeNames2
	for sni2 := int32(0); sni2 < int32(len(scopeNames2)); sni2++ {
		obj := e.pkg.Pkg.Scope.Lookup([]byte(scopeNames2[sni2]))
		_ = obj
		pn := types.AsPkgName(obj)
		_ = pn
		ok := pn != nil
		_ = ok
		if !ok || pn.Imported == nil || seenPkg.Has([]byte(pn.Imported.Path)) {
			continue
		}
		growTCPackages(&importedPkgs, pn.Imported)
		seenPkg.Set([]byte(pn.Imported.Path), 1)
	}

	var regPaths strlist
	_ = regPaths
	for rsi := int32(0); rsi < cctx.universe.Registry.Slots(); rsi++ {
		rPath, okR := cctx.universe.Registry.KeyAt(rsi)
		_ = rPath
		_ = okR
		if !okR {
			continue
		}

		if _, indexed := cctx.dispMethodsByPkg.Get([]byte(rPath)); indexed && !cctx.dispMethodsByPkg.Has([]byte(dispKey([]byte(rPath), []byte(methodName)))) {
			continue
		}
		regPaths.add([]byte(rPath))
	}
	types.SortStrings([][]byte(regPaths))
	for rpi := int32(0); rpi < int32(len(regPaths)); rpi++ {
		rPath := []byte(regPaths[rpi])
		_ = rPath
		var rPkg *types.TCPackage
		_ = rPkg
		if si := cctx.universe.Registry.SlotOf([]byte(rPath)); si >= 0 {
			rPkg = cctx.universe.Registry.RowAt(si)
		}
		if rPkg == nil || seenPkg.Has([]byte(rPath)) {
			continue
		}
		if moxierun.BytesEqual([]byte(rPath), moxierun.Lit("runtime")) || moxierun.BytesEqual([]byte(rPath), moxierun.Lit("unsafe")) {
			continue
		}
		growTCPackages(&importedPkgs, rPkg)
	}
	for ipi := int32(0); ipi < int32(len(importedPkgs)); ipi++ {
		ipkg := importedPkgs[ipi]
		_ = ipkg
		fullPath := []byte(ipkg.Path)
		_ = fullPath
		pkgPath := []byte(normalizePkgPath([]byte(fullPath)))
		_ = pkgPath
		if moxierun.BytesEqual([]byte(pkgPath), []byte(selfPath)) {
			continue
		}
		if ipkg.Scope == nil {
			continue
		}
		names := ipkg.Scope.Names()
		_ = names
		for ni := int32(0); ni < int32(len(names)); ni++ {
			tname := []byte(names[ni])
			_ = tname
			tn3 := types.AsTypeName(ipkg.Scope.Lookup([]byte(tname)))
			_ = tn3
			ok7 := tn3 != nil
			_ = ok7
			if !ok7 || tn3.Typ == nil {
				continue
			}
			named3 := types.AsNamed(tn3.Typ)
			_ = named3
			ok8 := named3 != nil
			_ = ok8
			if !ok8 {
				continue
			}

			if int32(len(named3.TParams)) > 0 {
				continue
			}

			defPath := []byte(fullPath)
			_ = defPath
			defName := []byte(tname)
			_ = defName
			if named3.Obj != nil && named3.Obj.Pkg != nil {
				defPath = []byte(named3.Obj.Pkg.Path)
				defName = []byte(named3.Obj.Name)
			}
			found := false
			_ = found
			for mi := int32(0); mi < named3.NumMethods(); mi++ {
				m := named3.Method(mi)
				_ = m
				if !moxierun.BytesEqual([]byte(m.Name), []byte(methodName)) {
					continue
				}
				isPR := m.PtrRecv
				_ = isPR
				sym := moxierun.ConcatN([][]byte{[]byte(defPath), moxierun.Lit(".(*"), []byte(defName), moxierun.Lit(")."), []byte(methodName)})
				_ = sym
				normPath := []byte(normalizePkgPath([]byte(defPath)))
				_ = normPath
				ptid := moxierun.ConcatN([][]byte{moxierun.Lit("reflect/types.type:pointer:named:"), []byte(normPath), moxierun.Lit("."), []byte(defName)})
				_ = ptid
				vtid := moxierun.ConcatN([][]byte{moxierun.Lit("reflect/types.type:named:"), []byte(normPath), moxierun.Lit("."), []byte(defName)})
				_ = vtid
				msig := m.Signature()
				_ = msig

				impls.add(ifaceImpl{recvType: func() types.Type {
					__moxie_recv := types.NewPointer(tn3.Typ)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}(),
					ptrRecv:   isPR,
					extSymbol: sym,
					extTypeID: ptid,
					extSig:    msig,
				})

				impls.add(ifaceImpl{recvType: tn3.Typ,
					ptrRecv:   false,
					extSymbol: sym,
					extTypeID: vtid,
					extSig:    msig,
				})
				found = true
			}
			if !found {

				chain, embedSym, embedSig, embedT := findExtEmbedMethod(named3, []byte(normalizePkgPath([]byte(defPath))), []byte(defName), []byte(methodName), 0)
				_ = chain
				_ = embedSym
				_ = embedSig
				_ = embedT
				if int32(len(embedSym)) != 0 {
					normDef := []byte(normalizePkgPath([]byte(defPath)))
					_ = normDef
					ptid := moxierun.ConcatN([][]byte{moxierun.Lit("reflect/types.type:pointer:named:"), []byte(normDef), moxierun.Lit("."), []byte(defName)})
					_ = ptid
					vid := moxierun.ConcatN([][]byte{moxierun.Lit("reflect/types.type:named:"), []byte(normDef), moxierun.Lit("."), []byte(defName)})
					_ = vid
					impls.add(ifaceImpl{recvType: func() types.Type {
						__moxie_recv := types.NewPointer(tn3.Typ)
						_ = __moxie_recv
						return __moxie_recv.Type()
					}(),
						ptrRecv:    true,
						extSymbol:  []byte(embedSym),
						extTypeID:  ptid,
						extSig:     embedSig,
						embedField: chain[0],
						embedType:  embedT,
						embedChain: chain,
					})

					impls.add(ifaceImpl{recvType: tn3.Typ,
						ptrRecv:    false,
						extSymbol:  []byte(embedSym),
						extTypeID:  vid,
						extSig:     embedSig,
						embedField: chain[0],
						embedType:  embedT,
						embedChain: chain,
					})
				} else if chain2, ifaceT2, isig2 := findEmbedIfaceMethod(tn3.Typ, []byte(methodName), 0); isig2 != nil {

					normDef := []byte(normalizePkgPath([]byte(defPath)))
					_ = normDef
					ptid := moxierun.ConcatN([][]byte{moxierun.Lit("reflect/types.type:pointer:named:"), []byte(normDef), moxierun.Lit("."), []byte(defName)})
					_ = ptid
					vid := moxierun.ConcatN([][]byte{moxierun.Lit("reflect/types.type:named:"), []byte(normDef), moxierun.Lit("."), []byte(defName)})
					_ = vid
					impls.add(ifaceImpl{recvType: func() types.Type {
						__moxie_recv := types.NewPointer(tn3.Typ)
						_ = __moxie_recv
						return __moxie_recv.Type()
					}(),
						ptrRecv:    true,
						extTypeID:  ptid,
						extSig:     isig2,
						embedField: chain2[0],
						embedType:  ifaceT2.Type(),
						embedChain: chain2,
						embedIface: true,
					})
					impls.add(ifaceImpl{recvType: tn3.Typ,
						ptrRecv:    false,
						extTypeID:  vid,
						extSig:     isig2,
						embedField: chain2[0],
						embedType:  ifaceT2.Type(),
						embedChain: chain2,
						embedIface: true,
					})
				}
			}
		}
	}

	if moxierun.BytesEqual([]byte(methodName), moxierun.Lit("String")) && buildTagTrue(moxierun.Lit("moxie.stringer")) {
		btypes := builtinStringerTypes()
		_ = btypes
		for bi := int32(0); bi < int32(len(btypes)); bi++ {
			bt := btypes[bi]
			_ = bt
			name := []byte(typeDeclName(bt))
			_ = name
			sig := builtinStringSig(bt)
			_ = sig
			if int32(len(name)) == 0 || sig == nil {
				continue
			}
			sym := moxierun.ConcatN([][]byte{moxierun.Lit("runtime.(*"), []byte(builtinAliasName([]byte(name))), moxierun.Lit(").String")})
			_ = sym
			e.collectTypeDesc(bt)

			impls.add(ifaceImpl{recvType: bt, extSymbol: sym, extSig: sig})
			impls.add(ifaceImpl{recvType: func() types.Type {
				__moxie_recv := types.NewPointer(bt)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}(), extSymbol: sym, extSig: sig})
		}
	}

	if moxierun.BytesEqual([]byte(methodName), moxierun.Lit("String")) && !buildTagTrue(moxierun.Lit("moxie.stringer")) {
		basicImpls := [][][]byte{{moxierun.Lit("bool"), moxierun.Lit("basic:bool.String$identity")}, {moxierun.Lit("int8"), moxierun.Lit("basic:int8.String$identity")}, {moxierun.Lit("int16"), moxierun.Lit("basic:int16.String$identity")}, {moxierun.Lit("int32"), moxierun.Lit("basic:int32.String$identity")}, {moxierun.Lit("int64"), moxierun.Lit("basic:int64.String$identity")}, {moxierun.Lit("uint8"), moxierun.Lit("basic:uint8.String$identity")}, {moxierun.Lit("uint16"), moxierun.Lit("basic:uint16.String$identity")}, {moxierun.Lit("uint32"), moxierun.Lit("basic:uint32.String$identity")}, {moxierun.Lit("uint64"), moxierun.Lit("basic:uint64.String$identity")}, {moxierun.Lit("uintptr"), moxierun.Lit("basic:uintptr.String$identity")}, {moxierun.Lit("float32"), moxierun.Lit("basic:float32.String$identity")}, {moxierun.Lit("float64"), moxierun.Lit("basic:float64.String$identity")}, {moxierun.Lit("bytes"), moxierun.Lit("basic:bytes.String$identity")}}
		_ = basicImpls
		for bi := int32(0); bi < int32(len(basicImpls)); bi++ {
			bt := []byte(basicImpls[bi][0])
			_ = bt
			bsym := []byte(basicImpls[bi][1])
			_ = bsym
			if moxierun.BytesEqual([]byte(bt), moxierun.Lit("uintptr")) {
				e.collectTypeDesc(types.Typ[types.Uintptr].Type())
			} else {
				btBasic := basicFromTail([]byte(bt))
				_ = btBasic
				if btBasic != nil && btBasic != types.Typ[types.Invalid].Type() {
					e.collectTypeDesc(btBasic)
				}
			}
			impls.add(ifaceImpl{recvType: types.Typ[types.TCString].Type(),
				ptrRecv:   true,
				extSymbol: []byte(bsym),
				extTypeID: moxierun.Concat(moxierun.Lit("reflect/types.type:basic:"), []byte(bt)),
				strong:    true,
			})
		}
	}
	for i := int32(1); i < int32(len(impls)); i++ {
		for j := int32(i); j > 0 && moxierun.BytesLess([]byte(types.TypeString(impls[j].recvType)), []byte(types.TypeString(impls[j-1].recvType))); j-- {
			impls[j], impls[j-1] = impls[j-1], impls[j]
		}
	}
	if !e.fingerprintOnly {
		e.dispCache.set([]byte(methodName), impls)
	}
	return impls
}

func (e *irEmitter) pkgDispFingerprint() (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).pkgDispFingerprint called on nil"))
	}
	var methods strlist
	_ = methods
	seen := mxutil.StrTab{}
	_ = seen
	for mi11 := int32(0); mi11 < e.pkg.Members.n; mi11++ {
		mname := e.pkg.Members.vals[mi11]
		_ = mname
		fn := (*SSAFunction)(memberFunc(mname))
		_ = fn
		if fn == nil {
			continue
		}
		for bi := int32(0); bi < int32(len(fn.Blocks)); bi++ {
			instrs := fn.Blocks[bi].Instrs
			_ = instrs
			for ii := int32(0); ii < int32(len(instrs)); ii++ {
				inv := (*SSAInvoke)(asInvoke(instrs[ii]))
				_ = inv
				if inv == nil || int32(len(inv.MethodName)) == 0 || seen.Has([]byte(inv.MethodName)) {
					continue
				}
				seen.Set([]byte(inv.MethodName), 1)
				methods.add([]byte(inv.MethodName))
			}
		}
	}
	return []byte(e.dispFingerprintForMethods([][]byte(methods)))
}

func (e *irEmitter) dispFingerprintForMethods(methods [][]byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).dispFingerprintForMethods called on nil"))
	}
	if int32(len(methods)) == 0 {
		return moxierun.Lit("")
	}
	types.SortStrings(methods)

	var hs fnvState = fnvBegin()
	_ = hs
	for mi := int32(0); mi < int32(len(methods)); mi++ {
		impls := e.findIfaceImpls([]byte(methods[mi]))
		_ = impls
		var ids [][]byte
		_ = ids
		for ii := int32(0); ii < int32(len(impls)); ii++ {
			growStrings(&ids, moxierun.ConcatN([][]byte{[]byte(e.implTypeID(impls[ii])), moxierun.Lit(" "), []byte(e.implFuncSym(impls[ii]))}))
		}
		types.SortStrings(ids)
		hs.add(moxierun.Lit("|"))
		hs.add([]byte(methods[mi]))
		hs.add(moxierun.Lit("="))
		for ii := int32(0); ii < int32(len(ids)); ii++ {
			hs.add([]byte(ids[ii]))
			hs.add(moxierun.Lit(","))
		}
	}
	return []byte(hs.hex())
}

func (e *irEmitter) findEmbedMethod(t types.Type, methodName []byte, depth int32) (chain []int32, fn *SSAFunction, embedT types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).findEmbedMethod called on nil"))
	}
	if depth > 5 {
		return nil, nil, nil
	}
	st := types.AsTCStruct(types.SafeUnderlying(t))
	_ = st
	ok := st != nil
	_ = ok
	if !ok {
		return nil, nil, nil
	}
	for fi := int32(0); fi < st.NumFields(); fi++ {
		f := st.Field(fi)
		_ = f
		if !f.Anonymous {
			continue
		}
		embedType := f.Typ
		_ = embedType
		embedBase := embedType
		_ = embedBase
		if pt2 := types.AsPointer(embedBase); pt2 != nil && (pt2.Base != nil) {

			embedBase = pt2.Base
		}
		embedName := moxierun.Lit("")
		_ = embedName
		if en := types.AsNamed(embedBase); en != nil && (en.Obj != nil) {
			embedName = []byte(en.Obj.Name)
		}
		if int32(len(embedName)) == 0 {
			continue
		}
		embedMName := moxierun.ConcatN([][]byte{moxierun.Lit("(*"), []byte(embedName), moxierun.Lit(")."), []byte(methodName)})
		_ = embedMName
		fn2 := (*SSAFunction)(e.pkg.Members.funcOf(embedMName))
		_ = fn2
		fok := fn2 != nil
		_ = fok
		if !fok {
			fn2 = (*SSAFunction)(e.pkg.Members.funcOf(moxierun.ConcatN([][]byte{[]byte(embedName), moxierun.Lit("."), []byte(methodName)})))
			fok = fn2 != nil
		}
		if fok {
			return moxierun.Clone([]int32{fi}), fn2, embedType
		}
		sub, fn3, embedT2 := e.findEmbedMethod(embedBase, []byte(methodName), depth+1)
		_ = sub
		_ = fn3
		_ = embedT2
		if fn3 != nil {
			return moxierun.ConcatSlice([]int32{fi}, sub), fn3, embedT2
		}
	}
	return nil, nil, nil
}

func findEmbedIfaceMethod(t types.Type, methodName []byte, depth int32) (chain []int32, ifaceT *types.TCInterface, sig *types.Signature) {
	if depth > 5 {
		return nil, nil, nil
	}
	st := types.AsTCStruct(types.SafeUnderlying(t))
	_ = st
	ok := st != nil
	_ = ok
	if !ok {
		return nil, nil, nil
	}
	for fi := int32(0); fi < st.NumFields(); fi++ {
		f := st.Field(fi)
		_ = f
		if !f.Anonymous {
			continue
		}
		base := f.Typ
		_ = base
		if p := types.AsPointer(base); p != nil && (p.Base != nil) {
			base = p.Base
		}
		if it := types.AsTCInterface(types.SafeUnderlying(base)); it != nil {
			names, sigs := collectIfaceMethodInfo(it, 0)
			_ = names
			_ = sigs
			for ni := int32(0); ni < int32(len(names)); ni++ {
				if moxierun.BytesEqual([]byte(names[ni]), []byte(methodName)) && ni < int32(len(sigs)) && sigs[ni] != nil {
					return moxierun.Clone([]int32{fi}), it, sigs[ni]
				}
			}
			continue
		}
		sub, it2, s2 := findEmbedIfaceMethod(base, []byte(methodName), depth+1)
		_ = sub
		_ = it2
		_ = s2
		if s2 != nil {
			return moxierun.ConcatSlice([]int32{fi}, sub), it2, s2
		}
	}
	return nil, nil, nil
}

func (e *irEmitter) innerIfaceImpls(impls []ifaceImpl, outer ifaceImpl) (ss []ifaceImpl) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).innerIfaceImpls called on nil"))
	}
	skip := []byte(e.implBaseTypeName(outer))
	_ = skip
	for _, impl := range impls {
		_ = impl
		if impl.embedIface {
			continue
		}
		if int32(len(skip)) != 0 {
			if moxierun.BytesEqual([]byte(e.implBaseTypeName(impl)), []byte(skip)) {
				continue
			}
		} else if impl.recvType == outer.recvType {
			continue
		}
		growImpls(&ss, impl)
	}
	return ss
}

func namedObjName(n *types.Named) (s []byte) {
	if n != nil && n.Obj != nil {
		return []byte(n.Obj.Name)
	}
	return moxierun.Lit("")
}

func findExtEmbedMethod(named *types.Named, pkgPath []byte, outerName []byte, methodName []byte, depth int32) (chain []int32, sym []byte, sig *types.Signature, embedT types.Type) {
	if depth > 5 {
		return nil, moxierun.Lit(""), nil, nil
	}
	st := types.AsTCStruct(types.SafeUnderlying(named.Type()))
	_ = st
	ok := st != nil
	_ = ok
	if !ok {
		return nil, moxierun.Lit(""), nil, nil
	}
	for fi := int32(0); fi < st.NumFields(); fi++ {
		f := st.Field(fi)
		_ = f
		if !f.Anonymous {
			continue
		}
		embedType := f.Typ
		_ = embedType
		var embedNamed *types.Named
		_ = embedNamed
		if en := types.AsNamed(embedType); en != nil {
			embedNamed = en
		} else if p := types.AsPointer(embedType); p != nil {
			if en2 := types.AsNamed(p.Base); en2 != nil {
				embedNamed = en2
			}
		}
		if embedNamed == nil || embedNamed.Obj == nil {
			continue
		}
		embedPkg := []byte(pkgPath)
		_ = embedPkg
		embedName := []byte(namedObjName(embedNamed))
		_ = embedName
		if embedNamed.Obj.Pkg != nil {
			embedPkg = []byte(embedNamed.Obj.Pkg.Path)
		}
		for mi := int32(0); mi < embedNamed.NumMethods(); mi++ {
			m := embedNamed.Method(mi)
			_ = m
			if !moxierun.BytesEqual([]byte(m.Name), []byte(methodName)) {
				continue
			}
			sym2 := moxierun.ConcatN([][]byte{[]byte(embedPkg), moxierun.Lit(".(*"), []byte(embedName), moxierun.Lit(")."), []byte(methodName)})
			_ = sym2
			return moxierun.Clone([]int32{fi}), []byte(sym2), m.Signature(), embedType
		}
		sub, sym3, sig2, eT := findExtEmbedMethod(embedNamed, []byte(embedPkg), []byte(embedName), []byte(methodName), depth+1)
		_ = sub
		_ = sym3
		_ = sig2
		_ = eT
		if int32(len(sym3)) != 0 {
			return moxierun.ConcatSlice([]int32{fi}, sub), []byte(sym3), sig2, eT
		}
	}
	return nil, moxierun.Lit(""), nil, nil
}

type implList []ifaceImpl

func (l *implList) add(v ifaceImpl) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*implList).add called on nil"))
	}
	growImplList(&(*l), v)
}

type ifaceImpl struct {
	fn         *SSAFunction
	recvType   types.Type
	ptrRecv    bool
	embedField int32
	embedType  types.Type
	embedChain []int32

	embedIface bool
	extSymbol  []byte
	extTypeID  []byte
	extSig     *types.Signature
	strong     bool
}

func (e *irEmitter) implFuncSym(impl ifaceImpl) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).implFuncSym called on nil"))
	}
	if int32(len(impl.extSymbol)) != 0 {
		if irNeedsQuote([]byte(impl.extSymbol)) {
			return []byte(irQuoteName([]byte(impl.extSymbol)))
		}
		return []byte(moxierun.Concat(moxierun.Lit("@"), []byte(impl.extSymbol)))
	}
	if impl.fn == nil {

		mark := moxierun.ConcatN([][]byte{moxierun.Lit("#iface-embed:"), []byte(e.implBaseTypeName(impl)), moxierun.Lit(":")})
		_ = mark
		chain := impl.embedChain
		_ = chain
		if int32(len(chain)) == 0 {
			chain = []int32{impl.embedField}
		}
		for _, idx := range chain {
			_ = idx
			mark = moxierun.ConcatN([][]byte{[]byte(mark), []byte(irItoa(idx)), moxierun.Lit(",")})
		}
		return []byte(mark)
	}
	return []byte(e.funcSymbol(impl.fn))
}

func (e *irEmitter) declareExtInvoke(impl ifaceImpl, inv *SSAInvoke) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).declareExtInvoke called on nil"))
	}
	if int32(len(impl.extSymbol)) == 0 {
		return
	}

	if mxutil.HasPrefix([]byte(impl.extSymbol), moxierun.Concat([]byte(normalizePkgPath([]byte(e.pkg.Pkg.Path))), moxierun.Lit("."))) {
		return
	}

	if impl.strong {
		return
	}
	sym := []byte(e.implFuncSym(impl))
	_ = sym
	if e.extDecls.has([]byte(sym)) {
		return
	}
	for _, p := range e.pendExtDecls {
		_ = p
		if moxierun.BytesEqual([]byte(p.k), []byte(sym)) {
			return
		}
	}

	retType := []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(inv)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = retType
	if impl.fn != nil && impl.fn.Signature != nil && impl.fn.Signature.Results != nil {
		implRet := []byte(e.llvmType(impl.fn.Signature.Results.Type()))
		_ = implRet
		if int32(len(implRet)) != 0 && !moxierun.BytesEqual([]byte(implRet), moxierun.Lit("void")) {
			retType = []byte(implRet)
		}
	} else if impl.extSig != nil && impl.extSig.Results != nil {
		implRet := []byte(e.llvmType(impl.extSig.Results.Type()))
		_ = implRet
		if int32(len(implRet)) != 0 && !moxierun.BytesEqual([]byte(implRet), moxierun.Lit("void")) {
			retType = []byte(implRet)
		}
	}
	useSret := needsSret([]byte(retType))
	_ = useSret

	recvLLVM := moxierun.Lit("ptr")
	_ = recvLLVM
	params := moxierun.Lit("")
	_ = params
	if useSret {
		params = moxierun.Lit("ptr, ")
	}
	var psegs strlist
	_ = psegs
	if int32(len(params)) != 0 {
		psegs.add(params)
	}
	psegs.add(recvLLVM)
	var sig *types.Signature
	_ = sig
	if impl.fn != nil && impl.fn.Signature != nil {
		sig = impl.fn.Signature
	} else if impl.extSig != nil {
		sig = impl.extSig
	}
	if sig != nil && sig.Params != nil {
		for i := int32(0); i < sig.Params.Len(); i++ {
			pt := []byte(e.llvmType(sig.Params.At(i).Typ))
			_ = pt
			if moxierun.BytesEqual([]byte(pt), moxierun.Lit("void")) {
				pt = moxierun.Lit("ptr")
			}
			psegs.add([]byte(pt))
		}
	} else {
		for _, arg := range inv.Args {
			_ = arg
			argT := []byte(e.llvmType((arg).SSAType()))
			_ = argT
			if moxierun.BytesEqual([]byte(argT), moxierun.Lit("void")) {
				argT = moxierun.Lit("ptr")
			}
			psegs.add([]byte(argT))
		}
	}
	psegs.add(moxierun.Lit("ptr"))
	params = []byte(joinStrs(commaSep([][]byte(psegs))))

	declRet := []byte(retType)
	_ = declRet
	if useSret {
		declRet = moxierun.Lit("void")
	}
	linkage := moxierun.Lit("extern_weak ")
	_ = linkage
	if impl.strong {
		linkage = moxierun.Lit("")
	}
	growEmitKVs(&e.pendExtDecls, emitKV{[]byte(sym), moxierun.ConcatN([][]byte{[]byte(linkage), []byte(declRet), moxierun.Lit(" "), []byte(sym), moxierun.Lit("("), []byte(params), moxierun.Lit(")")})})
}

func (e *irEmitter) emitExtInvokeCall(reg []byte, retType []byte, funcSym []byte, recvLLVM []byte, recv []byte, inv *SSAInvoke, isVoid bool, impl ifaceImpl) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitExtInvokeCall called on nil"))
	}
	var casegs strlist
	_ = casegs
	casegs.add(moxierun.ConcatN([][]byte{[]byte(recvLLVM), moxierun.Lit(" "), []byte(recv)}))
	var sig *types.Signature
	_ = sig
	if impl.fn != nil {
		sig = impl.fn.Signature
	} else if impl.extSig != nil {
		sig = impl.extSig
	}
	for __moxie_i, arg := range inv.Args {
		_ = __moxie_i
		_ = arg
		var i int32 = int32(__moxie_i)
		_ = i
		argT := []byte(e.llvmType((arg).SSAType()))
		_ = argT
		if moxierun.BytesEqual([]byte(argT), moxierun.Lit("void")) {
			argT = moxierun.Lit("ptr")
		}
		argVal := []byte(e.operand(arg))
		_ = argVal
		if sig != nil && sig.Params != nil && i < sig.Params.Len() {
			argT, argVal = e.boxConcreteToIfaceParam(sig.Params.At(i).Typ, arg, []byte(argT), []byte(argVal))
			pt := []byte(e.llvmType(sig.Params.At(i).Typ))
			_ = pt
			if moxierun.BytesEqual([]byte(pt), moxierun.Lit("void")) {
				pt = moxierun.Lit("ptr")
			}
			if !moxierun.BytesEqual([]byte(pt), []byte(argT)) && int32(len(pt)) != 0 {
				e.nextReg++
				tmp := moxierun.Concat(moxierun.Lit("%eicast"), []byte(irItoa(e.nextReg)))
				_ = tmp
				e.w(moxierun.Lit("  "))
				e.w(tmp)
				e.w(moxierun.Lit(" = alloca "))
				e.w([]byte(pt))
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  store "))
				e.w([]byte(pt))
				e.w(moxierun.Lit(" zeroinitializer, ptr "))
				e.w(tmp)
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  store "))
				e.w([]byte(argT))
				e.w(moxierun.Lit(" "))
				e.w([]byte(argVal))
				e.w(moxierun.Lit(", ptr "))
				e.w(tmp)
				e.w(moxierun.Lit("\n"))
				e.nextReg++
				loaded := moxierun.Concat(moxierun.Lit("%eild"), []byte(irItoa(e.nextReg)))
				_ = loaded
				e.w(moxierun.Lit("  "))
				e.w(loaded)
				e.w(moxierun.Lit(" = load "))
				e.w([]byte(pt))
				e.w(moxierun.Lit(", ptr "))
				e.w(tmp)
				e.w(moxierun.Lit("\n"))
				argT = []byte(pt)
				argVal = loaded
			}
		}
		casegs.add(moxierun.ConcatN([][]byte{[]byte(argT), moxierun.Lit(" "), []byte(argVal)}))
	}
	casegs.add(moxierun.Lit("ptr null"))
	callArgs := []byte(joinStrs(commaSep([][]byte(casegs))))
	_ = callArgs
	prefix := moxierun.Lit("  ")
	_ = prefix
	if !isVoid {
		prefix = moxierun.ConcatN([][]byte{[]byte(prefix), []byte(reg), moxierun.Lit(" = ")})
	}
	e.w(moxierun.ConcatN([][]byte{[]byte(prefix), moxierun.Lit("call "), []byte(retType), moxierun.Lit(" ")}))
	e.w([]byte(funcSym))
	e.w(moxierun.Lit("("))
	e.w([]byte(callArgs))
	e.w(moxierun.Lit(")\n"))
}

func (e *irEmitter) implTypeID(impl ifaceImpl) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).implTypeID called on nil"))
	}
	if int32(len(impl.extTypeID)) != 0 {
		if mxutil.HasPrefix([]byte(impl.extTypeID), moxierun.Lit("reflect/types.type:")) {
			tail := []byte(impl.extTypeID[int32(len(moxierun.Lit("reflect/types.type:"))):])
			_ = tail
			e.collectTypeDescFromTail([]byte(tail))
			return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("ptrtoint (ptr "), []byte(irQuoteName(moxierun.Concat(moxierun.Lit("reflect/types.type:"), []byte(tail)))), moxierun.Lit(" to "), []byte(e.intptrType()), moxierun.Lit(")")}))
		}
		return []byte(moxierun.Concat([]byte(e.intptrType()), moxierun.Lit(" 0")))
	}
	return []byte(e.typeIDHash(impl.recvType))
}

func (e *irEmitter) emitIfaceAssertOK(ifaceT *types.TCInterface, typeID []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitIfaceAssertOK called on nil"))
	}
	mnames, msigs := collectIfaceMethodInfo(ifaceT, 0)
	_ = mnames
	_ = msigs

	hasError := false
	_ = hasError
	for mi := int32(0); mi < int32(len(mnames)); mi++ {
		if moxierun.BytesEqual([]byte(mnames[mi]), moxierun.Lit("Error")) {
			hasError = true
		}
	}
	if hasError {
		var keepN [][]byte
		_ = keepN
		var keepS []*types.Signature
		_ = keepS
		for mi := int32(0); mi < int32(len(mnames)); mi++ {
			if !moxierun.BytesEqual([]byte(mnames[mi]), moxierun.Lit("String")) {
				growStrings(&keepN, []byte(mnames[mi]))
				growSignatures(&keepS, msigs[mi])
			}
		}
		mnames = keepN
		msigs = keepS
	}
	n := int32(int32(len(mnames)))
	_ = n
	allCount := mxutil.StrTab{}
	_ = allCount
	valCount := mxutil.StrTab{}
	_ = valCount
	var order strlist
	_ = order

	seen := mxutil.StrTab{}
	_ = seen
	for mi := int32(0); mi < n; mi++ {
		impls := e.findIfaceImpls([]byte(mnames[mi]))
		_ = impls
		seen.Clear()
		for ii := int32(0); ii < int32(len(impls)); ii++ {

			if msigs[mi] != nil {
				var cand *types.Signature
				_ = cand
				if impls[ii].fn != nil {
					cand = impls[ii].fn.Signature
				} else if impls[ii].extSig != nil {
					cand = impls[ii].extSig
				}
				if cand != nil {
					if !moxierun.BytesEqual([]byte(e.llvmType(msigs[mi].Results.Type())), []byte(e.llvmType(cand.Results.Type()))) {
						continue
					}
					ifaceParams := int32(0)
					_ = ifaceParams
					if msigs[mi].Params != nil {
						ifaceParams = int32(msigs[mi].Params.Len())
					}
					implParams := int32(0)
					_ = implParams
					if cand.Params != nil {
						implParams = int32(cand.Params.Len())
					}
					if ifaceParams != implParams {
						continue
					}
					bad := false
					_ = bad
					for pi := int32(0); pi < ifaceParams; pi++ {
						if !moxierun.BytesEqual([]byte(e.llvmType(msigs[mi].Params.At(pi).Typ)), []byte(e.llvmType(cand.Params.At(pi).Typ))) {
							bad = true
							break
						}
					}
					if bad {
						continue
					}
				}
			}
			base := []byte(e.implBaseTypeName(impls[ii]))
			_ = base
			if int32(len(base)) == 0 {
				continue
			}

			isPtrForm := false
			_ = isPtrForm
			if types.AsPointer(impls[ii].recvType) != nil {
				isPtrForm = true
			}
			fkey := moxierun.Concat([]byte(base), moxierun.Lit("#v"))
			_ = fkey
			if isPtrForm {
				fkey = moxierun.Concat([]byte(base), moxierun.Lit("#p"))
			}
			if seen.Has(fkey) {
				continue
			}
			seen.Set(fkey, 1)
			if !allCount.Has([]byte(base)) {
				order.add([]byte(base))
			}
			if isPtrForm {
				ac, _ := allCount.Get([]byte(base))
				_ = ac
				allCount.Set([]byte(base), ac+1)
			} else {
				vc, _ := valCount.Get([]byte(base))
				_ = vc
				valCount.Set([]byte(base), vc+1)
			}
		}
	}
	pfx := moxierun.Lit("reflect/types.type:")
	_ = pfx
	var tids strlist
	_ = tids
	for oi := int32(0); oi < int32(len(order)); oi++ {
		base := []byte(order[oi])
		_ = base
		if ac2, _ := allCount.Get([]byte(base)); ac2 == n {
			tids.add(moxierun.ConcatN([][]byte{moxierun.Lit("ptrtoint (ptr "), []byte(irQuoteName(moxierun.ConcatN([][]byte{[]byte(pfx), moxierun.Lit("pointer:"), []byte(base[int32(len(pfx)):])}))), moxierun.Lit(" to "), []byte(e.intptrType()), moxierun.Lit(")")}))
		}
		if vc2, _ := valCount.Get([]byte(base)); vc2 == n {
			tids.add(moxierun.ConcatN([][]byte{moxierun.Lit("ptrtoint (ptr "), []byte(irQuoteName([]byte(base))), moxierun.Lit(" to "), []byte(e.intptrType()), moxierun.Lit(")")}))
		}
	}
	ok := moxierun.Lit("")
	_ = ok
	for ti := int32(0); ti < int32(len(tids)); ti++ {

		if dq := []byte(irDescriptorGlobalFromTID([]byte(tids[ti]))); int32(len(dq)) != 0 {
			e.collectTypeDescFromTail([]byte(dq))
		}
		cmp := []byte(e.nextReg2(moxierun.Lit("ta")))
		_ = cmp
		e.w(moxierun.Lit("  "))
		e.w([]byte(cmp))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = icmp eq "), []byte(e.intptrType()), moxierun.Lit(" ")}))
		e.w([]byte(typeID))
		e.w(moxierun.Lit(", "))
		e.w([]byte(tids[ti]))
		e.w(moxierun.Lit("\n"))
		if int32(len(ok)) == 0 {
			ok = []byte(cmp)
		} else {
			acc := []byte(e.nextReg2(moxierun.Lit("ta")))
			_ = acc
			e.w(moxierun.Lit("  "))
			e.w([]byte(acc))
			e.w(moxierun.Lit(" = or i1 "))
			e.w(ok)
			e.w(moxierun.Lit(", "))
			e.w([]byte(cmp))
			e.w(moxierun.Lit("\n"))
			ok = []byte(acc)
		}
	}
	if int32(len(ok)) == 0 {

		ok = []byte(e.nextReg2(moxierun.Lit("ta")))
		e.w(moxierun.Lit("  "))
		e.w(ok)
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = icmp eq "), []byte(e.intptrType()), moxierun.Lit(" ")}))
		e.w([]byte(typeID))
		e.w(moxierun.Lit(", -1\n"))
	}
	return []byte(ok)
}

func irDescriptorGlobalFromTID(tid []byte) (s []byte) {
	var marker = moxierun.Lit("@\"reflect/types.type:")
	_ = marker
	var mi int32 = -1
	_ = mi
	for i := int32(0); i+int32(int32(len(marker))) <= int32(int32(len(tid))); i++ {
		if moxierun.BytesEqual([]byte(tid[i:i+int32(int32(len(marker)))]), marker) {
			mi = i + int32(int32(len(marker)))
			break
		}
	}
	if mi < 0 {
		return moxierun.Lit("")
	}
	for j := int32(mi); j < int32(int32(len(tid))); j++ {
		if tid[j] == '"' {
			return []byte(tid[mi:j])
		}
	}
	return moxierun.Lit("")
}

func collectIfaceMethodNames(ifaceT *types.TCInterface, depth int32) (ss [][]byte) {
	names, _ := collectIfaceMethodInfo(ifaceT, depth)
	_ = names
	return names
}

func collectIfaceMethodInfo(ifaceT *types.TCInterface, depth int32) (ss [][]byte, sigs []*types.Signature) {
	if ifaceT == nil || depth > 4 {
		return nil, nil
	}
	var names strlist
	_ = names
	var sigList []*types.Signature
	_ = sigList
	if ifaceT.NumMethods() > 0 {
		for i := int32(0); i < ifaceT.NumMethods(); i++ {
			names.add([]byte(ifaceT.Method(i).Name))
			growSignatures(&sigList, ifaceT.Method(i).Sig)
		}
	} else {
		for i := int32(0); i < ifaceT.NumExplicitMethods(); i++ {
			names.add([]byte(ifaceT.ExplicitMethod(i).Name))
			growSignatures(&sigList, ifaceT.ExplicitMethod(i).Sig)
		}
		for i := int32(0); i < ifaceT.NumEmbeddeds(); i++ {
			if em := types.AsTCInterface(types.SafeUnderlying(ifaceT.EmbeddedType(i))); em != nil {
				en, es := collectIfaceMethodInfo(em, depth+1)
				_ = en
				_ = es
				names = moxierun.ConcatSlice(names, strlist(en))
				sigList = moxierun.ConcatSlice(sigList, es)
			}
		}
	}
	seen := mxutil.StrTab{}
	_ = seen
	var outN strlist
	_ = outN
	var outS []*types.Signature
	_ = outS
	for i := int32(0); i < int32(len(names)); i++ {
		if seen.Has([]byte(names[i])) {
			continue
		}
		seen.Set([]byte(names[i]), 1)
		outN.add([]byte(names[i]))
		if i < int32(len(sigList)) {
			growSignatures(&outS, sigList[i])
		} else {
			growSignatures(&outS, nil)
		}
	}
	return moxierun.Clone([][]byte(outN)), moxierun.Clone(outS)
}

func (e *irEmitter) implBaseTypeName(impl ifaceImpl) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).implBaseTypeName called on nil"))
	}
	if int32(len(impl.extTypeID)) != 0 {
		name := []byte(impl.extTypeID)
		_ = name
		if mxutil.HasPrefix([]byte(name), moxierun.Lit("reflect/types.type:pointer:")) {
			name = moxierun.Concat(moxierun.Lit("reflect/types.type:"), []byte(name[int32(len(moxierun.Lit("reflect/types.type:pointer:"))):]))
		}
		return []byte(name)
	}
	rt := impl.recvType
	_ = rt
	if pt := types.AsPointer(rt); pt != nil {
		rt = pt.Base
	}
	if rt == nil {
		return moxierun.Lit("")
	}
	return []byte(e.reflectTypeName(rt))
}

func (e *irEmitter) emitEmbedChainGEP(impl ifaceImpl, valPtr []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitEmbedChainGEP called on nil"))
	}
	chain := impl.embedChain
	_ = chain
	if int32(len(chain)) == 0 {
		chain = []int32{impl.embedField}
	}
	outerType := impl.recvType
	_ = outerType
	if pt := types.AsPointer(outerType); pt != nil {
		outerType = pt.Base
	}
	cur := []byte(valPtr)
	_ = cur
	curType := outerType
	_ = curType
	for _, idx := range chain {
		_ = idx
		st := types.AsTCStruct(types.SafeUnderlying(curType))
		_ = st
		ok := st != nil
		_ = ok
		if !ok || idx >= st.NumFields() {
			return []byte(cur)
		}
		outerLLVM := []byte(e.llvmType(curType))
		_ = outerLLVM
		gep := []byte(e.nextReg2(moxierun.Lit("eg")))
		_ = gep
		e.w(moxierun.Lit("  "))
		e.w([]byte(gep))
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w([]byte(outerLLVM))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(cur))
		e.w(moxierun.Lit(", i32 0, i32 "))
		e.w([]byte(irItoa(idx)))
		e.w(moxierun.Lit("\n"))
		cur = []byte(gep)
		curType = st.Field(idx).Typ

		if pt := types.AsPointer(curType); pt != nil && (pt.Base != nil) {
			ld := []byte(e.nextReg2(moxierun.Lit("eg")))
			_ = ld
			e.w(moxierun.Lit("  "))
			e.w([]byte(ld))
			e.w(moxierun.Lit(" = load ptr, ptr "))
			e.w([]byte(cur))
			e.w(moxierun.Lit("\n"))
			cur = []byte(ld)
			curType = pt.Base
		}
	}
	return []byte(cur)
}

type invokeArg struct {
	typ []byte
	val []byte
}

func (e *irEmitter) prepareInvokeArgs(inv *SSAInvoke, impl ifaceImpl) (ss []invokeArg) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).prepareInvokeArgs called on nil"))
	}
	var sig *types.Signature
	_ = sig
	if impl.fn != nil {
		sig = impl.fn.Signature
	} else if impl.extSig != nil {
		sig = impl.extSig
	}
	var result invokeArgList
	_ = result
	for __moxie_i, arg := range inv.Args {
		_ = __moxie_i
		_ = arg
		var i int32 = int32(__moxie_i)
		_ = i
		argT := []byte(e.llvmType((arg).SSAType()))
		_ = argT
		if at, ok := e.allocTypes.get(arg); ok && !moxierun.BytesEqual([]byte(at), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(at), moxierun.Lit("void")) {
			argT = []byte(at)
		}
		if moxierun.BytesEqual([]byte(argT), moxierun.Lit("void")) {
			argT = moxierun.Lit("ptr")
		}
		argV := []byte(e.operand(arg))
		_ = argV
		if sig != nil && sig.Params != nil && i < sig.Params.Len() {
			argT, argV = e.boxConcreteToIfaceParam(sig.Params.At(i).Typ, arg, []byte(argT), []byte(argV))
			pt := []byte(e.llvmType(sig.Params.At(i).Typ))
			_ = pt
			if !moxierun.BytesEqual([]byte(pt), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(pt), moxierun.Lit("ptr")) && int32(len(pt)) != 0 && !moxierun.BytesEqual([]byte(pt), []byte(argT)) && int32(len(pt)) > int32(len(argT)) {
				e.nextReg++
				tmp := moxierun.Concat(moxierun.Lit("%icast"), []byte(irItoa(e.nextReg)))
				_ = tmp
				e.w(moxierun.Lit("  "))
				e.w(tmp)
				e.w(moxierun.Lit(" = alloca "))
				e.w([]byte(pt))
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  store "))
				e.w([]byte(pt))
				e.w(moxierun.Lit(" zeroinitializer, ptr "))
				e.w(tmp)
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  store "))
				e.w([]byte(argT))
				e.w(moxierun.Lit(" "))
				e.w([]byte(argV))
				e.w(moxierun.Lit(", ptr "))
				e.w(tmp)
				e.w(moxierun.Lit("\n"))
				e.nextReg++
				loaded := moxierun.Concat(moxierun.Lit("%icld"), []byte(irItoa(e.nextReg)))
				_ = loaded
				e.w(moxierun.Lit("  "))
				e.w(loaded)
				e.w(moxierun.Lit(" = load "))
				e.w([]byte(pt))
				e.w(moxierun.Lit(", ptr "))
				e.w(tmp)
				e.w(moxierun.Lit("\n"))
				argT = []byte(pt)
				argV = loaded
			}
		}
		if moxierun.BytesEqual([]byte(argT), moxierun.Lit("void")) {
			argT = moxierun.Lit("ptr")
		}
		result.add(invokeArg{typ: []byte(argT), val: []byte(argV)})
	}
	return result
}

func (e *irEmitter) emitInvokeArgs(args []invokeArg) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitInvokeArgs called on nil"))
	}
	for _, a := range args {
		_ = a
		e.w(moxierun.Lit(", "))
		e.w([]byte(a.typ))
		e.w(moxierun.Lit(" "))
		e.w([]byte(a.val))
	}
}

func (e *irEmitter) implCoversIface(impl ifaceImpl, ifaceT *types.TCInterface, methodName []byte) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).implCoversIface called on nil"))
	}
	names, _ := collectIfaceMethodInfo(ifaceT, 0)
	_ = names
	hasError := false
	_ = hasError
	for i := int32(0); i < int32(len(names)); i++ {
		if moxierun.BytesEqual([]byte(names[i]), moxierun.Lit("Error")) {
			hasError = true
		}
	}
	for i := int32(0); i < int32(len(names)); i++ {
		n := []byte(names[i])
		_ = n
		if moxierun.BytesEqual([]byte(n), []byte(methodName)) {
			continue
		}
		if hasError && moxierun.BytesEqual([]byte(n), moxierun.Lit("String")) {
			continue
		}
		if !types.HasMethod(impl.recvType, []byte(n)) {
			return false
		}
	}
	return true
}

func (e *irEmitter) boxConcreteToIfaceParam(paramType types.Type, arg SSAValue, argT []byte, argV []byte) (s []byte, v []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).boxConcreteToIfaceParam called on nil"))
	}
	if paramType == nil || ssaIsNil(arg) || (arg).SSAType() == nil {
		return []byte(argT), []byte(argV)
	}
	if types.AsTCInterface(types.SafeUnderlying(paramType)) == nil {
		return []byte(argT), []byte(argV)
	}
	if types.AsTCInterface(types.SafeUnderlying((arg).SSAType())) != nil {
		return []byte(argT), []byte(argV)
	}
	ity := []byte(e.ifaceType())
	_ = ity
	if !moxierun.BytesEqual([]byte(argT), moxierun.Lit("ptr")) {
		if e.ifaceInlineSize((arg).SSAType()) > 0 {

			argV = []byte(e.emitIfacePack([]byte(argT), []byte(argV), moxierun.Lit("box")))
		} else {

			ipt := []byte(e.intptrType())
			_ = ipt
			sz := []byte(e.nextReg2(moxierun.Lit("boxsz")))
			_ = sz
			e.w(moxierun.Lit("  "))
			e.w([]byte(sz))
			e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
			e.w([]byte(argT))
			e.w(moxierun.Lit(", ptr null, i32 1) to "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit("\n"))
			vp := []byte(e.nextReg2(moxierun.Lit("boxvp")))
			_ = vp
			e.w(moxierun.Lit("  "))
			e.w([]byte(vp))
			e.w(moxierun.Lit(" = call ptr @runtime.alloc("))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(sz))
			e.w(moxierun.Lit(", ptr null, ptr null, ptr null)\n"))
			e.w(moxierun.Lit("  store "))
			e.w([]byte(argT))
			e.w(moxierun.Lit(" "))
			e.w([]byte(argV))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(vp))
			e.w(moxierun.Lit("\n"))
			e.declareRuntime(moxierun.Lit("runtime.alloc"), moxierun.Lit("ptr"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, ptr")))
			argV = []byte(vp)
		}
	}
	typeid := []byte(e.typeIDHash((arg).SSAType()))
	_ = typeid
	e.nextReg++
	t1 := moxierun.Concat(moxierun.Lit("%boxc"), []byte(irItoa(e.nextReg)))
	_ = t1
	e.w(moxierun.Lit("  "))
	e.w(t1)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(ity))
	e.w(moxierun.Lit(" undef, "))
	e.w([]byte(e.intptrType()))
	e.w(moxierun.Lit(" "))
	e.w([]byte(typeid))
	e.w(moxierun.Lit(", 0\n"))
	e.nextReg++
	v = moxierun.Concat(moxierun.Lit("%boxc"), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w([]byte(v))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(ity))
	e.w(moxierun.Lit(" "))
	e.w(t1)
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(argV))
	e.w(moxierun.Lit(", 1\n"))
	return []byte(ity), []byte(v)
}

func (e *irEmitter) emitInvoke(inv *SSAInvoke) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitInvoke called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(inv))))
	_ = reg
	ifaceVal := []byte(e.operand(inv.X))
	_ = ifaceVal
	retSSAType := func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(inv)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()
	_ = retSSAType
	if retSSAType == nil && inv.IfaceType != nil {
		for i := int32(0); i < inv.IfaceType.NumMethods(); i++ {
			m := inv.IfaceType.Method(i)
			_ = m
			if m != nil && moxierun.BytesEqual([]byte(m.Name), []byte(inv.MethodName)) && m.Sig != nil {
				if m.Sig.Results != nil && m.Sig.Results.Len() == 1 {
					retSSAType = m.Sig.Results.At(0).Typ
				} else if m.Sig.Results != nil && m.Sig.Results.Len() > 1 {
					retSSAType = m.Sig.Results.Type()
				}
				break
			}
		}
	}
	retType := []byte(e.llvmType(retSSAType))
	_ = retType
	isVoid := moxierun.BytesEqual([]byte(retType), moxierun.Lit("void"))
	_ = isVoid

	xtype := (inv.X).SSAType()
	_ = xtype
	concretePtr := false
	_ = concretePtr
	if xtype != nil {
		u := types.SafeUnderlying(xtype)
		_ = u
		if u != nil {
			isP := types.AsPointer(u) != nil
			_ = isP
			isI := types.AsTCInterface(u) != nil
			_ = isI
			if isP && !isI {
				concretePtr = true
			}
		}
	}

	tidPtr := []byte(e.nextReg2(moxierun.Lit("tid")))
	_ = tidPtr
	valPtr := []byte(e.nextReg2(moxierun.Lit("vp")))
	_ = valPtr
	if concretePtr {
		e.w(moxierun.Lit("  "))
		e.w([]byte(valPtr))
		e.w(moxierun.Lit(" = bitcast ptr "))
		e.w([]byte(ifaceVal))
		e.w(moxierun.Lit(" to ptr\n"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w([]byte(tidPtr))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = extractvalue "), []byte(e.ifaceType()), moxierun.Lit(" ")}))
		e.w([]byte(ifaceVal))
		e.w(moxierun.Lit(", 0\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(valPtr))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = extractvalue "), []byte(e.ifaceType()), moxierun.Lit(" ")}))
		e.w([]byte(ifaceVal))
		e.w(moxierun.Lit(", 1\n"))
	}

	allImpls := e.findIfaceImpls([]byte(inv.MethodName))
	_ = allImpls

	var ifaceSig *types.Signature
	_ = ifaceSig
	if inv.IfaceType != nil {
		for _, im := range inv.IfaceType.AllMethods {
			_ = im
			if im != nil && moxierun.BytesEqual([]byte(im.Name), []byte(inv.MethodName)) {
				ifaceSig = im.Sig
				break
			}
		}
	}

	nInvokeArgs := int32(int32(len(inv.Args)))
	_ = nInvokeArgs
	var impls implList
	_ = impls
	for _, impl := range allImpls {
		_ = impl
		if impl.fn != nil && impl.fn.Signature != nil {
			if !moxierun.BytesEqual([]byte(e.llvmType(impl.fn.Signature.Results.Type())), []byte(retType)) {
				continue
			}

			implParams := int32(0)
			_ = implParams
			if impl.fn.Signature.Params != nil {
				implParams = int32(impl.fn.Signature.Params.Len())
			}
			if implParams != nInvokeArgs {
				continue
			}
			if ifaceSig != nil && ifaceSig.Params != nil && impl.fn.Signature.Params != nil {
				if int32(ifaceSig.Params.Len()) != implParams {
					continue
				}
				bad := false
				_ = bad
				for pi := int32(0); pi < implParams; pi++ {
					if !moxierun.BytesEqual([]byte(e.llvmType(ifaceSig.Params.At(pi).Typ)), []byte(e.llvmType(impl.fn.Signature.Params.At(pi).Typ))) {
						bad = true
						break
					}
				}
				if bad {
					continue
				}
			}
		} else if impl.extSig != nil {
			implParams := int32(0)
			_ = implParams
			if impl.extSig.Params != nil {
				implParams = int32(impl.extSig.Params.Len())
			}
			if implParams != nInvokeArgs {
				continue
			}
			if !moxierun.BytesEqual([]byte(e.llvmType(impl.extSig.Results.Type())), []byte(retType)) {
				continue
			}
			if ifaceSig != nil && ifaceSig.Params != nil && impl.extSig.Params != nil {
				if int32(ifaceSig.Params.Len()) != implParams {
					continue
				}
				badExt := false
				_ = badExt
				for pi := int32(0); pi < implParams; pi++ {
					if !moxierun.BytesEqual([]byte(e.llvmType(ifaceSig.Params.At(pi).Typ)), []byte(e.llvmType(impl.extSig.Params.At(pi).Typ))) {
						badExt = true
						break
					}
				}
				if badExt {
					continue
				}
			}
		}

		if inv.IfaceType != nil && !e.implCoversIface(impl, inv.IfaceType, []byte(inv.MethodName)) {
			continue
		}
		impls.add(impl)
	}
	for _, impl := range impls {
		_ = impl
		e.declareExtInvoke(impl, inv)
	}

	forceChain := int32(len(impls)) == 1 && impls[0].embedIface
	_ = forceChain
	mergeLabel := []byte(e.emitIfaceChain(inv, impls, []byte(tidPtr), []byte(valPtr), []byte(retType), isVoid, []byte(reg), forceChain, false))
	_ = mergeLabel
	if int32(len(mergeLabel)) != 0 {
		if blk := e.currentEmitBlock; blk != nil {
			e.blockExitLabel.set(blk.Index, moxierun.Concat(moxierun.Lit("%"), []byte(mergeLabel)))
		}
	}
}

func (e *irEmitter) emitIfaceChain(inv *SSAInvoke, impls []ifaceImpl, tidPtr []byte, valPtr []byte, retType []byte, isVoid bool, reg []byte, forceChain bool, nested bool) (mergeLabel []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitIfaceChain called on nil"))
	}

	if int32(len(impls)) == 0 {
		e.w(moxierun.Lit("  ; invoke: no implementations for "))
		e.w([]byte(inv.MethodName))
		e.w(moxierun.Lit("\n"))
		if !isVoid {
			e.nextReg++
			zp := moxierun.Concat(moxierun.Lit("%zp"), []byte(irItoa(e.nextReg)))
			_ = zp
			e.w(moxierun.Lit("  "))
			e.w(zp)
			e.w(moxierun.Lit(" = alloca "))
			e.w([]byte(retType))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  store "))
			e.w([]byte(retType))
			e.w(moxierun.Lit(" zeroinitializer, ptr "))
			e.w(zp)
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = load "))
			e.w([]byte(retType))
			e.w(moxierun.Lit(", ptr "))
			e.w(zp)
			e.w(moxierun.Lit("\n"))
		}
		return moxierun.Lit("")
	}

	if int32(len(impls)) == 1 && !forceChain {
		impl := impls[0]
		_ = impl
		callRecv := []byte(e.materializeIfaceValue(impl.recvType, []byte(valPtr)))
		_ = callRecv
		if impl.embedType != nil {
			callRecv = []byte(e.emitEmbedChainGEP(impl, []byte(callRecv)))
		}

		recvLLVM := moxierun.Lit("ptr")
		_ = recvLLVM
		recv := []byte(callRecv)
		_ = recv
		if int32(len(impl.extSymbol)) != 0 {
			e.emitExtInvokeCall([]byte(reg), []byte(retType), []byte(e.implFuncSym(impl)), recvLLVM, []byte(recv), inv, isVoid, impl)
		} else {
			prepArgs := e.prepareInvokeArgs(inv, impl)
			_ = prepArgs
			prefix := moxierun.Lit("  ")
			_ = prefix
			if !isVoid {
				prefix = moxierun.ConcatN([][]byte{[]byte(prefix), []byte(reg), moxierun.Lit(" = ")})
			}
			e.w(moxierun.ConcatN([][]byte{[]byte(prefix), moxierun.Lit("call "), []byte(retType), moxierun.Lit(" ")}))
			e.w([]byte(e.implFuncSym(impl)))
			e.w(moxierun.Lit("("))
			e.w(recvLLVM)
			e.w(moxierun.Lit(" "))
			e.w([]byte(recv))
			e.emitInvokeArgs(prepArgs)
			e.w(moxierun.Lit(", ptr null)\n"))
		}
		return moxierun.Lit("")
	}

	if !nested && e.deferCheckpointOn && int32(len(e.deferFrame)) != 0 {
		e.emitCallCheckpoint()
	}
	prevNoCheckpoint := e.noCheckpoint
	_ = prevNoCheckpoint
	e.noCheckpoint = true

	baseID := e.nextReg
	_ = baseID
	mergeLabel = moxierun.Concat(moxierun.Lit("invoke.merge"), []byte(irItoa(baseID)))
	var checkLabels strlist
	_ = checkLabels
	var caseLabels strlist
	_ = caseLabels
	var callRegs strlist
	_ = callRegs
	var phiLabels strlist
	_ = phiLabels
	for __moxie_i := range impls {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		checkLabels.add(moxierun.ConcatN([][]byte{moxierun.Lit("invoke.check"), []byte(irItoa(baseID)), moxierun.Lit("."), []byte(irItoa(i))}))
		caseLabels.add(moxierun.ConcatN([][]byte{moxierun.Lit("invoke.case"), []byte(irItoa(baseID)), moxierun.Lit("."), []byte(irItoa(i))}))
		phiLabels.add([]byte(caseLabels[int32(len(caseLabels))-1]))
		if !isVoid {
			callRegs.add([]byte(e.nextReg2(moxierun.Lit("cr"))))
		}
	}
	defaultLabel := moxierun.Concat(moxierun.Lit("invoke.default"), []byte(irItoa(baseID)))
	_ = defaultLabel

	e.w(moxierun.Lit("  br label %"))
	e.w([]byte(checkLabels[0]))
	e.w(moxierun.Lit("\n"))

	for __moxie_i, impl := range impls {
		_ = __moxie_i
		_ = impl
		var i int32 = int32(__moxie_i)
		_ = i
		nextCheck := defaultLabel
		_ = nextCheck
		if i < int32(len(impls))-1 {
			nextCheck = []byte(checkLabels[i+1])
		}
		e.w([]byte(checkLabels[i]))
		e.w(moxierun.Lit(":\n"))
		tidGlobal := []byte(e.implTypeID(impl))
		_ = tidGlobal
		cmpReg := []byte(e.nextReg2(moxierun.Lit("cmp")))
		_ = cmpReg
		e.w(moxierun.Lit("  "))
		e.w([]byte(cmpReg))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = icmp eq "), []byte(e.intptrType()), moxierun.Lit(" ")}))
		e.w([]byte(tidPtr))
		e.w(moxierun.Lit(", "))
		e.w([]byte(tidGlobal))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  br i1 "))
		e.w([]byte(cmpReg))
		e.w(moxierun.Lit(", label %"))
		e.w([]byte(caseLabels[i]))
		e.w(moxierun.Lit(", label %"))
		e.w(nextCheck)
		e.w(moxierun.Lit("\n"))

		e.w([]byte(caseLabels[i]))
		e.w(moxierun.Lit(":\n"))

		callRecv := []byte(e.materializeIfaceValue(impl.recvType, []byte(valPtr)))
		_ = callRecv
		if impl.embedType != nil {
			callRecv = []byte(e.emitEmbedChainGEP(impl, []byte(callRecv)))
		}
		recvLLVM := moxierun.Lit("ptr")
		_ = recvLLVM
		recv := []byte(callRecv)
		_ = recv
		if impl.embedIface {

			e.nextReg++
			iv := moxierun.Concat(moxierun.Lit("%eiv"), []byte(irItoa(e.nextReg)))
			_ = iv
			e.w(moxierun.Lit("  "))
			e.w(iv)
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = load "), []byte(e.ifaceType()), moxierun.Lit(", ptr ")}))
			e.w([]byte(recv))
			e.w(moxierun.Lit("\n"))
			e.nextReg++
			itid := moxierun.Concat(moxierun.Lit("%eit"), []byte(irItoa(e.nextReg)))
			_ = itid
			e.w(moxierun.Lit("  "))
			e.w(itid)
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = extractvalue "), []byte(e.ifaceType()), moxierun.Lit(" ")}))
			e.w(iv)
			e.w(moxierun.Lit(", 0\n"))
			e.nextReg++
			ivp := moxierun.Concat(moxierun.Lit("%eip"), []byte(irItoa(e.nextReg)))
			_ = ivp
			e.w(moxierun.Lit("  "))
			e.w(ivp)
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = extractvalue "), []byte(e.ifaceType()), moxierun.Lit(" ")}))
			e.w(iv)
			e.w(moxierun.Lit(", 1\n"))
			creg := moxierun.Lit("")
			_ = creg
			if !isVoid {
				creg = []byte(callRegs[i])
			}
			sub := []byte(e.emitIfaceChain(inv, e.innerIfaceImpls(impls, impl), itid, ivp, []byte(retType), isVoid, creg, true, true))
			_ = sub
			if int32(len(sub)) != 0 {
				phiLabels[i] = sub
			}
		} else if int32(len(impl.extSymbol)) != 0 && !impl.strong {

			nullCheck := []byte(e.nextReg2(moxierun.Lit("nc")))
			_ = nullCheck
			e.w(moxierun.Lit("  "))
			e.w([]byte(nullCheck))
			e.w(moxierun.Lit(" = icmp ne ptr "))
			e.w([]byte(e.implFuncSym(impl)))
			e.w(moxierun.Lit(", null\n"))
			callLabel := moxierun.ConcatN([][]byte{moxierun.Lit("invoke.call"), []byte(irItoa(baseID)), moxierun.Lit("."), []byte(irItoa(i))})
			_ = callLabel
			nextCheck2 := defaultLabel
			_ = nextCheck2
			if i < int32(len(impls))-1 {
				nextCheck2 = []byte(checkLabels[i+1])
			}
			e.w(moxierun.Lit("  br i1 "))
			e.w([]byte(nullCheck))
			e.w(moxierun.Lit(", label %"))
			e.w(callLabel)
			e.w(moxierun.Lit(", label %"))
			e.w(nextCheck2)
			e.w(moxierun.Lit("\n"))
			e.w(callLabel)
			e.w(moxierun.Lit(":\n"))
			phiLabels[i] = callLabel
			creg := moxierun.Lit("")
			_ = creg
			if !isVoid {
				creg = []byte(callRegs[i])
			}
			e.emitExtInvokeCall(creg, []byte(retType), []byte(e.implFuncSym(impl)), recvLLVM, []byte(recv), inv, isVoid, impl)
		} else {
			prepArgs := e.prepareInvokeArgs(inv, impl)
			_ = prepArgs
			prefix := moxierun.Lit("  ")
			_ = prefix
			if !isVoid {
				prefix = moxierun.ConcatN([][]byte{[]byte(prefix), []byte(callRegs[i]), moxierun.Lit(" = ")})
			}
			e.w(moxierun.ConcatN([][]byte{[]byte(prefix), moxierun.Lit("call "), []byte(retType), moxierun.Lit(" ")}))
			e.w([]byte(e.implFuncSym(impl)))
			e.w(moxierun.Lit("("))
			e.w(recvLLVM)
			e.w(moxierun.Lit(" "))
			e.w([]byte(recv))
			e.emitInvokeArgs(prepArgs)
			e.w(moxierun.Lit(", ptr null)\n"))
		}
		e.w(moxierun.Lit("  br label %"))
		e.w([]byte(mergeLabel))
		e.w(moxierun.Lit("\n"))
	}

	e.w(defaultLabel)
	e.w(moxierun.Lit(":\n"))

	{
		sty := []byte(e.sliceType())
		_ = sty

		msg := moxierun.ConcatN([][]byte{moxierun.Lit("interface dispatch: no impl for "), []byte(inv.MethodName), moxierun.Lit(" ("), []byte(irItoa(int32(int32(len(impls))))), moxierun.Lit(" impl(s), none matches)")})
		_ = msg
		idx := e.addStringConst(msg)
		_ = idx
		ipt := []byte(e.intptrType())
		_ = ipt
		slen := []byte(irItoa64(int64(int32(len(msg)))))
		_ = slen
		e.w(moxierun.Lit("  call void @runtime._panicstr("))
		e.w([]byte(sty))
		e.w(moxierun.Lit(" { ptr "))
		e.w([]byte(e.strConstGlobal(idx)))
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(slen))
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(slen))
		e.w(moxierun.Lit(" }, ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime._panicstr"), moxierun.Lit("void"), []byte(sty))
	}
	e.w(moxierun.Lit("  unreachable\n"))

	e.w([]byte(mergeLabel))
	e.w(moxierun.Lit(":\n"))
	if !isVoid {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = phi "))
		e.w([]byte(retType))
		e.w(moxierun.Lit(" "))
		for __moxie_i := range impls {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			if i > 0 {
				e.w(moxierun.Lit(", "))
			}
			e.w(moxierun.Lit("[ "))
			e.w([]byte(callRegs[i]))
			e.w(moxierun.Lit(", %"))
			e.w([]byte(phiLabels[i]))
			e.w(moxierun.Lit(" ]"))
		}
		e.w(moxierun.Lit("\n"))
	}
	e.noCheckpoint = prevNoCheckpoint
	return []byte(mergeLabel)
}

func (e *irEmitter) emitTypeAssert(t *SSATypeAssert) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitTypeAssert called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(t))))
	_ = reg
	val := []byte(e.operand(t.X))
	_ = val
	if t.AssertedType == nil {
		if t.CommaOk {
			tupType := moxierun.Lit("{ptr, i1}")
			_ = tupType
			e.nextReg++
			tmp := moxierun.Concat(moxierun.Lit("%tas"), []byte(irItoa(e.nextReg)))
			_ = tmp
			e.w(moxierun.Lit("  "))
			e.w(tmp)
			e.w(moxierun.Lit(" = alloca "))
			e.w(tupType)
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  store "))
			e.w(tupType)
			e.w(moxierun.Lit(" zeroinitializer, ptr "))
			e.w(tmp)
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = load "))
			e.w(tupType)
			e.w(moxierun.Lit(", ptr "))
			e.w(tmp)
			e.w(moxierun.Lit("\n"))
		} else {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = inttoptr "), []byte(e.intptrType()), moxierun.Lit(" 0 to ptr\n")}))
		}
		return
	}
	assertedType := []byte(e.llvmType(t.AssertedType))
	_ = assertedType
	voidAssert := moxierun.BytesEqual([]byte(assertedType), moxierun.Lit("void"))
	_ = voidAssert
	if voidAssert {
		assertedType = moxierun.Lit("ptr")
	}
	var xType types.Type
	_ = xType
	if !ssaIsNil(t.X) {
		xType = (t.X).SSAType()
	}
	if xType == nil {
		if t.CommaOk && int32(len(assertedType)) > 0 {
			tupType := moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(assertedType), moxierun.Lit(", i1}")})
			_ = tupType
			e.nextReg++
			tmp := moxierun.Concat(moxierun.Lit("%tas"), []byte(irItoa(e.nextReg)))
			_ = tmp
			e.w(moxierun.Lit("  "))
			e.w(tmp)
			e.w(moxierun.Lit(" = alloca "))
			e.w(tupType)
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  store "))
			e.w(tupType)
			e.w(moxierun.Lit(" zeroinitializer, ptr "))
			e.w(tmp)
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = load "))
			e.w(tupType)
			e.w(moxierun.Lit(", ptr "))
			e.w(tmp)
			e.w(moxierun.Lit("\n"))
		} else if !t.CommaOk {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = inttoptr "), []byte(e.intptrType()), moxierun.Lit(" 0 to ptr\n")}))
		} else {
			e.w(moxierun.Lit("  ; skipped nil X type (commaok)\n"))
		}
		return
	}
	inputType := []byte(e.llvmType(xType))
	_ = inputType
	if at, ok := e.allocTypes.get(t.X); ok {
		inputType = []byte(at)
	}
	var valPtr, typePtr []byte
	_ = valPtr
	_ = typePtr
	if moxierun.BytesEqual([]byte(inputType), moxierun.Lit("ptr")) {
		valPtr = []byte(val)
		typePtr = moxierun.Lit("null")
	} else {
		valPtr = []byte(e.nextReg2(moxierun.Lit("ta")))
		e.w(moxierun.Lit("  "))
		e.w([]byte(valPtr))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = extractvalue "), []byte(e.ifaceType()), moxierun.Lit(" ")}))
		e.w([]byte(val))
		e.w(moxierun.Lit(", 1\n"))
		typePtr = []byte(e.nextReg2(moxierun.Lit("ta")))
		e.w(moxierun.Lit("  "))
		e.w([]byte(typePtr))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = extractvalue "), []byte(e.ifaceType()), moxierun.Lit(" ")}))
		e.w([]byte(val))
		e.w(moxierun.Lit(", 0\n"))
	}

	var ifaceT *types.TCInterface
	_ = ifaceT
	if it := types.AsTCInterface(types.SafeUnderlying(t.AssertedType)); it != nil && (moxierun.BytesEqual([]byte(assertedType), []byte(e.ifaceType()))) {
		ifaceT = it
	}
	isIfaceAssert := ifaceT != nil
	_ = isIfaceAssert
	if t.CommaOk {
		var ok []byte
		_ = ok
		if isIfaceAssert && !moxierun.BytesEqual([]byte(typePtr), moxierun.Lit("null")) {
			ok = []byte(e.emitIfaceAssertOK(ifaceT, []byte(typePtr)))
		} else if isIfaceAssert {

			ok = []byte(e.nextReg2(moxierun.Lit("ta")))
			e.w(moxierun.Lit("  "))
			e.w([]byte(ok))
			e.w(moxierun.Lit(" = icmp ne ptr "))
			e.w([]byte(valPtr))
			e.w(moxierun.Lit(", null\n"))
		} else {
			tidGlobal := []byte(e.typeIDHash(t.AssertedType))
			_ = tidGlobal
			ok = []byte(e.nextReg2(moxierun.Lit("ta")))
			tp := []byte(typePtr)
			_ = tp
			if moxierun.BytesEqual([]byte(tp), moxierun.Lit("null")) {
				tp = moxierun.Lit("0")
			}
			e.w(moxierun.Lit("  "))
			e.w([]byte(ok))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = icmp eq "), []byte(e.intptrType()), moxierun.Lit(" ")}))
			e.w([]byte(tp))
			e.w(moxierun.Lit(", "))
			e.w([]byte(tidGlobal))
			e.w(moxierun.Lit("\n"))
		}

		var loaded []byte
		_ = loaded
		if isIfaceAssert {

			tidOut := []byte(typePtr)
			_ = tidOut
			if moxierun.BytesEqual([]byte(typePtr), moxierun.Lit("null")) {
				tidOut = moxierun.Lit("0")
				if (t.X).SSAType() != nil {
					tidOut = []byte(e.typeIDHash((t.X).SSAType()))
				}
			}
			selTid := []byte(e.nextReg2(moxierun.Lit("ta")))
			_ = selTid
			ipt := []byte(e.intptrType())
			_ = ipt
			e.w(moxierun.Lit("  "))
			e.w([]byte(selTid))
			e.w(moxierun.Lit(" = select i1 "))
			e.w([]byte(ok))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" ")}))
			e.w([]byte(tidOut))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" 0\n")}))
			selPtr := []byte(e.nextReg2(moxierun.Lit("ta")))
			_ = selPtr
			e.w(moxierun.Lit("  "))
			e.w([]byte(selPtr))
			e.w(moxierun.Lit(" = select i1 "))
			e.w([]byte(ok))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(valPtr))
			e.w(moxierun.Lit(", ptr null\n"))
			agg0 := []byte(e.nextReg2(moxierun.Lit("ta")))
			_ = agg0
			e.w(moxierun.Lit("  "))
			e.w([]byte(agg0))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = insertvalue "), []byte(e.ifaceType()), moxierun.Lit(" undef, "), []byte(e.intptrType()), moxierun.Lit(" ")}))
			e.w([]byte(selTid))
			e.w(moxierun.Lit(", 0\n"))
			loaded = []byte(e.nextReg2(moxierun.Lit("ta")))
			e.w(moxierun.Lit("  "))
			e.w([]byte(loaded))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = insertvalue "), []byte(e.ifaceType()), moxierun.Lit(" ")}))
			e.w([]byte(agg0))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(selPtr))
			e.w(moxierun.Lit(", 1\n"))
		} else if moxierun.BytesEqual([]byte(assertedType), moxierun.Lit("ptr")) {
			loaded = []byte(e.nextReg2(moxierun.Lit("ta")))
			e.w(moxierun.Lit("  "))
			e.w([]byte(loaded))
			e.w(moxierun.Lit(" = select i1 "))
			e.w([]byte(ok))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(valPtr))
			e.w(moxierun.Lit(", ptr null\n"))
		} else if e.isScalarType([]byte(assertedType)) {

			extracted := []byte(e.extractScalarFromIface([]byte(valPtr), []byte(assertedType)))
			_ = extracted
			zero := moxierun.Lit("0")
			_ = zero
			if moxierun.BytesEqual([]byte(assertedType), moxierun.Lit("float")) || moxierun.BytesEqual([]byte(assertedType), moxierun.Lit("double")) {
				zero = moxierun.Lit("0.000000e+00")
			}
			loaded = []byte(e.nextReg2(moxierun.Lit("ta")))
			e.w(moxierun.Lit("  "))
			e.w([]byte(loaded))
			e.w(moxierun.Lit(" = select i1 "))
			e.w([]byte(ok))
			e.w(moxierun.Lit(", "))
			e.w([]byte(assertedType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(extracted))
			e.w(moxierun.Lit(", "))
			e.w([]byte(assertedType))
			e.w(moxierun.Lit(" "))
			e.w(zero)
			e.w(moxierun.Lit("\n"))
		} else if e.ifaceInlineSize(t.AssertedType) > 0 {

			extracted := []byte(e.emitIfaceUnpack([]byte(assertedType), []byte(valPtr), moxierun.Lit("ta")))
			_ = extracted
			loaded = []byte(e.nextReg2(moxierun.Lit("ta")))
			e.w(moxierun.Lit("  "))
			e.w([]byte(loaded))
			e.w(moxierun.Lit(" = select i1 "))
			e.w([]byte(ok))
			e.w(moxierun.Lit(", "))
			e.w([]byte(assertedType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(extracted))
			e.w(moxierun.Lit(", "))
			e.w([]byte(assertedType))
			e.w(moxierun.Lit(" zeroinitializer\n"))
		} else {
			nonnull0 := []byte(e.nextReg2(moxierun.Lit("ta")))
			_ = nonnull0
			e.w(moxierun.Lit("  "))
			e.w([]byte(nonnull0))
			e.w(moxierun.Lit(" = icmp ne ptr "))
			e.w([]byte(valPtr))
			e.w(moxierun.Lit(", null\n"))
			nonnull := []byte(e.nextReg2(moxierun.Lit("ta")))
			_ = nonnull
			e.w(moxierun.Lit("  "))
			e.w([]byte(nonnull))
			e.w(moxierun.Lit(" = and i1 "))
			e.w([]byte(ok))
			e.w(moxierun.Lit(", "))
			e.w([]byte(nonnull0))
			e.w(moxierun.Lit("\n"))
			e.nextReg++
			safeLabel := moxierun.Concat(moxierun.Lit("ta.safe"), []byte(irItoa(e.nextReg)))
			_ = safeLabel
			e.nextReg++
			zeroLabel := moxierun.Concat(moxierun.Lit("ta.zero"), []byte(irItoa(e.nextReg)))
			_ = zeroLabel
			e.nextReg++
			mergeLabel := moxierun.Concat(moxierun.Lit("ta.merge"), []byte(irItoa(e.nextReg)))
			_ = mergeLabel
			e.w(moxierun.Lit("  br i1 "))
			e.w([]byte(nonnull))
			e.w(moxierun.Lit(", label %"))
			e.w(safeLabel)
			e.w(moxierun.Lit(", label %"))
			e.w(zeroLabel)
			e.w(moxierun.Lit("\n"))
			e.w(safeLabel)
			e.w(moxierun.Lit(":\n"))
			realLoad := []byte(e.nextReg2(moxierun.Lit("ta")))
			_ = realLoad
			e.w(moxierun.Lit("  "))
			e.w([]byte(realLoad))
			e.w(moxierun.Lit(" = load "))
			e.w([]byte(assertedType))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(valPtr))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  br label %"))
			e.w(mergeLabel)
			e.w(moxierun.Lit("\n"))
			e.w(zeroLabel)
			e.w(moxierun.Lit(":\n"))
			e.w(moxierun.Lit("  br label %"))
			e.w(mergeLabel)
			e.w(moxierun.Lit("\n"))
			e.w(mergeLabel)
			e.w(moxierun.Lit(":\n"))
			loaded = []byte(e.nextReg2(moxierun.Lit("ta")))
			e.w(moxierun.Lit("  "))
			e.w([]byte(loaded))
			e.w(moxierun.Lit(" = phi "))
			e.w([]byte(assertedType))
			e.w(moxierun.Lit(" [ "))
			e.w([]byte(realLoad))
			e.w(moxierun.Lit(", %"))
			e.w(safeLabel)
			e.w(moxierun.Lit(" ], [ zeroinitializer, %"))
			e.w(zeroLabel)
			e.w(moxierun.Lit(" ]\n"))
			if blk := e.currentEmitBlock; blk != nil {
				e.blockExitLabel.set(blk.Index, moxierun.Concat(moxierun.Lit("%"), []byte(mergeLabel)))
			}
		}
		tupType := moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(assertedType), moxierun.Lit(", i1}")})
		_ = tupType
		t1 := []byte(e.nextReg2(moxierun.Lit("ta")))
		_ = t1
		e.w(moxierun.Lit("  "))
		e.w([]byte(t1))
		e.w(moxierun.Lit(" = insertvalue "))
		e.w(tupType)
		e.w(moxierun.Lit(" undef, "))
		e.w([]byte(assertedType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(loaded))
		e.w(moxierun.Lit(", 0\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = insertvalue "))
		e.w(tupType)
		e.w(moxierun.Lit(" "))
		e.w([]byte(t1))
		e.w(moxierun.Lit(", i1 "))
		e.w([]byte(ok))
		e.w(moxierun.Lit(", 1\n"))
		if voidAssert {
			e.allocTypes.set(ssaMake(unsafe.Pointer(t)), tupType)
		}
	} else {

		if !moxierun.BytesEqual([]byte(typePtr), moxierun.Lit("null")) {
			var ok []byte
			_ = ok
			if isIfaceAssert {
				ok = []byte(e.emitIfaceAssertOK(ifaceT, []byte(typePtr)))
			} else {
				tidGlobal := []byte(e.typeIDHash(t.AssertedType))
				_ = tidGlobal
				ok = []byte(e.nextReg2(moxierun.Lit("ta")))
				e.w(moxierun.Lit("  "))
				e.w([]byte(ok))
				e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = icmp eq "), []byte(e.intptrType()), moxierun.Lit(" ")}))
				e.w([]byte(typePtr))
				e.w(moxierun.Lit(", "))
				e.w([]byte(tidGlobal))
				e.w(moxierun.Lit("\n"))
			}
			e.nextReg++
			goodLabel := moxierun.Concat(moxierun.Lit("ta.good"), []byte(irItoa(e.nextReg)))
			_ = goodLabel
			e.nextReg++
			badLabel := moxierun.Concat(moxierun.Lit("ta.bad"), []byte(irItoa(e.nextReg)))
			_ = badLabel
			e.w(moxierun.Lit("  br i1 "))
			e.w([]byte(ok))
			e.w(moxierun.Lit(", label %"))
			e.w(goodLabel)
			e.w(moxierun.Lit(", label %"))
			e.w(badLabel)
			e.w(moxierun.Lit("\n"))
			e.w(badLabel)
			e.w(moxierun.Lit(":\n"))
			sty := []byte(e.sliceType())
			_ = sty
			msg := moxierun.Lit("type assertion failed")
			_ = msg
			idx := e.addStringConst(msg)
			_ = idx
			ipt := []byte(e.intptrType())
			_ = ipt
			slen := []byte(irItoa64(int64(int32(len(msg)))))
			_ = slen
			e.w(moxierun.Lit("  call void @runtime._panicstr("))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" { ptr "))
			e.w([]byte(e.strConstGlobal(idx)))
			e.w(moxierun.Lit(", "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(slen))
			e.w(moxierun.Lit(", "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(slen))
			e.w(moxierun.Lit(" }, ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime._panicstr"), moxierun.Lit("void"), []byte(sty))
			e.w(moxierun.Lit("  unreachable\n"))
			e.w(goodLabel)
			e.w(moxierun.Lit(":\n"))
			if blk := e.currentEmitBlock; blk != nil {
				e.blockExitLabel.set(blk.Index, moxierun.Concat(moxierun.Lit("%"), []byte(goodLabel)))
			}
		}
		if isIfaceAssert {
			tidOut := []byte(typePtr)
			_ = tidOut
			if moxierun.BytesEqual([]byte(typePtr), moxierun.Lit("null")) {
				tidOut = moxierun.Lit("0")
				if (t.X).SSAType() != nil {
					tidOut = []byte(e.typeIDHash((t.X).SSAType()))
				}
			}
			agg0 := []byte(e.nextReg2(moxierun.Lit("ta")))
			_ = agg0
			e.w(moxierun.Lit("  "))
			e.w([]byte(agg0))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = insertvalue "), []byte(e.ifaceType()), moxierun.Lit(" undef, "), []byte(e.intptrType()), moxierun.Lit(" ")}))
			e.w([]byte(tidOut))
			e.w(moxierun.Lit(", 0\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = insertvalue "), []byte(e.ifaceType()), moxierun.Lit(" ")}))
			e.w([]byte(agg0))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(valPtr))
			e.w(moxierun.Lit(", 1\n"))
		} else if moxierun.BytesEqual([]byte(assertedType), moxierun.Lit("ptr")) {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = select i1 true, ptr "))
			e.w([]byte(valPtr))
			e.w(moxierun.Lit(", ptr null\n"))
		} else if e.isScalarType([]byte(assertedType)) {
			extracted := []byte(e.extractScalarFromIface([]byte(valPtr), []byte(assertedType)))
			_ = extracted
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = add "))
			e.w([]byte(assertedType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(extracted))
			e.w(moxierun.Lit(", 0\n"))
		} else if e.ifaceInlineSize(t.AssertedType) > 0 {

			extracted := []byte(e.emitIfaceUnpack([]byte(assertedType), []byte(valPtr), moxierun.Lit("ta")))
			_ = extracted
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = select i1 true, "))
			e.w([]byte(assertedType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(extracted))
			e.w(moxierun.Lit(", "))
			e.w([]byte(assertedType))
			e.w(moxierun.Lit(" zeroinitializer\n"))
		} else {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = load "))
			e.w([]byte(assertedType))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(valPtr))
			e.w(moxierun.Lit("\n"))
		}
		if voidAssert {
			e.allocTypes.set(ssaMake(unsafe.Pointer(t)), []byte(assertedType))
		}
	}
}

func (e *irEmitter) extractScalarFromIface(valPtr []byte, assertedType []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).extractScalarFromIface called on nil"))
	}

	w := e.ifaceInlineWidth([]byte(assertedType))
	_ = w
	if w <= 0 || w > e.intBits([]byte(e.intptrType())) {
		loaded := []byte(e.nextReg2(moxierun.Lit("ta")))
		_ = loaded
		e.w(moxierun.Lit("  "))
		e.w([]byte(loaded))
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(assertedType))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(valPtr))
		e.w(moxierun.Lit("\n"))
		return []byte(loaded)
	}
	return []byte(e.emitInlineFromPtr([]byte(assertedType), []byte(valPtr), moxierun.Lit("ta")))
}

//mxtogo:generated stringer
func (v ifaceImpl) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v invokeArg) String() string {
	return string(moxierun.Render(v))
}
