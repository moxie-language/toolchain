package main

import (
	"moxieout/moxielang.dev/pkg/mxsrc"
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"unsafe"
)

func (e *irEmitter) chanPanicStr() (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).chanPanicStr called on nil"))
	}
	msg := moxierun.Lit("channels not implemented")
	_ = msg
	idx := e.addStringConst(msg)
	_ = idx
	ipt := []byte(e.intptrType())
	_ = ipt
	slen := []byte(irItoa64(int64(int32(len(msg)))))
	_ = slen
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("{ ptr "), []byte(e.strConstGlobal(idx)), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" "), []byte(slen), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" "), []byte(slen), moxierun.Lit(" }")}))
}

func (e *irEmitter) chanElemType(chanType types.Type) (elemT []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).chanElemType called on nil"))
	}
	if elem := ssaChanElemType(chanType); elem != nil {
		et := []byte(e.llvmType(elem))
		_ = et
		if !moxierun.BytesEqual([]byte(et), moxierun.Lit("void")) && int32(len(et)) != 0 {
			return []byte(et)
		}
	}
	return moxierun.Lit("i8")
}

func (e *irEmitter) chanElemTType(chanType types.Type) (t types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).chanElemTType called on nil"))
	}
	return ssaChanElemType(chanType)
}

func (e *irEmitter) codecIface() (t *types.TCInterface) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).codecIface called on nil"))
	}
	for rsi := int32(0); rsi < cctx.universe.Registry.Rows(); rsi++ {
		if cctx.universe.Registry.DeadAt(rsi) {
			continue
		}
		pkg := cctx.universe.Registry.RowAt(rsi)
		_ = pkg
		if pkg == nil || pkg.Scope == nil {
			continue
		}
		obj := pkg.Scope.Lookup(moxierun.Lit("Codec"))
		_ = obj
		if obj == nil {
			continue
		}
		ot := types.ObjectType(obj)
		_ = ot
		if iface := types.AsTCInterface(ot); iface != nil {
			return iface
		}
		if named := types.AsNamed(ot); named != nil {
			if iface := types.AsTCInterface(types.SafeUnderlying(named.Type())); iface != nil {
				return iface
			}
		}
	}
	return e.synthCodecIface()
}

func (e *irEmitter) synthCodecIface() (iface *types.TCInterface) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).synthCodecIface called on nil"))
	}
	ioPkg := cctx.universe.LookupByName(moxierun.Lit("io"))
	_ = ioPkg
	if ioPkg == nil || ioPkg.Scope == nil {
		return nil
	}
	wObj := ioPkg.Scope.Lookup(moxierun.Lit("Writer"))
	_ = wObj
	rObj := ioPkg.Scope.Lookup(moxierun.Lit("Reader"))
	_ = rObj
	if wObj == nil || rObj == nil || cctx.universe.Error == nil {
		return nil
	}
	wT := types.ObjectType(wObj)
	_ = wT
	rT := types.ObjectType(rObj)
	_ = rT
	errT := types.ObjectType(cctx.universe.Error.Object())
	_ = errT
	if wT == nil || rT == nil || errT == nil {
		return nil
	}
	encSig := types.NewSignature(nil,
		types.NewTuple(types.NewTCVar(nil, moxierun.Lit("w"), wT)),
		types.NewTuple(types.NewTCVar(nil, moxierun.Lit(""), errT)), false)
	_ = encSig
	decSig := types.NewSignature(nil,
		types.NewTuple(types.NewTCVar(nil, moxierun.Lit("r"), rT)),
		types.NewTuple(types.NewTCVar(nil, moxierun.Lit(""), errT)), false)
	_ = decSig
	methods := make(ifaceMethodList, 0, 2)
	_ = methods
	methods.add(types.NewTCIfaceMethod(moxierun.Lit("EncodeTo"), encSig))
	methods.add(types.NewTCIfaceMethod(moxierun.Lit("DecodeFrom"), decSig))
	iface = types.NewTCInterface(methods, nil)
	iface.Complete()
	return iface
}

func (e *irEmitter) elemImplementsCodec(t types.Type) (implements bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).elemImplementsCodec called on nil"))
	}
	if ch := types.AsTCChan(types.SafeUnderlying(t)); ch != nil {
		t = ch.Elem
	}
	codec := e.codecIface()
	_ = codec
	if codec == nil {
		return false
	}
	if types.Implements(t, codec) {
		return true
	}
	return types.Implements(func() types.Type {
		__moxie_recv := types.NewPointer(t)
		_ = __moxie_recv
		return __moxie_recv.Type()
	}(), codec)
}

func (e *irEmitter) emitCodecIface(elemType types.Type, valPtr []byte) (reg []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitCodecIface called on nil"))
	}
	ity := []byte(e.ifaceType())
	_ = ity
	typeid := []byte(e.typeIDHash(func() types.Type {
		__moxie_recv := types.NewPointer(elemType)
		_ = __moxie_recv
		return __moxie_recv.Type()
	}()))
	_ = typeid
	e.nextReg++
	t1 := moxierun.Concat(moxierun.Lit("%codec"), []byte(irItoa(e.nextReg)))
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
	reg = moxierun.Concat(moxierun.Lit("%codec"), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(ity))
	e.w(moxierun.Lit(" "))
	e.w(t1)
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(valPtr))
	e.w(moxierun.Lit(", 1\n"))
	return []byte(reg)
}

func (e *irEmitter) emitChanRecv(u *SSAUnOp) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitChanRecv called on nil"))
	}
	elemT := chanElemType((u.X).SSAType())
	_ = elemT
	if !elemNeedsReloc(elemT) {
		e.emitExtentChanRecv(u)
		return
	}
	if e.elemImplementsCodec((u.X).SSAType()) {
		e.emitCodecChanRecv(u)
		return
	}
	e.emitStructuralChanRecv(u)
}

