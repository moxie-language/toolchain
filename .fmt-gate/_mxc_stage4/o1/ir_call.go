package main

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"unsafe"
)

func (e *irEmitter) emitUnOp(u *SSAUnOp) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitUnOp called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(u))))
	_ = reg
	if u.Op == OpMul {
		loadType := []byte(e.llvmType(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(u)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()))
		_ = loadType
		if moxierun.BytesEqual([]byte(loadType), moxierun.Lit("void")) {
			if at, ok := e.allocTypes.get(u.X); ok {
				loadType = []byte(at)
			} else if a := (*SSAAlloc)(asSSAAlloc(u.X)); a != nil {
				loadType = []byte(e.inferAllocTypeFromStores(a))
			} else {
				loadType = moxierun.Lit("ptr")
			}
			e.allocTypes.set(ssaMake(unsafe.Pointer(u)), []byte(loadType))
		}
		if moxierun.BytesEqual([]byte(loadType), moxierun.Lit("ptr")) {
			if ia := (*SSAIndexAddr)(asSSAIndexAddr(u.X)); ia != nil {
				baseU := types.SafeUnderlying((ia.X).SSAType())
				_ = baseU
				if sl := types.AsSlice(baseU); sl != nil && (sl.Elem != nil) {
					et := []byte(e.llvmType(sl.Elem))
					_ = et
					if !moxierun.BytesEqual([]byte(et), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(et), moxierun.Lit("ptr")) {
						loadType = []byte(et)
					}
				} else if b := types.AsBasic(baseU); b != nil && (b.Info&types.IsString != 0) {
					loadType = moxierun.Lit("i8")
				} else {
					et := []byte(e.llvmType(func() types.Type {
						__moxie_recv := (ssaMake(unsafe.Pointer(ia)))
						_ = __moxie_recv
						return __moxie_recv.SSAType()
					}()))
					_ = et
					if p2 := types.AsPointer(types.SafeUnderlying(func() types.Type {
						__moxie_recv := (ssaMake(unsafe.Pointer(ia)))
						_ = __moxie_recv
						return __moxie_recv.SSAType()
					}())); p2 != nil && (p2.Base != nil) {
						et = []byte(e.llvmType(p2.Base))
					}
					if moxierun.BytesEqual([]byte(et), moxierun.Lit("void")) {
						et = moxierun.Lit("i8")
					}
					if !moxierun.BytesEqual([]byte(et), moxierun.Lit("ptr")) {
						loadType = []byte(et)
					}
				}
			}
			if fa := (*SSAFieldAddr)(asSSAFieldAddr(u.X)); fa != nil {
				baseType := []byte(e.resolveFieldAddrBase(fa))
				_ = baseType
				ft := []byte(extractTupleField([]byte(baseType), fa.Field))
				_ = ft
				if int32(len(ft)) != 0 && !moxierun.BytesEqual([]byte(ft), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(ft), moxierun.Lit("void")) {
					loadType = []byte(ft)
				}
			}
		}
		if (*SSAIndexAddr)(asSSAIndexAddr(u.X)) != nil && int32(len(loadType)) > 0 && loadType[0] == '[' {
			if at, ok2 := e.allocTypes.get(u.X); ok2 && !moxierun.BytesEqual([]byte(at), []byte(loadType)) {
				loadType = []byte(at)
				e.allocTypes.set(ssaMake(unsafe.Pointer(u)), []byte(loadType))
			}
		}
		isGlobalLoad := false
		_ = isGlobalLoad
		if g := (*SSAGlobal)(asSSAGlobal(u.X)); g != nil {
			loadType = []byte(e.resolveGlobalDeclType(g))
			isGlobalLoad = true
		}
		if !isGlobalLoad {
			if at, ok := e.allocTypes.get(u.X); ok && !moxierun.BytesEqual([]byte(at), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(at), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(at), []byte(loadType)) {
				bothScalar := int32(len(loadType)) > 0 && loadType[0] == 'i' && int32(len(at)) > 0 && at[0] == 'i'
				_ = bothScalar
				isArrayElem := int32(len(at)) > 0 && at[0] == '[' && int32(len(loadType)) > 0 && loadType[0] != '{' && !moxierun.BytesEqual([]byte(loadType), []byte(at))
				_ = isArrayElem
				bothAgg := int32(len(loadType)) > 0 && loadType[0] == '{' && int32(len(at)) > 0 && at[0] == '{'
				_ = bothAgg
				isAggToScalar := int32(len(loadType)) > 0 && loadType[0] == '{' && int32(len(at)) > 0 && (at[0] == 'i' || moxierun.BytesEqual([]byte(at), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(at), moxierun.Lit("float")))
				_ = isAggToScalar
				if !bothScalar && !isArrayElem && !bothAgg && !isAggToScalar {
					loadType = []byte(at)
					e.allocTypes.set(ssaMake(unsafe.Pointer(u)), []byte(loadType))
				}
			}
		}
		addr := []byte(e.operand(u.X))
		_ = addr
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(loadType))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(addr))
		e.w(moxierun.Lit("\n"))
		e.setRegType(ssaMake(unsafe.Pointer(u)), []byte(reg), []byte(loadType))
		return
	}
	valType := []byte(e.llvmType((u.X).SSAType()))
	_ = valType
	resolved := []byte(e.resolvedType(u.X, []byte(valType)))
	_ = resolved
	if !moxierun.BytesEqual([]byte(resolved), []byte(valType)) {
		valType = []byte(resolved)
	}
	if moxierun.BytesEqual([]byte(valType), moxierun.Lit("void")) || int32(len(valType)) == 0 {
		resType := []byte(e.llvmType(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(u)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()))
		_ = resType
		if !moxierun.BytesEqual([]byte(resType), moxierun.Lit("void")) && int32(len(resType)) != 0 {
			valType = []byte(resType)
		} else {
			valType = moxierun.Lit("i32")
		}
	}
	val := []byte(e.operand(u.X))
	_ = val
	if u.Op == OpSub {
		isFloat := false
		_ = isFloat
		if b := types.AsBasic(types.SafeUnderlying((u.X).SSAType())); b != nil {
			isFloat = b.Info&types.IsFloat != 0
		}
		if !isFloat && (moxierun.BytesEqual([]byte(valType), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(valType), moxierun.Lit("float"))) {
			isFloat = true
		}
		if !isFloat && isConstOperand([]byte(val)) && looksLikeFloat([]byte(val)) {
			isFloat = true
			resType := []byte(e.llvmType(func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(u)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}()))
			_ = resType
			if moxierun.BytesEqual([]byte(resType), moxierun.Lit("float")) || moxierun.BytesEqual([]byte(resType), moxierun.Lit("double")) {
				valType = []byte(resType)
			} else {
				valType = moxierun.Lit("double")
			}
		}
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		if isFloat {
			e.w(moxierun.Lit(" = fneg "))
			e.w([]byte(valType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit("\n"))
			e.setRegType(ssaMake(unsafe.Pointer(u)), []byte(reg), []byte(valType))
		} else {
			e.w(moxierun.Lit(" = sub "))
			e.w([]byte(valType))
			e.w(moxierun.Lit(" 0, "))
			e.w([]byte(val))
			e.w(moxierun.Lit("\n"))
		}
		return
	}
	if u.Op == OpNot || u.Op == OpXor {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = xor "))
		e.w([]byte(valType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", -1\n"))
		return
	}
	if u.Op == OpArrow {
		e.emitChanRecv(u)
		return
	}
	e.w(moxierun.Lit("  ; unsupported unop op="))
	e.w([]byte(u.Op.String()))
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) callArgType(arg SSAValue, sig *types.Signature, i int32) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).callArgType called on nil"))
	}
	if (*SSAFreeVar)(asSSAFreeVar(arg)) != nil {
		return moxierun.Lit("ptr")
	}
	if (*SSAIndexAddr)(asSSAIndexAddr(arg)) != nil {
		return moxierun.Lit("ptr")
	}
	if (*SSAGlobal)(asSSAGlobal(arg)) != nil {

		return moxierun.Lit("ptr")
	}
	t := []byte(e.llvmType((arg).SSAType()))
	_ = t
	if (*SSAAlloc)(asSSAAlloc(arg)) == nil {
		resolved := []byte(e.resolvedType(arg, []byte(t)))
		_ = resolved
		if !moxierun.BytesEqual([]byte(resolved), []byte(t)) {
			t = []byte(resolved)
		}
	}

	if k := (*SSAConst)(asSSAConst(arg)); k != nil && (k != nil && sig != nil && sig.Params != nil) {
		if types.AsConstInt(k.val) != nil {
			sigIdx := i
			_ = sigIdx
			if sig.Recv != nil {
				sigIdx = i - 1
			}
			if sigIdx >= 0 && sigIdx < sig.Params.Len() {
				sigT := []byte(e.llvmType(sig.Params.At(sigIdx).Typ))
				_ = sigT
				if e.intBits([]byte(sigT)) > 0 {
					return []byte(sigT)
				}
			}
		}
	}
	if (moxierun.BytesEqual([]byte(t), moxierun.Lit("ptr")) || moxierun.BytesEqual([]byte(t), moxierun.Lit("i1"))) && sig != nil && sig.Params != nil {
		isCall := (*SSACall)(asSSACall(arg)) != nil
		_ = isCall
		isAlloc := (*SSAAlloc)(asSSAAlloc(arg)) != nil
		_ = isAlloc
		if !isCall && !isAlloc {
			sigIdx := i
			_ = sigIdx
			if sig.Recv != nil {
				sigIdx = i - 1
			}
			if sigIdx >= 0 && sigIdx < sig.Params.Len() {
				sigT := []byte(e.llvmType(sig.Params.At(sigIdx).Typ))
				_ = sigT
				if !moxierun.BytesEqual([]byte(sigT), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(sigT), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(sigT), moxierun.Lit("i1")) && int32(len(sigT)) != 0 {
					return []byte(sigT)
				}
			}
		}
	}
	if moxierun.BytesEqual([]byte(t), moxierun.Lit("ptr")) || moxierun.BytesEqual([]byte(t), moxierun.Lit("i1")) {
		if load := (*SSAUnOp)(asSSAUnOp(arg)); load != nil && (load != nil && load.Op == OpMul) {
			if g := (*SSAGlobal)(asSSAGlobal(load.X)); g != nil {
				if gt, ok3 := e.globalTypes.get2([]byte(e.globalName(g))); ok3 {
					return []byte(gt)
				}
			}
		}
	}
	if !moxierun.BytesEqual([]byte(t), moxierun.Lit("void")) {
		return []byte(t)
	}
	if sig != nil && sig.Params != nil {
		sigIdx := i
		_ = sigIdx
		if sig.Recv != nil {
			sigIdx = i - 1
		}
		if sigIdx >= 0 && sigIdx < sig.Params.Len() {
			return []byte(e.llvmType(sig.Params.At(sigIdx).Typ))
		}
	}
	return moxierun.Lit("ptr")
}

func (e *irEmitter) callParamType(sig *types.Signature, i int32) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).callParamType called on nil"))
	}
	if sig == nil || sig.Params == nil {
		return moxierun.Lit("")
	}
	sigIdx := i
	_ = sigIdx
	if sig.Recv != nil {
		sigIdx = i - 1
	}
	if sigIdx < 0 || sigIdx >= sig.Params.Len() {
		return moxierun.Lit("")
	}
	return []byte(e.llvmType(sig.Params.At(sigIdx).Typ))
}

