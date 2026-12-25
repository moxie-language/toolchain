package main

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

func typeAccess(t types.Type) (raw bool, handle bool, known bool) {
	return typeAccessDepth(t, 0)
}

func typeAccessDepth(t types.Type, depth int32) (raw bool, handle bool, known bool) {
	if t == nil || depth > 20 {
		return false, false, false
	}
	u := types.SafeUnderlying(t)
	_ = u
	if u == nil {
		return false, false, false
	}
	if tt := types.AsPointer(u); tt != nil {
		return true, false, true
	}
	if tt := types.AsSlice(u); tt != nil {
		return true, false, true
	}
	if tt := types.AsBasic(u); tt != nil {
		return tt.Kind == types.TCString || tt.Kind == types.UntypedString, false, true
	}
	if tt := types.AsTCMap(u); tt != nil {
		return true, false, true
	}
	if tt := types.AsTCChan(u); tt != nil {
		return false, true, true
	}
	if tt := types.AsSignature(u); tt != nil {
		return false, true, true
	}
	if tt := types.AsTCInterface(u); tt != nil {
		return true, false, true
	}
	if tt := types.AsTCStruct(u); tt != nil {
		r, h := false, false
		_ = r
		_ = h
		for i := int32(0); i < tt.NumFields(); i++ {
			fr, fh, fk := typeAccessDepth(tt.Field(i).Typ, depth+1)
			_ = fr
			_ = fh
			_ = fk
			if !fk {
				return false, false, false
			}
			r = r || fr
			h = h || fh
		}
		return r, h, true
	}
	if tt := types.AsArray(u); tt != nil {
		return typeAccessDepth(tt.Elem, depth+1)
	}
	return false, false, false
}

func typeNeedsCodec(t types.Type) (ok bool) {
	raw, handle, known := typeAccess(t)
	_ = raw
	_ = handle
	_ = known
	if !known {
		return false
	}
	return raw || handle
}

func (e *irEmitter) funcNeedsCodec(f *SSAFunction) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).funcNeedsCodec called on nil"))
	}
	if f == nil || f.Blocks == nil {
		return false
	}
	if f.Pkg != nil && f.Pkg.Pkg != nil {
		path := []byte(f.Pkg.Pkg.Path)
		_ = path

		if moxierun.BytesEqual([]byte(path), moxierun.Lit("runtime")) || moxierun.BytesEqual([]byte(path), moxierun.Lit("unsafe")) {
			return false
		}
	}
	if f.Signature == nil || f.Signature.Results == nil || f.Signature.Results.Len() == 0 {
		return false
	}
	for i := int32(0); i < int32(f.Signature.Results.Len()); i++ {
		if typeNeedsCodec(f.Signature.Results.At(i).Typ) {
			return true
		}
	}
	return false
}

func (e *irEmitter) recvNamedType() (named *types.Named) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).recvNamedType called on nil"))
	}
	if e.curFunc == nil || e.curFunc.Signature == nil || e.curFunc.Signature.Recv == nil || int32(len(e.curFunc.Params)) == 0 {
		return nil
	}
	t := e.curFunc.Signature.Recv.Typ
	_ = t
	if p := types.AsPointer(types.SafeUnderlying(t)); p != nil {
		t = p.Base
	}
	n := types.AsNamed(t)
	_ = n
	isN := n != nil
	_ = isN
	if !isN {
		return nil
	}
	return n
}

func (e *irEmitter) isSovereignNamedType(named *types.Named) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).isSovereignNamedType called on nil"))
	}
	return ssaIsSovereignNamedType(e.pkg, named)
}

func recvClassReset() {
	if cctx == nil {
		return
	}
	if cctx.recvClassArena != nil {
		runtime.ArenaFree(cctx.recvClassArena)
		cctx.recvClassArena = nil
	}
	cctx.recvClassCache.Clear()
	cctx.recvClassBusy = false
	cctx.recvClassProvisional.Clear()
	cctx.sovTypeCache.Clear()
}

func recvMethodName(mname []byte, tname []byte) (ok bool) {
	pfx := moxierun.ConcatN([][]byte{moxierun.Lit("(*"), []byte(tname), moxierun.Lit(")")})
	_ = pfx
	if !mxutil.HasPrefix([]byte(mname), pfx) {
		return false
	}
	rest := []byte(mname[int32(len(pfx)):])
	_ = rest
	if int32(len(rest)) == 0 {
		return false
	}
	return rest[0] == '.' || rest[0] == '['
}

func recvNamedOf(fn *SSAFunction) (named *types.Named) {
	if fn == nil || fn.Signature == nil || fn.Signature.Recv == nil {
		return nil
	}
	if ptr := types.AsPointer(types.SafeUnderlying(fn.Signature.Recv.Typ)); ptr != nil {
		if n := types.AsNamed(ptr.Base); n != nil {
			return n
		}
	}
	return nil
}

func markRecvProvisional(mname []byte) {
	if cctx == nil {
		return
	}
	saveD := durableBegin()
	_ = saveD
	cctx.recvClassProvisional.Set([]byte(mname), 1)
	durableEnd(saveD)
}

func recvProvisional(mname []byte) (ok bool) {
	if cctx == nil {
		return false
	}
	return cctx.recvClassProvisional.Has([]byte(mname))
}

func ensureRecvBodies(p *SSAPackage, named *types.Named) {
	if p == nil || p.b == nil || named == nil || named.Obj == nil || cctx == nil || cctx.recvClassBusy {
		return
	}
	if named.Obj.Pkg != nil && p.Pkg != nil && !moxierun.BytesEqual([]byte(named.Obj.Pkg.Path), []byte(p.Pkg.Path)) {

		return
	}
	if cctx.recvClassArena == nil {

		saveD := durableBegin()
		_ = saveD
		cctx.recvClassArena = runtime.ArenaNew(4 * 1024 * 1024)
		durableEnd(saveD)
	}

	names := strlist{}
	_ = names
	for md1 := int32(0); md1 < p.Members.n; md1++ {
		mname := []byte(p.Members.keys[md1])
		_ = mname
		member := p.Members.vals[md1]
		_ = member
		if !recvMethodName([]byte(mname), []byte(named.Obj.Name)) {
			continue
		}
		fn := (*SSAFunction)(memberFunc(member))
		_ = fn
		if fn == nil || fn.Blocks != nil {
			continue
		}
		if !p.HasBody([]byte(mname)) {
			continue
		}
		names.add([]byte(mname))
	}
	if int32(len(names)) == 0 {
		return
	}
	cctx.recvClassBusy = true
	for _, mname := range names {
		_ = mname
		clsSave := runtime.CurrentArena()
		_ = clsSave
		runtime.SetCurrentArena(cctx.recvClassArena)

		runtime.SovereignRegStable(cctx.compileArena)
		p.BuildBody([]byte(mname))
		runtime.SovereignRegRestore()
		runtime.SetCurrentArena(clsSave)

		markRecvProvisional([]byte(mname))
	}
	cctx.recvClassBusy = false
}