func (e *irEmitter) emitExtentChanRecv(u *SSAUnOp) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitExtentChanRecv called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(u))))
	_ = reg
	elemType := []byte(e.chanElemType((u.X).SSAType()))
	_ = elemType
	ch := []byte(e.operand(u.X))
	_ = ch
	opType := moxierun.Lit("{ptr, ptr, i32, ptr}")
	_ = opType

	e.nextReg++
	valAlloca := moxierun.Concat(moxierun.Lit("%chanrv"), []byte(irItoa(e.nextReg)))
	_ = valAlloca
	e.w(moxierun.Lit("  "))
	e.w(valAlloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(valAlloca)
	e.w(moxierun.Lit("\n"))

	e.nextReg++
	opAlloca := moxierun.Concat(moxierun.Lit("%chanrop"), []byte(irItoa(e.nextReg)))
	_ = opAlloca
	e.w(moxierun.Lit("  "))
	e.w(opAlloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w(opType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(opType)
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(opAlloca)
	e.w(moxierun.Lit("\n"))

	e.nextReg++
	okReg := moxierun.Concat(moxierun.Lit("%chanrok"), []byte(irItoa(e.nextReg)))
	_ = okReg
	e.w(moxierun.Lit("  "))
	e.w(okReg)
	e.w(moxierun.Lit(" = call i1 @runtime.chanRecv(ptr "))
	e.w([]byte(ch))
	e.w(moxierun.Lit(", ptr "))
	e.w(valAlloca)
	e.w(moxierun.Lit(", ptr "))
	e.w(opAlloca)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.chanRecv"), moxierun.Lit("i1"), moxierun.Lit("ptr, ptr, ptr"))

	if u.CommaOk {
		e.nextReg++
		loadedVal := moxierun.Concat(moxierun.Lit("%chanrlv"), []byte(irItoa(e.nextReg)))
		_ = loadedVal
		e.w(moxierun.Lit("  "))
		e.w(loadedVal)
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(", ptr "))
		e.w(valAlloca)
		e.w(moxierun.Lit("\n"))

		tupleType := moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(elemType), moxierun.Lit(", i1}")})
		_ = tupleType
		e.nextReg++
		t1 := moxierun.Concat(moxierun.Lit("%chanrt1_"), []byte(irItoa(e.nextReg)))
		_ = t1
		e.w(moxierun.Lit("  "))
		e.w(t1)
		e.w(moxierun.Lit(" = insertvalue "))
		e.w(tupleType)
		e.w(moxierun.Lit(" zeroinitializer, "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(" "))
		e.w(loadedVal)
		e.w(moxierun.Lit(", 0\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = insertvalue "))
		e.w(tupleType)
		e.w(moxierun.Lit(" "))
		e.w(t1)
		e.w(moxierun.Lit(", i1 "))
		e.w(okReg)
		e.w(moxierun.Lit(", 1\n"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(", ptr "))
		e.w(valAlloca)
		e.w(moxierun.Lit("\n"))
	}
}

func chanElemType(t types.Type) (tv types.Type) {
	return ssaChanElemType(t)
}

func elemNeedsReloc(t types.Type) (ok bool) {
	raw, _, known := typeAccess(t)
	_ = raw
	_ = known
	if !known {
		return true
	}
	return raw
}

func (e *irEmitter) emitTypeDescFor(t types.Type) (reg []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitTypeDescFor called on nil"))
	}
	e.collectTypeDesc(t)
	tn := []byte(e.reflectTypeName(t))
	_ = tn
	e.nextReg++
	reg = moxierun.Concat(moxierun.Lit("%chtd"), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = bitcast ptr "))
	e.w([]byte(irQuoteName([]byte(tn))))
	e.w(moxierun.Lit(" to ptr\n"))
	return []byte(reg)
}

func (e *irEmitter) emitStructuralChanSend(s *SSASend) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitStructuralChanSend called on nil"))
	}
	elemType := chanElemType((s.Chan).SSAType())
	_ = elemType
	elemTType := []byte(e.chanElemType((s.Chan).SSAType()))
	_ = elemTType
	ch := []byte(e.operand(s.Chan))
	_ = ch
	val := []byte(e.operand(s.X))
	_ = val
	opType := moxierun.Lit("{ptr, ptr, i32, ptr}")
	_ = opType

	e.nextReg++
	valAlloca := moxierun.Concat(moxierun.Lit("%chanssv"), []byte(irItoa(e.nextReg)))
	_ = valAlloca
	e.w(moxierun.Lit("  "))
	e.w(valAlloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(elemTType))
	e.w(moxierun.Lit("\n"))

	valSrcType := []byte(e.llvmType((s.X).SSAType()))
	_ = valSrcType
	resolved := []byte(e.resolvedType(s.X, []byte(valSrcType)))
	_ = resolved
	if !moxierun.BytesEqual([]byte(resolved), []byte(valSrcType)) {
		valSrcType = []byte(resolved)
	}
	if moxierun.BytesEqual([]byte(valSrcType), []byte(elemTType)) {
		e.w(moxierun.Lit("  store "))
		e.w([]byte(elemTType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", ptr "))
		e.w(valAlloca)
		e.w(moxierun.Lit("\n"))
	} else {
		e.w(moxierun.Lit("  store "))
		e.w([]byte(valSrcType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", ptr "))
		e.w(valAlloca)
		e.w(moxierun.Lit("\n"))
	}

	td := []byte(e.emitTypeDescFor(elemType))
	_ = td

	e.nextReg++
	opAlloca := moxierun.Concat(moxierun.Lit("%chanssop"), []byte(irItoa(e.nextReg)))
	_ = opAlloca
	e.w(moxierun.Lit("  "))
	e.w(opAlloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w(opType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(opType)
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(opAlloca)
	e.w(moxierun.Lit("\n"))

	e.w(moxierun.Lit("  call void @runtime.ChanSendStructural(ptr "))
	e.w([]byte(ch))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(td))
	e.w(moxierun.Lit(", ptr "))
	e.w(valAlloca)
	e.w(moxierun.Lit(", ptr "))
	e.w(opAlloca)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.ChanSendStructural"), moxierun.Lit("void"), moxierun.Lit("ptr, ptr, ptr, ptr"))
}

func (e *irEmitter) emitExtentChanSend(s *SSASend, elemType []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitExtentChanSend called on nil"))
	}
	ch := []byte(e.operand(s.Chan))
	_ = ch
	val := []byte(e.operand(s.X))
	_ = val
	opType := moxierun.Lit("{ptr, ptr, i32, ptr}")
	_ = opType

	e.nextReg++
	valAlloca := moxierun.Concat(moxierun.Lit("%chansv"), []byte(irItoa(e.nextReg)))
	_ = valAlloca
	e.w(moxierun.Lit("  "))
	e.w(valAlloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit("\n"))

	valSrcType := []byte(e.llvmType((s.X).SSAType()))
	_ = valSrcType
	resolved := []byte(e.resolvedType(s.X, []byte(valSrcType)))
	_ = resolved
	if !moxierun.BytesEqual([]byte(resolved), []byte(valSrcType)) {
		valSrcType = []byte(resolved)
	}
	if moxierun.BytesEqual([]byte(valSrcType), []byte(elemType)) {
		e.w(moxierun.Lit("  store "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", ptr "))
		e.w(valAlloca)
		e.w(moxierun.Lit("\n"))
	} else {
		e.w(moxierun.Lit("  store "))
		e.w([]byte(valSrcType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", ptr "))
		e.w(valAlloca)
		e.w(moxierun.Lit("\n"))
	}

	e.nextReg++
	opAlloca := moxierun.Concat(moxierun.Lit("%chansop"), []byte(irItoa(e.nextReg)))
	_ = opAlloca
	e.w(moxierun.Lit("  "))
	e.w(opAlloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w(opType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(opType)
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(opAlloca)
	e.w(moxierun.Lit("\n"))

	e.w(moxierun.Lit("  call void @runtime.chanSend(ptr "))
	e.w([]byte(ch))
	e.w(moxierun.Lit(", ptr "))
	e.w(valAlloca)
	e.w(moxierun.Lit(", ptr "))
	e.w(opAlloca)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.chanSend"), moxierun.Lit("void"), moxierun.Lit("ptr, ptr, ptr"))
}

func (e *irEmitter) emitStructuralChanRecv(u *SSAUnOp) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitStructuralChanRecv called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(u))))
	_ = reg
	elemType := chanElemType((u.X).SSAType())
	_ = elemType
	elemTType := []byte(e.chanElemType((u.X).SSAType()))
	_ = elemTType
	ch := []byte(e.operand(u.X))
	_ = ch
	opType := moxierun.Lit("{ptr, ptr, i32, ptr}")
	_ = opType

	e.nextReg++
	valAlloca := moxierun.Concat(moxierun.Lit("%chanrsv"), []byte(irItoa(e.nextReg)))
	_ = valAlloca
	e.w(moxierun.Lit("  "))
	e.w(valAlloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(elemTType))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(elemTType))
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(valAlloca)
	e.w(moxierun.Lit("\n"))

	td := []byte(e.emitTypeDescFor(elemType))
	_ = td

	e.nextReg++
	opAlloca := moxierun.Concat(moxierun.Lit("%chanrsop"), []byte(irItoa(e.nextReg)))
	_ = opAlloca
	e.w(moxierun.Lit("  "))
	e.w(opAlloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w(opType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(opType)
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(opAlloca)
	e.w(moxierun.Lit("\n"))

	e.nextReg++
	okReg := moxierun.Concat(moxierun.Lit("%chanrsok"), []byte(irItoa(e.nextReg)))
	_ = okReg
	e.w(moxierun.Lit("  "))
	e.w(okReg)
	e.w(moxierun.Lit(" = call i1 @runtime.ChanRecvStructural(ptr "))
	e.w([]byte(ch))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(td))
	e.w(moxierun.Lit(", ptr "))
	e.w(valAlloca)
	e.w(moxierun.Lit(", ptr "))
	e.w(opAlloca)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.ChanRecvStructural"), moxierun.Lit("i1"), moxierun.Lit("ptr, ptr, ptr, ptr"))

	if u.CommaOk {
		e.nextReg++
		loadedVal := moxierun.Concat(moxierun.Lit("%chanrslv"), []byte(irItoa(e.nextReg)))
		_ = loadedVal
		e.w(moxierun.Lit("  "))
		e.w(loadedVal)
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(elemTType))
		e.w(moxierun.Lit(", ptr "))
		e.w(valAlloca)
		e.w(moxierun.Lit("\n"))
		tupleType := moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(elemTType), moxierun.Lit(", i1}")})
		_ = tupleType
		e.nextReg++
		t1 := moxierun.Concat(moxierun.Lit("%chanrst1_"), []byte(irItoa(e.nextReg)))
		_ = t1
		e.w(moxierun.Lit("  "))
		e.w(t1)
		e.w(moxierun.Lit(" = insertvalue "))
		e.w(tupleType)
		e.w(moxierun.Lit(" zeroinitializer, "))
		e.w([]byte(elemTType))
		e.w(moxierun.Lit(" "))
		e.w(loadedVal)
		e.w(moxierun.Lit(", 0\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = insertvalue "))
		e.w(tupleType)
		e.w(moxierun.Lit(" "))
		e.w(t1)
		e.w(moxierun.Lit(", i1 "))
		e.w(okReg)
		e.w(moxierun.Lit(", 1\n"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(elemTType))
		e.w(moxierun.Lit(", ptr "))
		e.w(valAlloca)
		e.w(moxierun.Lit("\n"))
	}
}