func (e *irEmitter) coerceIntArg(arg SSAValue, at []byte, pt []byte, av []byte) (out []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).coerceIntArg called on nil"))
	}
	if int32(len(at)) == 0 || int32(len(pt)) == 0 || moxierun.BytesEqual([]byte(at), moxierun.Lit("void")) || moxierun.BytesEqual([]byte(pt), moxierun.Lit("void")) || moxierun.BytesEqual([]byte(at), moxierun.Lit("i1")) || moxierun.BytesEqual([]byte(pt), moxierun.Lit("i1")) {
		return []byte(av)
	}
	sb := e.intBits([]byte(at))
	_ = sb
	db := e.intBits([]byte(pt))
	_ = db
	if sb <= 0 || db <= 0 || sb == db {
		return []byte(av)
	}
	op := moxierun.Lit("sext")
	_ = op
	if b := types.AsBasic(types.SafeUnderlying((arg).SSAType())); b != nil && (b.Info&types.IsUnsigned != 0) {
		op = moxierun.Lit("zext")
	}
	if sb > db {
		op = moxierun.Lit("trunc")
	}
	e.nextReg++
	r := moxierun.Concat(moxierun.Lit("%ca"), []byte(irItoa(e.nextReg)))
	_ = r
	e.w(moxierun.Lit("  "))
	e.w(r)
	e.w(moxierun.Lit(" = "))
	e.w(op)
	e.w(moxierun.Lit(" "))
	e.w([]byte(at))
	e.w(moxierun.Lit(" "))
	e.w([]byte(av))
	e.w(moxierun.Lit(" to "))
	e.w([]byte(pt))
	e.w(moxierun.Lit("\n"))
	return []byte(r)
}

func (e *irEmitter) callArgTexts(args []SSAValue, sig *types.Signature) (out strlist) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).callArgTexts called on nil"))
	}
	out = make([][]byte, 0, int32(len(args)))
	for i := int32(0); i < int32(int32(len(args))); i++ {
		arg := args[i]
		_ = arg
		if ssaIsNil(arg) {
			out.add(moxierun.Lit("ptr null"))
			continue
		}
		at := []byte(e.callArgType(arg, sig, i))
		_ = at
		av := []byte(e.operand(arg))
		_ = av
		if pt := []byte(e.callParamType(sig, i)); int32(len(pt)) != 0 && !moxierun.BytesEqual([]byte(at), []byte(pt)) && e.intBits([]byte(at)) > 0 && e.intBits([]byte(pt)) > 0 {
			av = []byte(e.coerceIntArg(arg, []byte(at), []byte(pt), []byte(av)))
			at = []byte(pt)
		}
		if moxierun.BytesEqual([]byte(av), moxierun.Lit("null")) && !moxierun.BytesEqual([]byte(at), moxierun.Lit("ptr")) {
			av = moxierun.Lit("zeroinitializer")
		}
		out.add(moxierun.ConcatN([][]byte{[]byte(at), moxierun.Lit(" "), []byte(av)}))
	}
	return
}

func (e *irEmitter) callSig(c *SSACall) (s *types.Signature) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).callSig called on nil"))
	}
	if fn := (*SSAFunction)(asSSAFunction(c.Call.Value)); fn != nil && (fn != nil && fn.Signature != nil) {
		return fn.Signature
	}
	if sig := types.AsSignature(types.SafeUnderlying((c.Call.Value).SSAType())); sig != nil {
		return sig
	}
	return nil
}

func (e *irEmitter) emitCall(c *SSACall) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitCall called on nil"))
	}
	if b := (*SSABuiltin)(asSSABuiltin(c.Call.Value)); b != nil {
		e.emitBuiltinCall(c, b)
		return
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(c))))
	_ = reg
	retType := []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(c)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = retType
	isVoid := moxierun.BytesEqual([]byte(retType), moxierun.Lit("void"))
	_ = isVoid
	sig := e.callSig(c)
	_ = sig

	if fn := (*SSAFunction)(asSSAFunction(c.Call.Value)); fn != nil && (fn != nil && fn.Pkg != nil && fn.Pkg.Pkg != nil && moxierun.BytesEqual([]byte(fn.Pkg.Pkg.Path), moxierun.Lit("runtime")) && moxierun.BytesEqual([]byte(fn.name), moxierun.Lit("supportsRecover"))) {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = or i1 0, 1\n"))
		e.setRegType(ssaMake(unsafe.Pointer(c)), []byte(reg), moxierun.Lit("i1"))
		return
	}

	if fn := (*SSAFunction)(asSSAFunction(c.Call.Value)); fn != nil {
		if !e.isPkgFunc(fn) {
			e.declareExternalFunc(fn)
		}
		useSret2 := needsSret([]byte(retType))
		_ = useSret2
		sretTmp2 := moxierun.Lit("")
		_ = sretTmp2
		if useSret2 {
			e.nextReg++
			sretTmp2 = moxierun.Concat(moxierun.Lit("%sret."), []byte(irItoa(e.nextReg)))
			e.w(moxierun.Lit("  "))
			e.w(sretTmp2)
			e.w(moxierun.Lit(" = alloca "))
			e.w([]byte(retType))
			e.w(moxierun.Lit("\n"))
		}

		argTexts := e.callArgTexts(c.Call.Args, sig)
		_ = argTexts
		if useSret2 {
			e.w(moxierun.Lit("  call void "))
		} else {

			prefix := moxierun.Lit("  ")
			_ = prefix
			if !isVoid {
				prefix = moxierun.ConcatN([][]byte{[]byte(prefix), []byte(reg), moxierun.Lit(" = ")})
			}
			e.w(moxierun.ConcatN([][]byte{[]byte(prefix), moxierun.Lit("call "), []byte(retType), moxierun.Lit(" ")}))
		}
		e.w([]byte(e.funcSymbol(fn)))
		e.w(moxierun.Lit("("))
		var np int32 = 0
		_ = np
		if useSret2 {
			e.w(moxierun.Lit("ptr sret("))
			e.w([]byte(retType))
			e.w(moxierun.Lit(") "))
			e.w(sretTmp2)
			np++
		}
		sym := []byte(e.funcSymbol(fn))
		_ = sym
		isIntrinsic := mxutil.HasPrefix([]byte(sym), moxierun.Lit("@llvm.")) || mxutil.HasPrefix([]byte(sym), moxierun.Lit("@\"llvm."))
		_ = isIntrinsic
		isExport := int32(len(fn.externalSymbol)) != 0
		_ = isExport
		for i := int32(0); i < int32(int32(len(argTexts))); i++ {
			if np > 0 {
				e.w(moxierun.Lit(", "))
			}
			e.w([]byte(argTexts[i]))
			np++
		}
		skipCtx := isIntrinsic || isExport
		_ = skipCtx
		if !skipCtx && cctx.wasmImportMap.len() > 0 {
			wsym := []byte(sym)
			_ = wsym
			if int32(len(wsym)) > 0 && wsym[0] == '@' {
				wsym = []byte(wsym[1:])
			}
			if int32(len(wsym)) >= 2 && wsym[0] == '"' && wsym[int32(len(wsym))-1] == '"' {
				wsym = []byte(wsym[1 : int32(len(wsym))-1])
			}
			if cctx.wasmImportMap.slotOf([]byte(wsym)) >= 0 {
				skipCtx = true
			}
		}
		if !skipCtx {
			if np > 0 {
				e.w(moxierun.Lit(", "))
			}
			e.w(moxierun.Lit("ptr null"))
		}
		e.w(moxierun.Lit(")\n"))
		if useSret2 {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = load "))
			e.w([]byte(retType))
			e.w(moxierun.Lit(", ptr "))
			e.w(sretTmp2)
			e.w(moxierun.Lit("\n"))
		}
		return
	}

	funcVal := []byte(e.operand(c.Call.Value))
	_ = funcVal
	isClosure := (*SSAMakeClosure)(asSSAMakeClosure(c.Call.Value)) != nil
	_ = isClosure
	needsExtract := isClosure
	_ = needsExtract
	if !needsExtract {
		if st := (c.Call.Value).SSAType(); st != nil {
			if types.AsSignature(types.SafeUnderlying(st)) != nil {
				needsExtract = true
			}
		}
	}
	var funcPtr, ctxReg []byte
	_ = funcPtr
	_ = ctxReg
	if needsExtract {
		funcPtr = []byte(e.nextReg2(moxierun.Lit("fp")))
		ctxReg = []byte(e.nextReg2(moxierun.Lit("fp")))
		e.w(moxierun.Lit("  "))
		e.w([]byte(funcPtr))
		e.w(moxierun.Lit(" = extractvalue {ptr, ptr} "))
		e.w([]byte(funcVal))
		e.w(moxierun.Lit(", 1\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(ctxReg))
		e.w(moxierun.Lit(" = extractvalue {ptr, ptr} "))
		e.w([]byte(funcVal))
		e.w(moxierun.Lit(", 0\n"))
	} else {
		funcPtr = []byte(funcVal)
		ctxReg = moxierun.Lit("null")
	}
	useSret := needsSret([]byte(retType))
	_ = useSret
	sretTmp := moxierun.Lit("")
	_ = sretTmp

	argTexts2 := e.callArgTexts(c.Call.Args, sig)
	_ = argTexts2
	if useSret {
		e.nextReg++
		sretTmp = moxierun.Concat(moxierun.Lit("%sret."), []byte(irItoa(e.nextReg)))
		e.w(moxierun.Lit("  "))
		e.w(sretTmp)
		e.w(moxierun.Lit(" = alloca "))
		e.w([]byte(retType))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  call void "))
		e.w([]byte(funcPtr))
		e.w(moxierun.Lit("(ptr sret("))
		e.w([]byte(retType))
		e.w(moxierun.Lit(") "))
		e.w(sretTmp)
	} else {
		prefix := moxierun.Lit("  ")
		_ = prefix
		if !isVoid {
			prefix = moxierun.ConcatN([][]byte{[]byte(prefix), []byte(reg), moxierun.Lit(" = ")})
		}
		e.w(moxierun.ConcatN([][]byte{[]byte(prefix), moxierun.Lit("call "), []byte(retType), moxierun.Lit(" ")}))
		e.w([]byte(funcPtr))
		e.w(moxierun.Lit("("))
	}
	var np2 int32 = 0
	_ = np2
	if useSret {
		np2++
	}
	for i := int32(0); i < int32(int32(len(argTexts2))); i++ {
		if np2 > 0 {
			e.w(moxierun.Lit(", "))
		}
		e.w([]byte(argTexts2[i]))
		np2++
	}
	if np2 > 0 {
		e.w(moxierun.Lit(", "))
	}
	e.w(moxierun.Lit("ptr "))
	e.w([]byte(ctxReg))
	e.w(moxierun.Lit(")\n"))
	if useSret {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(retType))
		e.w(moxierun.Lit(", ptr "))
		e.w(sretTmp)
		e.w(moxierun.Lit("\n"))
	}
}

