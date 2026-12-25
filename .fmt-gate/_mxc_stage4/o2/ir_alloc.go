package main

import (
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"unsafe"
)

func (e *irEmitter) allocBlockTypeDesc(a *SSAAlloc) (td []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).allocBlockTypeDesc called on nil"))
	}
	t := func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(a)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()
	_ = t
	if t == nil {
		return moxierun.Lit("null")
	}
	if p := types.AsPointer(types.SafeUnderlying(t)); p != nil && (p.Base != nil) {
		t = p.Base
	}
	if b := types.AsBasic(types.SafeUnderlying(t)); b != nil && (b.Kind == types.Invalid || b.Kind == types.UntypedNil) {
		return moxierun.Lit("null")
	}
	e.collectTypeDesc(t)
	return []byte(irQuoteName([]byte(e.reflectTypeName(t))))
}

func (e *irEmitter) emitAlloc(a *SSAAlloc) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitAlloc called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(a))))
	_ = reg
	if at, ok := e.allocTypes.get(ssaMake(unsafe.Pointer(a))); ok && int32(len(at)) > 0 && at[0] == '[' {
		if a.Heap {
			ipt := []byte(e.intptrType())
			_ = ipt
			e.nextReg++
			sz := moxierun.Concat(moxierun.Lit("%ha"), []byte(irItoa(e.nextReg)))
			_ = sz
			e.w(moxierun.Lit("  "))
			e.w(sz)
			e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
			e.w([]byte(at))
			e.w(moxierun.Lit(", ptr null, i32 1) to "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = call ptr @runtime.alloc("))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w(sz)
			e.w(moxierun.Lit(", ptr null, ptr "))
			e.w([]byte(e.allocBlockTypeDesc(a)))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.alloc"), moxierun.Lit("ptr"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, ptr")))
			e.emitLogAlloc(sz)
		} else {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = alloca "))
			e.w([]byte(at))
			e.w(moxierun.Lit("\n"))
			if !a.NoZero {
				e.emitZeroInit([]byte(reg), []byte(at))
			}
		}
		return
	}
	if at, ok := e.allocTypes.get(ssaMake(unsafe.Pointer(a))); ok && !a.Heap && int32(len(at)) > 0 && at[0] == '{' {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = alloca "))
		e.w([]byte(at))
		e.w(moxierun.Lit("\n"))
		if !a.NoZero {
			e.emitZeroInit([]byte(reg), []byte(at))
		}
		return
	}
	elemType := []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(a)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = elemType
	nilElem := false
	_ = nilElem
	if p := types.AsPointer(types.SafeUnderlying(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(a)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}())); p != nil {
		if p.Base != nil {
			elemType = []byte(e.llvmType(p.Base))
			if b := types.AsBasic(types.SafeUnderlying(p.Base)); b != nil && (b.Kind == types.Invalid || b.Kind == types.UntypedNil) {
				elemType = moxierun.Lit("ptr")
			}
		} else {
			nilElem = true
		}
	}
	isDoublePtr := false
	_ = isDoublePtr
	if p := types.AsPointer(types.SafeUnderlying(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(a)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}())); p != nil && (p.Base != nil) {
		if types.AsPointer(types.SafeUnderlying(p.Base)) != nil {
			isDoublePtr = true
		}
	}
	if isDoublePtr && moxierun.BytesEqual([]byte(elemType), moxierun.Lit("ptr")) {
		e.allocTypes.set(ssaMake(unsafe.Pointer(a)), []byte(elemType))
	} else if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("void")) {
		inferred := []byte(e.inferAllocTypeFromStores(a))
		_ = inferred
		elemType = []byte(inferred)
		e.allocTypes.set(ssaMake(unsafe.Pointer(a)), []byte(elemType))
	} else if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("ptr")) && nilElem {
		inferred := []byte(e.inferAllocTypeFromStores(a))
		_ = inferred
		if !moxierun.BytesEqual([]byte(inferred), moxierun.Lit("ptr")) && (int32(len(inferred)) == 0 || inferred[0] != '{') {
			elemType = []byte(inferred)
		}
		e.allocTypes.set(ssaMake(unsafe.Pointer(a)), []byte(elemType))
	} else {
		isSimple := moxierun.BytesEqual([]byte(elemType), moxierun.Lit("i1")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("i8")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("i16")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("i32")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("i64")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("float")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("ptr"))
		_ = isSimple
		if !isSimple {
			override := []byte(e.inferAllocTypeFromStores(a))
			_ = override
			if !moxierun.BytesEqual([]byte(override), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(override), []byte(elemType)) {
				bothScalar := int32(len(elemType)) > 0 && elemType[0] == 'i' && int32(len(override)) > 0 && override[0] == 'i'
				_ = bothScalar
				isFloatToInt := (moxierun.BytesEqual([]byte(elemType), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("float"))) && int32(len(override)) > 0 && override[0] == 'i'
				_ = isFloatToInt
				isScalarToAgg := int32(len(elemType)) > 0 && (elemType[0] == 'i' || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("float"))) && int32(len(override)) > 0 && override[0] == '{'
				_ = isScalarToAgg
				isAggToScalar := int32(len(elemType)) > 0 && elemType[0] == '{' && int32(len(override)) > 0 && (override[0] == 'i' || moxierun.BytesEqual([]byte(override), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(override), moxierun.Lit("float")))
				_ = isAggToScalar
				if !bothScalar && !isFloatToInt && !isAggToScalar {
					elemType = []byte(override)
					e.allocTypes.set(ssaMake(unsafe.Pointer(a)), []byte(elemType))
				}
			}
		}
	}

	sst := []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(a)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = sst
	if (!moxierun.BytesEqual([]byte(sst), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(sst), moxierun.Lit("ptr")) && int32(len(sst)) > 0 && sst[0] == '{') || moxierun.BytesEqual([]byte(sst), moxierun.Lit("ptr")) {
		ei := []byte(elemType)
		_ = ei
		if moxierun.BytesEqual([]byte(sst), moxierun.Lit("ptr")) {

			inf := []byte(e.inferAllocTypeFromCallArgs(a))
			_ = inf
			ei2 := moxierun.BytesEqual([]byte(ei), moxierun.Lit("i1")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("i8")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("i16")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("i32")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("i64")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("float")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("double"))
			_ = ei2
			if int32(len(inf)) != 0 && inf[0] == '{' && ei2 {
				elemType = []byte(inf)
				e.allocTypes.set(ssaMake(unsafe.Pointer(a)), []byte(inf))
			}
		} else if moxierun.BytesEqual([]byte(ei), moxierun.Lit("i1")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("i8")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("i16")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("i32")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("i64")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("float")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(ei), moxierun.Lit("ptr")) {
			elemType = []byte(sst)
			e.allocTypes.set(ssaMake(unsafe.Pointer(a)), []byte(sst))
		}
	}
	isSimple2 := moxierun.BytesEqual([]byte(elemType), moxierun.Lit("i1")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("i8")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("i16")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("i32")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("i64")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("float")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(elemType), moxierun.Lit("ptr"))
	_ = isSimple2
	if !isDoublePtr && !isSimple2 {
		if faType := []byte(e.inferAllocTypeFromFieldAddrs(a, []byte(elemType))); int32(len(faType)) != 0 {
			retType := []byte(e.inferAllocTypeFromReturn(a))
			_ = retType
			callType := []byte(e.inferAllocTypeFromCallArgs(a))
			_ = callType
			best := []byte(faType)
			_ = best
			if int32(len(retType)) != 0 && int32(len(retType)) > int32(len(best)) {
				best = []byte(retType)
			}
			if int32(len(callType)) != 0 && int32(len(callType)) > int32(len(best)) {
				best = []byte(callType)
			}
			if !moxierun.BytesEqual([]byte(elemType), []byte(best)) {
				elemType = []byte(best)
				e.allocTypes.set(ssaMake(unsafe.Pointer(a)), []byte(elemType))
			}
		}
	}

	sst2 := []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(a)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = sst2
	if !moxierun.BytesEqual([]byte(sst2), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(sst2), moxierun.Lit("ptr")) && int32(len(sst2)) > 0 && sst2[0] == '{' {
		ei2 := []byte(elemType)
		_ = ei2
		if moxierun.BytesEqual([]byte(ei2), moxierun.Lit("i1")) || moxierun.BytesEqual([]byte(ei2), moxierun.Lit("i8")) || moxierun.BytesEqual([]byte(ei2), moxierun.Lit("i16")) || moxierun.BytesEqual([]byte(ei2), moxierun.Lit("i32")) || moxierun.BytesEqual([]byte(ei2), moxierun.Lit("i64")) || moxierun.BytesEqual([]byte(ei2), moxierun.Lit("float")) || moxierun.BytesEqual([]byte(ei2), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(ei2), moxierun.Lit("ptr")) {
			elemType = []byte(sst2)
			e.allocTypes.set(ssaMake(unsafe.Pointer(a)), []byte(sst2))
		}
	}
	if a.Heap {
		ipt := []byte(e.intptrType())
		_ = ipt
		e.nextReg++
		sz := moxierun.Concat(moxierun.Lit("%ha"), []byte(irItoa(e.nextReg)))
		_ = sz
		e.w(moxierun.Lit("  "))
		e.w(sz)
		e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
		e.w([]byte(elemType))
		e.w(moxierun.Lit(", ptr null, i32 1) to "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = call ptr @runtime.alloc("))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w(sz)
		e.w(moxierun.Lit(", ptr null, ptr "))
		e.w([]byte(e.allocBlockTypeDesc(a)))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.alloc"), moxierun.Lit("ptr"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, ptr")))
		e.emitLogAlloc(sz)
	} else {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = alloca "))
		e.w([]byte(elemType))
		e.w(moxierun.Lit("\n"))
		if a.NoZero {

		} else if int32(len(elemType)) > 0 && (elemType[0] == '[' || elemType[0] == '{') {
			e.emitZeroInit([]byte(reg), []byte(elemType))
		} else {
			e.w(moxierun.Lit("  store "))
			e.w([]byte(elemType))
			e.w(moxierun.Lit(" zeroinitializer, ptr "))
			e.w([]byte(reg))
			e.w(moxierun.Lit("\n"))
		}
	}
}

