package main

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

func structPtrFieldIdx(t []byte) (idx int32, ftype []byte) {
	if int32(len(t)) < 2 || t[0] != '{' {
		return 0, []byte(t)
	}
	var depth int32 = 0
	_ = depth
	fields := make(strlist, 0, 4)
	_ = fields
	start := int32(-1)
	_ = start
	for i := int32(0); i < int32(int32(len(t))); i++ {
		if t[i] == '{' {
			depth++
			if depth == 1 {
				start = i + 1
				for start < int32(int32(len(t))) && t[start] == ' ' {
					start++
				}
			}
		} else if t[i] == '}' {
			depth--
			if depth == 0 {
				field := []byte(mxutil.TrimSpace([]byte(t[start:i])))
				_ = field
				fields.add([]byte(field))
				break
			}
		} else if t[i] == ',' && depth == 1 {
			field := []byte(mxutil.TrimSpace([]byte(t[start:i])))
			_ = field
			fields.add([]byte(field))
			start = i + 1
			for start < int32(int32(len(t))) && t[start] == ' ' {
				start++
			}
		}
	}
	for __moxie_i, ft := range fields {
		_ = __moxie_i
		_ = ft
		var fi int32 = int32(__moxie_i)
		_ = fi
		if moxierun.BytesEqual([]byte(ft), moxierun.Lit("ptr")) {
			return int32(fi), []byte(ft)
		}
	}
	return 0, []byte(fields[0])
}

func (e *irEmitter) emitShift(b *SSABinOp, reg []byte, resT []byte, lv []byte, rv []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitShift called on nil"))
	}
	width := e.intBits([]byte(resT))
	_ = width

	shiftTyp := (b.X).SSAType()
	_ = shiftTyp
	if isUntypedBasicType(shiftTyp) && func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(b)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}() != nil {
		shiftTyp = func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(b)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()
	}
	op := []byte(e.llvmBinOp(b.Op, shiftTyp))
	_ = op
	if isNumericLiteral([]byte(rv)) {
		if n, ok := floatLitToInt([]byte(rv)); ok {
			if n >= int64(width) || n < 0 {
				if moxierun.BytesEqual([]byte(op), moxierun.Lit("ashr")) {
					e.nextReg++
					fill := moxierun.Concat(moxierun.Lit("%sh"), []byte(irItoa(e.nextReg)))
					_ = fill
					e.w(moxierun.Lit("  "))
					e.w(fill)
					e.w(moxierun.Lit(" = ashr "))
					e.w([]byte(resT))
					e.w(moxierun.Lit(" "))
					e.w([]byte(lv))
					e.w(moxierun.Lit(", "))
					e.w([]byte(irItoa(width - 1)))
					e.w(moxierun.Lit("\n"))
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = add "))
					e.w([]byte(resT))
					e.w(moxierun.Lit(" "))
					e.w(fill)
					e.w(moxierun.Lit(", 0\n"))
				} else {
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = add "))
					e.w([]byte(resT))
					e.w(moxierun.Lit(" 0, 0\n"))
				}
				e.setRegType(ssaMake(unsafe.Pointer(b)), []byte(reg), []byte(resT))
				return
			}
		}
	}
	if moxierun.BytesEqual([]byte(op), moxierun.Lit("ashr")) {
		e.nextReg++
		over := moxierun.Concat(moxierun.Lit("%sh"), []byte(irItoa(e.nextReg)))
		_ = over
		e.w(moxierun.Lit("  "))
		e.w(over)
		e.w(moxierun.Lit(" = icmp uge "))
		e.w([]byte(resT))
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(irItoa(width)))
		e.w(moxierun.Lit("\n"))
		e.nextReg++
		off := moxierun.Concat(moxierun.Lit("%sh"), []byte(irItoa(e.nextReg)))
		_ = off
		e.w(moxierun.Lit("  "))
		e.w(off)
		e.w(moxierun.Lit(" = select i1 "))
		e.w(over)
		e.w(moxierun.Lit(", "))
		e.w([]byte(resT))
		e.w(moxierun.Lit(" "))
		e.w([]byte(irItoa(width - 1)))
		e.w(moxierun.Lit(", "))
		e.w([]byte(resT))
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = ashr "))
		e.w([]byte(resT))
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w(off)
		e.w(moxierun.Lit("\n"))
	} else {
		e.nextReg++
		over := moxierun.Concat(moxierun.Lit("%sh"), []byte(irItoa(e.nextReg)))
		_ = over
		e.w(moxierun.Lit("  "))
		e.w(over)
		e.w(moxierun.Lit(" = icmp uge "))
		e.w([]byte(resT))
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(irItoa(width)))
		e.w(moxierun.Lit("\n"))
		e.nextReg++
		shifted := moxierun.Concat(moxierun.Lit("%sh"), []byte(irItoa(e.nextReg)))
		_ = shifted
		e.w(moxierun.Lit("  "))
		e.w(shifted)
		e.w(moxierun.Lit(" = "))
		e.w([]byte(op))
		e.w(moxierun.Lit(" "))
		e.w([]byte(resT))
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(rv))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = select i1 "))
		e.w(over)
		e.w(moxierun.Lit(", "))
		e.w([]byte(resT))
		e.w(moxierun.Lit(" 0, "))
		e.w([]byte(resT))
		e.w(moxierun.Lit(" "))
		e.w(shifted)
		e.w(moxierun.Lit("\n"))
	}
	e.setRegType(ssaMake(unsafe.Pointer(b)), []byte(reg), []byte(resT))
}

func intConstToFloat(v SSAValue, text []byte) (s []byte) {
	if k := (*SSAConst)(asSSAConst(v)); k != nil {
		if ci := types.AsConstInt(k.val); ci != nil && (ci != nil && ci.Unsigned) {
			return []byte(ensureFloatLit([]byte(ci.String())))
		}
	}
	return []byte(ensureFloatLit([]byte(text)))
}

func (e *irEmitter) widerIntType(b *SSABinOp, def []byte) (w []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).widerIntType called on nil"))
	}
	w = []byte(def)
	if !ssaIsNil(b.X) && (b.X).SSAType() != nil {
		if at := []byte(e.resolvedType(b.X, []byte(e.llvmType((b.X).SSAType())))); e.intBits([]byte(at)) > e.intBits([]byte(w)) {
			w = []byte(at)
		}
	}
	if !ssaIsNil(b.Y) && (b.Y).SSAType() != nil {
		if at := []byte(e.resolvedType(b.Y, []byte(e.llvmType((b.Y).SSAType())))); e.intBits([]byte(at)) > e.intBits([]byte(w)) {
			w = []byte(at)
		}
	}
	return []byte(w)
}