func recvWritesReceiver(p *SSAPackage, fn *SSAFunction) (ok bool) {
	if fn == nil || fn.Signature == nil || fn.Signature.Recv == nil || cctx == nil {
		return false
	}
	if v, hit := cctx.recvClassCache.Get([]byte(fn.name)); hit {
		return v != 0
	}
	named := recvNamedOf(fn)
	_ = named
	if named == nil {
		return false
	}
	ensureRecvBodies(p, named)

	saveD := durableBegin()
	_ = saveD
	for md2 := int32(0); md2 < p.Members.n; md2++ {
		mname := []byte(p.Members.keys[md2])
		_ = mname
		member := p.Members.vals[md2]
		_ = member
		if !recvMethodName([]byte(mname), []byte(named.Obj.Name)) {
			continue
		}
		mfn := (*SSAFunction)(memberFunc(member))
		_ = mfn
		if mfn == nil || int32(len(mfn.Blocks)) == 0 {
			continue
		}
		if cctx.recvClassCache.Has([]byte(mname)) {
			continue
		}
		writes := int32(0)
		_ = writes
		if ssaFuncHasReceiverWrite(mfn) {
			writes = 1
		}
		cctx.recvClassCache.Set([]byte(mname), writes)
	}
	durableEnd(saveD)
	if v, hit := cctx.recvClassCache.Get([]byte(fn.name)); hit {
		return v != 0
	}

	return false
}

func ssaIsSovereignNamedType(p *SSAPackage, named *types.Named) (ok bool) {
	if named == nil || named.Obj == nil {
		return false
	}
	if named.Obj.Pkg != nil {
		pp := []byte(named.Obj.Pkg.Path)
		_ = pp

		if bst != nil && (bst.noMainArena || bst.noSov) && moxierun.BytesEqual([]byte(pp), moxierun.Lit("main")) {
			return false
		}
		if moxierun.BytesEqual([]byte(pp), moxierun.Lit("moxielang.dev/pkg/syntax")) || moxierun.BytesEqual([]byte(pp), moxierun.Lit("syntax")) {
			return false
		}
	}
	if !typeNeedsCodec(named.Type()) {
		return false
	}

	if cctx != nil {
		if v, hit := cctx.sovTypeCache.Get([]byte(named.Obj.Name)); hit {
			return v != 0
		}
	}

	ensureRecvBodies(p, named)
	mangledPrefix := moxierun.ConcatN([][]byte{moxierun.Lit("(*"), []byte(named.Obj.Name), moxierun.Lit(").")})
	_ = mangledPrefix
	sov := false
	_ = sov
	for md3 := int32(0); md3 < p.Members.n; md3++ {
		mname := []byte(p.Members.keys[md3])
		_ = mname
		member := p.Members.vals[md3]
		_ = member
		if !mxutil.HasPrefix([]byte(mname), mangledPrefix) {
			continue
		}
		fn := (*SSAFunction)(memberFunc(member))
		_ = fn
		if fn == nil || fn.Blocks == nil {
			continue
		}
		if ssaFuncHasReceiverWrite(fn) {
			sov = true
			break
		}
	}
	if cctx != nil {
		v := int32(0)
		_ = v
		if sov {
			v = 1
		}
		saveD := durableBegin()
		_ = saveD
		cctx.sovTypeCache.Set([]byte(named.Obj.Name), v)
		durableEnd(saveD)
	}
	return sov
}

func ssaFuncHasReceiverWrite(fn *SSAFunction) (ok bool) {
	seen := ptrTab{}
	_ = seen
	return ssaFuncHasReceiverWriteSeen(fn, &seen, 0)
}

func ssaFuncHasReceiverWriteDirectly(fn *SSAFunction) (ok bool) {
	return ssaFuncHasDirectReceiverWrite(fn)
}

func ssaFuncHasDirectReceiverWrite(fn *SSAFunction) (ok bool) {
	if fn == nil || fn.Signature == nil || fn.Signature.Recv == nil || int32(len(fn.Params)) == 0 {
		return false
	}
	recvParam := fn.Params[0]
	_ = recvParam
	ls := ssaBySSA{}
	_ = ls
	localStore := &ls
	_ = localStore
	for _, block := range fn.Blocks {
		_ = block
		for _, instr := range block.Instrs {
			_ = instr
			store := (*SSAStore)(asStore(instr))
			_ = store
			if store == nil {
				continue
			}
			if (*SSAAlloc)(asSSAAlloc(store.Addr)) == nil {
				continue
			}
			localStore.set(store.Addr, store.Val)
		}
	}
	for _, block := range fn.Blocks {
		_ = block
		for _, instr := range block.Instrs {
			_ = instr
			if mu := (*SSAMapUpdate)(asMapUpdate(instr)); mu != nil {
				if !ssaIsNil(mu.Map) && ssaRecvRooted(mu.Map, ssaMake(unsafe.Pointer(recvParam)), localStore) {
					return true
				}
				continue
			}
			store := (*SSAStore)(asStore(instr))
			_ = store
			if store == nil {
				continue
			}
			if (*SSAAlloc)(asSSAAlloc(store.Addr)) != nil {
				continue
			}
			if ssaRecvRooted(store.Addr, ssaMake(unsafe.Pointer(recvParam)), localStore) {
				return true
			}
		}
	}
	return false
}

func ssaFuncHasReceiverWriteSeen(fn *SSAFunction, seen *ptrTab, depth int32) (ok bool) {
	if fn == nil || fn.Signature == nil || fn.Signature.Recv == nil || int32(len(fn.Params)) == 0 || depth > 8 {
		return false
	}
	if seen.Has(unsafe.Pointer(fn)) {
		return false
	}
	seen.Add(unsafe.Pointer(fn))
	recvParam := fn.Params[0]
	_ = recvParam

	ls := ssaBySSA{}
	_ = ls
	localStore := &ls
	_ = localStore
	for _, block := range fn.Blocks {
		_ = block
		for _, instr := range block.Instrs {
			_ = instr
			store := (*SSAStore)(asStore(instr))
			_ = store
			if store == nil {
				continue
			}
			if (*SSAAlloc)(asSSAAlloc(store.Addr)) == nil {
				continue
			}
			localStore.set(store.Addr, store.Val)
		}
	}
	for _, block := range fn.Blocks {
		_ = block
		for _, instr := range block.Instrs {
			_ = instr

			if mu := (*SSAMapUpdate)(asMapUpdate(instr)); mu != nil {
				if !ssaIsNil(mu.Map) && ssaRecvRooted(mu.Map, ssaMake(unsafe.Pointer(recvParam)), localStore) {
					return true
				}
				continue
			}

			if call := (*SSACall)(asCall(instr)); call != nil {
				if ssaCallHasReceiverWrite(call, ssaMake(unsafe.Pointer(recvParam)), localStore, seen, depth) {
					return true
				}
				continue
			}
			store := (*SSAStore)(asStore(instr))
			_ = store
			if store == nil {
				continue
			}
			if (*SSAAlloc)(asSSAAlloc(store.Addr)) != nil {
				continue
			}
			if ssaRecvRooted(store.Addr, ssaMake(unsafe.Pointer(recvParam)), localStore) {
				return true
			}
		}
	}
	return false
}

func ssaCallHasReceiverWrite(call *SSACall, recvParam SSAValue, localStore *ssaBySSA, seen *ptrTab, depth int32) (ok bool) {
	if call == nil || ssaIsNil(recvParam) || int32(len(call.Call.Args)) == 0 {
		return false
	}
	if !ssaRecvRooted(call.Call.Args[0], recvParam, localStore) {
		return false
	}
	callee := (*SSAFunction)(asSSAFunction(call.Call.Value))
	_ = callee
	okF := callee != nil
	_ = okF
	if !okF || callee == nil || callee.Signature == nil || callee.Signature.Recv == nil {
		return false
	}
	if !sameRecvType((recvParam).SSAType(), callee.Params) {
		return false
	}
	return ssaFuncHasReceiverWriteSeen(callee, seen, depth+1)
}

