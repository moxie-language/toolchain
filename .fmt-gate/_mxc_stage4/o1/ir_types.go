package main

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"

	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/types"
)

func namedTParams(n *types.Named) (tparams []*types.TypeParam) {
	if n == nil {
		return nil
	}
	if int32(len(n.TParams)) > 0 {
		return n.TParams
	}
	if n.Obj != nil {
		if base := types.AsNamed(n.Obj.Typ); base != nil && (base != nil && base != n && int32(len(base.TParams)) > 0) {
			return base.TParams
		}
	}
	return n.TParams
}

func (e *irEmitter) dataLayout() (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).dataLayout called on nil"))
	}
	if int32(len(e.triple)) >= 6 && moxierun.BytesEqual([]byte(e.triple[:6]), moxierun.Lit("x86_64")) {
		return moxierun.Lit("e-m:e-p270:32:32-p271:32:32-p272:64:64-i64:64-i128:128-f80:128-n8:16:32:64-S128")
	}
	if int32(len(e.triple)) >= 7 && moxierun.BytesEqual([]byte(e.triple[:7]), moxierun.Lit("aarch64")) {
		return moxierun.Lit("e-m:e-i8:8:32-i16:16:32-i64:64-i128:128-n32:64-S128")
	}
	if int32(len(e.triple)) >= 6 && moxierun.BytesEqual([]byte(e.triple[:6]), moxierun.Lit("wasm32")) {
		return moxierun.Lit("e-m:e-p:32:32-p10:8:8-p20:8:8-i64:64-n32:64-S128-ni:1:10:20")
	}
	if int32(len(e.triple)) >= 3 && moxierun.BytesEqual([]byte(e.triple[:3]), moxierun.Lit("arm")) {
		return moxierun.Lit("e-m:e-p:32:32-Fi8-i64:64-v128:64:128-a:0:32-n32-S64")
	}
	return moxierun.Lit("")
}

func (e *irEmitter) resolvedType(v SSAValue, fallback []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).resolvedType called on nil"))
	}
	if (*SSAIndexAddr)(asSSAIndexAddr(v)) == nil {
		if at, ok := e.allocTypes.get(v); ok {
			return []byte(at)
		}
	}
	if n, ok := e.valName.get(v); ok {
		if rt, ok2 := e.regTypes.get2([]byte(n)); ok2 {
			return []byte(rt)
		}
	}
	op := []byte(e.operandNoSideEffect(v))
	_ = op
	if int32(len(op)) > 0 && op[0] == '%' {
		if rt, ok := e.regTypes.get2([]byte(op)); ok {
			return []byte(rt)
		}
	}

	if !ssaIsNil(v) && (v).SSAType() != nil {
		lt := []byte(e.llvmType((v).SSAType()))
		_ = lt
		if int32(len(lt)) != 0 && !moxierun.BytesEqual([]byte(lt), moxierun.Lit("void")) {
			return []byte(lt)
		}
	}
	return []byte(fallback)
}

func errNameState() (out []byte) {
	if types.Universe == nil {
		return moxierun.Lit("no-universe")
	}
	_, o := types.Universe.LookupParent(moxierun.Lit("error"))
	_ = o
	if o == nil {
		return moxierun.Lit("absent")
	}
	tn := types.AsTypeName(o)
	_ = tn
	if tn == nil {
		return moxierun.Lit("not-a-typename")
	}
	if tn.Typ == nil {
		return moxierun.Lit("typename-with-nil-type")
	}
	return []byte(types.TypeString(tn.Typ))
}

func emitTail(e *irEmitter) (out []byte) {
	if e == nil || int32(len(e.segs)) == 0 {
		return moxierun.Lit(", tail=<empty>")
	}
	from := int32(int32(len(e.segs))) - 6
	_ = from
	if from < 0 {
		from = 0
	}
	out = moxierun.Lit(", tail=[")
	for i := from; i < int32(int32(len(e.segs))); i++ {
		out = moxierun.Concat([]byte(out), []byte(e.segs[i]))
	}
	return []byte(moxierun.Concat([]byte(out), moxierun.Lit("]")))
}