func (e *irEmitter) emitBinOp(b *SSABinOp) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitBinOp called on nil"))
	}
	if ssaIsNil(b.X) || (b.X).SSAType() == nil {
		recov := false
		_ = recov
		if ssaIsNil(b.X) {
			cctx.binopNilX++
			tR0 := int64(0)
			_ = tR0
			if cctx.blkDiagOn {
				tR0 = runtime.NowNano()
			}
			for _, blk := range e.curFunc.Blocks {
				_ = blk
				for __moxie_i, inst := range blk.Instrs {
					_ = __moxie_i
					_ = inst
					var i int32 = int32(__moxie_i)
					_ = i
					if (*SSABinOp)(asBinOp(inst)) == b && i > 0 {
						if prev := (*SSAUnOp)(asUnOp(blk.Instrs[i-1])); prev != nil && prev.Op == OpMul {
							b.X = ssaMake(unsafe.Pointer(prev))
							recov = true
						}
					}
				}
				if recov {
					break
				}
			}
			if cctx.blkDiagOn {
				cctx.binopRecNano += runtime.NowNano() - tR0
			}
		}
		if !recov && !ssaIsNil(b.X) {
			rt2 := []byte(e.resolvedType(b.X, moxierun.Lit("i32")))
			_ = rt2
			if !moxierun.BytesEqual([]byte(rt2), moxierun.Lit("i32")) && int32(len(rt2)) != 0 && !(int32(len(rt2)) > 0 && rt2[0] == '{') {
				reg2 := []byte(e.regName(ssaMake(unsafe.Pointer(b))))
				_ = reg2
				lv2 := []byte(e.operand(b.X))
				_ = lv2
				rv2 := []byte(e.operand(b.Y))
				_ = rv2
				isNullRecov := (b.Op == OpEql || b.Op == OpNeq) && (moxierun.BytesEqual([]byte(rv2), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(rv2), moxierun.Lit("zeroinitializer")) || moxierun.BytesEqual([]byte(lv2), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(lv2), moxierun.Lit("zeroinitializer")))
				_ = isNullRecov
				if isNullRecov && int32(len(rt2)) > 0 && rt2[0] == '{' {
					aggVal := []byte(lv2)
					_ = aggVal
					if moxierun.BytesEqual([]byte(lv2), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(lv2), moxierun.Lit("zeroinitializer")) {
						aggVal = []byte(rv2)
					}
					fi, ft := structPtrFieldIdx([]byte(rt2))
					_ = fi
					_ = ft
					e.nextReg++
					extReg := moxierun.Concat(moxierun.Lit("%ne"), []byte(irItoa(e.nextReg)))
					_ = extReg
					e.w(moxierun.Lit("  "))
					e.w(extReg)
					e.w(moxierun.Lit(" = extractvalue "))
					e.w([]byte(rt2))
					e.w(moxierun.Lit(" "))
					e.w([]byte(aggVal))
					e.w(moxierun.Lit(", "))
					e.w([]byte(irItoa(fi)))
					e.w(moxierun.Lit("\n"))
					curVal := extReg
					_ = curVal
					if !moxierun.BytesEqual([]byte(ft), moxierun.Lit("ptr")) {
						if e.intBits([]byte(ft)) > 0 {
							e.nextReg++
							castReg := moxierun.Concat(moxierun.Lit("%ne"), []byte(irItoa(e.nextReg)))
							_ = castReg
							e.w(moxierun.Lit("  "))
							e.w(castReg)
							e.w(moxierun.Lit(" = inttoptr "))
							e.w([]byte(ft))
							e.w(moxierun.Lit(" "))
							e.w(curVal)
							e.w(moxierun.Lit(" to ptr\n"))
							curVal = castReg
						}
						ft = moxierun.Lit("ptr")
					}
					cmpOp := moxierun.Lit("icmp eq")
					_ = cmpOp
					if b.Op == OpNeq {
						cmpOp = moxierun.Lit("icmp ne")
					}
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg2))
					e.w(moxierun.Lit(" = "))
					e.w(cmpOp)
					e.w(moxierun.Lit(" "))
					e.w([]byte(ft))
					e.w(moxierun.Lit(" "))
					e.w(curVal)
					e.w(moxierun.Lit(", null\n"))
					e.setRegType(ssaMake(unsafe.Pointer(b)), []byte(reg2), moxierun.Lit("i1"))
					return
				}
				op2 := []byte(e.llvmBinOp(b.Op, nil))
				_ = op2
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg2))
				e.w(moxierun.Lit(" = "))
				e.w([]byte(op2))
				e.w(moxierun.Lit(" "))
				e.w([]byte(rt2))
				e.w(moxierun.Lit(" "))
				e.w([]byte(lv2))
				e.w(moxierun.Lit(", "))
				e.w([]byte(rv2))
				e.w(moxierun.Lit("\n"))
				e.setRegType(ssaMake(unsafe.Pointer(b)), []byte(reg2), []byte(rt2))
				return
			}
		}
		if !recov {
			e.emitZeroReg([]byte(e.regName(ssaMake(unsafe.Pointer(b)))), func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(b)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}())
			return
		}
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(b))))
	_ = reg
	lt := []byte(e.llvmType((b.X).SSAType()))
	_ = lt
	if moxierun.BytesEqual([]byte(lt), moxierun.Lit("void")) && !ssaIsNil(b.Y) {
		lt = []byte(e.llvmType((b.Y).SSAType()))
	}
	if (*SSAIndexAddr)(asSSAIndexAddr(b.X)) == nil {
		if at, ok := e.allocTypes.get(b.X); ok && !moxierun.BytesEqual([]byte(at), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(at), moxierun.Lit("void")) && !moxierun.BytesEqual([]byte(at), []byte(lt)) {
			isScalarToAgg := int32(len(lt)) > 0 && (lt[0] == 'i' || moxierun.BytesEqual([]byte(lt), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(lt), moxierun.Lit("float"))) && int32(len(at)) > 0 && at[0] == '{'
			_ = isScalarToAgg
			isAggToScalar := int32(len(lt)) > 0 && lt[0] == '{' && int32(len(at)) > 0 && (at[0] == 'i' || moxierun.BytesEqual([]byte(at), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(at), moxierun.Lit("float")))
			_ = isAggToScalar
			if !isScalarToAgg && !isAggToScalar {
				lt = []byte(at)
			}
		}
	}

	if b.Op == OpOr && !ssaIsNil(b.X) && !ssaIsNil(b.Y) && (b.X).SSAType() != nil {
		if sl := types.AsSlice(types.SafeUnderlying((b.X).SSAType())); sl != nil {
			e.emitConcatStmt([]byte(reg), sl, b)
			return
		}
		if e.isStringLike((b.X).SSAType()) {
			e.emitConcatStmt([]byte(reg), types.NewSlice(types.Typ[types.Uint8].Type()), b)
			return
		}
	}
	lv := []byte(e.operand(b.X))
	_ = lv
	rv := []byte(e.operand(b.Y))
	_ = rv

	if (b.Op == OpEql || b.Op == OpNeq) && !ssaIsNil(b.X) && (b.X).SSAType() != nil && !ssaIsNil(b.Y) && (b.Y).SSAType() != nil {
		xIfaceCmp := false
		_ = xIfaceCmp
		yIfaceCmp := false
		_ = yIfaceCmp
		xIfaceCmp = types.AsTCInterface(types.SafeUnderlying((b.X).SSAType())) != nil
		yIfaceCmp = types.AsTCInterface(types.SafeUnderlying((b.Y).SSAType())) != nil
		isNullCmpEarly := moxierun.BytesEqual([]byte(rv), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(rv), moxierun.Lit("zeroinitializer")) || moxierun.BytesEqual([]byte(lv), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(lv), moxierun.Lit("zeroinitializer"))
		_ = isNullCmpEarly
		if xIfaceCmp != yIfaceCmp && !isNullCmpEarly {
			var cmpIfaceLLVM []byte
			_ = cmpIfaceLLVM
			var cmpIfaceVal []byte
			_ = cmpIfaceVal
			var cmpConc SSAValue
			_ = cmpConc
			var cmpConcT []byte
			_ = cmpConcT
			var cmpConcV []byte
			_ = cmpConcV
			if xIfaceCmp {
				cmpIfaceLLVM = []byte(lt)
				cmpIfaceVal = []byte(lv)
				cmpConc = b.Y
				cmpConcT = []byte(e.llvmType((b.Y).SSAType()))
				cmpConcV = []byte(rv)
			} else {
				cmpIfaceLLVM = []byte(e.llvmType((b.Y).SSAType()))
				cmpIfaceVal = []byte(rv)
				cmpConc = b.X
				cmpConcT = []byte(e.llvmType((b.X).SSAType()))
				cmpConcV = []byte(lv)
			}
			if at, ok := e.allocTypes.get(cmpConc); ok && int32(len(at)) != 0 && !moxierun.BytesEqual([]byte(at), moxierun.Lit("void")) {
				cmpConcT = []byte(at)
			}
			if moxierun.BytesEqual([]byte(cmpIfaceLLVM), []byte(e.ifaceType())) && int32(len(cmpConcT)) != 0 && !moxierun.BytesEqual([]byte(cmpConcT), []byte(e.ifaceType())) && !moxierun.BytesEqual([]byte(cmpConcT), moxierun.Lit("{ptr, ptr}")) {
				var cmpIfaceSSA types.Type
				_ = cmpIfaceSSA
				if xIfaceCmp {
					cmpIfaceSSA = (b.X).SSAType()
				} else {
					cmpIfaceSSA = (b.Y).SSAType()
				}
				bxT, bxV := e.boxConcreteToIfaceParam(cmpIfaceSSA, cmpConc, []byte(cmpConcT), []byte(cmpConcV))
				_ = bxT
				_ = bxV
				if moxierun.BytesEqual([]byte(bxT), []byte(e.ifaceType())) {
					iaP := []byte(e.ifacePtrPair([]byte(cmpIfaceVal)))
					_ = iaP
					ibP := []byte(e.ifacePtrPair([]byte(bxV)))
					_ = ibP
					if b.Op == OpEql {
						e.w(moxierun.Lit("  "))
						e.w([]byte(reg))
						e.w(moxierun.Lit(" = call i1 @runtime.interfaceEqual({ptr, ptr} "))
						e.w([]byte(iaP))
						e.w(moxierun.Lit(", {ptr, ptr} "))
						e.w([]byte(ibP))
						e.w(moxierun.Lit(", ptr null)\n"))
					} else {
						e.nextReg++
						iNq := moxierun.Concat(moxierun.Lit("%ineq"), []byte(irItoa(e.nextReg)))
						_ = iNq
						e.w(moxierun.Lit("  "))
						e.w(iNq)
						e.w(moxierun.Lit(" = call i1 @runtime.interfaceEqual({ptr, ptr} "))
						e.w([]byte(iaP))
						e.w(moxierun.Lit(", {ptr, ptr} "))
						e.w([]byte(ibP))
						e.w(moxierun.Lit(", ptr null)\n"))
						e.w(moxierun.Lit("  "))
						e.w([]byte(reg))
						e.w(moxierun.Lit(" = xor i1 "))
						e.w(iNq)
						e.w(moxierun.Lit(", true\n"))
					}
					e.declareRuntime(moxierun.Lit("runtime.interfaceEqual"), moxierun.Lit("i1"), moxierun.Lit("{ptr, ptr}, {ptr, ptr}"))
					return
				}
			}
		}
	}
	if (b.X).SSAType() != nil && e.isStringLike((b.X).SSAType()) && (moxierun.BytesEqual([]byte(lt), []byte(e.sliceType())) || moxierun.BytesEqual([]byte(lt), moxierun.Lit("ptr")) || moxierun.BytesEqual([]byte(lt), moxierun.Lit("void"))) {
		isActuallyIface := false
		_ = isActuallyIface
		if at, ok := e.allocTypes.get(b.X); ok && moxierun.BytesEqual([]byte(at), []byte(e.ifaceType())) {
			isActuallyIface = true
		}
		rvOK := true
		_ = rvOK
		if !ssaIsNil(b.Y) {
			rvType := []byte(e.llvmType((b.Y).SSAType()))
			_ = rvType
			rvResolved := []byte(e.resolvedType(b.Y, []byte(rvType)))
			_ = rvResolved
			if load := (*SSAUnOp)(asSSAUnOp(b.Y)); load != nil && (load != nil && load.Op == OpMul) {
				if g := (*SSAGlobal)(asSSAGlobal(load.X)); g != nil {
					if gt, ok3 := e.globalTypes.get2([]byte(e.globalName(g))); ok3 {
						rvResolved = []byte(gt)
					}
				}
			}
			if e.intBits([]byte(rvResolved)) > 0 {
				rvOK = false
			}
		}
		if !isActuallyIface && rvOK {
			e.emitStringCompare([]byte(reg), b.Op, []byte(lv), []byte(rv))
			return
		}
	}

	isStringOp := moxierun.BytesEqual([]byte(lt), []byte(e.sliceType()))
	_ = isStringOp
	if (b.X).SSAType() != nil && !textSlice((b.X).SSAType()) {
		isStringOp = false
	}

	lvIsIface := moxierun.BytesEqual([]byte(lt), []byte(e.ifaceType()))
	_ = lvIsIface
	if !lvIsIface && !ssaIsNil(b.X) && (b.X).SSAType() != nil {
		if types.AsTCInterface(types.SafeUnderlying((b.X).SSAType())) != nil {
			lvIsIface = true
		}
	}
	if !isStringOp && !lvIsIface && (b.Op == OpEql || b.Op == OpNeq) {
		rvIsStr := int32(len(rv)) > 6 && rv[0] == '{' && rv[2] == 'p' && rv[3] == 't' && rv[4] == 'r'
		_ = rvIsStr
		if rvIsStr {
			sty := []byte(e.sliceType())
			_ = sty
			if !moxierun.BytesEqual([]byte(lt), []byte(sty)) && !moxierun.BytesEqual([]byte(lt), moxierun.Lit("void")) && int32(len(lt)) > 0 && lt[0] == '{' {
				e.nextReg++
				cast := moxierun.Concat(moxierun.Lit("%sbc"), []byte(irItoa(e.nextReg)))
				_ = cast
				e.w(moxierun.Lit("  "))
				e.w(cast)
				e.w(moxierun.Lit(" = alloca "))
				e.w([]byte(sty))
				e.w(moxierun.Lit("\n"))
				e.nextReg++
				tmp := moxierun.Concat(moxierun.Lit("%sbc"), []byte(irItoa(e.nextReg)))
				_ = tmp
				e.w(moxierun.Lit("  "))
				e.w(tmp)
				e.w(moxierun.Lit(" = alloca "))
				e.w([]byte(lt))
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  store "))
				e.w([]byte(lt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(lv))
				e.w(moxierun.Lit(", ptr "))
				e.w(tmp)
				e.w(moxierun.Lit("\n"))
				e.nextReg++
				reloaded := moxierun.Concat(moxierun.Lit("%sbc"), []byte(irItoa(e.nextReg)))
				_ = reloaded
				e.w(moxierun.Lit("  "))
				e.w(reloaded)
				e.w(moxierun.Lit(" = load "))
				e.w([]byte(sty))
				e.w(moxierun.Lit(", ptr "))
				e.w(tmp)
				e.w(moxierun.Lit("\n"))
				lv = reloaded
			}
			lt = []byte(sty)
			isStringOp = true
		}
	}
	if isStringOp {
		rvOK2 := true
		_ = rvOK2
		if !ssaIsNil(b.Y) {
			if load := (*SSAUnOp)(asSSAUnOp(b.Y)); load != nil && (load != nil && load.Op == OpMul) {
				if g := (*SSAGlobal)(asSSAGlobal(load.X)); g != nil {
					if gt, ok3 := e.globalTypes.get2([]byte(e.globalName(g))); ok3 && e.intBits([]byte(gt)) > 0 {
						rvOK2 = false
					}
				}
			}
		}
		if rvOK2 {
			e.emitStringCompare([]byte(reg), b.Op, []byte(lv), []byte(rv))
			return
		}
	}
	isNullCmp := (b.Op == OpEql || b.Op == OpNeq) && (moxierun.BytesEqual([]byte(rv), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(rv), moxierun.Lit("zeroinitializer")) || moxierun.BytesEqual([]byte(lv), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(lv), moxierun.Lit("zeroinitializer")))
	_ = isNullCmp
	if isNullCmp && int32(len(lt)) > 0 && lt[0] == '{' && !moxierun.BytesEqual([]byte(lt), moxierun.Lit("{ptr, ptr}")) && !moxierun.BytesEqual([]byte(lt), []byte(e.sliceType())) && !moxierun.BytesEqual([]byte(lt), []byte(e.ifaceType())) {
		aggVal := []byte(lv)
		_ = aggVal
		if moxierun.BytesEqual([]byte(lv), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(lv), moxierun.Lit("zeroinitializer")) {
			aggVal = []byte(rv)
		}
		curType := []byte(lt)
		_ = curType
		curVal := []byte(aggVal)
		_ = curVal
		for int32(len(curType)) > 0 && curType[0] == '{' {
			e.nextReg++
			extReg := moxierun.Concat(moxierun.Lit("%ne"), []byte(irItoa(e.nextReg)))
			_ = extReg
			e.w(moxierun.Lit("  "))
			e.w(extReg)
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(curType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(curVal))
			e.w(moxierun.Lit(", 0\n"))
			curVal = extReg
			curType = []byte(e.structField0Type([]byte(curType)))
		}
		if !moxierun.BytesEqual([]byte(curType), moxierun.Lit("ptr")) {
			curType = moxierun.Lit("ptr")
		}
		cmpOp := moxierun.Lit("icmp eq")
		_ = cmpOp
		if b.Op == OpNeq {
			cmpOp = moxierun.Lit("icmp ne")
		}
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = "))
		e.w(cmpOp)
		e.w(moxierun.Lit(" "))
		e.w([]byte(curType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(curVal))
		e.w(moxierun.Lit(", null\n"))
		return
	}
	if isNullCmp && (b.X).SSAType() != nil {
		u := types.SafeUnderlying((b.X).SSAType())
		_ = u
		isIface := types.AsTCInterface(u) != nil
		_ = isIface
		isSlice := types.AsSlice(u) != nil
		_ = isSlice
		isSig := types.AsSignature(u) != nil
		_ = isSig
		isPtr := types.AsPointer(u) != nil
		_ = isPtr
		if !isPtr {
			if b2 := types.AsBasic(u); b2 != nil && (b2.Kind == types.UnsafePointer) {
				isPtr = true
			}
		}
		isMap := types.AsTCMap(u) != nil
		_ = isMap
		isChan := types.AsTCChan(u) != nil
		_ = isChan
		if !isIface && !isSlice && !isSig && !isPtr && u == nil && (moxierun.BytesEqual([]byte(lt), moxierun.Lit("{ptr, ptr}")) || moxierun.BytesEqual([]byte(lt), []byte(e.ifaceType())) || moxierun.BytesEqual([]byte(lt), moxierun.ConcatN([][]byte{moxierun.Lit("{ptr, "), []byte(e.intptrType()), moxierun.Lit("}")}))) {
			isIface = true
		}
		if isSig {
			e.nextReg++
			extReg := moxierun.Concat(moxierun.Lit("%ne"), []byte(irItoa(e.nextReg)))
			_ = extReg
			aggVal := []byte(lv)
			_ = aggVal
			if moxierun.BytesEqual([]byte(lv), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(lv), moxierun.Lit("zeroinitializer")) {
				aggVal = []byte(rv)
			}
			e.w(moxierun.Lit("  "))
			e.w(extReg)
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(lt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(aggVal))
			e.w(moxierun.Lit(", 1\n"))
			cmpOp := moxierun.Lit("icmp eq")
			_ = cmpOp
			if b.Op == OpNeq {
				cmpOp = moxierun.Lit("icmp ne")
			}
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = "))
			e.w(cmpOp)
			e.w(moxierun.Lit(" ptr "))
			e.w(extReg)
			e.w(moxierun.Lit(", null\n"))
			return
		}
		if (isMap || isChan) && moxierun.BytesEqual([]byte(lt), moxierun.Lit("ptr")) {
			isPtr = true
		}
		if isIface || isSlice || ((isMap || isChan) && !moxierun.BytesEqual([]byte(lt), moxierun.Lit("ptr"))) || e.isStringLike((b.X).SSAType()) {
			e.nextReg++
			extReg := moxierun.Concat(moxierun.Lit("%ne"), []byte(irItoa(e.nextReg)))
			_ = extReg
			aggVal := []byte(lv)
			_ = aggVal
			if moxierun.BytesEqual([]byte(lv), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(lv), moxierun.Lit("zeroinitializer")) {
				aggVal = []byte(rv)
			}
			e.w(moxierun.Lit("  "))
			e.w(extReg)
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(lt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(aggVal))
			e.w(moxierun.Lit(", 0\n"))
			cmpOp := moxierun.Lit("icmp eq")
			_ = cmpOp
			if b.Op == OpNeq {
				cmpOp = moxierun.Lit("icmp ne")
			}
			if moxierun.BytesEqual([]byte(lt), []byte(e.ifaceType())) {
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg))
				e.w(moxierun.Lit(" = "))
				e.w(cmpOp)
				e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" "), []byte(e.intptrType()), moxierun.Lit(" ")}))
				e.w(extReg)
				e.w(moxierun.Lit(", 0\n"))
			} else {
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg))
				e.w(moxierun.Lit(" = "))
				e.w(cmpOp)
				e.w(moxierun.Lit(" ptr "))
				e.w(extReg)
				e.w(moxierun.Lit(", null\n"))
			}
			return
		}
		if isPtr {
			cmpOp := moxierun.Lit("icmp eq")
			_ = cmpOp
			if b.Op == OpNeq {
				cmpOp = moxierun.Lit("icmp ne")
			}
			ptrVal := []byte(lv)
			_ = ptrVal
			if moxierun.BytesEqual([]byte(lv), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(lv), moxierun.Lit("zeroinitializer")) {
				ptrVal = []byte(rv)
			}
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = "))
			e.w(cmpOp)
			e.w(moxierun.Lit(" ptr "))
			e.w([]byte(ptrVal))
			e.w(moxierun.Lit(", null\n"))
			return
		}
	}
	if (b.Op == OpEql || b.Op == OpNeq) && (b.X).SSAType() != nil {
		if st := types.AsTCStruct(types.SafeUnderlying((b.X).SSAType())); st != nil && (int32(len(lt)) > 0 && lt[0] == '{') {
			slt := []byte(e.llvmStructType(st))
			_ = slt
			e.emitStructCompare([]byte(reg), b.Op, st, []byte(slt), []byte(lv), []byte(rv))
			return
		}
		if ar := types.AsArray(types.SafeUnderlying((b.X).SSAType())); ar != nil && (int32(len(lt)) > 0 && lt[0] == '[') {
			e.emitArrayCompare([]byte(reg), b.Op, ar, []byte(lt), []byte(lv), []byte(rv))
			return
		}

		if sl := types.AsSlice(types.SafeUnderlying((b.X).SSAType())); sl != nil && (!textSlice((b.X).SSAType())) {
			if !moxierun.BytesEqual([]byte(lt), []byte(e.sliceType())) {
				e.w(moxierun.Lit("  ; unsupported slice compare\n"))
				return
			}
			e.emitValueCompare([]byte(reg), b.Op, sl.Type(), []byte(lt), []byte(lv), []byte(rv), false)
			return
		}
		u2 := types.SafeUnderlying((b.X).SSAType())
		_ = u2
		isSig2 := types.AsSignature(u2) != nil
		_ = isSig2
		isIfce2 := types.AsTCInterface(u2) != nil
		_ = isIfce2
		if !isSig2 && !isIfce2 && u2 == nil && (moxierun.BytesEqual([]byte(lt), moxierun.Lit("{ptr, ptr}")) || moxierun.BytesEqual([]byte(lt), []byte(e.ifaceType()))) {
			isIfce2 = true
		}
		if !isSig2 && !isIfce2 && !ssaIsNil(b.Y) && (b.Y).SSAType() != nil {
			u2y := types.SafeUnderlying((b.Y).SSAType())
			_ = u2y
			isIfce2y := types.AsTCInterface(u2y) != nil
			_ = isIfce2y
			if isIfce2y {
				isIfce2 = true
			}
		}
		if !isSig2 && !isIfce2 && moxierun.BytesEqual([]byte(lt), moxierun.Lit("ptr")) && !ssaIsNil(b.Y) && (b.Y).SSAType() != nil {
			rt2c := []byte(e.llvmType((b.Y).SSAType()))
			_ = rt2c
			if moxierun.BytesEqual([]byte(rt2c), moxierun.Lit("{ptr, ptr}")) || moxierun.BytesEqual([]byte(rt2c), []byte(e.ifaceType())) {
				isIfce2 = true
			}
		}
		if isSig2 || isIfce2 {

			if !isSig2 && !ssaIsNil(b.Y) && (b.Y).SSAType() != nil {
				yIfce := types.AsTCInterface(types.SafeUnderlying((b.Y).SSAType())) != nil
				_ = yIfce
				if yIfce && moxierun.BytesEqual([]byte(lt), []byte(e.ifaceType())) {
					ity := []byte(e.ifaceType())
					_ = ity
					_ = ity
					aPair := []byte(e.ifacePtrPair([]byte(lv)))
					_ = aPair
					bPair := []byte(e.ifacePtrPair([]byte(rv)))
					_ = bPair
					if b.Op == OpEql {
						e.w(moxierun.Lit("  "))
						e.w([]byte(reg))
						e.w(moxierun.Lit(" = call i1 @runtime.interfaceEqual({ptr, ptr} "))
						e.w([]byte(aPair))
						e.w(moxierun.Lit(", {ptr, ptr} "))
						e.w([]byte(bPair))
						e.w(moxierun.Lit(", ptr null)\n"))
					} else {
						e.nextReg++
						eqr := moxierun.Concat(moxierun.Lit("%ieq"), []byte(irItoa(e.nextReg)))
						_ = eqr
						e.w(moxierun.Lit("  "))
						e.w(eqr)
						e.w(moxierun.Lit(" = call i1 @runtime.interfaceEqual({ptr, ptr} "))
						e.w([]byte(aPair))
						e.w(moxierun.Lit(", {ptr, ptr} "))
						e.w([]byte(bPair))
						e.w(moxierun.Lit(", ptr null)\n"))
						e.w(moxierun.Lit("  "))
						e.w([]byte(reg))
						e.w(moxierun.Lit(" = xor i1 "))
						e.w(eqr)
						e.w(moxierun.Lit(", true\n"))
					}
					e.declareRuntime(moxierun.Lit("runtime.interfaceEqual"), moxierun.Lit("i1"), moxierun.Lit("{ptr, ptr}, {ptr, ptr}"))
					return
				}
			}
			nilField := moxierun.Lit("0")
			_ = nilField
			if isSig2 {
				nilField = moxierun.Lit("1")
			}
			rt2 := moxierun.Lit("ptr")
			_ = rt2
			if !ssaIsNil(b.Y) && (b.Y).SSAType() != nil {
				rt2 = []byte(e.llvmType((b.Y).SSAType()))
			}
			if at, ok := e.allocTypes.get(b.Y); ok && int32(len(at)) != 0 {
				rt2 = []byte(at)
			}
			if (moxierun.BytesEqual([]byte(lt), moxierun.Lit("{ptr, ptr}")) || moxierun.BytesEqual([]byte(lt), []byte(e.ifaceType()))) && moxierun.BytesEqual(rt2, moxierun.Lit("ptr")) {
				e.nextReg++
				extReg := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
				_ = extReg
				e.w(moxierun.Lit("  "))
				e.w(extReg)
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(lt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(lv))
				e.w(moxierun.Lit(", "))
				e.w(nilField)
				e.w(moxierun.Lit("\n"))
				cmpOp3 := moxierun.Lit("icmp eq")
				_ = cmpOp3
				if b.Op == OpNeq {
					cmpOp3 = moxierun.Lit("icmp ne")
				}
				ipt := []byte(e.intptrType())
				_ = ipt
				if moxierun.BytesEqual([]byte(lt), []byte(e.ifaceType())) && moxierun.BytesEqual(nilField, moxierun.Lit("0")) {
					e.nextReg++
					p2i := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
					_ = p2i
					e.w(moxierun.Lit("  "))
					e.w(p2i)
					e.w(moxierun.Lit(" = ptrtoint ptr "))
					e.w([]byte(rv))
					e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" to "), []byte(ipt), moxierun.Lit("\n")}))
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = "))
					e.w(cmpOp3)
					e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" "), []byte(ipt), moxierun.Lit(" ")}))
					e.w(extReg)
					e.w(moxierun.Lit(", "))
					e.w(p2i)
					e.w(moxierun.Lit("\n"))
				} else {
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = "))
					e.w(cmpOp3)
					e.w(moxierun.Lit(" ptr "))
					e.w(extReg)
					e.w(moxierun.Lit(", "))
					e.w([]byte(rv))
					e.w(moxierun.Lit("\n"))
				}
				return
			}
			if moxierun.BytesEqual([]byte(lt), moxierun.Lit("ptr")) && (moxierun.BytesEqual(rt2, moxierun.Lit("{ptr, ptr}")) || moxierun.BytesEqual(rt2, []byte(e.ifaceType()))) {
				e.nextReg++
				extReg := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
				_ = extReg
				e.w(moxierun.Lit("  "))
				e.w(extReg)
				e.w(moxierun.Lit(" = extractvalue "))
				e.w(rt2)
				e.w(moxierun.Lit(" "))
				e.w([]byte(rv))
				e.w(moxierun.Lit(", "))
				e.w(nilField)
				e.w(moxierun.Lit("\n"))
				cmpOp4 := moxierun.Lit("icmp eq")
				_ = cmpOp4
				if b.Op == OpNeq {
					cmpOp4 = moxierun.Lit("icmp ne")
				}
				if moxierun.BytesEqual(rt2, []byte(e.ifaceType())) && moxierun.BytesEqual(nilField, moxierun.Lit("0")) {
					ipt2 := []byte(e.intptrType())
					_ = ipt2
					e.nextReg++
					p2i := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
					_ = p2i
					e.w(moxierun.Lit("  "))
					e.w(p2i)
					e.w(moxierun.Lit(" = ptrtoint ptr "))
					e.w([]byte(lv))
					e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" to "), []byte(ipt2), moxierun.Lit("\n")}))
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = "))
					e.w(cmpOp4)
					e.w(moxierun.ConcatN([][]byte{moxierun.Lit(" "), []byte(ipt2), moxierun.Lit(" ")}))
					e.w(p2i)
					e.w(moxierun.Lit(", "))
					e.w(extReg)
					e.w(moxierun.Lit("\n"))
				} else {
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = "))
					e.w(cmpOp4)
					e.w(moxierun.Lit(" ptr "))
					e.w([]byte(lv))
					e.w(moxierun.Lit(", "))
					e.w(extReg)
					e.w(moxierun.Lit("\n"))
				}
				return
			}
			if (moxierun.BytesEqual([]byte(lt), moxierun.Lit("{ptr, ptr}")) || moxierun.BytesEqual([]byte(lt), []byte(e.ifaceType()))) && !moxierun.BytesEqual(rt2, moxierun.Lit("{ptr, ptr}")) && !moxierun.BytesEqual(rt2, []byte(e.ifaceType())) && !moxierun.BytesEqual(rt2, moxierun.Lit("ptr")) {
				sty := []byte(e.sliceType())
				_ = sty
				e.nextReg++
				dp := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
				_ = dp
				e.w(moxierun.Lit("  "))
				e.w(dp)
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(lt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(lv))
				e.w(moxierun.Lit(", 1\n"))
				if moxierun.BytesEqual(rt2, []byte(sty)) {
					baseID := e.nextReg
					_ = baseID
					nullLbl := moxierun.Concat(moxierun.Lit("fc.null"), []byte(irItoa(baseID)))
					_ = nullLbl
					cmpLbl := moxierun.Concat(moxierun.Lit("fc.cmp"), []byte(irItoa(baseID)))
					_ = cmpLbl
					mergeLbl := moxierun.Concat(moxierun.Lit("fc.merge"), []byte(irItoa(baseID)))
					_ = mergeLbl
					e.nextReg++
					nullChk := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
					_ = nullChk
					e.w(moxierun.Lit("  "))
					e.w(nullChk)
					e.w(moxierun.Lit(" = icmp eq ptr "))
					e.w(dp)
					e.w(moxierun.Lit(", null\n"))
					e.w(moxierun.Lit("  br i1 "))
					e.w(nullChk)
					e.w(moxierun.Lit(", label %"))
					e.w(nullLbl)
					e.w(moxierun.Lit(", label %"))
					e.w(cmpLbl)
					e.w(moxierun.Lit("\n"))
					e.w(nullLbl)
					e.w(moxierun.Lit(":\n"))
					e.w(moxierun.Lit("  br label %"))
					e.w(mergeLbl)
					e.w(moxierun.Lit("\n"))
					e.w(cmpLbl)
					e.w(moxierun.Lit(":\n"))
					e.nextReg++
					ldp := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
					_ = ldp
					e.w(moxierun.Lit("  "))
					e.w(ldp)
					e.w(moxierun.Lit(" = load "))
					e.w([]byte(sty))
					e.w(moxierun.Lit(", ptr "))
					e.w(dp)
					e.w(moxierun.Lit("\n"))
					e.nextReg++
					eqR := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
					_ = eqR
					e.w(moxierun.Lit("  "))
					e.w(eqR)
					e.w(moxierun.Lit(" = call i1 @runtime.stringEqual("))
					e.w([]byte(sty))
					e.w(moxierun.Lit(" "))
					e.w(ldp)
					e.w(moxierun.Lit(", "))
					e.w([]byte(sty))
					e.w(moxierun.Lit(" "))
					e.w([]byte(rv))
					e.w(moxierun.Lit(", ptr null)\n"))
					e.declareRuntime(moxierun.Lit("runtime.stringEqual"), moxierun.Lit("i1"), moxierun.ConcatN([][]byte{[]byte(sty), moxierun.Lit(", "), []byte(sty)}))
					cmpResult := eqR
					_ = cmpResult
					if b.Op == OpNeq {
						e.nextReg++
						cmpResult = moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
						e.w(moxierun.Lit("  "))
						e.w(cmpResult)
						e.w(moxierun.Lit(" = xor i1 "))
						e.w(eqR)
						e.w(moxierun.Lit(", true\n"))
					}
					e.w(moxierun.Lit("  br label %"))
					e.w(mergeLbl)
					e.w(moxierun.Lit("\n"))
					e.w(mergeLbl)
					e.w(moxierun.Lit(":\n"))
					nullVal := moxierun.Lit("false")
					_ = nullVal
					if b.Op == OpNeq {
						nullVal = moxierun.Lit("true")
					}
					e.w(moxierun.Lit("  "))
					e.w([]byte(reg))
					e.w(moxierun.Lit(" = phi i1 ["))
					e.w(nullVal)
					e.w(moxierun.Lit(", %"))
					e.w(nullLbl)
					e.w(moxierun.Lit("], ["))
					e.w(cmpResult)
					e.w(moxierun.Lit(", %"))
					e.w(cmpLbl)
					e.w(moxierun.Lit("]\n"))
					if blk := e.currentEmitBlock; blk != nil {
						e.blockExitLabel.set(blk.Index, moxierun.Concat(moxierun.Lit("%"), []byte(mergeLbl)))
					}
					return
				}
				e.nextReg++
				tmp := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
				_ = tmp
				e.w(moxierun.Lit("  "))
				e.w(tmp)
				e.w(moxierun.Lit(" = alloca "))
				e.w(rt2)
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  store "))
				e.w(rt2)
				e.w(moxierun.Lit(" "))
				e.w([]byte(rv))
				e.w(moxierun.Lit(", ptr "))
				e.w(tmp)
				e.w(moxierun.Lit("\n"))
				cmpOp5 := moxierun.Lit("icmp eq")
				_ = cmpOp5
				if b.Op == OpNeq {
					cmpOp5 = moxierun.Lit("icmp ne")
				}
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg))
				e.w(moxierun.Lit(" = "))
				e.w(cmpOp5)
				e.w(moxierun.Lit(" ptr "))
				e.w(dp)
				e.w(moxierun.Lit(", "))
				e.w(tmp)
				e.w(moxierun.Lit("\n"))
				return
			}
			e.nextReg++
			pA := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
			_ = pA
			e.nextReg++
			pB := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
			_ = pB
			e.nextReg++
			qA := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
			_ = qA
			e.nextReg++
			qB := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
			_ = qB
			e.nextReg++
			cA := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
			_ = cA
			e.nextReg++
			cB := moxierun.Concat(moxierun.Lit("%fc"), []byte(irItoa(e.nextReg)))
			_ = cB
			e.w(moxierun.Lit("  "))
			e.w(pA)
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(lt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(lv))
			e.w(moxierun.Lit(", 0\n"))
			e.w(moxierun.Lit("  "))
			e.w(pB)
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(lt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(rv))
			e.w(moxierun.Lit(", 0\n"))
			e.w(moxierun.Lit("  "))
			e.w(qA)
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(lt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(lv))
			e.w(moxierun.Lit(", 1\n"))
			e.w(moxierun.Lit("  "))
			e.w(qB)
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(lt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(rv))
			e.w(moxierun.Lit(", 1\n"))
			cmpOp := moxierun.Lit("icmp eq")
			_ = cmpOp
			combOp := moxierun.Lit("and")
			_ = combOp
			if b.Op == OpNeq {
				cmpOp = moxierun.Lit("icmp ne")
				combOp = moxierun.Lit("or")
			}
			f0type := moxierun.Lit("ptr")
			_ = f0type
			if moxierun.BytesEqual([]byte(lt), []byte(e.ifaceType())) {
				f0type = []byte(e.intptrType())
			}
			e.w(moxierun.Lit("  "))
			e.w(cA)
			e.w(moxierun.Lit(" = "))
			e.w(cmpOp)
			e.w(moxierun.Lit(" "))
			e.w(f0type)
			e.w(moxierun.Lit(" "))
			e.w(pA)
			e.w(moxierun.Lit(", "))
			e.w(pB)
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  "))
			e.w(cB)
			e.w(moxierun.Lit(" = "))
			e.w(cmpOp)
			e.w(moxierun.Lit(" ptr "))
			e.w(qA)
			e.w(moxierun.Lit(", "))
			e.w(qB)
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = "))
			e.w(combOp)
			e.w(moxierun.Lit(" i1 "))
			e.w(cA)
			e.w(moxierun.Lit(", "))
			e.w(cB)
			e.w(moxierun.Lit("\n"))
			return
		}
	}

	if b.Op == OpShl || b.Op == OpShr {
		resT := []byte(e.llvmType(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(b)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()))
		_ = resT

		if isUntypedBasicType(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(b)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()) {
			resT = []byte(e.widerIntType(b, []byte(resT)))
		}
		if e.intBits([]byte(resT)) > 0 {
			if xt := []byte(e.resolvedType(b.X, []byte(e.llvmType((b.X).SSAType())))); !moxierun.BytesEqual([]byte(xt), []byte(resT)) && e.intBits([]byte(xt)) > 0 {
				lv = []byte(e.coerceInt([]byte(lv), []byte(xt), []byte(resT), e.isUnsignedType((b.X).SSAType())))
			}
			if !ssaIsNil(b.Y) && (b.Y).SSAType() != nil {
				if yt := []byte(e.llvmType((b.Y).SSAType())); !moxierun.BytesEqual([]byte(yt), []byte(resT)) && e.intBits([]byte(yt)) > 0 {
					rv = []byte(e.coerceInt([]byte(rv), []byte(yt), []byte(resT), e.isUnsignedType((b.Y).SSAType())))
				}
			}
			e.emitShift(b, []byte(reg), []byte(resT), []byte(lv), []byte(rv))
			return
		}
	}
	if b.Op == OpAndNot {
		rt3 := moxierun.Lit("")
		_ = rt3
		if !ssaIsNil(b.Y) && (b.Y).SSAType() != nil {
			rt3 = []byte(e.llvmType((b.Y).SSAType()))
			rt3 = []byte(e.resolvedType(b.Y, rt3))
		}
		lt = []byte(e.resolvedType(b.X, []byte(lt)))
		if int32(len(rt3)) != 0 && !moxierun.BytesEqual(rt3, []byte(lt)) && e.intBits([]byte(lt)) > 0 && e.intBits(rt3) > 0 {
			rv = []byte(e.coerceInt([]byte(rv), rt3, []byte(lt), e.isUnsignedType((b.Y).SSAType())))
		}
		e.nextReg++
		notReg := moxierun.Concat(moxierun.Lit("%an"), []byte(irItoa(e.nextReg)))
		_ = notReg
		allOnes := moxierun.Lit("-1")
		_ = allOnes
		e.w(moxierun.Lit("  "))
		e.w(notReg)
		e.w(moxierun.Lit(" = xor "))
		e.w([]byte(lt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", "))
		e.w(allOnes)
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = and "))
		e.w([]byte(lt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w(notReg)
		e.w(moxierun.Lit("\n"))
		e.setRegType(ssaMake(unsafe.Pointer(b)), []byte(reg), []byte(lt))
		return
	}
	if ssaIsNil(b.Y) || (b.Y).SSAType() == nil {
		e.emitZeroReg([]byte(e.regName(ssaMake(unsafe.Pointer(b)))), func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(b)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())
		return
	}
	rt := []byte(e.llvmType((b.Y).SSAType()))
	_ = rt
	atl0 := []byte(e.resolvedType(b.X, []byte(lt)))
	_ = atl0
	if !moxierun.BytesEqual([]byte(atl0), []byte(lt)) {
		lt = []byte(atl0)
	}
	atr0 := []byte(e.resolvedType(b.Y, []byte(rt)))
	_ = atr0
	if !moxierun.BytesEqual([]byte(atr0), []byte(rt)) {
		rt = []byte(atr0)
	}
	coerced := false
	_ = coerced
	if !moxierun.BytesEqual([]byte(lt), []byte(rt)) && e.intBits([]byte(lt)) > 0 && e.intBits([]byte(rt)) > 0 {
		isCmp := b.Op == OpEql || b.Op == OpNeq || b.Op == OpLss || b.Op == OpGtr || b.Op == OpLeq || b.Op == OpGeq
		_ = isCmp
		resType := []byte(e.llvmType(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(b)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()))
		_ = resType

		if isUntypedBasicType(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(b)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()) {
			resType = []byte(e.widerIntType(b, []byte(resType)))
		}
		if !isCmp && e.intBits([]byte(resType)) > 0 {
			if !moxierun.BytesEqual([]byte(lt), []byte(resType)) {
				lv = []byte(e.coerceInt([]byte(lv), []byte(lt), []byte(resType), e.isUnsignedType((b.X).SSAType())))
				lt = []byte(resType)
			}
			if !moxierun.BytesEqual([]byte(rt), []byte(resType)) {
				rv = []byte(e.coerceInt([]byte(rv), []byte(rt), []byte(resType), e.isUnsignedType((b.Y).SSAType())))
			}
		} else if e.intBits([]byte(lt)) > e.intBits([]byte(rt)) {
			rv = []byte(e.coerceInt([]byte(rv), []byte(rt), []byte(lt), e.isUnsignedType((b.Y).SSAType())))
		} else {
			lv = []byte(e.coerceInt([]byte(lv), []byte(lt), []byte(rt), e.isUnsignedType((b.X).SSAType())))
			lt = []byte(rt)
		}
		coerced = true
	}
	if !coerced && moxierun.BytesEqual([]byte(lt), []byte(rt)) {
		atl := []byte(e.resolvedType(b.X, []byte(lt)))
		_ = atl
		if !moxierun.BytesEqual([]byte(atl), []byte(lt)) {
			lt = []byte(atl)
		}
		if !ssaIsNil(b.Y) {
			atr := []byte(e.resolvedType(b.Y, []byte(rt)))
			_ = atr
			if !moxierun.BytesEqual([]byte(atr), []byte(rt)) {
				rt = []byte(atr)
			}
		}
		if !moxierun.BytesEqual([]byte(lt), []byte(rt)) && e.intBits([]byte(lt)) > 0 && e.intBits([]byte(rt)) > 0 {
			if e.intBits([]byte(lt)) > e.intBits([]byte(rt)) {
				rv = []byte(e.coerceInt([]byte(rv), []byte(rt), []byte(lt), e.isUnsignedType((b.Y).SSAType())))
				rt = []byte(lt)
			} else if e.intBits([]byte(rt)) > e.intBits([]byte(lt)) {
				lv = []byte(e.coerceInt([]byte(lv), []byte(lt), []byte(rt), e.isUnsignedType((b.X).SSAType())))
				lt = []byte(rt)
			}
		}
	}
	resultIsInt := e.intBits([]byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(b)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))) > 0
	_ = resultIsInt
	isLF := moxierun.BytesEqual([]byte(lt), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(lt), moxierun.Lit("float"))
	_ = isLF
	isRF := moxierun.BytesEqual([]byte(rt), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(rt), moxierun.Lit("float"))
	_ = isRF
	if !isRF && isConstOperand([]byte(rv)) && looksLikeFloat([]byte(rv)) {
		if resultIsInt {
			if iv, ok := floatLitToInt([]byte(rv)); ok {
				rv = []byte(irItoa64(iv))
			}
		} else {
			isRF = true
			rt = moxierun.Lit("double")
		}
	}
	if !isLF && isConstOperand([]byte(lv)) && looksLikeFloat([]byte(lv)) {
		if resultIsInt {
			if iv, ok := floatLitToInt([]byte(lv)); ok {
				lv = []byte(irItoa64(iv))
			}
		} else {
			isLF = true
			lt = moxierun.Lit("double")
		}
	}
	if isLF && isRF {
		ssaLT := []byte(e.llvmType((b.X).SSAType()))
		_ = ssaLT
		ssaRT := moxierun.Lit("")
		_ = ssaRT
		if !ssaIsNil(b.Y) && (b.Y).SSAType() != nil {
			ssaRT = []byte(e.llvmType((b.Y).SSAType()))
		}
		if !isConstOperand([]byte(lv)) && e.intBits([]byte(ssaLT)) > 0 {
			_, hasRT := e.regTypes.get2([]byte(lv))
			_ = hasRT
			if !hasRT {
				lv = []byte(e.intToFloat([]byte(lv), []byte(ssaLT), []byte(lt)))
			}
		}
		if !isConstOperand([]byte(rv)) && e.intBits(ssaRT) > 0 {
			_, hasRT := e.regTypes.get2([]byte(rv))
			_ = hasRT
			if !hasRT {
				rv = []byte(e.intToFloat([]byte(rv), ssaRT, []byte(rt)))
			}
		}
	} else if !isLF && isRF && e.intBits([]byte(lt)) > 0 {
		if resultIsInt {
			demoted := false
			_ = demoted
			if yc := (*SSAConst)(asSSAConst(b.Y)); yc != nil {
				if cf := types.AsConstFloat(yc.val); cf != nil {
					lit := []byte(cf.Lit)
					_ = lit
					if int32(len(lit)) == 0 {
						lit = []byte(cf.String())
					}
					if iv, ok3 := floatLitToInt([]byte(lit)); ok3 {
						rv = []byte(irItoa64(iv))
						rt = []byte(lt)
						isRF = false
						demoted = true
					}
				}
			}
			if !demoted {
				if isConstOperand([]byte(lv)) {
					lv = []byte(intConstToFloat(b.X, []byte(lv)))
				} else {
					lv = []byte(e.intToFloat([]byte(lv), []byte(lt), []byte(rt)))
				}
				lt = []byte(rt)
			}
		} else {
			if isConstOperand([]byte(lv)) {
				lv = []byte(intConstToFloat(b.X, []byte(lv)))
			} else {
				lv = []byte(e.intToFloat([]byte(lv), []byte(lt), []byte(rt)))
			}
			lt = []byte(rt)
		}
	} else if isLF && !isRF && e.intBits([]byte(rt)) > 0 {
		if resultIsInt {
			if xc := (*SSAConst)(asSSAConst(b.X)); xc != nil {
				if cf := types.AsConstFloat(xc.val); cf != nil {
					lit := []byte(cf.Lit)
					_ = lit
					if int32(len(lit)) == 0 {
						lit = []byte(cf.String())
					}
					if iv, ok3 := floatLitToInt([]byte(lit)); ok3 {
						lv = []byte(irItoa64(iv))
						lt = []byte(rt)
						isLF = false
					}
				}
			}
			if isLF {
				if isConstOperand([]byte(rv)) {
					rv = []byte(intConstToFloat(b.Y, []byte(rv)))
				} else {
					rv = []byte(e.intToFloat([]byte(rv), []byte(rt), []byte(lt)))
				}
				rt = []byte(lt)
			}
		} else {
			if isConstOperand([]byte(rv)) {
				rv = []byte(intConstToFloat(b.Y, []byte(rv)))
			} else {
				rv = []byte(e.intToFloat([]byte(rv), []byte(rt), []byte(lt)))
			}
			rt = []byte(lt)
		}
	}
	if moxierun.BytesEqual([]byte(lt), moxierun.Lit("float")) && moxierun.BytesEqual([]byte(rt), moxierun.Lit("double")) {
		e.nextReg++
		tmp := moxierun.Concat(moxierun.Lit("%fext"), []byte(irItoa(e.nextReg)))
		_ = tmp
		e.w(moxierun.Lit("  "))
		e.w(tmp)
		e.w(moxierun.Lit(" = fpext float "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(" to double\n"))
		lv = tmp
		lt = moxierun.Lit("double")
	} else if moxierun.BytesEqual([]byte(lt), moxierun.Lit("double")) && moxierun.BytesEqual([]byte(rt), moxierun.Lit("float")) {
		e.nextReg++
		tmp := moxierun.Concat(moxierun.Lit("%fext"), []byte(irItoa(e.nextReg)))
		_ = tmp
		e.w(moxierun.Lit("  "))
		e.w(tmp)
		e.w(moxierun.Lit(" = fpext float "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(" to double\n"))
		rv = tmp
		rt = moxierun.Lit("double")
	}

	opSignedness := (b.X).SSAType()
	_ = opSignedness
	if isUntypedBasicType(opSignedness) && func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(b)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}() != nil {
		opSignedness = func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(b)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()
	}
	op := []byte(e.llvmBinOp(b.Op, opSignedness))
	_ = op
	if int32(len(op)) == 0 {
		e.w(moxierun.Lit("  ; unsupported binop\n"))
		return
	}
	isCmpOp := b.Op == OpEql || b.Op == OpNeq || b.Op == OpLss || b.Op == OpGtr || b.Op == OpLeq || b.Op == OpGeq
	_ = isCmpOp
	if moxierun.BytesEqual([]byte(lt), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(lt), moxierun.Lit("float")) {
		rv = []byte(ensureFloatLit([]byte(rv)))
		lv = []byte(ensureFloatLit([]byte(lv)))
		op = []byte(e.floatBinOp(b.Op))
		if !isCmpOp {
			e.setRegType(ssaMake(unsafe.Pointer(b)), []byte(reg), []byte(lt))
		}
	} else if !isCmpOp {
		ssaLT := []byte(e.llvmType((b.X).SSAType()))
		_ = ssaLT
		if !moxierun.BytesEqual([]byte(ssaLT), []byte(lt)) {
			e.setRegType(ssaMake(unsafe.Pointer(b)), []byte(reg), []byte(lt))
		}
	}
	if int32(len(lt)) > 0 && lt[0] == '[' && (b.Op == OpEql || b.Op == OpNeq) {
		e.emitArrayCompareByLLVM([]byte(reg), b.Op, []byte(lt), []byte(lv), []byte(rv))
		return
	}
	if moxierun.BytesEqual([]byte(lt), moxierun.Lit("ptr")) && !isCmpOp {
		e.nextReg++
		pi := moxierun.Concat(moxierun.Lit("%pi"), []byte(irItoa(e.nextReg)))
		_ = pi
		e.w(moxierun.Lit("  "))
		e.w(pi)
		e.w(moxierun.Lit(" = ptrtoint ptr "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(" to "))
		e.w([]byte(e.intptrType()))
		e.w(moxierun.Lit("\n"))
		e.nextReg++
		ri := moxierun.Concat(moxierun.Lit("%pi"), []byte(irItoa(e.nextReg)))
		_ = ri
		rvCoerced := []byte(rv)
		_ = rvCoerced
		if !moxierun.BytesEqual([]byte(rv), moxierun.Lit("0")) && !moxierun.BytesEqual([]byte(rv), moxierun.Lit("1")) && !moxierun.BytesEqual([]byte(rv), moxierun.Lit("-1")) {
			e.w(moxierun.Lit("  "))
			e.w(ri)
			e.w(moxierun.Lit(" = ptrtoint ptr "))
			e.w([]byte(rv))
			e.w(moxierun.Lit(" to "))
			e.w([]byte(e.intptrType()))
			e.w(moxierun.Lit("\n"))
			rvCoerced = ri
		}
		e.nextReg++
		ai := moxierun.Concat(moxierun.Lit("%pi"), []byte(irItoa(e.nextReg)))
		_ = ai
		e.w(moxierun.Lit("  "))
		e.w(ai)
		e.w(moxierun.Lit(" = "))
		e.w([]byte(op))
		e.w(moxierun.Lit(" "))
		e.w([]byte(e.intptrType()))
		e.w(moxierun.Lit(" "))
		e.w(pi)
		e.w(moxierun.Lit(", "))
		e.w([]byte(rvCoerced))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = inttoptr "))
		e.w([]byte(e.intptrType()))
		e.w(moxierun.Lit(" "))
		e.w(ai)
		e.w(moxierun.Lit(" to ptr\n"))
		return
	}
	if int32(len(lt)) > 0 && lt[0] == '{' && !isCmpOp {
		e.emitZeroReg([]byte(reg), func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(b)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())
		return
	}
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = "))
	e.w([]byte(op))
	e.w(moxierun.Lit(" "))
	e.w([]byte(lt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(lv))
	e.w(moxierun.Lit(", "))
	e.w([]byte(rv))
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) concatSegments(v SSAValue, segs []SSAValue) (out []SSAValue) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).concatSegments called on nil"))
	}
	if bo := (*SSABinOp)(asSSABinOp(v)); bo != nil && (bo != nil && bo.absorbed) {
		out = e.concatSegments(bo.X, segs)
		return e.concatSegments(bo.Y, out)
	}
	out = segs
	growValues(&out, v)
	return out
}