func sameRecvType(recvType types.Type, calleeParams []*SSAParameter) (ok bool) {
	if recvType == nil || int32(len(calleeParams)) == 0 || calleeParams[0] == nil {
		return false
	}
	a := recvType
	_ = a
	if pa := types.AsPointer(types.SafeUnderlying(a)); pa != nil {
		a = pa.Base
	}
	b := func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(calleeParams[0])))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()
	_ = b
	if pb := types.AsPointer(types.SafeUnderlying(b)); pb != nil {
		b = pb.Base
	}

	return types.Identical(a, b)
}

type recvWalkItem struct {
	v     SSAValue
	depth int32
}

func ssaRecvRooted(v SSAValue, recvParam SSAValue, localStore *ssaBySSA) (ok bool) {
	if ssaIsNil(v) {
		return false
	}
	seen := ssaTab{}
	_ = seen
	work := make(recvWalkList, 0, 16)
	_ = work
	work.add(recvWalkItem{v: v, depth: 0})
	for i := int32(0); i < int32(len(work)); i++ {
		x := work[i].v
		_ = x
		depth := work[i].depth + 1
		_ = depth
		if ssaIsNil(x) || depth > 64 || seen.Has(x) {
			continue
		}
		seen.Add(x)
		if x == recvParam {
			return true
		}
		if vv := (*SSAFieldAddr)(asSSAFieldAddr(x)); vv != nil {
			work.add(recvWalkItem{v: vv.X, depth: depth})
		}
		if vv := (*SSAIndexAddr)(asSSAIndexAddr(x)); vv != nil {
			work.add(recvWalkItem{v: vv.X, depth: depth})
		}
		if vv := (*SSASlice)(asSSASlice(x)); vv != nil {
			work.add(recvWalkItem{v: vv.X, depth: depth})
		}
		if vv := (*SSAUnOp)(asSSAUnOp(x)); vv != nil {
			next := vv.X
			_ = next
			if vv.Op == OpMul {
				if sv, has := localStore.get(vv.X); has && !ssaIsNil(sv) {
					next = sv
				}
			}
			work.add(recvWalkItem{v: next, depth: depth})
		}
		if vv := (*SSAMakeInterface)(asSSAMakeInterface(x)); vv != nil {
			work.add(recvWalkItem{v: vv.X, depth: depth})
		}
	}
	return false
}

func (e *irEmitter) noteSovereignMutating(named *types.Named) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).noteSovereignMutating called on nil"))
	}
	if bst != nil && bst.noSovNotes {
		return
	}
	if e.pkg == nil || e.pkg.Pkg == nil {
		return
	}

	if p := []byte(e.pkg.Pkg.Path); !isUserPackagePath([]byte(restrictPath([]byte(p)))) || mxutil.HasPrefix([]byte(p), moxierun.Lit("moxielang.dev/pkg")) {
		return
	}
	if named.Obj == nil || named.Obj.Pkg == nil {
		return
	}

	fnName := []byte(e.curFunc.name)
	_ = fnName
	if isInitFuncName([]byte(fnName)) {

		return
	}
	msg := moxierun.ConcatN([][]byte{moxierun.Lit("note: method "), []byte(named.Obj.Pkg.Name), moxierun.Lit("."), []byte(fnName), moxierun.Lit(" is mutating: its allocations land in the receiver's sovereign arena (they persist until compaction; put scratch in a free helper function), silence with -no-sov-notes\n")})
	_ = msg
	if e.curFunc.pos > 0 && int32(len(cctx.concatSourceMap)) > 0 {
		file, srcLine := concatLineToFile(e.curFunc.pos)
		_ = file
		_ = srcLine
		if int32(len(file)) != 0 {
			msg = moxierun.ConcatN([][]byte{[]byte(file), moxierun.Lit(":"), []byte(simpleItoa(srcLine)), moxierun.Lit(": "), []byte(msg)})
		}
	}
	mxutil.WriteStr(2, msg)
}

func (e *irEmitter) recvEntryName() (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).recvEntryName called on nil"))
	}
	s = []byte(e.operand(ssaMake(unsafe.Pointer(e.curFunc.Params[0]))))
	if e.tailOn && int32(len(e.tailArgNames)) > 0 && int32(len(e.tailArgNames[0])) != 0 {
		s = []byte(e.tailArgNames[0])
	}
	return []byte(s)
}

func (e *irEmitter) emitNilReceiverCheck() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitNilReceiverCheck called on nil"))
	}
	f := e.curFunc
	_ = f
	if f == nil || f.Signature == nil || f.Signature.Recv == nil || int32(len(f.Params)) == 0 {
		return
	}
	ptr := types.AsPointer(types.SafeUnderlying(f.Signature.Recv.Typ))
	_ = ptr
	if ptr == nil {
		return
	}
	if typeDescSize(ptr.Base) == 0 {
		return
	}
	recv := []byte(e.recvEntryName())
	_ = recv
	if int32(len(recv)) == 0 {
		return
	}
	sym := []byte(e.funcSymbol(f))
	_ = sym
	if int32(len(sym)) > 0 && sym[0] == '@' {
		sym = []byte(sym[1:])
	}
	if int32(len(sym)) >= 2 && sym[0] == '"' && sym[int32(len(sym))-1] == '"' {
		sym = []byte(sym[1 : int32(len(sym))-1])
	}
	msg := moxierun.ConcatN([][]byte{moxierun.Lit("nil receiver: "), []byte(sym), moxierun.Lit(" called on nil")})
	_ = msg
	sty := []byte(e.sliceType())
	_ = sty
	idx := e.addStringConst(msg)
	_ = idx
	ipt := []byte(e.intptrType())
	_ = ipt
	slen := []byte(irItoa64(int64(int32(len(msg)))))
	_ = slen
	e.w(moxierun.Lit("  call void @runtime.nilReceiverPanic(ptr "))
	e.w([]byte(recv))
	e.w(moxierun.Lit(", "))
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
	e.declareRuntime(moxierun.Lit("runtime.nilReceiverPanic"), moxierun.Lit("void"), moxierun.Concat(moxierun.Lit("ptr, "), []byte(sty)))
}