func sigState(e *irEmitter) (out []byte) {
	if e == nil || e.curFunc == nil || e.curFunc.Signature == nil {
		return moxierun.Lit(", no-sig")
	}
	sg := e.curFunc.Signature
	_ = sg
	out = moxierun.Lit(", params[")
	if sg.Params != nil {
		for i := int32(0); i < int32(sg.Params.Len()); i++ {
			v := sg.Params.At(i)
			_ = v
			if i > 0 {
				out = moxierun.Concat([]byte(out), moxierun.Lit(","))
			}
			if v == nil || v.Typ == nil {
				out = moxierun.Concat([]byte(out), moxierun.Lit("<nil>"))
			} else {
				out = moxierun.Concat([]byte(out), []byte(types.TypeString(v.Typ)))
			}
		}
	}
	out = moxierun.Concat([]byte(out), moxierun.Lit("] results["))
	if sg.Results != nil {
		for i := int32(0); i < int32(sg.Results.Len()); i++ {
			v := sg.Results.At(i)
			_ = v
			if i > 0 {
				out = moxierun.Concat([]byte(out), moxierun.Lit(","))
			}
			if v == nil || v.Typ == nil {
				out = moxierun.Concat([]byte(out), moxierun.Lit("<nil>"))
			} else {
				out = moxierun.Concat([]byte(out), []byte(types.TypeString(v.Typ)))
			}
		}
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(out), moxierun.Lit("] variadic="), []byte(boolStr(sg.Variadic))}))
}

func (e *irEmitter) llvmType(t types.Type) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).llvmType called on nil"))
	}
	if t == nil {

		return moxierun.Lit("void")
	}
	if cached, ok := e.typeCache.get(t); ok {
		return []byte(cached)
	}
	r := []byte(e.llvmTypeInner(t))
	_ = r
	e.typeCache.set(t, []byte(r))
	return []byte(r)
}

func (e *irEmitter) llvmTypeInner(t types.Type) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).llvmTypeInner called on nil"))
	}

	if n := types.AsNamed(t); n != nil && (int32(len(namedTParams(n))) > 0 && int32(len(n.TArgs)) > 0) {
		tparams := namedTParams(n)
		_ = tparams
		var m int32 = int32(len(tparams))
		_ = m
		if int32(len(n.TArgs)) < m {
			m = int32(len(n.TArgs))
		}
		bindCap := int32(8)
		_ = bindCap
		for bindCap < int32(m)*2 {
			bindCap = bindCap * 2
		}
		bind := newTypeStrTab(runtime.CurrentArena(), bindCap)
		_ = bind
		for i := int32(0); i < int32(m); i++ {
			bind.set([]byte(tparams[i].String()), n.TArgs[i])
		}
		if body := types.AsTCStruct(substTypeIn(namedUnder(n), &bind)); body != nil {
			return []byte(e.llvmStructType(body))
		}
	}
	u := types.SafeUnderlying(t)
	_ = u
	if u == nil {
		if types.AsSlice(t) != nil {
			return []byte(e.sliceType())
		}
		if n := types.AsNamed(t); n != nil {
			return []byte(e.llvmNamedFallback(n))
		}
		return moxierun.Lit("ptr")
	}
	t = u
	if tt := types.AsBasic(t); tt != nil {
		return []byte(e.llvmBasicType(tt))
	}
	if tt := types.AsPointer(t); tt != nil {
		return moxierun.Lit("ptr")
	}
	if tt := types.AsSlice(t); tt != nil {
		return []byte(e.sliceType())
	}
	if tt := types.AsArray(t); tt != nil {
		n := tt.Len
		_ = n
		if n < 0 {
			return []byte(e.sliceType())
		}
		elem := []byte(e.llvmType(tt.Elem))
		_ = elem
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(irItoa(int32(n))), moxierun.Lit(" x "), []byte(elem), moxierun.Lit("]")}))
	}
	if tt := types.AsTCStruct(t); tt != nil {
		return []byte(e.llvmStructType(tt))
	}
	if tt := types.AsSignature(t); tt != nil {
		return moxierun.Lit("{ptr, ptr}")
	}
	if tt := types.AsTCMap(t); tt != nil {
		return moxierun.Lit("ptr")
	}
	if tt := types.AsTCChan(t); tt != nil {
		return moxierun.Lit("ptr")
	}
	if tt := types.AsTCInterface(t); tt != nil {
		return []byte(e.ifaceType())
	}
	if tt := types.AsNamed(t); tt != nil {
		return []byte(e.llvmNamedType(tt))
	}
	if tt := types.AsTuple(t); tt != nil {
		if tt == nil || tt.Len() == 0 {
			return moxierun.Lit("void")
		}
		if tt.Len() == 1 {
			return []byte(e.llvmType(tt.At(0).Typ))
		}
		sv := moxierun.Lit("{")
		_ = sv
		for i := int32(0); i < tt.Len(); i++ {
			if i > 0 {
				sv = moxierun.Concat([]byte(sv), moxierun.Lit(", "))
			}
			ft := []byte(e.llvmType(tt.At(i).Typ))
			_ = ft
			if moxierun.BytesEqual([]byte(ft), moxierun.Lit("void")) {
				ft = moxierun.Lit("ptr")
			}
			sv = moxierun.Concat([]byte(sv), []byte(ft))
		}
		return []byte(moxierun.Concat([]byte(sv), moxierun.Lit("}")))
	}
	return moxierun.Lit("i8")
}

