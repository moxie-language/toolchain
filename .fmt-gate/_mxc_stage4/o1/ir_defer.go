package main

import (
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"unsafe"
)

var deferFrameLLVMType = moxierun.Lit("{ ptr, ptr, { ptr, i64, i64 }, ptr, i8, { i64, ptr } }")

func (e *irEmitter) emitDeferFrameSetup() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitDeferFrameSetup called on nil"))
	}
	e.nextReg++
	fr := moxierun.Concat(moxierun.Lit("%deferframe"), []byte(irItoa(e.nextReg)))
	_ = fr
	e.deferFrame = fr
	e.deferLanding = moxierun.Concat(moxierun.Lit("defer_landing"), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(fr)
	e.w(moxierun.Lit(" = alloca "))
	e.w(deferFrameLLVMType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(deferFrameLLVMType)
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(fr)
	e.w(moxierun.Lit("\n"))
	e.nextReg++
	sp := moxierun.Concat(moxierun.Lit("%dfsp"), []byte(irItoa(e.nextReg)))
	_ = sp
	e.w(moxierun.Lit("  "))
	e.w(sp)
	e.w(moxierun.Lit(" = call ptr @llvm.stacksave.p0()\n"))
	e.w(moxierun.Lit("  call void @runtime.setupDeferFrame(ptr "))
	e.w(fr)
	e.w(moxierun.Lit(", ptr "))
	e.w(sp)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.setupDeferFrame"), moxierun.Lit("void"), moxierun.Lit("ptr, ptr"))
}

func (e *irEmitter) deferRetType(d *SSADefer) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).deferRetType called on nil"))
	}
	if fn := (*SSAFunction)(asSSAFunction(d.Call.Value)); fn != nil {
		if fn.Signature == nil {
			return moxierun.Lit("void")
		}
		r := fn.Signature.Results
		_ = r
		if r == nil {
			return moxierun.Lit("void")
		}
		return []byte(e.llvmType(r.Type()))
	}
	t := (d.Call.Value).SSAType()
	_ = t
	if t == nil {
		return moxierun.Lit("void")
	}
	u := types.SafeUnderlying(t)
	_ = u
	if sig := types.AsSignature(u); sig != nil {
		r := sig.Results
		_ = r
		if r == nil || r.Len() == 0 {
			return moxierun.Lit("void")
		}
		return []byte(e.llvmType(r.Type()))
	}
	return moxierun.Lit("void")
}

func (e *irEmitter) deferArgType(arg SSAValue) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).deferArgType called on nil"))
	}
	t := []byte(e.llvmType((arg).SSAType()))
	_ = t
	if moxierun.BytesEqual([]byte(t), moxierun.Lit("void")) {
		return moxierun.Lit("ptr")
	}
	return []byte(t)
}

func (e *irEmitter) deferIsDirectCall(d *SSADefer) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).deferIsDirectCall called on nil"))
	}
	if (*SSAFunction)(asSSAFunction(d.Call.Value)) != nil {
		return true
	}
	if (*SSABuiltin)(asSSABuiltin(d.Call.Value)) != nil {
		return true
	}
	return false
}

func (e *irEmitter) deferStructType(d *SSADefer) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).deferStructType called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	s = moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(ipt), moxierun.Lit(", ptr")})
	if !e.deferIsDirectCall(d) {
		s = moxierun.Concat([]byte(s), moxierun.Lit(", {ptr, ptr}"))
	}
	for _, arg := range d.Call.Args {
		_ = arg
		s = moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(", "), []byte(e.deferArgType(arg))})
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit("}")))
}