func (e *irEmitter) emitConcatStmt(reg []byte, sl *types.Slice, b *SSABinOp) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitConcatStmt called on nil"))
	}
	segs := e.concatSegments(b.Y, e.concatSegments(b.X, nil))
	_ = segs
	if int32(len(segs)) == 2 {
		e.emitSliceConcat([]byte(reg), sl, []byte(e.operand(segs[0])), []byte(e.operand(segs[1])))
		return
	}
	e.emitSliceConcatN([]byte(reg), sl, segs)
}

func (e *irEmitter) emitSliceConcatN(reg []byte, sl *types.Slice, segs []SSAValue) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitSliceConcatN called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	sty := []byte(e.sliceType())
	_ = sty
	elemType := []byte(e.llvmType(sl.Elem))
	_ = elemType
	if moxierun.BytesEqual([]byte(elemType), moxierun.Lit("void")) {
		elemType = moxierun.Lit("i8")
	}
	elemSz := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = elemSz
	e.w(moxierun.Lit("  "))
	e.w([]byte(elemSz))
	e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
	e.w([]byte(elemType))
	e.w(moxierun.Lit(", ptr null, i32 1) to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))

	aggs := make(strlist, 0, int32(int32(len(segs))))
	_ = aggs
	total := moxierun.Lit("0")
	_ = total
	for _, s := range segs {
		_ = s
		agg := []byte(e.operand(s))
		_ = agg
		if isBareLiteral([]byte(agg)) || moxierun.BytesEqual([]byte(agg), moxierun.Lit("null")) {
			agg = moxierun.Lit("zeroinitializer")
		}
		aggs.add([]byte(agg))
		ln := []byte(e.nextReg2(moxierun.Lit("cc")))
		_ = ln
		e.w(moxierun.Lit("  "))
		e.w([]byte(ln))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(sty))
		e.w(moxierun.Lit(" "))
		e.w([]byte(agg))
		e.w(moxierun.Lit(", 1\n"))
		nt := []byte(e.nextReg2(moxierun.Lit("cc")))
		_ = nt
		e.w(moxierun.Lit("  "))
		e.w([]byte(nt))
		e.w(moxierun.Lit(" = add "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w(total)
		e.w(moxierun.Lit(", "))
		e.w([]byte(ln))
		e.w(moxierun.Lit("\n"))
		total = []byte(nt)
	}
	byteLen := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = byteLen
	e.w(moxierun.Lit("  "))
	e.w([]byte(byteLen))
	e.w(moxierun.Lit(" = mul "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(total)
	e.w(moxierun.Lit(", "))
	e.w([]byte(elemSz))
	e.w(moxierun.Lit("\n"))
	buf := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = buf
	e.w(moxierun.Lit("  "))
	e.w([]byte(buf))
	e.w(moxierun.Lit(" = call ptr @runtime.alloc("))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(byteLen))
	e.w(moxierun.Lit(", ptr null, ptr null, ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.alloc"), moxierun.Lit("ptr"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, ptr")))
	off := moxierun.Lit("0")
	_ = off
	for _, agg := range aggs {
		_ = agg
		sp := []byte(e.nextReg2(moxierun.Lit("cc")))
		_ = sp
		e.w(moxierun.Lit("  "))
		e.w([]byte(sp))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(sty))
		e.w(moxierun.Lit(" "))
		e.w([]byte(agg))
		e.w(moxierun.Lit(", 0\n"))
		ln := []byte(e.nextReg2(moxierun.Lit("cc")))
		_ = ln
		e.w(moxierun.Lit("  "))
		e.w([]byte(ln))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(sty))
		e.w(moxierun.Lit(" "))
		e.w([]byte(agg))
		e.w(moxierun.Lit(", 1\n"))
		nb := []byte(e.nextReg2(moxierun.Lit("cc")))
		_ = nb
		e.w(moxierun.Lit("  "))
		e.w([]byte(nb))
		e.w(moxierun.Lit(" = mul "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(ln))
		e.w(moxierun.Lit(", "))
		e.w([]byte(elemSz))
		e.w(moxierun.Lit("\n"))
		dst := []byte(e.nextReg2(moxierun.Lit("cc")))
		_ = dst
		e.w(moxierun.Lit("  "))
		e.w([]byte(dst))
		e.w(moxierun.Lit(" = getelementptr inbounds i8, ptr "))
		e.w([]byte(buf))
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w(off)
		e.w(moxierun.Lit("\n"))

		empty := []byte(e.nextReg2(moxierun.Lit("cc")))
		_ = empty
		e.w(moxierun.Lit("  "))
		e.w([]byte(empty))
		e.w(moxierun.Lit(" = icmp eq "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(nb))
		e.w(moxierun.Lit(", 0\n"))
		src := []byte(e.nextReg2(moxierun.Lit("cc")))
		_ = src
		e.w(moxierun.Lit("  "))
		e.w([]byte(src))
		e.w(moxierun.Lit(" = select i1 "))
		e.w([]byte(empty))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(buf))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(sp))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  call void @runtime.memmove(ptr "))
		e.w([]byte(dst))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(src))
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(nb))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.memmove"), moxierun.Lit("void"), moxierun.Concat(moxierun.Lit("ptr, ptr, "), []byte(ipt)))

		prevOff := off
		_ = prevOff
		off = []byte(e.nextReg2(moxierun.Lit("cc")))
		e.w(moxierun.Lit("  "))
		e.w(off)
		e.w(moxierun.Lit(" = add "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w(prevOff)
		e.w(moxierun.Lit(", "))
		e.w([]byte(nb))
		e.w(moxierun.Lit("\n"))
	}

	isZero := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = isZero
	e.w(moxierun.Lit("  "))
	e.w([]byte(isZero))
	e.w(moxierun.Lit(" = icmp eq "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(total)
	e.w(moxierun.Lit(", 0\n"))
	newPtr := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = newPtr
	e.w(moxierun.Lit("  "))
	e.w([]byte(newPtr))
	e.w(moxierun.Lit(" = select i1 "))
	e.w([]byte(isZero))
	e.w(moxierun.Lit(", ptr null, ptr "))
	e.w([]byte(buf))
	e.w(moxierun.Lit("\n"))
	s1 := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = s1
	e.w(moxierun.Lit("  "))
	e.w([]byte(s1))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" undef, ptr "))
	e.w([]byte(newPtr))
	e.w(moxierun.Lit(", 0\n"))
	s2 := []byte(e.nextReg2(moxierun.Lit("cc")))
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
	e.w(total)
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
	e.w(total)
	e.w(moxierun.Lit(", 2\n"))
}

func (e *irEmitter) emitSliceConcat(reg []byte, sl *types.Slice, lv []byte, rv []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitSliceConcat called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	sty := []byte(e.sliceType())
	_ = sty
	if isBareLiteral([]byte(lv)) {
		lv = moxierun.Lit("zeroinitializer")
	}
	if isBareLiteral([]byte(rv)) {
		rv = moxierun.Lit("zeroinitializer")
	}
	elemType := []byte(e.llvmType(sl.Elem))
	_ = elemType
	xPtr := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = xPtr
	e.w(moxierun.Lit("  "))
	e.w([]byte(xPtr))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w([]byte(lv))
	e.w(moxierun.Lit(", 0\n"))
	xLen := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = xLen
	e.w(moxierun.Lit("  "))
	e.w([]byte(xLen))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w([]byte(lv))
	e.w(moxierun.Lit(", 1\n"))
	xCap := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = xCap
	e.w(moxierun.Lit("  "))
	e.w([]byte(xCap))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w([]byte(lv))
	e.w(moxierun.Lit(", 2\n"))
	yPtr := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = yPtr
	e.w(moxierun.Lit("  "))
	e.w([]byte(yPtr))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w([]byte(rv))
	e.w(moxierun.Lit(", 0\n"))
	yLen := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = yLen
	e.w(moxierun.Lit("  "))
	e.w([]byte(yLen))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w([]byte(rv))
	e.w(moxierun.Lit(", 1\n"))
	elemSz := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = elemSz
	e.w(moxierun.Lit("  "))
	e.w([]byte(elemSz))
	e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
	e.w([]byte(elemType))
	e.w(moxierun.Lit(", ptr null, i32 1) to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	retTy := moxierun.ConcatN([][]byte{moxierun.Lit("{ptr, "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit("}")})
	_ = retTy
	result := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = result
	e.w(moxierun.Lit("  "))
	e.w([]byte(result))
	e.w(moxierun.Lit(" = call "))
	e.w(retTy)
	e.w(moxierun.Lit(" @runtime.sliceConcat(ptr "))
	e.w([]byte(xPtr))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(yPtr))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(xLen))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(yLen))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(xCap))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(elemSz))
	e.w(moxierun.Lit(", ptr null)\n"))
	newPtr := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = newPtr
	e.w(moxierun.Lit("  "))
	e.w([]byte(newPtr))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w(retTy)
	e.w(moxierun.Lit(" "))
	e.w([]byte(result))
	e.w(moxierun.Lit(", 0\n"))
	newLen := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = newLen
	e.w(moxierun.Lit("  "))
	e.w([]byte(newLen))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w(retTy)
	e.w(moxierun.Lit(" "))
	e.w([]byte(result))
	e.w(moxierun.Lit(", 1\n"))
	newCap := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = newCap
	e.w(moxierun.Lit("  "))
	e.w([]byte(newCap))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w(retTy)
	e.w(moxierun.Lit(" "))
	e.w([]byte(result))
	e.w(moxierun.Lit(", 2\n"))
	s1 := []byte(e.nextReg2(moxierun.Lit("cc")))
	_ = s1
	e.w(moxierun.Lit("  "))
	e.w([]byte(s1))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" undef, ptr "))
	e.w([]byte(newPtr))
	e.w(moxierun.Lit(", 0\n"))
	s2 := []byte(e.nextReg2(moxierun.Lit("cc")))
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
	e.w([]byte(newLen))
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
	e.w([]byte(newCap))
	e.w(moxierun.Lit(", 2\n"))
	e.declareRuntime(moxierun.Lit("runtime.sliceConcat"), retTy, moxierun.ConcatN([][]byte{moxierun.Lit("ptr, ptr, "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", "), []byte(ipt)}))
}