func (e *irEmitter) llvmNamedFallback(n *types.Named) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).llvmNamedFallback called on nil"))
	}
	if n.Under != nil {
		return []byte(e.llvmType(n.Under))
	}
	if n.Obj != nil && n.Obj.Pkg != nil {
		pkgPath := []byte(n.Obj.Pkg.Path)
		_ = pkgPath
		nm := []byte(n.Obj.Name)
		_ = nm
		pkg := cctx.universe.Registry.Get([]byte(pkgPath))
		_ = pkg
		if pkg == nil && e.pkg != nil && e.pkg.Pkg != nil && moxierun.BytesEqual([]byte(e.pkg.Pkg.Path), []byte(pkgPath)) {
			pkg = e.pkg.Pkg
		}
		if pkg != nil && pkg.Scope != nil {
			obj := pkg.Scope.Lookup([]byte(nm))
			_ = obj
			if obj != nil {
				if nt := types.AsNamed(types.ObjectType(obj)); nt != nil && (nt.Under != nil) {
					return []byte(e.llvmType(nt.Under))
				}
			}
		}
	}
	return moxierun.Lit("ptr")
}

func (e *irEmitter) llvmNamedType(tt *types.Named) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).llvmNamedType called on nil"))
	}
	if tt.Obj != nil && moxierun.BytesEqual([]byte(tt.Obj.Name), moxierun.Lit("error")) {
		return []byte(e.ifaceType())
	}
	if tt.Under != nil {
		if types.AsTCInterface(tt.Under) != nil {
			return []byte(e.ifaceType())
		}
		return []byte(e.llvmType(tt.Under))
	}
	if tt.Obj != nil && tt.Obj.Pkg != nil {
		pkgPath := []byte(tt.Obj.Pkg.Path)
		_ = pkgPath
		nm := []byte(tt.Obj.Name)
		_ = nm
		pkg := cctx.universe.Registry.Get([]byte(pkgPath))
		_ = pkg
		if pkg == nil && e.pkg != nil && e.pkg.Pkg != nil && moxierun.BytesEqual([]byte(e.pkg.Pkg.Path), []byte(pkgPath)) {
			pkg = e.pkg.Pkg
		}
		if pkg != nil && pkg.Scope != nil {
			obj := pkg.Scope.Lookup([]byte(nm))
			_ = obj
			if obj != nil {
				ot := types.ObjectType(obj)
				_ = ot
				if ot != nil && ot != tt.Type() {
					return []byte(e.llvmType(ot))
				}
			}
		}
	}
	if tt.NumMethods() > 0 {
		return []byte(e.ifaceType())
	}
	return moxierun.Lit("ptr")
}

func (e *irEmitter) llvmBasicType(t *types.Basic) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).llvmBasicType called on nil"))
	}
	switch t.Kind {
	case types.Bool:
		return moxierun.Lit("i1")
	case types.Int8, types.Uint8:
		return moxierun.Lit("i8")
	case types.Int16, types.Uint16:
		return moxierun.Lit("i16")
	case types.Int32, types.Uint32:
		return moxierun.Lit("i32")
	case types.Int64, types.Uint64:
		return moxierun.Lit("i64")
	case types.Float32:
		return moxierun.Lit("float")
	case types.Float64:
		return moxierun.Lit("double")
	case types.TCString:
		return []byte(e.sliceType())
	case types.UnsafePointer:
		return moxierun.Lit("ptr")
	case types.UntypedBool:
		return moxierun.Lit("i1")
	case types.UntypedInt, types.UntypedRune:
		return moxierun.Lit("i32")
	case types.UntypedFloat:
		return moxierun.Lit("double")
	case types.UntypedString:
		return []byte(e.sliceType())
	}
	return moxierun.Lit("i32")
}