func (e *irEmitter) inferAllocTypeFromStores(a *SSAAlloc) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).inferAllocTypeFromStores called on nil"))
	}

	var stores []unsafe.Pointer
	_ = stores
	if si := e.devByAddr.slotOf([]byte(func() []byte {
		__moxie_recv := (ssaMake(unsafe.Pointer(a)))
		_ = __moxie_recv
		return __moxie_recv.SSAName()
	}())); si >= 0 {
		stores = e.devByAddr.vals[si]
	}
	for _, svp := range stores {
		_ = svp
		sv := (*SSAStore)(svp)
		_ = sv
		if at, ok2 := e.allocTypes.get(sv.Val); ok2 && !moxierun.BytesEqual([]byte(at), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(at), moxierun.Lit("void")) {
			return []byte(at)
		}
		vt := []byte(e.llvmType((sv.Val).SSAType()))
		_ = vt
		if !moxierun.BytesEqual([]byte(vt), moxierun.Lit("void")) && int32(len(vt)) != 0 {
			return []byte(vt)
		}
		if call := (*SSACall)(asSSACall(sv.Val)); call != nil {
			if b2 := (*SSABuiltin)(asSSABuiltin(call.Call.Value)); b2 != nil && moxierun.BytesEqual([]byte(func() []byte {
				__moxie_recv := (ssaMake(unsafe.Pointer(b2)))
				_ = __moxie_recv
				return __moxie_recv.SSAName()
			}()), moxierun.Lit("push")) {
				return []byte(e.sliceType())
			}
		}
		if (*SSASlice)(asSSASlice(sv.Val)) != nil {
			return []byte(e.sliceType())
		}
		if (*SSAMakeSlice)(asSSAMakeSlice(sv.Val)) != nil {
			return []byte(e.sliceType())
		}
	}
	return moxierun.Lit("ptr")
}