func (e *irEmitter) emitChanSend(s *SSASend) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitChanSend called on nil"))
	}
	elemT := chanElemType((s.Chan).SSAType())
	_ = elemT
	if !elemNeedsReloc(elemT) {
		e.emitExtentChanSend(s, []byte(e.chanElemType((s.Chan).SSAType())))
		return
	}
	if e.elemImplementsCodec((s.Chan).SSAType()) {
		e.emitCodecChanSend(s)
		return
	}
	e.emitStructuralChanSend(s)
}

func (e *irEmitter) emitCodecChanRecv(u *SSAUnOp) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitCodecChanRecv called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(u))))
	_ = reg
	elemType := []byte(e.chanElemType((u.X).SSAType()))
	_ = elemType
	ch := []byte(e.operand(u.X))
	_ = ch
	opType := moxierun.Lit("{ptr, ptr, i32, ptr}")
	_ = opType
	ity := []byte(e.ifaceType())
	_ = ity

	e.nextReg++
	valAlloca := moxierun.Concat(moxierun.Lit("%chanrv"), []byte(irItoa(e.nextReg)))
	_ = valAlloca
	e.w(moxierun.Lit("  "))
	e.w(valAlloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(valAlloca)
	e.w(moxierun.Lit("\n"))

	codecReg := []byte(e.emitCodecIface(e.chanElemTType((u.X).SSAType()), valAlloca))
	_ = codecReg

	e.nextReg++
	opAlloca := moxierun.Concat(moxierun.Lit("%chanrop"), []byte(irItoa(e.nextReg)))
	_ = opAlloca
	e.w(moxierun.Lit("  "))
	e.w(opAlloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w(opType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(opType)
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(opAlloca)
	e.w(moxierun.Lit("\n"))

	e.nextReg++
	okReg := moxierun.Concat(moxierun.Lit("%chanrok"), []byte(irItoa(e.nextReg)))
	_ = okReg
	e.w(moxierun.Lit("  "))
	e.w(okReg)
	e.w(moxierun.Lit(" = call i1 @runtime.ChanRecvDual(ptr "))
	e.w([]byte(ch))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ity))
	e.w(moxierun.Lit(" "))
	e.w([]byte(codecReg))
	e.w(moxierun.Lit(", ptr "))
	e.w(valAlloca)
	e.w(moxierun.Lit(", ptr "))
	e.w(opAlloca)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.ChanRecvDual"), moxierun.Lit("i1"), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, "), []byte(ity), moxierun.Lit(", ptr, ptr")}))

	if u.CommaOk {
		e.nextReg++
		loadedVal := moxierun.Concat(moxierun.Lit("%chanrlv"), []byte(irItoa(e.nextReg)))
		_ = loadedVal
		e.w(moxierun.Lit("  "))
		e.w(loadedVal)
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(", ptr "))
		e.w(valAlloca)
		e.w(moxierun.Lit("\n"))

		tupleType := moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(elemType), moxierun.Lit(", i1}")})
		_ = tupleType
		e.nextReg++
		t1 := moxierun.Concat(moxierun.Lit("%chanrt1_"), []byte(irItoa(e.nextReg)))
		_ = t1
		e.w(moxierun.Lit("  "))
		e.w(t1)
		e.w(moxierun.Lit(" = insertvalue "))
		e.w(tupleType)
		e.w(moxierun.Lit(" zeroinitializer, "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(" "))
		e.w(loadedVal)
		e.w(moxierun.Lit(", 0\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = insertvalue "))
		e.w(tupleType)
		e.w(moxierun.Lit(" "))
		e.w(t1)
		e.w(moxierun.Lit(", i1 "))
		e.w(okReg)
		e.w(moxierun.Lit(", 1\n"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(", ptr "))
		e.w(valAlloca)
		e.w(moxierun.Lit("\n"))
	}
}

func (e *irEmitter) emitCodecChanSend(s *SSASend) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitCodecChanSend called on nil"))
	}
	elemType := []byte(e.chanElemType((s.Chan).SSAType()))
	_ = elemType
	ch := []byte(e.operand(s.Chan))
	_ = ch
	val := []byte(e.operand(s.X))
	_ = val
	opType := moxierun.Lit("{ptr, ptr, i32, ptr}")
	_ = opType
	ity := []byte(e.ifaceType())
	_ = ity

	e.nextReg++
	valAlloca := moxierun.Concat(moxierun.Lit("%chansv"), []byte(irItoa(e.nextReg)))
	_ = valAlloca
	e.w(moxierun.Lit("  "))
	e.w(valAlloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit("\n"))

	valSrcType := []byte(e.llvmType((s.X).SSAType()))
	_ = valSrcType
	resolved := []byte(e.resolvedType(s.X, []byte(valSrcType)))
	_ = resolved
	if !moxierun.BytesEqual([]byte(resolved), []byte(valSrcType)) {
		valSrcType = []byte(resolved)
	}
	if moxierun.BytesEqual([]byte(valSrcType), []byte(elemType)) {
		e.w(moxierun.Lit("  store "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", ptr "))
		e.w(valAlloca)
		e.w(moxierun.Lit("\n"))
	} else {
		e.w(moxierun.Lit("  store "))
		e.w([]byte(valSrcType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", ptr "))
		e.w(valAlloca)
		e.w(moxierun.Lit("\n"))
	}

	codecReg := []byte(e.emitCodecIface(e.chanElemTType((s.Chan).SSAType()), valAlloca))
	_ = codecReg

	e.nextReg++
	opAlloca := moxierun.Concat(moxierun.Lit("%chansop"), []byte(irItoa(e.nextReg)))
	_ = opAlloca
	e.w(moxierun.Lit("  "))
	e.w(opAlloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w(opType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(opType)
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(opAlloca)
	e.w(moxierun.Lit("\n"))

	e.w(moxierun.Lit("  call void @runtime.ChanSendDual(ptr "))
	e.w([]byte(ch))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ity))
	e.w(moxierun.Lit(" "))
	e.w([]byte(codecReg))
	e.w(moxierun.Lit(", ptr "))
	e.w(valAlloca)
	e.w(moxierun.Lit(", ptr "))
	e.w(opAlloca)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.ChanSendDual"), moxierun.Lit("void"), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, "), []byte(ity), moxierun.Lit(", ptr, ptr")}))
}