func (e *irEmitter) ptrType() (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).ptrType called on nil"))
	}
	return moxierun.Lit("ptr")
}

func (e *irEmitter) intptrType() (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).intptrType called on nil"))
	}
	if e.ptrBits == 32 {
		return moxierun.Lit("i32")
	}
	return moxierun.Lit("i64")
}

func (e *irEmitter) truncToI32(dst []byte, val []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).truncToI32 called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	if moxierun.BytesEqual([]byte(ipt), moxierun.Lit("i32")) {
		e.w(moxierun.Lit("  "))
		e.w([]byte(dst))
		e.w(moxierun.Lit(" = add i32 "))
		e.w([]byte(val))
		e.w(moxierun.Lit(", 0\n"))
		return
	}
	e.w(moxierun.Lit("  "))
	e.w([]byte(dst))
	e.w(moxierun.Lit(" = trunc "))
	e.w([]byte(ipt))
	e.w(moxierun.Lit(" "))
	e.w([]byte(val))
	e.w(moxierun.Lit(" to i32\n"))
}

func (e *irEmitter) sliceType() (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).sliceType called on nil"))
	}
	ipt := []byte(e.intptrType())
	_ = ipt
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("{ptr, "), []byte(ipt), moxierun.Lit(", "), []byte(ipt), moxierun.Lit("}")}))
}

func (e *irEmitter) ifaceType() (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).ifaceType called on nil"))
	}
	return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("{"), []byte(e.intptrType()), moxierun.Lit(", ptr}")}))
}

func (e *irEmitter) llvmStructType(t *types.TCStruct) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).llvmStructType called on nil"))
	}
	if t == nil {
		fn := moxierun.Lit("")
		_ = fn
		if e.curFunc != nil {
			fn = []byte(e.curFunc.name)
		}
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("BUG: llvmStructType nil in "), []byte(fn), moxierun.Lit("\n")}))
		return moxierun.Lit("{}")
	}
	s = moxierun.Lit("{")
	for i := int32(0); i < t.NumFields(); i++ {
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(", "))
		}
		ft := []byte(e.llvmType(t.Field(i).Typ))
		_ = ft
		if moxierun.BytesEqual([]byte(ft), moxierun.Lit("void")) {
			ft = moxierun.Lit("ptr")
		}
		s = moxierun.Concat([]byte(s), []byte(ft))
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit("}")))
}

func (e *irEmitter) resolveGlobalDeclType(g *SSAGlobal) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).resolveGlobalDeclType called on nil"))
	}
	name := []byte(e.globalName(g))
	_ = name
	if dt, ok := e.globalDeclTypes.get2([]byte(name)); ok {
		return []byte(dt)
	}
	for _, p := range e.pendGlobalDeclTypes {
		_ = p
		if moxierun.BytesEqual([]byte(p.k), []byte(name)) {
			return []byte(p.v)
		}
	}
	typ := []byte(e.llvmType(g.typ))
	_ = typ
	gtu := types.SafeUnderlying(g.typ)
	_ = gtu
	elemNil := false
	_ = elemNil
	if p := types.AsPointer(gtu); p != nil {
		pElem := p.Base
		_ = pElem
		if pElem == nil {
			elemNil = true
			typ = []byte(e.ifaceType())
		} else {
			typ = []byte(e.llvmType(pElem))
		}
	}
	if !elemNil && (moxierun.BytesEqual([]byte(typ), moxierun.Lit("ptr")) || moxierun.BytesEqual([]byte(typ), moxierun.Lit("i8"))) {
		if gt, ok := e.globalTypes.get2([]byte(name)); ok && !moxierun.BytesEqual([]byte(gt), moxierun.Lit("ptr")) && !moxierun.BytesEqual([]byte(gt), moxierun.Lit("void")) && int32(len(gt)) != 0 {
			typ = []byte(gt)
		}
	}
	if moxierun.BytesEqual([]byte(typ), moxierun.Lit("void")) {
		typ = moxierun.Lit("i1")
	}
	growEmitKVs(&e.pendGlobalDeclTypes, emitKV{[]byte(name), []byte(typ)})
	return []byte(typ)
}

