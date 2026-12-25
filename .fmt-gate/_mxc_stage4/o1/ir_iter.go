package main

import (
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"unsafe"
)

func (e *irEmitter) emitRange(r *SSARange) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitRange called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(r))))
	_ = reg
	ipt := []byte(e.intptrType())
	_ = ipt
	if types.AsTCMap(types.SafeUnderlying((r.X).SSAType())) != nil {
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = alloca [48 x i8]\n"))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("  call void @llvm.memset.p0."), []byte(ipt), moxierun.Lit("(ptr ")}))
		e.w([]byte(reg))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit(", i8 0, "), []byte(ipt), moxierun.Lit(" 48, i1 false)\n")}))
		e.declareRuntime(moxierun.Concat(moxierun.Lit("llvm.memset.p0."), []byte(ipt)), moxierun.Lit("void"), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, i8, "), []byte(ipt), moxierun.Lit(", i1")}))
		return
	}
	ipt = []byte(e.intptrType())
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" 0, ptr "))
	e.w([]byte(reg))
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) emitNext(n *SSANext) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitNext called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(n))))
	_ = reg
	rangeInstr := (*SSARange)(asSSARange(n.Iter))
	_ = rangeInstr
	iterPtr := []byte(e.regName(ssaMake(unsafe.Pointer(rangeInstr))))
	_ = iterPtr
	collVal := []byte(e.operand(rangeInstr.X))
	_ = collVal
	if mt := types.AsTCMap(types.SafeUnderlying((rangeInstr.X).SSAType())); mt != nil {
		e.emitNextMap([]byte(reg), []byte(iterPtr), []byte(collVal), mt, n)
		return
	}
	if arr := types.AsArray(types.SafeUnderlying((rangeInstr.X).SSAType())); arr != nil && (arr.Len >= 0) {
		e.emitNextArray([]byte(reg), []byte(iterPtr), []byte(collVal), arr, n)
		return
	}
	if p := types.AsPointer(types.SafeUnderlying((rangeInstr.X).SSAType())); p != nil {
		if ar := types.AsArray(types.SafeUnderlying(p.Base)); ar != nil && (ar.Len >= 0) {
			e.emitNextPtrArray([]byte(reg), []byte(iterPtr), []byte(collVal), ar, n)
			return
		}
	}
	if bt := types.AsBasic(types.SafeUnderlying((rangeInstr.X).SSAType())); bt != nil && (bt.Info&types.IsInteger != 0) {
		e.emitNextInt([]byte(reg), []byte(iterPtr), []byte(collVal), rangeInstr.X, bt, n)
		return
	}
	collLLVM := []byte(e.llvmType((rangeInstr.X).SSAType()))
	_ = collLLVM
	if int32(len(collLLVM)) > 0 && collLLVM[0] == 'i' {
		tupType := []byte(e.llvmType(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(n)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()))
		_ = tupType
		if at, ok := e.allocTypes.get(ssaMake(unsafe.Pointer(n))); ok {
			tupType = []byte(at)
		}
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = insertvalue "))
		e.w([]byte(tupType))
		e.w(moxierun.Lit(" zeroinitializer, i1 false, 0\n"))
		return
	}
	e.emitNextSlice([]byte(reg), []byte(iterPtr), []byte(collVal), rangeInstr, n)
}