func (e *irEmitter) inferAllocTypeFromReturn(a *SSAAlloc) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).inferAllocTypeFromReturn called on nil"))
	}

	ri, found := e.retLoadIdx.Get([]byte(func() []byte {
		__moxie_recv := (ssaMake(unsafe.Pointer(a)))
		_ = __moxie_recv
		return __moxie_recv.SSAName()
	}()))
	_ = ri
	_ = found
	if !found {
		return moxierun.Lit("")
	}
	sig := e.curFunc.Signature
	_ = sig
	if sig != nil && sig.Results != nil && ri < sig.Results.Len() {
		rt := []byte(e.llvmType(sig.Results.At(ri).Typ))
		_ = rt
		if !moxierun.BytesEqual([]byte(rt), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(rt), moxierun.Lit("ptr")) && int32(len(rt)) != 0 {
			return []byte(rt)
		}
	}
	return moxierun.Lit("")
}

func (e *irEmitter) inferAllocTypeFromCallArgs(a *SSAAlloc) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).inferAllocTypeFromCallArgs called on nil"))
	}

	loadNames := strlist{}
	_ = loadNames
	var loads [][]byte
	_ = loads
	if li := e.mulByBase.slotOf([]byte(func() []byte {
		__moxie_recv := (ssaMake(unsafe.Pointer(a)))
		_ = __moxie_recv
		return __moxie_recv.SSAName()
	}())); li >= 0 {
		loads = e.mulByBase.vals[li]
	}
	for _, ln := range loads {
		_ = ln
		if !hasString(loadNames, []byte(ln)) {
			loadNames.add([]byte(ln))
		}
	}
	if int32(len(loadNames)) == 0 {
		return moxierun.Lit("")
	}
	for _, call := range e.calls {
		_ = call
		callee := call.Call.Value
		_ = callee
		if ssaIsNil(callee) {
			continue
		}
		var sig *types.Signature
		_ = sig
		if cfn := (*SSAFunction)(asSSAFunction(callee)); cfn != nil && (cfn != nil && cfn.Signature != nil) {
			sig = cfn.Signature
		} else {
			sig = types.AsSignature(types.SafeUnderlying((callee).SSAType()))
		}
		if sig == nil || sig.Params == nil {
			continue
		}
		recvOff := int32(0)
		_ = recvOff
		if sig.Recv != nil {
			recvOff = 1
		}
		for __moxie_i, arg := range call.Call.Args {
			_ = __moxie_i
			_ = arg
			var i int32 = int32(__moxie_i)
			_ = i
			if ssaIsNil(arg) {
				continue
			}
			if !hasString(loadNames, []byte((arg).SSAName())) {
				continue
			}
			var sigIdx int32 = i - recvOff
			_ = sigIdx
			if sigIdx < 0 || sigIdx >= sig.Params.Len() {
				continue
			}
			pt := []byte(e.llvmType(sig.Params.At(sigIdx).Typ))
			_ = pt
			if !moxierun.BytesEqual([]byte(pt), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(pt), moxierun.Lit("ptr")) && int32(len(pt)) != 0 && int32(len(pt)) > 0 && pt[0] == '{' {
				return []byte(pt)
			}
		}
	}
	return moxierun.Lit("")
}