func (e *irEmitter) tlsPrefix() (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).tlsPrefix called on nil"))
	}

	return moxierun.Lit("thread_local(initialexec) global ")
}

func (e *irEmitter) tlsExternalPrefix() (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).tlsExternalPrefix called on nil"))
	}
	return moxierun.Lit("external thread_local(initialexec) global ")
}

func (e *irEmitter) resolveResultType(t types.Type) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).resolveResultType called on nil"))
	}
	rt := []byte(e.llvmType(t))
	_ = rt
	if !moxierun.BytesEqual([]byte(rt), moxierun.Lit("void")) {
		return []byte(rt)
	}
	if t == nil {
		return moxierun.Lit("ptr")
	}
	u := types.SafeUnderlying(t)
	_ = u
	if u == nil {
		return moxierun.Lit("ptr")
	}
	if types.AsTCInterface(u) != nil {
		return []byte(e.ifaceType())
	}
	if types.AsSignature(u) != nil {
		return moxierun.Lit("{ptr, ptr}")
	}
	if types.AsTCStruct(u) != nil {
		return []byte(e.llvmStructType(types.AsTCStruct(u)))
	}
	if types.AsSlice(u) != nil {
		return []byte(e.sliceType())
	}
	return moxierun.Lit("ptr")
}

func (e *irEmitter) funcRetType(f *SSAFunction) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).funcRetType called on nil"))
	}
	if f.Signature == nil || f.Signature.Results == nil || f.Signature.Results.Len() == 0 {
		return moxierun.Lit("void")
	}
	if f.Signature.Results.Len() == 1 {
		return []byte(e.resolveResultType(f.Signature.Results.At(0).Typ))
	}
	s = moxierun.Lit("{")
	for i := int32(0); i < f.Signature.Results.Len(); i++ {
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(", "))
		}
		s = moxierun.Concat([]byte(s), []byte(e.resolveResultType(f.Signature.Results.At(i).Typ)))
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit("}")))
}

func (e *irEmitter) coerceInt(valReg []byte, fromType []byte, toType []byte, unsigned bool) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).coerceInt called on nil"))
	}
	if moxierun.BytesEqual([]byte(fromType), []byte(toType)) {
		return []byte(valReg)
	}
	fromBits := e.intBits([]byte(fromType))
	_ = fromBits
	toBits := e.intBits([]byte(toType))
	_ = toBits
	if fromBits == 0 || toBits == 0 {
		return []byte(valReg)
	}
	if isNumericLiteral([]byte(valReg)) {
		return []byte(valReg)
	}
	e.nextReg++
	r := moxierun.Concat(moxierun.Lit("%rc"), []byte(irItoa(e.nextReg)))
	_ = r
	if fromBits > toBits {
		e.w(moxierun.Lit("  "))
		e.w(r)
		e.w(moxierun.Lit(" = trunc "))
		e.w([]byte(fromType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(valReg))
		e.w(moxierun.Lit(" to "))
		e.w([]byte(toType))
		e.w(moxierun.Lit("\n"))
	} else if unsigned {
		e.w(moxierun.Lit("  "))
		e.w(r)
		e.w(moxierun.Lit(" = zext "))
		e.w([]byte(fromType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(valReg))
		e.w(moxierun.Lit(" to "))
		e.w([]byte(toType))
		e.w(moxierun.Lit("\n"))
	} else {
		e.w(moxierun.Lit("  "))
		e.w(r)
		e.w(moxierun.Lit(" = sext "))
		e.w([]byte(fromType))
		e.w(moxierun.Lit(" "))
		e.w([]byte(valReg))
		e.w(moxierun.Lit(" to "))
		e.w([]byte(toType))
		e.w(moxierun.Lit("\n"))
	}
	return []byte(r)
}

func (e *irEmitter) isUnsignedType(t types.Type) (r0 bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).isUnsignedType called on nil"))
	}
	if t == nil {
		return false
	}
	if b := types.AsBasic(types.SafeUnderlying(t)); b != nil {
		return b.Info&types.IsUnsigned != 0
	}
	return false
}