func (e *irEmitter) emitBuiltinCall(c *SSACall, b *SSABuiltin) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitBuiltinCall called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(c))))
	_ = reg
	name := []byte(func() []byte {
		__moxie_recv := (ssaMake(unsafe.Pointer(b)))
		_ = __moxie_recv
		return __moxie_recv.SSAName()
	}())
	_ = name
	ipt := []byte(e.intptrType())
	_ = ipt
	sty := []byte(e.sliceType())
	_ = sty
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("len")) {
		if int32(len(c.Call.Args)) == 1 {
			arg := []byte(e.operand(c.Call.Args[0]))
			_ = arg
			u := types.SafeUnderlying((c.Call.Args[0]).SSAType())
			_ = u
			if u == nil {
				u = (c.Call.Args[0]).SSAType()
			}
			if arr := types.AsArray(u); arr != nil {
				rt1 := []byte(e.llvmType(func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(c)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}()))
				_ = rt1
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg))
				e.w(moxierun.Lit(" = add "))
				e.w([]byte(rt1))
				e.w(moxierun.Lit(" "))
				e.w([]byte(irItoa(int32(arr.Len))))
				e.w(moxierun.Lit(", 0\n"))
				_ = arg
				return
			}
			if p := types.AsPointer(u); p != nil && (p.Base != nil) {
				if arr := types.AsArray(types.SafeUnderlying(p.Base)); arr != nil {
					rt2 := []byte(e.llvmType(func() types.Type {
						__moxie_recv := (ssaMake(unsafe.Pointer(c)))
						_ = __moxie_recv
						return __moxie_recv.SSAType()
					}()))
					_ = rt2
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = add "))
					e.w([]byte(rt2))
					e.w(moxierun.Lit(" "))
					e.w([]byte(irItoa(int32(arr.Len))))
					e.w(moxierun.Lit(", 0\n"))
					_ = arg
					return
				}
			}
			isSlice := types.AsSlice(u) != nil
			_ = isSlice
			isMap := types.AsTCMap(u) != nil
			_ = isMap
			isStr := e.isStringLike((c.Call.Args[0]).SSAType())
			_ = isStr
			if !isSlice && !isMap && !isStr {
				argLT := []byte(e.llvmType((c.Call.Args[0]).SSAType()))
				_ = argLT
				if moxierun.BytesEqual([]byte(argLT), []byte(sty)) || moxierun.BytesEqual([]byte(argLT), []byte(e.ifaceType())) {
					isSlice = true
				}
			}
			if isMap {
				rt3 := []byte(e.llvmType(func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(c)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}()))
				_ = rt3
				e.nextReg++
				tmp := moxierun.Concat(moxierun.Lit("%bl"), []byte(irItoa(e.nextReg)))
				_ = tmp
				e.w(moxierun.Lit("  "))
				e.w(tmp)
				e.w(moxierun.Lit(" = call "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit(" @runtime.hashmapLen(ptr "))
				e.w([]byte(arg))
				e.w(moxierun.Lit(", ptr null)\n"))
				if !moxierun.BytesEqual([]byte(rt3), []byte(ipt)) {
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = trunc "))
					e.w([]byte(ipt))
					e.w(moxierun.Lit(" "))
					e.w(tmp)
					e.w(moxierun.Lit(" to "))
					e.w([]byte(rt3))
					e.w(moxierun.Lit("\n"))
				} else {
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = add "))
					e.w([]byte(ipt))
					e.w(moxierun.Lit(" "))
					e.w(tmp)
					e.w(moxierun.Lit(", 0\n"))
				}
				e.declareRuntime(moxierun.Lit("runtime.hashmapLen"), []byte(ipt), moxierun.Lit("ptr"))
				return
			}
			if isSlice || isStr {
				rtSlice := []byte(e.llvmType(func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(c)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}()))
				_ = rtSlice
				if !moxierun.BytesEqual([]byte(rtSlice), []byte(ipt)) {
					e.nextReg++
					tmp := moxierun.Concat(moxierun.Lit("%bl"), []byte(irItoa(e.nextReg)))
					_ = tmp
					e.w(moxierun.Lit("  "))
					e.w(tmp)
					e.w(moxierun.Lit(" = extractvalue "))
					e.w([]byte(sty))
					e.w(moxierun.Lit(" "))
					e.w([]byte(arg))
					e.w(moxierun.Lit(", 1\n"))
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = trunc "))
					e.w([]byte(ipt))
					e.w(moxierun.Lit(" "))
					e.w(tmp)
					e.w(moxierun.Lit(" to "))
					e.w([]byte(rtSlice))
					e.w(moxierun.Lit("\n"))
				} else {
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = extractvalue "))
					e.w([]byte(sty))
					e.w(moxierun.Lit(" "))
					e.w([]byte(arg))
					e.w(moxierun.Lit(", 1\n"))
				}
				return
			}

			if types.AsTCChan(u) != nil {
				rtC := []byte(e.llvmType(func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(c)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}()))
				_ = rtC
				e.nextReg++
				tmpC := moxierun.Concat(moxierun.Lit("%cl"), []byte(irItoa(e.nextReg)))
				_ = tmpC
				e.w(moxierun.Lit("  "))
				e.w(tmpC)
				e.w(moxierun.Lit(" = call i32 @runtime.chanLen(ptr "))
				e.w([]byte(arg))
				e.w(moxierun.Lit(", ptr null)\n"))
				if !moxierun.BytesEqual([]byte(rtC), moxierun.Lit("i32")) {
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = trunc i32 "))
					e.w(tmpC)
					e.w(moxierun.Lit(" to "))
					e.w([]byte(rtC))
					e.w(moxierun.Lit("\n"))
				} else {
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = add i32 "))
					e.w(tmpC)
					e.w(moxierun.Lit(", 0\n"))
				}
				e.declareRuntime(moxierun.Lit("runtime.chanLen"), moxierun.Lit("i32"), moxierun.Lit("ptr"))
				return
			}

			rt4 := []byte(e.llvmType(func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(c)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}()))
			_ = rt4
			if moxierun.BytesEqual([]byte(rt4), moxierun.Lit("void")) || int32(len(rt4)) == 0 {
				rt4 = moxierun.Lit("i32")
			}
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = add "))
			e.w([]byte(rt4))
			e.w(moxierun.Lit(" 0, 0\n"))
			return
		}
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("cap")) {
		if int32(len(c.Call.Args)) == 1 {
			arg := []byte(e.operand(c.Call.Args[0]))
			_ = arg
			uc := types.SafeUnderlying((c.Call.Args[0]).SSAType())
			_ = uc
			if uc == nil {
				uc = (c.Call.Args[0]).SSAType()
			}

			if arr := types.AsArray(uc); arr != nil {
				rt5 := []byte(e.llvmType(func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(c)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}()))
				_ = rt5
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg))
				e.w(moxierun.Lit(" = add "))
				e.w([]byte(rt5))
				e.w(moxierun.Lit(" "))
				e.w([]byte(irItoa(-int32(arr.Len))))
				e.w(moxierun.Lit(", 0\n"))
				_ = arg
				return
			}
			if p := types.AsPointer(uc); p != nil && (p.Base != nil) {
				if arr := types.AsArray(types.SafeUnderlying(p.Base)); arr != nil {
					rt6 := []byte(e.llvmType(func() types.Type {
						__moxie_recv := (ssaMake(unsafe.Pointer(c)))
						_ = __moxie_recv
						return __moxie_recv.SSAType()
					}()))
					_ = rt6
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = add "))
					e.w([]byte(rt6))
					e.w(moxierun.Lit(" "))
					e.w([]byte(irItoa(-int32(arr.Len))))
					e.w(moxierun.Lit(", 0\n"))
					_ = arg
					return
				}
			}
			isSlice := types.AsSlice(uc) != nil
			_ = isSlice
			isStr := e.isStringLike((c.Call.Args[0]).SSAType())
			_ = isStr
			if isSlice || isStr {
				rt7 := []byte(e.llvmType(func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(c)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}()))
				_ = rt7

				e.nextReg++
				lenReg := moxierun.Concat(moxierun.Lit("%cl"), []byte(irItoa(e.nextReg)))
				_ = lenReg
				e.w(moxierun.Lit("  "))
				e.w(lenReg)
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(sty))
				e.w(moxierun.Lit(" "))
				e.w([]byte(arg))
				e.w(moxierun.Lit(", 1\n"))
				e.nextReg++
				capReg := moxierun.Concat(moxierun.Lit("%cc"), []byte(irItoa(e.nextReg)))
				_ = capReg
				e.w(moxierun.Lit("  "))
				e.w(capReg)
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(sty))
				e.w(moxierun.Lit(" "))
				e.w([]byte(arg))
				e.w(moxierun.Lit(", 2\n"))
				e.nextReg++
				extReg := moxierun.Concat(moxierun.Lit("%ce"), []byte(irItoa(e.nextReg)))
				_ = extReg
				e.w(moxierun.Lit("  "))
				e.w(extReg)
				e.w(moxierun.Lit(" = icmp eq "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit(" "))
				e.w(capReg)
				e.w(moxierun.Lit(", -1\n"))
				e.nextReg++
				capVal := moxierun.Concat(moxierun.Lit("%cv"), []byte(irItoa(e.nextReg)))
				_ = capVal
				e.w(moxierun.Lit("  "))
				e.w(capVal)
				e.w(moxierun.Lit(" = select i1 "))
				e.w(extReg)
				e.w(moxierun.Lit(", "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit(" "))
				e.w(lenReg)
				e.w(moxierun.Lit(", "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit(" "))
				e.w(capReg)
				e.w(moxierun.Lit("\n"))
				if !moxierun.BytesEqual([]byte(rt7), []byte(ipt)) {
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = trunc "))
					e.w([]byte(ipt))
					e.w(moxierun.Lit(" "))
					e.w(capVal)
					e.w(moxierun.Lit(" to "))
					e.w([]byte(rt7))
					e.w(moxierun.Lit("\n"))
				} else {
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = add "))
					e.w([]byte(ipt))
					e.w(moxierun.Lit(" "))
					e.w(capVal)
					e.w(moxierun.Lit(", 0\n"))
				}
				return
			}

			if types.AsTCChan(uc) != nil {
				rtC := []byte(e.llvmType(func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(c)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}()))
				_ = rtC
				e.nextReg++
				tmpC := moxierun.Concat(moxierun.Lit("%cc"), []byte(irItoa(e.nextReg)))
				_ = tmpC
				e.w(moxierun.Lit("  "))
				e.w(tmpC)
				e.w(moxierun.Lit(" = call i32 @runtime.chanCap(ptr "))
				e.w([]byte(arg))
				e.w(moxierun.Lit(", ptr null)\n"))
				if !moxierun.BytesEqual([]byte(rtC), moxierun.Lit("i32")) {
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = trunc i32 "))
					e.w(tmpC)
					e.w(moxierun.Lit(" to "))
					e.w([]byte(rtC))
					e.w(moxierun.Lit("\n"))
				} else {
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = add i32 "))
					e.w(tmpC)
					e.w(moxierun.Lit(", 0\n"))
				}
				e.declareRuntime(moxierun.Lit("runtime.chanCap"), moxierun.Lit("i32"), moxierun.Lit("ptr"))
				return
			}
		}
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("push")) || moxierun.BytesEqual([]byte(name), moxierun.Lit("put")) {
		rtFn := moxierun.Lit("runtime.slicePush")
		_ = rtFn
		if moxierun.BytesEqual([]byte(name), moxierun.Lit("put")) {
			rtFn = moxierun.Lit("runtime.slicePut")
		}

		if int32(len(c.Call.Args)) == 0 || ssaIsNil(c.Call.Args[0]) {
			e.emitZeroReg([]byte(e.regName(ssaMake(unsafe.Pointer(c)))), func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(c)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}())
			return
		}
		at := types.SafeUnderlying((c.Call.Args[0]).SSAType())
		_ = at
		isSlArg := types.AsSlice(at) != nil
		_ = isSlArg
		isBasicArg := types.AsBasic(at) != nil
		_ = isBasicArg
		if !isSlArg && !isBasicArg {
			addCompileError(moxierun.Lit("push on non-slice type"))
			e.emitZeroReg([]byte(e.regName(ssaMake(unsafe.Pointer(c)))), func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(c)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}())
			return
		}
		if int32(len(c.Call.Args)) == 1 {
			src := []byte(e.operand(c.Call.Args[0]))
			_ = src
			p := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = p
			e.w(moxierun.Lit("  "))
			e.w([]byte(p))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 0\n"))
			l := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = l
			e.w(moxierun.Lit("  "))
			e.w([]byte(l))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 1\n"))
			ca := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = ca
			e.w(moxierun.Lit("  "))
			e.w([]byte(ca))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 2\n"))
			s1 := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = s1
			e.w(moxierun.Lit("  "))
			e.w([]byte(s1))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" undef, ptr "))
			e.w([]byte(p))
			e.w(moxierun.Lit(", 0\n"))
			s2 := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = s2
			e.w(moxierun.Lit("  "))
			e.w([]byte(s2))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(s1))
			e.w(moxierun.Lit(", "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(l))
			e.w(moxierun.Lit(", 1\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(s2))
			e.w(moxierun.Lit(", "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(ca))
			e.w(moxierun.Lit(", 2\n"))
			return
		}
		if int32(len(c.Call.Args)) > 2 {
			src := []byte(e.operand(c.Call.Args[0]))
			_ = src
			elemType := moxierun.Lit("")
			_ = elemType
			if sl := types.AsSlice(types.SafeUnderlying((c.Call.Args[0]).SSAType())); sl != nil {
				elemType = []byte(e.llvmType(sl.Elem))
			}
			if sl := types.AsSlice((c.Call.Args[0]).SSAType()); sl != nil && (int32(len(elemType)) == 0 || moxierun.BytesEqual(elemType, moxierun.Lit("void"))) {
				elemType = []byte(e.llvmType(sl.Elem))
			}
			if int32(len(elemType)) == 0 || moxierun.BytesEqual(elemType, moxierun.Lit("void")) {
				et := []byte(e.llvmType((c.Call.Args[1]).SSAType()))
				_ = et
				if int32(len(et)) != 0 && !moxierun.BytesEqual([]byte(et), moxierun.Lit("void")) {
					elemType = []byte(et)
				} else {
					elemType = moxierun.Lit("i8")
				}
			}
			var nElems int32 = int32(len(c.Call.Args)) - 1
			_ = nElems
			arrAlloca := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = arrAlloca
			arrTy := moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(irItoa(nElems)), moxierun.Lit(" x "), []byte(elemType), moxierun.Lit("]")})
			_ = arrTy
			e.w(moxierun.Lit("  "))
			e.w([]byte(arrAlloca))
			e.w(moxierun.Lit(" = alloca "))
			e.w(arrTy)
			e.w(moxierun.Lit("\n"))
			for j := int32(1); j < int32(len(c.Call.Args)); j++ {
				elemVal := []byte(e.operand(c.Call.Args[j]))
				_ = elemVal
				argLLT := []byte(e.llvmType((c.Call.Args[j]).SSAType()))
				_ = argLLT
				if int32(len(argLLT)) > 1 && argLLT[0] == 'i' && int32(len(elemType)) > 1 && elemType[0] == 'i' && !moxierun.BytesEqual([]byte(argLLT), elemType) {
					aw := irParseIntWidth([]byte(argLLT))
					_ = aw
					ew := irParseIntWidth(elemType)
					_ = ew
					if ew > 0 && aw > ew {
						tr := []byte(e.nextReg2(moxierun.Lit("ap")))
						_ = tr
						e.w(moxierun.Lit("  "))
						e.w([]byte(tr))
						e.w(moxierun.Lit(" = trunc "))
						e.w([]byte(argLLT))
						e.w(moxierun.Lit(" "))
						e.w([]byte(elemVal))
						e.w(moxierun.Lit(" to "))
						e.w(elemType)
						e.w(moxierun.Lit("\n"))
						elemVal = []byte(tr)
					}
				}
				gep := []byte(e.nextReg2(moxierun.Lit("ap")))
				_ = gep
				e.w(moxierun.Lit("  "))
				e.w([]byte(gep))
				e.w(moxierun.Lit(" = getelementptr inbounds "))
				e.w(arrTy)
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(arrAlloca))
				e.w(moxierun.Lit(", i32 0, i32 "))
				e.w([]byte(irItoa(j - 1)))
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  store "))
				e.w(elemType)
				e.w(moxierun.Lit(" "))
				e.w([]byte(elemVal))
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(gep))
				e.w(moxierun.Lit("\n"))
			}
			srcBuf := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = srcBuf
			e.w(moxierun.Lit("  "))
			e.w([]byte(srcBuf))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 0\n"))
			srcLen := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = srcLen
			e.w(moxierun.Lit("  "))
			e.w([]byte(srcLen))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 1\n"))
			srcCap := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = srcCap
			e.w(moxierun.Lit("  "))
			e.w([]byte(srcCap))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 2\n"))
			elemSz := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = elemSz
			e.w(moxierun.Lit("  "))
			e.w([]byte(elemSz))
			e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
			e.w(elemType)
			e.w(moxierun.Lit(", ptr null, i32 1) to "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit("\n"))
			retTy := []byte(e.sliceType())
			_ = retTy
			result := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = result
			e.w(moxierun.Lit("  "))
			e.w([]byte(result))
			e.w(moxierun.Lit(" = call "))
			e.w([]byte(retTy))
			e.w(moxierun.Lit(" @"))
			e.w(rtFn)
			e.w(moxierun.Lit("(ptr "))
			e.w([]byte(srcBuf))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(srcLen))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(srcCap))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(irItoa(nElems)))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(elemSz))
			e.w(moxierun.Lit(", ptr null)\n"))
			newPtr := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = newPtr
			e.w(moxierun.Lit("  "))
			e.w([]byte(newPtr))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(retTy))
			e.w(moxierun.Lit(" "))
			e.w([]byte(result))
			e.w(moxierun.Lit(", 0\n"))
			newLen := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = newLen
			e.w(moxierun.Lit("  "))
			e.w([]byte(newLen))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(retTy))
			e.w(moxierun.Lit(" "))
			e.w([]byte(result))
			e.w(moxierun.Lit(", 1\n"))
			newCap := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = newCap
			e.w(moxierun.Lit("  "))
			e.w([]byte(newCap))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(retTy))
			e.w(moxierun.Lit(" "))
			e.w([]byte(result))
			e.w(moxierun.Lit(", 2\n"))
			dstPtr := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = dstPtr
			e.w(moxierun.Lit("  "))
			e.w([]byte(dstPtr))
			e.w(moxierun.Lit(" = getelementptr inbounds "))
			e.w(elemType)
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(newPtr))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(srcLen))
			e.w(moxierun.Lit("\n"))
			nBytes := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = nBytes
			e.w(moxierun.Lit("  "))
			e.w([]byte(nBytes))
			e.w(moxierun.Lit(" = mul "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(irItoa(nElems)))
			e.w(moxierun.Lit(", "))
			e.w([]byte(elemSz))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  call void @runtime.memmove(ptr "))
			e.w([]byte(dstPtr))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(arrAlloca))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(nBytes))
			e.w(moxierun.Lit(", ptr null)\n"))
			s1 := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = s1
			e.w(moxierun.Lit("  "))
			e.w([]byte(s1))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" undef, ptr "))
			e.w([]byte(newPtr))
			e.w(moxierun.Lit(", 0\n"))
			s2 := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = s2
			e.w(moxierun.Lit("  "))
			e.w([]byte(s2))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(s1))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(newLen))
			e.w(moxierun.Lit(", 1\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(s2))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(newCap))
			e.w(moxierun.Lit(", 2\n"))
			e.declareRuntime(rtFn, []byte(retTy), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, "), []byte(e.intptrType()), moxierun.Lit(", "), []byte(e.intptrType()), moxierun.Lit(", "), []byte(e.intptrType()), moxierun.Lit(", "), []byte(e.intptrType())}))
			e.declareRuntime(moxierun.Lit("runtime.memmove"), moxierun.Lit("void"), moxierun.Concat(moxierun.Lit("ptr, ptr, "), []byte(e.intptrType())))
			return
		}
		if int32(len(c.Call.Args)) == 2 {
			src := []byte(e.operand(c.Call.Args[0]))
			_ = src
			elems := []byte(e.operand(c.Call.Args[1]))
			_ = elems
			elemType := moxierun.Lit("")
			_ = elemType
			arg0t := (c.Call.Args[0]).SSAType()
			_ = arg0t
			if sl := types.AsSlice(types.SafeUnderlying(arg0t)); sl != nil {
				elemType = []byte(e.llvmType(sl.Elem))
			}
			if sl := types.AsSlice(arg0t); sl != nil && (int32(len(elemType)) == 0 || moxierun.BytesEqual(elemType, moxierun.Lit("void"))) {
				elemType = []byte(e.llvmType(sl.Elem))
			}
			if int32(len(elemType)) == 0 || moxierun.BytesEqual(elemType, moxierun.Lit("void")) {

				fallback := moxierun.Lit("")
				_ = fallback
				if c.Call.HasDots {
					if sl1 := types.AsSlice(types.SafeUnderlying((c.Call.Args[1]).SSAType())); sl1 != nil {
						fallback = []byte(e.llvmType(sl1.Elem))
					}
				} else {
					fallback = []byte(e.llvmType((c.Call.Args[1]).SSAType()))
				}
				if int32(len(fallback)) != 0 && !moxierun.BytesEqual(fallback, moxierun.Lit("void")) {
					elemType = fallback
				} else {
					elemType = moxierun.Lit("i8")
				}
			}
			srcBuf := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = srcBuf
			e.w(moxierun.Lit("  "))
			e.w([]byte(srcBuf))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 0\n"))
			srcLen := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = srcLen
			e.w(moxierun.Lit("  "))
			e.w([]byte(srcLen))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 1\n"))
			srcCap := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = srcCap
			e.w(moxierun.Lit("  "))
			e.w([]byte(srcCap))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 2\n"))
			var elemsBuf, elemsLen []byte
			_ = elemsBuf
			_ = elemsLen
			arg1IsSlice := c.Call.HasDots
			_ = arg1IsSlice
			if !arg1IsSlice && !ssaIsNil(c.Call.Args[1]) {
				arg1t := (c.Call.Args[1]).SSAType()
				_ = arg1t
				if arg1t != nil {
					arg1LT := []byte(e.llvmType(arg1t))
					_ = arg1LT
					if moxierun.BytesEqual([]byte(arg1LT), []byte(e.sliceType())) && !moxierun.BytesEqual(elemType, []byte(e.sliceType())) {
						arg1IsSlice = true
					}
				}
				if !arg1IsSlice {
					arg0t2 := (c.Call.Args[0]).SSAType()
					_ = arg0t2
					if arg0t2 != nil && arg1t != nil {
						if types.Identical(arg0t2, arg1t) {
							if types.AsSlice(types.SafeUnderlying(arg0t2)) != nil {
								arg1IsSlice = true
							}
						}
					}
				}
			}
			if arg1IsSlice {
				elemsBuf = []byte(e.nextReg2(moxierun.Lit("ap")))
				e.w(moxierun.Lit("  "))
				e.w([]byte(elemsBuf))
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(sty))
				e.w(moxierun.Lit(" "))
				e.w([]byte(elems))
				e.w(moxierun.Lit(", 0\n"))
				elemsLen = []byte(e.nextReg2(moxierun.Lit("ap")))
				e.w(moxierun.Lit("  "))
				e.w([]byte(elemsLen))
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(sty))
				e.w(moxierun.Lit(" "))
				e.w([]byte(elems))
				e.w(moxierun.Lit(", 1\n"))
			} else {

				arg1tv := (c.Call.Args[1]).SSAType()
				_ = arg1tv
				if arg1tv != nil {
					argLLT := []byte(e.llvmType(arg1tv))
					_ = argLLT
					if int32(len(argLLT)) > 1 && argLLT[0] == 'i' && int32(len(elemType)) > 1 && elemType[0] == 'i' && !moxierun.BytesEqual([]byte(argLLT), elemType) {
						aw := irParseIntWidth([]byte(argLLT))
						_ = aw
						ew := irParseIntWidth(elemType)
						_ = ew
						if ew > 0 && aw > ew {
							tr := []byte(e.nextReg2(moxierun.Lit("ap")))
							_ = tr
							e.w(moxierun.Lit("  "))
							e.w([]byte(tr))
							e.w(moxierun.Lit(" = trunc "))
							e.w([]byte(argLLT))
							e.w(moxierun.Lit(" "))
							e.w([]byte(elems))
							e.w(moxierun.Lit(" to "))
							e.w(elemType)
							e.w(moxierun.Lit("\n"))
							elems = []byte(tr)
						} else if ew > 0 && aw > 0 && aw < ew {
							ex := []byte(e.nextReg2(moxierun.Lit("ap")))
							_ = ex
							e.w(moxierun.Lit("  "))
							e.w([]byte(ex))
							e.w(moxierun.Lit(" = zext "))
							e.w([]byte(argLLT))
							e.w(moxierun.Lit(" "))
							e.w([]byte(elems))
							e.w(moxierun.Lit(" to "))
							e.w(elemType)
							e.w(moxierun.Lit("\n"))
							elems = []byte(ex)
						}
					}
				}
				alloca := []byte(e.nextReg2(moxierun.Lit("ap")))
				_ = alloca
				e.w(moxierun.Lit("  "))
				e.w([]byte(alloca))
				e.w(moxierun.Lit(" = alloca "))
				e.w(elemType)
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  store "))
				e.w(elemType)
				e.w(moxierun.Lit(" "))
				e.w([]byte(elems))
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(alloca))
				e.w(moxierun.Lit("\n"))
				elemsBuf = []byte(alloca)
				elemsLen = moxierun.Lit("1")
			}
			elemSz := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = elemSz
			e.w(moxierun.Lit("  "))
			e.w([]byte(elemSz))
			e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
			e.w(elemType)
			e.w(moxierun.Lit(", ptr null, i32 1) to "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit("\n"))
			retTy := []byte(e.sliceType())
			_ = retTy
			result := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = result
			e.w(moxierun.Lit("  "))
			e.w([]byte(result))
			e.w(moxierun.Lit(" = call "))
			e.w([]byte(retTy))
			e.w(moxierun.Lit(" @"))
			e.w(rtFn)
			e.w(moxierun.Lit("(ptr "))
			e.w([]byte(srcBuf))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(srcLen))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(srcCap))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(elemsLen))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(elemSz))
			e.w(moxierun.Lit(", ptr null)\n"))
			newPtr := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = newPtr
			e.w(moxierun.Lit("  "))
			e.w([]byte(newPtr))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(retTy))
			e.w(moxierun.Lit(" "))
			e.w([]byte(result))
			e.w(moxierun.Lit(", 0\n"))
			newLen := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = newLen
			e.w(moxierun.Lit("  "))
			e.w([]byte(newLen))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(retTy))
			e.w(moxierun.Lit(" "))
			e.w([]byte(result))
			e.w(moxierun.Lit(", 1\n"))
			newCap := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = newCap
			e.w(moxierun.Lit("  "))
			e.w([]byte(newCap))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(retTy))
			e.w(moxierun.Lit(" "))
			e.w([]byte(result))
			e.w(moxierun.Lit(", 2\n"))
			dstPtr := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = dstPtr
			e.w(moxierun.Lit("  "))
			e.w([]byte(dstPtr))
			e.w(moxierun.Lit(" = getelementptr inbounds "))
			e.w(elemType)
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(newPtr))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(srcLen))
			e.w(moxierun.Lit("\n"))
			nBytes := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = nBytes
			e.w(moxierun.Lit("  "))
			e.w([]byte(nBytes))
			e.w(moxierun.Lit(" = mul "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(elemsLen))
			e.w(moxierun.Lit(", "))
			e.w([]byte(elemSz))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  call void @runtime.memmove(ptr "))
			e.w([]byte(dstPtr))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(elemsBuf))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(nBytes))
			e.w(moxierun.Lit(", ptr null)\n"))
			s1 := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = s1
			e.w(moxierun.Lit("  "))
			e.w([]byte(s1))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" undef, ptr "))
			e.w([]byte(newPtr))
			e.w(moxierun.Lit(", 0\n"))
			s2 := []byte(e.nextReg2(moxierun.Lit("ap")))
			_ = s2
			e.w(moxierun.Lit("  "))
			e.w([]byte(s2))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(s1))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(newLen))
			e.w(moxierun.Lit(", 1\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(s2))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(newCap))
			e.w(moxierun.Lit(", 2\n"))
			e.declareRuntime(rtFn, []byte(retTy), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, "), []byte(e.intptrType()), moxierun.Lit(", "), []byte(e.intptrType()), moxierun.Lit(", "), []byte(e.intptrType()), moxierun.Lit(", "), []byte(e.intptrType())}))
			e.declareRuntime(moxierun.Lit("runtime.memmove"), moxierun.Lit("void"), moxierun.Concat(moxierun.Lit("ptr, ptr, "), []byte(e.intptrType())))
			return
		}
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("copy")) {
		if int32(len(c.Call.Args)) == 2 {
			dst := []byte(e.operand(c.Call.Args[0]))
			_ = dst
			src := []byte(e.operand(c.Call.Args[1]))
			_ = src
			elemType := moxierun.Lit("i8")
			_ = elemType
			if sl := types.AsSlice(types.SafeUnderlying((c.Call.Args[0]).SSAType())); sl != nil {
				elemType = []byte(e.llvmType(sl.Elem))
			}
			dstBuf := []byte(e.nextReg2(moxierun.Lit("cp")))
			_ = dstBuf
			e.w(moxierun.Lit("  "))
			e.w([]byte(dstBuf))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(dst))
			e.w(moxierun.Lit(", 0\n"))
			dstLen := []byte(e.nextReg2(moxierun.Lit("cp")))
			_ = dstLen
			e.w(moxierun.Lit("  "))
			e.w([]byte(dstLen))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(dst))
			e.w(moxierun.Lit(", 1\n"))
			srcBuf := []byte(e.nextReg2(moxierun.Lit("cp")))
			_ = srcBuf
			e.w(moxierun.Lit("  "))
			e.w([]byte(srcBuf))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 0\n"))
			srcLen := []byte(e.nextReg2(moxierun.Lit("cp")))
			_ = srcLen
			e.w(moxierun.Lit("  "))
			e.w([]byte(srcLen))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 1\n"))
			elemSz := []byte(e.nextReg2(moxierun.Lit("cp")))
			_ = elemSz
			e.w(moxierun.Lit("  "))
			e.w([]byte(elemSz))
			e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
			e.w(elemType)
			e.w(moxierun.Lit(", ptr null, i32 1) to "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit("\n"))
			callReg := []byte(e.nextReg2(moxierun.Lit("cp")))
			_ = callReg
			e.w(moxierun.Lit("  "))
			e.w([]byte(callReg))
			e.w(moxierun.Lit(" = call "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" @runtime.sliceCopy(ptr "))
			e.w([]byte(dstBuf))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(srcBuf))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(dstLen))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(srcLen))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit(" "))
			e.w([]byte(elemSz))
			e.w(moxierun.Lit(", ptr null)\n"))
			rt8 := []byte(e.llvmType(func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(c)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}()))
			_ = rt8
			if !moxierun.BytesEqual([]byte(rt8), []byte(e.intptrType())) {
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg))
				e.w(moxierun.Lit(" = trunc "))
				e.w([]byte(e.intptrType()))
				e.w(moxierun.Lit(" "))
				e.w([]byte(callReg))
				e.w(moxierun.Lit(" to "))
				e.w([]byte(rt8))
				e.w(moxierun.Lit("\n"))
			} else {
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg))
				e.w(moxierun.Lit(" = add "))
				e.w([]byte(e.intptrType()))
				e.w(moxierun.Lit(" "))
				e.w([]byte(callReg))
				e.w(moxierun.Lit(", 0\n"))
			}
			e.declareRuntime(moxierun.Lit("runtime.sliceCopy"), []byte(e.intptrType()), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, ptr, "), []byte(e.intptrType()), moxierun.Lit(", "), []byte(e.intptrType()), moxierun.Lit(", "), []byte(e.intptrType())}))
			return
		}
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("clear")) {
		if int32(len(c.Call.Args)) == 1 {
			arg := []byte(e.operand(c.Call.Args[0]))
			_ = arg
			at := (c.Call.Args[0]).SSAType()
			_ = at
			u := types.SafeUnderlying(at)
			_ = u
			if u == nil {
				u = at
			}
			if types.AsTCMap(u) != nil {
				e.w(moxierun.Lit("  call void @runtime.hashmapClear(ptr "))
				e.w([]byte(arg))
				e.w(moxierun.Lit(", ptr null)\n"))
				e.declareRuntime(moxierun.Lit("runtime.hashmapClear"), moxierun.Lit("void"), moxierun.Lit("ptr"))
				return
			}
			sl := types.AsSlice(u)
			_ = sl
			isSlice := sl != nil
			_ = isSlice
			if isSlice && sl.Elem != nil {
				buf := []byte(e.nextReg2(moxierun.Lit("cl")))
				_ = buf
				e.w(moxierun.Lit("  "))
				e.w([]byte(buf))
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(sty))
				e.w(moxierun.Lit(" "))
				e.w([]byte(arg))
				e.w(moxierun.Lit(", 0\n"))
				ln := []byte(e.nextReg2(moxierun.Lit("cl")))
				_ = ln
				e.w(moxierun.Lit("  "))
				e.w([]byte(ln))
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(sty))
				e.w(moxierun.Lit(" "))
				e.w([]byte(arg))
				e.w(moxierun.Lit(", 1\n"))
				esz := []byte(e.nextReg2(moxierun.Lit("cl")))
				_ = esz
				e.w(moxierun.Lit("  "))
				e.w([]byte(esz))
				e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
				e.w([]byte(e.llvmType(sl.Elem)))
				e.w(moxierun.Lit(", ptr null, i32 1) to "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit("\n"))
				nb := []byte(e.nextReg2(moxierun.Lit("cl")))
				_ = nb
				e.w(moxierun.Lit("  "))
				e.w([]byte(nb))
				e.w(moxierun.Lit(" = mul "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(ln))
				e.w(moxierun.Lit(", "))
				e.w([]byte(esz))
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  call void @llvm.memset.p0."))
				e.w([]byte(ipt))
				e.w(moxierun.Lit("(ptr "))
				e.w([]byte(buf))
				e.w(moxierun.Lit(", i8 0, "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(nb))
				e.w(moxierun.Lit(", i1 false)\n"))
				e.declareIntrinsic(moxierun.Concat(moxierun.Lit("llvm.memset.p0."), []byte(ipt)), moxierun.Lit("void"), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, i8, "), []byte(ipt), moxierun.Lit(", i1")}))
				return
			}

			tn := moxierun.Lit("unknown")
			_ = tn
			if at != nil {
				tn = []byte(types.TypeString(at))
			}
			reportCompileError(moxierun.Concat(moxierun.Lit("unsupported type in clear builtin: "), []byte(tn)))
			addCompileError(moxierun.Concat(moxierun.Lit("unsupported type in clear builtin: "), []byte(tn)))
			return
		}
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("print")) || moxierun.BytesEqual([]byte(name), moxierun.Lit("println")) {
		e.w(moxierun.Lit("  call void @runtime.printlock(ptr null)\n"))
		for __moxie_i, arg := range c.Call.Args {
			_ = __moxie_i
			_ = arg
			var i int32 = int32(__moxie_i)
			_ = i
			if i > 0 && b.id == types.BuiltinPrintln {
				e.w(moxierun.Lit("  call void @runtime.printspace(ptr null)\n"))
			}
			av := []byte(e.operand(arg))
			_ = av
			at := (arg).SSAType()
			_ = at
			e.emitPrintArg([]byte(av), at)
		}
		if b.id == types.BuiltinPrintln {
			e.w(moxierun.Lit("  call void @runtime.printnl(ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.printnl"), moxierun.Lit("void"), moxierun.Lit(""))
		}
		e.w(moxierun.Lit("  call void @runtime.printunlock(ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.printlock"), moxierun.Lit("void"), moxierun.Lit(""))
		e.declareRuntime(moxierun.Lit("runtime.printunlock"), moxierun.Lit("void"), moxierun.Lit(""))
		if b.id == types.BuiltinPrintln && int32(len(c.Call.Args)) > 1 {
			e.declareRuntime(moxierun.Lit("runtime.printspace"), moxierun.Lit("void"), moxierun.Lit(""))
		}
		return
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("delete")) {
		if int32(len(c.Call.Args)) == 2 {
			mapVal := []byte(e.operand(c.Call.Args[0]))
			_ = mapVal
			keyVal := []byte(e.operand(c.Call.Args[1]))
			_ = keyVal
			mt := types.AsTCMap(types.SafeUnderlying((c.Call.Args[0]).SSAType()))
			_ = mt
			keyType := moxierun.Lit("i32")
			_ = keyType
			if mt != nil {
				keyType = []byte(e.llvmType(mt.Key))
			} else if (c.Call.Args[1]).SSAType() != nil {
				keyType = []byte(e.llvmType((c.Call.Args[1]).SSAType()))
			}
			if mt != nil && e.isStringLike(mt.Key) {

				e.w(moxierun.Lit("  call void @runtime.hashmapContentDelete(ptr "))
				e.w([]byte(mapVal))
				e.w(moxierun.Lit(", "))
				e.w([]byte(e.sliceType()))
				e.w(moxierun.Lit(" "))
				e.w([]byte(keyVal))
				e.w(moxierun.Lit(", ptr null)\n"))
				e.declareRuntime(moxierun.Lit("runtime.hashmapContentDelete"), moxierun.Lit("void"), moxierun.Concat(moxierun.Lit("ptr, "), []byte(e.sliceType())))
			} else {
				keyAlloca := []byte(e.nextReg2(moxierun.Lit("dl")))
				_ = keyAlloca
				e.w(moxierun.Lit("  "))
				e.w([]byte(keyAlloca))
				e.w(moxierun.Lit(" = alloca "))
				e.w(keyType)
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  store "))
				e.w(keyType)
				e.w(moxierun.Lit(" "))
				e.w([]byte(keyVal))
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(keyAlloca))
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  call void @runtime.hashmapBinaryDelete(ptr "))
				e.w([]byte(mapVal))
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(keyAlloca))
				e.w(moxierun.Lit(", ptr null)\n"))
				e.declareRuntime(moxierun.Lit("runtime.hashmapBinaryDelete"), moxierun.Lit("void"), moxierun.Lit("ptr, ptr"))
			}
			return
		}
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("close")) {
		if int32(len(c.Call.Args)) == 1 {
			e.w(moxierun.Lit("  call void @runtime.chanClose(ptr "))
			e.w([]byte(e.operand(c.Call.Args[0])))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.chanClose"), moxierun.Lit("void"), moxierun.Lit("ptr"))
			return
		}
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("min")) || moxierun.BytesEqual([]byte(name), moxierun.Lit("max")) {
		if int32(len(c.Call.Args)) >= 2 {
			rt9 := []byte(e.llvmType(func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(c)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}()))
			_ = rt9
			if int32(len(rt9)) == 0 || moxierun.BytesEqual([]byte(rt9), moxierun.Lit("void")) {
				rt9 = moxierun.Lit("i32")
			}
			a := []byte(e.operand(c.Call.Args[0]))
			_ = a
			b2 := []byte(e.operand(c.Call.Args[1]))
			_ = b2
			cmpOp := moxierun.Lit("slt")
			_ = cmpOp
			if b.id == types.BuiltinMax {
				cmpOp = moxierun.Lit("sgt")
			}
			u := types.SafeUnderlying(func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(c)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}())
			_ = u
			if bb := types.AsBasic(u); bb != nil && (bb.Info&types.IsUnsigned != 0) {
				cmpOp = moxierun.Lit("ult")
				if b.id == types.BuiltinMax {
					cmpOp = moxierun.Lit("ugt")
				}
			}
			e.nextReg++
			cmpReg := moxierun.Concat(moxierun.Lit("%mm"), []byte(irItoa(e.nextReg)))
			_ = cmpReg
			e.w(moxierun.Lit("  "))
			e.w(cmpReg)
			e.w(moxierun.Lit(" = icmp "))
			e.w(cmpOp)
			e.w(moxierun.Lit(" "))
			e.w([]byte(rt9))
			e.w(moxierun.Lit(" "))
			e.w([]byte(a))
			e.w(moxierun.Lit(", "))
			e.w([]byte(b2))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = select i1 "))
			e.w(cmpReg)
			e.w(moxierun.Lit(", "))
			e.w([]byte(rt9))
			e.w(moxierun.Lit(" "))
			e.w([]byte(a))
			e.w(moxierun.Lit(", "))
			e.w([]byte(rt9))
			e.w(moxierun.Lit(" "))
			e.w([]byte(b2))
			e.w(moxierun.Lit("\n"))
			return
		}
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("spawn")) {
		e.emitSpawnCall(c)
		return
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("__shutdown")) {

		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = call ptr @runtime.ShutdownChan(ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.ShutdownChan"), moxierun.Lit("ptr"), moxierun.Lit(""))
		return
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("pop")) {
		if int32(len(c.Call.Args)) == 1 {
			src := []byte(e.operand(c.Call.Args[0]))
			_ = src
			p := []byte(e.nextReg2(moxierun.Lit("po")))
			_ = p
			e.w(moxierun.Lit("  "))
			e.w([]byte(p))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 0\n"))
			l := []byte(e.nextReg2(moxierun.Lit("po")))
			_ = l
			e.w(moxierun.Lit("  "))
			e.w([]byte(l))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 1\n"))
			ca := []byte(e.nextReg2(moxierun.Lit("po")))
			_ = ca
			e.w(moxierun.Lit("  "))
			e.w([]byte(ca))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 2\n"))
			e.w(moxierun.Lit("  call void @runtime.sliceCheckPop("))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(l))
			e.w(moxierun.Lit(", "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(ca))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.sliceCheckPop"), moxierun.Lit("void"), moxierun.ConcatN([][]byte{[]byte(ipt), moxierun.Lit(", "), []byte(ipt)}))
			li := []byte(e.nextReg2(moxierun.Lit("po")))
			_ = li
			e.w(moxierun.Lit("  "))
			e.w([]byte(li))
			e.w(moxierun.Lit(" = sub "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(l))
			e.w(moxierun.Lit(", 1\n"))
			var elemType []byte
			_ = elemType
			if sl := types.AsSlice(types.SafeUnderlying((c.Call.Args[0]).SSAType())); sl != nil {
				elemType = []byte(e.llvmType(sl.Elem))
			} else {
				elemType = moxierun.Lit("i8")
			}
			ep := []byte(e.nextReg2(moxierun.Lit("po")))
			_ = ep
			e.w(moxierun.Lit("  "))
			e.w([]byte(ep))
			e.w(moxierun.Lit(" = getelementptr inbounds "))
			e.w([]byte(elemType))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(p))
			e.w(moxierun.Lit(", "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(li))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = load "))
			e.w([]byte(elemType))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(ep))
			e.w(moxierun.Lit("\n"))
		}
		return
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("resize")) {
		if int32(len(c.Call.Args)) == 2 {
			src := []byte(e.operand(c.Call.Args[0]))
			_ = src
			sp := []byte(e.nextReg2(moxierun.Lit("rs")))
			_ = sp
			e.w(moxierun.Lit("  "))
			e.w([]byte(sp))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 0\n"))
			curLen := []byte(e.nextReg2(moxierun.Lit("rs")))
			_ = curLen
			e.w(moxierun.Lit("  "))
			e.w([]byte(curLen))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 1\n"))
			ca := []byte(e.nextReg2(moxierun.Lit("rs")))
			_ = ca
			e.w(moxierun.Lit("  "))
			e.w([]byte(ca))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(src))
			e.w(moxierun.Lit(", 2\n"))
			newLen := []byte(e.operand(c.Call.Args[1]))
			_ = newLen
			lt := []byte(e.llvmType((c.Call.Args[1]).SSAType()))
			_ = lt
			var nlVal []byte
			_ = nlVal
			if !moxierun.BytesEqual([]byte(lt), []byte(ipt)) {

				nlVal = []byte(e.nextReg2(moxierun.Lit("rs")))
				srcBits := e.intBits([]byte(lt))
				_ = srcBits
				dstBits := e.intBits([]byte(ipt))
				_ = dstBits
				op := moxierun.Lit("zext")
				_ = op
				if srcBits > dstBits {
					op = moxierun.Lit("trunc")
				}
				e.w(moxierun.Lit("  "))
				e.w([]byte(nlVal))
				e.w(moxierun.Lit(" = "))
				e.w(op)
				e.w(moxierun.Lit(" "))
				e.w([]byte(lt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(newLen))
				e.w(moxierun.Lit(" to "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit("\n"))
			} else {
				nlVal = []byte(newLen)
			}
			e.w(moxierun.Lit("  call void @runtime.sliceCheckResize("))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(nlVal))
			e.w(moxierun.Lit(", "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(curLen))
			e.w(moxierun.Lit(", "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(ca))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.sliceCheckResize"), moxierun.Lit("void"), moxierun.ConcatN([][]byte{[]byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", "), []byte(ipt)}))
			s1 := []byte(e.nextReg2(moxierun.Lit("rs")))
			_ = s1
			e.w(moxierun.Lit("  "))
			e.w([]byte(s1))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" undef, ptr "))
			e.w([]byte(sp))
			e.w(moxierun.Lit(", 0\n"))
			s2 := []byte(e.nextReg2(moxierun.Lit("rs")))
			_ = s2
			e.w(moxierun.Lit("  "))
			e.w([]byte(s2))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(s1))
			e.w(moxierun.Lit(", "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(nlVal))
			e.w(moxierun.Lit(", 1\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(s2))
			e.w(moxierun.Lit(", "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(ca))
			e.w(moxierun.Lit(", 2\n"))
		}
		return
	}
	e.w(moxierun.Lit("  ; unhandled builtin: "))
	e.w([]byte(name))
	e.w(moxierun.Lit("\n"))
	rt10 := []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(c)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = rt10
	if !moxierun.BytesEqual([]byte(rt10), moxierun.Lit("void")) && int32(len(rt10)) != 0 {
		if moxierun.BytesEqual([]byte(rt10), moxierun.Lit("ptr")) || e.intBits([]byte(rt10)) > 0 || moxierun.BytesEqual([]byte(rt10), moxierun.Lit("i1")) {
			e.emitZeroReg([]byte(reg), func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(c)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}())
		} else {
			e.nextReg++
			tmp := moxierun.Concat(moxierun.Lit("%ub"), []byte(irItoa(e.nextReg)))
			_ = tmp
			e.w(moxierun.Lit("  "))
			e.w(tmp)
			e.w(moxierun.Lit(" = alloca "))
			e.w([]byte(rt10))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = load "))
			e.w([]byte(rt10))
			e.w(moxierun.Lit(", ptr "))
			e.w(tmp)
			e.w(moxierun.Lit("\n"))
			e.allocTypes.set(ssaMake(unsafe.Pointer(c)), []byte(rt10))
		}
	}
}

func (e *irEmitter) emitPrintArg(val []byte, t types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitPrintArg called on nil"))
	}
	if t == nil {
		return
	}
	sty := []byte(e.sliceType())
	_ = sty
	if u := types.AsBasic(types.SafeUnderlying(t)); u != nil {
		switch {
		case u.Info&types.IsString != 0:
			e.w(moxierun.Lit("  call void @runtime.printstring("))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.printstring"), moxierun.Lit("void"), []byte(sty))
		case u.Kind == types.Bool || u.Kind == types.UntypedBool:
			e.w(moxierun.Lit("  call void @runtime.printbool(i1 "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.printbool"), moxierun.Lit("void"), moxierun.Lit("i1"))
		case u.Kind == types.Float32:
			e.w(moxierun.Lit("  call void @runtime.printfloat32(float "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.printfloat32"), moxierun.Lit("void"), moxierun.Lit("float"))
		case u.Kind == types.Float64 || u.Kind == types.UntypedFloat:
			e.w(moxierun.Lit("  call void @runtime.printfloat64(double "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.printfloat64"), moxierun.Lit("void"), moxierun.Lit("double"))
		case u.Info&types.IsUnsigned != 0:
			lt := []byte(e.llvmType(t))
			fname := moxierun.Concat(moxierun.Lit("runtime.printuint"), []byte(lt[1:]))
			e.w(moxierun.Lit("  call void @"))
			e.w(fname)
			e.w(moxierun.Lit("("))
			e.w([]byte(lt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(fname, moxierun.Lit("void"), []byte(lt))
		case u.Info&types.IsInteger != 0:
			lt := []byte(e.llvmType(t))
			fname := moxierun.Concat(moxierun.Lit("runtime.printint"), []byte(lt[1:]))
			e.w(moxierun.Lit("  call void @"))
			e.w(fname)
			e.w(moxierun.Lit("("))
			e.w([]byte(lt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(fname, moxierun.Lit("void"), []byte(lt))
		}
	}
	if u := types.AsPointer(types.SafeUnderlying(t)); u != nil {
		ipt := []byte(e.intptrType())
		_ = ipt
		e.nextReg++
		tmp := moxierun.Concat(moxierun.Lit("%pr"), []byte(irItoa(e.nextReg)))
		_ = tmp
		e.w(moxierun.Lit("  "))
		e.w(tmp)
		e.w(moxierun.Lit(" = ptrtoint ptr "))
		e.w([]byte(val))
		e.w(moxierun.Lit(" to "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  call void @runtime.printptr("))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w(tmp)
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.printptr"), moxierun.Lit("void"), []byte(ipt))
	}
	if u := types.AsSlice(types.SafeUnderlying(t)); u != nil {
		if b := types.AsBasic(u.Elem); b != nil && (b.Kind == types.Uint8 || b.Kind == types.Int8) {
			e.w(moxierun.Lit("  call void @runtime.printbytes("))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.printbytes"), moxierun.Lit("void"), []byte(sty))
		} else {
			e.w(moxierun.Lit("  call void @runtime.printstring("))
			e.w([]byte(sty))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.printstring"), moxierun.Lit("void"), []byte(sty))
		}
	}
	if u := types.AsTCMap(types.SafeUnderlying(t)); u != nil {
		e.w(moxierun.Lit("  call void @runtime.printmap(ptr "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.printmap"), moxierun.Lit("void"), moxierun.Lit("ptr"))
	}
}

func isSpawnTargetSig(sig *types.Signature) (ok bool) {
	if sig == nil || sig.Results == nil || sig.Results.Len() != 1 {
		return false
	}
	r := sig.Results.At(0)
	_ = r
	if r == nil || r.Typ == nil {
		return false
	}

	if !moxierun.BytesEqual([]byte(r.Name), moxierun.Lit("closed")) && !sig.TargetDeclared {
		return false
	}
	ch := types.AsTCChan(types.SafeUnderlying(r.Typ))
	_ = ch
	ok = ch != nil
	if !ok || ch.Dir != types.TCSendRecv {
		return false
	}

	st := types.AsTCStruct(types.SafeUnderlying(ch.Elem))
	_ = st
	okSt := st != nil
	_ = okSt
	return okSt && st != nil && st.NumFields() == 0
}

func terminationConsumed(fn *SSAFunction, chanVal SSAValue, wantShutdown bool) (ok bool) {
	if fn == nil || int32(len(fn.Blocks)) == 0 {
		return true
	}
	for _, blk := range fn.Blocks {
		_ = blk
		for _, instr := range blk.Instrs {
			_ = instr
			switch instr.kind {
			case instrSelect:
				in := (*SSASelect)(asSelect(instr))
				for _, st := range in.States {
					_ = st
					if termChannelMatches(st.Chan, chanVal, wantShutdown) {
						return true
					}
				}
			case instrUnOp:
				in := (*SSAUnOp)(asUnOp(instr))
				if in.Op == OpArrow && termChannelMatches(in.X, chanVal, wantShutdown) {
					return true
				}
			}
		}
	}
	return false
}

func termChannelMatches(ch SSAValue, chanVal SSAValue, wantShutdown bool) (ok bool) {
	if wantShutdown {
		c := (*SSACall)(asSSACall(ch))
		_ = c
		isCall := c != nil
		_ = isCall
		if !isCall {
			return false
		}
		bi := (*SSABuiltin)(asSSABuiltin(c.Call.Value))
		_ = bi
		isBuiltin := bi != nil
		_ = isBuiltin
		return isBuiltin && moxierun.BytesEqual([]byte(func() []byte {
			__moxie_recv := (ssaMake(unsafe.Pointer(bi)))
			_ = __moxie_recv
			return __moxie_recv.SSAName()
		}()), moxierun.Lit("__shutdown"))
	}
	if ch == chanVal {
		return true
	}
	if u := (*SSAUnOp)(asSSAUnOp(ch)); u != nil && (u != nil && u.X == chanVal) {
		return true
	}
	return false
}

func targetSelectsOnClosed(fn *SSAFunction) (ok bool) {
	if fn == nil || int32(len(fn.Blocks)) == 0 {
		return true
	}
	if !isSpawnTargetSig(fn.Signature) || int32(len(fn.NamedResults)) == 0 {
		return false
	}
	return terminationConsumed(fn, ssaMake(unsafe.Pointer(fn.NamedResults[0])), false)
}

func checkTerminationSelects(pkg *SSAPackage) {
	if pkg == nil {
		return
	}
	for mi1 := int32(0); mi1 < pkg.Members.n; mi1++ {
		m := pkg.Members.vals[mi1]
		_ = m
		fn := (*SSAFunction)(memberFunc(m))
		_ = fn
		if fn == nil {
			continue
		}
		if moxierun.BytesEqual([]byte(fn.name), moxierun.Lit("main")) && pkg.Pkg != nil && moxierun.BytesEqual([]byte(pkg.Pkg.Name), moxierun.Lit("main")) && !terminationConsumed(fn, SSAValue{}, true) {
			reportCompileError(moxierun.Lit("main must select on shutdown: add a `case <-shutdown:` arm to its select (or a non-blocking one at entry for a batch program), because a program that cannot be told to stop has to be killed"))
		}
		checkSpawnCalls(fn)
	}
}

func checkSpawnCalls(fn *SSAFunction) {
	if fn == nil {
		return
	}
	for _, blk := range fn.Blocks {
		_ = blk
		for _, instr := range blk.Instrs {
			_ = instr
			c := (*SSACall)(asCall(instr))
			_ = c
			if c == nil {
				continue
			}
			bi := (*SSABuiltin)(asSSABuiltin(c.Call.Value))
			_ = bi
			isBuiltin := bi != nil
			_ = isBuiltin
			if !isBuiltin || !moxierun.BytesEqual([]byte(func() []byte {
				__moxie_recv := (ssaMake(unsafe.Pointer(bi)))
				_ = __moxie_recv
				return __moxie_recv.SSAName()
			}()), moxierun.Lit("spawn")) || int32(len(c.Call.Args)) == 0 {
				continue
			}
			target := (*SSAFunction)(asSSAFunction(c.Call.Args[0]))
			_ = target
			isFn := target != nil
			_ = isFn
			if !isFn || target == nil {
				continue
			}
			if !targetSelectsOnClosed(target) {
				reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: "), []byte(target.name), moxierun.Lit(" never selects on its closed breaker; a spawned domain must handle termination, so its loop selects on <-closed and returns the breaker")}))
				continue
			}
			if gname, found := spawnTargetChannelGlobal(target); found {
				reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: "), []byte(target.name), moxierun.Lit(" reads channel global "), []byte(gname), moxierun.Lit("; a spawned domain's channels must be its parameters, so pass it through the spawn call")}))
			}
			if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
				checkWasmSpawnValueParams(target)
			}
		}
	}
}

func checkWasmSpawnValueParams(target *SSAFunction) {
	if target == nil || target.Signature == nil || target.Signature.Params == nil {
		return
	}
	for pi := int32(0); pi < target.Signature.Params.Len(); pi++ {
		pt := target.Signature.Params.At(pi).Typ
		_ = pt
		if pt == nil {
			continue
		}
		if types.AsTCChan(types.SafeUnderlying(pt)) != nil {
			continue
		}
		if typeNeedsCodec(pt) {
			reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: wasm value parameter "), []byte(irItoa(pi + 1)), moxierun.Lit(" of "), []byte(target.name), moxierun.Lit(" carries pointers or slices, which the wasm boundary cannot copy yet; pass it through a spawn channel")}))
		}
	}
}

func spawnTargetChannelGlobal(fn *SSAFunction) (name []byte, found bool) {
	for _, blk := range fn.Blocks {
		_ = blk
		for _, instr := range blk.Instrs {
			_ = instr
			u := (*SSAUnOp)(asUnOp(instr))
			_ = u
			if u == nil {
				continue
			}
			g := (*SSAGlobal)(asSSAGlobal(u.X))
			_ = g
			isGlobal := g != nil
			_ = isGlobal
			if !isGlobal {
				continue
			}
			if types.AsTCChan(types.SafeUnderlying(g.typ)) != nil {
				return []byte(g.name), true
			}
		}
	}
	return moxierun.Lit(""), false
}

func (e *irEmitter) checkSpawnTarget(fn *SSAFunction) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).checkSpawnTarget called on nil"))
	}
	if fn == nil || fn.Signature == nil {
		return true
	}
	sig := fn.Signature
	_ = sig
	if !isSpawnTargetSig(sig) {
		reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: "), []byte(fn.name), moxierun.Lit(" must be declared with exactly one result, (closed chan struct{}), which is the domain's breaker; a function without it cannot be spawned")}))
		return false
	}
	for _, blk := range fn.Blocks {
		_ = blk
		for _, instr := range blk.Instrs {
			_ = instr
			u := (*SSAUnOp)(asUnOp(instr))
			_ = u
			if u == nil {
				continue
			}
			g := (*SSAGlobal)(asSSAGlobal(u.X))
			_ = g
			isGlobal := g != nil
			_ = isGlobal
			if !isGlobal {
				continue
			}
			if types.AsTCChan(types.SafeUnderlying(g.typ)) != nil {
				reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: "), []byte(fn.name), moxierun.Lit(" reads channel global "), []byte(g.name), moxierun.Lit("; a spawned domain's channels must be its parameters, so pass it through the spawn call")}))
				return false
			}
		}
	}
	if !targetSelectsOnClosed(fn) {
		reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: "), []byte(fn.name), moxierun.Lit(" never selects on its closed breaker; a spawned domain must handle termination, so its loop selects on <-closed and returns the breaker")}))
		return false
	}
	return true
}

func (e *irEmitter) spawnArgCopy(t types.Type, val []byte) (reg []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).spawnArgCopy called on nil"))
	}
	if w := []byte(opaquePointerPath(t, 0)); int32(len(w)) != 0 {
		reportCompileError([]byte(opaquePointerCrossing(moxierun.Lit("spawn value parameter of type"), t, []byte(w))))
	}
	lt := []byte(e.llvmType(t))
	_ = lt
	e.nextReg++
	alloca := moxierun.Concat(moxierun.Lit("%spawnarg"), []byte(irItoa(e.nextReg)))
	_ = alloca
	e.w(moxierun.Lit("  "))
	e.w(alloca)
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(lt))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(lt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(val))
	e.w(moxierun.Lit(", ptr "))
	e.w(alloca)
	e.w(moxierun.Lit("\n"))
	budget := e.frameBudget(t, nil, 0)
	_ = budget
	note := []byte(e.frameNote(t, moxierun.Lit(""), moxierun.Lit("")))
	_ = note
	notePtr := moxierun.Lit("ptr null")
	_ = notePtr
	noteLen := moxierun.Lit("0")
	_ = noteLen
	if int32(len(note)) > 0 {
		notePtr = moxierun.Concat(moxierun.Lit("ptr "), []byte(e.strConstGlobal(e.addStringConst([]byte(note)))))
		noteLen = []byte(irItoa64(int64(int32(len(note)))))
	}
	desc := []byte(e.emitTypeDescFor(t))
	_ = desc
	e.nextReg++
	copyReg := moxierun.Concat(moxierun.Lit("%spawnargc"), []byte(irItoa(e.nextReg)))
	_ = copyReg
	e.w(moxierun.Lit("  "))
	e.w(copyReg)
	e.w(moxierun.Lit(" = call ptr @runtime.SpawnArgCopy(ptr "))
	e.w(alloca)
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(desc))
	e.w(moxierun.Lit(", i32 "))
	e.w([]byte(irItoa(budget)))
	e.w(moxierun.Lit(", "))
	e.w(notePtr)
	e.w(moxierun.Lit(", i64 "))
	e.w(noteLen)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.SpawnArgCopy"), moxierun.Lit("ptr"), moxierun.Lit("ptr, ptr, i32, ptr, i64"))
	e.nextReg++
	reg = moxierun.Concat(moxierun.Lit("%spawnargv"), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(lt))
	e.w(moxierun.Lit(", ptr "))
	e.w(copyReg)
	e.w(moxierun.Lit("\n"))
	return []byte(reg)
}

func (e *irEmitter) emitSpawnCall(c *SSACall) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitSpawnCall called on nil"))
	}
	if e.ptrBits == 32 {
		e.emitWasmSpawnCall(c)
		return
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	targetFn := (*SSAFunction)(asSSAFunction(c.Call.Args[0]))
	_ = targetFn
	ok := targetFn != nil
	_ = ok
	if !ok {
		e.emitZeroReg([]byte(e.regName(ssaMake(unsafe.Pointer(c)))), func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(c)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())
		return
	}
	if !e.checkSpawnTarget(targetFn) {
		e.emitZeroReg([]byte(e.regName(ssaMake(unsafe.Pointer(c)))), func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(c)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())
		return
	}
	if !e.isPkgFunc(targetFn) {
		e.declareExternalFunc(targetFn)
	}

	var argTypes strlist
	_ = argTypes
	var argVals strlist
	_ = argVals
	var chanIdxs ilist
	_ = chanIdxs
	var edgeIdxs ilist
	_ = edgeIdxs
	var edgeEnds strlist
	_ = edgeEnds
	nChans := int32(0)
	_ = nChans
	for i := int32(1); i < int32(len(c.Call.Args)); i++ {
		arg := c.Call.Args[i]
		_ = arg
		lt := []byte(e.llvmType((arg).SSAType()))
		_ = lt
		if int32(len(lt)) == 0 || moxierun.BytesEqual([]byte(lt), moxierun.Lit("void")) {
			lt = moxierun.Lit("ptr")
		}
		argTypes.add([]byte(lt))
		if isEdgeType((arg).SSAType()) {
			edgeIdxs.add(int32(i - 1))
		}
		if isOwnershipEndType((arg).SSAType()) {

			argVals.add([]byte(e.operand(arg)))
			edgeEnds.add([]byte(e.operand(arg)))
		} else if types.AsTCChan(types.SafeUnderlying((arg).SSAType())) != nil {

			argVals.add([]byte(e.operand(arg)))
			chanIdxs.add(int32(i - 1))
			nChans++
		} else {

			argVals.add([]byte(e.spawnArgCopy((arg).SSAType(), []byte(e.operand(arg)))))
		}
	}

	var chanOrig strlist
	_ = chanOrig
	var own []byte
	_ = own
	for __moxie_i, ai := range chanIdxs {
		_ = __moxie_i
		_ = ai
		var ci int32 = int32(__moxie_i)
		_ = ci
		chanOrig.add([]byte(argVals[ai]))
		own = []byte(e.nextReg2(moxierun.Lit("sp")))
		e.w(moxierun.Lit("  "))
		e.w([]byte(own))
		e.w(moxierun.Lit(" = call ptr @runtime.NoteSpawnChan(i32 "))
		e.w([]byte(irItoa(ci)))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(argVals[ai]))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.NoteSpawnChan"), moxierun.Lit("ptr"), moxierun.Lit("i32, ptr"))
		argVals[ai] = own
	}

	structTy := moxierun.Lit("{")
	_ = structTy
	for __moxie_i, lt := range argTypes {
		_ = __moxie_i
		_ = lt
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			structTy = moxierun.Concat([]byte(structTy), moxierun.Lit(", "))
		}
		structTy = moxierun.Concat([]byte(structTy), []byte(lt))
	}
	structTy = moxierun.Concat([]byte(structTy), moxierun.Lit("}"))

	buf := []byte(e.nextReg2(moxierun.Lit("sp")))
	_ = buf
	e.w(moxierun.Lit("  "))
	e.w([]byte(buf))
	e.w(moxierun.Lit(" = alloca "))
	e.w(structTy)
	e.w(moxierun.Lit("\n"))
	for __moxie_i, av := range argVals {
		_ = __moxie_i
		_ = av
		var i int32 = int32(__moxie_i)
		_ = i
		g := []byte(e.nextReg2(moxierun.Lit("sp")))
		_ = g
		e.w(moxierun.Lit("  "))
		e.w([]byte(g))
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w(structTy)
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(buf))
		e.w(moxierun.Lit(", i32 0, i32 "))
		e.w([]byte(irItoa(int32(i))))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  store "))
		e.w([]byte(argTypes[i]))
		e.w(moxierun.Lit(" "))
		e.w([]byte(av))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(g))
		e.w(moxierun.Lit("\n"))
	}

	wrapperSym := []byte(e.emitSpawnWrapper(targetFn, argTypes, structTy, chanIdxs))
	_ = wrapperSym

	fnPtr := []byte(e.nextReg2(moxierun.Lit("sp")))
	_ = fnPtr
	e.w(moxierun.Lit("  "))
	e.w([]byte(fnPtr))
	e.w(moxierun.Lit(" = ptrtoint ptr "))
	e.w([]byte(wrapperSym))
	e.w(moxierun.Lit(" to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  call void @runtime.spawnDomain("))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(fnPtr))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(buf))
	e.w(moxierun.Lit(", i32 "))
	e.w([]byte(irItoa(nChans)))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.spawnDomain"), moxierun.Lit("void"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, i32")))

	for __moxie_i, orig := range chanOrig {
		_ = __moxie_i
		_ = orig
		var ci int32 = int32(__moxie_i)
		_ = ci
		e.w(moxierun.Lit("  call void @runtime.MarkParentPipeChannel(ptr "))
		e.w([]byte(orig))
		e.w(moxierun.Lit(", i16 "))
		e.w([]byte(irItoa(int32(ci) + 1)))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.MarkParentPipeChannel"), moxierun.Lit("void"), moxierun.Lit("ptr, i16"))
	}

	e.w(moxierun.Lit("  call i1 @runtime.PipeWaitChildReady(ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.PipeWaitChildReady"), moxierun.Lit("i1"), moxierun.Lit(""))

	reg := []byte(e.regName(ssaMake(unsafe.Pointer(c))))
	_ = reg
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = call ptr @runtime.SpawnLifecycleChannel(ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.SpawnLifecycleChannel"), moxierun.Lit("ptr"), moxierun.Lit(""))

	for _, ai := range edgeIdxs {
		_ = ai
		e.nextReg++
		gp := moxierun.Lit("%spedge")
		_ = gp
		gp = moxierun.Concat([]byte(gp), []byte(irItoa(e.nextReg)))
		e.w(moxierun.Lit("  "))
		e.w(gp)
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w(structTy)
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(buf))
		e.w(moxierun.Lit(", i32 0, i32 "))
		e.w([]byte(irItoa(ai)))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  call void @runtime.EdgeSpawnBind(ptr "))
		e.w(gp)
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.EdgeSpawnBind"), moxierun.Lit("void"), moxierun.Lit("ptr, ptr"))
	}
	for _, ev := range edgeEnds {
		_ = ev
		e.w(moxierun.Lit("  call void @runtime.EdgeBindHandle(ptr "))
		e.w([]byte(ev))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.EdgeBindHandle"), moxierun.Lit("void"), moxierun.Lit("ptr, ptr"))
	}
}