func (e *irEmitter) emitSelectFrame(st *SSASelectState, dest []byte, gep []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitSelectFrame called on nil"))
	}
	elemT := e.chanElemTType((st.Chan).SSAType())
	_ = elemT
	if !elemNeedsReloc(elemT) {
		return
	}
	if e.elemImplementsCodec((st.Chan).SSAType()) {
		e.nextReg++
		cGep := moxierun.Concat(moxierun.Lit("%selcg"), []byte(irItoa(e.nextReg)))
		_ = cGep
		e.w(moxierun.Lit("  "))
		e.w(cGep)
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w(moxierun.Lit("{ptr, ptr, "))
		e.w([]byte(e.ifaceType()))
		e.w(moxierun.Lit(", ptr}, ptr "))
		e.w([]byte(gep))
		e.w(moxierun.Lit(", i32 0, i32 2\n"))
		codec := []byte(e.emitCodecIface(elemT, []byte(dest)))
		_ = codec
		e.w(moxierun.Lit("  store "))
		e.w([]byte(e.ifaceType()))
		e.w(moxierun.Lit(" "))
		e.w([]byte(codec))
		e.w(moxierun.Lit(", ptr "))
		e.w(cGep)
		e.w(moxierun.Lit("\n"))
		return
	}
	td := []byte(e.emitTypeDescFor(elemT))
	_ = td
	e.nextReg++
	tGep := moxierun.Concat(moxierun.Lit("%seltg"), []byte(irItoa(e.nextReg)))
	_ = tGep
	e.w(moxierun.Lit("  "))
	e.w(tGep)
	e.w(moxierun.Lit(" = getelementptr inbounds "))
	e.w(moxierun.Lit("{ptr, ptr, "))
	e.w([]byte(e.ifaceType()))
	e.w(moxierun.Lit(", ptr}, ptr "))
	e.w([]byte(gep))
	e.w(moxierun.Lit(", i32 0, i32 3\n"))
	e.w(moxierun.Lit("  store ptr "))
	e.w([]byte(td))
	e.w(moxierun.Lit(", ptr "))
	e.w(tGep)
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) emitSelect(s *SSASelect) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitSelect called on nil"))
	}

	if int32(len(s.States)) == 0 {
		if s.Blocking {
			e.w(moxierun.Lit("  call void @runtime.deadlock(ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.deadlock"), moxierun.Lit("void"), moxierun.Lit(""))
		}
		return
	}
	_ = e.regName(ssaMake(unsafe.Pointer(s)))
	ipt := []byte(e.intptrType())
	_ = ipt
	sty := []byte(e.sliceType())
	_ = sty
	nStates := int32(int32(len(s.States)))
	_ = nStates

	stateType := moxierun.ConcatN([][]byte{moxierun.Lit("{ptr, ptr, "), []byte(e.ifaceType()), moxierun.Lit(", ptr}")})
	_ = stateType
	opType := moxierun.Lit("{ptr, ptr, i32, ptr}")
	_ = opType

	maxElemType := moxierun.Lit("i8")
	_ = maxElemType
	for _, st := range s.States {
		_ = st
		if st.Dir == SelectDirRecv && !ssaIsNil(st.Chan) {
			et := []byte(e.chanElemType((st.Chan).SSAType()))
			_ = et
			if !moxierun.BytesEqual([]byte(et), moxierun.Lit("i8")) {
				maxElemType = []byte(et)
			}
		}
	}

	e.nextReg++
	recvbuf := moxierun.Concat(moxierun.Lit("%selrb"), []byte(irItoa(e.nextReg)))
	_ = recvbuf
	e.w(moxierun.Lit("  "))
	e.w(recvbuf)
	e.w(moxierun.Lit(" = alloca "))
	e.w(maxElemType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(maxElemType)
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(recvbuf)
	e.w(moxierun.Lit("\n"))

	statesArrayType := moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(irItoa(nStates)), moxierun.Lit(" x "), []byte(stateType), moxierun.Lit("]")})
	_ = statesArrayType
	e.nextReg++
	statesArr := moxierun.Concat(moxierun.Lit("%selst"), []byte(irItoa(e.nextReg)))
	_ = statesArr
	e.w(moxierun.Lit("  "))
	e.w(statesArr)
	e.w(moxierun.Lit(" = alloca "))
	e.w(statesArrayType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(statesArrayType)
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(statesArr)
	e.w(moxierun.Lit("\n"))

	for __moxie_i, st := range s.States {
		_ = __moxie_i
		_ = st
		var i int32 = int32(__moxie_i)
		_ = i
		ch := moxierun.Lit("null")
		_ = ch
		if !ssaIsNil(st.Chan) {
			ch = []byte(e.operand(st.Chan))
		}
		e.nextReg++
		gep := moxierun.Concat(moxierun.Lit("%selgep"), []byte(irItoa(e.nextReg)))
		_ = gep
		e.w(moxierun.Lit("  "))
		e.w(gep)
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w(stateType)
		e.w(moxierun.Lit(", ptr "))
		e.w(statesArr)
		e.w(moxierun.Lit(", i32 "))
		e.w([]byte(irItoa(int32(i))))
		e.w(moxierun.Lit("\n"))

		e.nextReg++
		chGep := moxierun.Concat(moxierun.Lit("%selch"), []byte(irItoa(e.nextReg)))
		_ = chGep
		e.w(moxierun.Lit("  "))
		e.w(chGep)
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w(stateType)
		e.w(moxierun.Lit(", ptr "))
		e.w(gep)
		e.w(moxierun.Lit(", i32 0, i32 0\n"))
		e.w(moxierun.Lit("  store ptr "))
		e.w(ch)
		e.w(moxierun.Lit(", ptr "))
		e.w(chGep)
		e.w(moxierun.Lit("\n"))

		e.nextReg++
		valGep := moxierun.Concat(moxierun.Lit("%selval"), []byte(irItoa(e.nextReg)))
		_ = valGep
		e.w(moxierun.Lit("  "))
		e.w(valGep)
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w(stateType)
		e.w(moxierun.Lit(", ptr "))
		e.w(gep)
		e.w(moxierun.Lit(", i32 0, i32 1\n"))
		if st.Dir == SelectDirSend && !ssaIsNil(st.Send) {

			sendElemType := []byte(e.chanElemType((st.Chan).SSAType()))
			_ = sendElemType
			sendVal := []byte(e.operand(st.Send))
			_ = sendVal
			e.nextReg++
			svAlloca := moxierun.Concat(moxierun.Lit("%selsv"), []byte(irItoa(e.nextReg)))
			_ = svAlloca
			e.w(moxierun.Lit("  "))
			e.w(svAlloca)
			e.w(moxierun.Lit(" = alloca "))
			e.w([]byte(sendElemType))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  store "))
			e.w([]byte(sendElemType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(sendVal))
			e.w(moxierun.Lit(", ptr "))
			e.w(svAlloca)
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  store ptr "))
			e.w(svAlloca)
			e.w(moxierun.Lit(", ptr "))
			e.w(valGep)
			e.w(moxierun.Lit("\n"))
			e.emitSelectFrame(st, svAlloca, gep)
		} else {
			e.w(moxierun.Lit("  store ptr null, ptr "))
			e.w(valGep)
			e.w(moxierun.Lit("\n"))
			if st.Dir == SelectDirRecv && !ssaIsNil(st.Chan) {
				e.emitSelectFrame(st, recvbuf, gep)
			}
		}
	}

	e.nextReg++
	statesSlice := moxierun.Concat(moxierun.Lit("%selss"), []byte(irItoa(e.nextReg)))
	_ = statesSlice
	nStr := []byte(irItoa(nStates))
	_ = nStr
	e.w(moxierun.Lit("  "))
	e.w(statesSlice)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(statesArr)
	e.w(moxierun.Lit(", 0\n"))
	e.nextReg++
	ss2 := moxierun.Concat(moxierun.Lit("%selss"), []byte(irItoa(e.nextReg)))
	_ = ss2
	e.w(moxierun.Lit("  "))
	e.w(ss2)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w(statesSlice)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(nStr))
	e.w(moxierun.Lit(", 1\n"))
	e.nextReg++
	ss3 := moxierun.Concat(moxierun.Lit("%selss"), []byte(irItoa(e.nextReg)))
	_ = ss3
	e.w(moxierun.Lit("  "))
	e.w(ss3)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w(ss2)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(nStr))
	e.w(moxierun.Lit(", 2\n"))

	opsArrayType := moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(irItoa(nStates)), moxierun.Lit(" x "), []byte(opType), moxierun.Lit("]")})
	_ = opsArrayType
	e.nextReg++
	opsArr := moxierun.Concat(moxierun.Lit("%selops"), []byte(irItoa(e.nextReg)))
	_ = opsArr
	if s.Blocking {
		e.w(moxierun.Lit("  "))
		e.w(opsArr)
		e.w(moxierun.Lit(" = alloca "))
		e.w(opsArrayType)
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  store "))
		e.w(opsArrayType)
		e.w(moxierun.Lit(" zeroinitializer, ptr "))
		e.w(opsArr)
		e.w(moxierun.Lit("\n"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w(opsArr)
		e.w(moxierun.Lit(" = alloca "))
		e.w(opType)
		e.w(moxierun.Lit(" ; unused\n"))
	}

	e.nextReg++
	opsSlice := moxierun.Concat(moxierun.Lit("%selos"), []byte(irItoa(e.nextReg)))
	_ = opsSlice
	if s.Blocking {
		e.w(moxierun.Lit("  "))
		e.w(opsSlice)
		e.w(moxierun.Lit(" = insertvalue "))
		e.w([]byte(sty))
		e.w(moxierun.Lit(" zeroinitializer, ptr "))
		e.w(opsArr)
		e.w(moxierun.Lit(", 0\n"))
		e.nextReg++
		os2 := moxierun.Concat(moxierun.Lit("%selos"), []byte(irItoa(e.nextReg)))
		_ = os2
		e.w(moxierun.Lit("  "))
		e.w(os2)
		e.w(moxierun.Lit(" = insertvalue "))
		e.w([]byte(sty))
		e.w(moxierun.Lit(" "))
		e.w(opsSlice)
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(nStr))
		e.w(moxierun.Lit(", 1\n"))
		e.nextReg++
		os3 := moxierun.Concat(moxierun.Lit("%selos"), []byte(irItoa(e.nextReg)))
		_ = os3
		e.w(moxierun.Lit("  "))
		e.w(os3)
		e.w(moxierun.Lit(" = insertvalue "))
		e.w([]byte(sty))
		e.w(moxierun.Lit(" "))
		e.w(os2)
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(nStr))
		e.w(moxierun.Lit(", 2\n"))
		opsSlice = os3
	} else {

		e.w(moxierun.Lit("  "))
		e.w(opsSlice)
		e.w(moxierun.Lit(" = insertvalue "))
		e.w([]byte(sty))
		e.w(moxierun.Lit(" zeroinitializer, ptr null, 0\n"))
	}

	if nRoots := int32(int32(len(s.Roots))); nRoots > 0 {
		total := int32(1) + 3*nRoots
		_ = total
		for _, r := range s.Roots {
			_ = r
			total += r.Words
		}
		arr := moxierun.Concat(moxierun.Lit("%selroot"), []byte(irItoa(e.nextReg)))
		_ = arr
		arrType := moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(irItoa(total)), moxierun.Lit(" x "), []byte(ipt), moxierun.Lit("]")})
		_ = arrType
		e.w(moxierun.Lit("  "))
		e.w(arr)
		e.w(moxierun.Lit(" = alloca "))
		e.w(arrType)
		e.w(moxierun.Lit("\n"))
		e.emitRootStore(arr, arrType, 0, []byte(ipt), []byte(irItoa(nRoots)))
		base := int32(1) + 3*nRoots
		_ = base
		for __moxie_i, r := range s.Roots {
			_ = __moxie_i
			_ = r
			var i int32 = int32(__moxie_i)
			_ = i
			e.emitRootStore(arr, arrType, 1+3*int32(i), []byte(ipt), []byte(irItoa(r.Kind)))
			e.emitRootStore(arr, arrType, 2+3*int32(i), []byte(ipt), []byte(irItoa(r.Off)))
			e.emitRootStore(arr, arrType, 3+3*int32(i), []byte(ipt), []byte(irItoa(r.Words)))
			if r.Words == 0 {
				continue
			}
			sv := []byte(e.nextReg2(moxierun.Lit("selv")))
			_ = sv
			e.w(moxierun.Lit("  "))
			e.w([]byte(sv))
			e.w(moxierun.Lit(" = load "))
			e.w([]byte(e.llvmType(r.Typ)))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(e.operand(r.Val)))
			e.w(moxierun.Lit("\n"))
			if r.Kind == 1 {
				st := []byte(e.llvmType(r.Typ))
				_ = st
				f0 := []byte(e.nextReg2(moxierun.Lit("self")))
				_ = f0
				e.w(moxierun.Lit("  "))
				e.w([]byte(f0))
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(st))
				e.w(moxierun.Lit(" "))
				e.w([]byte(sv))
				e.w(moxierun.Lit(", 0\n"))
				i0 := []byte(e.nextReg2(moxierun.Lit("seli")))
				_ = i0
				e.w(moxierun.Lit("  "))
				e.w([]byte(i0))
				e.w(moxierun.Lit(" = ptrtoint ptr "))
				e.w([]byte(f0))
				e.w(moxierun.Lit(" to "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit("\n"))
				f1 := []byte(e.nextReg2(moxierun.Lit("self")))
				_ = f1
				e.w(moxierun.Lit("  "))
				e.w([]byte(f1))
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(st))
				e.w(moxierun.Lit(" "))
				e.w([]byte(sv))
				e.w(moxierun.Lit(", 1\n"))
				f2 := []byte(e.nextReg2(moxierun.Lit("self")))
				_ = f2
				e.w(moxierun.Lit("  "))
				e.w([]byte(f2))
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(st))
				e.w(moxierun.Lit(" "))
				e.w([]byte(sv))
				e.w(moxierun.Lit(", 2\n"))
				e.emitRootStore(arr, arrType, base+r.Off, []byte(ipt), []byte(i0))
				e.emitRootStore(arr, arrType, base+r.Off+1, []byte(ipt), []byte(f1))
				e.emitRootStore(arr, arrType, base+r.Off+2, []byte(ipt), []byte(f2))
			} else {
				i0 := []byte(e.nextReg2(moxierun.Lit("seli")))
				_ = i0
				e.w(moxierun.Lit("  "))
				e.w([]byte(i0))
				e.w(moxierun.Lit(" = ptrtoint ptr "))
				e.w([]byte(sv))
				e.w(moxierun.Lit(" to "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit("\n"))
				e.emitRootStore(arr, arrType, base+r.Off, []byte(ipt), []byte(i0))
			}
		}
		e.w(moxierun.Lit("  call void @runtime.RootMapEnter(ptr "))
		e.w(arr)
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.RootMapEnter"), moxierun.Lit("void"), moxierun.Lit("ptr"))
		s.RootArr = arr
		s.RootTotal = total
	}

	e.nextReg++
	selResult := moxierun.Concat(moxierun.Lit("%selres"), []byte(irItoa(e.nextReg)))
	_ = selResult
	e.w(moxierun.Lit("  "))
	e.w(selResult)
	e.w(moxierun.Lit(" = call {i32, i1} @runtime.chanSelect(ptr "))
	e.w(recvbuf)
	e.w(moxierun.Lit(", "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w(ss3)
	e.w(moxierun.Lit(", "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w(opsSlice)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.chanSelect"), moxierun.Lit("{i32, i1}"), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, "), []byte(sty), moxierun.Lit(", "), []byte(sty)}))
	if int32(len(s.Roots)) > 0 {
		e.w(moxierun.Lit("  call void @runtime.RootMapLeave(ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.RootMapLeave"), moxierun.Lit("void"), moxierun.Lit(""))
	}

	e.nextReg++
	selIdx := moxierun.Concat(moxierun.Lit("%selidx"), []byte(irItoa(e.nextReg)))
	_ = selIdx
	e.w(moxierun.Lit("  "))
	e.w(selIdx)
	e.w(moxierun.Lit(" = extractvalue {i32, i1} "))
	e.w(selResult)
	e.w(moxierun.Lit(", 0\n"))
	e.nextReg++
	selOk := moxierun.Concat(moxierun.Lit("%selok"), []byte(irItoa(e.nextReg)))
	_ = selOk
	e.w(moxierun.Lit("  "))
	e.w(selOk)
	e.w(moxierun.Lit(" = extractvalue {i32, i1} "))
	e.w(selResult)
	e.w(moxierun.Lit(", 1\n"))

	tupType := moxierun.Lit("{i32, i1")
	_ = tupType
	for _, st := range s.States {
		_ = st
		if st.Dir == SelectDirRecv && !ssaIsNil(st.Chan) {
			et := []byte(e.chanElemType((st.Chan).SSAType()))
			_ = et
			tupType = moxierun.ConcatN([][]byte{[]byte(tupType), moxierun.Lit(", "), []byte(et)})
		}
	}
	tupType = moxierun.Concat([]byte(tupType), moxierun.Lit("}"))

	e.nextReg++
	tup := moxierun.Concat(moxierun.Lit("%selt"), []byte(irItoa(e.nextReg)))
	_ = tup
	e.w(moxierun.Lit("  "))
	e.w(tup)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" zeroinitializer, i32 "))
	e.w(selIdx)
	e.w(moxierun.Lit(", 0\n"))

	e.nextReg++
	tup2 := moxierun.Concat(moxierun.Lit("%selt"), []byte(irItoa(e.nextReg)))
	_ = tup2
	e.w(moxierun.Lit("  "))
	e.w(tup2)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" "))
	e.w(tup)
	e.w(moxierun.Lit(", i1 "))
	e.w(selOk)
	e.w(moxierun.Lit(", 1\n"))
	prev := tup2
	_ = prev

	tupIdx := int32(2)
	_ = tupIdx
	for _, st := range s.States {
		_ = st
		if st.Dir == SelectDirRecv && !ssaIsNil(st.Chan) {
			et := []byte(e.chanElemType((st.Chan).SSAType()))
			_ = et
			e.nextReg++
			rv := moxierun.Concat(moxierun.Lit("%selrv"), []byte(irItoa(e.nextReg)))
			_ = rv
			e.w(moxierun.Lit("  "))
			e.w(rv)
			e.w(moxierun.Lit(" = load "))
			e.w([]byte(et))
			e.w(moxierun.Lit(", ptr "))
			e.w(recvbuf)
			e.w(moxierun.Lit("\n"))
			e.nextReg++
			next := moxierun.Concat(moxierun.Lit("%selt"), []byte(irItoa(e.nextReg)))
			_ = next
			e.w(moxierun.Lit("  "))
			e.w(next)
			e.w(moxierun.Lit(" = insertvalue "))
			e.w(tupType)
			e.w(moxierun.Lit(" "))
			e.w(prev)
			e.w(moxierun.Lit(", "))
			e.w([]byte(et))
			e.w(moxierun.Lit(" "))
			e.w(rv)
			e.w(moxierun.Lit(", "))
			e.w([]byte(irItoa(tupIdx)))
			e.w(moxierun.Lit("\n"))
			prev = next
			tupIdx++
		}
	}

	e.allocTypes.set(ssaMake(unsafe.Pointer(s)), tupType)
	e.valName.set(ssaMake(unsafe.Pointer(s)), prev)
}