func (e *irEmitter) emitArenaPrologue() (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitArenaPrologue called on nil"))
	}

	if e.curFunc.Signature != nil && e.curFunc.Signature.Recv != nil && int32(len(e.curFunc.Params)) > 0 && recvWritesReceiver(e.pkg, e.curFunc) {
		named := e.recvNamedType()
		_ = named
		if named != nil {
			if e.isSovereignNamedType(named) {
				e.noteSovereignMutating(named)
				recvName := []byte(e.recvEntryName())
				_ = recvName

				e.collectTypeDesc(named.Type())
				e.nextReg++
				group := moxierun.Lit("%sov_group")
				_ = group
				group = moxierun.Concat([]byte(group), []byte(irItoa(e.nextReg)))
				e.w(moxierun.Lit("  "))
				e.w(group)
				e.w(moxierun.Lit(" = call ptr @runtime.codecSovereignArena(ptr "))
				e.w([]byte(recvName))
				e.w(moxierun.Lit(", ptr "))
				e.w([]byte(irQuoteName([]byte(e.reflectTypeName(named.Type())))))
				e.w(moxierun.Lit(", ptr null)\n"))
				e.declareRuntime(moxierun.Lit("runtime.codecSovereignArena"), moxierun.Lit("ptr"), moxierun.Lit("ptr, ptr"))
				e.nextReg++
				parentArena := moxierun.Lit("%sov_parent")
				_ = parentArena
				parentArena = moxierun.Concat([]byte(parentArena), []byte(irItoa(e.nextReg)))
				e.w(moxierun.Lit("  "))
				e.w(parentArena)
				e.w(moxierun.Lit(" = call ptr @runtime.CurrentArena(ptr null)\n"))
				e.declareRuntime(moxierun.Lit("runtime.CurrentArena"), moxierun.Lit("ptr"), moxierun.Lit(""))
				e.nextReg++
				dataArena := moxierun.Lit("%sov_data")
				_ = dataArena
				dataArena = moxierun.Concat([]byte(dataArena), []byte(irItoa(e.nextReg)))
				e.w(moxierun.Lit("  "))
				e.w(dataArena)
				e.w(moxierun.Lit(" = call ptr @runtime.sovDataArena(ptr "))
				e.w(group)
				e.w(moxierun.Lit(", ptr null)\n"))
				e.declareRuntime(moxierun.Lit("runtime.sovDataArena"), moxierun.Lit("ptr"), moxierun.Lit("ptr"))
				e.w(moxierun.Lit("  call void @runtime.SovereignRegStable(ptr "))
				e.w(dataArena)
				e.w(moxierun.Lit(", ptr null)\n"))
				e.declareRuntime(moxierun.Lit("runtime.SovereignRegStable"), moxierun.Lit("void"), moxierun.Lit("ptr"))
				e.w(moxierun.Lit("  call void @runtime.codecSovereignEnter(ptr "))
				e.w(group)
				e.w(moxierun.Lit(", ptr null)\n"))
				e.declareRuntime(moxierun.Lit("runtime.codecSovereignEnter"), moxierun.Lit("void"), moxierun.Lit("ptr"))
				e.w(moxierun.Lit("  call void @runtime.SovereignSetArena(ptr "))
				e.w(dataArena)
				e.w(moxierun.Lit(", ptr null)\n"))
				e.declareRuntime(moxierun.Lit("runtime.SovereignSetArena"), moxierun.Lit("void"), moxierun.Lit("ptr"))
				e.sovereignGroupReg = group
				e.parentArenaReg = parentArena
				e.arenaActive = true
				e.arenaBorrowed = true
				e.stableReg = true
				return true
			}
		}
	}
	if e.funcNeedsCodec(e.curFunc) {
		ipt := []byte(e.intptrType())
		_ = ipt
		e.w(moxierun.Lit("  %fn_arena = call ptr @runtime.FnArenaPush("))
		e.w([]byte(ipt))
		e.w(moxierun.Lit(" 65536, ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.FnArenaPush"), moxierun.Lit("ptr"), []byte(ipt))

		if named := e.recvNamedType(); named != nil && e.isSovereignNamedType(named) && !recvWritesReceiver(e.pkg, e.curFunc) {
			recvName := []byte(e.recvEntryName())
			_ = recvName
			e.w(moxierun.Lit("  call void @runtime.codecRegStable(ptr "))
			e.w([]byte(recvName))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.codecRegStable"), moxierun.Lit("void"), moxierun.Lit("ptr"))
			e.stableReg = true
		}
		e.arenaActive = true
	}

	if (moxierun.BytesEqual([]byte(e.curFunc.name), moxierun.Lit("__varinit")) || isInitFuncName([]byte(e.curFunc.name))) && ssaFuncStoresGlobal(e.curFunc) {
		e.nextReg++
		e.initArenaNum = e.nextReg
		e.w(moxierun.Lit("  %init_arena"))
		e.w([]byte(irItoa(e.initArenaNum)))
		e.w(moxierun.Lit(" = call ptr @runtime.CurrentArena(ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.CurrentArena"), moxierun.Lit("ptr"), moxierun.Lit(""))
		e.nextReg++
		rootNum := e.nextReg
		_ = rootNum
		e.w(moxierun.Lit("  %init_root"))
		e.w([]byte(irItoa(rootNum)))
		e.w(moxierun.Lit(" = call ptr @runtime.RootArena(ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.RootArena"), moxierun.Lit("ptr"), moxierun.Lit(""))
		e.w(moxierun.Lit("  call void @runtime.SetCurrentArena(ptr %init_root"))
		e.w([]byte(irItoa(rootNum)))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.SetCurrentArena"), moxierun.Lit("void"), moxierun.Lit("ptr"))
	}
	return e.arenaActive
}

func ssaFuncStoresGlobal(f *SSAFunction) (ok bool) {
	if f == nil || f.Blocks == nil {
		return false
	}
	for _, b := range f.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			if st := (*SSAStore)(asStore(instr)); st != nil && int32(len(ssaGlobalRoot(st.Addr, 0))) != 0 {
				return true
			}
		}
	}
	return false
}

func (e *irEmitter) emitSovereignCleanup() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitSovereignCleanup called on nil"))
	}
	e.w(moxierun.Lit("  call void @runtime.codecSovereignEndCall(ptr "))
	e.w([]byte(e.sovereignGroupReg))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecSovereignEndCall"), moxierun.Lit("void"), moxierun.Lit("ptr"))
	e.w(moxierun.Lit("  call void @runtime.SovereignRegRestore(ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.SovereignRegRestore"), moxierun.Lit("void"), moxierun.Lit(""))
	e.w(moxierun.Lit("  call void @runtime.SovereignRestoreArena(ptr "))
	e.w([]byte(e.parentArenaReg))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.SovereignRestoreArena"), moxierun.Lit("void"), moxierun.Lit("ptr"))
}

func (e *irEmitter) emitArenaExit() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitArenaExit called on nil"))
	}
	if !e.arenaActive {
		return
	}
	if e.arenaBorrowed {
		e.emitSovereignCleanup()
		return
	}
	if e.stableReg {
		e.w(moxierun.Lit("  call void @runtime.SovereignRegRestore(ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.SovereignRegRestore"), moxierun.Lit("void"), moxierun.Lit(""))
	}
	e.w(moxierun.Lit("  call void @runtime.FnArenaPopFree(ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.FnArenaPopFree"), moxierun.Lit("void"), moxierun.Lit(""))
}