func (e *irEmitter) emitDefer(d *SSADefer) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitDefer called on nil"))
	}
	var idx int32 = -1
	_ = idx
	for __moxie_i, dd := range e.deferList {
		_ = __moxie_i
		_ = dd
		var i int32 = int32(__moxie_i)
		_ = i
		if dd == d {
			idx = i
			break
		}
	}
	if idx < 0 {
		e.w(moxierun.Lit("  ; defer: not found in list\n"))
		return
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	id := e.deferID
	_ = id
	e.deferID++
	pfx := moxierun.ConcatN([][]byte{moxierun.Lit("%df"), []byte(irItoa(id)), moxierun.Lit(".")})
	_ = pfx
	sty := []byte(e.deferStructType(d))
	_ = sty

	e.nextReg++
	dsz := moxierun.Concat(moxierun.Lit("%dfsz"), []byte(irItoa(e.nextReg)))
	_ = dsz
	e.w(moxierun.Lit("  "))
	e.w(dsz)
	e.w(moxierun.Lit(" = ptrtoint ptr getelementptr ("))
	e.w([]byte(sty))
	e.w(moxierun.Lit(", ptr null, i32 1) to "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit("\n"))
	e.nextReg++
	e.w(moxierun.Lit("  "))
	e.w(pfx)
	e.w(moxierun.Lit("a = call ptr @runtime.alloc("))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(dsz)
	e.w(moxierun.Lit(", ptr null, ptr null, ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.alloc"), moxierun.Lit("ptr"), moxierun.Concat([]byte(ipt), moxierun.Lit(", ptr, ptr")))
	e.emitLogAlloc(dsz)

	cbGep := moxierun.Concat([]byte(pfx), moxierun.Lit("cb"))
	_ = cbGep
	e.w(moxierun.Lit("  "))
	e.w(cbGep)
	e.w(moxierun.Lit(" = getelementptr inbounds "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(", ptr "))
	e.w(pfx)
	e.w(moxierun.Lit("a, i32 0, i32 0\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(irItoa(idx)))
	e.w(moxierun.Lit(", ptr "))
	e.w(cbGep)
	e.w(moxierun.Lit("\n"))

	nxGep := moxierun.Concat([]byte(pfx), moxierun.Lit("nx"))
	_ = nxGep
	e.w(moxierun.Lit("  "))
	e.w(nxGep)
	e.w(moxierun.Lit(" = getelementptr inbounds "))
	e.w([]byte(sty))
	e.w(moxierun.Lit(", ptr "))
	e.w(pfx)
	e.w(moxierun.Lit("a, i32 0, i32 1\n"))
	prev := moxierun.Concat([]byte(pfx), moxierun.Lit("prev"))
	_ = prev
	e.w(moxierun.Lit("  "))
	e.w(prev)
	e.w(moxierun.Lit(" = load ptr, ptr %deferPtr\n"))
	e.w(moxierun.Lit("  store ptr "))
	e.w(prev)
	e.w(moxierun.Lit(", ptr "))
	e.w(nxGep)
	e.w(moxierun.Lit("\n"))

	fieldIdx := int32(2)
	_ = fieldIdx
	if !e.deferIsDirectCall(d) {
		fvGep := moxierun.Concat([]byte(pfx), moxierun.Lit("fv"))
		_ = fvGep
		e.w(moxierun.Lit("  "))
		e.w(fvGep)
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w([]byte(sty))
		e.w(moxierun.Lit(", ptr "))
		e.w(pfx)
		e.w(moxierun.Lit("a, i32 0, i32 "))
		e.w([]byte(irItoa(int32(fieldIdx))))
		e.w(moxierun.Lit("\n"))
		fvOp := []byte(e.operand(d.Call.Value))
		_ = fvOp
		e.w(moxierun.Lit("  store {ptr, ptr} "))
		e.w([]byte(fvOp))
		e.w(moxierun.Lit(", ptr "))
		e.w(fvGep)
		e.w(moxierun.Lit("\n"))
		fieldIdx++
	}

	for __moxie_i, arg := range d.Call.Args {
		_ = __moxie_i
		_ = arg
		var i int32 = int32(__moxie_i)
		_ = i
		_ = i
		aGep := moxierun.ConcatN([][]byte{[]byte(pfx), moxierun.Lit("a"), []byte(irItoa(int32(fieldIdx)))})
		_ = aGep
		e.w(moxierun.Lit("  "))
		e.w(aGep)
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w([]byte(sty))
		e.w(moxierun.Lit(", ptr "))
		e.w(pfx)
		e.w(moxierun.Lit("a, i32 0, i32 "))
		e.w([]byte(irItoa(int32(fieldIdx))))
		e.w(moxierun.Lit("\n"))
		at := []byte(e.deferArgType(arg))
		_ = at
		av := []byte(e.operand(arg))
		_ = av
		e.w(moxierun.Lit("  store "))
		e.w([]byte(at))
		e.w(moxierun.Lit(" "))
		e.w([]byte(av))
		e.w(moxierun.Lit(", ptr "))
		e.w(aGep)
		e.w(moxierun.Lit("\n"))
		fieldIdx++
	}

	e.w(moxierun.Lit("  store ptr "))
	e.w(pfx)
	e.w(moxierun.Lit("a, ptr %deferPtr\n"))
}

func (e *irEmitter) emitRunDefers() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitRunDefers called on nil"))
	}
	if int32(len(e.deferList)) == 0 {
		return
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	id := e.deferID
	_ = id
	e.deferID++
	pfx := moxierun.Concat(moxierun.Lit("rundefers"), []byte(irItoa(id)))
	_ = pfx

	e.w(moxierun.Lit("  br label %"))
	e.w(pfx)
	e.w(moxierun.Lit(".head\n"))
	e.w(pfx)
	e.w(moxierun.Lit(".head:\n"))
	e.w(moxierun.Lit("  %"))
	e.w(pfx)
	e.w(moxierun.Lit(".cur = load ptr, ptr %deferPtr\n"))
	e.w(moxierun.Lit("  %"))
	e.w(pfx)
	e.w(moxierun.Lit(".nil = icmp eq ptr %"))
	e.w(pfx)
	e.w(moxierun.Lit(".cur, null\n"))
	e.w(moxierun.Lit("  br i1 %"))
	e.w(pfx)
	e.w(moxierun.Lit(".nil, label %"))
	e.w(pfx)
	e.w(moxierun.Lit(".end, label %"))
	e.w(pfx)
	e.w(moxierun.Lit(".body\n"))

	e.w(pfx)
	e.w(moxierun.Lit(".body:\n"))
	e.w(moxierun.Lit("  %"))
	e.w(pfx)
	e.w(moxierun.Lit(".cb = load "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(", ptr %"))
	e.w(pfx)
	e.w(moxierun.Lit(".cur\n"))
	nxGep := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".nxp")})
	_ = nxGep
	e.w(moxierun.Lit("  "))
	e.w(nxGep)
	e.w(moxierun.Lit(" = getelementptr inbounds {"))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(", ptr}, ptr %"))
	e.w(pfx)
	e.w(moxierun.Lit(".cur, i32 0, i32 1\n"))
	e.w(moxierun.Lit("  %"))
	e.w(pfx)
	e.w(moxierun.Lit(".nx = load ptr, ptr "))
	e.w(nxGep)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store ptr %"))
	e.w(pfx)
	e.w(moxierun.Lit(".nx, ptr %deferPtr\n"))

	for __moxie_i, d := range e.deferList {
		_ = __moxie_i
		_ = d
		var i int32 = int32(__moxie_i)
		_ = i
		checkLabel := moxierun.ConcatN([][]byte{[]byte(pfx), moxierun.Lit(".c"), []byte(irItoa(i))})
		_ = checkLabel
		callLabel := moxierun.ConcatN([][]byte{[]byte(pfx), moxierun.Lit(".k"), []byte(irItoa(i))})
		_ = callLabel
		var nextLabel []byte
		_ = nextLabel
		if i+1 < int32(len(e.deferList)) {
			nextLabel = moxierun.ConcatN([][]byte{[]byte(pfx), moxierun.Lit(".c"), []byte(irItoa(i + 1))})
		} else {
			nextLabel = moxierun.Concat([]byte(pfx), moxierun.Lit(".head"))
		}
		if i == 0 {
			e.w(moxierun.Lit("  %"))
			e.w(checkLabel)
			e.w(moxierun.Lit(".eq = icmp eq "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" %"))
			e.w(pfx)
			e.w(moxierun.Lit(".cb, 0\n"))
			e.w(moxierun.Lit("  br i1 %"))
			e.w(checkLabel)
			e.w(moxierun.Lit(".eq, label %"))
			e.w(callLabel)
			e.w(moxierun.Lit(", label %"))
			e.w([]byte(nextLabel))
			e.w(moxierun.Lit("\n"))
		} else {
			e.w(checkLabel)
			e.w(moxierun.Lit(":\n"))
			e.w(moxierun.Lit("  %"))
			e.w(checkLabel)
			e.w(moxierun.Lit(".eq = icmp eq "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" %"))
			e.w(pfx)
			e.w(moxierun.Lit(".cb, "))
			e.w([]byte(irItoa(i)))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  br i1 %"))
			e.w(checkLabel)
			e.w(moxierun.Lit(".eq, label %"))
			e.w(callLabel)
			e.w(moxierun.Lit(", label %"))
			e.w([]byte(nextLabel))
			e.w(moxierun.Lit("\n"))
		}

		e.w(callLabel)
		e.w(moxierun.Lit(":\n"))
		e.emitDeferDispatch(d, pfx, i)
		e.w(moxierun.Lit("  br label %"))
		e.w(pfx)
		e.w(moxierun.Lit(".head\n"))
	}

	e.w(pfx)
	e.w(moxierun.Lit(".end:\n"))
}

