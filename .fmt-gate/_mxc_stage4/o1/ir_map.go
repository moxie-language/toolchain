package main

import (
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"unsafe"
)

func (e *irEmitter) emitMakeMap(m *SSAMakeMap) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitMakeMap called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(m))))
	_ = reg
	ipt := []byte(e.intptrType())
	_ = ipt
	mt := types.AsTCMap(types.SafeUnderlying(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(m)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
	_ = mt
	keyType := moxierun.Lit("i32")
	_ = keyType
	valType := moxierun.Lit("i32")
	_ = valType
	alg := moxierun.Lit("0")
	_ = alg
	if mt != nil {
		keyType = []byte(e.llvmType(mt.Key))
		valType = []byte(e.llvmType(mt.Elem))
		if e.isStringLike(mt.Key) {
			alg = moxierun.Lit("1")
		} else if e.isInterfaceKey(mt.Key) {
			alg = moxierun.Lit("2")
		}
	}
	keySz := []byte(e.nextReg2(moxierun.Lit("mm")))
	_ = keySz
	e.w(moxierun.Lit("  "))
	e.w([]byte(keySz))
	e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
	e.w(keyType)
	e.w(moxierun.Lit(", ptr null, i32 1) to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	valSz := []byte(e.nextReg2(moxierun.Lit("mm")))
	_ = valSz
	e.w(moxierun.Lit("  "))
	e.w([]byte(valSz))
	e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
	e.w(valType)
	e.w(moxierun.Lit(", ptr null, i32 1) to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	hint := moxierun.Lit("8")
	_ = hint
	if !ssaIsNil(m.Reserve) {

		hint = []byte(e.sextToIpt(m.Reserve, []byte(e.operand(m.Reserve))))
	}
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = call ptr @runtime.hashmapMake("))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(keySz))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(valSz))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(hint)
	e.w(moxierun.Lit(", i8 "))
	e.w(alg)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.hashmapMake"), moxierun.Lit("ptr"), moxierun.ConcatN([][]byte{[]byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(", i8")}))

	e.emitLogAlloc(moxierun.Lit("0"))
}

func (e *irEmitter) emitMapUpdate(m *SSAMapUpdate) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitMapUpdate called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	_ = ipt
	mapVal := []byte(e.operand(m.Map))
	_ = mapVal
	keyVal := []byte(e.operand(m.Key))
	_ = keyVal
	valVal := []byte(e.operand(m.Value))
	_ = valVal
	mapType := (m.Map).SSAType()
	_ = mapType
	if pt := types.AsPointer(types.SafeUnderlying(mapType)); pt != nil {
		mapType = pt.Base
	}
	mt := types.AsTCMap(types.SafeUnderlying(mapType))
	_ = mt
	keyType := moxierun.Lit("i32")
	_ = keyType
	valType := moxierun.Lit("i32")
	_ = valType
	if mt != nil {
		keyType = []byte(e.llvmType(mt.Key))
		valType = []byte(e.llvmType(mt.Elem))
	} else {
		if (m.Key).SSAType() != nil {
			keyType = []byte(e.llvmType((m.Key).SSAType()))
		}
		if (m.Value).SSAType() != nil {
			valType = []byte(e.llvmType((m.Value).SSAType()))
		}
	}
	if moxierun.BytesEqual([]byte(keyVal), moxierun.Lit("null")) && !moxierun.BytesEqual(keyType, moxierun.Lit("ptr")) {
		keyVal = moxierun.Lit("zeroinitializer")
	}
	if moxierun.BytesEqual([]byte(valVal), moxierun.Lit("null")) && !moxierun.BytesEqual(valType, moxierun.Lit("ptr")) {
		valVal = moxierun.Lit("zeroinitializer")
	}
	keyAlloca := []byte(e.nextReg2(moxierun.Lit("mu")))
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
	valAlloca := []byte(e.nextReg2(moxierun.Lit("mu")))
	_ = valAlloca
	e.w(moxierun.Lit("  "))
	e.w([]byte(valAlloca))
	e.w(moxierun.Lit(" = alloca "))
	e.w(valType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(valType)
	e.w(moxierun.Lit(" "))
	e.w([]byte(valVal))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(valAlloca))
	e.w(moxierun.Lit("\n"))
	if mt != nil && e.isStringLike(mt.Key) {

		e.w(moxierun.Lit("  call void @runtime.hashmapContentSet(ptr "))
		e.w([]byte(mapVal))
		e.w(moxierun.Lit(", "))
		e.w([]byte(e.sliceType()))
		e.w(moxierun.Lit(" "))
		e.w([]byte(keyVal))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(valAlloca))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.hashmapContentSet"), moxierun.Lit("void"), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, "), []byte(e.sliceType()), moxierun.Lit(", ptr")}))
	} else if mt != nil && e.isInterfaceKey(mt.Key) {

		e.w(moxierun.Lit("  call void @runtime.hashmapInterfaceSet(ptr "))
		e.w([]byte(mapVal))
		e.w(moxierun.Lit(", "))
		e.w(keyType)
		e.w(moxierun.Lit(" "))
		e.w([]byte(keyVal))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(valAlloca))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.hashmapInterfaceSet"), moxierun.Lit("void"), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, "), []byte(keyType), moxierun.Lit(", ptr")}))
	} else {
		e.w(moxierun.Lit("  call void @runtime.hashmapBinarySet(ptr "))
		e.w([]byte(mapVal))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(keyAlloca))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(valAlloca))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.hashmapBinarySet"), moxierun.Lit("void"), moxierun.Lit("ptr, ptr, ptr"))
	}
}