func (e *irEmitter) emitRootStore(arr []byte, arrType []byte, idx int32, ipt []byte, val []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitRootStore called on nil"))
	}
	e.nextReg++
	gep := moxierun.Concat(moxierun.Lit("%selrg"), []byte(irItoa(e.nextReg)))
	_ = gep
	e.w(moxierun.Lit("  "))
	e.w(gep)
	e.w(moxierun.Lit(" = getelementptr inbounds "))
	e.w([]byte(arrType))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(arr))
	e.w(moxierun.Lit(", i32 0, i32 "))
	e.w([]byte(irItoa(idx)))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(val))
	e.w(moxierun.Lit(", ptr "))
	e.w(gep)
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) emitRootLoadWord(arr []byte, arrType []byte, idx int32, ipt []byte) (reg []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitRootLoadWord called on nil"))
	}
	gep := []byte(e.nextReg2(moxierun.Lit("selrl")))
	_ = gep
	e.w(moxierun.Lit("  "))
	e.w([]byte(gep))
	e.w(moxierun.Lit(" = getelementptr inbounds "))
	e.w([]byte(arrType))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(arr))
	e.w(moxierun.Lit(", i32 0, i32 "))
	e.w([]byte(irItoa(idx)))
	e.w(moxierun.Lit("\n"))
	reg = []byte(e.nextReg2(moxierun.Lit("selrw")))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(gep))
	e.w(moxierun.Lit("\n"))
	return []byte(reg)
}