func (e *irEmitter) emitNextInt(reg []byte, iterPtr []byte, collVal []byte, bound SSAValue, bt *types.Basic, n *SSANext) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitNextInt called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	keyLLVM := []byte(e.llvmType(bt.Type()))
	_ = keyLLVM
	idx := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = idx
	e.w(moxierun.Lit("  "))
	e.w([]byte(idx))
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(iterPtr))
	e.w(moxierun.Lit("\n"))
	lim := []byte(collVal)
	_ = lim
	valType := []byte(e.llvmType((bound).SSAType()))
	_ = valType
	if !moxierun.BytesEqual([]byte(valType), []byte(ipt)) {
		lim = []byte(e.nextReg2(moxierun.Lit("rn")))
		op := moxierun.Lit("sext")
		_ = op
		if bt.Info&types.IsUnsigned != 0 {
			op = moxierun.Lit("zext")
		}
		srcBits := e.intBits([]byte(valType))
		_ = srcBits
		dstBits := e.intBits([]byte(ipt))
		_ = dstBits
		if srcBits > dstBits {
			op = moxierun.Lit("trunc")
		}
		e.w(moxierun.Lit("  "))
		e.w([]byte(lim))
		e.w(moxierun.Lit(" = "))
		e.w(op)
		e.w(moxierun.Lit(" "))
		e.w([]byte(valType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(collVal))
		e.w(moxierun.Lit(" to "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit("\n"))
	}
	ok := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = ok
	e.w(moxierun.Lit("  "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(" = icmp slt "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit(", "))
	e.w([]byte(lim))
	e.w(moxierun.Lit("\n"))
	inc := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = inc
	e.w(moxierun.Lit("  "))
	e.w([]byte(inc))
	e.w(moxierun.Lit(" = add "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit(", 1\n"))
	newCnt := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = newCnt
	e.w(moxierun.Lit("  "))
	e.w([]byte(newCnt))
	e.w(moxierun.Lit(" = select i1 "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(inc))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(newCnt))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(iterPtr))
	e.w(moxierun.Lit("\n"))
	key := []byte(idx)
	_ = key
	if !moxierun.BytesEqual([]byte(keyLLVM), []byte(ipt)) {
		key = []byte(e.nextReg2(moxierun.Lit("rn")))
		if e.intBits([]byte(keyLLVM)) < e.intBits([]byte(ipt)) {
			e.w(moxierun.Lit("  "))
			e.w([]byte(key))
			e.w(moxierun.Lit(" = trunc "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(idx))
			e.w(moxierun.Lit(" to "))
			e.w([]byte(keyLLVM))
			e.w(moxierun.Lit("\n"))
		} else {
			e.w(moxierun.Lit("  "))
			e.w([]byte(key))
			e.w(moxierun.Lit(" = sext "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(idx))
			e.w(moxierun.Lit(" to "))
			e.w([]byte(keyLLVM))
			e.w(moxierun.Lit("\n"))
		}
	}
	tupType := moxierun.ConcatN([][]byte{moxierun.Lit("{i1, "), []byte(keyLLVM), moxierun.Lit(", i8}")})
	_ = tupType
	e.allocTypes.set(ssaMake(unsafe.Pointer(n)), tupType)
	t1 := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = t1
	e.w(moxierun.Lit("  "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" undef, i1 "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(", 0\n"))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(", "))
	e.w([]byte(keyLLVM))
	e.w(moxierun.Lit(" "))
	e.w([]byte(key))
	e.w(moxierun.Lit(", 1\n"))
}

func (e *irEmitter) emitNextSlice(reg []byte, iterPtr []byte, collVal []byte, rangeInstr *SSARange, n *SSANext) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitNextSlice called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	sty := []byte(e.sliceType())
	_ = sty
	idx := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = idx
	e.w(moxierun.Lit("  "))
	e.w([]byte(idx))
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(iterPtr))
	e.w(moxierun.Lit("\n"))
	slLen := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = slLen
	e.w(moxierun.Lit("  "))
	e.w([]byte(slLen))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w([]byte(collVal))
	e.w(moxierun.Lit(", 1\n"))
	ok := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = ok
	e.w(moxierun.Lit("  "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(" = icmp ult "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit(", "))
	e.w([]byte(slLen))
	e.w(moxierun.Lit("\n"))
	key := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = key
	e.truncToI32([]byte(key), []byte(idx))
	dataPtr := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = dataPtr
	e.w(moxierun.Lit("  "))
	e.w([]byte(dataPtr))
	e.w(moxierun.Lit(" = extractvalue "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(" "))
	e.w([]byte(collVal))
	e.w(moxierun.Lit(", 0\n"))

	elemType := moxierun.Lit("i32")
	_ = elemType
	loadType := elemType
	_ = loadType
	if sl := types.AsSlice(types.SafeUnderlying((rangeInstr.X).SSAType())); sl != nil {
		elemType = []byte(e.llvmType(sl.Elem))
		loadType = elemType
	} else if e.isStringLike((rangeInstr.X).SSAType()) {
		loadType = moxierun.Lit("i8")
	}
	eptr := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = eptr
	e.w(moxierun.Lit("  "))
	e.w([]byte(eptr))
	e.w(moxierun.Lit(" = getelementptr "))
	e.w(loadType)
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(dataPtr))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit("\n"))
	fallback := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = fallback
	e.w(moxierun.Lit("  "))
	e.w([]byte(fallback))
	e.w(moxierun.Lit(" = alloca "))
	e.w(loadType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(loadType)
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w([]byte(fallback))
	e.w(moxierun.Lit("\n"))
	safePtr := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = safePtr
	e.w(moxierun.Lit("  "))
	e.w([]byte(safePtr))
	e.w(moxierun.Lit(" = select i1 "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(eptr))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(fallback))
	e.w(moxierun.Lit("\n"))
	elem := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = elem
	e.w(moxierun.Lit("  "))
	e.w([]byte(elem))
	e.w(moxierun.Lit(" = load "))
	e.w(loadType)
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(safePtr))
	e.w(moxierun.Lit("\n"))
	if !moxierun.BytesEqual(loadType, elemType) {
		wide := []byte(e.nextReg2(moxierun.Lit("rn")))
		_ = wide
		e.w(moxierun.Lit("  "))
		e.w([]byte(wide))
		e.w(moxierun.Lit(" = zext "))
		e.w(loadType)
		e.w(moxierun.Lit(" "))
		e.w([]byte(elem))
		e.w(moxierun.Lit(" to "))
		e.w(elemType)
		e.w(moxierun.Lit("\n"))
		elem = []byte(wide)
	}
	inc := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = inc
	e.w(moxierun.Lit("  "))
	e.w([]byte(inc))
	e.w(moxierun.Lit(" = add "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit(", 1\n"))
	newCnt := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = newCnt
	e.w(moxierun.Lit("  "))
	e.w([]byte(newCnt))
	e.w(moxierun.Lit(" = select i1 "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(inc))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(newCnt))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(iterPtr))
	e.w(moxierun.Lit("\n"))
	tupType := moxierun.ConcatN([][]byte{moxierun.Lit("{i1, i32, "), []byte(elemType), moxierun.Lit("}")})
	_ = tupType
	e.allocTypes.set(ssaMake(unsafe.Pointer(n)), tupType)
	t1 := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = t1
	e.w(moxierun.Lit("  "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" undef, i1 "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(", 0\n"))
	t2 := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = t2
	e.w(moxierun.Lit("  "))
	e.w([]byte(t2))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(", i32 "))
	e.w([]byte(key))
	e.w(moxierun.Lit(", 1\n"))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" "))
	e.w([]byte(t2))
	e.w(moxierun.Lit(", "))
	e.w(elemType)
	e.w(moxierun.Lit(" "))
	e.w([]byte(elem))
	e.w(moxierun.Lit(", 2\n"))
}

func (e *irEmitter) emitNextArray(reg []byte, iterPtr []byte, collVal []byte, arr *types.Array, n *SSANext) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitNextArray called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	arrLen := arr.Len
	_ = arrLen
	elemType := []byte(e.llvmType(arr.Elem))
	_ = elemType
	arrType := moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(irItoa(int32(arrLen))), moxierun.Lit(" x "), []byte(elemType), moxierun.Lit("]")})
	_ = arrType
	idx := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = idx
	e.w(moxierun.Lit("  "))
	e.w([]byte(idx))
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(iterPtr))
	e.w(moxierun.Lit("\n"))
	ok := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = ok
	e.w(moxierun.Lit("  "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(" = icmp ult "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit(", "))
	e.w([]byte(irItoa(int32(arrLen))))
	e.w(moxierun.Lit("\n"))
	key := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = key
	e.truncToI32([]byte(key), []byte(idx))

	arrAlloca := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = arrAlloca
	e.w(moxierun.Lit("  "))
	e.w([]byte(arrAlloca))
	e.w(moxierun.Lit(" = alloca "))
	e.w(arrType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(arrType)
	e.w(moxierun.Lit(" "))
	e.w([]byte(collVal))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(arrAlloca))
	e.w(moxierun.Lit("\n"))
	eptr := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = eptr
	e.w(moxierun.Lit("  "))
	e.w([]byte(eptr))
	e.w(moxierun.Lit(" = getelementptr inbounds "))
	e.w(arrType)
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(arrAlloca))
	e.w(moxierun.Lit(", i32 0, "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit("\n"))
	fallback := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = fallback
	e.w(moxierun.Lit("  "))
	e.w([]byte(fallback))
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w([]byte(fallback))
	e.w(moxierun.Lit("\n"))
	safePtr := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = safePtr
	e.w(moxierun.Lit("  "))
	e.w([]byte(safePtr))
	e.w(moxierun.Lit(" = select i1 "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(eptr))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(fallback))
	e.w(moxierun.Lit("\n"))
	elem := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = elem
	e.w(moxierun.Lit("  "))
	e.w([]byte(elem))
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(safePtr))
	e.w(moxierun.Lit("\n"))
	inc := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = inc
	e.w(moxierun.Lit("  "))
	e.w([]byte(inc))
	e.w(moxierun.Lit(" = add "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit(", 1\n"))
	newCnt := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = newCnt
	e.w(moxierun.Lit("  "))
	e.w([]byte(newCnt))
	e.w(moxierun.Lit(" = select i1 "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(inc))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(newCnt))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(iterPtr))
	e.w(moxierun.Lit("\n"))
	tupType := moxierun.ConcatN([][]byte{moxierun.Lit("{i1, i32, "), []byte(elemType), moxierun.Lit("}")})
	_ = tupType
	e.allocTypes.set(ssaMake(unsafe.Pointer(n)), tupType)
	t1 := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = t1
	e.w(moxierun.Lit("  "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" undef, i1 "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(", 0\n"))
	t2 := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = t2
	e.w(moxierun.Lit("  "))
	e.w([]byte(t2))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(", i32 "))
	e.w([]byte(key))
	e.w(moxierun.Lit(", 1\n"))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" "))
	e.w([]byte(t2))
	e.w(moxierun.Lit(", "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(elem))
	e.w(moxierun.Lit(", 2\n"))
}

