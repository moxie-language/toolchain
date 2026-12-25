package main

import (
	"moxieout/moxierun"
	"unsafe"
)

func (e *irEmitter) emitMakeClosure(m *SSAMakeClosure) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitMakeClosure called on nil"))
	}
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(m))))
	_ = reg
	fn := (*SSAFunction)(asSSAFunction(m.Fn))
	_ = fn
	ipt := []byte(e.intptrType())
	_ = ipt

	if int32(len(m.Bindings)) == 0 {
		t1a := []byte(e.nextReg2(moxierun.Lit("mc")))
		_ = t1a
		e.w(moxierun.Lit("  "))
		e.w([]byte(t1a))
		e.w(moxierun.Lit(" = insertvalue {ptr, ptr} undef, ptr null, 0\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(reg))
		e.w(moxierun.Lit(" = insertvalue {ptr, ptr} "))
		e.w([]byte(t1a))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(e.funcSymbol(fn)))
		e.w(moxierun.Lit(", 1\n"))
		return
	}

	ctxType := []byte(e.closureContextType(m.Bindings))
	_ = ctxType
	ctxSz := []byte(e.nextReg2(moxierun.Lit("mc")))
	_ = ctxSz
	e.w(moxierun.Lit("  "))
	e.w([]byte(ctxSz))
	e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
	e.w([]byte(ctxType))
	e.w(moxierun.Lit(", ptr null, i32 1) to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	ctxPtr := []byte(e.nextReg2(moxierun.Lit("mc")))
	_ = ctxPtr
	e.w(moxierun.Lit("  "))
	e.w([]byte(ctxPtr))
	e.w(moxierun.Lit(" = call ptr @runtime.alloc("))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(ctxSz))
	e.w(moxierun.Lit(", ptr null, ptr null, ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.alloc"), moxierun.Lit("ptr"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, ptr")))

	for __moxie_i, b := range m.Bindings {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		bval := []byte(e.operand(b))
		_ = bval
		isFreeVar := (*SSAFreeVar)(asSSAFreeVar(b)) != nil
		_ = isFreeVar
		actualType := []byte(e.llvmType((b).SSAType()))
		_ = actualType
		if !isFreeVar && !moxierun.BytesEqual([]byte(actualType), moxierun.Lit("ptr")) && int32(len(actualType)) != 0 && !moxierun.BytesEqual([]byte(actualType), moxierun.Lit("void")) {
			boxAlloc := []byte(e.nextReg2(moxierun.Lit("mc")))
			_ = boxAlloc
			e.w(moxierun.Lit("  "))
			e.w([]byte(boxAlloc))
			e.w(moxierun.Lit(" = call ptr @runtime.alloc("))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" ptrtoint (ptr getelementptr ("))
			e.w([]byte(actualType))
			e.w(moxierun.Lit(", ptr null, i32 1) to "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit("), ptr null, ptr null, ptr null)\n"))
			e.w(moxierun.Lit("  store "))
			e.w([]byte(actualType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(bval))
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(boxAlloc))
			e.w(moxierun.Lit("\n"))
			bval = []byte(boxAlloc)
		}
		gep := []byte(e.nextReg2(moxierun.Lit("mc")))
		_ = gep
		e.w(moxierun.Lit("  "))
		e.w([]byte(gep))
		e.w(moxierun.Lit(" = getelementptr "))
		e.w([]byte(ctxType))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(ctxPtr))
		e.w(moxierun.Lit(", i32 0, i32 "))
		e.w([]byte(irItoa(i)))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  store ptr "))
		e.w([]byte(bval))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(gep))
		e.w(moxierun.Lit("\n"))
	}

	t1 := []byte(e.nextReg2(moxierun.Lit("mc")))
	_ = t1
	e.w(moxierun.Lit("  "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(" = insertvalue {ptr, ptr} undef, ptr "))
	e.w([]byte(ctxPtr))
	e.w(moxierun.Lit(", 0\n"))
	e.w(moxierun.Lit("  "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(" = insertvalue {ptr, ptr} "))
	e.w([]byte(t1))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(e.funcSymbol(fn)))
	e.w(moxierun.Lit(", 1\n"))
}

func (e *irEmitter) closureBindingType(b SSAValue) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).closureBindingType called on nil"))
	}
	return moxierun.Lit("ptr")
}

func (e *irEmitter) closureContextType(bindings []SSAValue) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).closureContextType called on nil"))
	}
	s = moxierun.Lit("{")
	for __moxie_i, b := range bindings {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(", "))
		}
		s = moxierun.Concat([]byte(s), []byte(e.closureBindingType(b)))
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit("}")))
}

func (e *irEmitter) freeVarType(fv *SSAFreeVar) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).freeVarType called on nil"))
	}
	return moxierun.Lit("ptr")
}

func (e *irEmitter) emitFreeVarUnpack(f *SSAFunction) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitFreeVarUnpack called on nil"))
	}
	ctxName := moxierun.Lit("_ctx")
	_ = ctxName
	ctxType := moxierun.Lit("{")
	_ = ctxType
	for __moxie_i, fv := range f.FreeVars {
		_ = __moxie_i
		_ = fv
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			ctxType = moxierun.Concat([]byte(ctxType), moxierun.Lit(", "))
		}
		ctxType = moxierun.Concat([]byte(ctxType), []byte(e.freeVarType(fv)))
	}
	ctxType = moxierun.Concat([]byte(ctxType), moxierun.Lit("}"))

	for __moxie_i, fv := range f.FreeVars {
		_ = __moxie_i
		_ = fv
		var i int32 = int32(__moxie_i)
		_ = i
		fvName := []byte(e.regName(ssaMake(unsafe.Pointer(fv))))
		_ = fvName
		e.nextReg++
		gep := moxierun.Concat(moxierun.Lit("%fv"), []byte(irItoa(e.nextReg)))
		_ = gep
		e.w(moxierun.Lit("  "))
		e.w(gep)
		e.w(moxierun.Lit(" = getelementptr "))
		e.w(ctxType)
		e.w(moxierun.Lit(", ptr %"))
		e.w(ctxName)
		e.w(moxierun.Lit(", i32 0, i32 "))
		e.w([]byte(irItoa(i)))
		e.w(moxierun.Lit("\n"))
		e.w(moxierun.Lit("  "))
		e.w([]byte(fvName))
		e.w(moxierun.Lit(" = load ptr, ptr "))
		e.w(gep)
		e.w(moxierun.Lit("\n"))
	}
}