func (e *irEmitter) intBits(ty []byte) (n int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).intBits called on nil"))
	}
	switch {
	case moxierun.BytesEqual([]byte(ty), moxierun.Lit("i1")):
		return 1
	case moxierun.BytesEqual([]byte(ty), moxierun.Lit("i8")):
		return 8
	case moxierun.BytesEqual([]byte(ty), moxierun.Lit("i16")):
		return 16
	case moxierun.BytesEqual([]byte(ty), moxierun.Lit("i32")):
		return 32
	case moxierun.BytesEqual([]byte(ty), moxierun.Lit("i64")):
		return 64
	}
	return 0
}

func constIntUnsigned(v SSAValue) (ok bool) {
	c := ssaExtractConst(v)
	_ = c
	if c == nil || c.val == nil {
		return false
	}
	if ci := types.AsConstInt(c.val); ci != nil {
		return ci.Unsigned
	}
	return false
}

func (e *irEmitter) intToFloat(valReg []byte, fromType []byte, toType []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).intToFloat called on nil"))
	}
	if rt, ok := e.regTypes.get2([]byte(valReg)); ok && (moxierun.BytesEqual([]byte(rt), moxierun.Lit("double")) || moxierun.BytesEqual([]byte(rt), moxierun.Lit("float"))) {
		return []byte(valReg)
	}
	e.nextReg++
	r := moxierun.Concat(moxierun.Lit("%itf"), []byte(irItoa(e.nextReg)))
	_ = r
	e.w(moxierun.Lit("  "))
	e.w(r)
	e.w(moxierun.Lit(" = sitofp "))
	e.w([]byte(fromType))
	e.w(moxierun.Lit(" "))
	e.w([]byte(valReg))
	e.w(moxierun.Lit(" to "))
	e.w([]byte(toType))
	e.w(moxierun.Lit("\n"))
	return []byte(r)
}

func (e *irEmitter) floatBinOp(op SSAOp) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).floatBinOp called on nil"))
	}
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
	case OpGtr:
		return moxierun.Lit("fcmp ogt")
	case OpLeq:
		return moxierun.Lit("fcmp ole")
	case OpGeq:
		return moxierun.Lit("fcmp oge")
	}
	return moxierun.Lit("fadd")
}

func (e *irEmitter) arrayElemType(arrType []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).arrayElemType called on nil"))
	}
	var xPos int32 = -1
	_ = xPos
	for i := int32(0); i < int32(len(arrType)); i++ {
		if arrType[i] == 'x' && i > 0 && arrType[i-1] == ' ' {
			xPos = i
			break
		}
	}
	if xPos < 0 || xPos+2 >= int32(len(arrType)) {
		return []byte(arrType)
	}
	var end int32 = int32(len(arrType))
	_ = end
	if arrType[end-1] == ']' {
		end = end - 1
	}
	return []byte(arrType[xPos+2 : end])
}

func (e *irEmitter) namedResultType(nr *SSAAlloc) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).namedResultType called on nil"))
	}
	e.site = moxierun.Lit("namedResultType")
	if nr == nil {

		fatal(moxierun.ConcatN([][]byte{moxierun.Lit("namedResultType(nil): NamedResults has a nil entry in "), []byte(e.curFunc.name), moxierun.Lit(" (pkg "), []byte(cctx.curPkgPath), moxierun.Lit(", n="), []byte(simpleItoa(int32(int32(len(e.curFunc.NamedResults))))), moxierun.Lit(")")}))
	}
	if p := types.AsPointer(types.SafeUnderlying(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(nr)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}())); p != nil && (p.Base != nil) {
		return []byte(e.llvmType(p.Base))
	}
	return []byte(e.llvmType(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(nr)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()))
}