func (e *irEmitter) emitNextPtrArray(reg []byte, iterPtr []byte, collVal []byte, arr *types.Array, n *SSANext) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitNextPtrArray called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	arrLen := arr.Len
	_ = arrLen
	elemType := []byte(e.llvmType(arr.Elem))
	_ = elemType
	arrType := moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(irItoa(int32(arrLen))), moxierun.Lit(" x "), []byte(elemType), moxierun.Lit("]")})
	_ = arrType
	idx := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = idx
	e.w(moxierun.Lit("  "))
	e.w([]byte(idx))
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(iterPtr))
	e.w(moxierun.Lit("\n"))
	ok := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = ok
	e.w(moxierun.Lit("  "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(" = icmp ult "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit(", "))
	e.w([]byte(irItoa(int32(arrLen))))
	e.w(moxierun.Lit("\n"))
	key := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = key
	e.truncToI32([]byte(key), []byte(idx))
	eptr := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = eptr
	e.w(moxierun.Lit("  "))
	e.w([]byte(eptr))
	e.w(moxierun.Lit(" = getelementptr inbounds "))
	e.w(arrType)
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(collVal))
	e.w(moxierun.Lit(", i32 0, "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit("\n"))
	fallback := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = fallback
	e.w(moxierun.Lit("  "))
	e.w([]byte(fallback))
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w([]byte(fallback))
	e.w(moxierun.Lit("\n"))
	safePtr := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = safePtr
	e.w(moxierun.Lit("  "))
	e.w([]byte(safePtr))
	e.w(moxierun.Lit(" = select i1 "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(eptr))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(fallback))
	e.w(moxierun.Lit("\n"))
	elem := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = elem
	e.w(moxierun.Lit("  "))
	e.w([]byte(elem))
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(safePtr))
	e.w(moxierun.Lit("\n"))
	inc := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = inc
	e.w(moxierun.Lit("  "))
	e.w([]byte(inc))
	e.w(moxierun.Lit(" = add "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit(", 1\n"))
	newCnt := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = newCnt
	e.w(moxierun.Lit("  "))
	e.w([]byte(newCnt))
	e.w(moxierun.Lit(" = select i1 "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(inc))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(idx))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(newCnt))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(iterPtr))
	e.w(moxierun.Lit("\n"))
	tupType := moxierun.ConcatN([][]byte{moxierun.Lit("{i1, i32, "), []byte(elemType), moxierun.Lit("}")})
	_ = tupType
	e.allocTypes.set(ssaMake(unsafe.Pointer(n)), tupType)
	t1 := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = t1
	e.w(moxierun.Lit("  "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" undef, i1 "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(", 0\n"))
	t2 := []byte(e.nextReg2(moxierun.Lit("rn")))
	_ = t2
	e.w(moxierun.Lit("  "))
	e.w([]byte(t2))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(", i32 "))
	e.w([]byte(key))
	e.w(moxierun.Lit(", 1\n"))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(tupType)
	e.w(moxierun.Lit(" "))
	e.w([]byte(t2))
	e.w(moxierun.Lit(", "))
	e.w([]byte(elemType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(elem))
	e.w(moxierun.Lit(", 2\n"))
}