func (e *irEmitter) emitStringCompare(reg []byte, op SSAOp, lv []byte, rv []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitStringCompare called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	sty := moxierun.ConcatN([][]byte{moxierun.Lit("{ptr, "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit("}")})
	_ = sty
	if moxierun.BytesEqual([]byte(lv), moxierun.Lit("null")) {
		lv = moxierun.Lit("zeroinitializer")
	}
	if moxierun.BytesEqual([]byte(rv), moxierun.Lit("null")) {
		rv = moxierun.Lit("zeroinitializer")
	}
	if isBareLiteral([]byte(lv)) {
		lv = moxierun.Lit("zeroinitializer")
	}
	if isBareLiteral([]byte(rv)) {
		rv = moxierun.Lit("zeroinitializer")
	}
	switch op {
	case OpEql:
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = call i1 @runtime.stringEqual("))
		e.w(sty)
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w(sty)
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.stringEqual"), moxierun.Lit("i1"), moxierun.ConcatN([][]byte{[]byte(sty), moxierun.Lit(", "), []byte(sty)}))
	case OpNeq:
		tmp := []byte(e.nextReg2(moxierun.Lit("sc")))
		e.w(moxierun.Lit("  "))
		e.w([]byte(tmp))
		e.w(moxierun.Lit(" = call i1 @runtime.stringEqual("))
		e.w(sty)
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w(sty)
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = xor i1 "))
		e.w([]byte(tmp))
		e.w(moxierun.Lit(", -1\n"))
		e.declareRuntime(moxierun.Lit("runtime.stringEqual"), moxierun.Lit("i1"), moxierun.ConcatN([][]byte{[]byte(sty), moxierun.Lit(", "), []byte(sty)}))
	case OpLss:
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = call i1 @runtime.stringLess("))
		e.w(sty)
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w(sty)
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.stringLess"), moxierun.Lit("i1"), moxierun.ConcatN([][]byte{[]byte(sty), moxierun.Lit(", "), []byte(sty)}))
	case OpGtr:
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = call i1 @runtime.stringLess("))
		e.w(sty)
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", "))
		e.w(sty)
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.stringLess"), moxierun.Lit("i1"), moxierun.ConcatN([][]byte{[]byte(sty), moxierun.Lit(", "), []byte(sty)}))
	case OpLeq:
		tmp := []byte(e.nextReg2(moxierun.Lit("sc")))
		e.w(moxierun.Lit("  "))
		e.w([]byte(tmp))
		e.w(moxierun.Lit(" = call i1 @runtime.stringLess("))
		e.w(sty)
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", "))
		e.w(sty)
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = xor i1 "))
		e.w([]byte(tmp))
		e.w(moxierun.Lit(", -1\n"))
		e.declareRuntime(moxierun.Lit("runtime.stringLess"), moxierun.Lit("i1"), moxierun.ConcatN([][]byte{[]byte(sty), moxierun.Lit(", "), []byte(sty)}))
	case OpGeq:
		tmp := []byte(e.nextReg2(moxierun.Lit("sc")))
		e.w(moxierun.Lit("  "))
		e.w([]byte(tmp))
		e.w(moxierun.Lit(" = call i1 @runtime.stringLess("))
		e.w(sty)
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w(sty)
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = xor i1 "))
		e.w([]byte(tmp))
		e.w(moxierun.Lit(", -1\n"))
		e.declareRuntime(moxierun.Lit("runtime.stringLess"), moxierun.Lit("i1"), moxierun.ConcatN([][]byte{[]byte(sty), moxierun.Lit(", "), []byte(sty)}))
	case OpLor:
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = or i1 "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(rv))
		e.w(moxierun.Lit("\n"))
	case OpLand:
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = and i1 "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(rv))
		e.w(moxierun.Lit("\n"))
	default:
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = icmp eq i1 "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(rv))
		e.w(moxierun.Lit("\n"))
	}
}