func (e *irEmitter) inferAllocTypeFromFieldAddrs(a *SSAAlloc, baseType []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).inferAllocTypeFromFieldAddrs called on nil"))
	}
	allocName := []byte(func() []byte {
		__moxie_recv := (ssaMake(unsafe.Pointer(a)))
		_ = __moxie_recv
		return __moxie_recv.SSAName()
	}())
	_ = allocName
	var maxField int32 = -1
	_ = maxField
	fieldTypes := strByI32{}
	_ = fieldTypes
	var muls [][]byte
	_ = muls
	if mi := e.mulByBase.slotOf([]byte(allocName)); mi >= 0 {
		muls = e.mulByBase.vals[mi]
	}
	bases := make([][]byte, 1+int32(int32(len(muls))))
	_ = bases
	bases[0] = allocName
	for __moxie_i, mn := range muls {
		_ = __moxie_i
		_ = mn
		var i int32 = int32(__moxie_i)
		_ = i
		bases[i+1] = mn
	}
	for _, base := range bases {
		_ = base
		var fas []unsafe.Pointer
		_ = fas
		if fi := e.faByBase.slotOf([]byte(base)); fi >= 0 {
			fas = e.faByBase.vals[fi]
		}
		for _, fap := range fas {
			_ = fap
			fa := (*SSAFieldAddr)(fap)
			_ = fa
			if fa.Field > maxField {
				maxField = fa.Field
			}
			faName := []byte(func() []byte {
				__moxie_recv := (ssaMake(unsafe.Pointer(fa)))
				_ = __moxie_recv
				return __moxie_recv.SSAName()
			}())
			_ = faName
			var stores []unsafe.Pointer
			_ = stores
			if si := e.devByAddr.slotOf([]byte(faName)); si >= 0 {
				stores = e.devByAddr.vals[si]
			}
			for _, svp := range stores {
				_ = svp
				sv := (*SSAStore)(svp)
				_ = sv
				ft := []byte(e.llvmType((sv.Val).SSAType()))
				_ = ft
				if !moxierun.BytesEqual([]byte(ft), moxierun.Lit("void")) && int32(len(ft)) != 0 {
					fieldTypes.set(fa.Field, []byte(ft))
				}
			}
			var lds []unsafe.Pointer
			_ = lds
			if li := e.ldByName.slotOf([]byte(faName)); li >= 0 {
				lds = e.ldByName.vals[li]
			}
			for _, ldp := range lds {
				_ = ldp
				ld := (*SSAUnOp)(ldp)
				_ = ld
				if ld.Op != OpMul || ssaIsNil(ld.X) {
					continue
				}
				ft := []byte(e.llvmType(func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(ld)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}()))
				_ = ft
				if !moxierun.BytesEqual([]byte(ft), moxierun.Lit("void")) && int32(len(ft)) != 0 && !moxierun.BytesEqual([]byte(ft), moxierun.Lit("ptr")) {
					if _, exists := fieldTypes.get(fa.Field); !exists {
						fieldTypes.set(fa.Field, []byte(ft))
					}
				}
			}

			if fa.typ != nil {
				if p := types.AsPointer(types.SafeUnderlying(fa.typ)); p != nil && (p.Base != nil) {
					ft := []byte(e.llvmType(p.Base))
					_ = ft
					if !moxierun.BytesEqual([]byte(ft), moxierun.Lit("void")) && int32(len(ft)) != 0 && !moxierun.BytesEqual([]byte(ft), moxierun.Lit("ptr")) {
						fieldTypes.set(fa.Field, []byte(ft))
					}
				}
			}
		}
	}
	if maxField < 0 {
		return moxierun.Lit("")
	}
	baseFields := parseStructFields([]byte(baseType))
	_ = baseFields
	var top int32 = maxField
	_ = top
	if int32(len(baseFields))-1 > top {
		top = int32(len(baseFields)) - 1
	}
	s = moxierun.Lit("{")
	for i := int32(0); i <= top; i++ {
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(", "))
		}
		ft, ok := fieldTypes.get(i)
		_ = ft
		_ = ok
		if !ok {
			if i < int32(len(baseFields)) && int32(len(baseFields[i])) != 0 {
				ft = []byte(baseFields[i])
			} else {
				ft = moxierun.Lit("ptr")
			}
		} else if i < int32(len(baseFields)) && int32(len(baseFields[i])) != 0 {
			bw := irParseIntWidth([]byte(baseFields[i]))
			_ = bw
			fw := irParseIntWidth([]byte(ft))
			_ = fw
			if bw > 0 && fw > 0 && bw > fw {
				ft = []byte(baseFields[i])
			}
		}
		s = moxierun.Concat([]byte(s), []byte(ft))
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit("}")))
}