func (e *irEmitter) emitSovereignEpilogue(llvmType []byte, val []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitSovereignEpilogue called on nil"))
	}
	if moxierun.BytesEqual([]byte(llvmType), moxierun.Lit("void")) || e.curFunc.Signature.Results == nil || int32(e.curFunc.Signature.Results.Len()) == 0 {
		e.emitSovereignCleanup()
		e.w(moxierun.Lit("  ret void\n"))
		return
	}

	e.w(moxierun.Lit("  call void @runtime.codecSovereignEndCall(ptr "))
	e.w([]byte(e.sovereignGroupReg))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecSovereignEndCall"), moxierun.Lit("void"), moxierun.Lit("ptr"))
	needsCodec := false
	_ = needsCodec
	sig := e.curFunc.Signature
	_ = sig
	if sig != nil && sig.Results != nil {
		for i := int32(0); i < int32(sig.Results.Len()); i++ {
			if typeNeedsCodec(sig.Results.At(i).Typ) {
				needsCodec = true
				break
			}
		}
	}
	if !needsCodec {
		e.w(moxierun.Lit("  call void @runtime.SovereignRegRestore(ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.SovereignRegRestore"), moxierun.Lit("void"), moxierun.Lit(""))
		e.w(moxierun.Lit("  call void @runtime.SovereignRestoreArena(ptr "))
		e.w([]byte(e.parentArenaReg))
		e.w(moxierun.Lit(", ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.SovereignRestoreArena"), moxierun.Lit("void"), moxierun.Lit("ptr"))
		e.w(moxierun.Lit("  ret "))
		e.w([]byte(llvmType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(val))
		e.w(moxierun.Lit("\n"))
		return
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	st := []byte(e.sliceType())
	_ = st

	codecBufType := moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(st), moxierun.Lit(", i32}")})
	_ = codecBufType

	e.nextReg++
	cb := moxierun.Lit("%cb")
	_ = cb
	cb = moxierun.Concat([]byte(cb), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cb)
	e.w(moxierun.Lit(" = alloca "))
	e.w(codecBufType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(codecBufType)
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(cb)
	e.w(moxierun.Lit("\n"))
	e.nextReg++
	ss := moxierun.Lit("%ss")
	_ = ss
	ss = moxierun.Concat([]byte(ss), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(ss)
	e.w(moxierun.Lit(" = alloca [64 x ptr]\n"))
	e.w(moxierun.Lit("  store [64 x ptr] zeroinitializer, ptr "))
	e.w(ss)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  call void @runtime.codecBufInit(ptr "))
	e.w(cb)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecBufInit"), moxierun.Lit("void"), moxierun.Lit("ptr"))
	e.w(moxierun.Lit("  call void @runtime.codecSeenInit(ptr "))
	e.w(ss)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecSeenInit"), moxierun.Lit("void"), moxierun.Lit("ptr"))

	e.w(moxierun.Lit("  call void @runtime.codecSetRetTransient(i1 true, ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecSetRetTransient"), moxierun.Lit("void"), moxierun.Lit("i1"))
	for i := int32(0); i < int32(e.curFunc.Signature.Results.Len()); i++ {
		rt := e.curFunc.Signature.Results.At(i).Typ
		_ = rt
		if !typeNeedsCodec(rt) {
			continue
		}
		var rootReg []byte
		_ = rootReg
		if e.curFunc.Signature.Results.Len() == 1 {
			rootReg = []byte(val)
		} else {
			e.nextReg++
			rootReg = moxierun.Lit("%cext")
			rootReg = moxierun.Concat([]byte(rootReg), []byte(irItoa(e.nextReg)))
			e.w(moxierun.Lit("  "))
			e.w([]byte(rootReg))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(llvmType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", "))
			e.w([]byte(irItoa(i)))
			e.w(moxierun.Lit("\n"))
		}
		e.emitCodecEncode([]byte(rootReg), rt, cb, ss)
	}
	e.w(moxierun.Lit("  call void @runtime.codecSetRetTransient(i1 false, ptr null)\n"))

	e.nextReg++
	cl := moxierun.Lit("%cbl")
	_ = cl
	cl = moxierun.Concat([]byte(cl), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cl)
	e.w(moxierun.Lit(" = load "))
	e.w(codecBufType)
	e.w(moxierun.Lit(", ptr "))
	e.w(cb)
	e.w(moxierun.Lit("\n"))
	e.nextReg++
	sd := moxierun.Lit("%csd")
	_ = sd
	sd = moxierun.Concat([]byte(sd), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(sd)
	e.w(moxierun.Lit(" = extractvalue "))
	e.w(codecBufType)
	e.w(moxierun.Lit(" "))
	e.w(cl)
	e.w(moxierun.Lit(", 0\n"))
	e.nextReg++
	sp := moxierun.Lit("%csp")
	_ = sp
	sp = moxierun.Concat([]byte(sp), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(sp)
	e.w(moxierun.Lit(" = extractvalue "))
	e.w([]byte(st))
	e.w(moxierun.Lit(" "))
	e.w(sd)
	e.w(moxierun.Lit(", 1\n"))

	e.w(moxierun.Lit("  call void @runtime.SovereignRestoreArena(ptr "))
	e.w([]byte(e.parentArenaReg))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.SovereignRestoreArena"), moxierun.Lit("void"), moxierun.Lit("ptr"))
	e.w(moxierun.Lit("  call void @runtime.SovereignRegRestore(ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.SovereignRegRestore"), moxierun.Lit("void"), moxierun.Lit(""))
	e.nextReg++
	cb2 := moxierun.Lit("%dcb")
	_ = cb2
	cb2 = moxierun.Concat([]byte(cb2), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cb2)
	e.w(moxierun.Lit(" = alloca "))
	e.w(codecBufType)
	e.w(moxierun.Lit("\n"))

	e.nextReg++
	cd := moxierun.Lit("%dcd")
	_ = cd
	cd = moxierun.Concat([]byte(cd), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cd)
	e.w(moxierun.Lit(" = extractvalue "))
	e.w([]byte(st))
	e.w(moxierun.Lit(" "))
	e.w(sd)
	e.w(moxierun.Lit(", 0\n"))
	e.nextReg++
	cdp := moxierun.Lit("%dcp")
	_ = cdp
	cdp = moxierun.Concat([]byte(cdp), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cdp)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(st))
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(cd)
	e.w(moxierun.Lit(", 0\n"))
	e.nextReg++
	cf := moxierun.Lit("%dcf")
	_ = cf
	cf = moxierun.Concat([]byte(cf), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cf)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(st))
	e.w(moxierun.Lit(" "))
	e.w(cdp)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(sp)
	e.w(moxierun.Lit(", 1\n"))
	e.nextReg++
	cg := moxierun.Lit("%dcg")
	_ = cg
	cg = moxierun.Concat([]byte(cg), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cg)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(st))
	e.w(moxierun.Lit(" "))
	e.w(cf)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(sp)
	e.w(moxierun.Lit(", 2\n"))
	e.nextReg++
	cl2 := moxierun.Lit("%dbl")
	_ = cl2
	cl2 = moxierun.Concat([]byte(cl2), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cl2)
	e.w(moxierun.Lit(" = load "))
	e.w(codecBufType)
	e.w(moxierun.Lit(", ptr "))
	e.w(cb2)
	e.w(moxierun.Lit("\n"))
	e.nextReg++
	ci := moxierun.Lit("%dci")
	_ = ci
	ci = moxierun.Concat([]byte(ci), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(ci)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(codecBufType)
	e.w(moxierun.Lit(" "))
	e.w(cl2)
	e.w(moxierun.Lit(", "))
	e.w([]byte(st))
	e.w(moxierun.Lit(" "))
	e.w(cg)
	e.w(moxierun.Lit(", 0\n"))
	e.nextReg++
	cj := moxierun.Lit("%dcj")
	_ = cj
	cj = moxierun.Concat([]byte(cj), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cj)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(codecBufType)
	e.w(moxierun.Lit(" "))
	e.w(ci)
	e.w(moxierun.Lit(", i32 0, 1\n"))
	e.w(moxierun.Lit("  store "))
	e.w(codecBufType)
	e.w(moxierun.Lit(" "))
	e.w(cj)
	e.w(moxierun.Lit(", ptr "))
	e.w(cb2)
	e.w(moxierun.Lit("\n"))
	e.nextReg++
	ds := moxierun.Lit("%cds")
	_ = ds
	ds = moxierun.Concat([]byte(ds), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(ds)
	e.w(moxierun.Lit(" = alloca [64 x ptr]\n"))
	e.w(moxierun.Lit("  call void @runtime.codecDecodeSeenInit(ptr "))
	e.w(ds)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecDecodeSeenInit"), moxierun.Lit("void"), moxierun.Lit("ptr"))
	cur := []byte(val)
	_ = cur
	for i := int32(0); i < int32(e.curFunc.Signature.Results.Len()); i++ {
		rt := e.curFunc.Signature.Results.At(i).Typ
		_ = rt
		if !typeNeedsCodec(rt) {
			continue
		}
		var fixReg []byte
		_ = fixReg
		if e.curFunc.Signature.Results.Len() == 1 {
			fixReg = []byte(val)
		} else {
			e.nextReg++
			fixReg = moxierun.Lit("%cdext")
			fixReg = moxierun.Concat([]byte(fixReg), []byte(irItoa(e.nextReg)))
			e.w(moxierun.Lit("  "))
			e.w([]byte(fixReg))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(llvmType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(cur))
			e.w(moxierun.Lit(", "))
			e.w([]byte(irItoa(i)))
			e.w(moxierun.Lit("\n"))
		}
		newReg := []byte(e.emitCodecDecode([]byte(fixReg), rt, cb2, ds))
		_ = newReg
		if e.curFunc.Signature.Results.Len() == 1 {
			cur = []byte(newReg)
		} else if !moxierun.BytesEqual([]byte(newReg), []byte(fixReg)) {
			e.nextReg++
			ins := moxierun.Lit("%cdins")
			_ = ins
			ins = moxierun.Concat([]byte(ins), []byte(irItoa(e.nextReg)))
			e.w(moxierun.Lit("  "))
			e.w(ins)
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(llvmType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(cur))
			e.w(moxierun.Lit(", "))
			e.w([]byte(e.llvmType(rt)))
			e.w(moxierun.Lit(" "))
			e.w([]byte(newReg))
			e.w(moxierun.Lit(", "))
			e.w([]byte(irItoa(i)))
			e.w(moxierun.Lit("\n"))
			cur = ins
		}
	}
	e.w(moxierun.Lit("  ret "))
	e.w([]byte(llvmType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(cur))
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) emitRetWithCodec(llvmType []byte, val []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitRetWithCodec called on nil"))
	}
	if !e.arenaActive {
		if moxierun.BytesEqual([]byte(llvmType), moxierun.Lit("void")) {
			e.w(moxierun.Lit("  ret void\n"))
		} else {
			e.w(moxierun.Lit("  ret "))
			e.w([]byte(llvmType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit("\n"))
		}
		return
	}
	if e.arenaBorrowed {
		e.emitSovereignEpilogue([]byte(llvmType), []byte(val))
		return
	}
	needsCodec := false
	_ = needsCodec
	if !moxierun.BytesEqual([]byte(val), moxierun.Lit("zeroinitializer")) && !moxierun.BytesEqual([]byte(llvmType), moxierun.Lit("void")) {
		sig := e.curFunc.Signature
		_ = sig
		if sig != nil && sig.Results != nil {
			for i := int32(0); i < int32(sig.Results.Len()); i++ {
				if typeNeedsCodec(sig.Results.At(i).Typ) {
					needsCodec = true
					break
				}
			}
		}
	}
	if !needsCodec {
		if e.stableReg {
			e.w(moxierun.Lit("  call void @runtime.SovereignRegRestore(ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.SovereignRegRestore"), moxierun.Lit("void"), moxierun.Lit(""))
		}
		e.w(moxierun.Lit("  call void @runtime.FnArenaPopFree(ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.FnArenaPopFree"), moxierun.Lit("void"), moxierun.Lit(""))
		if moxierun.BytesEqual([]byte(llvmType), moxierun.Lit("void")) {
			e.w(moxierun.Lit("  ret void\n"))
		} else {
			e.w(moxierun.Lit("  ret "))
			e.w([]byte(llvmType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit("\n"))
		}
		return
	}

	if e.curFunc.Signature != nil && e.curFunc.Signature.Results != nil && e.curFunc.Signature.Results.Len() == 1 {
		rt := e.curFunc.Signature.Results.At(0).Typ
		_ = rt
		if typeNeedsCodec(rt) {
			elt := []byte(e.llvmType(rt))
			_ = elt
			e.nextReg++
			hold := moxierun.Lit("%ffh")
			_ = hold
			hold = moxierun.Concat([]byte(hold), []byte(irItoa(e.nextReg)))
			e.w(moxierun.Lit("  "))
			e.w(hold)
			e.w(moxierun.Lit(" = alloca "))
			e.w([]byte(elt))
			e.w(moxierun.Lit("\n"))
			e.w(moxierun.Lit("  store "))
			e.w([]byte(elt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", ptr "))
			e.w(hold)
			e.w(moxierun.Lit("\n"))
			e.collectTypeDesc(rt)
			tn := []byte(e.reflectTypeName(rt))
			_ = tn
			e.nextReg++
			ff := moxierun.Lit("%ffr")
			_ = ff
			ff = moxierun.Concat([]byte(ff), []byte(irItoa(e.nextReg)))
			e.w(moxierun.Lit("  "))
			e.w(ff)
			e.w(moxierun.Lit(" = call i1 @runtime.codecRetStable(ptr "))
			e.w(hold)
			e.w(moxierun.Lit(", ptr "))
			e.w([]byte(irQuoteName([]byte(tn))))
			e.w(moxierun.Lit(", ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.codecRetStable"), moxierun.Lit("i1"), moxierun.Lit("ptr, ptr"))
			ffid := []byte(irItoa(e.nextReg))
			_ = ffid
			fastLbl := moxierun.Concat(moxierun.Lit("ff.fast"), []byte(ffid))
			_ = fastLbl
			slowLbl := moxierun.Concat(moxierun.Lit("ff.slow"), []byte(ffid))
			_ = slowLbl
			e.w(moxierun.Lit("  br i1 "))
			e.w(ff)
			e.w(moxierun.Lit(", label %"))
			e.w(fastLbl)
			e.w(moxierun.Lit(", label %"))
			e.w(slowLbl)
			e.w(moxierun.Lit("\n"))
			e.w(fastLbl)
			e.w(moxierun.Lit(":\n"))
			if e.stableReg {
				e.w(moxierun.Lit("  call void @runtime.SovereignRegRestore(ptr null)\n"))
				e.declareRuntime(moxierun.Lit("runtime.SovereignRegRestore"), moxierun.Lit("void"), moxierun.Lit(""))
			}
			e.w(moxierun.Lit("  call void @runtime.FnArenaPopFree(ptr null)\n"))
			e.declareRuntime(moxierun.Lit("runtime.FnArenaPopFree"), moxierun.Lit("void"), moxierun.Lit(""))
			e.w(moxierun.Lit("  ret "))
			e.w([]byte(llvmType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit("\n"))
			e.w(slowLbl)
			e.w(moxierun.Lit(":\n"))
		}
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	st := []byte(e.sliceType())
	_ = st

	codecBufType := moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(st), moxierun.Lit(", i32}")})
	_ = codecBufType

	e.nextReg++
	cb := moxierun.Lit("%cb")
	_ = cb
	cb = moxierun.Concat([]byte(cb), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cb)
	e.w(moxierun.Lit(" = alloca "))
	e.w(codecBufType)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w(codecBufType)
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(cb)
	e.w(moxierun.Lit("\n"))
	e.nextReg++
	ss := moxierun.Lit("%ss")
	_ = ss
	ss = moxierun.Concat([]byte(ss), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(ss)
	e.w(moxierun.Lit(" = alloca [64 x ptr]\n"))
	e.w(moxierun.Lit("  store [64 x ptr] zeroinitializer, ptr "))
	e.w(ss)
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  call void @runtime.codecBufInit(ptr "))
	e.w(cb)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecBufInit"), moxierun.Lit("void"), moxierun.Lit("ptr"))
	e.w(moxierun.Lit("  call void @runtime.codecSeenInit(ptr "))
	e.w(ss)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecSeenInit"), moxierun.Lit("void"), moxierun.Lit("ptr"))

	e.w(moxierun.Lit("  call void @runtime.codecSetRetTransient(i1 true, ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecSetRetTransient"), moxierun.Lit("void"), moxierun.Lit("i1"))
	for i := int32(0); i < int32(e.curFunc.Signature.Results.Len()); i++ {
		rt := e.curFunc.Signature.Results.At(i).Typ
		_ = rt
		if !typeNeedsCodec(rt) {
			continue
		}
		var rootReg []byte
		_ = rootReg
		if e.curFunc.Signature.Results.Len() == 1 {
			rootReg = []byte(val)
		} else {
			e.nextReg++
			rootReg = moxierun.Lit("%cext")
			rootReg = moxierun.Concat([]byte(rootReg), []byte(irItoa(e.nextReg)))
			e.w(moxierun.Lit("  "))
			e.w([]byte(rootReg))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(llvmType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(val))
			e.w(moxierun.Lit(", "))
			e.w([]byte(irItoa(i)))
			e.w(moxierun.Lit("\n"))
		}
		e.emitCodecEncode([]byte(rootReg), rt, cb, ss)
	}
	e.w(moxierun.Lit("  call void @runtime.codecSetRetTransient(i1 false, ptr null)\n"))

	e.nextReg++
	cl := moxierun.Lit("%cbl")
	_ = cl
	cl = moxierun.Concat([]byte(cl), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cl)
	e.w(moxierun.Lit(" = load "))
	e.w(codecBufType)
	e.w(moxierun.Lit(", ptr "))
	e.w(cb)
	e.w(moxierun.Lit("\n"))
	e.nextReg++
	sd := moxierun.Lit("%csd")
	_ = sd
	sd = moxierun.Concat([]byte(sd), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(sd)
	e.w(moxierun.Lit(" = extractvalue "))
	e.w(codecBufType)
	e.w(moxierun.Lit(" "))
	e.w(cl)
	e.w(moxierun.Lit(", 0\n"))
	e.nextReg++
	sp := moxierun.Lit("%csp")
	_ = sp
	sp = moxierun.Concat([]byte(sp), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(sp)
	e.w(moxierun.Lit(" = extractvalue "))
	e.w([]byte(st))
	e.w(moxierun.Lit(" "))
	e.w(sd)
	e.w(moxierun.Lit(", 1\n"))

	e.nextReg++
	fn := moxierun.Lit("%cfn")
	_ = fn
	fn = moxierun.Concat([]byte(fn), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(fn)
	e.w(moxierun.Lit(" = call ptr @runtime.FnArenaPop(ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.FnArenaPop"), moxierun.Lit("ptr"), moxierun.Lit(""))

	e.nextReg++
	cb2 := moxierun.Lit("%dcb")
	_ = cb2
	cb2 = moxierun.Concat([]byte(cb2), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cb2)
	e.w(moxierun.Lit(" = alloca "))
	e.w(codecBufType)
	e.w(moxierun.Lit("\n"))

	e.nextReg++
	cd := moxierun.Lit("%dcd")
	_ = cd
	cd = moxierun.Concat([]byte(cd), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cd)
	e.w(moxierun.Lit(" = extractvalue "))
	e.w([]byte(st))
	e.w(moxierun.Lit(" "))
	e.w(sd)
	e.w(moxierun.Lit(", 0\n"))
	e.nextReg++
	cdp := moxierun.Lit("%dcp")
	_ = cdp
	cdp = moxierun.Concat([]byte(cdp), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cdp)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(st))
	e.w(moxierun.Lit(" zeroinitializer, ptr "))
	e.w(cd)
	e.w(moxierun.Lit(", 0\n"))
	e.nextReg++
	cf := moxierun.Lit("%dcf")
	_ = cf
	cf = moxierun.Concat([]byte(cf), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cf)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(st))
	e.w(moxierun.Lit(" "))
	e.w(cdp)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(sp)
	e.w(moxierun.Lit(", 1\n"))
	e.nextReg++
	cg := moxierun.Lit("%dcg")
	_ = cg
	cg = moxierun.Concat([]byte(cg), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cg)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w([]byte(st))
	e.w(moxierun.Lit(" "))
	e.w(cf)
	e.w(moxierun.Lit(", "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w(sp)
	e.w(moxierun.Lit(", 2\n"))
	e.nextReg++
	cl2 := moxierun.Lit("%dbl")
	_ = cl2
	cl2 = moxierun.Concat([]byte(cl2), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cl2)
	e.w(moxierun.Lit(" = load "))
	e.w(codecBufType)
	e.w(moxierun.Lit(", ptr "))
	e.w(cb2)
	e.w(moxierun.Lit("\n"))
	e.nextReg++
	ci := moxierun.Lit("%dci")
	_ = ci
	ci = moxierun.Concat([]byte(ci), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(ci)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(codecBufType)
	e.w(moxierun.Lit(" "))
	e.w(cl2)
	e.w(moxierun.Lit(", "))
	e.w([]byte(st))
	e.w(moxierun.Lit(" "))
	e.w(cg)
	e.w(moxierun.Lit(", 0\n"))
	e.nextReg++
	cj := moxierun.Lit("%dcj")
	_ = cj
	cj = moxierun.Concat([]byte(cj), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(cj)
	e.w(moxierun.Lit(" = insertvalue "))
	e.w(codecBufType)
	e.w(moxierun.Lit(" "))
	e.w(ci)
	e.w(moxierun.Lit(", i32 0, 1\n"))
	e.w(moxierun.Lit("  store "))
	e.w(codecBufType)
	e.w(moxierun.Lit(" "))
	e.w(cj)
	e.w(moxierun.Lit(", ptr "))
	e.w(cb2)
	e.w(moxierun.Lit("\n"))
	e.nextReg++
	ds := moxierun.Lit("%cds")
	_ = ds
	ds = moxierun.Concat([]byte(ds), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(ds)
	e.w(moxierun.Lit(" = alloca [64 x ptr]\n"))
	e.w(moxierun.Lit("  call void @runtime.codecDecodeSeenInit(ptr "))
	e.w(ds)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecDecodeSeenInit"), moxierun.Lit("void"), moxierun.Lit("ptr"))
	cur := []byte(val)
	_ = cur
	for i := int32(0); i < int32(e.curFunc.Signature.Results.Len()); i++ {
		rt := e.curFunc.Signature.Results.At(i).Typ
		_ = rt
		if !typeNeedsCodec(rt) {
			continue
		}
		var fixReg []byte
		_ = fixReg
		if e.curFunc.Signature.Results.Len() == 1 {
			fixReg = []byte(val)
		} else {
			e.nextReg++
			fixReg = moxierun.Lit("%cdext")
			fixReg = moxierun.Concat([]byte(fixReg), []byte(irItoa(e.nextReg)))
			e.w(moxierun.Lit("  "))
			e.w([]byte(fixReg))
			e.w(moxierun.Lit(" = extractvalue "))
			e.w([]byte(llvmType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(cur))
			e.w(moxierun.Lit(", "))
			e.w([]byte(irItoa(i)))
			e.w(moxierun.Lit("\n"))
		}
		newReg := []byte(e.emitCodecDecode([]byte(fixReg), rt, cb2, ds))
		_ = newReg
		if e.curFunc.Signature.Results.Len() == 1 {
			cur = []byte(newReg)
		} else if !moxierun.BytesEqual([]byte(newReg), []byte(fixReg)) {
			elt := []byte(e.llvmType(rt))
			_ = elt
			e.nextReg++
			ins := moxierun.Lit("%cdins")
			_ = ins
			ins = moxierun.Concat([]byte(ins), []byte(irItoa(e.nextReg)))
			e.w(moxierun.Lit("  "))
			e.w(ins)
			e.w(moxierun.Lit(" = insertvalue "))
			e.w([]byte(llvmType))
			e.w(moxierun.Lit(" "))
			e.w([]byte(cur))
			e.w(moxierun.Lit(", "))
			e.w([]byte(elt))
			e.w(moxierun.Lit(" "))
			e.w([]byte(newReg))
			e.w(moxierun.Lit(", "))
			e.w([]byte(irItoa(i)))
			e.w(moxierun.Lit("\n"))
			cur = ins
		}
	}

	esc := []byte(e.nextReg2(moxierun.Lit("cesc")))
	_ = esc
	e.w(moxierun.Lit("  "))
	e.w([]byte(esc))
	e.w(moxierun.Lit(" = call i1 @runtime.codecEscapeOccurred(ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecEscapeOccurred"), moxierun.Lit("i1"), moxierun.Lit(""))
	escCmp := []byte(e.nextReg2(moxierun.Lit("cesccmp")))
	_ = escCmp
	e.w(moxierun.Lit("  "))
	e.w([]byte(escCmp))
	e.w(moxierun.Lit(" = icmp eq i1 "))
	e.w([]byte(esc))
	e.w(moxierun.Lit(", false\n"))
	id := []byte(irItoa(e.nextReg))
	_ = id
	relLbl := moxierun.Concat(moxierun.Lit("rel.release"), []byte(id))
	_ = relLbl
	leakLbl := moxierun.Concat(moxierun.Lit("rel.leak"), []byte(id))
	_ = leakLbl
	joinLbl := moxierun.Concat(moxierun.Lit("rel.join"), []byte(id))
	_ = joinLbl
	e.w(moxierun.Lit("  br i1 "))
	e.w([]byte(escCmp))
	e.w(moxierun.Lit(", label %"))
	e.w(relLbl)
	e.w(moxierun.Lit(", label %"))
	e.w(leakLbl)
	e.w(moxierun.Lit("\n"))
	e.w(relLbl)
	e.w(moxierun.Lit(":\n"))
	e.w(moxierun.Lit("  call void @runtime.ArenaRelease(ptr "))
	e.w(fn)
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.ArenaRelease"), moxierun.Lit("void"), moxierun.Lit("ptr"))
	e.w(moxierun.Lit("  br label %"))
	e.w(joinLbl)
	e.w(moxierun.Lit("\n"))
	e.w(leakLbl)
	e.w(moxierun.Lit(":\n"))
	e.w(moxierun.Lit("  br label %"))
	e.w(joinLbl)
	e.w(moxierun.Lit("\n"))
	e.w(joinLbl)
	e.w(moxierun.Lit(":\n"))
	if e.stableReg {
		e.w(moxierun.Lit("  call void @runtime.SovereignRegRestore(ptr null)\n"))
		e.declareRuntime(moxierun.Lit("runtime.SovereignRegRestore"), moxierun.Lit("void"), moxierun.Lit(""))
	}
	e.w(moxierun.Lit("  ret "))
	e.w([]byte(llvmType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(cur))
	e.w(moxierun.Lit("\n"))
}

func (e *irEmitter) collectAllTypeDescs(t types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).collectAllTypeDescs called on nil"))
	}
	if t == nil {
		return
	}
	u := types.SafeUnderlying(t)
	_ = u
	if u == nil {
		return
	}
	tail := []byte(e.typeDescName(t))
	_ = tail
	if _, ok := e.pendTypeDescs.get([]byte(tail)); ok {
		return
	}
	e.pendTypeDescs.set([]byte(tail), t)
	if tt := types.AsPointer(u); tt != nil {
		e.collectAllTypeDescs(tt.Base)
	}
	if tt := types.AsSlice(u); tt != nil {
		e.collectAllTypeDescs(tt.Elem)
	}
	if tt := types.AsTCMap(u); tt != nil {
		e.collectAllTypeDescs(tt.Key)
		e.collectAllTypeDescs(tt.Elem)
	}
	if tt := types.AsTCChan(u); tt != nil {
		e.collectAllTypeDescs(tt.Elem)
	}
	if tt := types.AsTCStruct(u); tt != nil {
		for i := int32(0); i < tt.NumFields(); i++ {
			e.collectAllTypeDescs(tt.Field(i).Typ)
		}
	}
	if tt := types.AsTCInterface(u); tt != nil {
	}
}

func (e *irEmitter) emitCodecEncode(reg []byte, t types.Type, cb []byte, ss []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitCodecEncode called on nil"))
	}
	if t == nil || !typeNeedsCodec(t) {
		return
	}
	lt := []byte(e.llvmType(t))
	_ = lt
	e.nextReg++
	tmp := moxierun.Lit("%cet")
	_ = tmp
	tmp = moxierun.Concat([]byte(tmp), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(tmp)
	e.w(moxierun.Lit(" = alloca "))
	e.w([]byte(lt))
	e.w(moxierun.Lit("\n"))
	e.w(moxierun.Lit("  store "))
	e.w([]byte(lt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(reg))
	e.w(moxierun.Lit(", ptr "))
	e.w(tmp)
	e.w(moxierun.Lit("\n"))
	e.collectTypeDesc(t)
	tn := []byte(e.reflectTypeName(t))
	_ = tn
	e.w(moxierun.Lit("  call void @runtime.codecEncodeValue(ptr "))
	e.w([]byte(cb))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(ss))
	e.w(moxierun.Lit(", ptr "))
	e.w(tmp)
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(irQuoteName([]byte(tn))))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecEncodeValue"), moxierun.Lit("void"), moxierun.Lit("ptr, ptr, ptr, ptr"))
}

func (e *irEmitter) emitCodecDecode(reg []byte, t types.Type, cb []byte, ds []byte) (newReg []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitCodecDecode called on nil"))
	}
	if t == nil || !typeNeedsCodec(t) {
		return []byte(reg)
	}
	lt := []byte(e.llvmType(t))
	_ = lt
	tn := []byte(e.reflectTypeName(t))
	_ = tn
	e.nextReg++
	dec := moxierun.Lit("%cdv")
	_ = dec
	dec = moxierun.Concat([]byte(dec), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(dec)
	e.w(moxierun.Lit(" = call ptr @runtime.codecDecodeValue(ptr "))
	e.w([]byte(cb))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(ds))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(irQuoteName([]byte(tn))))
	e.w(moxierun.Lit(", ptr null)\n"))
	e.declareRuntime(moxierun.Lit("runtime.codecDecodeValue"), moxierun.Lit("ptr"), moxierun.Lit("ptr, ptr, ptr"))
	e.nextReg++
	res := moxierun.Lit("%cdl")
	_ = res
	res = moxierun.Concat([]byte(res), []byte(irItoa(e.nextReg)))
	e.w(moxierun.Lit("  "))
	e.w(res)
	e.w(moxierun.Lit(" = load "))
	e.w([]byte(lt))
	e.w(moxierun.Lit(", ptr "))
	e.w(dec)
	e.w(moxierun.Lit("\n"))
	return []byte(res)
}

func isStringLike(t types.Type) (ok bool) {
	if t == nil {
		return false
	}
	if b := types.AsBasic(t); b != nil {
		return b.Kind == types.TCString || b.Kind == types.UntypedString
	}
	return false
}

//mxtogo:generated stringer
func (v recvWalkItem) String() string {
	return string(moxierun.Render(v))
}