func (e *irEmitter) emitRootLoad(r *SSARootLoad) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitRootLoad called on nil"))
	}
	if r.Sel == nil || int32(len(r.Sel.RootArr)) == 0 || r.Idx < 0 || r.Idx >= int32(int32(len(r.Sel.Roots))) {
		return
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(r))))
	_ = reg
	t := []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(r)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = t
	ipt := []byte(e.intptrType())
	_ = ipt
	root := r.Sel.Roots[r.Idx]
	_ = root
	base := int32(1) + 3*int32(int32(len(r.Sel.Roots))) + root.Off
	_ = base
	arr := []byte(r.Sel.RootArr)
	_ = arr
	arrType := moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(irItoa(r.Sel.RootTotal)), moxierun.Lit(" x "), []byte(ipt), moxierun.Lit("]")})
	_ = arrType
	if root.Kind == 1 {
		s0 := []byte(e.emitRootLoadWord([]byte(arr), arrType, base, []byte(ipt)))
		_ = s0
		p0 := []byte(e.nextReg2(moxierun.Lit("selrp")))
		_ = p0
		e.w(moxierun.Lit("  "))
		e.w([]byte(p0))
		e.w(moxierun.Lit(" = inttoptr "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(s0))
		e.w(moxierun.Lit(" to ptr\n"))
		w1 := []byte(e.emitRootLoadWord([]byte(arr), arrType, base+1, []byte(ipt)))
		_ = w1
		w2 := []byte(e.emitRootLoadWord([]byte(arr), arrType, base+2, []byte(ipt)))
		_ = w2
		r1 := []byte(e.nextReg2(moxierun.Lit("selrv")))
		_ = r1
		e.w(moxierun.Lit("  "))
		e.w([]byte(r1))
		e.w(moxierun.Lit(" = insertvalue "))
		e.w([]byte(t))
		e.w(moxierun.Lit(" undef, ptr "))
		e.w([]byte(p0))
		e.w(moxierun.Lit(", 0\n"))
		r2 := []byte(e.nextReg2(moxierun.Lit("selrv")))
		_ = r2
		e.w(moxierun.Lit("  "))
		e.w([]byte(r2))
		e.w(moxierun.Lit(" = insertvalue "))
		e.w([]byte(t))
		e.w(moxierun.Lit(" "))
		e.w([]byte(r1))
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(w1))
		e.w(moxierun.Lit(", 1\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = insertvalue "))
		e.w([]byte(t))
		e.w(moxierun.Lit(" "))
		e.w([]byte(r2))
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(w2))
		e.w(moxierun.Lit(", 2\n"))
		e.w(moxierun.Lit("  store "))
		e.w([]byte(t))
		e.w(moxierun.Lit(" "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(e.operand(root.Val)))
		e.w(moxierun.Lit("\n"))
		return
	}
	pw0 := []byte(e.emitRootLoadWord([]byte(arr), arrType, base, []byte(ipt)))
	_ = pw0
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = inttoptr "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(pw0))
	e.w(moxierun.Lit(" to ptr\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(t))
	e.w(moxierun.Lit(" "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(e.operand(root.Val)))
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) emitMakeChan(m *SSAMakeChan) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitMakeChan called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(m))))
	_ = reg
	ipt := []byte(e.intptrType())
	_ = ipt
	elemType := moxierun.Lit("i8")
	_ = elemType
	var elem types.Type
	_ = elem
	if ch := types.AsTCChan(types.SafeUnderlying(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(m)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}())); ch != nil && (ch.Elem != nil) {
		et := []byte(e.llvmType(ch.Elem))
		_ = et
		if !moxierun.BytesEqual([]byte(et), moxierun.Lit("void")) && int32(len(et)) != 0 {
			elemType = []byte(et)
		}
		elem = ch.Elem
	}
	if w := []byte(opaquePointerPath(elem, 0)); int32(len(w)) != 0 {
		reportCompileError([]byte(opaquePointerCrossing(moxierun.Lit("channel element type"), elem, []byte(w))))
	}
	e.nextReg++
	elemSz := moxierun.Concat(moxierun.Lit("%mc"), []byte(irItoa(e.nextReg)))
	_ = elemSz
	e.w(moxierun.Lit("  "))
	e.w(elemSz)
	e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
	e.w(elemType)
	e.w(moxierun.Lit(", ptr null, i32 1) to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	bufSz := moxierun.Lit("0")
	_ = bufSz
	if !ssaIsNil(m.Size) {
		bufSz = []byte(e.sextToIpt(m.Size, []byte(e.operand(m.Size))))
	}
	budget := int32(4096)
	_ = budget
	budgetReg := moxierun.Lit("")
	_ = budgetReg
	if elem != nil {
		budget = e.frameBudget(elem, nil, 0)
		if budget > 16<<20 {
			reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: "), []byte(types.TypeString(elem)), moxierun.Lit(" has a frame budget over the 16MB maximum; reduce its cap dimensions")}))
			budget = 16 << 20
		}
	}
	if !ssaIsNil(m.Budget) {

		if c := (*SSAConst)(asSSAConst(m.Budget)); c != nil {
			if ci := types.AsConstInt(c.val); ci != nil && (ci != nil && ci.V > 16<<20) {
				reportCompileError(moxierun.Lit("spawn: channel frame budget is over the 16MB maximum"))
			}
		}
		budgetReg = []byte(e.sextToIpt(m.Budget, []byte(e.operand(m.Budget))))
	}
	note := moxierun.Lit("")
	_ = note
	if elem != nil {
		note = []byte(e.frameNote(elem, moxierun.Lit(""), moxierun.Lit("")))
	}
	notePtr := moxierun.Lit("ptr null")
	_ = notePtr
	noteLen := moxierun.Lit("0")
	_ = noteLen
	if int32(len(note)) > 0 {
		notePtr = moxierun.Concat(moxierun.Lit("ptr "), []byte(e.strConstGlobal(e.addStringConst(note))))
		noteLen = []byte(irItoa64(int64(int32(len(note)))))
	}
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = call ptr @runtime.chanMake("))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(elemSz)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(bufSz)
	if int32(len(budgetReg)) != 0 {
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w(budgetReg)
	} else {
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(irItoa(budget)))
	}
	e.w(moxierun.Lit(", "))
	e.w(notePtr)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(noteLen)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.chanMake"), moxierun.Lit("ptr"), moxierun.ConcatN([][]byte{[]byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", ptr, "), []byte(ipt)}))

	e.emitLogAlloc(moxierun.Lit("0"))
}

func opaquePointerPath(t types.Type, depth int32) (where []byte) {
	if t == nil || depth > 16 {
		return moxierun.Lit("")
	}
	if u := types.AsBasic(types.SafeUnderlying(t)); u != nil {
		if u.Kind == types.UnsafePointer {
			return moxierun.Lit("unsafe.Pointer")
		}
	}
	if u := types.AsPointer(types.SafeUnderlying(t)); u != nil {
		if w := []byte(opaquePointerPath(u.Base, depth+1)); int32(len(w)) != 0 {
			return []byte(moxierun.Concat(moxierun.Lit("*"), []byte(w)))
		}
	}
	if u := types.AsSlice(types.SafeUnderlying(t)); u != nil {
		if w := []byte(opaquePointerPath(u.Elem, depth+1)); int32(len(w)) != 0 {
			return []byte(moxierun.Concat(moxierun.Lit("[]"), []byte(w)))
		}
	}
	if u := types.AsArray(types.SafeUnderlying(t)); u != nil {
		if w := []byte(opaquePointerPath(u.Elem, depth+1)); int32(len(w)) != 0 {
			return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(irItoa64(u.Len)), moxierun.Lit("]"), []byte(w)}))
		}
	}
	if u := types.AsTCStruct(types.SafeUnderlying(t)); u != nil {
		for i := int32(0); i < u.NumFields(); i++ {
			f := u.Field(i)
			_ = f
			if w := []byte(opaquePointerPath(f.Typ, depth+1)); int32(len(w)) != 0 {
				return []byte(moxierun.ConcatN([][]byte{[]byte(f.Name), moxierun.Lit("."), []byte(w)}))
			}
		}
	}
	return moxierun.Lit("")
}