func (e *irEmitter) conversionOp(from types.Type, to types.Type) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).conversionOp called on nil"))
	}
	fromBits := e.typeBits(from)
	_ = fromBits
	toBits := e.typeBits(to)
	_ = toBits

	fromFloat := false
	_ = fromFloat
	toFloat := false
	_ = toFloat
	fromSigned := true
	_ = fromSigned
	if b := types.AsBasic(types.SafeUnderlying(from)); b != nil {
		fromFloat = b.Info&types.IsFloat != 0
		if b.Info&types.IsUnsigned != 0 {
			fromSigned = false
		}
	}
	if b := types.AsBasic(types.SafeUnderlying(to)); b != nil {
		toFloat = b.Info&types.IsFloat != 0
	}

	if fromFloat && toFloat {
		if fromBits < toBits {
			return moxierun.Lit("fpext")
		}
		return moxierun.Lit("fptrunc")
	}
	if fromFloat && !toFloat {
		if fromSigned {
			return moxierun.Lit("fptosi")
		}
		return moxierun.Lit("fptoui")
	}
	if !fromFloat && toFloat {
		if fromSigned {
			return moxierun.Lit("sitofp")
		}
		return moxierun.Lit("uitofp")
	}

	fromPtr := types.AsPointer(types.SafeUnderlying(from)) != nil
	_ = fromPtr
	toPtr := types.AsPointer(types.SafeUnderlying(to)) != nil
	_ = toPtr
	if !fromPtr && moxierun.BytesEqual([]byte(e.llvmType(from)), moxierun.Lit("ptr")) {
		fromPtr = true
	}
	if !toPtr && moxierun.BytesEqual([]byte(e.llvmType(to)), moxierun.Lit("ptr")) {
		toPtr = true
	}
	if fromPtr && !toPtr {
		return moxierun.Lit("ptrtoint")
	}
	if !fromPtr && toPtr {
		return moxierun.Lit("inttoptr")
	}

	if fromBits < toBits {

		if fromSigned {
			return moxierun.Lit("sext")
		}
		return moxierun.Lit("zext")
	}
	if fromBits > toBits {
		return moxierun.Lit("trunc")
	}
	return moxierun.Lit("bitcast")
}

func (e *irEmitter) typeBits(t types.Type) (n int32) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).typeBits called on nil"))
	}
	if t == nil {
		return 0
	}
	if tt := types.AsBasic(types.SafeUnderlying(t)); tt != nil {
		switch tt.Kind {
		case types.Bool:
			return 1
		case types.Int8, types.Uint8:
			return 8
		case types.Int16, types.Uint16:
			return 16
		case types.Int32, types.Uint32:
			return 32
		case types.Int64, types.Uint64:
			return 64
		case types.Float32:
			return 32
		case types.Float64:
			return 64
		case types.UntypedInt, types.UntypedRune:
			return 32
		case types.UntypedFloat:
			return 64
		case types.UnsafePointer:
			return e.ptrBits
		}
	}
	if tt := types.AsPointer(types.SafeUnderlying(t)); tt != nil {
		return e.ptrBits
	}
	return 0
}

func (e *irEmitter) isScalarType(t []byte) (ok bool) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).isScalarType called on nil"))
	}
	return moxierun.BytesEqual([]byte(t), moxierun.Lit("i1")) || moxierun.BytesEqual([]byte(t), moxierun.Lit("i8")) || moxierun.BytesEqual([]byte(t), moxierun.Lit("i16")) || moxierun.BytesEqual([]byte(t), moxierun.Lit("i32")) || moxierun.BytesEqual([]byte(t), moxierun.Lit("i64")) || moxierun.BytesEqual([]byte(t), moxierun.Lit("float")) || moxierun.BytesEqual([]byte(t), moxierun.Lit("double"))
}

func (e *irEmitter) structField0Type(t []byte) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).structField0Type called on nil"))
	}
	if int32(len(t)) < 2 || t[0] != '{' {
		return []byte(t)
	}
	var depth int32 = 0
	_ = depth
	var start int32 = -1
	_ = start
	for i := int32(0); i < int32(len(t)); i++ {
		if t[i] == '{' {
			depth++
			if depth == 1 {
				start = i + 1
				for start < int32(len(t)) && t[start] == ' ' {
					start++
				}
			}
		} else if t[i] == '}' {
			depth--
			if depth == 0 {
				break
			}
		} else if t[i] == ',' && depth == 1 {
			var end int32 = i
			_ = end
			for end > start && t[end-1] == ' ' {
				end--
			}
			return []byte(t[start:end])
		}
	}
	return moxierun.Lit("ptr")
}

func namedUnder(n *types.Named) (u types.Type) {
	if n == nil {
		return nil
	}
	if n.Under != nil {
		return n.Under
	}
	if n.Obj != nil {
		if base := types.AsNamed(n.Obj.Typ); base != nil && (base != nil && base != n) {
			return base.Under
		}
	}
	return n.Under
}