func (e *irEmitter) emitDeferBuiltin(d *SSADefer, bi *SSABuiltin, pfx []byte, idx int32, sty []byte, dp []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitDeferBuiltin called on nil"))
	}
	fieldIdx := int32(2)
	_ = fieldIdx
	var args strlist
	_ = args
	var argTypes [][]byte
	_ = argTypes
	for __moxie_i, arg := range d.Call.Args {
		_ = __moxie_i
		_ = arg
		var i int32 = int32(__moxie_i)
		_ = i
		aGep := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".da"), []byte(irItoa(idx)), moxierun.Lit("f"), []byte(irItoa(i))})
		_ = aGep
		e.w(moxierun.Lit("  "))
		e.w(aGep)
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w([]byte(sty))
		e.w(moxierun.Lit(", ptr "))
		e.w([]byte(dp))
		e.w(moxierun.Lit(", i32 0, i32 "))
		e.w([]byte(irItoa(int32(fieldIdx))))
		e.w(moxierun.Lit("\n"))
		at := []byte(e.deferArgType(arg))
		_ = at
		aVal := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".dv"), []byte(irItoa(idx)), moxierun.Lit("f"), []byte(irItoa(i))})
		_ = aVal
		e.w(moxierun.Lit("  "))
		e.w(aVal)
		e.w(moxierun.Lit(" = load "))
		e.w([]byte(at))
		e.w(moxierun.Lit(", ptr "))
		e.w(aGep)
		e.w(moxierun.Lit("\n"))
		args.add(aVal)
		growStrings(&argTypes, []byte(at))
		fieldIdx++
	}
	name := []byte(func() []byte {
		__moxie_recv := (ssaMake(unsafe.Pointer(bi)))
		_ = __moxie_recv
		return __moxie_recv.SSAName()
	}())
	_ = name
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("close")) && int32(len(args)) == 1 {
		e.declareRuntime(moxierun.Lit("runtime.chanClose"), moxierun.Lit("void"), moxierun.Lit("ptr"))
		e.w(moxierun.Lit("  call void @runtime.chanClose("))
		e.w([]byte(argTypes[0]))
		e.w(moxierun.Lit(" "))
		e.w([]byte(args[0]))
		e.w(moxierun.Lit(", ptr null)\n"))
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("panic")) && int32(len(args)) == 1 {
		e.declareRuntime(moxierun.Lit("runtime._panic"), moxierun.Lit("void"), []byte(argTypes[0]))
		e.w(moxierun.Lit("  call void @runtime._panic("))
		e.w([]byte(argTypes[0]))
		e.w(moxierun.Lit(" "))
		e.w([]byte(args[0]))
		e.w(moxierun.Lit(", ptr null)\n"))
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("println")) || moxierun.BytesEqual([]byte(name), moxierun.Lit("print")) {
		e.declareRuntime(moxierun.Lit("runtime.printlock"), moxierun.Lit("void"), moxierun.Lit(""))
		e.declareRuntime(moxierun.Lit("runtime.printunlock"), moxierun.Lit("void"), moxierun.Lit(""))
		e.declareRuntime(moxierun.Lit("runtime.printnl"), moxierun.Lit("void"), moxierun.Lit(""))
		e.w(moxierun.Lit("  call void @runtime.printlock(ptr null)\n"))
		for __moxie_i, av := range args {
			_ = __moxie_i
			_ = av
			var ai int32 = int32(__moxie_i)
			_ = ai
			if ai > 0 {
				e.declareRuntime(moxierun.Lit("runtime.printspace"), moxierun.Lit("void"), moxierun.Lit(""))
				e.w(moxierun.Lit("  call void @runtime.printspace(ptr null)\n"))
			}
			at := []byte(argTypes[ai])
			_ = at
			if moxierun.BytesEqual([]byte(at), []byte(e.sliceType())) {
				e.declareRuntime(moxierun.Lit("runtime.printstring"), moxierun.Lit("void"), []byte(e.sliceType()))
				e.w(moxierun.Lit("  call void @runtime.printstring("))
				e.w([]byte(at))
				e.w(moxierun.Lit(" "))
				e.w([]byte(av))
				e.w(moxierun.Lit(", ptr null)\n"))
			} else if moxierun.BytesEqual([]byte(at), moxierun.Lit("i1")) {
				e.declareRuntime(moxierun.Lit("runtime.printbool"), moxierun.Lit("void"), moxierun.Lit("i1"))
				e.w(moxierun.Lit("  call void @runtime.printbool(i1 "))
				e.w([]byte(av))
				e.w(moxierun.Lit(", ptr null)\n"))
			} else if moxierun.BytesEqual([]byte(at), moxierun.Lit("i32")) || moxierun.BytesEqual([]byte(at), moxierun.Lit("i64")) || moxierun.BytesEqual([]byte(at), moxierun.Lit("i16")) || moxierun.BytesEqual([]byte(at), moxierun.Lit("i8")) {
				fname := moxierun.Concat(moxierun.Lit("runtime.printint"), []byte(at[1:]))
				_ = fname
				e.declareRuntime(fname, moxierun.Lit("void"), []byte(at))
				e.w(moxierun.Lit("  call void @"))
				e.w(fname)
				e.w(moxierun.Lit("("))
				e.w([]byte(at))
				e.w(moxierun.Lit(" "))
				e.w([]byte(av))
				e.w(moxierun.Lit(", ptr null)\n"))
			} else if moxierun.BytesEqual([]byte(at), moxierun.Lit("ptr")) {
				ipt := []byte(e.intptrType())
				_ = ipt
				e.declareRuntime(moxierun.Lit("runtime.printptr"), moxierun.Lit("void"), []byte(ipt))
				tmp := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".ptmp"), []byte(irItoa(ai))})
				_ = tmp
				e.w(moxierun.Lit("  "))
				e.w(tmp)
				e.w(moxierun.Lit(" = ptrtoint ptr "))
				e.w([]byte(av))
				e.w(moxierun.Lit(" to "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit("\n"))
				e.w(moxierun.Lit("  call void @runtime.printptr("))
				e.w([]byte(ipt))
				e.w(moxierun.Lit(" "))
				e.w(tmp)
				e.w(moxierun.Lit(", ptr null)\n"))
			}
		}
		if moxierun.BytesEqual([]byte(name), moxierun.Lit("println")) {
			e.w(moxierun.Lit("  call void @runtime.printnl(ptr null)\n"))
		}
		e.w(moxierun.Lit("  call void @runtime.printunlock(ptr null)\n"))
	} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("delete")) && int32(len(args)) == 2 {
		e.declareRuntime(moxierun.Lit("runtime.hashmapBinaryDelete"), moxierun.Lit("void"), moxierun.Lit("ptr, ptr, i32"))
		e.w(moxierun.Lit("  ; defer delete - not fully implemented\n"))
	} else {
		e.w(moxierun.Lit("  ; defer builtin "))
		e.w([]byte(name))
		e.w(moxierun.Lit(" - not implemented\n"))
	}
}