func isEdgeType(t types.Type) (ok bool) {
	n := types.AsNamed(t)
	_ = n
	isN := n != nil
	_ = isN
	if !isN || n == nil || n.Obj == nil {
		return false
	}
	return moxierun.BytesEqual([]byte(n.Obj.Name), moxierun.Lit("Edge")) && n.Obj.Pkg == nil
}

func isOwnershipEndType(t types.Type) (ok bool) {
	n := types.AsNamed(t)
	_ = n
	isN := n != nil
	_ = isN
	if !isN || n == nil || n.Obj == nil || n.Obj.Pkg != nil {
		return false
	}
	return moxierun.BytesEqual([]byte(n.Obj.Name), moxierun.Lit("Sender")) || moxierun.BytesEqual([]byte(n.Obj.Name), moxierun.Lit("Receiver"))
}

func isOwnershipType(t types.Type) (ok bool) {
	n := types.AsNamed(t)
	_ = n
	isN := n != nil
	_ = isN
	if !isN || n == nil || n.Obj == nil || n.Obj.Pkg != nil {
		return false
	}
	switch {
	case moxierun.BytesEqual([]byte(n.Obj.Name), moxierun.Lit("Edge")), moxierun.BytesEqual([]byte(n.Obj.Name), moxierun.Lit("Sender")), moxierun.BytesEqual([]byte(n.Obj.Name), moxierun.Lit("Receiver")):
		return true
	}
	return false
}