func (e *irEmitter) emitZeroReg(reg []byte, typ types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitZeroReg called on nil"))
	}
	rt := []byte(e.llvmType(typ))
	_ = rt
	if moxierun.BytesEqual([]byte(rt), moxierun.Lit("void")) || int32(len(rt)) == 0 {
		rt = moxierun.Lit("i32")
	}
	if moxierun.BytesEqual([]byte(rt), moxierun.Lit("ptr")) {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" = inttoptr "), []byte(e.intptrType()), moxierun.Lit(" 0 to ptr\n")}))
	} else if moxierun.BytesEqual([]byte(rt), moxierun.Lit("i1")) {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = add i1 false, false\n"))
	} else if e.intBits([]byte(rt)) > 0 {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = add "))
		e.w([]byte(rt))
		e.w(moxierun.Lit(" 0, 0\n"))
	} else if int32(len(rt)) > 0 && (rt[0] == '{' || rt[0] == '[') {
		e.nextReg++
		tmp := moxierun.Concat(moxierun.Lit("%zr"), []byte(irItoa(e.nextReg)))
		_ = tmp
		e.w(moxierun.Lit("  "))
		e.w(tmp)
		e.w(moxierun.Lit(" = alloca "))
		e.w([]byte(rt))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  store "))
		e.w([]byte(rt))
		e.w(moxierun.Lit(" zeroinitializer, ptr "))
		e.w(tmp)
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(rt))
		e.w(moxierun.Lit(", ptr "))
		e.w(tmp)
		e.w(moxierun.Lit("\n"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = add i32 0, 0\n"))
	}
}