func (e *irEmitter) emitDeferDispatch(d *SSADefer, pfx []byte, idx int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitDeferDispatch called on nil"))
	}
	sty := []byte(e.deferStructType(d))
	_ = sty
	dp := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".cur")})
	_ = dp

	fieldIdx := int32(2)
	_ = fieldIdx
	if bi := (*SSABuiltin)(asSSABuiltin(d.Call.Value)); bi != nil {
		e.emitDeferBuiltin(d, bi, []byte(pfx), idx, []byte(sty), dp)
		return
	}
	if fn := (*SSAFunction)(asSSAFunction(d.Call.Value)); fn != nil {
		var args strlist
		_ = args
		var argTypes [][]byte
		_ = argTypes
		for __moxie_i, arg := range d.Call.Args {
			_ = __moxie_i
			_ = arg
			var i int32 = int32(__moxie_i)
			_ = i
			aGep := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".da"), []byte(irItoa(idx)), moxierun.Lit("f"), []byte(irItoa(i))})
			_ = aGep
			e.w(moxierun.Lit("  "))
			e.w(aGep)
			e.w(moxierun.Lit(" = getelementptr inbounds "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(", ptr "))
			e.w(dp)
			e.w(moxierun.Lit(", i32 0, i32 "))
			e.w([]byte(irItoa(int32(fieldIdx))))
			e.w(moxierun.Lit("\n"))
			at := []byte(e.deferArgType(arg))
			_ = at
			aVal := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".dv"), []byte(irItoa(idx)), moxierun.Lit("f"), []byte(irItoa(i))})
			_ = aVal
			e.w(moxierun.Lit("  "))
			e.w(aVal)
			e.w(moxierun.Lit(" = load "))
			e.w([]byte(at))
			e.w(moxierun.Lit(", ptr "))
			e.w(aGep)
			e.w(moxierun.Lit("\n"))
			args.add(aVal)
			growStrings(&argTypes, []byte(at))
			fieldIdx++
		}
		if !e.isPkgFunc(fn) {
			e.declareExternalFunc(fn)
		}
		rt := []byte(e.deferRetType(d))
		_ = rt
		e.w(moxierun.Lit("  call "))
		e.w([]byte(rt))
		e.w(moxierun.Lit(" "))
		e.w([]byte(e.funcSymbol(fn)))
		e.w(moxierun.Lit("("))
		for __moxie_i, av := range args {
			_ = __moxie_i
			_ = av
			var i int32 = int32(__moxie_i)
			_ = i
			if i > 0 {
				e.w(moxierun.Lit(", "))
			}
			e.w([]byte(argTypes[i]))
			e.w(moxierun.Lit(" "))
			e.w([]byte(av))
		}
		e.w(moxierun.Lit(")\n"))
	} else {
		fvGep := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".dfv"), []byte(irItoa(idx))})
		_ = fvGep
		e.w(moxierun.Lit("  "))
		e.w(fvGep)
		e.w(moxierun.Lit(" = getelementptr inbounds "))
		e.w([]byte(sty))
		e.w(moxierun.Lit(", ptr "))
		e.w(dp)
		e.w(moxierun.Lit(", i32 0, i32 2\n"))
		fvVal := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".fvv"), []byte(irItoa(idx))})
		_ = fvVal
		e.w(moxierun.Lit("  "))
		e.w(fvVal)
		e.w(moxierun.Lit(" = load {ptr, ptr}, ptr "))
		e.w(fvGep)
		e.w(moxierun.Lit("\n"))
		fpReg := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".fp"), []byte(irItoa(idx))})
		_ = fpReg
		ctxReg := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".ctx"), []byte(irItoa(idx))})
		_ = ctxReg
		e.w(moxierun.Lit("  "))
		e.w(fpReg)
		e.w(moxierun.Lit(" = extractvalue {ptr, ptr} "))
		e.w(fvVal)
		e.w(moxierun.Lit(", 1\n"))
		e.w(moxierun.Lit("  "))
		e.w(ctxReg)
		e.w(moxierun.Lit(" = extractvalue {ptr, ptr} "))
		e.w(fvVal)
		e.w(moxierun.Lit(", 0\n"))
		fieldIdx = 3
		var args strlist
		_ = args
		var argTypes [][]byte
		_ = argTypes
		for __moxie_i, arg := range d.Call.Args {
			_ = __moxie_i
			_ = arg
			var i int32 = int32(__moxie_i)
			_ = i
			aGep := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".da"), []byte(irItoa(idx)), moxierun.Lit("f"), []byte(irItoa(i))})
			_ = aGep
			e.w(moxierun.Lit("  "))
			e.w(aGep)
			e.w(moxierun.Lit(" = getelementptr inbounds "))
			e.w([]byte(sty))
			e.w(moxierun.Lit(", ptr "))
			e.w(dp)
			e.w(moxierun.Lit(", i32 0, i32 "))
			e.w([]byte(irItoa(int32(fieldIdx))))
			e.w(moxierun.Lit("\n"))
			at := []byte(e.deferArgType(arg))
			_ = at
			aVal := moxierun.ConcatN([][]byte{moxierun.Lit("%"), []byte(pfx), moxierun.Lit(".dv"), []byte(irItoa(idx)), moxierun.Lit("f"), []byte(irItoa(i))})
			_ = aVal
			e.w(moxierun.Lit("  "))
			e.w(aVal)
			e.w(moxierun.Lit(" = load "))
			e.w([]byte(at))
			e.w(moxierun.Lit(", ptr "))
			e.w(aGep)
			e.w(moxierun.Lit("\n"))
			args.add(aVal)
			growStrings(&argTypes, []byte(at))
			fieldIdx++
		}
		rt := []byte(e.deferRetType(d))
		_ = rt
		e.w(moxierun.Lit("  call "))
		e.w([]byte(rt))
		e.w(moxierun.Lit(" "))
		e.w(fpReg)
		e.w(moxierun.Lit("("))
		for __moxie_i, av := range args {
			_ = __moxie_i
			_ = av
			var i int32 = int32(__moxie_i)
			_ = i
			if i > 0 {
				e.w(moxierun.Lit(", "))
			}
			e.w([]byte(argTypes[i]))
			e.w(moxierun.Lit(" "))
			e.w([]byte(av))
		}
		if int32(len(args)) > 0 {
			e.w(moxierun.Lit(", "))
		}
		e.w(moxierun.Lit("ptr "))
		e.w(ctxReg)
		e.w(moxierun.Lit(")\n"))
	}
}
