package main

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"unsafe"
)

func (e *irEmitter) emitWasmSpawnCall(c *SSACall) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitWasmSpawnCall called on nil"))
	}
	mxutil.WriteStr(2, moxierun.Lit("  wasm-spawn: call\n"))
	ipt := []byte(e.intptrType())
	_ = ipt
	i32 := moxierun.Lit("i32")
	_ = i32
	reg := []byte(e.regName(ssaMake(unsafe.Pointer(c))))
	_ = reg

	targetFn := (*SSAFunction)(asSSAFunction(c.Call.Args[0]))
	_ = targetFn
	ok := targetFn != nil
	_ = ok
	if !ok {
		addCompileError(moxierun.Lit("spawn: the target must be a static top-level function"))
		e.emitZeroReg([]byte(reg), func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(c)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())
		return
	}
	if !e.checkSpawnTarget(targetFn) {
		e.emitZeroReg([]byte(reg), func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(c)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())
		return
	}
	fnIdx := int32(-1)
	_ = fnIdx
	ok2 := false
	_ = ok2
	if e.wasmSpawnIndex.Slots() != 0 {
		fnIdx, ok2 = e.wasmSpawnIndex.Get([]byte(targetFn.name))
	}
	if !ok2 {

		addCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: "), []byte(targetFn.name), moxierun.Lit(" is not in the wasm dispatch table; a wasm spawn target must be a static function in the same package as the spawn call")}))
		e.emitZeroReg([]byte(reg), func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(c)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())
		return
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    call: target="), []byte(targetFn.name), moxierun.Lit("\n")}))
	if targetFn.Signature == nil {
		e.emitZeroReg([]byte(reg), func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(c)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())
		return
	}

	nParams := int32(0)
	_ = nParams
	if targetFn.Signature.Params != nil {
		nParams = targetFn.Signature.Params.Len()
	}
	if int32(len(c.Call.Args))-1 != nParams {
		addCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: "), []byte(targetFn.name), moxierun.Lit(" argument count does not match its parameters")}))
		e.emitZeroReg([]byte(reg), func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(c)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}())
		return
	}

	handles := make(strlist, 0, nParams)
	_ = handles
	for i := int32(0); i < nParams; i++ {
		arg := c.Call.Args[i+1]
		_ = arg
		isChan2 := false
		_ = isChan2
		if types.AsTCChan(types.SafeUnderlying((arg).SSAType())) != nil {
			isChan2 = true
		}
		if !isChan2 {
			continue
		}
		elemT := e.chanElemTType((arg).SSAType())
		_ = elemT
		elemSz := int32(64)
		_ = elemSz
		if elemT != nil {
			if tsz := types.TypeSize(elemT); tsz > 0 {
				elemSz = int32(tsz)
			}
		}
		slotSize := int32(64)
		_ = slotSize
		for slotSize < elemSz+12 {
			slotSize = slotSize * 2
		}
		e.nextReg++
		h := moxierun.Concat(moxierun.Lit("%sabch"), []byte(irItoa(e.nextReg)))
		_ = h

		e.w(moxierun.Lit("  "))
		e.w(h)
		e.w(moxierun.Lit(" = call "))
		e.w(i32)
		e.w(moxierun.Lit(" @runtime.SpawnChannelHandle(ptr "))
		e.w([]byte(e.operand(arg)))
		e.w(moxierun.Lit(", "))
		e.w(i32)
		e.w(moxierun.Lit(" "))
		e.w([]byte(irItoa(slotSize)))
		e.w(moxierun.Lit(", "))
		e.w(i32)
		e.w(moxierun.Lit(" 16, ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.SpawnChannelHandle"), i32, moxierun.ConcatN([][]byte{moxierun.Lit("ptr, "), []byte(i32), moxierun.Lit(", "), []byte(i32)}))
		handles.add(h)
	}

	scalarVals := make(strlist, 0, nParams)
	_ = scalarVals
	scalarTys := make(strlist, 0, nParams)
	_ = scalarTys
	scalarSizes := make(int32List, 0, nParams)
	_ = scalarSizes
	total := int32(0)
	_ = total
	for i := int32(0); i < nParams; i++ {
		arg := c.Call.Args[i+1]
		_ = arg
		if types.AsTCChan(types.SafeUnderlying((arg).SSAType())) != nil {
			continue
		}
		lt := []byte(e.llvmType((arg).SSAType()))
		_ = lt
		if int32(len(lt)) == 0 || moxierun.BytesEqual([]byte(lt), moxierun.Lit("void")) {
			lt = []byte(ipt)
		}
		sz := int32(types.TypeSize((arg).SSAType()))
		_ = sz
		scalarVals.add([]byte(e.operand(arg)))
		scalarTys.add([]byte(lt))
		scalarSizes.add(sz)
		total += sz
	}

	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    call: scalars="), []byte(simpleItoa(int32(int32(len(scalarVals))))), moxierun.Lit(" bytes="), []byte(simpleItoa(total)), moxierun.Lit("\n")}))
	argPtr := moxierun.Lit("null")
	_ = argPtr
	argLen := moxierun.Lit("0")
	_ = argLen
	if total > 0 {
		e.nextReg++
		buf := moxierun.Concat(moxierun.Lit("%sabargs"), []byte(irItoa(e.nextReg)))
		_ = buf
		e.w(moxierun.Lit("  "))
		e.w(buf)
		e.w(moxierun.Lit(" = alloca ["))
		e.w([]byte(irItoa(total)))
		e.w(moxierun.Lit(" x i8], align 8\n"))
		off := int32(0)
		_ = off
		for i := int32(0); i < int32(len(scalarVals)); i++ {
			if scalarSizes[i] <= 0 {
				continue
			}
			e.nextReg++
			g := moxierun.Concat(moxierun.Lit("%sabarg"), []byte(irItoa(e.nextReg)))
			_ = g
			e.w(moxierun.Lit("  "))
			e.w(g)
			e.w(moxierun.Lit(" = getelementptr inbounds ["))
			e.w([]byte(irItoa(total)))
			e.w(moxierun.Lit(" x i8], ptr "))
			e.w(buf)
			e.w(moxierun.Lit(", i32 0, i32 "))
			e.w([]byte(irItoa(off)))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  store "))
			e.w([]byte(scalarTys[i]))
			e.w(moxierun.Lit(" "))
			e.w([]byte(scalarVals[i]))
			e.w(moxierun.Lit(", ptr "))
			e.w(g)
			e.w(moxierun.Lit("\n"))
			off += scalarSizes[i]
		}
		e.nextReg++
		ap := moxierun.Concat(moxierun.Lit("%sabargp"), []byte(irItoa(e.nextReg)))
		_ = ap
		e.w(moxierun.Lit("  "))
		e.w(ap)
		e.w(moxierun.Lit(" = getelementptr inbounds ["))
		e.w([]byte(irItoa(total)))
		e.w(moxierun.Lit(" x i8], ptr "))
		e.w(buf)
		e.w(moxierun.Lit(", i32 0, i32 0\n"))
		argPtr = ap
		argLen = []byte(irItoa(total))
	}

	chanPtr := moxierun.Lit("null")
	_ = chanPtr
	nChans := int32(int32(len(handles)))
	_ = nChans
	if nChans > 0 {
		e.nextReg++
		harr := moxierun.Concat(moxierun.Lit("%sabharr"), []byte(irItoa(e.nextReg)))
		_ = harr
		e.w(moxierun.Lit("  "))
		e.w(harr)
		e.w(moxierun.Lit(" = alloca ["))
		e.w([]byte(irItoa(nChans)))
		e.w(moxierun.Lit(" x "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit("], align 8\n"))
		for i := int32(0); i < int32(len(handles)); i++ {
			e.nextReg++
			g := moxierun.Concat(moxierun.Lit("%sabhp"), []byte(irItoa(e.nextReg)))
			_ = g
			e.w(moxierun.Lit("  "))
			e.w(g)
			e.w(moxierun.Lit(" = getelementptr inbounds ["))
			e.w([]byte(irItoa(nChans)))
			e.w(moxierun.Lit(" x "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit("], ptr "))
			e.w(harr)
			e.w(moxierun.Lit(", i32 0, i32 "))
			e.w([]byte(irItoa(int32(i))))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  store "))
			e.w([]byte(ipt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(handles[i]))
			e.w(moxierun.Lit(", ptr "))
			e.w(g)
			e.w(moxierun.Lit("\n"))
		}
		e.nextReg++
		hp := moxierun.Concat(moxierun.Lit("%sabhp0"), []byte(irItoa(e.nextReg)))
		_ = hp
		e.w(moxierun.Lit("  "))
		e.w(hp)
		e.w(moxierun.Lit(" = getelementptr inbounds ["))
		e.w([]byte(irItoa(nChans)))
		e.w(moxierun.Lit(" x "))
		e.w([]byte(ipt))
		e.w(moxierun.Lit("], ptr "))
		e.w(harr)
		e.w(moxierun.Lit(", i32 0, i32 0\n"))
		chanPtr = hp
	}

	e.nextReg++
	brk := moxierun.Concat(moxierun.Lit("%sabbrk"), []byte(irItoa(e.nextReg)))
	_ = brk
	e.w(moxierun.Lit("  "))
	e.w(brk)
	e.w(moxierun.Lit(" = call "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" @runtime.SpawnChannelCreate("))
	e.w(i32)
	e.w(moxierun.Lit(" 64, "))
	e.w(i32)
	e.w(moxierun.Lit(" 16, ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.SpawnChannelCreate"), []byte(ipt), moxierun.ConcatN([][]byte{[]byte(i32), moxierun.Lit(", "), []byte(i32)}))
	e.declareRuntime(moxierun.Lit("runtime.SpawnChannelWrap"), moxierun.Lit("ptr"), moxierun.ConcatN([][]byte{[]byte(ipt), moxierun.Lit(", "), []byte(ipt)}))

	mxutil.WriteStr(2, moxierun.Lit("    call: emitting spawn_domain\n"))
	e.w(moxierun.Lit("  call void @runtime.SpawnDomain("))
	e.w(i32)
	e.w(moxierun.Lit(" "))
	e.w([]byte(irItoa(fnIdx)))
	e.w(moxierun.Lit(", ptr "))
	e.w(argPtr)
	e.w(moxierun.Lit(", "))
	e.w(i32)
	e.w(moxierun.Lit(" "))
	e.w(argLen)
	e.w(moxierun.Lit(", ptr "))
	e.w(chanPtr)
	e.w(moxierun.Lit(", "))
	e.w(i32)
	e.w(moxierun.Lit(" "))
	e.w([]byte(irItoa(nChans)))
	e.w(moxierun.Lit(", "))
	e.w(i32)
	e.w(moxierun.Lit(" "))
	e.w(brk)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.SpawnDomain"), moxierun.Lit("void"), moxierun.ConcatN([][]byte{[]byte(i32), moxierun.Lit(", ptr, "), []byte(i32), moxierun.Lit(", ptr, "), []byte(i32), moxierun.Lit(", "), []byte(i32)}))

	e.w(moxierun.Lit("  "))
	e.w([]byte(e.regName(ssaMake(unsafe.Pointer(c)))))
	e.w(moxierun.Lit(" = call ptr @runtime.SpawnChannelWrap("))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(brk)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" 0, ptr null)\n"))
}