func (e *irEmitter) emitLookup(l *SSALookup) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitLookup called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(l))))
	_ = reg
	ipt := []byte(e.intptrType())
	_ = ipt
	mapVal := []byte(e.operand(l.X))
	_ = mapVal
	keyVal := []byte(e.operand(l.Index))
	_ = keyVal
	mt := types.AsTCMap(types.SafeUnderlying((l.X).SSAType()))
	_ = mt
	keyType := moxierun.Lit("i32")
	_ = keyType
	valType := moxierun.Lit("i32")
	_ = valType
	if mt != nil {
		keyType = []byte(e.llvmType(mt.Key))
		valType = []byte(e.llvmType(mt.Elem))
	} else {
		if (l.Index).SSAType() != nil {
			keyType = []byte(e.llvmType((l.Index).SSAType()))
		}
	}
	valAlloca := []byte(e.nextReg2(moxierun.Lit("ml")))
	_ = valAlloca
	e.w(moxierun.Lit("  "))
	e.w([]byte(valAlloca))
	e.w(moxierun.Lit(" = alloca "))
	e.w(valType)
	e.w(moxierun.Lit("\n"))
	valSz := []byte(e.nextReg2(moxierun.Lit("ml")))
	_ = valSz
	e.w(moxierun.Lit("  "))
	e.w([]byte(valSz))
	e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
	e.w(valType)
	e.w(moxierun.Lit(", ptr null, i32 1) to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	if mt != nil && e.isStringLike(mt.Key) {

		okReg := []byte(e.nextReg2(moxierun.Lit("ml")))
		_ = okReg
		e.w(moxierun.Lit("  "))
		e.w([]byte(okReg))
		e.w(moxierun.Lit(" = call i1 @runtime.hashmapContentGet(ptr "))
		e.w([]byte(mapVal))
		e.w(moxierun.Lit(", "))
		e.w([]byte(e.sliceType()))
		e.w(moxierun.Lit(" "))
		e.w([]byte(keyVal))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(valAlloca))
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(valSz))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.hashmapContentGet"), moxierun.Lit("i1"), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, "), []byte(e.sliceType()), moxierun.Lit(", ptr, "), []byte(ipt)}))
		if l.CommaOk {
			loaded := []byte(e.nextReg2(moxierun.Lit("ml")))
			_ = loaded
			e.w(moxierun.Lit("  "))
			e.w([]byte(loaded))
			e.w(moxierun.Lit(" = load "))
			e.w(valType)
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(valAlloca))
			e.w(moxierun.Lit("\n"))
			tupType := moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(valType), moxierun.Lit(", i1}")})
			_ = tupType
			t1 := []byte(e.nextReg2(moxierun.Lit("ml")))
			_ = t1
			e.w(moxierun.Lit("  "))
			e.w([]byte(t1))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w(tupType)
			e.w(moxierun.Lit(" undef, "))
			e.w(valType)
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
			e.w([]byte(okReg))
			e.w(moxierun.Lit(", 1\n"))
		} else {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = load "))
			e.w(valType)
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(valAlloca))
			e.w(moxierun.Lit("\n"))
		}
	} else if mt != nil && e.isInterfaceKey(mt.Key) {

		okReg := []byte(e.nextReg2(moxierun.Lit("ml")))
		_ = okReg
		e.w(moxierun.Lit("  "))
		e.w([]byte(okReg))
		e.w(moxierun.Lit(" = call i1 @runtime.hashmapInterfaceGet(ptr "))
		e.w([]byte(mapVal))
		e.w(moxierun.Lit(", "))
		e.w(keyType)
		e.w(moxierun.Lit(" "))
		e.w([]byte(keyVal))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(valAlloca))
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(valSz))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.hashmapInterfaceGet"), moxierun.Lit("i1"), moxierun.ConcatN([][]byte{moxierun.Lit("ptr, "), []byte(keyType), moxierun.Lit(", ptr, "), []byte(ipt)}))
		if l.CommaOk {
			loaded := []byte(e.nextReg2(moxierun.Lit("ml")))
			_ = loaded
			e.w(moxierun.Lit("  "))
			e.w([]byte(loaded))
			e.w(moxierun.Lit(" = load "))
			e.w(valType)
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(valAlloca))
			e.w(moxierun.Lit("\n"))
			tupType := moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(valType), moxierun.Lit(", i1}")})
			_ = tupType
			t1 := []byte(e.nextReg2(moxierun.Lit("ml")))
			_ = t1
			e.w(moxierun.Lit("  "))
			e.w([]byte(t1))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w(tupType)
			e.w(moxierun.Lit(" undef, "))
			e.w(valType)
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
			e.w([]byte(okReg))
			e.w(moxierun.Lit(", 1\n"))
		} else {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = load "))
			e.w(valType)
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(valAlloca))
			e.w(moxierun.Lit("\n"))
		}
	} else {
		keyAlloca := []byte(e.nextReg2(moxierun.Lit("ml")))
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
		okReg := []byte(e.nextReg2(moxierun.Lit("ml")))
		_ = okReg
		e.w(moxierun.Lit("  "))
		e.w([]byte(okReg))
		e.w(moxierun.Lit(" = call i1 @runtime.hashmapBinaryGet(ptr "))
		e.w([]byte(mapVal))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(keyAlloca))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(valAlloca))
		e.w(moxierun.Lit(", "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(valSz))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.hashmapBinaryGet"), moxierun.Lit("i1"), moxierun.Concat(moxierun.Lit("ptr, ptr, ptr, "), []byte(ipt)))
		if l.CommaOk {
			loaded := []byte(e.nextReg2(moxierun.Lit("ml")))
			_ = loaded
			e.w(moxierun.Lit("  "))
			e.w([]byte(loaded))
			e.w(moxierun.Lit(" = load "))
			e.w(valType)
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(valAlloca))
			e.w(moxierun.Lit("\n"))
			tupType := moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(valType), moxierun.Lit(", i1}")})
			_ = tupType
			t1 := []byte(e.nextReg2(moxierun.Lit("ml")))
			_ = t1
			e.w(moxierun.Lit("  "))
			e.w([]byte(t1))
			e.w(moxierun.Lit(" = insertvalue "))
			e.w(tupType)
			e.w(moxierun.Lit(" undef, "))
			e.w(valType)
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
			e.w([]byte(okReg))
			e.w(moxierun.Lit(", 1\n"))
		} else {
			e.w(moxierun.Lit("  "))
			e.w([]byte(reg))
			e.w(moxierun.Lit(" = load "))
			e.w(valType)
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(valAlloca))
			e.w(moxierun.Lit("\n"))
		}
	}
}

func (e *irEmitter) isStringLike(t types.Type) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).isStringLike called on nil"))
	}
	if t == nil {
		return false
	}
	if b := types.AsBasic(types.SafeUnderlying(t)); b != nil {
		return b.Info&types.IsString != 0
	}
	return false
}

func (e *irEmitter) isInterfaceKey(t types.Type) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).isInterfaceKey called on nil"))
	}
	if t == nil {
		return false
	}
	ok = types.AsTCInterface(types.SafeUnderlying(t)) != nil
	return ok
}