func (e *irEmitter) emitSpawnWrapper(targetFn *SSAFunction, argTypes [][]byte, structTy []byte, chanIdxs []int32) (sym []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitSpawnWrapper called on nil"))
	}
	sym = []byte(irSymbolSuffix([]byte(e.funcSymbol(targetFn)), moxierun.Lit("$gowrapper")))
	if e.spawnWrappers.Has([]byte(sym)) {
		return []byte(sym)
	}
	e.spawnWrappers.Set([]byte(sym), 1)

	savedSegs := e.segs
	_ = savedSegs
	savedBuf := e.buf
	_ = savedBuf
	e.segs = nil
	e.buf = nil

	savedCheckpoint := e.deferCheckpointOn
	_ = savedCheckpoint
	e.deferCheckpointOn = false

	e.w(moxierun.Lit("\ndefine linkonce_odr void "))
	e.w([]byte(sym))
	e.w(moxierun.Lit("(ptr %args) {\nentry:\n"))
	var loaded strlist
	_ = loaded
	for __moxie_i, lt := range argTypes {
		_ = __moxie_i
		_ = lt
		var i int32 = int32(__moxie_i)
		_ = i
		g := []byte(e.nextReg2(moxierun.Lit("gw")))
		_ = g
		e.w(moxierun.Lit("  "))
		e.w([]byte(g))
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w([]byte(structTy))
		e.w(moxierun.Lit(", ptr %args, i32 0, i32 "))
		e.w([]byte(irItoa(int32(i))))
		e.w(moxierun.Lit("\n"))
		ld := []byte(e.nextReg2(moxierun.Lit("gw")))
		_ = ld
		e.w(moxierun.Lit("  "))
		e.w([]byte(ld))
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(lt))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(g))
		e.w(moxierun.Lit("\n"))
		loaded.add([]byte(ld))
	}

	var own []byte
	_ = own
	for __moxie_i, ai := range chanIdxs {
		_ = __moxie_i
		_ = ai
		var ci int32 = int32(__moxie_i)
		_ = ci
		if ai < 0 || ai >= int32(int32(len(loaded))) {
			continue
		}
		own = []byte(e.nextReg2(moxierun.Lit("gw")))
		e.w(moxierun.Lit("  "))
		e.w([]byte(own))
		e.w(moxierun.Lit(" = call ptr @runtime.ChildChannelCopy(ptr "))
		e.w([]byte(loaded[ai]))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.ChildChannelCopy"), moxierun.Lit("ptr"), moxierun.Lit("ptr"))
		loaded[ai] = own
		e.w(moxierun.Lit("  call void @runtime.MarkChildPipeChannel(ptr "))
		e.w([]byte(own))
		e.w(moxierun.Lit(", i16 "))
		e.w([]byte(irItoa(int32(ci) + 1)))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.MarkChildPipeChannel"), moxierun.Lit("void"), moxierun.Lit("ptr, i16"))
	}
	e.w(moxierun.Lit("  call void @runtime.PipeChildReady(ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.PipeChildReady"), moxierun.Lit("void"), moxierun.Lit(""))

	retType := []byte(e.funcRetType(targetFn))
	_ = retType
	if int32(len(retType)) == 0 || moxierun.BytesEqual([]byte(retType), moxierun.Lit("void")) {
		e.w(moxierun.Lit("  call void "))
		e.w([]byte(e.funcSymbol(targetFn)))
		e.w(moxierun.Lit("("))
	} else {
		callReg := []byte(e.nextReg2(moxierun.Lit("gw")))
		_ = callReg
		e.w(moxierun.Lit("  "))
		e.w([]byte(callReg))
		e.w(moxierun.Lit(" = call "))
		e.w([]byte(retType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(e.funcSymbol(targetFn)))
		e.w(moxierun.Lit("("))
	}
	for __moxie_i, ld := range loaded {
		_ = __moxie_i
		_ = ld
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			e.w(moxierun.Lit(", "))
		}
		e.w([]byte(argTypes[i]))
		e.w(moxierun.Lit(" "))
		e.w([]byte(ld))
	}
	if int32(len(loaded)) > 0 {
		e.w(moxierun.Lit(", "))
	}
	e.w(moxierun.Lit("ptr null)\n"))
	e.w(moxierun.Lit("  ret void\n}\n"))

	e.assembleSegs()
	growStrings(&e.pendSpawnWrappers, e.buf)
	e.buf = savedBuf
	e.segs = savedSegs
	e.deferCheckpointOn = savedCheckpoint
	return []byte(sym)
}

func (e *irEmitter) emitSpawnWrappers() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitSpawnWrappers called on nil"))
	}
	for _, text := range e.spawnWrapperTexts {
		_ = text
		e.w([]byte(text))
	}
}