func (e *irEmitter) ifacePtrPair(src []byte) (out []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).ifacePtrPair called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	ity := moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(ipt), moxierun.Lit(", ptr}")})
	_ = ity
	t0 := []byte(e.nextReg2(moxierun.Lit("ip")))
	_ = t0
	e.w(moxierun.Lit("  "))
	e.w([]byte(t0))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w(ity)
	e.w(moxierun.Lit(" "))
	e.w([]byte(src))
	e.w(moxierun.Lit(", 0\n"))
	p0 := []byte(e.nextReg2(moxierun.Lit("ip")))
	_ = p0
	e.w(moxierun.Lit("  "))
	e.w([]byte(p0))
	e.w(moxierun.Lit(" = inttoptr "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(t0))
	e.w(moxierun.Lit(" to ptr\n"))
	v1 := []byte(e.nextReg2(moxierun.Lit("ip")))
	_ = v1
	e.w(moxierun.Lit("  "))
	e.w([]byte(v1))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w(ity)
	e.w(moxierun.Lit(" "))
	e.w([]byte(src))
	e.w(moxierun.Lit(", 1\n"))
	t1 := []byte(e.nextReg2(moxierun.Lit("ip")))
	_ = t1
	e.w(moxierun.Lit("  "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(" = insertvalue {ptr, ptr} undef, ptr "))
	e.w([]byte(p0))
	e.w(moxierun.Lit(", 0\n"))
	out = []byte(e.nextReg2(moxierun.Lit("ip")))
	e.w(moxierun.Lit("  "))
	e.w([]byte(out))
	e.w(moxierun.Lit(" = insertvalue {ptr, ptr} "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(v1))
	e.w(moxierun.Lit(", 1\n"))
	return []byte(out)
}

func (e *irEmitter) emitValueCompare(reg []byte, op SSAOp, t types.Type, vt []byte, lv []byte, rv []byte, nullOK bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitValueCompare called on nil"))
	}
	cmpOp := moxierun.Lit("icmp eq")
	_ = cmpOp
	combOp := moxierun.Lit("and")
	_ = combOp
	if op == OpNeq {
		cmpOp = moxierun.Lit("icmp ne")
		combOp = moxierun.Lit("or")
	}
	isNullL := moxierun.BytesEqual([]byte(lv), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(lv), moxierun.Lit("zeroinitializer"))
	_ = isNullL
	isNullR := moxierun.BytesEqual([]byte(rv), moxierun.Lit("null")) || moxierun.BytesEqual([]byte(rv), moxierun.Lit("zeroinitializer"))
	_ = isNullR
	u := types.SafeUnderlying(t)
	_ = u

	if t != nil && textSlice(t) && (moxierun.BytesEqual([]byte(vt), []byte(e.sliceType())) || moxierun.BytesEqual([]byte(vt), moxierun.Lit("string"))) {
		if isNullL || isNullR {

			agg := []byte(lv)
			_ = agg
			if isNullL {
				agg = []byte(rv)
			}
			dp := []byte(e.nextReg2(moxierun.Lit("vc")))
			_ = dp
			e.w(moxierun.Lit("  "))
			e.w([]byte(dp))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(vt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(agg))
			e.w(moxierun.Lit(", 0\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = "))
			e.w(cmpOp)
			e.w(moxierun.Lit(" ptr "))
			e.w([]byte(dp))
			e.w(moxierun.Lit(", null\n"))
			return
		}
		sty := []byte(e.sliceType())
		_ = sty
		eq := []byte(reg)
		_ = eq
		if op == OpNeq {
			eq = []byte(e.nextReg2(moxierun.Lit("vc")))
		}
		e.w(moxierun.Lit("  "))
		e.w([]byte(eq))
		e.w(moxierun.Lit(" = call i1 @runtime.stringEqual("))
		e.w([]byte(sty))
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(sty))
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.stringEqual"), moxierun.Lit("i1"), moxierun.ConcatN([][]byte{[]byte(sty), moxierun.Lit(", "), []byte(sty)}))
		if op == OpNeq {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = xor i1 "))
			e.w([]byte(eq))
			e.w(moxierun.Lit(", true\n"))
		}
		return
	}
	if st := types.AsTCStruct(u); st != nil {
		n := st.NumFields()
		_ = n
		if n == 0 {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = icmp eq i32 0, 0\n"))
			return
		}
		var acc []byte
		_ = acc
		for i := int32(0); i < n; i++ {
			ft := []byte(e.llvmType(st.Field(i).Typ))
			_ = ft
			lf := moxierun.Lit("zeroinitializer")
			_ = lf
			if !isNullL {
				lf = []byte(e.nextReg2(moxierun.Lit("vc")))
				e.w(moxierun.Lit("  "))
				e.w(lf)
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(vt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(lv))
				e.w(moxierun.Lit(", "))
				e.w([]byte(irItoa(i)))
				e.w(moxierun.Lit("\n"))
			}
			rf := moxierun.Lit("zeroinitializer")
			_ = rf
			if !isNullR {
				rf = []byte(e.nextReg2(moxierun.Lit("vc")))
				e.w(moxierun.Lit("  "))
				e.w(rf)
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(vt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(rv))
				e.w(moxierun.Lit(", "))
				e.w([]byte(irItoa(i)))
				e.w(moxierun.Lit("\n"))
			}
			c := []byte(e.nextReg2(moxierun.Lit("vc")))
			_ = c
			e.emitValueCompare([]byte(c), op, st.Field(i).Typ, []byte(ft), lf, rf, isNullL || isNullR)
			if i == 0 {
				acc = []byte(c)
			} else {
				a := []byte(e.nextReg2(moxierun.Lit("vc")))
				_ = a
				e.w(moxierun.Lit("  "))
				e.w([]byte(a))
				e.w(moxierun.Lit(" = "))
				e.w(combOp)
				e.w(moxierun.Lit(" i1 "))
				e.w([]byte(acc))
				e.w(moxierun.Lit(", "))
				e.w([]byte(c))
				e.w(moxierun.Lit("\n"))
				acc = []byte(a)
			}
		}
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = and i1 "))
		e.w([]byte(acc))
		e.w(moxierun.Lit(", true\n"))
		return
	}
	if ar := types.AsArray(u); ar != nil {
		n := int32(ar.Len)
		_ = n
		if n == 0 {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = icmp eq i32 0, 0\n"))
			return
		}
		et := []byte(e.llvmType(ar.Elem))
		_ = et

		var acc []byte
		_ = acc
		for i := int32(0); i < n; i++ {
			lf := moxierun.Lit("zeroinitializer")
			_ = lf
			if !isNullL {
				lf = []byte(e.nextReg2(moxierun.Lit("vc")))
				e.w(moxierun.Lit("  "))
				e.w(lf)
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(vt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(lv))
				e.w(moxierun.Lit(", "))
				e.w([]byte(irItoa(i)))
				e.w(moxierun.Lit("\n"))
			}
			rf := moxierun.Lit("zeroinitializer")
			_ = rf
			if !isNullR {
				rf = []byte(e.nextReg2(moxierun.Lit("vc")))
				e.w(moxierun.Lit("  "))
				e.w(rf)
				e.w(moxierun.Lit(" = extractvalue "))
				e.w([]byte(vt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(rv))
				e.w(moxierun.Lit(", "))
				e.w([]byte(irItoa(i)))
				e.w(moxierun.Lit("\n"))
			}
			c := []byte(e.nextReg2(moxierun.Lit("vc")))
			_ = c
			e.emitValueCompare([]byte(c), op, ar.Elem, []byte(et), lf, rf, isNullL || isNullR)
			if i == 0 {
				acc = []byte(c)
			} else {
				a := []byte(e.nextReg2(moxierun.Lit("vc")))
				_ = a
				e.w(moxierun.Lit("  "))
				e.w([]byte(a))
				e.w(moxierun.Lit(" = "))
				e.w(combOp)
				e.w(moxierun.Lit(" i1 "))
				e.w([]byte(acc))
				e.w(moxierun.Lit(", "))
				e.w([]byte(c))
				e.w(moxierun.Lit("\n"))
				acc = []byte(a)
			}
		}
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = and i1 "))
		e.w([]byte(acc))
		e.w(moxierun.Lit(", true\n"))
		return
	}
	if sl := types.AsSlice(u); sl != nil {
		if nullOK && (isNullL || isNullR) {
			agg := []byte(lv)
			_ = agg
			if isNullL {
				agg = []byte(rv)
			}
			dp := []byte(e.nextReg2(moxierun.Lit("vc")))
			_ = dp
			e.w(moxierun.Lit("  "))
			e.w([]byte(dp))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(vt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(agg))
			e.w(moxierun.Lit(", 0\n"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = "))
			e.w(cmpOp)
			e.w(moxierun.Lit(" ptr "))
			e.w([]byte(dp))
			e.w(moxierun.Lit(", null\n"))
			return
		}
		ipt := []byte(e.intptrType())
		_ = ipt
		pA := []byte(e.nextReg2(moxierun.Lit("vc")))
		_ = pA
		e.w(moxierun.Lit("  "))
		e.w([]byte(pA))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(vt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", 0\n"))
		qA := []byte(e.nextReg2(moxierun.Lit("vc")))
		_ = qA
		e.w(moxierun.Lit("  "))
		e.w([]byte(qA))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(vt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", 1\n"))
		pB := []byte(e.nextReg2(moxierun.Lit("vc")))
		_ = pB
		e.w(moxierun.Lit("  "))
		e.w([]byte(pB))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(vt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", 0\n"))
		qB := []byte(e.nextReg2(moxierun.Lit("vc")))
		_ = qB
		e.w(moxierun.Lit("  "))
		e.w([]byte(qB))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(vt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", 1\n"))
		et := []byte(e.llvmType(sl.Elem))
		_ = et
		if moxierun.BytesEqual([]byte(et), moxierun.Lit("void")) {
			et = moxierun.Lit("i8")
		}

		esz := []byte(e.nextReg2(moxierun.Lit("vc")))
		_ = esz
		e.w(moxierun.Lit("  "))
		e.w([]byte(esz))
		e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
		e.w([]byte(et))
		e.w(moxierun.Lit(", ptr null, i32 1) to "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit("\n"))
		eq := []byte(reg)
		_ = eq
		if op == OpNeq {
			eq = []byte(e.nextReg2(moxierun.Lit("vc")))
		}
		e.w(moxierun.Lit("  "))
		e.w([]byte(eq))
		e.w(moxierun.Lit(" = call i1 @runtime.sliceEqual(ptr "))
		e.w([]byte(pA))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(pB))
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(qA))
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(qB))
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(esz))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.sliceEqual"), moxierun.Lit("i1"), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, ptr, "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", "), []byte(ipt)}))
		if op == OpNeq {

			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = xor i1 "))
			e.w([]byte(eq))
			e.w(moxierun.Lit(", true\n"))
		}
		return
	}
	if t != nil {
		if b := types.AsBasic(u); b != nil {
			if b.Kind == types.UnsafePointer || moxierun.BytesEqual([]byte(vt), moxierun.Lit("ptr")) {
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg))
				e.w(moxierun.Lit(" = "))
				e.w(cmpOp)
				e.w(moxierun.Lit(" ptr "))
				e.w([]byte(lv))
				e.w(moxierun.Lit(", "))
				e.w([]byte(rv))
				e.w(moxierun.Lit("\n"))
				return
			}
			if b.Info&types.IsFloat != 0 {

				fop := moxierun.Lit("fcmp oeq")
				_ = fop
				if op == OpNeq {
					fop = moxierun.Lit("fcmp une")
				}
				e.w(moxierun.Lit("  "))
				e.w([]byte(reg))
				e.w(moxierun.Lit(" = "))
				e.w(fop)
				e.w(moxierun.Lit(" "))
				e.w([]byte(vt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(lv))
				e.w(moxierun.Lit(", "))
				e.w([]byte(rv))
				e.w(moxierun.Lit("\n"))
				return
			}
		}
	}
	if moxierun.BytesEqual([]byte(vt), moxierun.Lit("ptr")) {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = "))
		e.w(cmpOp)
		e.w(moxierun.Lit(" ptr "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(rv))
		e.w(moxierun.Lit("\n"))
		return
	}
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = "))
	e.w(cmpOp)
	e.w(moxierun.Lit(" "))
	e.w([]byte(vt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(lv))
	e.w(moxierun.Lit(", "))
	e.w([]byte(rv))
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) emitStructCompare(reg []byte, op SSAOp, st *types.TCStruct, lt []byte, lv []byte, rv []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitStructCompare called on nil"))
	}
	if st == nil {
		mxutil.WriteStr(2, moxierun.Lit("BUG: emitStructCompare called with nil TCStruct\n"))
		if op == OpEql {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = icmp eq i32 0, 0\n"))
		} else {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = icmp ne i32 0, 0\n"))
		}
		return
	}
	n := st.NumFields()
	_ = n
	if n == 0 {
		if op == OpEql {
			e.valName.set(SSAValue{}, moxierun.Lit("true"))
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = icmp eq i32 0, 0\n"))
		} else {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = icmp ne i32 0, 0\n"))
		}
		return
	}
	var lastCmp []byte
	_ = lastCmp
	for i := int32(0); i < n; i++ {
		ft := []byte(e.llvmType(st.Field(i).Typ))
		_ = ft
		lf := []byte(e.nextReg2(moxierun.Lit("sf")))
		_ = lf
		rf := []byte(e.nextReg2(moxierun.Lit("sf")))
		_ = rf
		e.w(moxierun.Lit("  "))
		e.w([]byte(lf))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(lt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(irItoa(i)))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(rf))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(lt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(irItoa(i)))
		e.w(moxierun.Lit("\n"))
		cmp := []byte(e.nextReg2(moxierun.Lit("sf")))
		_ = cmp
		e.emitValueCompare([]byte(cmp), OpEql, st.Field(i).Typ, []byte(ft), []byte(lf), []byte(rf), false)
		if i == 0 {
			lastCmp = []byte(cmp)
		} else {
			acc := []byte(e.nextReg2(moxierun.Lit("sf")))
			_ = acc
			e.w(moxierun.Lit("  "))
			e.w([]byte(acc))
			e.w(moxierun.Lit(" = and i1 "))
			e.w([]byte(lastCmp))
			e.w(moxierun.Lit(", "))
			e.w([]byte(cmp))
			e.w(moxierun.Lit("\n"))
			lastCmp = []byte(acc)
		}
	}
	if op == OpNeq {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = xor i1 "))
		e.w([]byte(lastCmp))
		e.w(moxierun.Lit(", -1\n"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = and i1 "))
		e.w([]byte(lastCmp))
		e.w(moxierun.Lit(", true\n"))
	}
}

func (e *irEmitter) emitArrayCompare(reg []byte, op SSAOp, ar *types.Array, lt []byte, lv []byte, rv []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitArrayCompare called on nil"))
	}
	n := int32(ar.Len)
	_ = n
	if n == 0 {
		if op == OpEql {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = icmp eq i32 0, 0\n"))
		} else {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = icmp ne i32 0, 0\n"))
		}
		return
	}
	et := []byte(e.llvmType(ar.Elem))
	_ = et

	if moxierun.BytesEqual([]byte(lv), moxierun.Lit("null")) {
		lv = moxierun.Lit("zeroinitializer")
	}
	if moxierun.BytesEqual([]byte(rv), moxierun.Lit("null")) {
		rv = moxierun.Lit("zeroinitializer")
	}
	isZeroL := moxierun.BytesEqual([]byte(lv), moxierun.Lit("0")) || moxierun.BytesEqual([]byte(lv), moxierun.Lit("zeroinitializer"))
	_ = isZeroL
	_ = isZeroL
	isZeroR := moxierun.BytesEqual([]byte(rv), moxierun.Lit("0")) || moxierun.BytesEqual([]byte(rv), moxierun.Lit("zeroinitializer"))
	_ = isZeroR
	_ = isZeroR

	var lastCmp []byte
	_ = lastCmp
	for i := int32(0); i < n; i++ {
		lfr := []byte(e.nextReg2(moxierun.Lit("ae")))
		_ = lfr
		e.w(moxierun.Lit("  "))
		e.w([]byte(lfr))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(lt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(irItoa(i)))
		e.w(moxierun.Lit("\n"))
		rfr := []byte(e.nextReg2(moxierun.Lit("ae")))
		_ = rfr
		e.w(moxierun.Lit("  "))
		e.w([]byte(rfr))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(lt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(irItoa(i)))
		e.w(moxierun.Lit("\n"))
		cmp := []byte(e.nextReg2(moxierun.Lit("ae")))
		_ = cmp
		e.emitValueCompare([]byte(cmp), OpEql, ar.Elem, []byte(et), []byte(lfr), []byte(rfr), false)
		if i == 0 {
			lastCmp = []byte(cmp)
		} else {
			acc := []byte(e.nextReg2(moxierun.Lit("ae")))
			_ = acc
			e.w(moxierun.Lit("  "))
			e.w([]byte(acc))
			e.w(moxierun.Lit(" = and i1 "))
			e.w([]byte(lastCmp))
			e.w(moxierun.Lit(", "))
			e.w([]byte(cmp))
			e.w(moxierun.Lit("\n"))
			lastCmp = []byte(acc)
		}
	}
	if op == OpNeq {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = xor i1 "))
		e.w([]byte(lastCmp))
		e.w(moxierun.Lit(", -1\n"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = and i1 "))
		e.w([]byte(lastCmp))
		e.w(moxierun.Lit(", true\n"))
	}
}

func (e *irEmitter) emitArrayCompareByLLVM(reg []byte, op SSAOp, lt []byte, lv []byte, rv []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitArrayCompareByLLVM called on nil"))
	}
	n, et := parseArrayType([]byte(lt))
	_ = n
	_ = et
	if n == 0 {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = icmp eq i32 0, 0\n"))
		return
	}

	if moxierun.BytesEqual([]byte(lv), moxierun.Lit("null")) {
		lv = moxierun.Lit("zeroinitializer")
	}
	if moxierun.BytesEqual([]byte(rv), moxierun.Lit("null")) {
		rv = moxierun.Lit("zeroinitializer")
	}
	isZeroL := moxierun.BytesEqual([]byte(lv), moxierun.Lit("0")) || moxierun.BytesEqual([]byte(lv), moxierun.Lit("zeroinitializer"))
	_ = isZeroL
	isZeroR := moxierun.BytesEqual([]byte(rv), moxierun.Lit("0")) || moxierun.BytesEqual([]byte(rv), moxierun.Lit("zeroinitializer"))
	_ = isZeroR
	if isZeroL || isZeroR {

		e.emitZeroAggregateCompare([]byte(reg), op, n, []byte(et), []byte(lv), []byte(rv))
		return
	}
	if int32(len(et)) > 0 && (et[0] == '{' || et[0] == '[') {
		e.emitAggregateElemsCompare([]byte(reg), op, n, []byte(et), []byte(lt), []byte(lv), []byte(rv))
		return
	}
	var lastCmp []byte
	_ = lastCmp
	for i := int32(0); i < n; i++ {
		var lfr, rfr []byte
		_ = lfr
		_ = rfr
		if isZeroL {
			lfr = moxierun.Lit("0")
		} else {
			lfr = []byte(e.nextReg2(moxierun.Lit("ae")))
			e.w(moxierun.Lit("  "))
			e.w([]byte(lfr))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(lt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(lv))
			e.w(moxierun.Lit(", "))
			e.w([]byte(irItoa(i)))
			e.w(moxierun.Lit("\n"))
		}
		if isZeroR {
			rfr = moxierun.Lit("0")
		} else {
			rfr = []byte(e.nextReg2(moxierun.Lit("ae")))
			e.w(moxierun.Lit("  "))
			e.w([]byte(rfr))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(lt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(rv))
			e.w(moxierun.Lit(", "))
			e.w([]byte(irItoa(i)))
			e.w(moxierun.Lit("\n"))
		}
		cmp := []byte(e.nextReg2(moxierun.Lit("ae")))
		_ = cmp
		e.w(moxierun.Lit("  "))
		e.w([]byte(cmp))
		e.w(moxierun.Lit(" = icmp eq "))
		e.w([]byte(et))
		e.w(moxierun.Lit(" "))
		e.w([]byte(lfr))
		e.w(moxierun.Lit(", "))
		e.w([]byte(rfr))
		e.w(moxierun.Lit("\n"))
		if i == 0 {
			lastCmp = []byte(cmp)
		} else {
			acc := []byte(e.nextReg2(moxierun.Lit("ae")))
			_ = acc
			e.w(moxierun.Lit("  "))
			e.w([]byte(acc))
			e.w(moxierun.Lit(" = and i1 "))
			e.w([]byte(lastCmp))
			e.w(moxierun.Lit(", "))
			e.w([]byte(cmp))
			e.w(moxierun.Lit("\n"))
			lastCmp = []byte(acc)
		}
	}
	if op == OpNeq {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = xor i1 "))
		e.w([]byte(lastCmp))
		e.w(moxierun.Lit(", -1\n"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = and i1 "))
		e.w([]byte(lastCmp))
		e.w(moxierun.Lit(", true\n"))
	}
}

func (e *irEmitter) moxieTypeForLLVM(vt []byte) (t types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).moxieTypeForLLVM called on nil"))
	}
	if moxierun.BytesEqual([]byte(vt), []byte(e.sliceType())) {
		return types.Typ[types.Uint8].Type()
	}
	if int32(len(vt)) > 0 && vt[0] == '[' {
		if _, et := parseArrayType([]byte(vt)); int32(len(et)) != 0 {
			if elem := e.moxieTypeForLLVM([]byte(et)); elem != nil {
				return func() types.Type {
					__moxie_recv := types.NewArray(elem, 0)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
			}
		}
	}
	return nil
}

func (e *irEmitter) emitAggregateElemsCompare(reg []byte, op SSAOp, n int32, et []byte, lt []byte, lv []byte, rv []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitAggregateElemsCompare called on nil"))
	}
	elemT := e.moxieTypeForLLVM([]byte(et))
	_ = elemT
	var lastCmp []byte
	_ = lastCmp
	for i := int32(0); i < n; i++ {
		lfr := []byte(e.nextReg2(moxierun.Lit("ae")))
		_ = lfr
		e.w(moxierun.Lit("  "))
		e.w([]byte(lfr))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(lt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(lv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(irItoa(i)))
		e.w(moxierun.Lit("\n"))
		rfr := []byte(e.nextReg2(moxierun.Lit("ae")))
		_ = rfr
		e.w(moxierun.Lit("  "))
		e.w([]byte(rfr))
		e.w(moxierun.Lit(" = extractvalue "))
		e.w([]byte(lt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(rv))
		e.w(moxierun.Lit(", "))
		e.w([]byte(irItoa(i)))
		e.w(moxierun.Lit("\n"))
		cmp := []byte(e.nextReg2(moxierun.Lit("ae")))
		_ = cmp
		e.emitValueCompare([]byte(cmp), OpEql, elemT, []byte(et), []byte(lfr), []byte(rfr), false)
		if i == 0 {
			lastCmp = []byte(cmp)
		} else {
			acc := []byte(e.nextReg2(moxierun.Lit("ae")))
			_ = acc
			e.w(moxierun.Lit("  "))
			e.w([]byte(acc))
			e.w(moxierun.Lit(" = and i1 "))
			e.w([]byte(lastCmp))
			e.w(moxierun.Lit(", "))
			e.w([]byte(cmp))
			e.w(moxierun.Lit("\n"))
			lastCmp = []byte(acc)
		}
	}
	if op == OpNeq {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = xor i1 "))
		e.w([]byte(lastCmp))
		e.w(moxierun.Lit(", -1\n"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = and i1 "))
		e.w([]byte(lastCmp))
		e.w(moxierun.Lit(", true\n"))
	}
}

func (e *irEmitter) emitZeroAggregateCompare(reg []byte, op SSAOp, n int32, et []byte, lv []byte, rv []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitZeroAggregateCompare called on nil"))
	}
	if int32(len(et)) > 0 && (et[0] == '{' || et[0] == '[') {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = icmp eq i32 0, 0\n"))
		return
	}
	isFloat := moxierun.BytesEqual([]byte(et), moxierun.Lit("float")) || moxierun.BytesEqual([]byte(et), moxierun.Lit("double"))
	_ = isFloat
	var lastCmp []byte
	_ = lastCmp
	for i := int32(0); i < n; i++ {
		cmp := []byte(e.nextReg2(moxierun.Lit("ae")))
		_ = cmp
		if isFloat {
			e.w(moxierun.Lit("  "))
			e.w([]byte(cmp))
			e.w(moxierun.Lit(" = fcmp oeq "))
			e.w([]byte(et))
			e.w(moxierun.Lit(" 0.0, 0.0\n"))
		} else {
			e.w(moxierun.Lit("  "))
			e.w([]byte(cmp))
			e.w(moxierun.Lit(" = icmp eq "))
			e.w([]byte(et))
			e.w(moxierun.Lit(" 0, 0\n"))
		}
		if i == 0 {
			lastCmp = []byte(cmp)
		} else {
			acc := []byte(e.nextReg2(moxierun.Lit("ae")))
			_ = acc
			e.w(moxierun.Lit("  "))
			e.w([]byte(acc))
			e.w(moxierun.Lit(" = and i1 "))
			e.w([]byte(lastCmp))
			e.w(moxierun.Lit(", "))
			e.w([]byte(cmp))
			e.w(moxierun.Lit("\n"))
			lastCmp = []byte(acc)
		}
	}
	if op == OpNeq {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = xor i1 "))
		e.w([]byte(lastCmp))
		e.w(moxierun.Lit(", -1\n"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = and i1 "))
		e.w([]byte(lastCmp))
		e.w(moxierun.Lit(", true\n"))
	}
}

func (e *irEmitter) llvmBinOp(op SSAOp, typ types.Type) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).llvmBinOp called on nil"))
	}
	isFloat := false
	_ = isFloat
	isSigned := true
	_ = isSigned
	if typ != nil {
		if b := types.AsBasic(types.SafeUnderlying(typ)); b != nil {
			if b.Info&types.IsFloat != 0 {
				isFloat = true
			}
			if b.Info&types.IsUnsigned != 0 {
				isSigned = false
			}
		}
	}
	if isFloat {
		switch op {
		case OpAdd:
			return moxierun.Lit("fadd")
		case OpSub:
			return moxierun.Lit("fsub")
		case OpMul:
			return moxierun.Lit("fmul")
		case OpQuo:
			return moxierun.Lit("fdiv")
		case OpEql:
			return moxierun.Lit("fcmp oeq")
		case OpNeq:
			return moxierun.Lit("fcmp une")
		case OpLss:
			return moxierun.Lit("fcmp olt")
		case OpLeq:
			return moxierun.Lit("fcmp ole")
		case OpGtr:
			return moxierun.Lit("fcmp ogt")
		case OpGeq:
			return moxierun.Lit("fcmp oge")
		}
		return moxierun.Lit("")
	}
	switch op {
	case OpAdd:
		return moxierun.Lit("add")
	case OpSub:
		return moxierun.Lit("sub")
	case OpMul:
		return moxierun.Lit("mul")
	case OpQuo:
		if isSigned {
			return moxierun.Lit("sdiv")
		}
		return moxierun.Lit("udiv")
	case OpRem:
		if isSigned {
			return moxierun.Lit("srem")
		}
		return moxierun.Lit("urem")
	case OpAnd, OpLand:
		return moxierun.Lit("and")
	case OpOr, OpLor:
		return moxierun.Lit("or")
	case OpXor:
		return moxierun.Lit("xor")
	case OpShl:
		return moxierun.Lit("shl")
	case OpShr:
		if isSigned {
			return moxierun.Lit("ashr")
		}
		return moxierun.Lit("lshr")
	case OpAndNot:
		return moxierun.Lit("")
	case OpEql:
		return moxierun.Lit("icmp eq")
	case OpNeq:
		return moxierun.Lit("icmp ne")
	case OpLss:
		if isSigned {
			return moxierun.Lit("icmp slt")
		}
		return moxierun.Lit("icmp ult")
	case OpLeq:
		if isSigned {
			return moxierun.Lit("icmp sle")
		}
		return moxierun.Lit("icmp ule")
	case OpGtr:
		if isSigned {
			return moxierun.Lit("icmp sgt")
		}
		return moxierun.Lit("icmp ugt")
	case OpGeq:
		if isSigned {
			return moxierun.Lit("icmp sge")
		}
		return moxierun.Lit("icmp uge")
	}
	return moxierun.Lit("")
}

func textSlice(t types.Type) (ok bool) {
	if t == nil {
		return false
	}
	if types.AsBasic(types.SafeUnderlying(t)) != nil {
		return true
	}
	sl := types.AsSlice(types.SafeUnderlying(t))
	_ = sl
	isSl := sl != nil
	_ = isSl
	if !isSl || sl.Elem == nil {
		return false
	}
	eb := types.AsBasic(types.SafeUnderlying(sl.Elem))
	_ = eb
	isEB := eb != nil
	_ = isEB
	if !isEB {
		return false
	}
	if eb.Info&types.IsString != 0 {
		return true
	}
	return eb.Kind == types.Uint8 || moxierun.BytesEqual([]byte(eb.Name), moxierun.Lit("byte"))
}