func (e *irEmitter) emitNextMap(reg []byte, iterPtr []byte, collVal []byte, mt *types.TCMap, n *SSANext) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitNextMap called on nil"))
	}
	keyType := []byte(e.llvmType(mt.Key))
	_ = keyType
	valType := []byte(e.llvmType(mt.Elem))
	_ = valType
	keyAlloca := []byte(e.nextReg2(moxierun.Lit("mn")))
	_ = keyAlloca
	e.w(moxierun.Lit("  "))
	e.w([]byte(keyAlloca))
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(keyType))
	e.w(moxierun.Lit("\n"))
	valAlloca := []byte(e.nextReg2(moxierun.Lit("mn")))
	_ = valAlloca
	e.w(moxierun.Lit("  "))
	e.w([]byte(valAlloca))
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(valType))
	e.w(moxierun.Lit("\n"))
	ok := []byte(e.nextReg2(moxierun.Lit("mn")))
	_ = ok
	e.w(moxierun.Lit("  "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(" = call i1 @runtime.hashmapNext(ptr "))
	e.w([]byte(collVal))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(iterPtr))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(keyAlloca))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(valAlloca))
	e.w(moxierun.Lit(", ptr null)\n"))
	key := []byte(e.nextReg2(moxierun.Lit("mn")))
	_ = key
	e.w(moxierun.Lit("  "))
	e.w([]byte(key))
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(keyType))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(keyAlloca))
	e.w(moxierun.Lit("\n"))
	val := []byte(e.nextReg2(moxierun.Lit("mn")))
	_ = val
	e.w(moxierun.Lit("  "))
	e.w([]byte(val))
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(valType))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(valAlloca))
	e.w(moxierun.Lit("\n"))
	tupType := []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(n)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = tupType
	t1 := []byte(e.nextReg2(moxierun.Lit("mn")))
	_ = t1
	e.w(moxierun.Lit("  "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(tupType))
	e.w(moxierun.Lit(" undef, i1 "))
	e.w([]byte(ok))
	e.w(moxierun.Lit(", 0\n"))
	t2 := []byte(e.nextReg2(moxierun.Lit("mn")))
	_ = t2
	e.w(moxierun.Lit("  "))
	e.w([]byte(t2))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(tupType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(", "))
	e.w([]byte(keyType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(key))
	e.w(moxierun.Lit(", 1\n"))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(tupType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(t2))
	e.w(moxierun.Lit(", "))
	e.w([]byte(valType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(val))
	e.w(moxierun.Lit(", 2\n"))
	e.declareRuntime(moxierun.Lit("runtime.hashmapNext"), moxierun.Lit("i1"), moxierun.Lit("ptr, ptr, ptr, ptr"))
}