func (e *irEmitter) emitWasmSpawnEntry() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitWasmSpawnEntry called on nil"))
	}
	if e.ptrBits != 32 || int32(len(e.wasmSpawnTargets)) == 0 {
		return
	}
	mxutil.WriteStr(2, moxierun.Lit("  wasm-spawn: entry\n"))
	ipt := []byte(e.intptrType())
	_ = ipt
	i32 := moxierun.Lit("i32")
	_ = i32

	e.w(moxierun.Lit("\ndeclare ptr @runtime.SpawnChannelWrap("))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(", ptr)\n"))
	e.w(moxierun.Lit("declare void @runtime.WasmSpawnInit(ptr)\n"))
	e.w(moxierun.Lit("declare void @runtime.WasmBreakerSet("))
	e.w(i32)
	e.w(moxierun.Lit(", ptr)\n"))
	e.w(moxierun.Lit("declare void @runtime.WasmBreakerClose(ptr)\n"))
	e.w(moxierun.Lit("declare void @llvm.trap()\n"))
	e.w(moxierun.Lit("\ndefine void @__spawn_entry("))
	e.w(i32)
	e.w(moxierun.Lit(" %fnIdx, ptr %argPtr, "))
	e.w(i32)
	e.w(moxierun.Lit(" %argLen, ptr %chanHandlesPtr, "))
	e.w(i32)
	e.w(moxierun.Lit(" %nChans, "))
	e.w(i32)
	e.w(moxierun.Lit(" %breaker) {\nentry:\n"))

	e.w(moxierun.Lit("  call void @runtime.WasmSpawnInit(ptr null)\n"))

	e.w(moxierun.Lit("  call void @runtime.WasmBreakerSet("))
	e.w(i32)
	e.w(moxierun.Lit(" %breaker, ptr null)\n"))
	e.w(moxierun.Lit("  switch "))
	e.w(i32)
	e.w(moxierun.Lit(" %fnIdx, label %spawn.bad [\n"))
	for _, t := range e.wasmSpawnTargets {
		_ = t
		e.w(moxierun.Lit("    "))
		e.w(i32)
		e.w(moxierun.Lit(" "))
		e.w([]byte(irItoa(t.fnIdx)))
		e.w(moxierun.Lit(", label %spawn.case"))
		e.w([]byte(irItoa(t.fnIdx)))
		e.w(moxierun.Lit("\n"))
	}
	e.w(moxierun.Lit("  ]\n\n"))
	e.w(moxierun.Lit("spawn.bad:\n  call void @llvm.trap()\n  unreachable\n"))

	for _, t := range e.wasmSpawnTargets {
		_ = t
		e.w(moxierun.Lit("\nspawn.case"))
		e.w([]byte(irItoa(t.fnIdx)))
		e.w(moxierun.Lit(":\n"))
		sig := t.fn.Signature
		_ = sig
		if sig == nil {
			e.w(moxierun.Lit("  ret void\n"))
			continue
		}

		nP := int32(0)
		_ = nP
		if sig.Params != nil {
			nP = sig.Params.Len()
		}

		scalarOff := int32(0)
		_ = scalarOff
		chanN := int32(0)
		_ = chanN
		var callArgs strlist
		_ = callArgs
		callArgs = make(strlist, 0, nP)
		for i := int32(0); i < nP; i++ {
			pt := sig.Params.At(i).Typ
			_ = pt
			if types.AsTCChan(types.SafeUnderlying(pt)) != nil {
				e.nextReg++
				hg := moxierun.Concat(moxierun.Lit("%seh"), []byte(irItoa(e.nextReg)))
				_ = hg
				e.w(moxierun.Lit("  "))
				e.w(hg)
				e.w(moxierun.Lit(" = getelementptr inbounds "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit(", ptr %chanHandlesPtr, i32 "))
				e.w([]byte(irItoa(chanN)))
				e.w(moxierun.Lit("\n"))
				e.nextReg++
				hv := moxierun.Concat(moxierun.Lit("%shv"), []byte(irItoa(e.nextReg)))
				_ = hv
				e.w(moxierun.Lit("  "))
				e.w(hv)
				e.w(moxierun.Lit(" = load "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit(", ptr "))
				e.w(hg)
				e.w(moxierun.Lit("\n"))
				e.nextReg++
				hp := moxierun.Concat(moxierun.Lit("%shp"), []byte(irItoa(e.nextReg)))
				_ = hp

				elemSz := int32(4)
				_ = elemSz
				if et := e.chanElemTType(pt); et != nil {
					if tsz := types.TypeSize(et); tsz > 0 {
						elemSz = int32(tsz)
					}
				}
				e.w(moxierun.Lit("  "))
				e.w(hp)
				e.w(moxierun.Lit(" = call ptr @runtime.SpawnChannelWrap("))
				e.w([]byte(ipt))
				e.w(moxierun.Lit(" "))
				e.w(hv)
				e.w(moxierun.Lit(", "))
				e.w([]byte(ipt))
				e.w(moxierun.Lit(" "))
				e.w([]byte(irItoa(elemSz)))
				e.w(moxierun.Lit(", ptr null)\n"))
				callArgs.add(moxierun.Concat(moxierun.Lit("ptr "), []byte(hp)))
				chanN++
				continue
			}
			lt := []byte(e.llvmType(pt))
			_ = lt
			if int32(len(lt)) == 0 || moxierun.BytesEqual([]byte(lt), moxierun.Lit("void")) {
				lt = []byte(ipt)
			}
			e.nextReg++
			g := moxierun.Concat(moxierun.Lit("%sag"), []byte(irItoa(e.nextReg)))
			_ = g
			e.w(moxierun.Lit("  "))
			e.w(g)
			e.w(moxierun.Lit(" = getelementptr inbounds i8, ptr %argPtr, i32 "))
			e.w([]byte(irItoa(scalarOff)))
			e.w(moxierun.Lit("\n"))
			e.nextReg++
			v := moxierun.Concat(moxierun.Lit("%sav"), []byte(irItoa(e.nextReg)))
			_ = v
			e.w(moxierun.Lit("  "))
			e.w(v)
			e.w(moxierun.Lit(" = load "))
			e.w([]byte(lt))
			e.w(moxierun.Lit(", ptr "))
			e.w(g)
			e.w(moxierun.Lit("\n"))
			callArgs.add(moxierun.ConcatN([][]byte{[]byte(lt), moxierun.Lit(" "), []byte(v)}))
			scalarOff += int32(types.TypeSize(pt))
		}
		e.w(moxierun.Lit("  call void "))
		e.w([]byte(e.funcSymbol(t.fn)))
		e.w(moxierun.Lit("("))
		for __moxie_i, a := range callArgs {
			_ = __moxie_i
			_ = a
			var i int32 = int32(__moxie_i)
			_ = i
			if i > 0 {
				e.w(moxierun.Lit(", "))
			}
			e.w([]byte(a))
		}
		if int32(len(callArgs)) > 0 {
			e.w(moxierun.Lit(", "))
		}
		e.w(moxierun.Lit("ptr null)\n"))

		e.w(moxierun.Lit("  call void @runtime.WasmBreakerClose(ptr null)\n"))
		e.w(moxierun.Lit("  ret void\n"))
	}
	e.w(moxierun.Lit("}\n"))
}