func opaquePointerCrossing(what []byte, t types.Type, w []byte) (msg []byte) {
	return []byte(moxierun.ConcatN([][]byte{[]byte(what), moxierun.Lit(" "), []byte(types.TypeString(t)), moxierun.Lit(" carries "), []byte(w), moxierun.Lit(": unsafe.Pointer cannot cross a domain boundary - the codec copies the address and never follows it, so the receiver would alias this sender's arena; send the data the message needs, not an address")}))
}

func (e *irEmitter) frameBudget(t types.Type, dims []int64, di int32) (n int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).frameBudget called on nil"))
	}
	n = e.frameBudgetDepth(t, dims, di, 0)

	if om := e.offsetFrameMax(t, dims); om > n {
		n = om
	}
	return n
}

func offsetScalarOrText(b *types.Basic) (ok bool) {
	return b.Info&types.IsString != 0 || b.Info&types.IsInteger != 0 || b.Info&types.IsFloat != 0 || b.Kind == types.Bool
}

func offsetBytesType(t types.Type) (ok bool) {
	u := types.SafeUnderlying(t)
	_ = u
	if b := types.AsBasic(u); b != nil {
		return b.Info&types.IsString != 0
	}
	if sl := types.AsSlice(u); sl != nil {
		if eb := types.AsBasic(types.SafeUnderlying(sl.Elem)); eb != nil {
			return eb.Kind == types.Uint8
		}
	}
	return false
}

func offsetIsStruct(u types.Type) (ok bool) {
	ok = types.AsTCStruct(u) != nil
	return
}

func offsetEligibleType(t types.Type) (ok bool) {
	u := types.SafeUnderlying(t)
	_ = u
	if tt := types.AsBasic(u); tt != nil {
		return offsetScalarOrText(tt)
	}
	if tt := types.AsSlice(u); tt != nil {
		return offsetBytesType(tt.Type())
	}
	if tt := types.AsTCStruct(u); tt != nil {
		for i := int32(0); i < tt.NumFields(); i++ {
			fu := types.SafeUnderlying(tt.Field(i).Typ)
			_ = fu
			fb := types.AsBasic(fu)
			_ = fb
			isB := fb != nil
			_ = isB
			if isB {
				if !offsetScalarOrText(fb) {
					return false
				}
				continue
			}
			if !offsetBytesType(fu) {
				return false
			}
		}
		return true
	}
	return false
}

func (e *irEmitter) offsetFrameMax(t types.Type, dims []int64) (n int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).offsetFrameMax called on nil"))
	}
	if !offsetEligibleType(t) {
		return 0
	}
	n = 4 + typeDescSize(t)
	u := types.SafeUnderlying(t)
	_ = u
	if !offsetIsStruct(u) {
		if offsetBytesType(u) {
			c := budgetDim(dims, 0)
			_ = c
			if c == 0 {
				c = 4096
			}
			n += int32(c)
		}
		return n
	}
	st := types.AsTCStruct(u)
	_ = st
	isS := st != nil
	_ = isS
	if !isS {
		return 0
	}
	for i := int32(0); i < st.NumFields(); i++ {
		fu := types.SafeUnderlying(st.Field(i).Typ)
		_ = fu
		if !offsetBytesType(fu) {
			continue
		}
		c := budgetDim(budgetTagCounts([]byte(st.Tag(i))), 0)
		_ = c
		if c == 0 {
			c = 4096
		}
		n += int32(c)
	}
	return n
}

func (e *irEmitter) frameBudgetDepth(t types.Type, dims []int64, di int32, depth int32) (n int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).frameBudgetDepth called on nil"))
	}
	if depth > 48 {
		return 4096
	}
	if t == nil {
		return 4096
	}
	u := types.SafeUnderlying(t)
	_ = u
	if u == nil {
		u = t
	}
	if ut := types.AsBasic(u); ut != nil {
		if ut.Info&types.IsString != 0 {
			c := budgetDim(dims, di)
			_ = c
			if c == 0 {
				c = 4096
			}

			return int32(1 + 10 + c)
		}

		return budgetBasicWidth(ut.Kind)
	}
	if ut := types.AsSlice(u); ut != nil {
		if c := budgetDim(dims, di); c > 0 {
			return int32(1 + 10 + c*int64(e.frameBudgetDepth(ut.Elem, dims, di+1, depth+1)))
		}
		return 1 + 10 + 4096
	}
	if ut := types.AsArray(u); ut != nil {
		return int32(1 + 10 + ut.Len*int64(e.frameBudgetDepth(ut.Elem, dims, di+1, depth+1)))
	}
	if ut := types.AsPointer(u); ut != nil {
		return 1 + e.frameBudgetDepth(ut.Base, dims, di, depth+1)
	}
	if ut := types.AsTCMap(u); ut != nil {
		if c := budgetDim(dims, di); c > 0 {
			return int32(1 + 5 + c*int64(e.frameBudgetDepth(ut.Key, nil, 0, depth+1)+e.frameBudgetDepth(ut.Elem, nil, 0, depth+1)))
		}
		return 1 + 5 + 4096
	}
	if ut := types.AsTCStruct(u); ut != nil {
		n = 1 + 5
		for i := int32(0); i < ut.NumFields(); i++ {
			n += e.frameBudgetDepth(ut.Field(i).Typ, budgetTagCounts([]byte(ut.Tag(i))), 0, depth+1)
		}
		return n
	}
	if ut := types.AsTCChan(u); ut != nil {

	}
	if ut := types.AsTCInterface(u); ut != nil {

	}
	if ut := types.AsSignature(u); ut != nil {

	}
	if ut := types.AsTypeParam(u); ut != nil {

	}
	return 4096
}

func budgetDim(dims []int64, di int32) (n int64) {
	if di >= 0 && di < int32(int32(len(dims))) {
		return dims[di]
	}
	return 0
}

func budgetBasicWidth(k types.BasicKind) (n int32) {
	switch k {
	case types.Bool, types.Int8, types.Uint8:
		return 1
	case types.Int16, types.Uint16:
		return 2
	case types.Int32, types.Uint32, types.Float32:
		return 4
	}
	return 8
}

func budgetTagCounts(tag []byte) (dims []int64) {
	i := mxsrc.LIndex([]byte(tag), moxierun.Lit("cap:\""))
	_ = i
	if i < 0 {
		return nil
	}
	rest := []byte(tag[i+5:])
	_ = rest
	if j := mxsrc.LIndexByte([]byte(rest), '"'); j >= 0 {
		rest = []byte(rest[:j])
	}
	start := int32(0)
	_ = start
	n := int32(0)
	_ = n
	for k := int32(0); k <= int32(len(rest)); k++ {
		if k < int32(len(rest)) && rest[k] != ',' {
			continue
		}
		c := budgetParseCount([]byte(rest[start:k]))
		_ = c
		start = k + 1
		if c <= 0 {
			continue
		}
		if n >= int32(cap(dims)) {
			old := dims
			_ = old
			dims = make([]int64, n+4)
			for j := int32(0); j < n; j++ {
				dims[j] = old[j]
			}
			dims = moxierun.Resize(dims, n)
		}
		dims = moxierun.Resize(dims, n+1)
		dims[n] = c
		n++
	}
	return dims
}

func budgetParseCount(s []byte) (n int64) {
	s = mxsrc.LTrimSpace(s)
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int64(c-'0')
	}
	return n
}

func (e *irEmitter) frameNote(t types.Type, path []byte, tag []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).frameNote called on nil"))
	}
	return []byte(e.frameNoteDepth(t, []byte(path), []byte(tag), 0))
}

func (e *irEmitter) frameNoteDepth(t types.Type, path []byte, tag []byte, depth int32) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).frameNoteDepth called on nil"))
	}
	if depth > 48 {
		return moxierun.Lit("")
	}
	if t == nil {
		return moxierun.Lit("")
	}
	u := types.SafeUnderlying(t)
	_ = u
	if u == nil {
		u = t
	}
	if ut := types.AsBasic(u); ut != nil {
		if ut.Info&types.IsString != 0 {
			return []byte(capNoteEntry([]byte(path), []byte(tag)))
		}
	}
	if ut := types.AsSlice(u); ut != nil {
		if mxsrc.LIndex([]byte(tag), moxierun.Lit("cap:\"")) >= 0 || budgetElemIsByte(ut.Elem) {
			return []byte(capNoteEntry([]byte(path), []byte(tag)))
		}
		if sub := []byte(e.frameNoteDepth(ut.Elem, moxierun.Concat([]byte(path), moxierun.Lit("[]")), moxierun.Lit(""), depth+1)); int32(len(sub)) != 0 {
			return []byte(moxierun.ConcatN([][]byte{[]byte(capNoteEntry([]byte(path), []byte(tag))), moxierun.Lit("; "), []byte(sub)}))
		}
		return []byte(capNoteEntry([]byte(path), []byte(tag)))
	}
	if ut := types.AsArray(u); ut != nil {
		return []byte(e.frameNoteDepth(ut.Elem, []byte(path), []byte(tag), depth+1))
	}
	if ut := types.AsPointer(u); ut != nil {
		return []byte(e.frameNoteDepth(ut.Base, []byte(path), []byte(tag), depth+1))
	}
	if ut := types.AsTCMap(u); ut != nil {
		return []byte(capNoteEntry([]byte(path), []byte(tag)))
	}
	if ut := types.AsTCStruct(u); ut != nil {
		if int32(len(path)) == 0 {
			path = []byte(types.TypeString(t))
		}
		parts := moxierun.Lit("")
		_ = parts
		for i := int32(0); i < ut.NumFields(); i++ {
			sub := []byte(e.frameNoteDepth(ut.Field(i).Typ, moxierun.ConcatN([][]byte{[]byte(path), moxierun.Lit("."), []byte(ut.Field(i).Name)}), []byte(ut.Tag(i)), depth+1))
			_ = sub
			if int32(len(sub)) == 0 {
				continue
			}
			if int32(len(parts)) != 0 {
				parts = moxierun.ConcatN([][]byte{[]byte(parts), moxierun.Lit("; "), []byte(sub)})
			} else {
				parts = []byte(sub)
			}
		}
		return []byte(parts)
	}
	return moxierun.Lit("")
}

func capNoteEntry(path []byte, tag []byte) (s []byte) {
	i := mxsrc.LIndex([]byte(tag), moxierun.Lit("cap:\""))
	_ = i
	if i >= 0 {
		rest := []byte(tag[i+5:])
		_ = rest
		if j := mxsrc.LIndexByte([]byte(rest), '"'); j >= 0 {
			return []byte(moxierun.ConcatN([][]byte{[]byte(path), moxierun.Lit(" cap:\""), []byte(rest[:j]), moxierun.Lit("\"")}))
		}
	}
	return []byte(moxierun.Concat([]byte(path), moxierun.Lit(" unstated (4096)")))
}

func budgetElemIsByte(t types.Type) (ok bool) {
	u := types.SafeUnderlying(t)
	_ = u
	if u == nil {
		return false
	}
	b := types.AsBasic(u)
	_ = b
	isB := b != nil
	_ = isB
	return isB && b.Kind == types.Uint8
}

func (e *irEmitter) emitMakeEdge(m *SSAMakeEdge) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitMakeEdge called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	var inElem, outElem types.Type
	_ = inElem
	_ = outElem
	if st := types.AsTCStruct(types.SafeUnderlying(instantiatedUnder(m.Edges))); st != nil && (st.NumFields() == 3) {
		inElem = ssaChanElemType(st.Field(0).Typ)
		outElem = ssaChanElemType(st.Field(1).Typ)
	}
	inT := moxierun.Lit("i8")
	_ = inT
	if inElem != nil {
		if t := []byte(e.llvmType(inElem)); !moxierun.BytesEqual([]byte(t), moxierun.Lit("void")) && int32(len(t)) != 0 {
			inT = []byte(t)
		}
	}
	outT := moxierun.Lit("i8")
	_ = outT
	if outElem != nil {
		if t := []byte(e.llvmType(outElem)); !moxierun.BytesEqual([]byte(t), moxierun.Lit("void")) && int32(len(t)) != 0 {
			outT = []byte(t)
		}
	}
	e.nextReg++
	inSz := moxierun.Concat(moxierun.Lit("%mei"), []byte(irItoa(e.nextReg)))
	_ = inSz
	e.w(moxierun.Lit("  "))
	e.w(inSz)
	e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
	e.w(inT)
	e.w(moxierun.Lit(", ptr null, i32 1) to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	e.nextReg++
	outSz := moxierun.Concat(moxierun.Lit("%meo"), []byte(irItoa(e.nextReg)))
	_ = outSz
	e.w(moxierun.Lit("  "))
	e.w(outSz)
	e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
	e.w(outT)
	e.w(moxierun.Lit(", ptr null, i32 1) to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))

	if w := []byte(opaquePointerPath(inElem, 0)); int32(len(w)) != 0 {
		reportCompileError([]byte(opaquePointerCrossing(moxierun.Lit("edge receive element type"), inElem, []byte(w))))
	}
	if w := []byte(opaquePointerPath(outElem, 0)); int32(len(w)) != 0 {
		reportCompileError([]byte(opaquePointerCrossing(moxierun.Lit("edge send element type"), outElem, []byte(w))))
	}
	inBudget := int32(4096)
	_ = inBudget
	if inElem != nil {
		inBudget = e.frameBudget(inElem, nil, 0)
	}
	outBudget := int32(4096)
	_ = outBudget
	if outElem != nil {
		outBudget = e.frameBudget(outElem, nil, 0)
	}
	if inBudget > 16<<20 {
		reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("edge: "), []byte(types.TypeString(inElem)), moxierun.Lit(" has a frame budget over the 16MB maximum; reduce its cap dimensions")}))
		inBudget = 16 << 20
	}
	if outBudget > 16<<20 {
		reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("edge: "), []byte(types.TypeString(outElem)), moxierun.Lit(" has a frame budget over the 16MB maximum; reduce its cap dimensions")}))
		outBudget = 16 << 20
	}
	depth := []byte(e.sextToIpt(m.Size, []byte(e.operand(m.Size))))
	_ = depth
	e.w(moxierun.Lit("  call void @runtime.EdgeMake(ptr "))
	e.w([]byte(e.operand(m.Parent)))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(e.operand(m.Child)))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(inSz)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(irItoa(inBudget)))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(outSz)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(irItoa(outBudget)))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(depth))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.EdgeMake"), moxierun.Lit("void"), moxierun.ConcatN([][]byte{[]byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", ptr")}))
}
