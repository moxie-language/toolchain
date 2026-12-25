package main

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/syntax"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

func asType(t types.Type) (tv types.Type) { return t }

func exprName(n *syntax.Name) (e syntax.Expr) {
	return syntax.NewExpr(unsafe.Pointer(n), syntax.ExprName)
}

func ynB(b bool) (s []byte) {
	if b {
		return moxierun.Lit("1")
	}
	return moxierun.Lit("0")
}

type ifaceWordPair struct {
	typecode uintptr
	data     uintptr
}

func typeArenaOf(t types.Type) (a *runtime.Arena) {
	if t == nil {
		return nil
	}
	tt := t
	_ = tt
	data := (*ifaceWordPair)(unsafe.Pointer(&tt)).data
	_ = data
	if data == 0 {
		return nil
	}
	return runtime.FindContainingArena(data)
}

func typeDurable(t types.Type) (ok bool) {
	a := typeArenaOf(t)
	_ = a
	if a == nil {
		return true
	}
	if cctx == nil {
		return true
	}
	return a != cctx.memberArena && a != cctx.recvClassArena
}

func durableType(t types.Type, memo *typeByType) (out types.Type) {
	return durableTypeInner(t, memo, false)
}

func durableTypeForced(t types.Type, memo *typeByType) (out types.Type) {
	return durableTypeInner(t, memo, true)
}

func wildChild(t types.Type, site []byte) (bad bool) {
	if t != nil && uintptr(unsafe.Pointer(t)) < 0x10000 {
		moxierun.Println(moxierun.Lit("durableTypeInner: wild child at"), site, uint64(uintptr(unsafe.Pointer(t))))
		return true
	}
	return false
}

func durableTypeInner(t types.Type, memo *typeByType, force bool) (out types.Type) {
	if t == nil {
		return nil
	}
	if v, hit := memo.get(t); hit {
		return v
	}

	if types.AsNamed(t) != nil {
		memo.set(t, t)
		return t
	}
	if !force && typeDurable(t) {
		memo.set(t, t)
		return t
	}
	var r types.Type
	_ = r
	if u := types.AsPointer(t); u != nil {
		wildChild(u.Base, moxierun.Lit("pointer.Base"))
		r = func() types.Type {
			__moxie_recv := types.NewPointer(durableTypeInner(u.Base, memo, force))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if u := types.AsSlice(t); u != nil {
		wildChild(u.Elem, moxierun.Lit("slice.Elem"))
		r = func() types.Type {
			__moxie_recv := types.NewSlice(durableTypeInner(u.Elem, memo, force))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if u := types.AsArray(t); u != nil {
		wildChild(u.Elem, moxierun.Lit("array.Elem"))
		r = func() types.Type {
			__moxie_recv := types.NewArray(durableTypeInner(u.Elem, memo, force), u.Len)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if u := types.AsTCMap(t); u != nil {
		wildChild(u.Key, moxierun.Lit("map.Key"))
		wildChild(u.Elem, moxierun.Lit("map.Elem"))
		r = func() types.Type {
			__moxie_recv := types.NewTCMap(durableTypeInner(u.Key, memo, force), durableTypeInner(u.Elem, memo, force))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if u := types.AsTCChan(t); u != nil {
		wildChild(u.Elem, moxierun.Lit("chan.Elem"))
		r = func() types.Type {
			__moxie_recv := types.NewTCChan(u.Dir, durableTypeInner(u.Elem, memo, force))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if u := types.AsSignature(t); u != nil {
		r = func() types.Type {
			__moxie_recv := types.NewSignature(durableVar(u.Recv, memo), durableTuple(u.Params, memo), durableTuple(u.Results, memo), u.Variadic)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		if sig := types.AsSignature(r); sig != nil {
			sig.TargetDeclared = u.TargetDeclared
		}
	}
	if u := types.AsTuple(t); u != nil {
		r = func() types.Type {
			__moxie_recv := durableTuple(u, memo)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}

	if r == nil {

		if u := types.AsTCInterface(t); u != nil {
			if cp := durableIfaceType(t, u, memo, force); cp != nil {
				r = cp
			}
		}
	}
	if r == nil {
		return t
	}
	memo.set(t, r)
	return r
}

func durableIfaceType(orig types.Type, u *types.TCInterface, memo *typeByType, force bool) (out types.Type) {
	if u == nil {
		return nil
	}
	xm := make([]*types.IfaceMethod, int32(len(u.XMethods)))
	_ = xm
	for i := int32(0); i < int32(int32(len(u.XMethods))); i++ {
		xm[i] = durableIfaceMethod(u.XMethods[i], memo, force)
	}
	em := make([]types.Type, int32(len(u.Embeds)))
	_ = em
	for i := int32(0); i < int32(int32(len(u.Embeds))); i++ {
		em[i] = durableTypeInner(u.Embeds[i], memo, force)
	}
	ni := types.NewTCInterface(xm, em)
	_ = ni
	am := make([]*types.IfaceMethod, int32(len(u.AllMethods)))
	_ = am
	for i := int32(0); i < int32(int32(len(u.AllMethods))); i++ {
		am[i] = durableIfaceMethod(u.AllMethods[i], memo, force)
	}
	ni.AllMethods = am
	ni.Completed = u.Completed
	return ni.Type()
}

func durableIfaceMethod(m *types.IfaceMethod, memo *typeByType, force bool) (out *types.IfaceMethod) {
	if m == nil {
		return nil
	}
	nm := moxierun.Lit("")
	_ = nm
	if int32(len(m.Name)) > 0 {
		nm = []byte(m.Name[0:int32(len(m.Name))])
	}
	sig := (*types.Signature)(nil)
	_ = sig
	if m.Sig != nil {
		if st := types.AsSignature(durableTypeInner(m.Sig.Type(), memo, force)); st != nil {
			sig = st
		}
	}
	return types.NewTCIfaceMethod(nm, sig)
}

func ssaSetType(v SSAValue, t types.Type) {
	switch ssaKind(v) {
	case ValKindConst:
		(*SSAConst)(v.p).typ = t
		return
	case ValKindBuiltin:
		return
	case ValKindParam:
		(*SSAParameter)(v.p).typ = t
		return
	case ValKindGlobal:
		(*SSAGlobal)(v.p).typ = t
		return
	case ValKindFreeVar:
		(*SSAFreeVar)(v.p).typ = t
		return
	case ValKindFunc:

		return
	}
	if v.p == nil {
		return
	}
	(*ssaRegister)(v.p).typ = t
}

func durableForMember(t types.Type) (out types.Type) {
	if t == nil || cctx == nil || cctx.compileArena == nil {
		return t
	}
	save := durableBegin()
	_ = save
	var memo typeByType
	_ = memo
	out = durableTypeForced(t, &memo)
	durableEnd(save)
	return out
}

func bindSignature(sig *types.Signature) (out *types.Signature) {
	if sig == nil {
		return nil
	}
	if ds := types.AsSignature(durableForMember(sig.Type())); ds != nil {
		return ds
	}
	return sig
}

func durableVar(v *types.TCVar, memo *typeByType) (out *types.TCVar) {
	if v == nil {
		return nil
	}
	return types.NewTCVar(v.Pkg, []byte(v.Name), durableType(v.Typ, memo))
}

func durableTuple(t *types.Tuple, memo *typeByType) (out *types.Tuple) {
	if t == nil {
		return nil
	}
	out = types.NewTuple()
	if int32(len(t.Vars)) < 0 || int32(len(t.Vars)) > 65536 {
		ca := int64(0)
		_ = ca
		ma := int64(0)
		_ = ma
		if cctx != nil {
			ca = int64(uintptr(unsafe.Pointer(cctx.compileArena)))
			ma = int64(uintptr(unsafe.Pointer(cctx.memberArena)))
		}
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  DTUPLE corrupt t="), []byte(mxutil.SimpleItoa64(int64(uintptr(unsafe.Pointer(t))))), moxierun.Lit(" n="), []byte(mxutil.SimpleItoa(int32(len(t.Vars)))), moxierun.Lit(" ca="), []byte(mxutil.SimpleItoa64(ca)), moxierun.Lit(" ma="), []byte(mxutil.SimpleItoa64(ma)), moxierun.Lit(" pkg="), []byte(cctx.curPkgPath), moxierun.Lit(" stack:")}))
		runtime.PrintRawStackWords(64)
		mxutil.WriteStr(2, moxierun.Lit("\n"))
		moxierun.Fatal(moxierun.Lit("durableTuple: corrupt tuple"))
	}
	if int32(len(t.Vars)) > 0 {
		out.Vars = make([]*types.TCVar, int32(len(t.Vars)))
		for i := int32(0); i < int32(int32(len(t.Vars))); i++ {
			out.Vars[i] = durableVar(t.Vars[i], memo)
		}
	}
	return out
}

func durableTypeArgs(ts []types.Type) (out []types.Type) {
	if int32(len(ts)) == 0 {
		return ts
	}
	out = make(typeList, int32(len(ts)))
	memo := typeByType{}
	_ = memo
	for i := int32(0); i < int32(int32(len(ts))); i++ {
		out[i] = durableType(ts[i], &memo)
	}
	return out
}

func ssaConstEqual(a *SSAConst, b *SSAConst) (eq bool) {
	if a.val == nil && b.val == nil {
		return true
	}
	if a.val == nil || b.val == nil {
		return false
	}
	if av := types.AsConstStr(a.val); av != nil {
		if bv := types.AsConstStr(b.val); bv != nil {
			if int32(len(av.S)) != int32(len(bv.S)) {
				return false
			}
			for i := int32(0); i < int32(len(av.S)); i++ {
				if av.S[i] != bv.S[i] {
					return false
				}
			}
			return true
		}
	}
	if av := types.AsConstInt(a.val); av != nil {
		if bv := types.AsConstInt(b.val); bv != nil {
			return av.V == bv.V
		}
	}
	if av := types.AsConstBool(a.val); av != nil {
		if bv := types.AsConstBool(b.val); bv != nil {
			return av.V == bv.V
		}
	}
	return false
}

func addCompileError(msg []byte) {
	if int32(len(msg)) == 0 {
		return
	}
	if cctx == nil || cctx.compileArena == nil {
		growStrings(&cctx.compileErrors, []byte(msg))
		return
	}
	save := runtime.CurrentArena()
	_ = save
	runtime.SetCurrentArena(cctx.compileArena)
	growStrings(&cctx.compileErrors, []byte(copyStr([]byte(msg))))
	runtime.SetCurrentArena(save)
}

type durableTraceFlag struct {
	durable bool
	loaded  bool
}

var durableTrace *durableTraceFlag = &durableTraceFlag{}

func durableTraceOn() (on bool) {
	if !durableTrace.loaded {
		durableTrace.durable = int32(len(getenv(moxierun.Lit("MOXIE_DURABLE_TRACE")))) != 0
		durableTrace.loaded = true
	}
	return durableTrace.durable
}

func durableBegin() (save uintptr) {
	save = uintptr(unsafe.Pointer(runtime.CurrentArena()))
	mem := uintptr(0)
	_ = mem
	ca := uintptr(0)
	_ = ca
	if cctx != nil {
		mem = uintptr(unsafe.Pointer(cctx.memberArena))
		ca = uintptr(unsafe.Pointer(cctx.compileArena))
	}

	if durableTraceOn() && cctx != nil && mem != 0 && save != mem && save != ca {
		sv := (*runtime.Arena)(unsafe.Pointer(save))
		_ = sv
		d := int64(0)
		_ = d
		if save != 0 {
			d = int64(save-ca) >> 20
		}
		inBody := moxierun.Lit("no")
		_ = inBody
		if cctx.memberArena != nil && runtime.CurrentArena() == cctx.memberArena {
			inBody = moxierun.Lit("yes")
		}
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  DBEGIN odd pkg="), []byte(cctx.curPkgPath), moxierun.Lit(" inBody="), []byte(inBody), moxierun.Lit(" save="), []byte(mxutil.SimpleItoa64(d)), moxierun.Lit("MB depth="), []byte(mxutil.SimpleItoa(runtime.FnStackDepth())), moxierun.Lit(" rbase="), []byte(mxutil.SimpleItoa64(int64(runtime.ArenaRegionBase(sv)))), moxierun.Lit(" self="), []byte(mxutil.SimpleItoa64(int64(save) - int64(runtime.ArenaRegionBase(sv)))), moxierun.Lit("\n")}))
		base := ca
		_ = base
		swN := runtime.CurSwitchCount()
		_ = swN
		depth := runtime.FnStackDepth()
		_ = depth

		shown := int32(0)
		_ = shown
		for k := swN - 1; k >= 0 && k > swN-65536 && shown < 12; k-- {
			so, sn, sd, sk := runtime.CurSwitchAt(k)
			_ = so
			_ = sn
			_ = sd
			_ = sk
			if sd != depth {
				continue
			}
			shown++

			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    at#"), []byte(mxutil.SimpleItoa(k)), moxierun.Lit(" k="), []byte(mxutil.SimpleItoa(int32(sk))), moxierun.Lit(" old="), []byte(mxutil.SimpleItoa64(int64(so-base) >> 20)), moxierun.Lit("MB new="), []byte(mxutil.SimpleItoa64(int64(sn-base) >> 20)), moxierun.Lit("MB\n")}))
		}
	}
	if cctx != nil && cctx.compileArena != nil {

		runtime.SetCurrentArena(cctx.compileArena)
	}
	if cctx != nil {

		cctx.durScopes++
		if cctx.compileArena != nil {
			cctx.durBegUsed = runtime.ArenaUsed(cctx.compileArena)
		}
	}
	return save
}

func durableEnd(save uintptr) {
	if cctx != nil && cctx.compileArena != nil {
		if u := runtime.ArenaUsed(cctx.compileArena); u > cctx.durBegUsed {
			cctx.durBytes += u - cctx.durBegUsed
		}
	}
	if save != 0 {
		if cctx != nil && cctx.compileArena != nil {

			if cur := runtime.CurrentArena(); cur != cctx.compileArena {
				ca := uintptr(unsafe.Pointer(cctx.compileArena))
				_ = ca
				dcur := int64(uintptr(unsafe.Pointer(cur))-ca) >> 20
				_ = dcur
				dsave := int64(save-ca) >> 20
				_ = dsave
				mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  DSYNC scope closes on the wrong arena: slot="), []byte(mxutil.SimpleItoa64(dcur)), moxierun.Lit("MB save="), []byte(mxutil.SimpleItoa64(dsave)), moxierun.Lit("MB depth="), []byte(mxutil.SimpleItoa(runtime.FnStackDepth())), moxierun.Lit("\n")}))
			}
		}
		runtime.SetCurrentArena((*runtime.Arena)(unsafe.Pointer(save)))
	}
}

func checkOuterNames(dst *[][]byte, pkgNames [][]byte, imports [][]byte) {
	if cctx == nil || cctx.compileArena == nil {
		*dst = concatNames(pkgNames, imports)
		return
	}
	n := int32(int32(len(pkgNames)) + int32(len(imports)))
	_ = n
	if n == 0 {
		*dst = nil
		return
	}
	p := runtime.ArenaAlloc(cctx.compileArena, uintptr(n)*unsafe.Sizeof(moxierun.Lit("")))
	_ = p
	out := unsafe.Slice((*[]byte)(p), n)
	_ = out
	k := int32(0)
	_ = k
	for i := int32(0); i < int32(int32(len(pkgNames))); i++ {
		out[k] = rootCopyString(cctx.compileArena, []byte(pkgNames[i]))
		k++
	}
	for i := int32(0); i < int32(int32(len(imports))); i++ {
		out[k] = rootCopyString(cctx.compileArena, []byte(imports[i]))
		k++
	}
	*dst = out
}

func checkPointReset() {
	a := cctx.checkArena
	_ = a
	if a == nil {
		return
	}
	runtime.ArenaReset(a)
}

func checkBegin() (save *runtime.Arena) {
	save = runtime.CurrentArena()
	runtime.SetCurrentArena(cctx.checkArena)
	return save
}

func checkLeave(save *runtime.Arena, tag []byte) {
	a := cctx.checkArena
	_ = a
	used := runtime.ArenaUsed(a)
	_ = used
	runtime.SetCurrentArena(save)
	if used >= 8<<20 {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  chkA "), []byte(tag), moxierun.Lit(" used="), []byte(simpleItoa(int32(used >> 20))), moxierun.Lit("MB\n")}))
	}
	runtime.ArenaReset(a)
}

func chkLine(tag []byte) {
	if cctx == nil || cctx.compileArena == nil {
		return
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  chk "), []byte(tag), moxierun.Lit(" cau="), []byte(simpleItoa(int32(runtime.ArenaUsed(cctx.compileArena) >> 20))), moxierun.Lit("MB\n")}))
}

func (prog *SSAProgram) CreatePackage(pkg *types.TCPackage, files []*syntax.File) (s *SSAPackage) {
	if prog == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*SSAProgram).CreatePackage called on nil"))
	}
	p := &SSAPackage{Prog: prog, Pkg: pkg, Members: memberByStr{}, ImportNames: packageImportNames(files)}
	_ = p
	prog.imported.set([]byte(pkg.Path), p)
	pb := &ssaPkgBuilder{pkg: p, prog: prog, funcDecls: declByStr{}, hasBody: newStrSetGrow(runtime.CurrentArena())}
	_ = pb
	p.b = pb

	pb.injScope = injectedImportScope(pkg.Scope)
	pb.fileScopes.clear()
	pb.varInitScopes.clear()
	for _, f := range files {
		_ = f
		pb.fileScopes.set(unsafe.Pointer(f), types.NewScope(pkg.Scope))
	}
	pb.buildImportSegScopes()
	for _, f := range files {
		_ = f
		if f == nil {
			continue
		}
		pb.curFileScope = pb.fileScopes.get(unsafe.Pointer(f))
		pb.registerImportsAndTypes(f)
	}
	memLine(moxierun.Concat(moxierun.Lit("     cp-imports "), []byte(pkg.Path)))
	for _, f := range files {
		_ = f
		pb.curFileScope = pb.fileScopes.get(unsafe.Pointer(f))
		pb.registerFile(f)
	}
	memLine(moxierun.Concat(moxierun.Lit("     cp-files "), []byte(pkg.Path)))

	pb.prepareBodies(files)
	memLine(moxierun.Concat(moxierun.Lit("     cp-bodies "), []byte(pkg.Path)))

	pb.checkUnusedImports()
	memLine(moxierun.Concat(moxierun.Lit("     cp-checks "), []byte(pkg.Path)))

	chkLine(moxierun.Lit("decls"))

	checkArena := runtime.ArenaNew(4 * 1024 * 1024)
	_ = checkArena

	cctx.shArenaRef = checkArena
	cctx.checkArena = checkArena

	one := make([]*syntax.File, 1)
	_ = one
	for _, f := range files {
		_ = f
		one[0] = f
		cs := checkBegin()
		_ = cs
		checkSubsliceStores(one, []byte(pkg.Path))
		checkLeave(cs, moxierun.Lit("ss"))
		cs = checkBegin()
		checkSubsliceCopyTargets(one, []byte(pkg.Path))
		checkLeave(cs, moxierun.Lit("ss2"))
		cs = checkBegin()
		checkShadowing(one)
		checkLeave(cs, moxierun.Lit("sh"))
		cs = checkBegin()
		checkMissingReturn(one)
		checkLeave(cs, moxierun.Lit("mr"))
	}

	csIC := checkBegin()
	_ = csIC
	pb.checkImportConflicts(files)
	checkLeave(csIC, moxierun.Lit("ic"))
	cctx.shArenaRef = nil
	cctx.checkArena = nil
	runtime.ArenaFree(checkArena)
	memLine(moxierun.Concat(moxierun.Lit("     cp-impconf "), []byte(pkg.Path)))
	chkLine(moxierun.Lit("astfile"))
	chkLine(moxierun.Lit("importConflicts"))
	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
		p.wasmSpawnIndex = mxutil.StrTab{}
		p.wasmSpawnTargets = nil
	}
	return p
}

type ssaPkgBuilder struct {
	pkg           *SSAPackage
	prog          *SSAProgram
	varInits      []*syntax.VarDecl
	initFns       []*SSAFunction
	segImports    []segImport
	declared      strSetGrow
	fileScopes    scopeByPtr
	curFileScope  *types.Scope
	injScope      *types.Scope
	varInitScopes scopeByPtr
	funcDecls     declByStr
	hasBody       strSetGrow
	segScopes     []segScope
}

type segScope struct {
	outStart int32
	scope    *types.Scope
}

type segImport struct {
	seg    int32
	path   []byte
	local  []byte
	dot    bool
	target *types.TCPackage
}

func (pb *ssaPkgBuilder) checkUnusedImports() {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).checkUnusedImports called on nil"))
	}
	if int32(len(pb.segImports)) == 0 {
		return
	}
	src := cctx.tcPkgSrc
	_ = src
	if int32(len(src)) == 0 {
		return
	}
	for _, im := range pb.segImports {
		_ = im
		startLine := pb.segStartLine(im.seg)
		_ = startLine
		if startLine <= 0 {
			continue
		}
		endLine := pb.segStartLine(im.seg + 1)
		_ = endLine
		body := []byte(concatSegText(src, startLine, endLine))
		_ = body

		prefix := moxierun.ConcatN([][]byte{moxierun.Lit("line:"), []byte(simpleItoa(startLine)), moxierun.Lit(": ")})
		_ = prefix
		if im.dot {

			if dotImportMentioned([]byte(body), im.target) {
				continue
			}
			addCompileError(moxierun.ConcatN([][]byte{[]byte(prefix), moxierun.Lit("\""), []byte(im.path), moxierun.Lit("\" imported and not used")}))
			continue
		}
		if identAppearsOutsideImports([]byte(body), []byte(im.local)) {
			continue
		}
		elem := []byte(im.path)
		_ = elem
		for i := int32(int32(len(im.path)) - 1); i >= 0; i-- {
			if im.path[i] == '/' {
				elem = []byte(im.path[i+1:])
				break
			}
		}

		msg := moxierun.ConcatN([][]byte{moxierun.Lit("\""), []byte(im.path), moxierun.Lit("\" imported and not used")})
		_ = msg
		if int32(len(im.local)) != 0 && !moxierun.BytesEqual([]byte(im.local), []byte(elem)) {
			msg = moxierun.ConcatN([][]byte{moxierun.Lit("\""), []byte(im.path), moxierun.Lit("\" imported as "), []byte(im.local), moxierun.Lit(" and not used")})
		}
		addCompileError(moxierun.Concat([]byte(prefix), []byte(msg)))
	}
}

func dotImportMentioned(body []byte, target *types.TCPackage) (ok bool) {
	if target == nil || target.Scope == nil {
		return true
	}
	names := target.Scope.Names()
	_ = names
	for i := int32(0); i < int32(int32(len(names))); i++ {
		n := []byte(names[i])
		_ = n
		if int32(len(n)) == 0 || n[0] < 'A' || n[0] > 'Z' {

			continue
		}
		if identAppearsOutsideImports([]byte(body), []byte(n)) {
			return true
		}
	}
	return false
}

func (pb *ssaPkgBuilder) segStartLine(seg int32) (n int32) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).segStartLine called on nil"))
	}
	if seg < 0 || seg >= int32(int32(len(pb.segScopes))) {
		return 0
	}
	return pb.segScopes[seg].outStart
}

func concatSegText(src []byte, startLine int32, endLine int32) (t []byte) {
	start := lineStartByte([]byte(src), startLine)
	_ = start
	end := int32(int32(len(src)))
	_ = end
	if endLine > startLine {
		end = lineStartByte([]byte(src), endLine)
	}
	if start >= end {
		return moxierun.Lit("")
	}
	return []byte(src[start:end])
}

func lineStartByte(src []byte, line int32) (off int32) {
	if line <= 1 {
		return 0
	}
	cur := int32(1)
	_ = cur
	for i := int32(0); i < int32(int32(len(src))); i++ {
		if src[i] != '\n' {
			continue
		}
		cur++
		if cur == line {
			return i + 1
		}
	}
	return int32(int32(len(src)))
}

func identAppearsOutsideImports(body []byte, name []byte) (ok bool) {
	inImport := false
	_ = inImport
	i := int32(0)
	_ = i
	for i <= int32(int32(len(body))) {
		le := i
		_ = le
		for le < int32(int32(len(body))) && body[le] != '\n' {
			le++
		}
		ts := lineTrimStart([]byte(body), i, le)
		_ = ts
		if inImport {
			if ts < le && body[ts] == ')' {
				inImport = false
			}
		} else if lineOpensImport([]byte(body), ts, le) {
			if importBlockStaysOpen([]byte(body), ts, le) {
				inImport = true
			}
		} else if identAppears([]byte(body[i:le]), []byte(name)) {
			return true
		}
		i = le + 1
	}
	return false
}

func lineTrimStart(s []byte, i int32, le int32) (t int32) {
	t = i
	for t < le && (s[t] == ' ' || s[t] == '\t' || s[t] == '\r') {
		t++
	}
	return t
}

func lineOpensImport(s []byte, ts int32, le int32) (ok bool) {
	if le-ts < 6 {
		return false
	}
	if s[ts] != 'i' || s[ts+1] != 'm' || s[ts+2] != 'p' || s[ts+3] != 'o' || s[ts+4] != 'r' || s[ts+5] != 't' {
		return false
	}
	return ts+6 == le || !importIdentByte(s[ts+6])
}

func importBlockStaysOpen(s []byte, ts int32, le int32) (ok bool) {
	hasOpen := false
	_ = hasOpen
	hasClose := false
	_ = hasClose
	for k := ts; k < le; k++ {
		if s[k] == '(' {
			hasOpen = true
		}
		if s[k] == ')' {
			hasClose = true
		}
	}
	return hasOpen && !hasClose
}

func identAppears(text []byte, name []byte) (ok bool) {
	n := int32(int32(len(name)))
	_ = n
	if n == 0 || n > int32(int32(len(text))) {
		return false
	}
	for i := int32(0); i+n <= int32(int32(len(text))); i++ {
		matched := true
		_ = matched
		for j := int32(0); j < n; j++ {
			if text[i+j] != name[j] {
				matched = false
				break
			}
		}
		if !matched {
			continue
		}
		if i > 0 && importIdentByte(text[i-1]) {
			continue
		}
		if i+n < int32(int32(len(text))) && importIdentByte(text[i+n]) {
			continue
		}
		return true
	}
	return false
}

func importIdentByte(c byte) (ok bool) {
	if c == '_' {
		return true
	}
	if c >= 'a' && c <= 'z' {
		return true
	}
	if c >= 'A' && c <= 'Z' {
		return true
	}
	return c >= '0' && c <= '9'
}

func (pb *ssaPkgBuilder) buildImportSegScopes() {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).buildImportSegScopes called on nil"))
	}
	pb.segScopes = nil
	pb.segImports = nil

	segs := mxutil.ConcatImportSegs()
	_ = segs
	for si := int32(0); si < int32(len(segs)); si++ {
		seg := segs[si]
		_ = seg
		sc := types.NewScope(pb.pkg.Pkg.Scope)
		_ = sc
		for _, spec := range seg.Specs {
			_ = spec
			path := []byte(mxutil.ExtractQuoted([]byte(spec)))
			_ = path
			if int32(len(path)) == 0 {
				continue
			}
			alias := []byte(importSpecAlias([]byte(spec)))
			_ = alias
			if moxierun.BytesEqual([]byte(alias), moxierun.Lit(".")) {

				dtarget := pb.resolveImportTarget([]byte(path))
				_ = dtarget
				growSegImports(&pb.segImports, segImport{seg: si, path: []byte(path), local: moxierun.Lit("."), dot: true, target: dtarget})
				if dtarget != nil && dtarget.Scope != nil {
					for _, n := range dtarget.Scope.Names() {
						_ = n
						if obj := dtarget.Scope.Lookup([]byte(n)); obj != nil && sc.Lookup([]byte(n)) == nil {
							sc.Insert(obj)
						}
					}
				}
				continue
			}
			if moxierun.BytesEqual([]byte(alias), moxierun.Lit("_")) {
				continue
			}
			target := pb.resolveImportTarget([]byte(path))
			_ = target
			if target == nil {
				continue
			}
			localName := []byte(alias)
			_ = localName
			if int32(len(localName)) == 0 {
				localName = []byte(target.Name)
			}
			if int32(len(localName)) == 0 {
				for i := int32(int32(len(path)) - 1); i >= 0; i-- {
					if path[i] == '/' {
						localName = []byte(path[i+1:])
						break
					}
				}
				if int32(len(localName)) == 0 {
					localName = []byte(path)
				}
			}
			sc.Insert(func() types.Object {
				__moxie_recv := types.NewPkgName(nil, []byte(localName), target)
				_ = __moxie_recv
				return __moxie_recv.Object()
			}())
			growSegImports(&pb.segImports, segImport{seg: si, path: []byte(path), local: []byte(localName)})
		}
		growSegScopes(&pb.segScopes, segScope{outStart: seg.OutStart, scope: sc})
	}
}

func importSpecAlias(spec []byte) (s []byte) {
	for i := int32(0); i < int32(int32(len(spec))); i++ {
		if spec[i] == '"' {
			return []byte(mxutil.TrimSpace([]byte(spec[:i])))
		}
	}
	return moxierun.Lit("")
}

func (pb *ssaPkgBuilder) resolveImportTarget(path []byte) (t *types.TCPackage) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).resolveImportTarget called on nil"))
	}
	impPkg := (*SSAPackage)(pb.prog.ImportedPackage([]byte(path)))
	_ = impPkg
	if impPkg != nil && impPkg.Pkg != nil {
		return impPkg.Pkg
	}
	if si := cctx.universe.Registry.SlotOf([]byte(path)); si >= 0 {
		return cctx.universe.Registry.RowAt(si)
	}
	return nil
}

func (pb *ssaPkgBuilder) declScope(d syntax.Decl) (sc *types.Scope) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).declScope called on nil"))
	}

	if cctx != nil && d.KindOf() == syntax.DeclFunc {
		if fd, isFn := syntax.AsFuncDecl(d); isFn && fd != nil {
			if cctx.synthFuncs.Has(unsafe.Pointer(fd)) {
				return pb.injScope
			}
		}
	}
	if int32(len(pb.segScopes)) == 0 {
		return pb.curFileScope
	}

	line := int32(0)
	_ = line
	switch d.KindOf() {
	case syntax.DeclImport:
		dd, _ := syntax.AsImportDecl(d)
		dp := dd.Pos()
		line = int32(dp.Line())
	case syntax.DeclConst:
		dd, _ := syntax.AsConstDecl(d)
		dp := dd.Pos()
		line = int32(dp.Line())
	case syntax.DeclType:
		dd, _ := syntax.AsTypeDecl(d)
		dp := dd.Pos()
		line = int32(dp.Line())
	case syntax.DeclVar:
		dd, _ := syntax.AsVarDecl(d)
		dp := dd.Pos()
		line = int32(dp.Line())
	case syntax.DeclFunc:
		dd, _ := syntax.AsFuncDecl(d)
		dp := dd.Pos()
		line = int32(dp.Line())
	}

	var best *types.Scope
	_ = best
	for i := int32(0); i < int32(len(pb.segScopes)); i++ {
		if pb.segScopes[i].outStart <= line {
			best = pb.segScopes[i].scope
		}
	}
	return best
}

func (pb *ssaPkgBuilder) registerImportsAndTypes(f *syntax.File) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).registerImportsAndTypes called on nil"))
	}
	for _, d := range f.DeclList {
		_ = d
		if d.IsNil() {
			continue
		}
		pb.curFileScope = pb.declScope(d)
		switch d.KindOf() {
		case syntax.DeclImport:
			dd, _ := syntax.AsImportDecl(d)
			pb.registerImport(dd)
		case syntax.DeclType:
			dd, _ := syntax.AsTypeDecl(d)
			pb.registerType(dd)
		default:
		}
	}
}

func (pb *ssaPkgBuilder) registerFile(f *syntax.File) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).registerFile called on nil"))
	}
	for _, d := range f.DeclList {
		_ = d
		pb.curFileScope = pb.declScope(d)
		switch d.KindOf() {
		case syntax.DeclFunc:
			dd, _ := syntax.AsFuncDecl(d)

			checkNamedReturns(dd, []byte(pb.pkg.Pkg.Path))
			pb.registerFunc(dd)
		case syntax.DeclVar:
			dd, _ := syntax.AsVarDecl(d)
			pb.registerVar(dd)
		case syntax.DeclConst:
			dd, _ := syntax.AsConstDecl(d)
			pb.registerConst(dd)
		}
	}
}

func (pb *ssaPkgBuilder) registerImport(d *syntax.ImportDecl) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).registerImport called on nil"))
	}
	if d.Path == nil {
		return
	}
	path := []byte(d.Path.Value)
	_ = path
	if int32(len(path)) >= 2 && path[0] == '"' {
		path = []byte(path[1 : int32(len(path))-1])
	}
	localName := moxierun.Lit("")
	_ = localName
	if d.LocalPkgName != nil {
		localName = []byte(d.LocalPkgName.Value)
	}
	target := pb.resolveImportTarget([]byte(path))
	_ = target
	if target == nil {
		return
	}

	if int32(len(localName)) == 0 {
		localName = []byte(target.Name)
	}
	if int32(len(localName)) == 0 {
		for i := int32(int32(len(path)) - 1); i >= 0; i-- {
			if path[i] == '/' {
				localName = []byte(path[i+1:])
				break
			}
		}
		if int32(len(localName)) == 0 {
			localName = []byte(path)
		}
	}
	if moxierun.BytesEqual(localName, moxierun.Lit(".")) || moxierun.BytesEqual(localName, moxierun.Lit("_")) {
		return
	}

	tcp := pb.pkg.Pkg
	_ = tcp
	found := false
	_ = found
	for _, ip := range tcp.Imports {
		_ = ip
		if ip == target {
			found = true
			break
		}
	}
	if !found {
		growTCPackages(&tcp.Imports, target)
	}
	pn := types.NewPkgName(nil, localName, target)
	_ = pn

	if pb.curFileScope != nil {
		pb.curFileScope.Insert(pn.Object())
	}
}

func pkgResolveTypeAST(pkg *SSAPackage, e syntax.Expr) (t types.Type) {
	if e.IsNil() {
		return nil
	}
	switch e.KindOf() {
	case syntax.ExprName:
		ev, _ := syntax.AsName(e)
		if _, obj := types.Universe.LookupParent([]byte(ev.Value)); obj != nil {
			if tn := types.AsTypeName(obj); tn != nil {
				return tn.Typ
			}
		}
		if pkg != nil {
			obj := pkg.Pkg.Scope.Lookup([]byte(ev.Value))
			_ = obj
			if tn := types.AsTypeName(obj); tn != nil {
				return tn.Typ
			}
		}
	case syntax.ExprOperation:
		ev, _ := syntax.AsOperation(e)
		if ev.Y.IsNil() && ev.Op == token.Mul {
			base := pkgResolveTypeAST(pkg, ev.X)
			_ = base
			if base != nil {
				return func() types.Type {
					__moxie_recv := types.NewPointer(base)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
			}
		}
	case syntax.ExprArrayType:
		ev, _ := syntax.AsArrayType(e)
		if arrayTypeRemoved([]byte(pkg.Pkg.Path), ev.Pos()) {
			return nil
		}
		elem := pkgResolveTypeAST(pkg, ev.Elem)
		if elem != nil {
			n := int64(-1)
			_ = n
			if lit, ok := syntax.AsBasicLit(ev.Len); ok {
				n = ssaParseInt64([]byte(lit.Value))
			}
			return func() types.Type {
				__moxie_recv := types.NewArray(elem, n)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprSliceType:
		ev, _ := syntax.AsSliceType(e)
		elem := pkgResolveTypeAST(pkg, ev.Elem)
		if elem != nil {
			if b := types.AsBasic(elem); b != nil && (b.Kind == types.Uint8) {
				return types.Typ[types.TCString].Type()
			}
			return func() types.Type {
				__moxie_recv := types.NewSlice(elem)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprMapType:
		ev, _ := syntax.AsMapType(e)
		key := pkgResolveTypeAST(pkg, ev.Key)
		val := pkgResolveTypeAST(pkg, ev.Value)
		if key != nil && val != nil {
			bad, name := mapKeyInvalid(key)
			_ = bad
			_ = name
			if bad {
				addCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("invalid map key type "), []byte(name), moxierun.Lit(": "), []byte(genSiteString(ev.Key.Pos()))}))
			}
			return func() types.Type {
				__moxie_recv := types.NewTCMap(key, val)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprFuncType:
		ev, _ := syntax.AsFuncType(e)
		return func() types.Type {
			__moxie_recv := pkgResolveSigAST(pkg, ev)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	case syntax.ExprSelector:
		ev, _ := syntax.AsSelectorExpr(e)
		if x, ok := syntax.AsName(ev.X); ok {
			pn := types.AsPkgName(pkg.Pkg.Scope.Lookup([]byte(x.Value)))
			_ = pn
			if pn != nil && pn.Imported != nil {
				sel := pn.Imported.Scope.Lookup([]byte(ev.Sel.Value))
				_ = sel
				if tn := types.AsTypeName(sel); tn != nil {
					return tn.Typ
				}
			}
		}
	case syntax.ExprInterfaceType:
		ev, _ := syntax.AsInterfaceType(e)
		return func() types.Type {
			__moxie_recv := resolveInterfaceFromAST(ev)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	case syntax.ExprDots:
		ev, _ := syntax.AsDotsType(e)
		elem := pkgResolveTypeAST(pkg, ev.Elem)
		if elem != nil {
			if b := types.AsBasic(elem); b != nil && (b.Kind == types.Uint8) {
				return types.Typ[types.TCString].Type()
			}
			return func() types.Type {
				__moxie_recv := types.NewSlice(elem)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}

		addCompileError(moxierun.Concat(moxierun.Lit("undefined: "), []byte(typeExprName(ev.Elem))))
		return nil
	}
	return nil
}

func pkgResolveSigAST(pkg *SSAPackage, ft *syntax.FuncType) (s *types.Signature) {
	if ft == nil {
		return nil
	}
	var params varList
	_ = params
	for _, p := range ft.ParamList {
		_ = p
		typ := pkgResolveTypeAST(pkg, p.Type)
		_ = typ
		pname := moxierun.Lit("")
		_ = pname
		if p.Name != nil {
			pname = []byte(p.Name.Value)
		}
		params.add(types.NewTCVar(nil, pname, typ))
	}
	var results varList
	_ = results
	for _, r := range ft.ResultList {
		_ = r
		typ := pkgResolveTypeAST(pkg, r.Type)
		_ = typ
		rname := moxierun.Lit("")
		_ = rname
		if r.Name != nil {
			rname = []byte(r.Name.Value)
		}
		results.add(types.NewTCVar(nil, rname, typ))
	}
	variadic := false
	_ = variadic
	if int32(len(ft.ParamList)) > 0 {
		if _, ok := syntax.AsDotsType(ft.ParamList[int32(len(ft.ParamList))-1].Type); ok {
			variadic = true
		}
	}
	var pTuple, rTuple *types.Tuple
	_ = pTuple
	_ = rTuple
	if int32(len(params)) > 0 {
		pTuple = types.NewTuple(params...)
	}
	if int32(len(results)) > 0 {
		rTuple = types.NewTuple(results...)
	}
	return types.NewSignature(nil, pTuple, rTuple, variadic)
}

func initMemberName(n int32) (s []byte) {
	if n <= 0 {
		return moxierun.Lit("init")
	}
	return []byte(moxierun.Concat(moxierun.Lit("init$"), []byte(simpleItoa(n))))
}

func (pb *ssaPkgBuilder) registerFunc(d *syntax.FuncDecl) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).registerFunc called on nil"))
	}
	if int32(len(d.TParamList)) > 0 {
		return
	}
	if d.Recv != nil {

		recvName := []byte(ssaRecvTypeName(d.Recv))
		_ = recvName
		if int32(len(recvName)) != 0 && !moxierun.BytesEqual([]byte(d.Name.Value), moxierun.Lit("_")) {
			key := moxierun.ConcatN([][]byte{moxierun.Lit("method "), []byte(recvName), moxierun.Lit("."), []byte(d.Name.Value)})
			_ = key
			if moxierun.BytesEqual(pb.declared.used, nil) {
				pb.declared = newStrSetGrow(runtime.CurrentArena())
			}
			if pb.declared.has(key) {
				addCompileError(moxierun.Concat([]byte(key), moxierun.Lit(" already declared")))
				return
			}
			pb.declared.add(key)
		}
		pb.registerMethod(d)
		return
	}
	declName := []byte(d.Name.Value)
	_ = declName
	if moxierun.BytesEqual([]byte(declName), moxierun.Lit("init")) {

		declName = []byte(initMemberName(int32(int32(len(pb.initFns)))))
	}

	if !moxierun.BytesEqual([]byte(d.Name.Value), moxierun.Lit("_")) && !moxierun.BytesEqual([]byte(d.Name.Value), moxierun.Lit("init")) {
		if moxierun.BytesEqual(pb.declared.used, nil) {
			pb.declared = newStrSetGrow(runtime.CurrentArena())
		}
		if pb.declared.has([]byte(d.Name.Value)) {
			addCompileError(moxierun.Concat([]byte(d.Name.Value), moxierun.Lit(" redeclared in this block")))
			return
		}
		pb.declared.add([]byte(d.Name.Value))
	}
	var obj *types.TCFunc
	_ = obj
	if o := pb.pkg.Pkg.Scope.Lookup([]byte(d.Name.Value)); o != nil {
		obj = types.AsTCFunc(o)
	}
	var sig *types.Signature
	_ = sig
	if obj != nil {
		sig = types.AsSignature(obj.Typ)
	}
	if sig == nil && d.Type != nil {
		sig = pkgResolveSigAST(pb.pkg, d.Type)
	}
	fn := &SSAFunction{kind: ValKindFunc, name: []byte(declName), object: obj, Signature: bindSignature(sig), pos: 0, Pkg: pb.pkg, Prog: pb.prog}
	_ = fn
	if ename, ok := pairGet(cctx.compileExportMap, []byte(d.Name.Value)); ok {
		fn.externalSymbol = []byte(ename)
		fn.isExternC = true
	}
	if d.Body == nil && isNoContextExtern([]byte(pb.pkg.Pkg.Path), []byte(d.Name.Value)) {
		fn.isExternC = true
	}
	pb.pkg.SetMember([]byte(fn.name), newMemberFunc(fn))
	if moxierun.BytesEqual([]byte(d.Name.Value), moxierun.Lit("init")) {
		pb.initFns = moxierun.Push(pb.initFns, fn)
	}
}

func checkInitStmt(s syntax.Stmt) (sv []byte) {
	switch s.KindOf() {
	case syntax.StmtSelect:
		ss, _ := syntax.AsSelectStmt(s)
		_ = ss
		return moxierun.Lit("select{} not allowed in init()")
	case syntax.StmtBlock:
		ss, _ := syntax.AsBlockStmt(s)
		for _, sub := range ss.List {
			_ = sub
			if err := []byte(checkInitStmt(sub)); int32(len(err)) != 0 {
				return []byte(err)
			}
		}
	case syntax.StmtIf:
		ss, _ := syntax.AsIfStmt(s)
		if ss.Then != nil {
			if err := []byte(checkInitStmt(ss.Then.AsStmt())); int32(len(err)) != 0 {
				return []byte(err)
			}
		}
		if !ss.Else.IsNil() {
			if err := []byte(checkInitStmt(ss.Else)); int32(len(err)) != 0 {
				return []byte(err)
			}
		}
	case syntax.StmtFor:
		ss, _ := syntax.AsForStmt(s)
		if ss.Body != nil {
			if err := []byte(checkInitStmt(ss.Body.AsStmt())); int32(len(err)) != 0 {
				return []byte(err)
			}
		}
	case syntax.StmtSwitch:
		ss, _ := syntax.AsSwitchStmt(s)
		for _, cc := range ss.Body {
			_ = cc
			for _, sub := range cc.Body {
				_ = sub
				if err := []byte(checkInitStmt(sub)); int32(len(err)) != 0 {
					return []byte(err)
				}
			}
		}
	case syntax.StmtExpr:
		ss, _ := syntax.AsExprStmt(s)
		if err := []byte(checkInitExpr(ss.X)); int32(len(err)) != 0 {
			return []byte(err)
		}
	}
	return moxierun.Lit("")
}

func checkInitExpr(x syntax.Expr) (s []byte) {
	if x.IsNil() {
		return moxierun.Lit("")
	}
	if c, ok := syntax.AsCallExpr(x); ok {
		if n, ok2 := syntax.AsName(c.Fun); ok2 && moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("spawn")) {
			return moxierun.Lit("spawn() not allowed in init()")
		}
	}
	return moxierun.Lit("")
}

func isNoContextExtern(pkg []byte, name []byte) (ok bool) {
	if moxierun.BytesEqual([]byte(pkg), moxierun.Lit("internal/runtime/syscall")) && moxierun.BytesEqual([]byte(name), moxierun.Lit("Syscall6")) {
		return true
	}
	if moxierun.BytesEqual([]byte(pkg), moxierun.Lit("syscall")) {
		switch {
		case moxierun.BytesEqual([]byte(name), moxierun.Lit("runtime_entersyscall")), moxierun.BytesEqual([]byte(name), moxierun.Lit("runtime_exitsyscall")), moxierun.BytesEqual([]byte(name), moxierun.Lit("Exit")), moxierun.BytesEqual([]byte(name), moxierun.Lit("Getpagesize")), moxierun.BytesEqual([]byte(name), moxierun.Lit("gettimeofday")), moxierun.BytesEqual([]byte(name), moxierun.Lit("runtime_BeforeExec")), moxierun.BytesEqual([]byte(name), moxierun.Lit("runtime_AfterExec")), moxierun.BytesEqual([]byte(name), moxierun.Lit("runtime_BeforeFork")), moxierun.BytesEqual([]byte(name), moxierun.Lit("runtime_AfterFork")), moxierun.BytesEqual([]byte(name), moxierun.Lit("runtime_AfterForkInChild")):
			return true
		}
	}
	if moxierun.BytesEqual([]byte(pkg), moxierun.Lit("os")) {
		switch {
		case moxierun.BytesEqual([]byte(name), moxierun.Lit("putchar")), moxierun.BytesEqual([]byte(name), moxierun.Lit("getchar")), moxierun.BytesEqual([]byte(name), moxierun.Lit("buffered")), moxierun.BytesEqual([]byte(name), moxierun.Lit("gosched")), moxierun.BytesEqual([]byte(name), moxierun.Lit("runtime_args")):
			return true
		}
	}
	return false
}

func (pb *ssaPkgBuilder) registerMethod(d *syntax.FuncDecl) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).registerMethod called on nil"))
	}
	if !ssaRecvIsPtr(d.Recv) && isUserPackagePath([]byte(restrictPath([]byte(pb.pkg.Pkg.Path)))) {

		if !pb.recvValueAggregate(d.Recv) {
			addCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("value receiver is not allowed: use pointer receiver (*"), []byte(ssaRecvTypeName(d.Recv)), moxierun.Lit(")")}))
			return
		}
	}
	recvTypeName := []byte(ssaRecvTypeName(d.Recv))
	_ = recvTypeName
	if int32(len(recvTypeName)) == 0 {
		return
	}

	mangledName := moxierun.ConcatN([][]byte{moxierun.Lit("(*"), []byte(recvTypeName), moxierun.Lit(")."), []byte(d.Name.Value)})
	_ = mangledName
	var obj *types.TCFunc
	_ = obj
	obj = pb.findMethod([]byte(recvTypeName), []byte(d.Name.Value))
	var sig *types.Signature
	_ = sig
	if obj != nil {
		sig = types.AsSignature(obj.Typ)
	}
	if sig == nil && d.Type != nil {
		sig = pkgResolveSigAST(pb.pkg, d.Type)
	}
	if sig == nil {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("WARN: nil sig for method "), []byte(mangledName), moxierun.Lit("\n")}))
	}
	fn := &SSAFunction{kind: ValKindFunc, name: mangledName, object: obj, Signature: bindSignature(sig), pos: 0, Pkg: pb.pkg, Prog: pb.prog}
	_ = fn
	pb.pkg.SetMember(mangledName, newMemberFunc(fn))
}

func ssaRecvTypeName(recv *syntax.Field) (s []byte) {
	if recv == nil {
		return moxierun.Lit("")
	}
	switch recv.Type.KindOf() {
	case syntax.ExprName:
		t, _ := syntax.AsName(recv.Type)
		return []byte(t.Value)
	case syntax.ExprIndex:
		t, _ := syntax.AsIndexExpr(recv.Type)

		return []byte(ssaRecvTypeName(&syntax.Field{Type: t.X}))
	case syntax.ExprOperation:
		t, _ := syntax.AsOperation(recv.Type)
		if t.Y.IsNil() && t.Op == token.Mul {
			switch t.X.KindOf() {
			case syntax.ExprName:
				x, _ := syntax.AsName(t.X)
				return []byte(x.Value)
			case syntax.ExprIndex:
				x, _ := syntax.AsIndexExpr(t.X)
				return []byte(ssaRecvTypeName(&syntax.Field{Type: x.X}))
			}
		}
	}
	return moxierun.Lit("")
}

func ssaRecvIsGeneric(recv *syntax.Field) (ok bool) {
	if recv == nil {
		return false
	}
	t := recv.Type
	_ = t
	if op, ok2 := syntax.AsOperation(t); ok2 && op.Y.IsNil() && op.Op == token.Mul {
		t = op.X
	}
	_, isIdx := syntax.AsIndexExpr(t)
	_ = isIdx
	return isIdx
}

func ssaRecvIsPtr(recv *syntax.Field) (ok bool) {
	if recv == nil {
		return false
	}
	if op, ok2 := syntax.AsOperation(recv.Type); ok2 {
		return op.Y.IsNil() && op.Op == token.Mul
	}
	return false
}

func (pb *ssaPkgBuilder) recvValueAggregate(recv *syntax.Field) (ok bool) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).recvValueAggregate called on nil"))
	}
	name := []byte(ssaRecvTypeName(recv))
	_ = name
	if int32(len(name)) == 0 {
		return false
	}
	obj := pb.pkg.Pkg.Scope.Lookup([]byte(name))
	_ = obj
	if obj == nil && types.Universe != nil {
		obj = types.Universe.Lookup([]byte(name))
	}
	tn := types.AsTypeName(obj)
	_ = tn
	isTN := tn != nil
	_ = isTN
	if !isTN || tn.Typ == nil {
		return false
	}
	return isNamedAggregate(tn.Typ)
}

func isNamedAggregate(t types.Type) (ok bool) {
	named := types.AsNamed(t)
	_ = named
	isN := named != nil
	_ = isN
	if !isN || named == nil {
		return false
	}
	if types.AsSlice(types.SafeUnderlying(named.Type())) != nil {
		return true
	}
	if types.AsTCMap(types.SafeUnderlying(named.Type())) != nil {
		return true
	}
	return false
}

func (pb *ssaPkgBuilder) findMethod(typeName []byte, methodName []byte) (t *types.TCFunc) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).findMethod called on nil"))
	}
	obj := pb.pkg.Pkg.Scope.Lookup([]byte(typeName))
	_ = obj
	if obj == nil && types.Universe != nil {
		obj = types.Universe.Lookup([]byte(typeName))
	}
	if obj == nil {
		return nil
	}
	tn := types.AsTypeName(obj)
	_ = tn
	ok := tn != nil
	_ = ok
	if !ok {
		return nil
	}
	if tt := types.AsNamed(tn.Typ); tt != nil {
		for i := int32(0); i < tt.NumMethods(); i++ {
			m := tt.Method(i)
			_ = m
			if moxierun.BytesEqual([]byte(m.Name), []byte(methodName)) {
				return m
			}
		}
	}
	if tt := types.AsBasic(tn.Typ); tt != nil {
		for i := int32(0); i < tt.NumMethods(); i++ {
			m := tt.Method(i)
			_ = m
			if moxierun.BytesEqual([]byte(m.Name), []byte(methodName)) {
				return m
			}
		}
	}
	return nil
}

func (pb *ssaPkgBuilder) registerVar(d *syntax.VarDecl) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).registerVar called on nil"))
	}
	for _, name := range d.NameList {
		_ = name
		var obj *types.TCVar
		_ = obj
		if o := pb.pkg.Pkg.Scope.Lookup([]byte(name.Value)); o != nil {
			obj = types.AsTCVar(o)
		}

		pb.pkg.SetMember([]byte(name.Value), newMemberGlobal(newSSAGlobal(pb.pkg, []byte(name.Value), obj, varDeclType(pb.pkg, d, obj))))
	}
	if !d.Values.IsNil() {
		growVarDecls(&pb.varInits, d)
		pb.varInitScopes.set(unsafe.Pointer(d), pb.curFileScope)
	}
}

func newSSAParameter(name []byte, typ types.Type, pos int32, parent *SSAFunction) (p unsafe.Pointer) {
	return unsafe.Pointer(&SSAParameter{kind: ValKindParam, name: []byte(name), typ: typ, pos: pos, parent: parent})
}

func varDeclType(p *SSAPackage, d *syntax.VarDecl, obj *types.TCVar) (typ types.Type) {
	if obj != nil {
		typ = obj.Typ
	}
	if typ == nil && !d.Type.IsNil() {
		typ = pkgResolveTypeAST(p, d.Type)
	}
	if typ == nil && !d.Values.IsNil() {
		typ = pkgResolveTypeAST(p, d.Values)
	}
	return typ
}

func ptrTypeOf(t types.Type, what []byte) (out types.Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("package member has no type: "), []byte(what)))
	}

	return durableForMember(func() types.Type {
		__moxie_recv := types.NewPointer(t)
		_ = __moxie_recv
		return __moxie_recv.Type()
	}())
}

func newSSAGlobal(p *SSAPackage, name []byte, obj *types.TCVar, typ types.Type) (g *SSAGlobal) {
	return &SSAGlobal{kind: ValKindGlobal, name: []byte(name), object: obj, typ: ptrTypeOf(typ, []byte(name)), pos: 0, pkg: p}
}

func (pb *ssaPkgBuilder) registerType(d *syntax.TypeDecl) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).registerType called on nil"))
	}
	var obj *types.TypeName
	_ = obj
	if o := pb.pkg.Pkg.Scope.Lookup([]byte(d.Name.Value)); o != nil {
		obj = types.AsTypeName(o)
	}
	if obj == nil {
		underlying := pkgResolveTypeAST(pb.pkg, d.Type)
		_ = underlying
		if underlying == nil {
			underlying = func() types.Type {
				__moxie_recv := types.NewTCStruct(nil, nil)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
		named := types.NewNamed(types.NewTypeName(pb.pkg.Pkg, []byte(d.Name.Value), nil), underlying)
		_ = named
		named.Obj.Typ = named.Type()
		pb.pkg.Pkg.Scope.Insert(named.Obj.Object())
		obj = named.Obj
	}
	t := &SSAType_{object: obj, pkg: pb.pkg}
	_ = t
	pb.pkg.SetMember([]byte(d.Name.Value), newMemberType(t))
}

func (pb *ssaPkgBuilder) registerConst(d *syntax.ConstDecl) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).registerConst called on nil"))
	}
	for _, name := range d.NameList {
		_ = name
		var obj *types.TCConst
		_ = obj
		if o := pb.pkg.Pkg.Scope.Lookup([]byte(name.Value)); o != nil {
			obj = types.AsTCConst(o)
		}
		if obj == nil {
			continue
		}
		c := &SSANamedConst{object: obj, Value: &SSAConst{kind: ValKindConst, typ: obj.Typ, val: localizeConstVal(obj.Val, obj.Typ)}, pkg: pb.pkg}
		_ = c
		pb.pkg.SetMember([]byte(name.Value), newMemberConst(c))
	}
}

func (pb *ssaPkgBuilder) prepareBodies(files []*syntax.File) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).prepareBodies called on nil"))
	}
	initN := int32(0)
	_ = initN
	for _, f := range files {
		_ = f
		if f == nil {
			continue
		}
		for _, d := range f.DeclList {
			_ = d
			fd, ok := syntax.AsFuncDecl(d)
			_ = fd
			_ = ok
			if !ok {
				continue
			}
			name := []byte(bodyMemberName(fd))
			_ = name
			if moxierun.BytesEqual([]byte(name), moxierun.Lit("init")) {

				name = []byte(initMemberName(initN))
				initN++
			}
			if int32(len(name)) == 0 || pb.pkg.Members.isNone([]byte(name)) {
				continue
			}
			pb.funcDecls.set([]byte(name), fd)
		}
	}
	pb.curFileScope = nil
	pb.prepareVarInits()
}

func bodyMemberName(d *syntax.FuncDecl) (name []byte) {
	if d == nil || d.Name == nil || d.Body == nil {
		return moxierun.Lit("")
	}
	if int32(len(d.TParamList)) > 0 {
		return moxierun.Lit("")
	}
	if d.Recv != nil && ssaRecvIsGeneric(d.Recv) {
		return moxierun.Lit("")
	}
	name = []byte(d.Name.Value)
	if d.Recv != nil {
		rtn := []byte(ssaRecvTypeName(d.Recv))
		_ = rtn
		if int32(len(rtn)) != 0 {
			name = moxierun.ConcatN([][]byte{moxierun.Lit("(*"), []byte(rtn), moxierun.Lit(")."), []byte(d.Name.Value)})
		}
	}
	return []byte(name)
}

func (pb *ssaPkgBuilder) prepareVarInits() {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).prepareVarInits called on nil"))
	}
	if int32(len(pb.varInits)) == 0 && int32(len(pb.initFns)) == 0 {
		return
	}
	if pb.funcDecls.get(moxierun.Lit("main")) != nil {
		initSig := types.NewSignature(nil, types.NewTuple(), types.NewTuple(), false)
		_ = initSig
		initFn := &SSAFunction{kind: ValKindFunc, name: moxierun.Lit("__varinit"), Signature: bindSignature(initSig), Pkg: pb.pkg, Prog: pb.prog}
		_ = initFn
		pb.pkg.SetMember(moxierun.Lit("__varinit"), newMemberFunc(initFn))
		pb.hasBody.add(moxierun.Lit("__varinit"))
		return
	}
	if pb.pkg.Members.isNone(moxierun.Lit("main")) {
		sig := types.NewSignature(nil, types.NewTuple(), types.NewTuple(), false)
		_ = sig

		pos := int32(0)
		_ = pos
		if int32(len(pb.varInits)) > 0 && pb.varInits[0] != nil {
			pos = int32(func() uint32 {
				__moxie_recv := pb.varInits[0].Pos()
				_ = __moxie_recv
				return __moxie_recv.Line()
			}())
		}
		mainFn := &SSAFunction{kind: ValKindFunc, name: moxierun.Lit("main"), Signature: bindSignature(sig), pos: pos, Pkg: pb.pkg, Prog: pb.prog}
		_ = mainFn
		pb.pkg.SetMember(moxierun.Lit("main"), newMemberFunc(mainFn))
	}
	pb.hasBody.add(moxierun.Lit("main"))
}

func (pb *ssaPkgBuilder) buildBody(name []byte) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).buildBody called on nil"))
	}
	if f := (*SSAFunction)(pb.pkg.Func([]byte(name))); f != nil && f.Blocks != nil {

		return
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("__varinit")) {
		pb.buildVarInitBody()
		return
	}
	if d := pb.funcDecls.get([]byte(name)); d != nil {
		pb.curFileScope = pb.declScope(syntax.NewDecl(unsafe.Pointer(d), syntax.DeclFunc))
		pb.buildFunc(d, []byte(name))
		pb.curFileScope = nil

		if pb.hasBody.has(moxierun.Lit("__varinit")) {
			if moxierun.BytesEqual([]byte(name), moxierun.Lit("main")) && !moxierun.BytesEqual([]byte(pb.pkg.Pkg.Path), moxierun.Lit("runtime")) {
				pb.injectVarInitCalls(moxierun.Lit("main"))
			} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("domainVarsHook")) && moxierun.BytesEqual([]byte(pb.pkg.Pkg.Path), moxierun.Lit("runtime")) {
				pb.injectVarInitCalls(moxierun.Lit("domainVarsHook"))
			} else if moxierun.BytesEqual([]byte(name), moxierun.Lit("pkgVarInit")) && !moxierun.BytesEqual([]byte(pb.pkg.Pkg.Path), moxierun.Lit("runtime")) {

				pb.injectVarInitCalls(moxierun.Lit("pkgVarInit"))
			}
		}
		return
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("main")) && pb.hasBody.has(moxierun.Lit("main")) {
		pb.buildSyntheticMain()
	}
}

func (pb *ssaPkgBuilder) buildVarInitStores(fb *ssaFuncBuilder) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).buildVarInitStores called on nil"))
	}
	for _, d := range pb.varInits {
		_ = d
		if d.Values.IsNil() {
			continue
		}
		fb.fileScope = pb.varInitScopes.get(unsafe.Pointer(d))
		var rhs SSAValue
		_ = rhs
		rhsBuilt := false
		_ = rhsBuilt

		var multiVals []SSAValue
		_ = multiVals
		if vl, isList := syntax.AsListExpr(d.Values); isList && int32(len(d.NameList)) > 1 && int32(len(vl.ElemList)) == int32(len(d.NameList)) {
			multiVals = make([]SSAValue, int32(len(vl.ElemList)))
			for mi := int32(0); mi < int32(len(vl.ElemList)); mi++ {
				multiVals[mi] = fb.buildExpr(vl.ElemList[mi])
			}
		}
		for __moxie_i, name := range d.NameList {
			_ = __moxie_i
			_ = name
			var ni int32 = int32(__moxie_i)
			_ = ni
			if moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("_")) {
				continue
			}
			if fb.tryConstArrayMemcpy(exprName(name), d.Values) {
				continue
			}
			if multiVals != nil && ni < int32(len(multiVals)) {
				if ssaIsNil(multiVals[ni]) {
					break
				}
				if d.Type.IsNil() {
					fb.checkBindingRepr([]byte(name.Value), multiVals[ni])
				}
				fb.buildStore(exprName(name), multiVals[ni])
				continue
			}
			if !rhsBuilt {
				rhs = fb.buildExpr(d.Values)
				rhsBuilt = true
				if d.Type.IsNil() {

					fb.curLine = int32(func() uint32 {
						__moxie_recv := d.Pos()
						_ = __moxie_recv
						return __moxie_recv.Line()
					}())
					fb.checkBindingRepr([]byte(name.Value), rhs)
				}
			}
			if ssaIsNil(rhs) {
				break
			}
			fb.buildStore(exprName(name), rhs)
		}
	}
}

func (pb *ssaPkgBuilder) buildVarInitBody() {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).buildVarInitBody called on nil"))
	}
	fn := (*SSAFunction)(pb.pkg.Func(moxierun.Lit("__varinit")))
	_ = fn
	if fn == nil {
		return
	}
	fb := newSSAFuncBuilder(fn)
	_ = fb
	fb.currentBlock = (*SSABasicBlock)(fb.newBlock(moxierun.Lit("entry")))
	pb.buildVarInitStores(fb)
	fb.emit(func() SSAInstruction {
		__moxie_recv := (&SSAReturn{})
		_ = __moxie_recv
		return __moxie_recv.toInstr()
	}())
}

func (pb *ssaPkgBuilder) buildSyntheticMain() {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).buildSyntheticMain called on nil"))
	}
	fn := (*SSAFunction)(pb.pkg.Func(moxierun.Lit("main")))
	_ = fn
	if fn == nil {
		return
	}
	fb := newSSAFuncBuilder(fn)
	_ = fb
	fb.currentBlock = (*SSABasicBlock)(fb.newBlock(moxierun.Lit("entry")))
	pb.buildVarInitStores(fb)

	for _, ifn := range pb.initFns {
		_ = ifn
		callInit := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(ifn))}}
		_ = callInit
		ssaTag(unsafe.Pointer(callInit), instrCall)
		callInit.name = moxierun.Lit("pinit")
		fb.emit(callInit.toInstr())
	}
	fb.emit(func() SSAInstruction {
		__moxie_recv := (&SSAReturn{})
		_ = __moxie_recv
		return __moxie_recv.toInstr()
	}())
}

func (pb *ssaPkgBuilder) injectVarInitCalls(fnName []byte) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).injectVarInitCalls called on nil"))
	}
	fn := (*SSAFunction)(pb.pkg.Func([]byte(fnName)))
	_ = fn
	if fn == nil || int32(len(fn.Blocks)) == 0 {
		return
	}
	initFn := (*SSAFunction)(pb.pkg.Func(moxierun.Lit("__varinit")))
	_ = initFn
	if initFn == nil {
		return
	}
	pre := instrList{}
	_ = pre
	callInstr := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(initFn))}}
	_ = callInstr
	ssaTag(unsafe.Pointer(callInstr), instrCall)
	callInstr.name = moxierun.Lit("vinit")
	pre.add(callInstr.toInstr())
	for _, ifn := range pb.initFns {
		_ = ifn
		callInit := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(ifn))}}
		_ = callInit
		ssaTag(unsafe.Pointer(callInit), instrCall)
		callInit.name = moxierun.Lit("pinit")
		pre.add(callInit.toInstr())
	}
	oldEntry := fn.Blocks[0]
	_ = oldEntry
	n := int32(int32(len(oldEntry.Instrs)))
	_ = n
	pn := int32(int32(len(pre)))
	_ = pn
	combined := make([]SSAInstruction, n+pn)
	_ = combined
	for i := int32(0); i < pn; i++ {
		combined[i] = pre[i]
	}
	for i := int32(0); i < n; i++ {
		combined[i+pn] = oldEntry.Instrs[i]
	}
	oldEntry.Instrs = combined
}

func ssaProbeTick(name []byte) {
	net := runtime.SysMapNet()
	_ = net
	if net < cctx.ssaProbeNet+(32<<20) {
		return
	}
	cctx.ssaProbeNet = net
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    SSA mem fn="), []byte(name), moxierun.Lit(" net="), []byte(simpleItoa(int32(net >> 20))), moxierun.Lit("MB acap="), []byte(simpleItoa(int32(runtime.LiveArenaCap() >> 20))), moxierun.Lit("MB rss="), []byte(simpleItoa(int32(rssKB() / 1024))), moxierun.Lit("MB\n")}))
}

type funcTraceState struct {
	loaded bool
	on     bool
	name   []byte
	ninstr int64
	nstmt  int64
	last   int64
}

var funcTrace *funcTraceState = &funcTraceState{}

func funcTraceOn() (on bool) {
	if !funcTrace.loaded {
		funcTrace.on = int32(len(getenv(moxierun.Lit("MOXIE_FUNC_TRACE")))) != 0
		funcTrace.loaded = true
	}
	return funcTrace.on
}

func funcTraceBegin(name []byte) {
	if !funcTraceOn() {
		return
	}
	funcTrace.name = []byte(name)
	funcTrace.ninstr = 0
	funcTrace.nstmt = 0
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    BF> "), []byte(name), moxierun.Lit("\n")}))
}

func funcTraceWatch() {
	if !funcTraceOn() {
		return
	}
	now := runtime.NowNano()
	_ = now
	if funcTrace.last != 0 && now-funcTrace.last < 30000000000 {
		return
	}
	funcTrace.last = now
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    WATCH "), []byte(funcTrace.name), moxierun.Lit(" stmt#"), []byte(simpleItoa64(funcTrace.nstmt)), moxierun.Lit(" instr#"), []byte(simpleItoa64(funcTrace.ninstr)), moxierun.Lit("\n")}))
}

func funcTraceTick() {
	if !funcTraceOn() {
		return
	}
	funcTrace.ninstr++
	if funcTrace.ninstr%5000 == 0 {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    EMIT "), []byte(funcTrace.name), moxierun.Lit(" n="), []byte(simpleItoa64(funcTrace.ninstr)), moxierun.Lit("\n")}))
	}
}

func (pb *ssaPkgBuilder) buildFunc(d *syntax.FuncDecl, memberName []byte) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).buildFunc called on nil"))
	}
	if d.Name != nil {
		ssaProbeTick([]byte(d.Name.Value))
		funcTraceBegin([]byte(d.Name.Value))
	}
	if int32(len(d.TParamList)) > 0 {
		return
	}
	if d.Recv != nil && ssaRecvIsGeneric(d.Recv) {

		return
	}
	if d.Body == nil {
		return
	}
	name := []byte(memberName)
	_ = name
	if int32(len(name)) == 0 {
		name = []byte(d.Name.Value)
		if d.Recv != nil {
			rtn := []byte(ssaRecvTypeName(d.Recv))
			_ = rtn
			if int32(len(rtn)) != 0 {
				name = moxierun.ConcatN([][]byte{moxierun.Lit("(*"), []byte(rtn), moxierun.Lit(")."), []byte(d.Name.Value)})
			}
		}
	}
	var member SSAMember
	_ = member
	if mi10 := pb.pkg.Members.slotOf([]byte(name)); mi10 >= 0 {
		member = pb.pkg.Members.vals[mi10]
	}
	if memberIsNone(member) {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("WARN: buildFunc no member for "), []byte(name), moxierun.Lit("\n")}))
		return
	}
	fn := (*SSAFunction)(memberFunc(member))
	_ = fn
	if fn == nil {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("WARN: buildFunc member not SSAFunction for "), []byte(name), moxierun.Lit("\n")}))
		return
	}
	fb := newSSAFuncBuilder(fn)
	_ = fb
	fb.fileScope = pb.curFileScope
	if fb.fileScope == nil {

		fb.fileScope = pb.injScope
	}
	fb.buildBody(d)

}

type lblEnt struct {
	key   []byte
	block *SSABasicBlock
}

type lblTab struct {
	ents []lblEnt
	n    int32
}

func (t *lblTab) get(k []byte) (b *SSABasicBlock) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*lblTab).get called on nil"))
	}
	lo, hi := int32(0), t.n
	_ = lo
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if moxierun.BytesLess([]byte(t.ents[mid].key), []byte(k)) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < t.n && moxierun.BytesEqual([]byte(t.ents[lo].key), []byte(k)) {
		return t.ents[lo].block
	}
	return nil
}

func (t *lblTab) set(k []byte, b *SSABasicBlock) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*lblTab).set called on nil"))
	}
	lo, hi := int32(0), t.n
	_ = lo
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if moxierun.BytesLess([]byte(t.ents[mid].key), []byte(k)) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < t.n && moxierun.BytesEqual([]byte(t.ents[lo].key), []byte(k)) {
		t.ents[lo].block = b
		return
	}

	if t.n >= int32(int32(len(t.ents))) {
		moxierun.Fatal(moxierun.Lit("lblTab: declared capacity exceeded"))
	}
	for i := t.n; i > lo; i-- {
		t.ents[i] = t.ents[i-1]
	}
	t.ents[lo] = lblEnt{key: []byte(k), block: b}
	t.n++
}

type cstEnt struct {
	key []byte
	c   *SSAConst
}

type cstTab struct {
	ents []cstEnt
	n    int32
}

func (t *cstTab) get(k []byte) (c *SSAConst) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*cstTab).get called on nil"))
	}
	lo, hi := int32(0), t.n
	_ = lo
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if moxierun.BytesLess([]byte(t.ents[mid].key), []byte(k)) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < t.n && moxierun.BytesEqual([]byte(t.ents[lo].key), []byte(k)) {
		return t.ents[lo].c
	}
	return nil
}

func (t *cstTab) set(k []byte, c *SSAConst) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*cstTab).set called on nil"))
	}
	lo, hi := int32(0), t.n
	_ = lo
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if moxierun.BytesLess([]byte(t.ents[mid].key), []byte(k)) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < t.n && moxierun.BytesEqual([]byte(t.ents[lo].key), []byte(k)) {
		t.ents[lo].c = c
		return
	}
	if t.n >= int32(int32(len(t.ents))) {
		moxierun.Fatal(moxierun.Lit("cstTab: declared capacity exceeded"))
	}
	for i := t.n; i > lo; i-- {
		t.ents[i] = t.ents[i-1]
	}
	t.ents[lo] = cstEnt{key: []byte(k), c: c}
	t.n++
}

type typEnt struct {
	key []byte
	typ types.Type
}

type typTab struct {
	ents []typEnt
	n    int32
}

func (t *typTab) len() (n int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typTab).len called on nil"))
	}
	return t.n
}

func (t *typTab) at(i int32) (k []byte, v types.Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typTab).at called on nil"))
	}
	if i < 0 || i >= t.n {
		return moxierun.Lit(""), nil
	}
	return []byte(t.ents[i].key), t.ents[i].typ
}

func (t *typTab) find(k []byte) (i int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typTab).find called on nil"))
	}
	lo, hi := int32(0), t.n
	_ = lo
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if moxierun.BytesLess([]byte(t.ents[mid].key), []byte(k)) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func (t *typTab) get(k []byte) (v types.Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typTab).get called on nil"))
	}
	i := t.find([]byte(k))
	_ = i
	if i < t.n && moxierun.BytesEqual([]byte(t.ents[i].key), []byte(k)) {
		return t.ents[i].typ
	}
	return nil
}

func (t *typTab) set(k []byte, v types.Type) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typTab).set called on nil"))
	}
	if int32(len(t.ents)) == 0 {
		t.ents = make([]typEnt, 256)
	}
	i := t.find([]byte(k))
	_ = i
	if i < t.n && moxierun.BytesEqual([]byte(t.ents[i].key), []byte(k)) {
		t.ents[i].typ = v
		return
	}
	if t.n >= int32(int32(len(t.ents))) {
		moxierun.Fatal(moxierun.Lit("typTab: declared capacity exceeded"))
	}
	for j := t.n; j > i; j-- {
		t.ents[j] = t.ents[j-1]
	}
	t.ents[i] = typEnt{key: []byte(k), typ: v}
	t.n++
}

func (t *typTab) del(k []byte) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*typTab).del called on nil"))
	}
	i := t.find([]byte(k))
	_ = i
	if i >= t.n || !moxierun.BytesEqual([]byte(t.ents[i].key), []byte(k)) {
		return
	}
	for j := i; j < t.n-1; j++ {
		t.ents[j] = t.ents[j+1]
	}
	t.n--
}

type scpEnt struct {
	id     int32
	parent int32
}

type scpTab struct {
	ents []scpEnt
	n    int32
}

func (t *scpTab) get(id int32) (parent int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*scpTab).get called on nil"))
	}
	lo, hi := int32(0), t.n
	_ = lo
	_ = hi
	for lo < hi {
		mid := (lo + hi) / 2
		_ = mid
		if t.ents[mid].id < id {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < t.n && t.ents[lo].id == id {
		return t.ents[lo].parent
	}
	return 0
}

func (t *scpTab) set(id int32, parent int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*scpTab).set called on nil"))
	}
	if int32(len(t.ents)) == 0 {
		t.ents = make([]scpEnt, 4096)
	}
	i := int32(0)
	_ = i
	if t.n > 0 && t.ents[t.n-1].id < id {
		i = t.n
	} else {
		lo, hi := int32(0), t.n
		_ = lo
		_ = hi
		for lo < hi {
			mid := (lo + hi) / 2
			_ = mid
			if t.ents[mid].id < id {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		i = lo
	}
	if i < t.n && t.ents[i].id == id {
		t.ents[i].parent = parent
		return
	}
	if t.n >= int32(int32(len(t.ents))) {
		moxierun.Fatal(moxierun.Lit("scpTab: declared capacity exceeded"))
	}
	for j := t.n; j > i; j-- {
		t.ents[j] = t.ents[j-1]
	}
	t.ents[i] = scpEnt{id: id, parent: parent}
	t.n++
}

type ssaFuncBuilder struct {
	fn             *SSAFunction
	parent         *ssaFuncBuilder
	currentBlock   *SSABasicBlock
	vars           ssaByObj
	varScope       intByObj
	localTypes     typTab
	localConsts    cstTab
	lastConstGroup *syntax.Group
	iotaVal        int64
	quietTypeErr   bool
	pushStmt       bool
	freeVarPtrs    freeVarByStr
	namedResults   []*SSAAlloc
	paramAllocas   []*SSAAlloc
	tailBlock      *SSABasicBlock
	counter        int32
	loops          []ssaLoopState
	pendingLabel   []byte
	labels         lblTab
	deferred       int32
	typeSubst      typeByStr
	srcScope       *types.Scope
	srcPkgPath     []byte
	fileScope      *types.Scope
	decl           *syntax.FuncDecl
	curLine        int32
	scopeID        int32
	nextScopeID    int32
	scopeParent    scpTab
}

type ssaLoopState struct {
	label []byte
	body  *SSABasicBlock
	post  *SSABasicBlock
	done  *SSABasicBlock
}

func newSSAFuncBuilder(fn *SSAFunction) (p *ssaFuncBuilder) {
	return &ssaFuncBuilder{fn: fn, vars: ssaByObj{}, varScope: intByObj{}}
}

func (fb *ssaFuncBuilder) newBlock(comment []byte) (s unsafe.Pointer) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).newBlock called on nil"))
	}
	b := (*SSABasicBlock)((*SSABasicBlock)(NewSSABasicBlock(fb.fn, []byte(comment))))
	_ = b
	b.Line = fb.curLine
	return unsafe.Pointer(b)
}

func (fb *ssaFuncBuilder) enterScope() (prev int32) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).enterScope called on nil"))
	}
	fb.nextScopeID++
	prev = fb.scopeID
	fb.scopeParent.set(fb.nextScopeID, prev)
	fb.scopeID = fb.nextScopeID
	return prev
}

func (fb *ssaFuncBuilder) scopeIsAncestor(a int32, b int32) (ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).scopeIsAncestor called on nil"))
	}
	s := b
	_ = s
	for {
		if s == a {
			return true
		}
		if s == 0 {
			return false
		}
		s = fb.scopeParent.get(s)
	}
	panic("moxie: unreachable")
}

func (fb *ssaFuncBuilder) exitScope(old int32) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).exitScope called on nil"))
	}
	fb.scopeID = old
}

func (fb *ssaFuncBuilder) bindingShadows(obj types.Object) (ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).bindingShadows called on nil"))
	}
	if _, mine := fb.vars.get(obj); mine {
		sc, hasScope := fb.varScope.get(obj)
		_ = sc
		_ = hasScope
		return !hasScope || fb.scopeIsAncestor(sc, fb.scopeID)
	}
	for p := fb.parent; p != nil; p = p.parent {
		if _, found := p.vars.get(obj); found {
			sc, hasScope := p.varScope.get(obj)
			_ = sc
			_ = hasScope
			return !hasScope || p.scopeIsAncestor(sc, p.scopeID)
		}
	}
	return true
}

func (fb *ssaFuncBuilder) labelBlock(name []byte) (s unsafe.Pointer) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).labelBlock called on nil"))
	}
	if int32(len(fb.labels.ents)) == 0 {
		fb.labels.ents = make([]lblEnt, 1024)
	}
	if lb := fb.labels.get([]byte(name)); lb != nil {
		return unsafe.Pointer(lb)
	}
	nb := (*SSABasicBlock)(fb.newBlock(moxierun.Concat(moxierun.Lit("label."), []byte(name))))
	_ = nb
	fb.labels.set([]byte(name), nb)
	return unsafe.Pointer(nb)
}

func (fb *ssaFuncBuilder) emit(instr SSAInstruction) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).emit called on nil"))
	}
	if fb.currentBlock == nil {
		return
	}
	setInstrBlock(instr, fb.currentBlock)

	funcTraceTick()
	if v := ssaMake(instr.ptr); instrCarriesType(instr.kind) {
		if tt := v.SSAType(); tt != nil {
			ssaSetType(v, durableForMember(tt))
		}
	}
	growInstrs(&fb.currentBlock.Instrs, instr)
}

func (fb *ssaFuncBuilder) pushSucc(b *SSABasicBlock, succ *SSABasicBlock) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).pushSucc called on nil"))
	}
	growBlocks(&b.Succs, succ)
}

func (fb *ssaFuncBuilder) pushPred(b *SSABasicBlock, pred *SSABasicBlock) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).pushPred called on nil"))
	}
	growBlocks(&b.Preds, pred)
}

func (fb *ssaFuncBuilder) nextName() (s []byte) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).nextName called on nil"))
	}
	fb.counter++
	return []byte(moxierun.Concat(moxierun.Lit("t"), []byte(ssaItoa(fb.counter))))
}

func (fb *ssaFuncBuilder) buildBody(d *syntax.FuncDecl) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildBody called on nil"))
	}
	fb.decl = d

	dp := d.Pos()
	_ = dp
	fb.curLine = int32(dp.Line())
	entry := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("entry")))
	_ = entry
	fb.currentBlock = entry
	sig := fb.fn.Signature
	_ = sig
	if sig == nil {
		return
	}
	params := sig.Params
	_ = params
	if d.Recv != nil {
		recv := sig.Recv
		_ = recv
		if recv != nil {
			recvName := []byte(recv.Name)
			_ = recvName
			if int32(len(recvName)) == 0 && d.Recv.Name != nil {
				recvName = []byte(d.Recv.Name.Value)
			}

			recvType := recv.Typ
			_ = recvType
			isValRecv := false
			_ = isValRecv
			if types.AsPointer(types.SafeUnderlying(recvType)) == nil {
				recvType = func() types.Type {
					__moxie_recv := types.NewPointer(recvType)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
				isValRecv = true
			}
			p := &SSAParameter{kind: ValKindParam, name: []byte(recvName), typ: recvType, pos: 0, parent: fb.fn}
			_ = p
			growParams(&fb.fn.Params, p)
			if int32(len(recvName)) != 0 && !moxierun.BytesEqual([]byte(recvName), moxierun.Lit("_")) {
				recvObj := types.NewTCVar(fb.fn.Pkg.Pkg, []byte(recvName), recv.Typ)
				_ = recvObj
				p.object = recvObj
				if isValRecv && isNamedAggregate(recv.Typ) {

					fb.vars.set(recvObj.Object(), ssaMake(unsafe.Pointer(p)))
				} else {
					alloc := fb.emitAlloc(recv.Typ, 0)
					_ = alloc
					fb.vars.set(recvObj.Object(), ssaMake(unsafe.Pointer(alloc)))
					growAllocs(&fb.paramAllocas, alloc)
					if isValRecv {

						deref := &SSAUnOp{Op: OpMul, X: ssaMake(unsafe.Pointer(p))}
						_ = deref
						ssaTag(unsafe.Pointer(deref), instrUnOp)
						deref.typ = recv.Typ
						growInstrs(&fb.fn.Blocks[0].Instrs, deref.toInstr())
						fb.emitStore(ssaMake(unsafe.Pointer(alloc)), ssaMake(unsafe.Pointer(deref)))
					} else {
						fb.emitStore(ssaMake(unsafe.Pointer(alloc)), ssaMake(unsafe.Pointer(p)))
					}
				}
			}
		}
	}
	if params != nil {
		for i := int32(0); i < params.Len(); i++ {
			pvar := params.At(i)
			_ = pvar
			p := (*SSAParameter)(newSSAParameter([]byte(pvar.Name), pvar.Typ, fb.fn.pos, fb.fn))
			_ = p
			growParams(&fb.fn.Params, p)
			if int32(len(pvar.Name)) != 0 && !moxierun.BytesEqual([]byte(pvar.Name), moxierun.Lit("_")) {
				obj := types.NewTCVar(fb.fn.Pkg.Pkg, []byte(pvar.Name), pvar.Typ)
				_ = obj
				alloc := fb.emitAlloc(pvar.Typ, p.pos)
				_ = alloc
				fb.vars.set(obj.Object(), ssaMake(unsafe.Pointer(alloc)))
				fb.varScope.set(obj.Object(), fb.scopeID)
				growAllocs(&fb.paramAllocas, alloc)
				fb.emitStore(ssaMake(unsafe.Pointer(alloc)), ssaMake(unsafe.Pointer(p)))
			}
		}
	}
	if sig.Results != nil {
		for i := int32(0); i < sig.Results.Len(); i++ {
			r := sig.Results.At(i)
			_ = r
			if int32(len(r.Name)) != 0 && !moxierun.BytesEqual([]byte(r.Name), moxierun.Lit("_")) {
				alloc := fb.emitAlloc(r.Typ, fb.fn.pos)
				_ = alloc
				growAllocs(&fb.namedResults, alloc)
				growAllocs(&fb.fn.Locals, alloc)
				fb.vars.set(r.Object(), ssaMake(unsafe.Pointer(alloc)))
				fb.varScope.set(r.Object(), fb.scopeID)
			}
		}
	}
	if int32(len(fb.paramAllocas)) > 0 {
		fb.tailBlock = (*SSABasicBlock)(fb.newBlock(moxierun.Lit("tailcall")))
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAJump{Comment: moxierun.Lit("enter.body")})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		fb.pushSucc(fb.currentBlock, fb.tailBlock)
		fb.pushPred(fb.tailBlock, fb.currentBlock)
		fb.currentBlock = fb.tailBlock
	}
	if d.Body != nil {
		fb.buildBlock(d.Body)
	}
	if fb.currentBlock != nil && !fb.blockTerminated(fb.currentBlock) {
		if int32(len(fb.namedResults)) > 0 {

			var vals ssaList
			_ = vals
			var nj int32 = 0
			_ = nj
			if fb.fn.Signature != nil && fb.fn.Signature.Results != nil {
				for i := int32(0); i < fb.fn.Signature.Results.Len(); i++ {
					res := fb.fn.Signature.Results.At(i)
					_ = res
					if res == nil {
						continue
					}
					if int32(len(res.Name)) == 0 || moxierun.BytesEqual([]byte(res.Name), moxierun.Lit("_")) {
						vals.add(ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: res.Typ, val: nil}))))
						continue
					}
					if nj >= int32(len(fb.namedResults)) {
						break
					}
					nr := fb.namedResults[nj]
					_ = nr
					nj++
					elemType := func() types.Type {
						__moxie_recv := (ssaMake(unsafe.Pointer(nr)))
						_ = __moxie_recv
						return __moxie_recv.SSAType()
					}()
					_ = elemType
					if p := types.AsPointer(elemType); p != nil {
						elemType = p.Base
					}
					vals.add(fb.emitLoad(ssaMake(unsafe.Pointer(nr)), elemType))
				}
			} else {
				for _, nr := range fb.namedResults {
					_ = nr
					elemType := func() types.Type {
						__moxie_recv := (ssaMake(unsafe.Pointer(nr)))
						_ = __moxie_recv
						return __moxie_recv.SSAType()
					}()
					_ = elemType
					if p := types.AsPointer(elemType); p != nil {
						elemType = p.Base
					}
					vals.add(fb.emitLoad(ssaMake(unsafe.Pointer(nr)), elemType))
				}
			}
			fb.emitReturn(vals, 0)
		} else {
			fb.emitReturn(nil, 0)
		}
	}

	if fb.deferred > 0 && fb.fn.Recover == nil {
		recBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("recover")))
		_ = recBlock
		fb.currentBlock = recBlock
		fb.emitReturn(nil, 0)
		fb.fn.Recover = recBlock
	}
	fb.fn.NamedResults = fb.namedResults
}

func (fb *ssaFuncBuilder) emitAlloc(typ types.Type, pos int32) (s *SSAAlloc) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).emitAlloc called on nil"))
	}
	a := &SSAAlloc{Heap: false}
	_ = a
	ssaTag(unsafe.Pointer(a), instrAlloc)

	saveDT := durableBegin()
	_ = saveDT
	a.typ = func() types.Type {
		__moxie_recv := types.NewPointer(typ)
		_ = __moxie_recv
		return __moxie_recv.Type()
	}()
	durableEnd(saveDT)
	a.pos = pos
	a.name = []byte(fb.nextName())
	fb.emit(a.toInstr())
	growAllocs(&fb.fn.Locals, a)
	return a
}

func (fb *ssaFuncBuilder) emitStore(addr SSAValue, val SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).emitStore called on nil"))
	}
	if ssaIsNil(addr) || ssaIsNil(val) {
		fb.failNilOperand(moxierun.Lit("emitStore"))
	}
	val = fb.coerceStored(addr, val)
	if val.SSAType() == nil {

		if p := types.AsPointer(types.SafeUnderlying(addr.SSAType())); p != nil && p.Base != nil {
			ssaSetType(val, p.Base)
		}
	}
	fb.emit(func() SSAInstruction {
		__moxie_recv := (&SSAStore{Addr: addr, Val: val})
		_ = __moxie_recv
		return __moxie_recv.toInstr()
	}())
}

func (fb *ssaFuncBuilder) coerceStored(addr SSAValue, val SSAValue) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).coerceStored called on nil"))
	}
	if ssaIsNil(addr) || ssaIsNil(val) || (val).SSAType() == nil || (addr).SSAType() == nil {
		return val
	}
	p := types.AsPointer(types.SafeUnderlying((addr).SSAType()))
	_ = p
	isPtr := p != nil
	_ = isPtr
	if !isPtr || p.Base == nil {
		return val
	}
	val = fb.coerceToInterface(val, p.Base)
	if (val).SSAType() == nil {
		return val
	}
	sb := types.AsBasic(types.SafeUnderlying((val).SSAType()))
	_ = sb
	sIsBasic := sb != nil
	_ = sIsBasic
	db := types.AsBasic(types.SafeUnderlying(p.Base))
	_ = db
	dIsBasic := db != nil
	_ = dIsBasic
	if !sIsBasic || !dIsBasic || sb == db {
		return val
	}

	if sb.Info&types.IsUntyped == 0 || sb.Info&types.IsNumeric == 0 || db.Info&types.IsNumeric == 0 {
		return val
	}
	c := &SSAConvert{X: val}
	_ = c
	ssaTag(unsafe.Pointer(c), instrConvert)
	c.typ = p.Base
	c.name = []byte(fb.nextName())
	fb.emit(c.toInstr())
	return ssaMake(unsafe.Pointer(c))
}

func (fb *ssaFuncBuilder) failNilOperand(what []byte) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).failNilOperand called on nil"))
	}
	m := moxierun.Lit("?")
	_ = m
	if fb.fn != nil {
		m = []byte(fb.fn.name)
	}
	line := int32(0)
	_ = line
	if fb.curLine > 0 {
		line = fb.curLine
	}
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("BUILDER nil operand: member="), []byte(m), moxierun.Lit(" line="), []byte(mxutil.SimpleItoa(line)), moxierun.Lit(" site="), []byte(what), moxierun.Lit("\n")}))
	moxierun.Fatal(moxierun.ConcatN([][]byte{moxierun.Lit("nil SSA operand in "), []byte(m), moxierun.Lit(" at "), []byte(what)}))
}

func (fb *ssaFuncBuilder) emitLoad(addr SSAValue, typ types.Type) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).emitLoad called on nil"))
	}
	if ssaIsNil(addr) {
		fb.failNilOperand(moxierun.Lit("emitLoad"))
	}
	u := &SSAUnOp{Op: OpMul, X: addr}
	_ = u
	ssaTag(unsafe.Pointer(u), instrUnOp)
	u.typ = typ
	u.name = []byte(fb.nextName())
	fb.emit(u.toInstr())
	return ssaMake(unsafe.Pointer(u))
}

type nameList []*syntax.Name

func (l *nameList) add(v *syntax.Name) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*nameList).add called on nil"))
	}
	growNameList(&(*l), v)
}

func (fb *ssaFuncBuilder) emitReturn(vals []SSAValue, pos int32) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).emitReturn called on nil"))
	}
	fb.emit(func() SSAInstruction {
		__moxie_recv := (&SSAReturn{Results: vals, pos: pos})
		_ = __moxie_recv
		return __moxie_recv.toInstr()
	}())
	fb.currentBlock = nil
}

func (fb *ssaFuncBuilder) blockTerminated(b *SSABasicBlock) (ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).blockTerminated called on nil"))
	}
	if int32(len(b.Instrs)) == 0 {
		return false
	}
	switch b.Instrs[int32(len(b.Instrs))-1].kind {
	case instrReturn:
		return true
	case instrJump:
		return true
	case instrIf:
		return true
	case instrPanic:
		return true
	}
	return false
}

func (fb *ssaFuncBuilder) buildBlock(b *syntax.BlockStmt) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildBlock called on nil"))
	}
	if b == nil {
		return
	}
	for _, s := range b.List {
		_ = s
		fb.buildStmt(s)
	}
}

func (fb *ssaFuncBuilder) buildStmt(s syntax.Stmt) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildStmt called on nil"))
	}
	if s.IsNil() {
		return
	}

	sp := s.Pos()
	_ = sp

	if funcTraceOn() {
		funcTrace.nstmt++
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("      ST "), []byte(funcTrace.name), moxierun.Lit(" #"), []byte(simpleItoa64(funcTrace.nstmt)), moxierun.Lit(" L"), []byte(simpleItoa(int32(sp.Line()))), moxierun.Lit("\n")}))
		funcTraceWatch()
	}
	fb.curLine = int32(sp.Line())
	if ls, ok := syntax.AsLabeledStmt(s); ok {
		if ls.Label != nil {
			fb.pendingLabel = []byte(ls.Label.Value)
			lblBlock := (*SSABasicBlock)(fb.labelBlock([]byte(ls.Label.Value)))
			_ = lblBlock
			if fb.currentBlock != nil {
				fb.emit(func() SSAInstruction {
					__moxie_recv := (&SSAJump{Comment: moxierun.Concat(moxierun.Lit("goto.label."), []byte(ls.Label.Value))})
					_ = __moxie_recv
					return __moxie_recv.toInstr()
				}())
				fb.pushSucc(fb.currentBlock, lblBlock)
				fb.pushPred(lblBlock, fb.currentBlock)
			}
			fb.currentBlock = lblBlock
		}
		fb.buildStmt(ls.Stmt)
		fb.pendingLabel = moxierun.Lit("")
		return
	}
	if fb.currentBlock == nil {
		return
	}

	if bst != nil && bst.cover {
		ch := &SSACoverHit{}
		_ = ch
		ssaTag(unsafe.Pointer(ch), instrCoverHit)
		ch.Line = fb.curLine
		fb.emit(ch.toInstr())
	}
	switch s.KindOf() {
	case syntax.StmtEmpty:
		ss, _ := syntax.AsEmptyStmt(s)
		_ = ss

	case syntax.StmtExpr:
		ss, _ := syntax.AsExprStmt(s)
		if name, ok := syntax.AsName(ss.X); ok && !moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("_")) {
			if fb.nameResolves(name) {
				addCompileError(moxierun.Concat(moxierun.Lit("evaluated but not used: "), []byte(name.Value)))
			} else {
				addCompileError(moxierun.Concat(moxierun.Lit("undefined: "), []byte(name.Value)))
			}
			break
		}

		if call, ok := syntax.AsCallExpr(ss.X); ok {
			if n, ok2 := syntax.AsName(call.Fun); ok2 && ((moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("push")) || moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("put"))) || moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("resize")) || moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("pop"))) {
				fb.pushStmt = true
			}
		}
		fb.buildExpr(ss.X)
		fb.pushStmt = false
	case syntax.StmtAssign:
		ss, _ := syntax.AsAssignStmt(s)
		fb.buildAssign(ss)
	case syntax.StmtBlock:
		ss, _ := syntax.AsBlockStmt(s)

		blockScope := fb.enterBlock()
		fb.buildBlock(ss)
		fb.exitBlock(blockScope)
	case syntax.StmtDecl:
		ss, _ := syntax.AsDeclStmt(s)
		for _, d := range ss.DeclList {
			_ = d
			fb.buildLocalDecl(d)
		}
	case syntax.StmtIf:
		ss, _ := syntax.AsIfStmt(s)
		fb.buildIf(ss)
	case syntax.StmtFor:
		ss, _ := syntax.AsForStmt(s)
		fb.buildFor(ss)
	case syntax.StmtSwitch:
		ss, _ := syntax.AsSwitchStmt(s)
		fb.buildSwitch(ss)
	case syntax.StmtSelect:
		ss, _ := syntax.AsSelectStmt(s)
		fb.buildSelect(ss)
	case syntax.StmtReturn:
		ss, _ := syntax.AsReturnStmt(s)
		fb.buildReturn(ss)
	case syntax.StmtBranch:
		ss, _ := syntax.AsBranchStmt(s)
		fb.buildBranch(ss)
	case syntax.StmtSend:
		ss, _ := syntax.AsSendStmt(s)
		ch := fb.buildExpr(ss.Chan)
		val := fb.buildExpr(ss.Value)
		if !ssaIsNil(ch) && !ssaIsNil(val) {
			fb.checkSendChan(ch)

			if ce := types.AsTCChan(types.SafeUnderlying(fb.bindInstantiation((ch).SSAType()))); ce != nil && (ce != nil && ce.Elem != nil) {
				val = fb.coerceSendValue(val, ce.Elem)
			}
			fb.emit(func() SSAInstruction {
				__moxie_recv := (&SSASend{Chan: ch, X: val})
				_ = __moxie_recv
				return __moxie_recv.toInstr()
			}())
		}
	case syntax.StmtCall:
		ss, _ := syntax.AsCallStmt(s)
		call, _ := syntax.AsCallExpr(ss.Call)
		switch ss.Tok {
		case token.Defer:
			if call != nil {
				fb.buildDeferStmt(call)
			}
		default:
			fb.buildExpr(ss.Call)
		}
	}
}

func (fb *ssaFuncBuilder) buildAssign(s *syntax.AssignStmt) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildAssign called on nil"))
	}
	if s.Rhs.IsNil() {
		lv := fb.buildExpr(s.Lhs)
		_ = lv
		if ssaIsNil(lv) {
			return
		}

		var one SSAValue
		_ = one
		if b := types.AsBasic(types.SafeUnderlying((lv).SSAType())); b != nil && (b.Info&types.IsFloat != 0) {
			one = ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: (lv).SSAType(), val: func() types.ConstVal {
				__moxie_recv := (&types.ConstFloat{Kind: types.ConstFloatKind, V: 1.0})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()})))
		} else {
			one = ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: (lv).SSAType(), val: func() types.ConstVal {
				__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: 1})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()})))
		}
		op := OpAdd
		_ = op
		if s.Op == token.Sub {
			op = OpSub
		}
		bin := &SSABinOp{Op: op, X: lv, Y: one}
		_ = bin
		ssaTag(unsafe.Pointer(bin), instrBinOp)
		bin.typ = (lv).SSAType()
		bin.name = []byte(fb.nextName())
		fb.emit(bin.toInstr())
		fb.buildStore(s.Lhs, ssaMake(unsafe.Pointer(bin)))
		return
	}
	if s.Op == token.Def {
		fb.buildShortVarDecl(s)
		return
	}
	if s.Op != 0 {
		lv := fb.buildExpr(s.Lhs)
		_ = lv
		rv := fb.buildExpr(s.Rhs)
		_ = rv
		if ssaIsNil(lv) || ssaIsNil(rv) {
			return
		}

		retypeUntypedShift(rv, (lv).SSAType())

		if s.Op == token.Add && types.TextType((lv).SSAType()) {
			addCompileError(moxierun.Concat([]byte(fb.errPos()), moxierun.Lit("'+=' is not allowed for text concatenation, use |= operator")))
		}
		op := compoundOp(s.Op)
		_ = op
		bin := &SSABinOp{Op: op, X: lv, Y: rv}
		_ = bin
		ssaTag(unsafe.Pointer(bin), instrBinOp)
		bin.typ = (lv).SSAType()
		bin.name = []byte(fb.nextName())
		fb.emit(bin.toInstr())
		fb.buildStore(s.Lhs, ssaMake(unsafe.Pointer(bin)))
		return
	}
	lhsList, lhsIsList := syntax.AsListExpr(s.Lhs)
	_ = lhsList
	_ = lhsIsList
	rhsList, rhsIsList := syntax.AsListExpr(s.Rhs)
	_ = rhsList
	_ = rhsIsList
	if lhsIsList && rhsIsList && int32(len(lhsList.ElemList)) == int32(len(rhsList.ElemList)) {
		vals := make(ssaList, int32(len(rhsList.ElemList)))
		_ = vals
		for __moxie_i, re := range rhsList.ElemList {
			_ = __moxie_i
			_ = re
			var i int32 = int32(__moxie_i)
			_ = i
			vals[i] = fb.buildExpr(re)
		}
		for __moxie_i, le := range lhsList.ElemList {
			_ = __moxie_i
			_ = le
			var i int32 = int32(__moxie_i)
			_ = i
			if !ssaIsNil(vals[i]) {
				fb.buildStore(le, vals[i])
			}
		}
		return
	}
	if lhsIsList && int32(len(lhsList.ElemList)) == 2 {
		if ae, ok := syntax.AsAssertExpr(s.Rhs); ok {
			x := fb.buildExpr(ae.X)
			_ = x
			assertedType := durableForMember(fb.resolveType(ae.Type))
			_ = assertedType
			if !ssaIsNil(x) && assertedType != nil {
				ta := &SSATypeAssert{X: x, AssertedType: assertedType, CommaOk: true}
				_ = ta
				ssaTag(unsafe.Pointer(ta), instrTypeAssert)

				ta.typ = durableForMember(func() types.Type {
					__moxie_recv := types.NewTuple(types.NewTCVar(nil, moxierun.Lit("val"), assertedType), types.NewTCVar(nil, moxierun.Lit("ok"), types.Typ[types.Bool].Type()))
					_ = __moxie_recv
					return __moxie_recv.Type()
				}())
				ta.name = []byte(fb.nextName())
				fb.emit(ta.toInstr())
				{
					var zzq1 *SSAExtract
					_ = zzq1
					for __moxie_i, le := range lhsList.ElemList {
						_ = __moxie_i
						_ = le
						var i int32 = int32(__moxie_i)
						_ = i
						if n, isName := syntax.AsName(le); isName && moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("_")) {
							continue
						}
						zzq1 = &SSAExtract{Tuple: ssaMake(unsafe.Pointer(ta)), Index: i}
						ssaTag(unsafe.Pointer(zzq1), instrExtract)
						zzq1.typ = ssaTupleElemType(ta.typ, i)
						zzq1.name = []byte(fb.nextName())
						fb.emit(zzq1.toInstr())
						fb.buildStore(le, ssaMake(unsafe.Pointer(zzq1)))
					}
				}
				return
			}
		}
		if ie, ok := syntax.AsIndexExpr(s.Rhs); ok {
			x := fb.buildExpr(ie.X)
			_ = x
			idx := fb.buildExpr(ie.Index)
			_ = idx
			if !ssaIsNil(x) && !ssaIsNil(idx) {
				if mt := types.AsTCMap(types.SafeUnderlying((x).SSAType())); mt != nil {
					idx = fb.coerceToInterface(idx, mt.Key)
					l := &SSALookup{X: x, Index: idx, CommaOk: true}
					_ = l
					ssaTag(unsafe.Pointer(l), instrLookup)
					l.typ = func() types.Type {
						__moxie_recv := types.NewTuple(types.NewTCVar(nil, moxierun.Lit("v"), mt.Elem), types.NewTCVar(nil, moxierun.Lit("ok"), types.Typ[types.Bool].Type()))
						_ = __moxie_recv
						return __moxie_recv.Type()
					}()
					l.name = []byte(fb.nextName())
					fb.emit(l.toInstr())
					{
						var zzq2 *SSAExtract
						_ = zzq2
						for __moxie_i, le := range lhsList.ElemList {
							_ = __moxie_i
							_ = le
							var i int32 = int32(__moxie_i)
							_ = i
							if n, isName := syntax.AsName(le); isName && moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("_")) {
								continue
							}
							zzq2 = &SSAExtract{Tuple: ssaMake(unsafe.Pointer(l)), Index: i}
							ssaTag(unsafe.Pointer(zzq2), instrExtract)
							zzq2.typ = ssaTupleElemType(l.typ, i)
							zzq2.name = []byte(fb.nextName())
							fb.emit(zzq2.toInstr())
							fb.buildStore(le, ssaMake(unsafe.Pointer(zzq2)))
						}
					}
					return
				}
			}
		}
		if oe, ok := syntax.AsOperation(s.Rhs); ok && oe.Y.IsNil() && oe.Op == token.Recv {
			x := fb.buildExpr(oe.X)
			_ = x
			if !ssaIsNil(x) {
				elemType := ssaChanElemType((x).SSAType())
				_ = elemType
				u := &SSAUnOp{Op: OpArrow, X: x, CommaOk: true}
				_ = u
				ssaTag(unsafe.Pointer(u), instrUnOp)
				u.typ = func() types.Type {
					__moxie_recv := types.NewTuple(types.NewTCVar(nil, moxierun.Lit("v"), elemType), types.NewTCVar(nil, moxierun.Lit("ok"), types.Typ[types.Bool].Type()))
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
				u.name = []byte(fb.nextName())
				fb.emit(u.toInstr())
				{
					var zzq3 *SSAExtract
					_ = zzq3
					for __moxie_i, le := range lhsList.ElemList {
						_ = __moxie_i
						_ = le
						var i int32 = int32(__moxie_i)
						_ = i
						if n, isName := syntax.AsName(le); isName && moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("_")) {
							continue
						}
						zzq3 = &SSAExtract{Tuple: ssaMake(unsafe.Pointer(u)), Index: i}
						ssaTag(unsafe.Pointer(zzq3), instrExtract)
						zzq3.typ = ssaTupleElemType(u.typ, i)
						zzq3.name = []byte(fb.nextName())
						fb.emit(zzq3.toInstr())
						fb.buildStore(le, ssaMake(unsafe.Pointer(zzq3)))
					}
				}
				return
			}
		}
	}
	if fb.tryConstArrayMemcpy(s.Lhs, s.Rhs) {
		return
	}
	rhs := fb.buildExpr(s.Rhs)
	_ = rhs
	if ssaIsNil(rhs) {
		return
	}
	fb.buildStore(s.Lhs, rhs)
}

func (fb *ssaFuncBuilder) coerceSendValue(val SSAValue, elem types.Type) (out SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).coerceSendValue called on nil"))
	}
	if ssaIsNil(val) || elem == nil {
		return val
	}
	if (val).SSAType() == nil {
		return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: elem, val: func() types.ConstVal {
			__moxie_recv := (&types.ConstNil{Kind: types.ConstNilKind})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()})))
	}
	return fb.coerceToInterface(val, elem)
}

func (fb *ssaFuncBuilder) foldConstConvert(val SSAValue, target types.Type) (s SSAValue, ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).foldConstConvert called on nil"))
	}
	sc := (*SSAConst)(asSSAConst(val))
	_ = sc
	isConst := sc != nil
	_ = isConst
	if !isConst || sc == nil || sc.val == nil || target == nil {
		return SSAValue{}, false
	}

	if types.AsBasic(types.SafeUnderlying(target)) == nil {
		return SSAValue{}, false
	}
	folded := types.ConvertConstLocal(sc.val, target)
	_ = folded
	if folded == nil {
		return SSAValue{}, false
	}

	return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: target, val: folded}))), true
}

func (fb *ssaFuncBuilder) coerceToInterface(val SSAValue, targetType types.Type) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).coerceToInterface called on nil"))
	}
	if targetType == nil || ssaIsNil(val) || (val).SSAType() == nil {
		return val
	}
	if types.AsTCInterface(types.SafeUnderlying(targetType)) != nil {
		if types.AsTCInterface(types.SafeUnderlying((val).SSAType())) == nil {
			fb.ensureIfaceInstMethods((val).SSAType(), targetType)
			mi := &SSAMakeInterface{X: val, IType: targetType}
			_ = mi
			mi.typ = targetType
			mi.name = []byte(fb.nextName())
			fb.emit(mi.toInstr())
			if cctx.typeDB != nil {
				typeDBRecordIface(cctx.typeDB, targetType, []byte(typeDBTypeKey((val).SSAType())), []byte(cctx.curPkgPath))
			}
			return ssaMake(unsafe.Pointer(mi))
		}
	}
	return val
}

func (fb *ssaFuncBuilder) checkCallArgs(args []SSAValue, sig *types.Signature, hasDots bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkCallArgs called on nil"))
	}
	if sig == nil || sig.Params == nil {
		return
	}
	np := sig.Params.Len()
	_ = np
	n := int32(int32(len(args)))
	_ = n

	want := moxierun.ConcatN([][]byte{moxierun.Lit("want "), []byte(irItoa(np)), moxierun.Lit(", have "), []byte(irItoa(n))})
	_ = want
	if sig.Variadic && np > 0 {
		if n < np-1 {
			fb.errArgs(moxierun.ConcatN([][]byte{moxierun.Lit("not enough arguments in call ("), []byte(want), moxierun.Lit(")")}))
			return
		}
	} else if n > np {
		fb.errArgs(moxierun.ConcatN([][]byte{moxierun.Lit("too many arguments in call ("), []byte(want), moxierun.Lit(")")}))
		return
	} else if n < np {
		fb.errArgs(moxierun.ConcatN([][]byte{moxierun.Lit("not enough arguments in call ("), []byte(want), moxierun.Lit(")")}))
		return
	}
	for i := int32(0); i < n; i++ {
		var pt types.Type
		_ = pt
		if sig.Variadic && np > 0 && i >= np-1 {
			if hasDots {
				pt = sig.Params.At(np - 1).Typ
			} else if sl := types.AsSlice(types.SafeUnderlying(sig.Params.At(np - 1).Typ)); sl != nil {
				pt = sl.Elem
			}
		} else if i < np {
			pt = sig.Params.At(i).Typ
		}
		if pt == nil {
			continue
		}

		if bin := (*SSABinOp)(asSSABinOp(args[i])); bin != nil && (bin != nil && bin.untypedShift) {
			retypeUntypedShift(ssaMake(unsafe.Pointer(bin)), pt)
		}
		fb.checkAssignable(args[i], pt, moxierun.Lit("argument to function"))
		args[i] = fb.coerceArg(args[i], pt)
	}
}

func (fb *ssaFuncBuilder) coerceArg(val SSAValue, pt types.Type) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).coerceArg called on nil"))
	}
	if ssaIsNil(val) || (val).SSAType() == nil || pt == nil {
		return val
	}

	if types.AsTCInterface(types.SafeUnderlying(pt)) != nil {
		fb.checkDefaultRepr(val, moxierun.Lit("argument to function"))
	}
	sb := types.AsBasic(types.SafeUnderlying((val).SSAType()))
	_ = sb
	sIsBasic := sb != nil
	_ = sIsBasic
	db := types.AsBasic(types.SafeUnderlying(pt))
	_ = db
	dIsBasic := db != nil
	_ = dIsBasic
	if !sIsBasic || !dIsBasic || sb == db {
		return val
	}
	if sb.Info&types.IsUntyped == 0 || sb.Info&types.IsNumeric == 0 || db.Info&types.IsNumeric == 0 {
		return val
	}
	c := &SSAConvert{X: val}
	_ = c
	ssaTag(unsafe.Pointer(c), instrConvert)
	c.typ = pt
	c.name = []byte(fb.nextName())
	fb.emit(c.toInstr())
	return ssaMake(unsafe.Pointer(c))
}

func (fb *ssaFuncBuilder) errArgs(msg []byte) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).errArgs called on nil"))
	}
	if fb.fn == nil || fb.fn.Pkg == nil || fb.fn.Pkg.Pkg == nil {
		return
	}
	addCompileError(moxierun.Concat([]byte(fb.errPos()), []byte(msg)))
}

func (fb *ssaFuncBuilder) requireBool(v SSAValue, what []byte) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).requireBool called on nil"))
	}
	if ssaIsNil(v) {
		return
	}
	if b := types.AsBasic(types.SafeUnderlying((v).SSAType())); b != nil && (b.Kind == types.Bool || b.Kind == types.UntypedBool) {
		return
	}
	fb.errArgs(moxierun.ConcatN([][]byte{moxierun.Lit("non-boolean condition in "), []byte(what), moxierun.Lit(" statement")}))
}

func (fb *ssaFuncBuilder) checkSendChan(v SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkSendChan called on nil"))
	}
	if ssaIsNil(v) {
		return
	}
	if ce := types.AsTCChan(types.SafeUnderlying((v).SSAType())); ce != nil && (ce != nil && ce.Dir == types.TCRecvOnly) {
		fb.errArgs(moxierun.Lit("cannot send to receive-only channel"))
	}
}

func (fb *ssaFuncBuilder) checkRecvChan(v SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkRecvChan called on nil"))
	}
	if ssaIsNil(v) {
		return
	}
	if ce := types.AsTCChan(types.SafeUnderlying((v).SSAType())); ce != nil && (ce != nil && ce.Dir == types.TCSendOnly) {
		fb.errArgs(moxierun.Lit("cannot receive from send-only channel"))
	}
}

func (fb *ssaFuncBuilder) errPos() (s []byte) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).errPos called on nil"))
	}

	where := moxierun.Lit("")
	_ = where
	if fb.fn != nil {
		where = moxierun.Concat([]byte(fb.fn.name), moxierun.Lit(": "))
	}
	line := fb.curLine
	_ = line
	if line == 0 && fb.fn != nil {

		line = fb.fn.pos
	}
	if line > 0 {
		if cctx != nil && int32(len(cctx.concatSourceMap)) > 0 {
			f, l := concatLineToFile(line)
			_ = f
			_ = l
			if int32(len(f)) != 0 {
				return []byte(moxierun.ConcatN([][]byte{[]byte(f), moxierun.Lit(":"), []byte(simpleItoa(l)), moxierun.Lit(" in "), []byte(where)}))
			}
		}
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("line:"), []byte(simpleItoa(line)), moxierun.Lit(" in "), []byte(where)}))
	}
	return []byte(where)
}

func instantiatedUnder(t types.Type) (tv types.Type) {
	n := types.AsNamed(t)
	_ = n
	ok := n != nil
	_ = ok
	tparams := namedTParams(n)
	_ = tparams
	if !ok || int32(len(tparams)) == 0 || int32(len(n.TArgs)) == 0 {
		return t
	}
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
	return substTypeIn(namedUnder(n), &bind)
}

func (fb *ssaFuncBuilder) bindInstantiation(t types.Type) (tv types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).bindInstantiation called on nil"))
	}
	return fb.substTypeParams(instantiatedUnder(t))
}

type ifaceAssign struct {
	V        types.Type
	T        types.Type
	localPkg *types.TCPackage
	what     []byte
	pos      []byte
	vname    []byte
}

func checkIfaceAssignments() {
	for _, pa := range cstate.pendingIface {
		_ = pa
		tIface := types.AsTCInterface(types.SafeUnderlying(pa.T))
		_ = tIface
		isIface := tIface != nil
		_ = isIface
		if !isIface || !types.IfaceCheckConclusive(pa.V, tIface) {
			continue
		}
		if !types.IfaceMethodSetLocal(pa.V, pa.localPkg) {
			continue
		}
		missing := []byte(types.IfaceMissingMethod(pa.V, tIface))
		_ = missing
		if int32(len(missing)) == 0 {
			continue
		}
		addCompileError(moxierun.ConcatN([][]byte{[]byte(pa.pos), moxierun.Lit("cannot use value of type "), []byte(types.TypeString(pa.V)), moxierun.Lit(" ("), moxierun.Lit("(name="), []byte(pa.vname), moxierun.Lit(")"), moxierun.Lit(") as "), []byte(types.TypeString(pa.T)), moxierun.Lit(" in "), []byte(pa.what), moxierun.Lit(" (does not implement "), []byte(types.TypeString(pa.T)), moxierun.Lit(" (missing method "), []byte(missing), moxierun.Lit("))")}))
	}
	cstate.pendingIface = nil
}

func (fb *ssaFuncBuilder) checkAssignable(val SSAValue, T types.Type, what []byte) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkAssignable called on nil"))
	}
	if ssaIsNil(val) || T == nil {
		return
	}
	if fb.fn == nil || fb.fn.Pkg == nil || fb.fn.Pkg.Pkg == nil {
		return
	}
	V := (val).SSAType()
	_ = V
	if V == nil {
		return
	}

	if cv, explicitNeg := constValueOf(val); cv != nil {
		if msg := []byte(constReprError(cv, T)); int32(len(msg)) != 0 && !constReprSkipUnsigned(T, cv, explicitNeg) {
			addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("cannot use "), []byte(types.ConstText(cv)), moxierun.Lit(" as "), []byte(types.TypeString(T)), moxierun.Lit(" in "), []byte(what), moxierun.Lit(" ("), []byte(msg), moxierun.Lit(")")}))
			return
		}
	}

	if declPkg := typeDeclPkg(T); declPkg != nil && fb.fn != nil && fb.fn.Pkg != nil && declPkg != fb.fn.Pkg.Pkg {
		if tIface := types.AsTCInterface(types.SafeUnderlying(T)); tIface != nil {
			if types.AsTCInterface(types.SafeUnderlying(V)) == nil {

				if u := []byte(ifaceUnexportedMethod(tIface)); int32(len(u)) != 0 && typeDeclPkg(V) != declPkg {
					addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("cannot use value of type "), []byte(types.TypeString(V)), moxierun.Lit(" as "), []byte(types.TypeString(T)), moxierun.Lit(" in "), []byte(what), moxierun.Lit(" (does not implement "), []byte(types.TypeString(T)), moxierun.Lit(" (unexported method "), []byte(u), moxierun.Lit("))")}))
					return
				}
			}
		}
	}
	if types.Assignable(V, T) {
		return
	}

	if Vs, Ts := fb.bindInstantiation(V), fb.bindInstantiation(T); Vs != V || Ts != T {
		if types.Assignable(Vs, Ts) {
			return
		}
		V, T = Vs, Ts
	}

	isConst := (*SSAConst)(asSSAConst(val)) != nil
	_ = isConst
	untypedInvolved := false
	_ = untypedInvolved
	if bv := types.AsBasic(types.SafeUnderlying(V)); bv != nil && (bv.Info&types.IsUntyped != 0) {
		untypedInvolved = true
	}
	if bt := types.AsBasic(types.SafeUnderlying(T)); bt != nil && (bt.Info&types.IsUntyped != 0) {
		untypedInvolved = true
	}

	if isConst && !untypedInvolved {
		isConst = false
	}
	if isConst || untypedInvolved {

		cv := constClass(V)
		_ = cv
		ct := constClass(T)
		_ = ct
		if cv == constClassOther || ct == constClassOther || cv == ct {
			return
		}
	} else if !types.ConcreteAssignTypes(V, T) {

		if types.AsTCInterface(types.SafeUnderlying(V)) != nil {
			if types.AsTypeParam(V) == nil {
				if types.AsTCInterface(types.SafeUnderlying(T)) == nil {
					addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("cannot use value of type "), []byte(types.TypeString(V)), moxierun.Lit(" as "), []byte(types.TypeString(T)), moxierun.Lit(" in "), []byte(what), moxierun.Lit(" (an interface value needs a type assertion)")}))
					return
				}
			}
		}

		if tIface := types.AsTCInterface(types.SafeUnderlying(T)); tIface != nil {
			if types.AsTCInterface(types.SafeUnderlying(V)) == nil {
				if types.AsTypeParam(V) == nil {
					if types.IfaceCheckConclusive(V, tIface) {
						if types.IfaceMethodSetLocal(V, fb.fn.Pkg.Pkg) {

							growIfaceAssigns(&cstate.pendingIface, ifaceAssign{V: V, T: T, localPkg: fb.fn.Pkg.Pkg, what: []byte(what), pos: []byte(fb.errPos()), vname: []byte((val).SSAName())})
						}
					}
				}
			}
		}
		return
	}

	{
		va, vb := V, T
		_ = va
		_ = vb
		if pa := types.AsPointer(types.SafeUnderlying(va)); pa != nil {
			va = pa.Base
		}
		if pb := types.AsPointer(types.SafeUnderlying(vb)); pb != nil {
			vb = pb.Base
		}
		na := types.AsNamed(va)
		_ = na
		okA := na != nil
		_ = okA
		nb := types.AsNamed(vb)
		_ = nb
		okB := nb != nil
		_ = okB
		msg := moxierun.ConcatN([][]byte{moxierun.Lit("XASX v="), []byte(types.TypeString(V)), moxierun.Lit(" t="), []byte(types.TypeString(T)), moxierun.Lit(" what="), []byte(what)})
		_ = msg
		if okA {
			msg = moxierun.ConcatN([][]byte{[]byte(msg), moxierun.Lit(" namedA="), []byte(mxutil.SimpleItoa64(int64(uintptr(unsafe.Pointer(na)))))})
			if na.Obj != nil {
				msg = moxierun.ConcatN([][]byte{[]byte(msg), moxierun.Lit(" objA="), []byte(mxutil.SimpleItoa64(int64(uintptr(unsafe.Pointer(na.Obj)))))})
				if na.Obj.Pkg != nil {
					msg = moxierun.ConcatN([][]byte{[]byte(msg), moxierun.Lit(" pkgA="), []byte(na.Obj.Pkg.Path), moxierun.Lit("@"), []byte(mxutil.SimpleItoa64(int64(uintptr(unsafe.Pointer(na.Obj.Pkg)))))})
				}
			}
		}
		if okB {
			msg = moxierun.ConcatN([][]byte{[]byte(msg), moxierun.Lit(" namedB="), []byte(mxutil.SimpleItoa64(int64(uintptr(unsafe.Pointer(nb)))))})
			if nb.Obj != nil {
				msg = moxierun.ConcatN([][]byte{[]byte(msg), moxierun.Lit(" objB="), []byte(mxutil.SimpleItoa64(int64(uintptr(unsafe.Pointer(nb.Obj)))))})
				if nb.Obj.Pkg != nil {
					msg = moxierun.ConcatN([][]byte{[]byte(msg), moxierun.Lit(" pkgB="), []byte(nb.Obj.Pkg.Path), moxierun.Lit("@"), []byte(mxutil.SimpleItoa64(int64(uintptr(unsafe.Pointer(nb.Obj.Pkg)))))})
				}
			}
		}
		if okA && okB {
			msg = moxierun.ConcatN([][]byte{[]byte(msg), moxierun.Lit(" sameNamed="), []byte(ynB(na == nb)), moxierun.Lit(" sameObj="), []byte(ynB(na.Obj == nb.Obj))})
		}
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  "), []byte(msg), moxierun.Lit("\n")}))
	}
	addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("cannot use value of type "), []byte(types.TypeString(V)), moxierun.Lit(" as "), []byte(types.TypeString(T)), moxierun.Lit(" in "), []byte(what)}))
}

func (fb *ssaFuncBuilder) checkConstConvert(val SSAValue, T types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkConstConvert called on nil"))
	}
	if fb.fn == nil || fb.fn.Pkg == nil || fb.fn.Pkg.Pkg == nil {
		return
	}
	cv, explicitNeg := constValueOf(val)
	_ = cv
	_ = explicitNeg
	if cv == nil {
		return
	}
	if msg := []byte(constReprError(cv, T)); int32(len(msg)) != 0 && !constReprSkipUnsigned(T, cv, explicitNeg) {
		addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("cannot convert "), []byte(types.ConstText(cv)), moxierun.Lit(" to "), []byte(types.TypeString(T)), moxierun.Lit(" ("), []byte(msg), moxierun.Lit(")")}))
	}
}

var constClassOther int32 = 0

var constClassText int32 = 1

var constClassNum int32 = 2

var constClassBool int32 = 3

func constClass(T types.Type) (c int32) {
	if T == nil {
		return constClassOther
	}
	if types.TextType(T) {
		return constClassText
	}
	b := types.AsBasic(types.SafeUnderlying(T))
	_ = b
	ok := b != nil
	_ = ok
	if !ok {
		return constClassOther
	}
	if b.Info&types.IsString != 0 {
		return constClassText
	}
	if b.Info&types.IsBoolean != 0 {
		return constClassBool
	}
	if b.Info&(types.IsInteger|types.IsFloat) != 0 {
		return constClassNum
	}
	return constClassOther
}

func uintFitsKind(v int64, k types.BasicKind) (ok bool) {
	u := uint64(v)
	_ = u
	switch k {
	case types.Uint8:
		return u <= 255
	case types.Uint16:
		return u <= 65535
	case types.Uint32:
		return u <= 4294967295
	}
	return true
}

func intFitsKind(v int64, k types.BasicKind) (ok bool) {
	switch k {
	case types.Int8:
		return v >= -128 && v <= 127
	case types.Int16:
		return v >= -32768 && v <= 32767
	case types.Int32:
		return v >= -2147483648 && v <= 2147483647
	case types.Int64:
		return true
	case types.Uint8:
		return v >= 0 && v <= 255
	case types.Uint16:
		return v >= 0 && v <= 65535
	case types.Uint32:
		return v >= 0 && v <= 4294967295
	case types.Uint64:
		return v >= 0
	case types.Uintptr:
		return v >= 0
	}
	return true
}

func constReprError(cv types.ConstVal, T types.Type) (msg []byte) {
	bt := types.AsBasic(types.SafeUnderlying(T))
	_ = bt
	isB := bt != nil
	_ = isB
	if !isB {
		return moxierun.Lit("")
	}
	if c := types.AsConstInt(cv); c != nil {
		if bt.Info&types.IsInteger != 0 {

			if bt.Info&types.IsUnsigned != 0 {
				if c.Exact != nil {
					if c.Exact.Sign() < 0 || c.Exact.BitLen() > intTypeBits(T) {
						return []byte(moxierun.Concat(moxierun.Lit("overflows "), []byte(types.TypeString(T))))
					}
					return moxierun.Lit("")
				}

				if !uintFitsKind(c.V, bt.Kind) {
					return []byte(moxierun.Concat(moxierun.Lit("overflows "), []byte(types.TypeString(T))))
				}
				return moxierun.Lit("")
			}
			if !intFitsKind(c.V, bt.Kind) {
				return []byte(moxierun.Concat(moxierun.Lit("overflows "), []byte(types.TypeString(T))))
			}
		}
	}
	if c := types.AsConstFloat(cv); c != nil {
		if bt.Info&types.IsInteger != 0 {
			if c.V < -9.2e18 || c.V > 9.2e18 {
				return []byte(moxierun.Concat(moxierun.Lit("overflows "), []byte(types.TypeString(T))))
			}
			if c.V != float64(int64(c.V)) {
				return moxierun.Lit("truncated to integer")
			}
			if !intFitsKind(int64(c.V), bt.Kind) {
				return []byte(moxierun.Concat(moxierun.Lit("overflows "), []byte(types.TypeString(T))))
			}
		}
	}
	return moxierun.Lit("")
}

func constValueOf(val SSAValue) (cv types.ConstVal, explicitNeg bool) {
	if c := ssaExtractConst(val); c != nil {
		return c.val, false
	}
	if u := (*SSAUnOp)(asSSAUnOp(val)); u != nil && (u != nil && u.Op == OpSub) {
		if c := ssaExtractConst(u.X); c != nil {
			if k := types.AsConstInt(c.val); k != nil {
				return func() types.ConstVal {
					__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: -k.V})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}(), true
			}
			if k := types.AsConstFloat(c.val); k != nil {
				return func() types.ConstVal {
					__moxie_recv := (&types.ConstFloat{Kind: types.ConstFloatKind, V: -k.V, Lit: moxierun.Concat(moxierun.Lit("-"), []byte(k.Lit))})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}(), true
			}
		}
	}
	return nil, false
}

func constReprSkipUnsigned(T types.Type, cv types.ConstVal, explicitNeg bool) (skip bool) {
	if explicitNeg {
		return false
	}
	bt := types.AsBasic(types.SafeUnderlying(T))
	_ = bt
	isB := bt != nil
	_ = isB
	if !isB || bt.Info&types.IsUnsigned == 0 {
		return false
	}
	if c := types.AsConstInt(cv); c != nil {
		return c.V < 0
	}
	if c := types.AsConstFloat(cv); c != nil {
		return c.V < 0
	}
	return false
}

func shiftConstWiden(x SSAValue, T types.Type) (rt types.Type) {
	c := ssaExtractConst(x)
	_ = c
	if c == nil || c.val == nil {
		return nil
	}
	ci := types.AsConstInt(c.val)
	_ = ci
	ok := ci != nil
	_ = ok
	if !ok {
		return nil
	}
	if b := types.AsBasic(types.SafeUnderlying(T)); b != nil && (b.Info&types.IsInteger != 0 && intFitsKind(ci.V, b.Kind)) {
		return nil
	}
	if ci.V >= 0 {
		return types.Typ[types.Uint64].Type()
	}
	return types.Typ[types.Int64].Type()
}

func intTypeBits(T types.Type) (n int32) {
	b := types.AsBasic(types.SafeUnderlying(T))
	_ = b
	ok := b != nil
	_ = ok
	if !ok || b.Info&types.IsInteger == 0 {
		return 0
	}
	switch b.Kind {
	case types.Int8, types.Uint8:
		return 8
	case types.Int16, types.Uint16:
		return 16
	case types.Int32, types.Uint32:
		return 32
	case types.Int64, types.Uint64, types.Uintptr:
		return 64
	}
	return 0
}

func isUntypedBasicType(T types.Type) (ok bool) {
	b := types.AsBasic(types.SafeUnderlying(T))
	_ = b
	isB := b != nil
	_ = isB
	return isB && b.Info&types.IsUntyped != 0
}

func defaultReprType(b *types.Basic) (t types.Type) {
	if b == nil {
		return nil
	}
	switch b.Kind {
	case types.UntypedInt, types.UntypedRune:
		return types.Typ[types.Int32].Type()
	case types.UntypedFloat:
		return types.Typ[types.Float64].Type()
	case types.UntypedBool:
		return types.Typ[types.Bool].Type()
	case types.UntypedString:
		return types.Typ[types.TCString].Type()
	}
	return nil
}

func defaultTypedVar(t types.Type) (r types.Type) {
	if b := types.AsBasic(types.SafeUnderlying(t)); b != nil && (b.Info&types.IsUntyped != 0) {
		if dt := defaultReprType(b); dt != nil {
			return dt
		}
	}
	return t
}

func (fb *ssaFuncBuilder) checkDefaultRepr(val SSAValue, what []byte) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkDefaultRepr called on nil"))
	}
	if ssaIsNil(val) || (val).SSAType() == nil {
		return
	}
	if fb.fn == nil || fb.fn.Pkg == nil || fb.fn.Pkg.Pkg == nil {
		return
	}
	b := types.AsBasic(types.SafeUnderlying((val).SSAType()))
	_ = b
	isB := b != nil
	_ = isB
	if !isB || b.Info&types.IsUntyped == 0 {
		return
	}
	cv, explicitNeg := constValueOf(val)
	_ = cv
	_ = explicitNeg
	if cv == nil {
		return
	}
	dt := defaultReprType(b)
	_ = dt
	if dt == nil {
		return
	}
	if msg := []byte(constReprError(cv, dt)); int32(len(msg)) != 0 && !constReprSkipUnsigned(dt, cv, explicitNeg) {
		addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("cannot use "), []byte(types.ConstText(cv)), moxierun.Lit(" as "), []byte(types.TypeString(dt)), moxierun.Lit(" value in "), []byte(what), moxierun.Lit(" ("), []byte(msg), moxierun.Lit(")")}))
	}
}

func (fb *ssaFuncBuilder) checkBindingRepr(name []byte, val SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkBindingRepr called on nil"))
	}
	if ssaIsNil(val) || (val).SSAType() == nil || int32(len(name)) == 0 {
		return
	}
	if fb.fn == nil || fb.fn.Pkg == nil || fb.fn.Pkg.Pkg == nil {
		return
	}
	b := types.AsBasic(types.SafeUnderlying((val).SSAType()))
	_ = b
	if b == nil || b.Info&types.IsUntyped == 0 {
		return
	}
	cv, explicitNeg := constValueOf(val)
	_ = cv
	_ = explicitNeg
	if cv == nil {
		return
	}
	dt := defaultReprType(b)
	_ = dt
	if dt == nil {
		return
	}
	if msg := []byte(constReprError(cv, dt)); int32(len(msg)) == 0 || constReprSkipUnsigned(dt, cv, explicitNeg) {
		return
	}
	sugg := moxierun.Lit("int64")
	_ = sugg
	if u32 := types.Typ[types.Uint32].Type(); int32(len(constReprError(cv, u32))) == 0 {
		sugg = moxierun.Lit("uint32")
	}
	addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("value "), []byte(types.ConstText(cv)), moxierun.Lit(" overflows "), []byte(types.TypeString(dt)), moxierun.Lit(" in package binding "), []byte(name), moxierun.Lit("; spell the type (e.g. `"), []byte(name), moxierun.Lit(" "), []byte(sugg), moxierun.Lit(" = "), []byte(types.ConstText(cv)), moxierun.Lit("`)")}))
}

func adoptSiblingType(shift SSAValue, sib SSAValue) {
	bin := (*SSABinOp)(asSSABinOp(shift))
	_ = bin
	ok := bin != nil
	_ = ok
	if !ok || bin == nil || !bin.untypedShift {
		return
	}
	n := intTypeBits((sib).SSAType())
	_ = n
	if n == 0 || n < intTypeBits(func() types.Type {
		__moxie_recv := (ssaMake(unsafe.Pointer(bin)))
		_ = __moxie_recv
		return __moxie_recv.SSAType()
	}()) {
		return
	}
	retypeUntypedShift(ssaMake(unsafe.Pointer(bin)), (sib).SSAType())
}

func retypeUntypedShift(v SSAValue, T types.Type) {
	bin := (*SSABinOp)(asSSABinOp(v))
	_ = bin
	ok := bin != nil
	_ = ok
	if !ok || bin == nil || !bin.untypedShift || T == nil || intTypeBits(T) == 0 {
		return
	}
	bin.typ = T
	retypeUntypedShift(bin.X, T)
	if !ssaIsNil(bin.Y) {
		retypeUntypedShift(bin.Y, T)
	}
}

func (fb *ssaFuncBuilder) checkElemStore(val SSAValue, T types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkElemStore called on nil"))
	}
	if T == nil || ssaIsNil(val) {
		return
	}
	if bin := (*SSABinOp)(asSSABinOp(val)); bin != nil && (bin != nil && bin.untypedShift) {
		retypeUntypedShift(ssaMake(unsafe.Pointer(bin)), T)
	}
	fb.checkAssignable(val, T, moxierun.Lit("assignment"))
}

func (fb *ssaFuncBuilder) buildStore(lhs syntax.Expr, val SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildStore called on nil"))
	}
	if lhs.IsNil() {
		moxierun.Fatal(moxierun.Lit("buildStore: nil lhs"))
	}
	switch lhs.KindOf() {
	case syntax.ExprName:
		lv, _ := syntax.AsName(lhs)
		if lv == nil {
			moxierun.Fatal(moxierun.Lit("buildStore: nil *syntax.Name after type switch"))
		}
		if moxierun.BytesEqual([]byte(lv.Value), moxierun.Lit("_")) {
			return
		}
		obj := fb.lookupObject([]byte(lv.Value))
		if obj == nil {
			return
		}

		if bin := (*SSABinOp)(asSSABinOp(val)); bin != nil && (bin != nil && bin.untypedShift) {
			retypeUntypedShift(ssaMake(unsafe.Pointer(bin)), types.ObjectType(obj))
		}
		fb.checkAssignable(val, types.ObjectType(obj), moxierun.Lit("assignment"))
		if alloc, ok2 := fb.vars.get(obj); ok2 {
			val = fb.coerceToInterface(val, types.ObjectType(obj))
			fb.emitStore(alloc, val)
		} else if fv := fb.freeVarPtrs.get([]byte(lv.Value)); fv != nil {
			val = fb.coerceToInterface(val, types.ObjectType(obj))
			fb.emitStore(ssaMake(unsafe.Pointer(fv)), val)
		} else if g2 := (*SSAGlobal)(fb.fn.Pkg.Members.globalOf([]byte(lv.Value))); g2 != nil {
			if p := types.AsPointer(func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(g2)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}()); p != nil && (p.Base != nil) {
				val = fb.coerceToInterface(val, p.Base)
			}
			fb.emitStore(ssaMake(unsafe.Pointer(g2)), val)
		} else if v := types.AsTCVar(obj); v != nil && v.Pkg != nil && v.Pkg != fb.fn.Pkg.Pkg {

			impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(v.Pkg))
			_ = impPkg
			g3 := (*SSAGlobal)(impPkg.Members.globalOf([]byte(lv.Value)))
			_ = g3
			ok7 := g3 != nil
			_ = ok7
			if !ok7 {

				saveDurable := durableBegin()
				_ = saveDurable
				g3 = &SSAGlobal{kind: ValKindGlobal, name: []byte(lv.Value), typ: func() types.Type {
					__moxie_recv := types.NewPointer(v.Typ)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}(), pkg: impPkg}
				impPkg.SetMember([]byte(lv.Value), newMemberGlobal(g3))
				durableEnd(saveDurable)
			}
			if p := types.AsPointer(func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(g3)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}()); p != nil && (p.Base != nil) {
				val = fb.coerceToInterface(val, p.Base)
			}
			fb.emitStore(ssaMake(unsafe.Pointer(g3)), val)
		}
	case syntax.ExprOperation:
		lv, _ := syntax.AsOperation(lhs)
		if lv.Y.IsNil() && lv.Op == token.Mul {
			ptr := fb.buildExpr(lv.X)
			_ = ptr
			if !ssaIsNil(ptr) {
				if p := types.AsPointer((ptr).SSAType()); p != nil && (p.Base != nil) {
					fb.checkElemStore(val, p.Base)
					val = fb.coerceToInterface(val, p.Base)
				}
				fb.emitStore(ptr, val)
			}
		}
	case syntax.ExprSelector:
		lv, _ := syntax.AsSelectorExpr(lhs)
		addr := fb.buildSelectorAddr(lv)
		if ssaIsNil(addr) {
			fb.reportUndefinedField(lv, fb.operandType(lv.X))
			return
		}
		if p := types.AsPointer((addr).SSAType()); p != nil && (p.Base != nil) {

			fb.checkElemStore(val, p.Base)
			val = fb.coerceToInterface(val, p.Base)
		}
		fb.emitStore(addr, val)
	case syntax.ExprIndex:
		lv, _ := syntax.AsIndexExpr(lhs)
		base := fb.buildExpr(lv.X)
		idx := fb.buildExpr(lv.Index)
		if ssaIsNil(base) || ssaIsNil(idx) {
			return
		}
		if m := types.AsTCMap(types.SafeUnderlying((base).SSAType())); m != nil {
			idx = fb.coerceToInterface(idx, m.Key)
			fb.checkElemStore(val, m.Elem)
			val = fb.coerceToInterface(val, m.Elem)
			fb.emit(func() SSAInstruction {
				__moxie_recv := (&SSAMapUpdate{Map: base, Key: idx, Value: val})
				_ = __moxie_recv
				return __moxie_recv.toInstr()
			}())
			return
		}

		var baseAddr SSAValue
		if n, ok := syntax.AsName(lv.X); ok {
			obj := fb.lookupObject([]byte(n.Value))
			_ = obj
			if obj != nil {
				if alloc, ok2 := fb.vars.get(obj); ok2 {
					baseAddr = alloc
				} else if g4 := (*SSAGlobal)(fb.fn.Pkg.Members.globalOf([]byte(n.Value))); g4 != nil {
					baseAddr = ssaMake(unsafe.Pointer(g4))
				}
			}
		} else if sel, ok11 := syntax.AsSelectorExpr(lv.X); ok11 {
			baseAddr = fb.buildSelectorAddr(sel)
		} else if op, ok12 := syntax.AsOperation(unparenExpr(lv.X)); ok12 && op.Y.IsNil() && op.Op == token.Mul {

			if pv := fb.buildExpr(op.X); !ssaIsNil(pv) {
				if p := types.AsPointer(pv.SSAType()); p != nil && p.Base != nil && types.AsArray(types.SafeUnderlying(p.Base)) != nil {
					baseAddr = pv
				}
			}
		}
		if !ssaIsNil(baseAddr) {
			if types.AsArray(types.SafeUnderlying((base).SSAType())) != nil {
				ia2 := &SSAIndexAddr{X: baseAddr, Index: idx}
				_ = ia2
				ssaTag(unsafe.Pointer(ia2), instrIndexAddr)
				ia2.typ = func() types.Type {
					__moxie_recv := types.NewPointer(ssaElemType((base).SSAType()))
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
				ia2.name = []byte(fb.nextName())
				fb.emit(ia2.toInstr())

				fb.checkElemStore(val, ssaIndexElemType((base).SSAType()))
				if p := types.AsPointer(func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(ia2)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}()); p != nil && (p.Base != nil) {
					val = fb.coerceToInterface(val, p.Base)
				}
				fb.emitStore(ssaMake(unsafe.Pointer(ia2)), val)
				return
			}
		}
		if !isIndexable((base).SSAType()) {
			fb.reportNotIndexable((base).SSAType())
			return
		}
		ia := &SSAIndexAddr{X: base, Index: idx}
		ssaTag(unsafe.Pointer(ia), instrIndexAddr)
		ia.typ = func() types.Type {
			__moxie_recv := types.NewPointer(ssaElemType((base).SSAType()))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		ia.name = []byte(fb.nextName())
		fb.emit(ia.toInstr())
		fb.checkElemStore(val, ssaIndexElemType((base).SSAType()))
		if p := types.AsPointer(func() types.Type {
			__moxie_recv := (ssaMake(unsafe.Pointer(ia)))
			_ = __moxie_recv
			return __moxie_recv.SSAType()
		}()); p != nil && (p.Base != nil) {
			val = fb.coerceToInterface(val, p.Base)
		}
		fb.emitStore(ssaMake(unsafe.Pointer(ia)), val)
	case syntax.ExprList:
		lv, _ := syntax.AsListExpr(lhs)
		{
			var zzq4 *SSAExtract
			_ = zzq4
			for __moxie_i, e := range lv.ElemList {
				_ = __moxie_i
				_ = e
				var i int32 = int32(__moxie_i)
				_ = i
				zzq4 = &SSAExtract{Tuple: val, Index: i}
				ssaTag(unsafe.Pointer(zzq4), instrExtract)
				zzq4.typ = ssaTupleElemType((val).SSAType(), i)
				zzq4.name = []byte(fb.nextName())
				fb.emit(zzq4.toInstr())
				fb.buildStore(e, ssaMake(unsafe.Pointer(zzq4)))
			}
		}
	}
}

func (fb *ssaFuncBuilder) varObject(name *syntax.Name, typ types.Type) (obj types.Object) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).varObject called on nil"))
	}
	if obj == nil {
		return func() types.Object {
			__moxie_recv := types.NewTCVar(fb.fn.Pkg.Pkg, []byte(name.Value), typ)
			_ = __moxie_recv
			return __moxie_recv.Object()
		}()
	}
	if tv := types.AsTCVar(obj); tv != nil && (tv != nil && tv.Typ != typ) {
		tv.Typ = typ
	}
	return obj
}

func (fb *ssaFuncBuilder) shortVarStore(name *syntax.Name, val SSAValue, typ types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).shortVarStore called on nil"))
	}
	if name == nil || moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("_")) {
		return
	}
	typ = defaultTypedVar(typ)

	if ex := fb.lookupObject([]byte(name.Value)); ex != nil {
		if sc, ok := fb.varScope.get(ex); ok {
			if sc == fb.scopeID {
				if existing, ok2 := fb.vars.get(ex); ok2 {
					if !ssaIsNil(val) {
						fb.emitStore(existing, val)
					}
					return
				}
			}
			if fb.parent != nil && fb.scopeIsAncestor(sc, fb.scopeID) {
				shadowErr([]byte(fb.fn.name), []byte(name.Value))
			}
		} else if fb.parent != nil && fb.bindingShadows(ex) {
			shadowErr([]byte(fb.fn.name), []byte(name.Value))
		}
	} else if fb.parent != nil && fb.fn.Pkg != nil && inNameList(fb.fn.Pkg.ImportNames, []byte(name.Value)) {

		shadowErr([]byte(fb.fn.name), []byte(name.Value))
	} else if fb.parent != nil && types.Universe.Lookup([]byte(name.Value)) != nil {

		shadowErr([]byte(fb.fn.name), []byte(name.Value))
	}
	fb.removeVar([]byte(name.Value))
	obj := fb.varObject(name, typ)
	_ = obj
	alloc := fb.emitAlloc(typ, 0)
	_ = alloc
	fb.vars.set(obj, ssaMake(unsafe.Pointer(alloc)))
	fb.varScope.set(obj, fb.scopeID)
	if !ssaIsNil(val) {
		fb.emitStore(ssaMake(unsafe.Pointer(alloc)), val)
	}
}

func (fb *ssaFuncBuilder) buildShortVarDecl(s *syntax.AssignStmt) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildShortVarDecl called on nil"))
	}
	names := ssaExprNames(s.Lhs)
	_ = names
	if int32(len(names)) == 2 {
		if ae, ok := syntax.AsAssertExpr(s.Rhs); ok {
			x := fb.buildExpr(ae.X)
			_ = x
			assertedType := durableForMember(fb.resolveType(ae.Type))
			_ = assertedType
			if !fb.checkAssertOperand(x) {
				return
			}
			if assertedType != nil {
				if ssaIsNil(x) {
					x = ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: func() types.Type {
						__moxie_recv := types.NewTCInterface(nil, nil)
						_ = __moxie_recv
						return __moxie_recv.Type()
					}()})))
				}
				ta := &SSATypeAssert{X: x, AssertedType: assertedType, CommaOk: true}
				_ = ta
				ssaTag(unsafe.Pointer(ta), instrTypeAssert)

				ta.typ = durableForMember(func() types.Type {
					__moxie_recv := types.NewTuple(types.NewTCVar(nil, moxierun.Lit("val"), assertedType), types.NewTCVar(nil, moxierun.Lit("ok"), types.Typ[types.Bool].Type()))
					_ = __moxie_recv
					return __moxie_recv.Type()
				}())
				ta.name = []byte(fb.nextName())
				fb.emit(ta.toInstr())
				{
					var zzq5 *SSAExtract
					_ = zzq5
					for __moxie_i, name := range names {
						_ = __moxie_i
						_ = name
						var i int32 = int32(__moxie_i)
						_ = i
						if moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("_")) {
							continue
						}
						zzq5 = &SSAExtract{Tuple: ssaMake(unsafe.Pointer(ta)), Index: i}
						ssaTag(unsafe.Pointer(zzq5), instrExtract)
						zzq5.typ = ssaTupleElemType(ta.typ, i)
						zzq5.name = []byte(fb.nextName())
						fb.emit(zzq5.toInstr())
						fb.shortVarStore(name, ssaMake(unsafe.Pointer(zzq5)), zzq5.typ)
					}
				}
				return
			}
		}
		if ie, ok := syntax.AsIndexExpr(s.Rhs); ok {
			x := fb.buildExpr(ie.X)
			_ = x
			idx := fb.buildExpr(ie.Index)
			_ = idx
			if !ssaIsNil(x) && !ssaIsNil(idx) {
				if mt := types.AsTCMap(types.SafeUnderlying((x).SSAType())); mt != nil {
					idx = fb.coerceToInterface(idx, mt.Key)
					l := &SSALookup{X: x, Index: idx, CommaOk: true}
					_ = l
					ssaTag(unsafe.Pointer(l), instrLookup)
					l.typ = func() types.Type {
						__moxie_recv := types.NewTuple(types.NewTCVar(nil, moxierun.Lit("v"), mt.Elem), types.NewTCVar(nil, moxierun.Lit("ok"), types.Typ[types.Bool].Type()))
						_ = __moxie_recv
						return __moxie_recv.Type()
					}()
					l.name = []byte(fb.nextName())
					fb.emit(l.toInstr())
					{
						var zzq6 *SSAExtract
						_ = zzq6
						for __moxie_i, name := range names {
							_ = __moxie_i
							_ = name
							var i int32 = int32(__moxie_i)
							_ = i
							if moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("_")) {
								continue
							}
							zzq6 = &SSAExtract{Tuple: ssaMake(unsafe.Pointer(l)), Index: i}
							ssaTag(unsafe.Pointer(zzq6), instrExtract)
							zzq6.typ = ssaTupleElemType(l.typ, i)
							zzq6.name = []byte(fb.nextName())
							fb.emit(zzq6.toInstr())
							fb.shortVarStore(name, ssaMake(unsafe.Pointer(zzq6)), zzq6.typ)
						}
					}
					return
				}
			}
		}
		if oe, ok := syntax.AsOperation(s.Rhs); ok && oe.Y.IsNil() && oe.Op == token.Recv {
			x := fb.buildExpr(oe.X)
			_ = x
			if !ssaIsNil(x) {
				elemType := ssaChanElemType((x).SSAType())
				_ = elemType
				u := &SSAUnOp{Op: OpArrow, X: x, CommaOk: true}
				_ = u
				ssaTag(unsafe.Pointer(u), instrUnOp)
				u.typ = func() types.Type {
					__moxie_recv := types.NewTuple(types.NewTCVar(nil, moxierun.Lit("v"), elemType), types.NewTCVar(nil, moxierun.Lit("ok"), types.Typ[types.Bool].Type()))
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
				u.name = []byte(fb.nextName())
				fb.emit(u.toInstr())
				{
					var zzq7 *SSAExtract
					_ = zzq7
					for __moxie_i, name := range names {
						_ = __moxie_i
						_ = name
						var i int32 = int32(__moxie_i)
						_ = i
						if moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("_")) {
							continue
						}
						zzq7 = &SSAExtract{Tuple: ssaMake(unsafe.Pointer(u)), Index: i}
						ssaTag(unsafe.Pointer(zzq7), instrExtract)
						zzq7.typ = ssaTupleElemType(u.typ, i)
						zzq7.name = []byte(fb.nextName())
						fb.emit(zzq7.toInstr())
						fb.shortVarStore(name, ssaMake(unsafe.Pointer(zzq7)), zzq7.typ)
					}
				}
				return
			}
		}
	}
	if rhsList, ok := syntax.AsListExpr(s.Rhs); ok && int32(len(rhsList.ElemList)) == int32(len(names)) {
		vals := make(ssaList, int32(len(rhsList.ElemList)))
		_ = vals
		for __moxie_i, re := range rhsList.ElemList {
			_ = __moxie_i
			_ = re
			var i int32 = int32(__moxie_i)
			_ = i
			vals[i] = fb.buildExpr(re)
		}
		for __moxie_i, name := range names {
			_ = __moxie_i
			_ = name
			var i int32 = int32(__moxie_i)
			_ = i
			if moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("_")) {
				continue
			}
			var typ types.Type
			_ = typ
			if !ssaIsNil(vals[i]) {
				typ = (vals[i]).SSAType()
			}
			fb.shortVarStore(name, vals[i], typ)
		}
		return
	}
	errsBefore := compileErrorCount()
	_ = errsBefore
	rhs := fb.buildExpr(s.Rhs)
	_ = rhs
	isTuple := false
	_ = isTuple
	var tup *types.Tuple
	_ = tup
	if !ssaIsNil(rhs) {
		tup = types.AsTuple((rhs).SSAType())
		isTuple = tup != nil
	}
	{
		var zzq8 *SSAExtract
		_ = zzq8
		for __moxie_i, name := range names {
			_ = __moxie_i
			_ = name
			var i int32 = int32(__moxie_i)
			_ = i
			if moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("_")) {
				continue
			}
			var typ types.Type
			_ = typ
			if !ssaIsNil(rhs) {
				if isTuple && i < tup.Len() {
					typ = tup.At(i).Typ
				} else if i == 0 {
					typ = (rhs).SSAType()
				}
			}
			if typ == nil {

				if compileErrorCount() == errsBefore {
					k := []byte(nodeKind(s.Rhs))
					_ = k

					isTypeKind := int32(len(k)) >= 5 && moxierun.BytesEqual([]byte(k[int32(len(k))-5:]), moxierun.Lit(" type"))
					_ = isTypeKind
					if isTypeKind {
						reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("cannot use a "), []byte(k), moxierun.Lit(" as a value")}))
					} else {
						fnName := moxierun.Lit("")
						_ = fnName
						if fb.fn != nil {
							fnName = moxierun.Concat(moxierun.Lit(" in "), []byte(fb.fn.name))
						}
						reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("cannot resolve the type of "), []byte(name.Value), []byte(fnName), moxierun.Lit(" - the right-hand side is not a value")}))
					}
				}
				typ = types.Typ[types.Int32].Type()
			}
			var initVal SSAValue
			_ = initVal
			if !ssaIsNil(rhs) {
				if isTuple {
					zzq8 = &SSAExtract{Tuple: rhs, Index: i}
					ssaTag(unsafe.Pointer(zzq8), instrExtract)
					zzq8.typ = typ
					zzq8.name = []byte(fb.nextName())
					fb.emit(zzq8.toInstr())
					initVal = ssaMake(unsafe.Pointer(zzq8))
				} else if i == 0 {
					initVal = rhs
				}
			}
			if typ != nil && isUntypedBasicType(typ) {
				fb.checkDefaultRepr(initVal, moxierun.Concat(moxierun.Lit("assignment to "), []byte(name.Value)))
			}
			fb.shortVarStore(name, initVal, typ)
		}
	}
}

func (fb *ssaFuncBuilder) buildLocalDecl(d syntax.Decl) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildLocalDecl called on nil"))
	}
	switch d.KindOf() {
	case syntax.DeclVar:
		dd, _ := syntax.AsVarDecl(d)
		var typ types.Type
		if typ == nil && !dd.Type.IsNil() {
			typ = fb.resolveType(dd.Type)
		}

		var initVal SSAValue
		var multiVals []SSAValue
		if vl, isList := syntax.AsListExpr(dd.Values); isList && int32(len(dd.NameList)) > 1 && int32(len(vl.ElemList)) == int32(len(dd.NameList)) {
			multiVals = make([]SSAValue, int32(len(vl.ElemList)))
			for mi := int32(0); mi < int32(len(vl.ElemList)); mi++ {
				multiVals[mi] = fb.buildExpr(vl.ElemList[mi])
			}
			initVal = multiVals[0]
		} else {
			initVal = fb.buildExpr(dd.Values)
		}
		if !dd.Type.IsNil() && !ssaIsNil(initVal) && typ != nil {

			if bin := (*SSABinOp)(asSSABinOp(initVal)); bin != nil && (bin != nil && bin.untypedShift) {
				retypeUntypedShift(ssaMake(unsafe.Pointer(bin)), typ)
			}
			fb.checkAssignable(initVal, typ, moxierun.Lit("variable declaration"))
		}
		if typ == nil && !ssaIsNil(initVal) {

			typ = (initVal).SSAType()
			if isUntypedBasicType(typ) {
				fb.checkDefaultRepr(initVal, moxierun.Lit("variable declaration"))
			}
			typ = defaultTypedVar(typ)
		}
		for __moxie_i, name := range dd.NameList {
			_ = __moxie_i
			_ = name
			var ni int32 = int32(__moxie_i)
			_ = ni
			if moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("_")) {
				continue
			}

			if fb.parent != nil {
				if ex := fb.lookupObject([]byte(name.Value)); ex != nil {
					if fb.bindingShadows(ex) {
						shadowErr([]byte(fb.fn.name), []byte(name.Value))
					}
				} else if fb.fn.Pkg != nil && inNameList(fb.fn.Pkg.ImportNames, []byte(name.Value)) {

					shadowErr([]byte(fb.fn.name), []byte(name.Value))
				} else if types.Universe.Lookup([]byte(name.Value)) != nil {
					shadowErr([]byte(fb.fn.name), []byte(name.Value))
				}
			}
			fb.removeVar([]byte(name.Value))
			var obj types.Object
			_ = obj
			if obj == nil {
				obj = func() types.Object {
					__moxie_recv := types.NewTCVar(fb.fn.Pkg.Pkg, []byte(name.Value), typ)
					_ = __moxie_recv
					return __moxie_recv.Object()
				}()
			}
			if tv := types.AsTCVar(obj); tv != nil && (tv != nil && tv.Typ == nil) {
				tv.Typ = typ
			}
			alloc := fb.emitAlloc(types.ObjectType(obj), 0)
			_ = alloc
			fb.vars.set(obj, ssaMake(unsafe.Pointer(alloc)))
			fb.varScope.set(obj, fb.scopeID)
			growAllocs(&fb.fn.Locals, alloc)
			v := initVal
			_ = v
			if multiVals != nil && ni < int32(len(multiVals)) {
				v = multiVals[ni]
				if !ssaIsNil(v) {
					if bin := (*SSABinOp)(asSSABinOp(v)); bin != nil && (bin != nil && bin.untypedShift) {
						retypeUntypedShift(ssaMake(unsafe.Pointer(bin)), types.ObjectType(obj))
					}
					fb.checkAssignable(v, types.ObjectType(obj), moxierun.Lit("variable declaration"))
				}
			}
			if !ssaIsNil(v) {
				v = fb.coerceToInterface(v, types.ObjectType(obj))
				fb.emitStore(ssaMake(unsafe.Pointer(alloc)), v)
			} else {
				fb.emitStore(ssaMake(unsafe.Pointer(alloc)), ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.ObjectType(obj), val: nil}))))
			}
		}
	case syntax.DeclConst:
		dd, _ := syntax.AsConstDecl(d)
		if int32(len(fb.localConsts.ents)) == 0 {
			fb.localConsts.ents = make([]cstEnt, 1024)
		}

		if dd.Group == nil {
			fb.iotaVal = 0
			fb.lastConstGroup = nil
		} else if dd.Group == fb.lastConstGroup {
			fb.iotaVal++
		} else {
			fb.lastConstGroup = dd.Group
			fb.iotaVal = 0
		}
		if dd.Values.IsNil() && int32(len(dd.NameList)) == 1 {
			fb.localConsts.set([]byte(dd.NameList[0].Value), &SSAConst{kind: ValKindConst, typ: types.Typ[types.UntypedInt].Type(), val: func() types.ConstVal {
				__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: fb.iotaVal})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()})
		} else if !dd.Values.IsNil() {
			if list, ok := syntax.AsListExpr(dd.Values); ok {
				for __moxie_i, name := range dd.NameList {
					_ = __moxie_i
					_ = name
					var i int32 = int32(__moxie_i)
					_ = i
					if i < int32(len(list.ElemList)) {
						if cv := fb.evalLocalConstExpr(list.ElemList[i], fb.iotaVal); cv != nil {
							fb.localConsts.set([]byte(name.Value), &SSAConst{kind: ValKindConst, typ: constValType(cv), val: cv})
						}
					}
				}
			} else if int32(len(dd.NameList)) == 1 {
				if cv := fb.evalLocalConstExpr(dd.Values, fb.iotaVal); cv != nil {
					fb.localConsts.set([]byte(dd.NameList[0].Value), &SSAConst{kind: ValKindConst, typ: constValType(cv), val: cv})
				}
			}
		}
	case syntax.DeclType:
		dd, _ := syntax.AsTypeDecl(d)
		if dd.Name != nil {

			savedArena := runtime.CurrentArena()
			_ = savedArena
			runtime.SetCurrentArena(cctx.compileArena)
			placeholder := types.NewNamed(types.NewTypeName(fb.fn.Pkg.Pkg, []byte(dd.Name.Value), nil), nil)
			_ = placeholder
			fb.localTypes.set([]byte(dd.Name.Value), placeholder.Type())
			resolved := fb.resolveTypeAST(dd.Type)
			_ = resolved
			if resolved != nil {
				placeholder.Under = resolved
			}
			runtime.SetCurrentArena(savedArena)
			bad := false
			_ = bad
			if fb.typeSubst.len() == 0 && !dd.Type.IsNil() {

				ls := types.NewScope(fb.resScope())
				_ = ls
				for lti := int32(0); lti < fb.localTypes.len(); lti++ {
					ln, lt := fb.localTypes.at(lti)
					_ = ln
					_ = lt
					ls.Insert(func() types.Object {
						__moxie_recv := types.NewTypeName(fb.fn.Pkg.Pkg, []byte(ln), lt)
						_ = __moxie_recv
						return __moxie_recv.Object()
					}())
				}
				if resolved != nil {
					ls.Insert(func() types.Object {
						__moxie_recv := types.NewTypeName(fb.fn.Pkg.Pkg, []byte(dd.Name.Value), resolved)
						_ = __moxie_recv
						return __moxie_recv.Object()
					}())
				}
				badName := []byte(firstUnresolvedTypeName(dd.Type, ls))
				_ = badName
				if int32(len(badName)) > 0 {
					bad = true
					addCompileError(moxierun.Concat(moxierun.Lit("undefined: "), []byte(badName)))
				}
			}

			if bad || resolved == nil {
				fb.localTypes.del([]byte(dd.Name.Value))
			} else {
				tagLocalType(placeholder.Obj)
				registerLocalType(placeholder)
			}
		}
	}
}

func (fb *ssaFuncBuilder) wordType() (t types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).wordType called on nil"))
	}
	if cctx != nil && cctx.universe != nil && cctx.universe.Uintptr != nil && cctx.universe.Uintptr.Typ != nil {
		return cctx.universe.Uintptr.Typ
	}
	return types.Typ[types.Uint64].Type()
}

func (fb *ssaFuncBuilder) evalLocalConstExpr(e syntax.Expr, iotaVal int64) (c types.ConstVal) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).evalLocalConstExpr called on nil"))
	}
	if e.IsNil() {
		return nil
	}
	switch e.KindOf() {
	case syntax.ExprBasicLit:
		ev, _ := syntax.AsBasicLit(e)
		return types.EvalBasicLitLocal(ev)
	case syntax.ExprName:
		ev, _ := syntax.AsName(e)
		if moxierun.BytesEqual([]byte(ev.Value), moxierun.Lit("iota")) {
			return func() types.ConstVal {
				__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: iotaVal})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		if lc := fb.localConsts.get([]byte(ev.Value)); lc != nil && lc.val != nil {
			return lc.val
		}
		return tcEvalConstExpr(e, fb.resScope(), iotaVal)
	case syntax.ExprOperation:
		ev, _ := syntax.AsOperation(e)
		if ev.Y.IsNil() {
			xr2 := fb.evalLocalConstExpr(ev.X, iotaVal)
			_ = xr2
			if xr2 == nil {
				return nil
			}
			return types.EvalUnaryLocal(ev.Op, xr2)
		}
		xr := fb.evalLocalConstExpr(ev.X, iotaVal)
		yr := fb.evalLocalConstExpr(ev.Y, iotaVal)
		if xr == nil || yr == nil {
			return nil
		}

		if ev.Op == token.Add {
			xs := types.AsConstStr(xr) != nil
			_ = xs
			ys := types.AsConstStr(yr) != nil
			_ = ys
			if xs || ys {
				addCompileError(moxierun.Concat([]byte(fb.errPos()), moxierun.Lit("'+' is not allowed for text concatenation, use | operator")))
				return nil
			}
		}
		return types.EvalBinaryLocal(ev.Op, xr, yr)
	case syntax.ExprParen:
		ev, _ := syntax.AsParenExpr(e)
		return fb.evalLocalConstExpr(ev.X, iotaVal)
	case syntax.ExprSelector:
		ev, _ := syntax.AsSelectorExpr(e)

		if pkgName, ok := syntax.AsName(ev.X); ok {
			if pn := types.AsPkgName(fb.lookupObject([]byte(pkgName.Value))); pn != nil && (pn != nil && pn.Imported != nil && pn.Imported.Scope != nil) {
				if obj := pn.Imported.Scope.Lookup([]byte(ev.Sel.Value)); obj != nil {
					if k := types.AsTCConst(obj); k != nil && (k != nil && k.Val != nil) {
						return k.Val
					}
				}
			}
		}
		return tcEvalConstExpr(e, fb.resScope(), iotaVal)
	case syntax.ExprCall:
		ev, _ := syntax.AsCallExpr(e)
		if name, ok := syntax.AsName(ev.Fun); ok && moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("len")) && int32(len(ev.ArgList)) == 1 {
			lenArg := fb.evalLocalConstExpr(ev.ArgList[0], iotaVal)
			_ = lenArg
			if cs := types.AsConstStr(lenArg); cs != nil {
				return func() types.ConstVal {
					__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: int64(int32(len(cs.S)))})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}

			if arr := types.AsArray(types.SafeUnderlying(fb.exprStaticType(ev.ArgList[0]))); arr != nil {
				return func() types.ConstVal {
					__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: arr.Len})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
		}
		if sel, ok := syntax.AsSelectorExpr(ev.Fun); ok {
			if pg, ok2 := syntax.AsName(sel.X); ok2 && moxierun.BytesEqual([]byte(pg.Value), moxierun.Lit("unsafe")) && int32(len(ev.ArgList)) == 1 {
				switch {
				case moxierun.BytesEqual([]byte(sel.Sel.Value), moxierun.Lit("Offsetof")):
					if off, ok3 := fb.evalOffsetofArg(ev.ArgList[0]); ok3 {
						return func() types.ConstVal {
							__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: off})
							_ = __moxie_recv
							return __moxie_recv.Const()
						}()
					}
					return nil
				case moxierun.BytesEqual([]byte(sel.Sel.Value), moxierun.Lit("Sizeof")):
					if t := fb.exprStaticType(ev.ArgList[0]); t != nil {
						return func() types.ConstVal {
							__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: types.TypeSize(t)})
							_ = __moxie_recv
							return __moxie_recv.Const()
						}()
					}
					return nil
				case moxierun.BytesEqual([]byte(sel.Sel.Value), moxierun.Lit("Alignof")):
					if t := fb.exprStaticType(ev.ArgList[0]); t != nil {
						return func() types.ConstVal {
							__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: types.TypeAlign(t)})
							_ = __moxie_recv
							return __moxie_recv.Const()
						}()
					}
					return nil
				}
			}
		}
		if int32(len(ev.ArgList)) != 1 {
			return nil
		}
		inner := fb.evalLocalConstExpr(ev.ArgList[0], iotaVal)
		if inner == nil {
			return nil
		}
		targetType := tcResolveNameInline(ev.Fun, fb.resScope())
		if targetType == nil {
			return inner
		}
		return types.ConvertConstLocal(inner, targetType)
	}
	return nil
}

func (fb *ssaFuncBuilder) operandType(e syntax.Expr) (t types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).operandType called on nil"))
	}
	if e.IsNil() {
		return nil
	}
	if t = fb.exprStaticType(e); t != nil {
		return t
	}
	block := fb.currentBlock
	_ = block
	n := int32(0)
	_ = n
	if block != nil {
		n = int32(len(block.Instrs))
	}
	savedCounter := fb.counter
	_ = savedCounter
	v := fb.buildExpr(e)
	_ = v
	if block != nil && int32(len(block.Instrs)) > n {
		block.Instrs = moxierun.Resize(block.Instrs, n)
	}
	fb.counter = savedCounter
	if !ssaIsNil(v) {
		return (v).SSAType()
	}
	return nil
}

func (fb *ssaFuncBuilder) exprStaticType(e syntax.Expr) (t types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).exprStaticType called on nil"))
	}
	switch e.KindOf() {
	case syntax.ExprName:
		ex, _ := syntax.AsName(e)
		if obj := fb.lookupObject([]byte(ex.Value)); obj != nil {
			return types.ObjectType(obj)
		}
	case syntax.ExprParen:
		ex, _ := syntax.AsParenExpr(e)
		return fb.exprStaticType(ex.X)
	case syntax.ExprOperation:
		ex, _ := syntax.AsOperation(e)
		if ex.Y.IsNil() && ex.Op == token.And {
			if bt := fb.exprStaticType(ex.X); bt != nil {
				return func() types.Type {
					__moxie_recv := types.NewPointer(bt)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
			}
			return nil
		}
		if ex.Y.IsNil() && ex.Op == token.Mul {
			if p := types.AsPointer(types.SafeUnderlying(fb.exprStaticType(ex.X))); p != nil {
				return p.Base
			}
		}
	case syntax.ExprCall:
		ex, _ := syntax.AsCallExpr(e)
		if sig := types.AsSignature(types.SafeUnderlying(fb.exprStaticType(ex.Fun))); sig != nil && (sig != nil && sig.Results != nil && sig.Results.Len() > 0) {
			return sig.Results.At(0).Typ
		}
	case syntax.ExprCompositeLit:
		ex, _ := syntax.AsCompositeLit(e)
		if !ex.Type.IsNil() {
			return fb.resolveType(ex.Type)
		}
	case syntax.ExprSelector:
		ex, _ := syntax.AsSelectorExpr(e)
		bt := fb.exprStaticType(ex.X)
		if bt == nil {
			return nil
		}
		st := types.AsTCStruct(types.SafeUnderlying(bt))
		ok := st != nil
		if !ok {
			return nil
		}
		if i := fb.fieldIndex(st.Type(), []byte(ex.Sel.Value)); i >= 0 {
			return st.Field(i).Typ
		}
		path := fb.findEmbeddedFieldPath(st.Type(), []byte(ex.Sel.Value))
		if int32(len(path)) == 0 {
			return nil
		}
		var cur types.Type = st.Type()
		for _, idx := range path {
			_ = idx
			cur = fb.fieldType(cur, idx)
		}
		return cur
	case syntax.ExprIndex:
		ex, _ := syntax.AsIndexExpr(e)
		if u := types.AsSlice(types.SafeUnderlying(fb.exprStaticType(ex.X))); u != nil {
			return u.Elem
		}
		if u := types.AsArray(types.SafeUnderlying(fb.exprStaticType(ex.X))); u != nil {
			return u.Elem
		}
	}
	return nil
}

func (fb *ssaFuncBuilder) evalOffsetofArg(e syntax.Expr) (off int64, ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).evalOffsetofArg called on nil"))
	}
	sel, isSel := syntax.AsSelectorExpr(e)
	_ = sel
	_ = isSel
	if !isSel || sel == nil || sel.Sel == nil {
		return 0, false
	}
	st := types.AsTCStruct(types.SafeUnderlying(fb.operandType(sel.X)))
	_ = st
	isStruct := st != nil
	_ = isStruct
	if !isStruct {
		return 0, false
	}
	if i := fb.fieldIndex(st.Type(), []byte(sel.Sel.Value)); i >= 0 {
		return int64(structFieldOffset(st, i)), true
	}
	path := fb.findEmbeddedFieldPath(st.Type(), []byte(sel.Sel.Value))
	_ = path
	if int32(len(path)) < 2 {
		return 0, false
	}
	var total int64
	_ = total
	var cur types.Type = st.Type()
	_ = cur
	for __moxie_i, idx := range path {
		_ = __moxie_i
		_ = idx
		var pi int32 = int32(__moxie_i)
		_ = pi
		cst := types.AsTCStruct(types.SafeUnderlying(cur))
		_ = cst
		isS := cst != nil
		_ = isS
		if !isS {
			return 0, false
		}
		total += int64(structFieldOffset(cst, idx))
		cur = fb.fieldType(cur, idx)
		if pi < int32(len(path))-1 {
			if types.AsPointer(types.SafeUnderlying(cur)) != nil {

				return 0, false
			}
		}
	}
	return total, true
}

func (fb *ssaFuncBuilder) buildIf(s *syntax.IfStmt) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildIf called on nil"))
	}

	ifScope := fb.enterBlock()
	_ = ifScope
	if !s.Init.IsNil() {
		fb.buildStmt(s.Init)
	}
	if fb.currentBlock == nil {
		fb.exitBlock(ifScope)
		return
	}
	cond := fb.buildExpr(s.Cond)
	_ = cond
	if ssaIsNil(cond) {
		fb.exitBlock(ifScope)
		return
	}
	fb.requireBool(cond, moxierun.Lit("if"))
	thenBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("if.then")))
	_ = thenBlock
	var elseBlock *SSABasicBlock
	_ = elseBlock
	doneBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("if.done")))
	_ = doneBlock
	if !s.Else.IsNil() {
		elseBlock = (*SSABasicBlock)(fb.newBlock(moxierun.Lit("if.else")))
	} else {
		elseBlock = doneBlock
	}
	fb.emit(func() SSAInstruction {
		__moxie_recv := (&SSAIf{Cond: cond})
		_ = __moxie_recv
		return __moxie_recv.toInstr()
	}())
	fb.pushSucc(fb.currentBlock, thenBlock)
	fb.pushSucc(fb.currentBlock, elseBlock)
	fb.pushPred(thenBlock, fb.currentBlock)
	fb.pushPred(elseBlock, fb.currentBlock)
	thenScope := fb.enterBlock()
	_ = thenScope
	fb.currentBlock = thenBlock
	fb.buildBlock(s.Then)
	if fb.currentBlock != nil && !fb.blockTerminated(fb.currentBlock) {
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAJump{Comment: moxierun.Lit("if.done")})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		fb.pushSucc(fb.currentBlock, doneBlock)
		fb.pushPred(doneBlock, fb.currentBlock)
	}
	fb.exitBlock(thenScope)
	if !s.Else.IsNil() {
		elseScope := fb.enterBlock()
		_ = elseScope
		fb.currentBlock = elseBlock
		fb.buildStmt(s.Else)
		if fb.currentBlock != nil && !fb.blockTerminated(fb.currentBlock) {
			fb.emit(func() SSAInstruction {
				__moxie_recv := (&SSAJump{Comment: moxierun.Lit("if.done")})
				_ = __moxie_recv
				return __moxie_recv.toInstr()
			}())
			fb.pushSucc(fb.currentBlock, doneBlock)
			fb.pushPred(doneBlock, fb.currentBlock)
		}
		fb.exitBlock(elseScope)
	}
	fb.currentBlock = doneBlock
	fb.exitBlock(ifScope)
}

func (fb *ssaFuncBuilder) buildFor(s *syntax.ForStmt) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildFor called on nil"))
	}

	forScope := fb.enterBlock()
	_ = forScope
	if !s.Init.IsNil() {
		if rc, ok := syntax.AsRangeClause(s.Init); ok {
			fb.buildRangeLoop(s, rc)
			fb.exitBlock(forScope)
			return
		}
		fb.buildStmt(s.Init)
	}
	condBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("for.cond")))
	_ = condBlock
	bodyBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("for.body")))
	_ = bodyBlock
	postBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("for.post")))
	_ = postBlock
	doneBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("for.done")))
	_ = doneBlock
	fb.emit(func() SSAInstruction {
		__moxie_recv := (&SSAJump{Comment: moxierun.Lit("for.cond")})
		_ = __moxie_recv
		return __moxie_recv.toInstr()
	}())
	fb.pushSucc(fb.currentBlock, condBlock)
	fb.pushPred(condBlock, fb.currentBlock)
	growLoopStates(&fb.loops, ssaLoopState{label: []byte(fb.pendingLabel), body: bodyBlock, post: postBlock, done: doneBlock})
	fb.pendingLabel = moxierun.Lit("")
	fb.currentBlock = condBlock
	if !s.Cond.IsNil() {
		cond := fb.buildExpr(s.Cond)
		_ = cond
		if !ssaIsNil(cond) {
			fb.requireBool(cond, moxierun.Lit("for"))
			fb.emit(func() SSAInstruction {
				__moxie_recv := (&SSAIf{Cond: cond})
				_ = __moxie_recv
				return __moxie_recv.toInstr()
			}())
			fb.pushSucc(fb.currentBlock, bodyBlock)
			fb.pushSucc(fb.currentBlock, doneBlock)
			fb.pushPred(bodyBlock, condBlock)
			fb.pushPred(doneBlock, condBlock)
		}
	} else {
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAJump{Comment: moxierun.Lit("for.body")})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		fb.pushSucc(fb.currentBlock, bodyBlock)
		fb.pushPred(bodyBlock, condBlock)
	}
	fb.currentBlock = bodyBlock
	fb.buildBlock(s.Body)
	if fb.currentBlock != nil && !fb.blockTerminated(fb.currentBlock) {
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAJump{Comment: moxierun.Lit("for.post")})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		fb.pushSucc(fb.currentBlock, postBlock)
		fb.pushPred(postBlock, fb.currentBlock)
	}
	fb.currentBlock = postBlock
	if !s.Post.IsNil() {
		fb.buildStmt(s.Post)
	}
	if fb.currentBlock != nil {
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAJump{Comment: moxierun.Lit("for.cond")})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		fb.pushSucc(fb.currentBlock, condBlock)
		fb.pushPred(condBlock, fb.currentBlock)
	}
	fb.exitBlock(forScope)
	fb.loops = moxierun.Resize(fb.loops, int32(len(fb.loops))-1)
	fb.currentBlock = doneBlock
}

func (fb *ssaFuncBuilder) buildRangeLoop(s *syntax.ForStmt, rc *syntax.RangeClause) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildRangeLoop called on nil"))
	}
	rangeScope := fb.enterBlock()
	_ = rangeScope
	iterExpr := fb.buildExpr(rc.X)
	_ = iterExpr
	if ssaIsNil(iterExpr) {
		return
	}
	r := &SSARange{X: iterExpr}
	_ = r
	ssaTag(unsafe.Pointer(r), instrRange)
	r.typ = types.Typ[types.Invalid].Type()
	r.name = []byte(fb.nextName())
	fb.emit(r.toInstr())
	bodyBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("range.body")))
	_ = bodyBlock
	doneBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("range.done")))
	_ = doneBlock
	condBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("range.cond")))
	_ = condBlock
	growLoopStates(&fb.loops, ssaLoopState{label: []byte(fb.pendingLabel), body: bodyBlock, post: condBlock, done: doneBlock})
	fb.pendingLabel = moxierun.Lit("")
	fb.emit(func() SSAInstruction {
		__moxie_recv := (&SSAJump{Comment: moxierun.Lit("range.cond")})
		_ = __moxie_recv
		return __moxie_recv.toInstr()
	}())
	fb.pushSucc(fb.currentBlock, condBlock)
	fb.pushPred(condBlock, fb.currentBlock)
	fb.currentBlock = condBlock
	iterSSAType := (iterExpr).SSAType()
	_ = iterSSAType
	if iterSSAType == nil {
		switch rc.X.KindOf() {
		case syntax.ExprSelector:
			x, _ := syntax.AsSelectorExpr(rc.X)
			if x != nil {
				tv := x.GetTypeInfo()
				_ = tv
				if tv.Type != nil {
					if tv.Type != nil {
						iterSSAType = tv.Type
					}
				}
			}
		case syntax.ExprName:
			x, _ := syntax.AsName(rc.X)
			if x != nil {
				tv := x.GetTypeInfo()
				_ = tv
				if tv.Type != nil {
					if tv.Type != nil {
						iterSSAType = tv.Type
					}
				}
			}
		}
		if iterSSAType == nil {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("WARN: unresolved range type in "), []byte(fb.fn.Pkg.Pkg.Path), moxierun.Lit("."), []byte(fb.fn.name), moxierun.Lit("\n")}))
			return
		}
	}
	nxt := &SSANext{Iter: ssaMake(unsafe.Pointer(r)), IsString: ssaIsStringType(iterSSAType)}
	_ = nxt
	ssaTag(unsafe.Pointer(nxt), instrNext)
	keyTyp := asType(types.Typ[types.Int32].Type())
	_ = keyTyp
	valTyp := asType(types.Typ[types.Invalid].Type())
	_ = valTyp
	iterT := iterSSAType
	_ = iterT
	iterU := types.SafeUnderlying(iterT)
	_ = iterU
	if bt := types.AsBasic(iterU); bt != nil && (bt.Info&types.IsInteger != 0) {

		keyTyp = iterT
	} else if sl := types.AsSlice(iterU); sl != nil {
		valTyp = sl.Elem
	} else if sl2 := types.AsSlice(iterT); sl2 != nil {
		valTyp = sl2.Elem
	} else if mt2 := types.AsTCMap(iterU); mt2 != nil {
		keyTyp = mt2.Key
		valTyp = mt2.Elem
	} else if mt3 := types.AsTCMap(iterT); mt3 != nil {
		keyTyp = mt3.Key
		valTyp = mt3.Elem
	} else if ar2 := types.AsArray(iterU); ar2 != nil {
		valTyp = ar2.Elem
	} else if ar3 := types.AsArray(iterT); ar3 != nil {
		valTyp = ar3.Elem
	} else if p := types.AsPointer(iterU); p != nil && (p.Base != nil) {
		if ar4 := types.AsArray(types.SafeUnderlying(p.Base)); ar4 != nil {
			valTyp = ar4.Elem
		}
	}
	if valTyp == asType(types.Typ[types.Invalid].Type()) && ssaIsStringType(iterSSAType) {
		valTyp = asType(types.Typ[types.Uint8].Type())
	}
	nxt.typ = func() types.Type {
		__moxie_recv := types.NewTuple(types.NewTCVar(nil, moxierun.Lit("ok"), types.Typ[types.Bool].Type()), types.NewTCVar(nil, moxierun.Lit("k"), keyTyp), types.NewTCVar(nil, moxierun.Lit("v"), valTyp))
		_ = __moxie_recv
		return __moxie_recv.Type()
	}()
	nxt.name = []byte(fb.nextName())
	fb.emit(nxt.toInstr())
	okExt := &SSAExtract{Tuple: ssaMake(unsafe.Pointer(nxt)), Index: 0}
	_ = okExt
	ssaTag(unsafe.Pointer(okExt), instrExtract)
	okExt.typ = types.Typ[types.Bool].Type()
	okExt.name = []byte(fb.nextName())
	fb.emit(okExt.toInstr())
	fb.emit(func() SSAInstruction {
		__moxie_recv := (&SSAIf{Cond: ssaMake(unsafe.Pointer(okExt))})
		_ = __moxie_recv
		return __moxie_recv.toInstr()
	}())
	fb.pushSucc(fb.currentBlock, bodyBlock)
	fb.pushSucc(fb.currentBlock, doneBlock)
	fb.pushPred(bodyBlock, condBlock)
	fb.pushPred(doneBlock, condBlock)
	rangeScope = fb.enterBlock()
	fb.currentBlock = bodyBlock
	if !rc.Lhs.IsNil() && rc.Def {
		names := ssaExprNames(rc.Lhs)
		_ = names
		{
			var zzq9 *SSAExtract
			_ = zzq9
			for __moxie_i, name := range names {
				_ = __moxie_i
				_ = name
				var i int32 = int32(__moxie_i)
				_ = i
				if moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("_")) {
					continue
				}
				zzq9 = &SSAExtract{Tuple: ssaMake(unsafe.Pointer(nxt)), Index: i + 1}
				ssaTag(unsafe.Pointer(zzq9), instrExtract)
				zzq9.typ = ssaTupleElemType(nxt.typ, i+1)
				zzq9.name = []byte(fb.nextName())
				fb.emit(zzq9.toInstr())
				obj := fb.varObject(name, zzq9.typ)
				_ = obj
				fb.removeVar([]byte(name.Value))
				alloc := fb.emitAlloc(zzq9.typ, 0)
				_ = alloc
				fb.vars.set(obj, ssaMake(unsafe.Pointer(alloc)))
				fb.emitStore(ssaMake(unsafe.Pointer(alloc)), ssaMake(unsafe.Pointer(zzq9)))
			}
		}
	} else if !rc.Lhs.IsNil() && !rc.Def {
		names := ssaExprNames(rc.Lhs)
		_ = names
		{
			var zzq10 *SSAExtract
			_ = zzq10
			for __moxie_i, name := range names {
				_ = __moxie_i
				_ = name
				var i int32 = int32(__moxie_i)
				_ = i
				if moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("_")) {
					continue
				}
				zzq10 = &SSAExtract{Tuple: ssaMake(unsafe.Pointer(nxt)), Index: i + 1}
				ssaTag(unsafe.Pointer(zzq10), instrExtract)
				zzq10.typ = ssaTupleElemType(nxt.typ, i+1)
				zzq10.name = []byte(fb.nextName())
				fb.emit(zzq10.toInstr())
				fb.buildStore(exprName(name), ssaMake(unsafe.Pointer(zzq10)))
			}
		}
	}
	fb.buildBlock(s.Body)
	if fb.currentBlock != nil && !fb.blockTerminated(fb.currentBlock) {
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAJump{Comment: moxierun.Lit("range.cond")})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		fb.pushSucc(fb.currentBlock, condBlock)
		fb.pushPred(condBlock, fb.currentBlock)
	}
	fb.exitBlock(rangeScope)
	fb.loops = moxierun.Resize(fb.loops, int32(len(fb.loops))-1)
	fb.currentBlock = doneBlock
}

func (fb *ssaFuncBuilder) buildSwitch(s *syntax.SwitchStmt) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildSwitch called on nil"))
	}

	switchScope := fb.enterBlock()
	_ = switchScope
	if !s.Init.IsNil() {
		fb.buildStmt(s.Init)
	}
	if fb.currentBlock == nil {
		fb.exitBlock(switchScope)
		return
	}
	doneBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("switch.done")))
	_ = doneBlock
	savedLoops := fb.loops
	_ = savedLoops
	growLoopStates(&fb.loops, ssaLoopState{label: []byte(fb.pendingLabel), done: doneBlock})
	fb.pendingLabel = moxierun.Lit("")
	if !s.Tag.IsNil() {
		if tsg, ok := syntax.AsTypeSwitchGuard(s.Tag); ok {
			fb.buildTypeSwitch(s, tsg, doneBlock)
			fb.loops = savedLoops
			fb.currentBlock = doneBlock
			fb.exitBlock(switchScope)
			return
		}
	}
	var tag SSAValue
	_ = tag
	if !s.Tag.IsNil() {
		tag = fb.buildExpr(s.Tag)
	}

	var defaultClause *syntax.CaseClause
	_ = defaultClause
	for _, clause := range s.Body {
		_ = clause
		if clause.Cases.IsNil() {
			defaultClause = clause
			break
		}
	}
	var defaultBlock *SSABasicBlock
	_ = defaultBlock
	if defaultClause != nil {
		defaultBlock = (*SSABasicBlock)(fb.newBlock(moxierun.Lit("switch.default")))
	}

	{
		dupSeen := newStrSetGrow(runtime.CurrentArena())
		_ = dupSeen

		dupOne := make([]syntax.Expr, 1)
		_ = dupOne
		var dupExprs []syntax.Expr
		_ = dupExprs
		for _, clause := range s.Body {
			_ = clause
			if clause.Cases.IsNil() {
				continue
			}
			dupOne[0] = clause.Cases
			dupExprs = dupOne
			if list, ok := syntax.AsListExpr(clause.Cases); ok {
				dupExprs = list.ElemList
			}
			for _, de := range dupExprs {
				_ = de
				cv := tcEvalConstExpr(de, fb.fileScope, -1)
				_ = cv
				if cv == nil {
					continue
				}
				dkey := []byte(types.ConstText(cv))
				_ = dkey
				if dupSeen.has([]byte(dkey)) {
					addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("duplicate case in switch: "), []byte(dkey), moxierun.Lit(" appears twice")}))
					continue
				}
				dupSeen.add([]byte(dkey))
			}
		}
	}
	{
		var zzq11 []syntax.Expr
		_ = zzq11

		oneCase := make([]syntax.Expr, 1)
		_ = oneCase
		for _, clause := range s.Body {
			_ = clause
			if clause.Cases.IsNil() {
				continue
			}
			caseBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("switch.case")))
			_ = caseBlock
			nextBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("switch.next")))
			_ = nextBlock
			if !clause.Cases.IsNil() && !ssaIsNil(tag) {
				var cond SSAValue
				_ = cond
				oneCase[0] = clause.Cases
				zzq11 = oneCase
				if list, ok := syntax.AsListExpr(clause.Cases); ok {
					zzq11 = list.ElemList
				}
				{
					var zzq12 *SSAConst
					_ = zzq12
					_ = zzq12
					var zzq13 *SSABinOp
					_ = zzq13
					_ = zzq13
					var zzq14 *SSABinOp
					_ = zzq14
					_ = zzq14
					{
						var zzq50 *SSAConst
						_ = zzq50
						var zzq51 *SSABinOp
						_ = zzq51
						var zzq52 *SSABinOp
						_ = zzq52
						for _, ce := range zzq11 {
							_ = ce
							caseVal := fb.buildExpr(ce)
							_ = caseVal

							if tc := (*SSAConst)(asSSAConst(tag)); tc != nil {
								if cc := (*SSAConst)(asSSAConst(caseVal)); cc != nil {
									eq := ssaConstEqual(tc, cc)
									_ = eq
									zzq50 = &SSAConst{kind: ValKindConst, typ: types.Typ[types.Bool].Type(), val: func() types.ConstVal {
										__moxie_recv := (&types.ConstBool{Kind: types.ConstBoolKind, V: eq})
										_ = __moxie_recv
										return __moxie_recv.Const()
									}()}
									if ssaIsNil(cond) {
										cond = ssaMake(unsafe.Pointer(zzq50))
									} else {

										if pc := (*SSAConst)(asSSAConst(cond)); pc != nil {
											if pb := types.AsConstBool(pc.val); pb != nil {
												if pb.V {
													cond = ssaMake(unsafe.Pointer(pc))
												} else {
													cond = ssaMake(unsafe.Pointer(zzq50))
												}
											} else {
												cond = ssaMake(unsafe.Pointer(zzq50))
											}
										} else {
											zzq51 = &SSABinOp{Op: OpLor, X: cond, Y: ssaMake(unsafe.Pointer(zzq50))}
											ssaTag(unsafe.Pointer(zzq51), instrBinOp)
											zzq51.typ = types.Typ[types.Bool].Type()
											zzq51.name = []byte(fb.nextName())
											fb.emit(zzq51.toInstr())
											cond = ssaMake(unsafe.Pointer(zzq51))
										}
									}
									continue
								}
							}
							zzq52 = &SSABinOp{Op: OpEql, X: tag, Y: caseVal}
							ssaTag(unsafe.Pointer(zzq52), instrBinOp)
							zzq52.typ = types.Typ[types.Bool].Type()
							zzq52.name = []byte(fb.nextName())
							fb.emit(zzq52.toInstr())
							if ssaIsNil(cond) {
								cond = ssaMake(unsafe.Pointer(zzq52))
							} else {
								zzq51 = &SSABinOp{Op: OpLor, X: cond, Y: ssaMake(unsafe.Pointer(zzq52))}
								ssaTag(unsafe.Pointer(zzq51), instrBinOp)
								zzq51.typ = types.Typ[types.Bool].Type()
								zzq51.name = []byte(fb.nextName())
								fb.emit(zzq51.toInstr())
								cond = ssaMake(unsafe.Pointer(zzq51))
							}
						}
					}
				}

				if cc := (*SSAConst)(asSSAConst(cond)); cc != nil {
					if cb := types.AsConstBool(cc.val); cb != nil {
						if cb.V {
							fb.emit(func() SSAInstruction {
								__moxie_recv := (&SSAJump{Comment: moxierun.Lit("switch.const.true")})
								_ = __moxie_recv
								return __moxie_recv.toInstr()
							}())
							fb.pushSucc(fb.currentBlock, caseBlock)
							fb.pushPred(caseBlock, fb.currentBlock)
						} else {
							fb.emit(func() SSAInstruction {
								__moxie_recv := (&SSAJump{Comment: moxierun.Lit("switch.const.false")})
								_ = __moxie_recv
								return __moxie_recv.toInstr()
							}())
							fb.pushSucc(fb.currentBlock, nextBlock)
							fb.pushPred(nextBlock, fb.currentBlock)
						}
					} else {
						fb.emit(func() SSAInstruction {
							__moxie_recv := (&SSAIf{Cond: cond})
							_ = __moxie_recv
							return __moxie_recv.toInstr()
						}())
						fb.pushSucc(fb.currentBlock, caseBlock)
						fb.pushSucc(fb.currentBlock, nextBlock)
						fb.pushPred(caseBlock, fb.currentBlock)
						fb.pushPred(nextBlock, fb.currentBlock)
					}
				} else {
					fb.emit(func() SSAInstruction {
						__moxie_recv := (&SSAIf{Cond: cond})
						_ = __moxie_recv
						return __moxie_recv.toInstr()
					}())
					fb.pushSucc(fb.currentBlock, caseBlock)
					fb.pushSucc(fb.currentBlock, nextBlock)
					fb.pushPred(caseBlock, fb.currentBlock)
					fb.pushPred(nextBlock, fb.currentBlock)
				}
			} else if !clause.Cases.IsNil() && ssaIsNil(tag) {

				oneCase[0] = clause.Cases
				zzq11 = oneCase
				if list, ok := syntax.AsListExpr(clause.Cases); ok {
					zzq11 = list.ElemList
				}
				var cond SSAValue
				_ = cond
				{
					var zzq15 *SSABinOp
					_ = zzq15
					{
						var zzq53 *SSABinOp
						_ = zzq53
						for _, ce := range zzq11 {
							_ = ce
							cv := fb.buildExpr(ce)
							_ = cv
							if ssaIsNil(cond) {
								cond = cv
							} else {
								zzq53 = &SSABinOp{Op: OpLor, X: cond, Y: cv}
								ssaTag(unsafe.Pointer(zzq53), instrBinOp)
								zzq53.typ = types.Typ[types.Bool].Type()
								zzq53.name = []byte(fb.nextName())
								fb.emit(zzq53.toInstr())
								cond = ssaMake(unsafe.Pointer(zzq53))
							}
						}
					}
				}
				fb.emit(func() SSAInstruction {
					__moxie_recv := (&SSAIf{Cond: cond})
					_ = __moxie_recv
					return __moxie_recv.toInstr()
				}())
				fb.pushSucc(fb.currentBlock, caseBlock)
				fb.pushSucc(fb.currentBlock, nextBlock)
				fb.pushPred(caseBlock, fb.currentBlock)
				fb.pushPred(nextBlock, fb.currentBlock)
			} else {
				fb.emit(func() SSAInstruction {
					__moxie_recv := (&SSAJump{Comment: moxierun.Lit("switch.case")})
					_ = __moxie_recv
					return __moxie_recv.toInstr()
				}())
				fb.pushSucc(fb.currentBlock, caseBlock)
				fb.pushPred(caseBlock, fb.currentBlock)
			}
			caseScope := fb.enterBlock()
			_ = caseScope
			fb.currentBlock = caseBlock
			for _, stmt := range clause.Body {
				_ = stmt
				fb.buildStmt(stmt)
				if fb.currentBlock == nil {
					break
				}
			}
			if fb.currentBlock != nil && !fb.blockTerminated(fb.currentBlock) {
				fb.emit(func() SSAInstruction {
					__moxie_recv := (&SSAJump{Comment: moxierun.Lit("switch.done")})
					_ = __moxie_recv
					return __moxie_recv.toInstr()
				}())
				fb.pushSucc(fb.currentBlock, doneBlock)
				fb.pushPred(doneBlock, fb.currentBlock)
			}
			fb.exitBlock(caseScope)
			fb.currentBlock = nextBlock
		}
	}
	if defaultClause != nil {

		if fb.currentBlock != nil {
			fb.emit(func() SSAInstruction {
				__moxie_recv := (&SSAJump{Comment: moxierun.Lit("switch.default")})
				_ = __moxie_recv
				return __moxie_recv.toInstr()
			}())
			fb.pushSucc(fb.currentBlock, defaultBlock)
			fb.pushPred(defaultBlock, fb.currentBlock)
		}
		defaultScope := fb.enterBlock()
		_ = defaultScope
		fb.currentBlock = defaultBlock
		for _, stmt := range defaultClause.Body {
			_ = stmt
			fb.buildStmt(stmt)
			if fb.currentBlock == nil {
				break
			}
		}
		if fb.currentBlock != nil && !fb.blockTerminated(fb.currentBlock) {
			fb.emit(func() SSAInstruction {
				__moxie_recv := (&SSAJump{Comment: moxierun.Lit("switch.done")})
				_ = __moxie_recv
				return __moxie_recv.toInstr()
			}())
			fb.pushSucc(fb.currentBlock, doneBlock)
			fb.pushPred(doneBlock, fb.currentBlock)
		}
		fb.exitBlock(defaultScope)
	} else if fb.currentBlock != nil {
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAJump{Comment: moxierun.Lit("switch.done")})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		fb.pushSucc(fb.currentBlock, doneBlock)
		fb.pushPred(doneBlock, fb.currentBlock)
	}
	fb.loops = savedLoops
	fb.currentBlock = doneBlock
	fb.exitBlock(switchScope)
}

func (fb *ssaFuncBuilder) setGuard(obj types.Object, typ types.Type, val SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).setGuard called on nil"))
	}
	if tv := types.AsTCVar(obj); tv != nil {
		tv.Typ = typ
	}
	alloc := fb.emitAlloc(typ, 0)
	_ = alloc
	fb.vars.set(obj, ssaMake(unsafe.Pointer(alloc)))
	fb.emitStore(ssaMake(unsafe.Pointer(alloc)), val)
}

func (fb *ssaFuncBuilder) buildTypeSwitch(s *syntax.SwitchStmt, tsg *syntax.TypeSwitchGuard, doneBlock *SSABasicBlock) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildTypeSwitch called on nil"))
	}
	x := fb.buildExpr(tsg.X)
	_ = x

	var guardObj types.Object
	_ = guardObj
	var savedAlloc SSAValue
	_ = savedAlloc
	var hadSaved bool
	_ = hadSaved
	if tsg.Lhs != nil {
		if guardObj == nil {
			guardObj = func() types.Object {
				__moxie_recv := types.NewTCVar(fb.fn.Pkg.Pkg, []byte(tsg.Lhs.Value), func() types.Type {
					__moxie_recv := types.NewTCInterface(nil, nil)
					return __moxie_recv.Type()
				}())
				_ = __moxie_recv
				return __moxie_recv.Object()
			}()
		}
		savedAlloc, hadSaved = fb.vars.get(guardObj)
	}
	{
		var zzq16 []syntax.Expr
		_ = zzq16
		var zzq21 *SSAExtract
		_ = zzq21
		for _, clause := range s.Body {
			_ = clause
			caseBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("typeswitch.case")))
			_ = caseBlock
			nextBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("typeswitch.next")))
			_ = nextBlock
			if !clause.Cases.IsNil() {
				zzq16 = []syntax.Expr{clause.Cases}
				if list, ok := syntax.AsListExpr(clause.Cases); ok {
					zzq16 = list.ElemList
				}
				var cond SSAValue
				_ = cond
				var firstTA *SSATypeAssert
				_ = firstTA
				var firstType types.Type
				_ = firstType
				{
					var zzq17 *SSABinOp
					_ = zzq17
					_ = zzq17
					var zzq18 *SSABinOp
					_ = zzq18
					_ = zzq18
					var zzq19 *SSATypeAssert
					_ = zzq19
					_ = zzq19
					var zzq20 *SSAExtract
					_ = zzq20
					_ = zzq20
					{
						var zzq54 *SSABinOp
						_ = zzq54
						var zzq55 *SSABinOp
						_ = zzq55
						var zzq56 *SSATypeAssert
						_ = zzq56
						var zzq57 *SSAExtract
						_ = zzq57
						for _, ce := range zzq16 {
							_ = ce
							if n, isName := syntax.AsName(ce); isName && moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("nil")) {
								nilType := (x).SSAType()
								_ = nilType
								if nilType == nil {
									nilType = func() types.Type {
										__moxie_recv := types.NewTCInterface(nil, nil)
										_ = __moxie_recv
										return __moxie_recv.Type()
									}()
								}
								zzq54 = &SSABinOp{Op: OpEql, X: x, Y: ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: nilType, val: nil})))}
								ssaTag(unsafe.Pointer(zzq54), instrBinOp)
								zzq54.typ = types.Typ[types.Bool].Type()
								zzq54.name = []byte(fb.nextName())
								fb.emit(zzq54.toInstr())
								if ssaIsNil(cond) {
									cond = ssaMake(unsafe.Pointer(zzq54))
								} else {
									zzq55 = &SSABinOp{Op: OpLor, X: cond, Y: ssaMake(unsafe.Pointer(zzq54))}
									ssaTag(unsafe.Pointer(zzq55), instrBinOp)
									zzq55.typ = types.Typ[types.Bool].Type()
									zzq55.name = []byte(fb.nextName())
									fb.emit(zzq55.toInstr())
									cond = ssaMake(unsafe.Pointer(zzq55))
								}
								continue
							}
							assertedType := durableForMember(fb.resolveType(ce))
							_ = assertedType
							if assertedType == nil {
								assertedType = types.Typ[types.Invalid].Type()
							}
							zzq56 = &SSATypeAssert{X: x, AssertedType: assertedType, CommaOk: true}
							ssaTag(unsafe.Pointer(zzq56), instrTypeAssert)
							zzq56.typ = func() types.Type {
								__moxie_recv := types.NewTuple(types.NewTCVar(nil, moxierun.Lit("val"), assertedType), types.NewTCVar(nil, moxierun.Lit("ok"), types.Typ[types.Bool].Type()))
								_ = __moxie_recv
								return __moxie_recv.Type()
							}()
							zzq56.name = []byte(fb.nextName())
							fb.emit(zzq56.toInstr())
							zzq57 = &SSAExtract{Tuple: ssaMake(unsafe.Pointer(zzq56)), Index: 1}
							ssaTag(unsafe.Pointer(zzq57), instrExtract)
							zzq57.typ = types.Typ[types.Bool].Type()
							zzq57.name = []byte(fb.nextName())
							fb.emit(zzq57.toInstr())
							if firstTA == nil {
								firstTA = zzq56
								firstType = assertedType
							}
							if ssaIsNil(cond) {
								cond = ssaMake(unsafe.Pointer(zzq57))
							} else {
								zzq55 = &SSABinOp{Op: OpLor, X: cond, Y: ssaMake(unsafe.Pointer(zzq57))}
								ssaTag(unsafe.Pointer(zzq55), instrBinOp)
								zzq55.typ = types.Typ[types.Bool].Type()
								zzq55.name = []byte(fb.nextName())
								fb.emit(zzq55.toInstr())
								cond = ssaMake(unsafe.Pointer(zzq55))
							}
						}
					}
				}
				fb.emit(func() SSAInstruction {
					__moxie_recv := (&SSAIf{Cond: cond})
					_ = __moxie_recv
					return __moxie_recv.toInstr()
				}())
				fb.pushSucc(fb.currentBlock, caseBlock)
				fb.pushSucc(fb.currentBlock, nextBlock)
				fb.pushPred(caseBlock, fb.currentBlock)
				fb.pushPred(nextBlock, fb.currentBlock)
				fb.currentBlock = caseBlock
				if tsg.Lhs != nil {
					var guardVal SSAValue
					_ = guardVal
					var guardType types.Type
					_ = guardType
					if firstTA != nil {
						zzq21 = &SSAExtract{Tuple: ssaMake(unsafe.Pointer(firstTA)), Index: 0}
						ssaTag(unsafe.Pointer(zzq21), instrExtract)
						zzq21.typ = firstType
						zzq21.name = []byte(fb.nextName())
						fb.emit(zzq21.toInstr())
						guardVal = ssaMake(unsafe.Pointer(zzq21))
						guardType = firstType
					} else {
						guardType = (x).SSAType()
						if guardType == nil {
							guardType = func() types.Type {
								__moxie_recv := types.NewTCInterface(nil, nil)
								_ = __moxie_recv
								return __moxie_recv.Type()
							}()
						}
						guardVal = ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: guardType, val: nil})))
					}
					fb.setGuard(guardObj, guardType, guardVal)
				}
			} else {
				fb.emit(func() SSAInstruction {
					__moxie_recv := (&SSAJump{Comment: moxierun.Lit("typeswitch.case")})
					_ = __moxie_recv
					return __moxie_recv.toInstr()
				}())
				fb.pushSucc(fb.currentBlock, caseBlock)
				fb.pushPred(caseBlock, fb.currentBlock)
				fb.currentBlock = caseBlock
				if tsg.Lhs != nil {
					guardType := (x).SSAType()
					_ = guardType
					if guardType == nil {
						guardType = func() types.Type {
							__moxie_recv := types.NewTCInterface(nil, nil)
							_ = __moxie_recv
							return __moxie_recv.Type()
						}()
					}
					fb.setGuard(guardObj, guardType, x)
				}
			}
			tsScope := fb.enterBlock()
			_ = tsScope
			for _, stmt := range clause.Body {
				_ = stmt
				fb.buildStmt(stmt)
				if fb.currentBlock == nil {
					break
				}
			}
			if fb.currentBlock != nil && !fb.blockTerminated(fb.currentBlock) {
				fb.emit(func() SSAInstruction {
					__moxie_recv := (&SSAJump{Comment: moxierun.Lit("switch.done")})
					_ = __moxie_recv
					return __moxie_recv.toInstr()
				}())
				fb.pushSucc(fb.currentBlock, doneBlock)
				fb.pushPred(doneBlock, fb.currentBlock)
			}
			fb.exitBlock(tsScope)
			fb.currentBlock = nextBlock
		}
	}
	if tsg.Lhs != nil {
		if hadSaved {
			fb.vars.set(guardObj, savedAlloc)
		} else {
			fb.vars.del(guardObj)
		}
	}
	if fb.currentBlock != nil {
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAJump{Comment: moxierun.Lit("switch.done")})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		fb.pushSucc(fb.currentBlock, doneBlock)
		fb.pushPred(doneBlock, fb.currentBlock)
	}
}

func rootElemCompactable(t types.Type) (ok bool) {
	if t == nil {
		return false
	}
	if u := types.AsBasic(types.SafeUnderlying(t)); u != nil {
		return u.Kind != types.UnsafePointer && u.Info&types.IsString == 0
	}
	if u := types.AsArray(types.SafeUnderlying(t)); u != nil {
		return rootElemCompactable(u.Elem)
	}
	if u := types.AsTCStruct(types.SafeUnderlying(t)); u != nil {
		for i := int32(0); i < u.NumFields(); i++ {
			f := u.Field(i)
			_ = f
			if f == nil || !rootElemCompactable(f.Typ) {
				return false
			}
		}
		return true
	}
	return false
}

func rootMapKind(t types.Type) (kind int32, words int32) {
	if t == nil {
		return 0, 0
	}
	if types.TextType(t) {
		return 1, 3
	}
	if u := types.AsSlice(types.SafeUnderlying(t)); u != nil {
		if !rootElemCompactable(u.Elem) {
			return 9, 0
		}
		return 1, 3
	}
	if u := types.AsPointer(types.SafeUnderlying(t)); u != nil {
		return 2, 1
	}
	if u := types.AsTCMap(types.SafeUnderlying(t)); u != nil {
		return 9, 0
	}
	if u := types.AsTCChan(types.SafeUnderlying(t)); u != nil {
		return 9, 0
	}
	if u := types.AsTCInterface(types.SafeUnderlying(t)); u != nil {
		return 9, 0
	}
	if u := types.AsSignature(types.SafeUnderlying(t)); u != nil {
		return 9, 0
	}
	if u := types.AsBasic(types.SafeUnderlying(t)); u != nil {
		if u.Kind == types.UnsafePointer {
			return 2, 1
		}
	}
	return 0, 0
}

func (fb *ssaFuncBuilder) buildSelect(s *syntax.SelectStmt) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildSelect called on nil"))
	}
	doneBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("select.done")))
	_ = doneBlock
	var states []*SSASelectState
	_ = states
	caseBlocks := make([]*SSABasicBlock, 0, int32(len(s.Body)))
	_ = caseBlocks
	var nstates int32 = int32(len(s.Body))
	_ = nstates
	for i := int32(0); i < nstates; i++ {
		growSelectStates(&states, &SSASelectState{})
	}
	for __moxie_i, clause := range s.Body {
		_ = __moxie_i
		_ = clause
		var i int32 = int32(__moxie_i)
		_ = i
		cb := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("select.case")))
		_ = cb
		growBlocks(&caseBlocks, cb)

		state := states[i]
		_ = state
		if !clause.Comm.IsNil() {
			switch clause.Comm.KindOf() {
			case syntax.StmtSend:
				comm, _ := syntax.AsSendStmt(clause.Comm)
				state.Dir = SelectDirSend
				state.Chan = fb.buildExpr(comm.Chan)
				state.Send = fb.buildExpr(comm.Value)

				if !ssaIsNil(state.Chan) && !ssaIsNil(state.Send) {
					fb.checkSendChan(state.Chan)
					if ce := types.AsTCChan(types.SafeUnderlying(fb.bindInstantiation((state.Chan).SSAType()))); ce != nil && (ce != nil && ce.Elem != nil) {
						state.Send = fb.coerceSendValue(state.Send, ce.Elem)
					}
				}
			case syntax.StmtAssign:
				comm, _ := syntax.AsAssignStmt(clause.Comm)
				var chanExpr syntax.Expr
				if op, ok2 := syntax.AsOperation(comm.Rhs); ok2 && op.Y.IsNil() && op.Op == token.Recv {
					chanExpr = op.X
				}
				if !chanExpr.IsNil() {
					state.Dir = SelectDirRecv
					state.Chan = fb.buildExpr(chanExpr)
					fb.checkRecvChan(state.Chan)
				}
			case syntax.StmtExpr:
				comm, _ := syntax.AsExprStmt(clause.Comm)
				if op, ok2 := syntax.AsOperation(comm.X); ok2 && op.Y.IsNil() && op.Op == token.Recv {
					state.Dir = SelectDirRecv
					state.Chan = fb.buildExpr(op.X)
					fb.checkRecvChan(state.Chan)
				}
			}
		}
	}

	tupleVars := []*types.TCVar{types.NewTCVar(nil, moxierun.Lit("index"), types.Typ[types.Int32].Type()), types.NewTCVar(nil, moxierun.Lit("recvOk"), types.Typ[types.Bool].Type())}
	_ = tupleVars
	recvFieldIdx := int32(2)
	_ = recvFieldIdx
	for _, st := range states {
		_ = st
		if st.Dir == SelectDirRecv && !ssaIsNil(st.Chan) {
			elemType := ssaChanElemType((st.Chan).SSAType())
			_ = elemType
			growTCVars(&tupleVars, types.NewTCVar(nil, moxierun.Lit("recv"), elemType))
		}
	}
	hasDefault := false
	_ = hasDefault
	for _, clause := range s.Body {
		_ = clause
		if clause.Comm.IsNil() {
			hasDefault = true
			break
		}
	}

	var roots []*SSARoot
	_ = roots
	for sv1 := int32(0); sv1 < fb.vars.n; sv1++ {
		if fb.vars.dead[sv1] != 0 {
			continue
		}
		obj := fb.vars.objs[sv1]
		_ = obj
		v := fb.vars.vals[sv1]
		_ = v
		if ssaIsNil(v) {
			continue
		}
		pt := types.AsPointer((v).SSAType())
		_ = pt
		isPtr := pt != nil
		_ = isPtr
		if !isPtr || pt.Base == nil {
			continue
		}
		kind, words := rootMapKind(pt.Base)
		_ = kind
		_ = words
		if kind == 0 {
			continue
		}
		growRoots(&roots, &SSARoot{Obj: obj, Val: v, Typ: pt.Base, Kind: kind, Words: words})
	}

	for i := int32(1); i < int32(int32(len(roots))); i++ {
		for j := i; j > 0 && moxierun.BytesLess([]byte((roots[j].Val).SSAName()), []byte((roots[j-1].Val).SSAName())); j-- {
			roots[j], roots[j-1] = roots[j-1], roots[j]
		}
	}
	off := int32(0)
	_ = off
	for _, r := range roots {
		_ = r
		r.Off = off
		off += r.Words
	}
	sel := &SSASelect{States: states, Blocking: !hasDefault, Roots: roots}
	_ = sel
	ssaTag(unsafe.Pointer(sel), instrSelect)
	sel.typ = func() types.Type {
		__moxie_recv := types.NewTupleOf(tupleVars)
		_ = __moxie_recv
		return __moxie_recv.Type()
	}()
	sel.name = []byte(fb.nextName())
	fb.emit(sel.toInstr())

	{
		var zzq22 *SSARootLoad
		_ = zzq22
		for __moxie_i, r := range sel.Roots {
			_ = __moxie_i
			_ = r
			var i int32 = int32(__moxie_i)
			_ = i
			if r.Words == 0 {
				continue
			}
			zzq22 = &SSARootLoad{Sel: sel, Idx: int32(i)}
			zzq22.typ = r.Typ
			zzq22.name = []byte(fb.nextName())
			fb.emit(zzq22.toInstr())
		}
	}

	if int32(len(s.Body)) == 0 {
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAJump{Comment: moxierun.Lit("select.done")})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		fb.pushSucc(fb.currentBlock, doneBlock)
		fb.pushPred(doneBlock, fb.currentBlock)
		fb.currentBlock = doneBlock
		return
	}

	idxExt := &SSAExtract{Tuple: ssaMake(unsafe.Pointer(sel)), Index: 0}
	_ = idxExt
	ssaTag(unsafe.Pointer(idxExt), instrExtract)
	idxExt.typ = types.Typ[types.Int32].Type()
	idxExt.name = []byte(fb.nextName())
	fb.emit(idxExt.toInstr())

	entryBlock := fb.currentBlock
	_ = entryBlock
	{
		var zzq23 *SSAConst
		_ = zzq23
		var zzq24 *SSABinOp
		_ = zzq24
		for i := int32(0); i < int32(int32(len(s.Body))); i++ {
			if i == int32(int32(len(s.Body)))-1 {

				fb.emit(func() SSAInstruction {
					__moxie_recv := (&SSAJump{Comment: moxierun.Lit("select.last")})
					_ = __moxie_recv
					return __moxie_recv.toInstr()
				}())
				fb.pushSucc(entryBlock, caseBlocks[i])
				fb.pushPred(caseBlocks[i], entryBlock)
				break
			}
			nextCheck := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("select.check")))
			_ = nextCheck
			zzq23 = &SSAConst{kind: ValKindConst, typ: types.Typ[types.Int32].Type(), val: func() types.ConstVal {
				__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: int64(i)})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()}
			zzq24 = &SSABinOp{Op: OpEql, X: ssaMake(unsafe.Pointer(idxExt)), Y: ssaMake(unsafe.Pointer(zzq23))}
			ssaTag(unsafe.Pointer(zzq24), instrBinOp)
			zzq24.typ = types.Typ[types.Bool].Type()
			zzq24.name = []byte(fb.nextName())
			fb.emit(zzq24.toInstr())
			fb.emit(func() SSAInstruction {
				__moxie_recv := (&SSAIf{Cond: ssaMake(unsafe.Pointer(zzq24))})
				_ = __moxie_recv
				return __moxie_recv.toInstr()
			}())
			fb.pushSucc(entryBlock, caseBlocks[i])
			fb.pushPred(caseBlocks[i], entryBlock)
			fb.pushSucc(entryBlock, nextCheck)
			fb.pushPred(nextCheck, entryBlock)
			fb.currentBlock = nextCheck
			entryBlock = nextCheck
		}
	}

	recvIdx := recvFieldIdx
	_ = recvIdx
	for __moxie_i, clause := range s.Body {
		_ = __moxie_i
		_ = clause
		var i int32 = int32(__moxie_i)
		_ = i
		selScope := fb.enterBlock()
		_ = selScope
		fb.currentBlock = caseBlocks[i]

		if !clause.Comm.IsNil() && states[i].Dir == SelectDirRecv {
			switch clause.Comm.KindOf() {
			case syntax.StmtAssign:
				comm, _ := syntax.AsAssignStmt(clause.Comm)

				names := ssaExprNames(comm.Lhs)

				pair := int32(len(names)) == 2
				{
					var zzq25 *SSAExtract
					_ = zzq25
					for ni := int32(0); ni < int32(int32(len(names))); ni++ {
						name := names[ni]
						_ = name
						if moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("_")) {
							continue
						}
						zzq25 = &SSAExtract{Tuple: ssaMake(unsafe.Pointer(sel)), Index: recvIdx}
						ssaTag(unsafe.Pointer(zzq25), instrExtract)
						zzq25.typ = ssaChanElemType((states[i].Chan).SSAType())
						if pair && ni == 1 {
							zzq25.Index = 1
							zzq25.typ = types.Typ[types.Bool].Type()
						}
						zzq25.name = []byte(fb.nextName())
						fb.emit(zzq25.toInstr())
						if comm.Op == token.Def {
							fb.removeVar([]byte(name.Value))
							obj := types.NewTCVar(fb.fn.Pkg.Pkg, []byte(name.Value), zzq25.typ)
							_ = obj
							alloc := fb.emitAlloc(zzq25.typ, 0)
							_ = alloc
							fb.vars.set(obj.Object(), ssaMake(unsafe.Pointer(alloc)))
							fb.emitStore(ssaMake(unsafe.Pointer(alloc)), ssaMake(unsafe.Pointer(zzq25)))
						} else {
							fb.buildStore(exprName(name), ssaMake(unsafe.Pointer(zzq25)))
						}
					}
				}
			}
			recvIdx++
		}

		for _, stmt := range clause.Body {
			_ = stmt
			fb.buildStmt(stmt)
			if fb.currentBlock == nil {
				break
			}
		}
		if fb.currentBlock != nil && !fb.blockTerminated(fb.currentBlock) {
			fb.emit(func() SSAInstruction {
				__moxie_recv := (&SSAJump{Comment: moxierun.Lit("select.done")})
				_ = __moxie_recv
				return __moxie_recv.toInstr()
			}())
			fb.pushSucc(fb.currentBlock, doneBlock)
			fb.pushPred(doneBlock, fb.currentBlock)
		}
		fb.exitBlock(selScope)
	}
	fb.currentBlock = doneBlock
}

func (fb *ssaFuncBuilder) isSelfTailCall(e syntax.Expr) (ce *syntax.CallExpr, found bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).isSelfTailCall called on nil"))
	}
	call, ok := syntax.AsCallExpr(e)
	_ = call
	_ = ok
	if !ok || fb.tailBlock == nil || fb.deferred > 0 {
		return nil, false
	}
	name, ok := syntax.AsName(call.Fun)
	_ = name
	_ = ok
	if !ok {
		return nil, false
	}
	obj := fb.lookupObject([]byte(name.Value))
	_ = obj
	if obj == nil {
		return nil, false
	}
	tc := types.AsTCFunc(obj)
	_ = tc
	ok = tc != nil
	if !ok || tc == nil {
		return nil, false
	}
	fn := (*SSAFunction)(fb.fn.Pkg.Members.funcOf([]byte(name.Value)))
	_ = fn
	if fn != fb.fn {
		return nil, false
	}
	return call, true
}

func (fb *ssaFuncBuilder) buildReturn(s *syntax.ReturnStmt) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildReturn called on nil"))
	}
	if !s.Results.IsNil() {
		if call, ok := fb.isSelfTailCall(s.Results); ok {
			args := fb.buildArgs(call.ArgList)
			_ = args
			if int32(len(args)) == int32(len(fb.paramAllocas)) {
				for __moxie_i, arg := range args {
					_ = __moxie_i
					_ = arg
					var i int32 = int32(__moxie_i)
					_ = i
					fb.emitStore(ssaMake(unsafe.Pointer(fb.paramAllocas[i])), arg)
				}
				fb.emit(func() SSAInstruction {
					__moxie_recv := (&SSAJump{Comment: moxierun.Lit("tailcall")})
					_ = __moxie_recv
					return __moxie_recv.toInstr()
				}())
				fb.pushSucc(fb.currentBlock, fb.tailBlock)
				fb.pushPred(fb.tailBlock, fb.currentBlock)
				fb.currentBlock = nil
				return
			}
		}
	}
	var vals ssaList
	_ = vals
	if !s.Results.IsNil() {
		if list, ok := syntax.AsListExpr(s.Results); ok {
			for __moxie_i, el := range list.ElemList {
				_ = __moxie_i
				_ = el
				var i int32 = int32(__moxie_i)
				_ = i
				v := fb.buildExpr(el)
				_ = v

				if !ssaIsNil(v) && !ssaIsUntypedNil(v) {

					if (v).SSAType() == nil && retvalDiag.n < 8 {
						retvalDiag.n++
						mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    RETVAL-UNTYPED result="), []byte(simpleItoa(int32(i))), moxierun.Lit(" kind="), []byte(simpleItoa(ssaKind(v))), moxierun.Lit("\n")}))
					}
					vals.add(v)
				} else {
					var zeroType types.Type
					_ = zeroType
					if fb.fn.Signature != nil && fb.fn.Signature.Results != nil && int32(i) < int32(fb.fn.Signature.Results.Len()) {
						zeroType = fb.fn.Signature.Results.At(int32(i)).Typ
					}
					vals.add(ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: zeroType, val: nil}))))
				}
			}
		} else {
			v := fb.buildExpr(s.Results)
			_ = v

			if ssaIsNil(v) && fb.fn.Signature != nil && fb.fn.Signature.Results != nil && fb.fn.Signature.Results.Len() == 1 {
				if rv0 := fb.fn.Signature.Results.At(0); rv0 != nil && rv0.Typ != nil {
					vals.add(ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: rv0.Typ, val: nil}))))
				}
			} else if !ssaIsNil(v) {
				if (v).SSAType() == nil {

					if fb.fn.Signature != nil && fb.fn.Signature.Results != nil && fb.fn.Signature.Results.Len() == 1 {
						if rv0 := fb.fn.Signature.Results.At(0); rv0 != nil && rv0.Typ != nil {
							vals.add(ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: rv0.Typ, val: nil}))))
						} else {
							vals.add(v)
						}
					} else {
						vals.add(v)
					}
				} else if tup := types.AsTuple((v).SSAType()); tup != nil && (tup.Len() > 1) {
					{
						var zzq26 *SSAExtract
						_ = zzq26
						for i := int32(0); i < tup.Len(); i++ {
							zzq26 = &SSAExtract{Tuple: v, Index: i}
							ssaTag(unsafe.Pointer(zzq26), instrExtract)
							zzq26.typ = tup.At(i).Typ
							zzq26.name = []byte(fb.nextName())
							fb.emit(zzq26.toInstr())
							vals.add(ssaMake(unsafe.Pointer(zzq26)))
						}
					}
				} else {
					vals.add(v)
				}
			}
		}
	} else if int32(len(fb.namedResults)) > 0 {
		var nj int32 = 0
		_ = nj
		if fb.fn.Signature != nil && fb.fn.Signature.Results != nil {
			for i := int32(0); i < fb.fn.Signature.Results.Len(); i++ {
				res := fb.fn.Signature.Results.At(i)
				_ = res
				if res == nil {
					continue
				}
				if int32(len(res.Name)) == 0 || moxierun.BytesEqual([]byte(res.Name), moxierun.Lit("_")) {
					vals.add(ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: res.Typ, val: nil}))))
					continue
				}
				if nj >= int32(len(fb.namedResults)) {
					break
				}
				nr := fb.namedResults[nj]
				_ = nr
				nj++
				elemType := func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(nr)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}()
				_ = elemType
				if p := types.AsPointer(elemType); p != nil {
					elemType = p.Base
				}
				vals.add(fb.emitLoad(ssaMake(unsafe.Pointer(nr)), elemType))
			}
		} else {
			for _, nr := range fb.namedResults {
				_ = nr
				elemType := func() types.Type {
					__moxie_recv := (ssaMake(unsafe.Pointer(nr)))
					_ = __moxie_recv
					return __moxie_recv.SSAType()
				}()
				_ = elemType
				if p := types.AsPointer(elemType); p != nil {
					elemType = p.Base
				}
				vals.add(fb.emitLoad(ssaMake(unsafe.Pointer(nr)), elemType))
			}
		}
	}
	if fb.fn.Signature != nil && fb.fn.Signature.Results != nil {
		{
			var zzq27 *SSAMakeInterface
			_ = zzq27
			for __moxie_i, v := range vals {
				_ = __moxie_i
				_ = v
				var i int32 = int32(__moxie_i)
				_ = i
				if i < fb.fn.Signature.Results.Len() {
					retType := fb.fn.Signature.Results.At(i).Typ
					_ = retType

					if bin := (*SSABinOp)(asSSABinOp(v)); bin != nil && (bin != nil && bin.untypedShift) {
						retypeUntypedShift(ssaMake(unsafe.Pointer(bin)), retType)
					}
					fb.checkAssignable(v, retType, moxierun.Lit("return statement"))

					v = fb.coerceArg(v, retType)
					if n := types.AsNamed(retType); n != nil {
						u := n.Underlying()
						_ = u
						if u != nil && u != n.Type() {
							if types.AsTCInterface(u) != nil {
								if types.AsTCInterface(types.SafeUnderlying((v).SSAType())) == nil {
									fb.ensureIfaceInstMethods((v).SSAType(), retType)
									zzq27 = &SSAMakeInterface{X: v, IType: retType}
									zzq27.typ = retType
									zzq27.name = []byte(fb.nextName())
									fb.emit(zzq27.toInstr())
									if cctx.typeDB != nil {
										typeDBRecordIface(cctx.typeDB, retType, []byte(typeDBTypeKey((v).SSAType())), []byte(cctx.curPkgPath))
									}
									vals[i] = ssaMake(unsafe.Pointer(zzq27))
									continue
								}
							}
						}
					}
					vals[i] = fb.coerceToInterface(v, retType)
				}
			}
		}
	}
	fb.emitReturn(vals, 0)
}

func (fb *ssaFuncBuilder) buildBranch(s *syntax.BranchStmt) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildBranch called on nil"))
	}
	if fb.currentBlock == nil {
		return
	}
	switch s.Tok {
	case token.Break:
		if int32(len(fb.loops)) > 0 {
			var doneBlock *SSABasicBlock
			_ = doneBlock
			if s.Label != nil {
				for i := int32(int32(len(fb.loops)) - 1); i >= 0; i-- {
					if moxierun.BytesEqual([]byte(fb.loops[i].label), []byte(s.Label.Value)) {
						doneBlock = fb.loops[i].done
						break
					}
				}
			}
			if doneBlock == nil {
				doneBlock = fb.loops[int32(len(fb.loops))-1].done
			}
			if doneBlock != nil {
				fb.emit(func() SSAInstruction {
					__moxie_recv := (&SSAJump{Comment: moxierun.Lit("break")})
					_ = __moxie_recv
					return __moxie_recv.toInstr()
				}())
				fb.pushSucc(fb.currentBlock, doneBlock)
				fb.pushPred(doneBlock, fb.currentBlock)
				fb.currentBlock = nil
			}
		}
	case token.Continue:

		var postBlock *SSABasicBlock
		if s.Label != nil {
			for i := int32(int32(len(fb.loops)) - 1); i >= 0; i-- {
				if moxierun.BytesEqual([]byte(fb.loops[i].label), []byte(s.Label.Value)) {
					postBlock = fb.loops[i].post
					if postBlock == nil {
						postBlock = fb.loops[i].body
					}
					break
				}
			}
		} else {
			for i := int32(int32(len(fb.loops)) - 1); i >= 0; i-- {
				postBlock = fb.loops[i].post
				if postBlock == nil {
					postBlock = fb.loops[i].body
				}
				if postBlock != nil {
					break
				}
			}
		}
		if postBlock != nil {
			fb.emit(func() SSAInstruction {
				__moxie_recv := (&SSAJump{Comment: moxierun.Lit("continue")})
				_ = __moxie_recv
				return __moxie_recv.toInstr()
			}())
			fb.pushSucc(fb.currentBlock, postBlock)
			fb.pushPred(postBlock, fb.currentBlock)
			fb.currentBlock = nil
		}
	case token.Goto:
		if s.Label != nil {
			target := (*SSABasicBlock)(fb.labelBlock([]byte(s.Label.Value)))
			_ = target
			if target != nil {
				fb.emit(func() SSAInstruction {
					__moxie_recv := (&SSAJump{Comment: moxierun.Lit("goto")})
					_ = __moxie_recv
					return __moxie_recv.toInstr()
				}())
				fb.pushSucc(fb.currentBlock, target)
				fb.pushPred(target, fb.currentBlock)
				fb.currentBlock = nil
			}
		}
	case token.Return:
		fb.emitReturn(nil, 0)
	}
}

func (fb *ssaFuncBuilder) buildDeferStmt(call *syntax.CallExpr) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildDeferStmt called on nil"))
	}
	if sel, ok := syntax.AsSelectorExpr(call.Fun); ok {
		if target, allArgs := fb.buildDeferMethodTarget(sel, call.ArgList, call.HasDots); !ssaIsNil(target) {
			deferred := &SSADefer{Call: SSACallCommon{Value: target, Args: allArgs}}
			_ = deferred
			ssaTag(unsafe.Pointer(deferred), instrDefer)
			fb.emit(deferred.toInstr())
			fb.deferred++
			return
		}
	}
	fn := fb.buildExpr(call.Fun)
	_ = fn
	if ssaIsNil(fn) {
		return
	}
	args := fb.buildArgs(call.ArgList)
	_ = args
	d := &SSADefer{Call: SSACallCommon{Value: fn, Args: args}}
	_ = d
	ssaTag(unsafe.Pointer(d), instrDefer)
	fb.emit(d.toInstr())
	fb.deferred++
}

func (fb *ssaFuncBuilder) buildDeferMethodTarget(sel *syntax.SelectorExpr, argExprs []syntax.Expr, hasDots bool) (target SSAValue, allArgs []SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildDeferMethodTarget called on nil"))
	}
	if name, ok := syntax.AsName(sel.X); ok {
		if types.AsPkgName(fb.lookupObject([]byte(name.Value))) != nil {
			return SSAValue{}, nil
		}
	}
	block := fb.currentBlock
	_ = block
	recvMark := int32(0)
	_ = recvMark
	if block != nil {
		recvMark = int32(len(block.Instrs))
	}
	recvCounter := fb.counter
	_ = recvCounter
	recv := fb.buildExpr(sel.X)
	_ = recv
	if !ssaIsNil(recv) && (recv).SSAType() != nil {
		mfn, fixedRecv := fb.resolveMethodCallWithRecv(sel, recv)
		_ = mfn
		_ = fixedRecv
		if mfn != nil && mfn.Signature != nil {

			if fb.methodNeedsAddr(mfn, recv) {
				if block != nil {
					block.Instrs = moxierun.Resize(block.Instrs, recvMark)
				}
				fb.counter = recvCounter
				if addr := fb.buildOperandAddr(sel.X); !ssaIsNil(addr) {
					fixedRecv = addr
				}
			}
			fixedRecv = fb.derefValueRecv(mfn, fixedRecv)
			args := fb.buildArgs(argExprs)
			_ = args
			fb.checkCallArgs(args, mfn.Signature, hasDots)
			if mfn.Signature.Variadic && !hasDots {
				args = fb.wrapVariadicArgs(args, mfn.Signature)
			}
			args = fb.coerceArgsToInterface(args, mfn.Signature)
			thunk := fb.buildDeferThunk(mfn, nil, moxierun.Lit(""), (fixedRecv).SSAType(), args, mfn.Signature)
			_ = thunk
			return ssaMake(unsafe.Pointer(thunk)), moxierun.Clone(prependValue(fixedRecv, args))
		}
		if iface, msig := ifaceMethodOf(recv, []byte(sel.Sel.Value)); iface != nil && msig != nil {
			args := fb.buildArgs(argExprs)
			_ = args
			fb.checkCallArgs(args, msig, hasDots)
			if msig.Variadic && !hasDots {
				args = fb.wrapVariadicArgs(args, msig)
			}
			args = fb.coerceArgsToInterface(args, msig)
			thunk := fb.buildDeferThunk(nil, iface, []byte(sel.Sel.Value), (recv).SSAType(), args, msig)
			_ = thunk
			return ssaMake(unsafe.Pointer(thunk)), moxierun.Clone(prependValue(recv, args))
		}
	}
	if block != nil {
		block.Instrs = moxierun.Resize(block.Instrs, recvMark)
	}
	fb.counter = recvCounter
	return SSAValue{}, nil
}

func prependValue(first SSAValue, rest []SSAValue) (all []SSAValue) {

	all = make(ssaList, 0, int32(len(rest))+1)
	all = moxierun.Put(all, first)
	for _, r := range rest {
		_ = r
		all = moxierun.Put(all, r)
	}
	return all
}

func ifaceMethodOf(recv SSAValue, methodName []byte) (iface *types.TCInterface, sig *types.Signature) {
	typ := (recv).SSAType()
	_ = typ
	if p7 := types.AsPointer(types.SafeUnderlying(typ)); p7 != nil {
		typ = p7.Base
	}
	ifc := types.AsTCInterface(types.SafeUnderlying(typ))
	_ = ifc
	ok2 := ifc != nil
	_ = ok2
	if !ok2 {
		return nil, nil
	}
	for k := int32(0); k < ifc.NumMethods(); k++ {
		m := ifc.Method(k)
		_ = m
		if m == nil {
			continue
		}
		if moxierun.BytesEqual([]byte(m.Name), []byte(methodName)) {
			return ifc, m.Sig
		}
	}
	return ifc, nil
}

func (fb *ssaFuncBuilder) buildDeferThunk(mfn *SSAFunction, iface *types.TCInterface, methodName []byte, recvType types.Type, argVals []SSAValue, sig *types.Signature) (t *SSAFunction) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildDeferThunk called on nil"))
	}
	recvVar := &types.TCVar{Name: moxierun.Lit("recv"), Typ: recvType}
	_ = recvVar
	var params *types.Tuple
	_ = params
	{
		vars := make(varList, 0, int32(len(argVals))+1)
		_ = vars
		vars.add(recvVar)
		for i := int32(0); i < int32(int32(len(argVals))); i++ {
			vars.add(&types.TCVar{Name: moxierun.Concat(moxierun.Lit("a"), []byte(ssaItoa(i))), Typ: (argVals[i]).SSAType()})
		}
		params = types.NewTuple(vars...)
	}
	var results *types.Tuple
	_ = results
	if sig != nil {
		results = sig.Results
	}
	thunk := &SSAFunction{kind: ValKindFunc, name: moxierun.ConcatN([][]byte{[]byte(fb.fn.name), moxierun.Lit("__dthunk"), []byte(ssaItoa(int32(len(fb.fn.AnonFuncs)) + 1))}), Signature: bindSignature(types.NewSignature(nil, params, results, false)), Pkg: fb.fn.Pkg, Prog: fb.fn.Prog, parent: fb.fn}
	_ = thunk
	growFuncs(&fb.fn.AnonFuncs, thunk)
	recvParam := &SSAParameter{kind: ValKindParam, name: moxierun.Lit("recv"), typ: recvType, parent: thunk}
	_ = recvParam
	growParams(&thunk.Params, recvParam)
	{
		var zzq28 *SSAParameter
		_ = zzq28
		for i := int32(0); i < int32(int32(len(argVals))); i++ {
			zzq28 = &SSAParameter{kind: ValKindParam, name: moxierun.Concat(moxierun.Lit("a"), []byte(ssaItoa(i))), typ: (argVals[i]).SSAType(), parent: thunk}
			growParams(&thunk.Params, zzq28)
		}
	}
	entry := (*SSABasicBlock)(NewSSABasicBlock(thunk, moxierun.Lit("entry")))
	_ = entry
	var retType types.Type
	_ = retType
	if results != nil && results.Len() == 1 {
		retType = results.At(0).Typ
	} else if results != nil && results.Len() > 1 {
		retType = results.Type()
	}
	var body SSAValue
	_ = body
	if mfn != nil {
		callArgs := make(ssaList, 0, int32(len(thunk.Params)))
		_ = callArgs
		for _, p := range thunk.Params {
			_ = p
			callArgs.add(ssaMake(unsafe.Pointer(p)))
		}
		call := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(mfn)), Args: callArgs}}
		_ = call
		ssaTag(unsafe.Pointer(call), instrCall)
		call.typ = retType
		call.name = moxierun.Lit("t1")
		setInstrBlock(call.toInstr(), entry)
		growInstrs(&entry.Instrs, call.toInstr())
		body = ssaMake(unsafe.Pointer(call))
	} else {

		invArgs := ssaList{}
		_ = invArgs
		for i := int32(1); i < int32(int32(len(thunk.Params))); i++ {
			invArgs.add(ssaMake(unsafe.Pointer(thunk.Params[i])))
		}
		inv := &SSAInvoke{X: ssaMake(unsafe.Pointer(recvParam)), MethodName: []byte(methodName), IfaceType: iface, Args: invArgs}
		_ = inv
		ssaTag(unsafe.Pointer(inv), instrInvoke)
		inv.typ = retType
		inv.name = moxierun.Lit("t1")
		setInstrBlock(inv.toInstr(), entry)
		growInstrs(&entry.Instrs, inv.toInstr())
		body = ssaMake(unsafe.Pointer(inv))
	}
	ret := &SSAReturn{}
	_ = ret
	ssaTag(unsafe.Pointer(ret), instrReturn)
	if retType != nil {
		ret.Results = []SSAValue{body}
	}
	setInstrBlock(ret.toInstr(), entry)
	growInstrs(&entry.Instrs, ret.toInstr())
	return thunk
}

func nodeKind(e syntax.Expr) (k []byte) {
	switch e.KindOf() {
	case syntax.ExprName:
		return moxierun.Lit("name")
	case syntax.ExprBasicLit:
		return moxierun.Lit("literal")
	case syntax.ExprOperation:
		return moxierun.Lit("operation")
	case syntax.ExprCall:
		return moxierun.Lit("call")
	case syntax.ExprSelector:
		return moxierun.Lit("selector")
	case syntax.ExprIndex:
		return moxierun.Lit("index")
	case syntax.ExprSlice:
		return moxierun.Lit("slice_expr")

	case syntax.ExprSliceType:
		return moxierun.Lit("slice type")
	case syntax.ExprArrayType:
		return moxierun.Lit("array type")
	case syntax.ExprStructType:
		return moxierun.Lit("struct type")
	case syntax.ExprInterfaceType:
		return moxierun.Lit("interface type")
	}
	return moxierun.Lit("unknown")
}

func (fb *ssaFuncBuilder) buildExpr(e syntax.Expr) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildExpr called on nil"))
	}
	if e.IsNil() || fb.currentBlock == nil {
		return SSAValue{}
	}
	switch e.KindOf() {
	case syntax.ExprName:
		ev, _ := syntax.AsName(e)
		return fb.buildIdent(ev)
	case syntax.ExprBasicLit:
		ev, _ := syntax.AsBasicLit(e)
		return fb.buildLit(ev)
	case syntax.ExprOperation:
		ev, _ := syntax.AsOperation(e)
		return fb.buildOperation(ev)
	case syntax.ExprCall:
		ev, _ := syntax.AsCallExpr(e)
		return fb.buildCall(ev)
	case syntax.ExprSelector:
		ev, _ := syntax.AsSelectorExpr(e)
		return fb.buildSelector(ev)
	case syntax.ExprIndex:
		ev, _ := syntax.AsIndexExpr(e)
		return fb.buildIndex(ev)
	case syntax.ExprSlice:
		ev, _ := syntax.AsSliceExpr(e)
		return fb.buildSlice(ev)
	case syntax.ExprAssert:
		ev, _ := syntax.AsAssertExpr(e)
		return fb.buildAssert(ev)
	case syntax.ExprCompositeLit:
		ev, _ := syntax.AsCompositeLit(e)
		return fb.buildCompositeLit(ev)
	case syntax.ExprFuncLit:
		ev, _ := syntax.AsFuncLit(e)
		return fb.buildFuncLit(ev)
	case syntax.ExprParen:
		ev, _ := syntax.AsParenExpr(e)
		return fb.buildExpr(ev.X)
	case syntax.ExprList:
		ev, _ := syntax.AsListExpr(e)
		var last SSAValue
		for _, el := range ev.ElemList {
			_ = el
			last = fb.buildExpr(el)
		}
		return last
	case syntax.ExprKeyValue:
		ev, _ := syntax.AsKeyValueExpr(e)
		return fb.buildExpr(ev.Value)
	}

	return SSAValue{}
}

type retvalDiagState struct {
	n int32
}

var retvalDiag = &retvalDiagState{}

func ssaIsUntypedNil(v SSAValue) (ok bool) {
	if v.p == nil || ssaKind(v) != ValKindConst {
		return false
	}
	c := (*SSAConst)(v.p)
	_ = c
	return c.typ == nil && c.val == nil
}

func (fb *ssaFuncBuilder) buildIdent(e *syntax.Name) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildIdent called on nil"))
	}
	if moxierun.BytesEqual([]byte(e.Value), moxierun.Lit("_")) || moxierun.BytesEqual([]byte(e.Value), moxierun.Lit("nil")) {
		return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: nil, val: nil})))
	}
	if int32(len(fb.localConsts.ents)) > 0 {
		if c := fb.localConsts.get([]byte(e.Value)); c != nil {
			return ssaMake(unsafe.Pointer(c))
		}
	}

	for p := fb.parent; p != nil; p = p.parent {
		if int32(len(p.localConsts.ents)) > 0 {
			if c := p.localConsts.get([]byte(e.Value)); c != nil {
				return ssaMake(unsafe.Pointer(c))
			}
		}
	}
	obj := fb.lookupObject([]byte(e.Value))
	_ = obj
	if obj == nil && fb.parent != nil {
		for p := fb.parent; p != nil; p = p.parent {
			for sv3 := int32(0); sv3 < p.vars.n; sv3++ {
				if p.vars.dead[sv3] != 0 {
					continue
				}
				pobj := p.vars.objs[sv3]
				_ = pobj
				if moxierun.BytesEqual([]byte(types.ObjectName(pobj)), []byte(e.Value)) {
					fv := fb.getOrCreateFreeVar([]byte(e.Value), types.ObjectType(pobj))
					_ = fv
					return fb.emitLoad(fv, types.ObjectType(pobj))
				}
			}
			if pfv := p.freeVarPtrs.get([]byte(e.Value)); pfv != nil {
				fv := fb.getOrCreateFreeVar([]byte(e.Value), pfv.typ)
				_ = fv
				return fb.emitLoad(fv, pfv.typ)
			}
		}
	}
	if obj == nil {
		if fb.fn.Pkg != nil {
			if fn := (*SSAFunction)(fb.fn.Pkg.Members.funcOf([]byte(e.Value))); fn != nil {
				return ssaMake(unsafe.Pointer(fn))
			}
			if g := (*SSAGlobal)(fb.fn.Pkg.Members.globalOf([]byte(e.Value))); g != nil {
				return fb.emitLoad(ssaMake(unsafe.Pointer(g)), g.typ)
			}
			if nc := fb.fn.Pkg.Members.constOf([]byte(e.Value)); nc != nil {
				return ssaMake(unsafe.Pointer(nc.Value))
			}
		}
		if bv := fb.builtinValue([]byte(e.Value)); !ssaIsNil(bv) {
			return bv
		}

		addCompileError(moxierun.Concat(moxierun.Lit("undefined: "), []byte(e.Value)))
		return SSAValue{}
	}
	if ob := types.AsTCVar(obj); ob != nil {
		if alloc, ok := fb.vars.get(ob.Object()); ok {
			return fb.emitLoad(alloc, ob.Typ)
		}
		if fv := fb.freeVarPtrs.get([]byte(e.Value)); fv != nil {
			return fb.emitLoad(ssaMake(unsafe.Pointer(fv)), ob.Typ)
		}
		for p := fb.parent; p != nil; p = p.parent {
			found := false
			_ = found
			if _, ok := p.vars.get(ob.Object()); ok {
				found = true
			}
			if !found {
				for sv3 := int32(0); sv3 < p.vars.n; sv3++ {
					if p.vars.dead[sv3] != 0 {
						continue
					}
					pobj := p.vars.objs[sv3]
					_ = pobj
					if moxierun.BytesEqual([]byte(types.ObjectName(pobj)), []byte(e.Value)) {
						found = true
						break
					}
				}
			}
			if !found && p.freeVarPtrs.has([]byte(e.Value)) {
				found = true
			}
			if found {
				fv := fb.getOrCreateFreeVar([]byte(e.Value), ob.Typ)
				_ = fv
				return fb.emitLoad(fv, ob.Typ)
			}
		}
		if g := (*SSAGlobal)(fb.fn.Pkg.Members.globalOf([]byte(e.Value))); g != nil {
			return fb.emitLoad(ssaMake(unsafe.Pointer(g)), ob.Typ)
		}

		if ob.Pkg != nil && ob.Pkg != fb.fn.Pkg.Pkg {
			impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(ob.Pkg))
			_ = impPkg
			g := (*SSAGlobal)(impPkg.Members.globalOf([]byte(e.Value)))
			_ = g
			ok := g != nil
			_ = ok
			if !ok {

				saveDurable := durableBegin()
				_ = saveDurable
				g = &SSAGlobal{kind: ValKindGlobal, name: []byte(e.Value), typ: ptrTypeOf(ob.Typ, []byte(e.Value)), pkg: impPkg}
				impPkg.SetMember([]byte(e.Value), newMemberGlobal(g))
				durableEnd(saveDurable)
			}
			return fb.emitLoad(ssaMake(unsafe.Pointer(g)), ob.Typ)
		}
		return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: ob.Typ, val: nil})))
	}
	if ob := types.AsTCConst(obj); ob != nil {
		return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: ob.Typ, val: localizeConstVal(ob.Val, ob.Typ)})))
	}
	if ob := types.AsTCFunc(obj); ob != nil {
		fn := (*SSAFunction)(fb.fn.Pkg.Members.funcOf([]byte(e.Value)))
		_ = fn
		if fn != nil {
			return ssaMake(unsafe.Pointer(fn))
		}

		if ob.Pkg != nil && ob.Pkg != fb.fn.Pkg.Pkg {
			impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(ob.Pkg))
			_ = impPkg
			fn = (*SSAFunction)(impPkg.Func([]byte(e.Value)))
			if fn == nil {
				sig := types.AsSignature(ob.Typ)
				_ = sig

				saveDurable := durableBegin()
				_ = saveDurable
				fn = &SSAFunction{kind: ValKindFunc, name: []byte(e.Value), object: ob, Signature: bindSignature(sig), Pkg: impPkg, Prog: fb.fn.Prog}
				impPkg.SetMember([]byte(e.Value), newMemberFunc(fn))
				durableEnd(saveDurable)
			}
			return ssaMake(unsafe.Pointer(fn))
		}
		return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: ob.Typ, val: nil})))
	}
	if ob := types.AsTypeName(obj); ob != nil {
		return SSAValue{}
	}
	if ob := types.AsBuiltin(obj); ob != nil {
		return ssaMake(unsafe.Pointer((&SSABuiltin{kind: ValKindBuiltin, id: ob.Id, name: []byte(ob.Name)})))
	}
	return SSAValue{}
}

func (fb *ssaFuncBuilder) builtinValue(name []byte) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).builtinValue called on nil"))
	}
	id, ok := ssaBuiltinID([]byte(name))
	_ = id
	_ = ok
	if !ok {
		return SSAValue{}
	}
	return ssaMake(unsafe.Pointer((&SSABuiltin{kind: ValKindBuiltin, id: id, name: []byte(name)})))
}

func (fb *ssaFuncBuilder) buildLit(e *syntax.BasicLit) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildLit called on nil"))
	}
	cv := types.EvalBasicLitLocal(e)
	_ = cv
	if cv == nil {
		return SSAValue{}
	}
	switch e.Kind {
	case token.IntLit:
		return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.Typ[types.UntypedInt].Type(), val: cv})))
	case token.FloatLit:
		return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.Typ[types.UntypedFloat].Type(), val: cv})))
	case token.StringLit:
		return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.Typ[types.UntypedString].Type(), val: cv})))
	case token.RuneLit:
		return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.Typ[types.UntypedRune].Type(), val: cv})))
	}
	return SSAValue{}
}

func (fb *ssaFuncBuilder) buildOperandAddr(e syntax.Expr) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildOperandAddr called on nil"))
	}
	switch e.KindOf() {
	case syntax.ExprParen:
		x, _ := syntax.AsParenExpr(e)
		return fb.buildOperandAddr(x.X)
	case syntax.ExprName:
		x, _ := syntax.AsName(e)
		obj := fb.lookupObject([]byte(x.Value))
		if obj != nil {
			if addr, ok := fb.vars.get(obj); ok {
				if alloc := (*SSAAlloc)(asSSAAlloc(addr)); alloc != nil {
					alloc.Heap = true
				}
				return addr
			}
			if g := (*SSAGlobal)(fb.fn.Pkg.Members.globalOf([]byte(x.Value))); g != nil {
				return ssaMake(unsafe.Pointer(g))
			}
		}
	case syntax.ExprIndex:
		x, _ := syntax.AsIndexExpr(e)
		idx := fb.buildExpr(x.Index)
		if ssaIsNil(idx) {
			return SSAValue{}
		}
		var base SSAValue
		if sel, ok := syntax.AsSelectorExpr(x.X); ok {
			base = fb.buildSelectorAddr(sel)
		}
		if ssaIsNil(base) {
			base = fb.buildExpr(x.X)
		}
		if ssaIsNil(base) {
			return SSAValue{}
		}

		if pt := types.AsPointer(types.SafeUnderlying((base).SSAType())); pt != nil && (pt.Base != nil) {
			pte := pt.Base
			_ = pte
			pteu := types.SafeUnderlying(pte)
			_ = pteu
			isSl := false
			_ = isSl
			if types.AsSlice(pteu) != nil {
				isSl = true
			} else if bb := types.AsBasic(pteu); bb != nil && (bb.Info&types.IsString != 0) {
				isSl = true
			}
			if isSl {
				base = fb.emitLoad(base, pte)
			}
		}
		ia := &SSAIndexAddr{X: base, Index: idx}
		ssaTag(unsafe.Pointer(ia), instrIndexAddr)

		ia.typ = func() types.Type {
			__moxie_recv := types.NewPointer(ssaIndexElemType((base).SSAType()))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		ia.name = []byte(fb.nextName())
		fb.emit(ia.toInstr())
		fb.markAddrEscaping(ssaMake(unsafe.Pointer(ia)))
		return ssaMake(unsafe.Pointer(ia))
	case syntax.ExprSelector:
		x, _ := syntax.AsSelectorExpr(e)
		addr := fb.buildSelectorAddr(x)
		if !ssaIsNil(addr) {
			fb.markAddrEscaping(addr)
			return addr
		}
	case syntax.ExprOperation:
		x, _ := syntax.AsOperation(e)

		if x.Y.IsNil() && x.Op == token.Mul {
			return fb.buildExpr(x.X)
		}
	case syntax.ExprCompositeLit:
		x, _ := syntax.AsCompositeLit(e)

		var litType types.Type
		if !x.Type.IsNil() {
			litType = fb.resolveType(x.Type)
		}
		if litType != nil {
			if types.AsArray(types.SafeUnderlying(litType)) != nil {
				alloc := fb.emitAlloc(litType, 0)
				_ = alloc
				if litFullyCovers(x, litType) {
					alloc.NoZero = true
				}
				fb.markAddrEscaping(ssaMake(unsafe.Pointer(alloc)))
				fb.buildCompositeLitInto(ssaMake(unsafe.Pointer(alloc)), x, litType)
				return ssaMake(unsafe.Pointer(alloc))
			}
			if types.AsTCStruct(types.SafeUnderlying(litType)) != nil {
				alloc := fb.emitAlloc(litType, 0)
				_ = alloc
				if litFullyCovers(x, litType) {
					alloc.NoZero = true
				}
				fb.markAddrEscaping(ssaMake(unsafe.Pointer(alloc)))
				fb.buildCompositeLitInto(ssaMake(unsafe.Pointer(alloc)), x, litType)
				return ssaMake(unsafe.Pointer(alloc))
			}
		}
	}
	xv := fb.buildExpr(e)
	_ = xv
	if ssaIsNil(xv) {
		return SSAValue{}
	}
	a := &SSAAlloc{Heap: true}
	_ = a
	ssaTag(unsafe.Pointer(a), instrAlloc)
	a.typ = func() types.Type {
		__moxie_recv := types.NewPointer((xv).SSAType())
		_ = __moxie_recv
		return __moxie_recv.Type()
	}()
	a.name = []byte(fb.nextName())
	fb.emit(a.toInstr())
	fb.emitStore(ssaMake(unsafe.Pointer(a)), xv)
	return ssaMake(unsafe.Pointer(a))
}

func (fb *ssaFuncBuilder) buildOperation(e *syntax.Operation) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildOperation called on nil"))
	}
	if e.Y.IsNil() {
		if e.Op == token.Add {
			return fb.buildExpr(e.X)
		}
		op2 := syntaxOpToSSAOp(e.Op, true)
		_ = op2
		if op2 == OpAnd {
			return fb.buildOperandAddr(e.X)
		}
		xv3 := fb.buildExpr(e.X)
		_ = xv3
		if ssaIsNil(xv3) {
			return SSAValue{}
		}

		if kc := (*SSAConst)(asSSAConst(xv3)); kc != nil && (kc != nil && kc.val != nil) {
			if folded := types.EvalUnaryLocal(e.Op, kc.val); folded != nil {

				if ob := types.AsBasic(types.SafeUnderlying(kc.typ)); ob != nil {
					folded = types.MaskConstToBasic(folded, ob)
				}
				return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: kc.typ, val: folded})))
			}
		}
		if op2 == OpArrow {
			fb.checkRecvChan(xv3)
			u2 := &SSAUnOp{Op: OpArrow, X: xv3}
			_ = u2
			ssaTag(unsafe.Pointer(u2), instrUnOp)
			u2.typ = ssaChanElemType((xv3).SSAType())
			u2.name = []byte(fb.nextName())
			fb.emit(u2.toInstr())
			return ssaMake(unsafe.Pointer(u2))
		}
		u := &SSAUnOp{Op: op2, X: xv3}
		_ = u
		ssaTag(unsafe.Pointer(u), instrUnOp)
		if op2 == OpMul {
			if p := types.AsPointer((xv3).SSAType()); p != nil {
				u.typ = p.Base
			} else {
				u.typ = (xv3).SSAType()
			}
		} else {
			u.typ = (xv3).SSAType()
		}
		u.name = []byte(fb.nextName())
		fb.emit(u.toInstr())
		return ssaMake(unsafe.Pointer(u))
	}
	op := syntaxOpToSSAOp(e.Op, false)
	_ = op
	if op == OpLand || op == OpLor {
		xv4 := fb.buildExpr(e.X)
		_ = xv4
		if ssaIsNil(xv4) {
			return SSAValue{}
		}
		rhsBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("sc.rhs")))
		_ = rhsBlock
		mergeBlock := (*SSABasicBlock)(fb.newBlock(moxierun.Lit("sc.merge")))
		_ = mergeBlock
		entryBlock := fb.currentBlock
		_ = entryBlock
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAIf{Cond: xv4})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		if op == OpLand {
			fb.pushSucc(fb.currentBlock, rhsBlock)
			fb.pushSucc(fb.currentBlock, mergeBlock)
		} else {
			fb.pushSucc(fb.currentBlock, mergeBlock)
			fb.pushSucc(fb.currentBlock, rhsBlock)
		}
		fb.pushPred(rhsBlock, entryBlock)
		fb.pushPred(mergeBlock, entryBlock)
		fb.currentBlock = rhsBlock
		yv := fb.buildExpr(e.Y)
		_ = yv
		if ssaIsNil(yv) {
			yv = ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.Typ[types.Bool].Type(), val: func() types.ConstVal {
				__moxie_recv := (&types.ConstBool{Kind: types.ConstBoolKind, V: false})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()})))
		}
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAJump{Comment: moxierun.Lit("sc.merge")})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		fb.pushSucc(fb.currentBlock, mergeBlock)
		fb.pushPred(mergeBlock, fb.currentBlock)
		fb.currentBlock = mergeBlock
		var shortVal SSAValue
		_ = shortVal
		if op == OpLand {
			shortVal = ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.Typ[types.Bool].Type(), val: func() types.ConstVal {
				__moxie_recv := (&types.ConstBool{Kind: types.ConstBoolKind, V: false})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()})))
		} else {
			shortVal = ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.Typ[types.Bool].Type(), val: func() types.ConstVal {
				__moxie_recv := (&types.ConstBool{Kind: types.ConstBoolKind, V: true})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()})))
		}
		phi := &SSAPhi{Edges: []SSAValue{shortVal, yv}, Comment: moxierun.Lit("sc")}
		_ = phi
		ssaTag(unsafe.Pointer(phi), instrPhi)
		phi.typ = types.Typ[types.Bool].Type()
		phi.name = []byte(fb.nextName())
		fb.emit(phi.toInstr())
		return ssaMake(unsafe.Pointer(phi))
	}
	x := fb.buildExpr(e.X)
	_ = x
	y := fb.buildExpr(e.Y)
	_ = y
	if ssaIsNil(x) || ssaIsNil(y) {
		return SSAValue{}
	}

	if e.Op == token.Add && (types.TextType((x).SSAType()) || types.TextType((y).SSAType())) {
		addCompileError(moxierun.Concat([]byte(fb.errPos()), moxierun.Lit("'+' is not allowed for text concatenation, use | operator")))
	}
	if (op == OpOr || op == OpAdd) && (x).SSAType() != nil && (y).SSAType() != nil {
		if types.IsRuneKind((x).SSAType()) && types.IsStringKind((y).SSAType()) || types.IsStringKind((x).SSAType()) && types.IsRuneKind((y).SSAType()) {
			reportCompileError(moxierun.Lit("cannot concatenate rune with string - convert to UTF-8 first"))
		}
	}

	if op == OpOr {
		if types.AsTypeParam((x).SSAType()) == nil {
			if types.AsTypeParam((y).SSAType()) == nil {
				if types.TextType((x).SSAType()) != types.TextType((y).SSAType()) {
					addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("cannot concatenate value of type "), []byte(types.TypeString((x).SSAType())), moxierun.Lit(" with value of type "), []byte(types.TypeString((y).SSAType())), moxierun.Lit(" ('|' concatenates text; use .String() on the value)")}))
				}
			}
		}
	}
	if xc := (*SSAConst)(asSSAConst(x)); xc != nil {
		if yc := (*SSAConst)(asSSAConst(y)); yc != nil {
			if xc.val != nil && yc.val != nil {
				folded, cerr := types.EvalBinaryChecked(e.Op, xc.val, yc.val)
				_ = folded
				_ = cerr
				if int32(len(cerr)) != 0 {
					reportCompileError(moxierun.Concat([]byte(fb.errPos()), []byte(cerr)))
				}
				if folded != nil {
					ct := xc.typ
					_ = ct
					if ct == nil {
						ct = yc.typ
					}

					if op != OpShl && op != OpShr {
						if yc.typ != nil && !isUntypedBasicType(yc.typ) && (ct == nil || isUntypedBasicType(ct)) {

							ct = yc.typ
						} else if isUntypedBasicType(ct) || ct == nil {

							if types.AsConstFloat(folded) != nil {
								ct = types.Typ[types.UntypedFloat].Type()
							}
						}
					}
					if types.AsConstBool(folded) != nil {
						ct = types.Typ[types.Bool].Type()
					}

					if ct != nil && !isUntypedBasicType(ct) {
						under := false
						_ = under
						if ci := types.AsConstInt(folded); ci != nil {
							under = op == OpSub && ci.V < 0 && !ci.Unsigned && ci.Exact == nil
						}

						shiftPattern := false
						_ = shiftPattern
						if op == OpShl || op == OpShr {
							if cb := types.AsBasic(types.SafeUnderlying(ct)); cb != nil && (cb.Info&types.IsUnsigned != 0) {
								if ci := types.AsConstInt(folded); ci != nil && (ci != nil && ci.V < 0 && ci.Exact == nil) {
									shiftPattern = true
								}
							}
						}
						if under {
							reportCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("constant subtraction underflows its unsigned type (overflows "), []byte(types.TypeString(ct)), moxierun.Lit(")")}))
						} else if !shiftPattern {
							if msg := []byte(constReprError(folded, ct)); int32(len(msg)) != 0 {
								reportCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("constant "), []byte(types.ConstText(folded)), moxierun.Lit(" "), []byte(msg)}))
							}
						}
					}
					return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: ct, val: folded})))
				}
			}
		}
	}

	adoptSiblingType(x, y)
	adoptSiblingType(y, x)
	b := &SSABinOp{Op: op, X: x, Y: y}
	_ = b
	ssaTag(unsafe.Pointer(b), instrBinOp)
	b.name = []byte(fb.nextName())
	switch op {
	case OpEql, OpNeq, OpLss, OpLeq, OpGtr, OpGeq:
		b.typ = types.Typ[types.Bool].Type()
		fb.checkCompareTypes(x, y, op)
	default:
		xT := (x).SSAType()
		yT := (y).SSAType()
		xUntyped := false
		if xB := types.AsBasic(types.SafeUnderlying(xT)); xB != nil && (xB.Info&types.IsUntyped != 0) {
			xUntyped = true
		}
		if xT != nil && !xUntyped {
			b.typ = xT
		} else if yT != nil {
			b.typ = yT
		} else {
			b.typ = xT
		}

		if op == OpShl || op == OpShr {
			xShifted := false
			_ = xShifted
			if xs := (*SSABinOp)(asSSABinOp(x)); xs != nil && (xs != nil && xs.untypedShift) {
				xShifted = true
			}
			if xUntyped || xShifted {
				if xUntyped {

					if xb := types.AsBasic(types.SafeUnderlying(xT)); xb != nil {
						if d := defaultReprType(xb); d != nil {
							b.typ = d
						}
					}
					if b.typ != nil {
						if wider := shiftConstWiden(x, b.typ); wider != nil {
							b.typ = wider
						}
					}
				}
				b.untypedShift = true
			}
		} else {

			if xs := (*SSABinOp)(asSSABinOp(x)); xs != nil && (xs != nil && xs.untypedShift && isUntypedBasicType(yT)) {
				b.untypedShift = true
			}
			if ys := (*SSABinOp)(asSSABinOp(y)); ys != nil && (ys != nil && ys.untypedShift && isUntypedBasicType(xT)) {
				b.untypedShift = true
			}
		}
	}

	if op == OpOr && !ssaIsNil(b.X) && !ssaIsNil(b.Y) && b.typ != nil {
		if xb := (*SSABinOp)(asSSABinOp(x)); xb != nil && (xb != nil && xb.Op == OpOr && xb.typ != nil && types.Identical(xb.typ, b.typ)) {
			if types.AsSlice(types.SafeUnderlying(b.typ)) != nil && types.TextType(b.typ) {
				if !ssaIsNil(xb.Y) {
					xb.absorbed = true
				}
			}
		}
	}
	fb.emit(b.toInstr())
	return ssaMake(unsafe.Pointer(b))
}

func (fb *ssaFuncBuilder) checkSliceToArrayConv(x SSAValue, dst types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkSliceToArrayConv called on nil"))
	}
	if ssaIsNil(x) || dst == nil || fb.fn == nil || fb.fn.Pkg == nil || fb.fn.Pkg.Pkg == nil {
		return
	}
	if !isUserPackagePath([]byte(restrictPath([]byte(fb.fn.Pkg.Pkg.Path)))) {
		return
	}
	if types.AsSlice((x).SSAType()) == nil {
		return
	}
	p := types.AsPointer(dst)
	_ = p
	isPtr := p != nil
	_ = isPtr
	if !isPtr {
		return
	}
	if types.AsArray(p.Base) == nil {
		return
	}
	addCompileError(moxierun.Lit("slice-to-array-pointer conversion is not allowed: work in slices"))
}

func (fb *ssaFuncBuilder) checkTextArrayConv(x SSAValue, dst types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkTextArrayConv called on nil"))
	}
	if ssaIsNil(x) || dst == nil || (x).SSAType() == nil {
		return
	}
	src := (x).SSAType()
	_ = src
	srcText := types.TextType(src)
	_ = srcText
	if !srcText && !types.TextType(dst) {
		return
	}
	other := src
	_ = other
	if srcText {
		other = dst
	}
	if types.AsArray(types.SafeUnderlying(other)) == nil {
		return
	}
	addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("cannot convert "), []byte(types.TypeString(src)), moxierun.Lit(" to "), []byte(types.TypeString(dst)), moxierun.Lit(" (a fixed extent is not text: work in slices)")}))
}

func isUnsafePtrType(t types.Type) (ok bool) {
	if t == nil {
		return false
	}
	b := types.AsBasic(types.SafeUnderlying(t))
	_ = b
	isB := b != nil
	_ = isB
	return isB && b.Kind == types.UnsafePointer
}

func isUintptrType(t types.Type) (ok bool) {
	if t == nil {
		return false
	}
	if b := types.AsBasic(types.SafeUnderlying(t)); b != nil && (b.Kind == types.Uintptr) {
		return true
	}
	if n := types.AsNamed(t); n != nil && (n.Obj != nil && moxierun.BytesEqual([]byte(n.Obj.Name), moxierun.Lit("uintptr"))) {
		return true
	}
	return false
}

func (fb *ssaFuncBuilder) checkPtrToIntConv(x SSAValue, dst types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkPtrToIntConv called on nil"))
	}
	if ssaIsNil(x) || dst == nil || fb.fn == nil || fb.fn.Pkg == nil || fb.fn.Pkg.Pkg == nil {
		return
	}
	if !isUserPackagePath([]byte(restrictPath([]byte(fb.fn.Pkg.Pkg.Path)))) {
		return
	}
	src := (x).SSAType()
	_ = src
	if src == nil {
		return
	}
	if types.AsTypeParam(src) != nil {
		return
	}
	if types.AsPointer(types.SafeUnderlying(src)) == nil {
		return
	}
	if isUnsafePtrType(src) {
		return
	}
	d := types.SafeUnderlying(dst)
	_ = d
	if d == nil {
		return
	}
	db := types.AsBasic(d)
	_ = db
	isBasic := db != nil
	_ = isBasic
	if !isBasic {
		return
	}

	if db.Info&types.IsInteger == 0 {
		return
	}
	addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("cannot convert "), []byte(types.TypeString(src)), moxierun.Lit(" to "), []byte(types.TypeString(dst)), moxierun.Lit(" directly: a pointer converts to an integer only through unsafe.Pointer")}))
}

func (fb *ssaFuncBuilder) checkUnsafePtrConv(val SSAValue, T types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkUnsafePtrConv called on nil"))
	}
	if ssaIsNil(val) || !isUnsafePtrType(T) {
		return
	}
	V := (val).SSAType()
	_ = V
	if V == nil {
		return
	}
	if types.AsTypeParam(V) != nil {
		return
	}
	if types.AsPointer(types.SafeUnderlying(V)) != nil {
		return
	}
	if isUnsafePtrType(V) || isUintptrType(V) {
		return
	}
	if b := types.AsBasic(types.SafeUnderlying(V)); b != nil && (b.Kind == types.UntypedNil) {
		return
	}
	addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("cannot convert value of type "), []byte(types.TypeString(V)), moxierun.Lit(" to unsafe.Pointer (only a pointer, a uintptr or nil)")}))
}

func (fb *ssaFuncBuilder) buildCall(e *syntax.CallExpr) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildCall called on nil"))
	}
	if fb.fn != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil {
		checkParenCallTarget(e, []byte(fb.fn.Pkg.Pkg.Path))
	}
	if ie, ok := syntax.AsIndexExpr(e.Fun); ok {
		if result, handled := fb.tryGenericCallFromIndex(ie, e.ArgList, e.HasDots, ie.Pos()); handled {
			return result
		}
	}
	if name, ok := syntax.AsName(e.Fun); ok {
		obj := fb.lookupObject([]byte(name.Value))
		_ = obj
		if tn := types.AsTypeName(obj); tn != nil {
			if types.AsTypeParam(tn.Typ) == nil {
				args2 := fb.buildArgs(e.ArgList)
				_ = args2
				if int32(len(args2)) == 1 && !ssaIsNil(args2[0]) {

					if binS := (*SSABinOp)(asSSABinOp(args2[0])); binS != nil && (binS != nil && binS.untypedShift) {
						retypeUntypedShift(ssaMake(unsafe.Pointer(binS)), tn.Typ)
					}
					fb.checkConstConvert(args2[0], tn.Typ)

					fb.checkSliceToArrayConv(args2[0], tn.Typ)
					fb.checkTextArrayConv(args2[0], tn.Typ)
					fb.checkPtrToIntConv(args2[0], tn.Typ)
					fb.checkUnsafePtrConv(args2[0], tn.Typ)
					if folded, okF := fb.foldConstConvert(args2[0], tn.Typ); okF {
						return folded
					}
					conv := &SSAConvert{X: args2[0]}
					_ = conv
					ssaTag(unsafe.Pointer(conv), instrConvert)
					conv.typ = tn.Typ
					conv.name = []byte(fb.nextName())
					fb.emit(conv.toInstr())
					return ssaMake(unsafe.Pointer(conv))
				}
				return SSAValue{}
			}
		}
		if result, handled := fb.tryGenericLocalCall([]byte(name.Value), e.ArgList, e.HasDots, name.Pos()); handled {
			return result
		}
	}
	if convType := fb.resolveTypeProbe(e.Fun); convType != nil {
		args3 := fb.buildArgs(e.ArgList)
		_ = args3
		if int32(len(args3)) == 1 && !ssaIsNil(args3[0]) {
			if binS := (*SSABinOp)(asSSABinOp(args3[0])); binS != nil && (binS != nil && binS.untypedShift) {
				retypeUntypedShift(ssaMake(unsafe.Pointer(binS)), convType)
			}
			fb.checkConstConvert(args3[0], convType)
			fb.checkSliceToArrayConv(args3[0], convType)
			fb.checkTextArrayConv(args3[0], convType)
			fb.checkPtrToIntConv(args3[0], convType)
			fb.checkUnsafePtrConv(args3[0], convType)
			if folded, okF := fb.foldConstConvert(args3[0], convType); okF {
				return folded
			}
			conv := &SSAConvert{X: args3[0]}
			_ = conv
			ssaTag(unsafe.Pointer(conv), instrConvert)
			conv.typ = convType
			conv.name = []byte(fb.nextName())
			fb.emit(conv.toInstr())
			return ssaMake(unsafe.Pointer(conv))
		}
		return SSAValue{}
	}
	if sel, ok := syntax.AsSelectorExpr(e.Fun); ok {
		if name, ok2 := syntax.AsName(sel.X); ok2 {
			obj := fb.lookupObject([]byte(name.Value))
			_ = obj
			if pn := types.AsPkgName(obj); pn != nil {
				return fb.buildPkgCall(pn, []byte(sel.Sel.Value), e.ArgList, e.HasDots)
			}
		}

		block := fb.currentBlock
		_ = block
		recvMark := int32(0)
		_ = recvMark
		if block != nil {
			recvMark = int32(len(block.Instrs))
		}
		recvCounter := fb.counter
		_ = recvCounter
		recv := fb.buildExpr(sel.X)
		_ = recv
		if !ssaIsNil(recv) && (recv).SSAType() != nil {
			if fn2, fixedRecv := fb.resolveMethodCallWithRecv(sel, recv); fn2 != nil {

				if fb.methodNeedsAddr(fn2, recv) {
					if block != nil {
						block.Instrs = moxierun.Resize(block.Instrs, recvMark)
					}
					fb.counter = recvCounter
					if addr := fb.buildOperandAddr(sel.X); !ssaIsNil(addr) {
						fixedRecv = addr
					}
				}
				fixedRecv = fb.derefValueRecv(fn2, fixedRecv)
				args4 := fb.buildArgs(e.ArgList)
				_ = args4
				if fn2.Signature != nil {
					fb.checkCallArgs(args4, fn2.Signature, e.HasDots)
					if fn2.Signature.Variadic && !e.HasDots {
						args4 = fb.wrapVariadicArgs(args4, fn2.Signature)
					}
					args4 = fb.coerceArgsToInterface(args4, fn2.Signature)
				}
				allArgs := make(ssaList, 0, int32(len(args4))+1)
				_ = allArgs
				allArgs.add(fixedRecv)
				for _, ma := range args4 {
					_ = ma
					allArgs.add(ma)
				}
				var retType2 types.Type
				_ = retType2
				if fn2.Signature != nil {
					if fn2.Signature.Results != nil && fn2.Signature.Results.Len() == 1 {
						retType2 = fn2.Signature.Results.At(0).Typ
					} else if fn2.Signature.Results != nil && fn2.Signature.Results.Len() > 1 {
						retType2 = fn2.Signature.Results.Type()
					}
				}
				call2 := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(fn2)), Args: allArgs}}
				_ = call2
				ssaTag(unsafe.Pointer(call2), instrCall)
				call2.typ = retType2
				call2.name = []byte(fb.nextName())
				fb.emit(call2.toInstr())
				if retType2 == nil {
					return SSAValue{}
				}
				return ssaMake(unsafe.Pointer(call2))
			}
			if inv, handled := fb.buildIfaceMethodCall(sel, recv, e.ArgList); handled {
				return inv
			}
			if inv := fb.buildEmbeddedIfaceMethodCall(sel, recv, e.ArgList); !ssaIsNil(inv) {
				return inv
			}
			if fv, handled := fb.buildFuncFieldCall(sel, e.ArgList, e.HasDots); handled {
				return fv
			}
			if gm, gmHandled := fb.tryGenericMethodCall(sel, recv, e.ArgList, e.HasDots, sel.Pos()); gmHandled {
				return gm
			}

			fb.reportUndefinedField(sel, (recv).SSAType())
			return SSAValue{}
		}
	}
	fn := fb.buildExpr(e.Fun)
	_ = fn
	args := fb.buildArgs(e.ArgList)
	_ = args
	if ssaIsNil(fn) {

		return SSAValue{}
	}
	if bi := (*SSABuiltin)(asSSABuiltin(fn)); bi != nil {
		return fb.buildBuiltinCall(e, bi, args)
	}

	calleeSig := (*types.Signature)(nil)
	_ = calleeSig
	if (fn).SSAType() != nil {
		if sig := types.AsSignature(types.SafeUnderlying(fb.bindInstantiation((fn).SSAType()))); sig != nil {
			calleeSig = sig
		}
	}
	var retType types.Type
	_ = retType
	if calleeSig != nil {
		fb.checkCallArgs(args, calleeSig, e.HasDots)
		if calleeSig.Results != nil && calleeSig.Results.Len() == 1 {
			retType = calleeSig.Results.At(0).Typ
		} else if calleeSig.Results != nil && calleeSig.Results.Len() > 1 {
			retType = calleeSig.Results.Type()
		}
	} else if ssaFn := (*SSAFunction)(asSSAFunction(fn)); ssaFn != nil && ssaFn.Signature != nil {
		sig := ssaFn.Signature
		_ = sig
		if sig.Results != nil && sig.Results.Len() == 1 {
			retType = sig.Results.At(0).Typ
		} else if sig.Results != nil && sig.Results.Len() > 1 {
			retType = sig.Results.Type()
		}
	}
	if calleeSig != nil {
		if calleeSig.Variadic && !e.HasDots {
			args = fb.wrapVariadicArgs(args, calleeSig)
		}
		args = fb.coerceArgsToInterface(args, calleeSig)
	}
	call := &SSACall{Call: SSACallCommon{Value: fn, Args: args}}
	_ = call
	ssaTag(unsafe.Pointer(call), instrCall)
	call.typ = retType
	call.name = []byte(fb.nextName())
	fb.emit(call.toInstr())
	if retType == nil {
		return SSAValue{}
	}
	return ssaMake(unsafe.Pointer(call))
}

func (fb *ssaFuncBuilder) coerceArgsToInterface(args []SSAValue, sig *types.Signature) (ss []SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).coerceArgsToInterface called on nil"))
	}
	if sig.Params == nil {
		return args
	}
	{
		var zzq29 *SSAMakeInterface
		_ = zzq29
		for i := int32(0); i < int32(len(args)) && i < sig.Params.Len(); i++ {
			paramType := sig.Params.At(i).Typ
			_ = paramType
			if paramType == nil || ssaIsNil(args[i]) || (args[i]).SSAType() == nil {
				continue
			}
			isIface := types.AsTCInterface(types.SafeUnderlying(paramType)) != nil
			_ = isIface
			if !isIface {
				continue
			}
			argIsIface := types.AsTCInterface(types.SafeUnderlying((args[i]).SSAType())) != nil
			_ = argIsIface
			if argIsIface {
				continue
			}
			fb.ensureIfaceInstMethods((args[i]).SSAType(), paramType)
			zzq29 = &SSAMakeInterface{X: args[i], IType: paramType}
			zzq29.typ = paramType
			zzq29.name = []byte(fb.nextName())
			fb.emit(zzq29.toInstr())
			if cctx.typeDB != nil {
				typeDBRecordIface(cctx.typeDB, paramType, []byte(typeDBTypeKey((args[i]).SSAType())), []byte(cctx.curPkgPath))
			}
			args[i] = ssaMake(unsafe.Pointer(zzq29))
		}
	}
	return args
}

func (fb *ssaFuncBuilder) wrapVariadicArgs(args []SSAValue, sig *types.Signature) (ss []SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).wrapVariadicArgs called on nil"))
	}
	if sig.Params == nil {
		return args
	}
	nFixed := sig.Params.Len() - 1
	_ = nFixed
	if nFixed < 0 {
		nFixed = 0
	}
	if nFixed > int32(len(args)) {
		nFixed = int32(len(args))
	}
	var nVariadic int32 = int32(len(args)) - nFixed
	_ = nVariadic
	if nVariadic <= 0 {
		nilSlice := NewSSAConst(func() types.ConstVal {
			__moxie_recv := (&types.ConstNil{Kind: types.ConstNilKind})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}(), sig.Params.At(sig.Params.Len()-1).Typ)
		_ = nilSlice
		result2 := make(ssaList, nFixed, nFixed+1)
		_ = result2
		copy(result2, moxierun.Reslice(args, int32(0), int32(nFixed)))
		result2.add(ssaMake(unsafe.Pointer(nilSlice)))
		return result2
	}
	sliceType := sig.Params.At(sig.Params.Len() - 1).Typ
	_ = sliceType

	if sliceType == nil {
		return args
	}
	var elemType types.Type
	_ = elemType
	if sl := types.AsSlice(types.SafeUnderlying(sliceType)); sl != nil {
		elemType = sl.Elem
	}

	if nVariadic == 1 && elemType != nil {
		argT := (args[nFixed]).SSAType()
		_ = argT
		if argT != nil && types.Identical(argT, sliceType) {
			return args
		}
	}
	lenVal := NewSSAConst(func() types.ConstVal {
		__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: int64(nVariadic)})
		_ = __moxie_recv
		return __moxie_recv.Const()
	}(), types.Typ[types.Int32].Type())
	_ = lenVal
	ms := &SSAMakeSlice{Len: ssaMake(unsafe.Pointer(lenVal)), Cap: ssaMake(unsafe.Pointer(lenVal))}
	_ = ms
	ssaTag(unsafe.Pointer(ms), instrMakeSlice)
	ms.typ = sliceType
	ms.name = []byte(fb.nextName())
	fb.emit(ms.toInstr())
	{
		var zzq30 *SSAIndexAddr
		_ = zzq30
		for i := int32(0); i < nVariadic; i++ {
			idx := NewSSAConst(func() types.ConstVal {
				__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: int64(i)})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}(), types.Typ[types.Int32].Type())
			_ = idx
			zzq30 = &SSAIndexAddr{X: ssaMake(unsafe.Pointer(ms)), Index: ssaMake(unsafe.Pointer(idx))}
			ssaTag(unsafe.Pointer(zzq30), instrIndexAddr)
			zzq30.typ = func() types.Type {
				__moxie_recv := types.NewPointer(elemType)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
			zzq30.name = []byte(fb.nextName())
			fb.emit(zzq30.toInstr())
			v := args[nFixed+i]
			_ = v
			if elemType != nil {
				v = fb.coerceToInterface(v, elemType)
			}
			fb.emitStore(ssaMake(unsafe.Pointer(zzq30)), v)
		}
	}
	result := make(ssaList, nFixed, nFixed+1)
	_ = result
	copy(result, moxierun.Reslice(args, int32(0), int32(nFixed)))
	result.add(ssaMake(unsafe.Pointer(ms)))
	return result
}

func (fb *ssaFuncBuilder) buildArgs(argList []syntax.Expr) (ss []SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildArgs called on nil"))
	}
	args := make(ssaList, 0, int32(len(argList)))
	_ = args
	for _, a := range argList {
		_ = a
		v := fb.buildExpr(a)
		_ = v
		if !ssaIsNil(v) {
			args.add(v)
		}
	}
	if int32(len(args)) == 1 && !ssaIsNil(args[0]) {
		if t := types.AsTuple((args[0]).SSAType()); t != nil && (t.Len() > 1) {
			expanded := make(ssaList, 0, t.Len())
			_ = expanded
			{
				var zzq31 *SSAExtract
				_ = zzq31
				for i := int32(0); i < int32(t.Len()); i++ {
					zzq31 = &SSAExtract{Tuple: args[0], Index: int32(i)}
					ssaTag(unsafe.Pointer(zzq31), instrExtract)
					zzq31.typ = t.At(int32(i)).Typ
					zzq31.name = []byte(fb.nextName())
					fb.emit(zzq31.toInstr())
					expanded.add(ssaMake(unsafe.Pointer(zzq31)))
				}
			}
			return expanded
		}
	}
	return args
}

func (fb *ssaFuncBuilder) coerceSliceArgs(args []SSAValue, hasDots bool, slT types.Type, wholeT types.Type) (out []SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).coerceSliceArgs called on nil"))
	}
	if int32(len(args)) < 2 || ssaIsNil(args[0]) {
		return args
	}
	sl := types.AsSlice(types.SafeUnderlying(slT))
	_ = sl
	ok := sl != nil
	_ = ok
	if !ok {
		return args
	}
	if hasDots && !ssaIsNil(args[1]) && (args[1]).SSAType() != nil {
		srcT := (args[1]).SSAType()
		_ = srcT
		spreadOK := false
		_ = spreadOK
		if srcSl := types.AsSlice(types.SafeUnderlying(srcT)); srcSl != nil {
			spreadOK = types.Assignable(srcSl.Elem, sl.Elem)
		} else if ssaIsText(srcT) && ssaByteElem(sl.Elem) {

			spreadOK = true
		}
		if !spreadOK {
			addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("cannot use "), []byte(types.TypeString(srcT)), moxierun.Lit(" as "), []byte(types.TypeString(wholeT)), moxierun.Lit(" in push (spread element type mismatch)")}))
		}
	}
	for i := int32(1); i < int32(len(args)); i++ {
		if hasDots && i == 1 {
			continue
		}

		args[i] = fb.coerceSendValue(args[i], sl.Elem)
	}
	return args
}

func ssaIsText(T types.Type) (ok bool) {
	if T == nil {
		return false
	}
	if b := types.AsBasic(types.SafeUnderlying(T)); b != nil {
		return b.Info&types.IsString != 0 || b.Kind == types.UntypedString
	}
	return types.TextType(T)
}

func ssaByteElem(E types.Type) (ok bool) {
	b := types.AsBasic(types.SafeUnderlying(E))
	_ = b
	isB := b != nil
	_ = isB
	return isB && b.Kind == types.Uint8
}

func (fb *ssaFuncBuilder) buildBuiltinCall(e *syntax.CallExpr, b *SSABuiltin, args []SSAValue) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildBuiltinCall called on nil"))
	}
	switch b.id {
	case types.BuiltinLen, types.BuiltinCap:
		if b.id == types.BuiltinLen && int32(len(args)) == 1 {
			if c := (*SSAConst)(asSSAConst(args[0])); c != nil {
				if cs := types.AsConstStr(c.val); cs != nil {
					return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.Typ[types.Int32].Type(), val: func() types.ConstVal {
						__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: int64(int32(len(cs.S)))})
						_ = __moxie_recv
						return __moxie_recv.Const()
					}()})))
				}
			}
		}
		call2 := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(b)), Args: args}}
		ssaTag(unsafe.Pointer(call2), instrCall)
		call2.typ = types.Typ[types.Int32].Type()
		call2.name = []byte(fb.nextName())
		fb.emit(call2.toInstr())
		return ssaMake(unsafe.Pointer(call2))
	case types.BuiltinMake:
		if int32(len(e.ArgList)) == 0 {
			return SSAValue{}
		}
		typ := fb.resolveType(e.ArgList[0])
		return fb.emitMake(typ, args)
	case types.BuiltinEdgeAlloc:

		if int32(len(args)) != 4 || ssaIsNil(args[0]) || ssaIsNil(args[1]) || ssaIsNil(args[3]) {
			reportCompileError(moxierun.Lit("__edgealloc takes (&parent, &child, Edge[In, Out]{}, depth)"))
			return SSAValue{}
		}
		var edges types.Type
		if cl, ok := syntax.AsCompositeLit(e.ArgList[2]); ok && !cl.Type.IsNil() {
			edges = fb.resolveType(cl.Type)
		}
		if edges == nil {
			reportCompileError(moxierun.Lit("__edgealloc: third argument is not an Edge type"))
			return SSAValue{}
		}
		me := &SSAMakeEdge{Parent: args[0], Child: args[1], Edges: edges, Size: args[3]}
		me.name = []byte(fb.nextName())
		fb.emit(me.toInstr())
		return SSAValue{}
	case types.BuiltinNew:
		reportCompileError(moxierun.Lit("new() is not supported (use &T{})"))
		return SSAValue{}
	case types.BuiltinPanic:
		if int32(len(args)) > 0 {
			fb.emit(func() SSAInstruction {
				__moxie_recv := (&SSAPanic{X: args[0]})
				_ = __moxie_recv
				return __moxie_recv.toInstr()
			}())
			fb.currentBlock = nil
		}
		return SSAValue{}
	case types.BuiltinClose, types.BuiltinDelete, types.BuiltinClear, types.BuiltinPrint, types.BuiltinPrintln:
		if b.id == types.BuiltinClear && int32(len(args)) == 1 {

			at := (args[0]).SSAType()
			_ = at
			u := types.SafeUnderlying(at)
			_ = u
			if u == nil {
				u = at
			}
			isMap := types.AsTCMap(u) != nil
			_ = isMap
			isSlice := types.AsSlice(u) != nil
			_ = isSlice
			if !isMap && !isSlice {
				tn := moxierun.Lit("unknown")
				_ = tn
				if at != nil {
					tn = []byte(types.TypeString(at))
				}
				reportCompileError(moxierun.Concat(moxierun.Lit("unsupported type in clear builtin: "), []byte(tn)))
				return SSAValue{}
			}
		}
		call4 := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(b)), Args: args}}
		ssaTag(unsafe.Pointer(call4), instrCall)
		call4.name = []byte(fb.nextName())
		fb.emit(call4.toInstr())
		return SSAValue{}
	case types.BuiltinCopy:
		call5 := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(b)), Args: args}}
		ssaTag(unsafe.Pointer(call5), instrCall)
		call5.typ = types.Typ[types.Int32].Type()
		call5.name = []byte(fb.nextName())
		fb.emit(call5.toInstr())
		return ssaMake(unsafe.Pointer(call5))
	case types.BuiltinRecover:

		addCompileError(moxierun.Lit("recover() is not available in Moxie: a panic is fatal"))
		return SSAValue{}
	case types.BuiltinSpawn:
		fb.checkSpawnSignature(args)
		call7 := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(b)), Args: args}}
		ssaTag(unsafe.Pointer(call7), instrCall)

		call7.typ = func() types.Type {
			__moxie_recv := types.NewTCChan(types.TCSendRecv, func() types.Type {
				__moxie_recv := types.NewTCStruct(nil, nil)
				return __moxie_recv.Type()
			}())
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		if int32(len(args)) > 0 {
			if sig := types.AsSignature(types.SafeUnderlying((args[0]).SSAType())); sig != nil && (sig.Results != nil && sig.Results.Len() == 1) {
				r := sig.Results.At(0)
				_ = r
				if r != nil && r.Typ != nil {
					call7.typ = r.Typ
				}
			}
		}
		call7.name = []byte(fb.nextName())
		fb.emit(call7.toInstr())
		return ssaMake(unsafe.Pointer(call7))
	case types.BuiltinShutdown:

		if int32(len(args)) != 0 {
			addCompileError(moxierun.Concat([]byte(fb.errPos()), moxierun.Lit("__shutdown takes no arguments")))
			return SSAValue{}
		}
		callS := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(b))}}
		ssaTag(unsafe.Pointer(callS), instrCall)
		callS.typ = func() types.Type {
			__moxie_recv := types.NewTCChan(types.TCSendRecv, func() types.Type {
				__moxie_recv := types.NewTCStruct(nil, nil)
				return __moxie_recv.Type()
			}())
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		callS.name = []byte(fb.nextName())
		fb.emit(callS.toInstr())
		return ssaMake(unsafe.Pointer(callS))
	case types.BuiltinMin, types.BuiltinMax:

		nm := moxierun.Lit("min")
		if b.id == types.BuiltinMax {
			nm = moxierun.Lit("max")
		}
		var t0 types.Type
		for i := int32(0); i < int32(len(args)); i++ {
			if ssaIsNil(args[i]) {
				continue
			}
			at := (args[i]).SSAType()
			_ = at
			if at == nil {
				continue
			}
			if ab := types.AsBasic(types.SafeUnderlying(at)); ab != nil && (ab.Info&types.IsUntyped != 0) {
				continue
			}
			if t0 == nil {
				t0 = at
				continue
			}
			if types.Identical(at, t0) {
				continue
			}
			addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), []byte(nm), moxierun.Lit(": argument "), []byte(ssaItoa(int32(i + 1))), moxierun.Lit(" has type "), []byte(types.TypeString(at)), moxierun.Lit(", want "), []byte(types.TypeString(t0)), moxierun.Lit("; spell the conversion")}))
			return SSAValue{}
		}
		if t0 == nil {
			t0 = types.Typ[types.Int32].Type()
		}
		for i := int32(0); i < int32(len(args)); i++ {
			if ssaIsNil(args[i]) {
				continue
			}
			args[i] = fb.coerceArg(args[i], t0)
		}
		call8 := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(b)), Args: args}}
		ssaTag(unsafe.Pointer(call8), instrCall)
		call8.typ = t0
		call8.name = []byte(fb.nextName())
		fb.emit(call8.toInstr())
		return ssaMake(unsafe.Pointer(call8))
	case types.BuiltinPush, types.BuiltinPut, types.BuiltinResize:

		if int32(len(args)) > 0 && !ssaIsNil(args[0]) {
			if types.AsArray(types.SafeUnderlying((args[0]).SSAType())) != nil {
				addCompileError(moxierun.Concat([]byte(fb.errPos()), moxierun.Lit("fixed-extent array: capacity cannot change; slice it with arr[:] to get a growable extent")))
				return SSAValue{}
			}
		}

		if int32(len(args)) > 0 && !ssaIsNil(args[0]) {
			at := (args[0]).SSAType()
			_ = at
			untypedNil := at == nil
			_ = untypedNil
			if !untypedNil {
				if b0 := types.AsBasic(types.SafeUnderlying(at)); b0 != nil && (b0.Kind == types.UntypedNil) {
					untypedNil = true
				}
			}
			if untypedNil {
				addCompileError(moxierun.Lit("invalid push: argument must be a slice; have untyped nil"))
				return SSAValue{}
			}
		}

		if b.id == types.BuiltinPush || b.id == types.BuiltinPut {
			args = fb.coerceSliceArgs(args, e.HasDots, (args[0]).SSAType(), (args[0]).SSAType())
		}
		callP := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(b)), Args: args, HasDots: e.HasDots}}
		ssaTag(unsafe.Pointer(callP), instrCall)
		if int32(len(args)) > 0 && !ssaIsNil(args[0]) {
			callP.typ = (args[0]).SSAType()
		}
		callP.name = []byte(fb.nextName())
		fb.emit(callP.toInstr())

		if fb.pushStmt && int32(len(e.ArgList)) > 0 && callP.typ != nil {
			if addr := fb.buildPushTargetAddr(e.ArgList[0]); !ssaIsNil(addr) {
				st := &SSAStore{Addr: addr, Val: ssaMake(unsafe.Pointer(callP))}
				_ = st
				ssaTag(unsafe.Pointer(st), instrStore)
				fb.emit(st.toInstr())
			}
		}
		return ssaMake(unsafe.Pointer(callP))
	case types.BuiltinPop:

		if int32(len(args)) > 0 && !ssaIsNil(args[0]) {
			if types.AsArray(types.SafeUnderlying((args[0]).SSAType())) != nil {
				addCompileError(moxierun.Concat([]byte(fb.errPos()), moxierun.Lit("fixed-extent array: capacity cannot change; slice it with arr[:] to get a growable extent")))
				return SSAValue{}
			}
		}
		if int32(len(args)) > 1 {

			if !e.HasDots {
				addCompileError(moxierun.Concat([]byte(fb.errPos()), moxierun.Lit("pop of several elements takes a spread argument: pop(s, xs...)")))
				return SSAValue{}
			}
			if !fb.pushStmt {
				addCompileError(moxierun.Concat([]byte(fb.errPos()), moxierun.Lit("pop(s, xs...) is a statement: it removes len(xs) elements; use pop(s) for the last element")))
				return SSAValue{}
			}
			if ssaIsNil(args[0]) || (args[0]).SSAType() == nil {
				return SSAValue{}
			}
			return fb.emitPopShrink(e.ArgList[0], args[0], args[1])
		}

		callPop := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(b)), Args: args}}
		ssaTag(unsafe.Pointer(callPop), instrCall)
		if int32(len(args)) == 1 {
			if sl := types.AsSlice(types.SafeUnderlying((args[0]).SSAType())); sl != nil {
				callPop.typ = sl.Elem
			} else {
				callPop.typ = types.Typ[types.Uint8].Type()
			}
		}
		callPop.name = []byte(fb.nextName())
		fb.emit(callPop.toInstr())
		if int32(len(args)) == 1 && !ssaIsNil(args[0]) {
			fb.emitPopShrink(e.ArgList[0], args[0], SSAValue{})
		}
		return ssaMake(unsafe.Pointer(callPop))
	}
	call9 := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(b)), Args: args}}
	_ = call9
	ssaTag(unsafe.Pointer(call9), instrCall)
	call9.name = []byte(fb.nextName())
	fb.emit(call9.toInstr())
	return ssaMake(unsafe.Pointer(call9))
}

func (fb *ssaFuncBuilder) emitPopShrink(target syntax.Expr, sval SSAValue, n SSAValue) (out SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).emitPopShrink called on nil"))
	}
	lc := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer((&SSABuiltin{kind: ValKindBuiltin, id: types.BuiltinLen, name: moxierun.Lit("len")}))), Args: []SSAValue{sval}}}
	_ = lc
	ssaTag(unsafe.Pointer(lc), instrCall)
	lc.typ = types.Typ[types.Int32].Type()
	lc.name = []byte(fb.nextName())
	fb.emit(lc.toInstr())
	var cnt SSAValue
	_ = cnt
	if ssaIsNil(n) {
		cnt = ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.Typ[types.Int32].Type(), val: func() types.ConstVal {
			__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: 1})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()})))
	} else {
		lc2 := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer((&SSABuiltin{kind: ValKindBuiltin, id: types.BuiltinLen, name: moxierun.Lit("len")}))), Args: []SSAValue{n}}}
		_ = lc2
		ssaTag(unsafe.Pointer(lc2), instrCall)
		lc2.typ = types.Typ[types.Int32].Type()
		lc2.name = []byte(fb.nextName())
		fb.emit(lc2.toInstr())
		cnt = ssaMake(unsafe.Pointer(lc2))
	}
	sub := &SSABinOp{Op: OpSub, X: ssaMake(unsafe.Pointer(lc)), Y: cnt}
	_ = sub
	ssaTag(unsafe.Pointer(sub), instrBinOp)
	sub.typ = types.Typ[types.Int32].Type()
	sub.name = []byte(fb.nextName())
	fb.emit(sub.toInstr())
	rc := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer((&SSABuiltin{kind: ValKindBuiltin, id: types.BuiltinResize, name: moxierun.Lit("resize")}))), Args: []SSAValue{sval, ssaMake(unsafe.Pointer(sub))}}}
	_ = rc
	ssaTag(unsafe.Pointer(rc), instrCall)
	rc.typ = (sval).SSAType()
	rc.name = []byte(fb.nextName())
	fb.emit(rc.toInstr())
	if addr := fb.buildPushTargetAddr(target); !ssaIsNil(addr) {
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAStore{Addr: addr, Val: ssaMake(unsafe.Pointer(rc))})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
	}
	return ssaMake(unsafe.Pointer(rc))
}

func (fb *ssaFuncBuilder) emitMake(typ types.Type, sizeArgs []SSAValue) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).emitMake called on nil"))
	}
	if typ == nil {
		return SSAValue{}
	}

	typ = durableForMember(typ)
	if u := types.AsBasic(types.SafeUnderlying(typ)); u != nil {
		if u.Kind == types.TCString {
			ms := &SSAMakeSlice{}
			_ = ms
			ssaTag(unsafe.Pointer(ms), instrMakeSlice)
			ms.typ = typ
			ms.name = []byte(fb.nextName())
			if int32(len(sizeArgs)) > 0 {
				ms.Len = sizeArgs[0]
			}
			if int32(len(sizeArgs)) > 1 {
				ms.Cap = sizeArgs[1]
			}
			fb.emit(ms.toInstr())
			return ssaMake(unsafe.Pointer(ms))
		}
	}
	if u := types.AsSlice(types.SafeUnderlying(typ)); u != nil {
		ms := &SSAMakeSlice{}
		_ = ms
		ssaTag(unsafe.Pointer(ms), instrMakeSlice)
		ms.typ = typ
		ms.name = []byte(fb.nextName())
		if int32(len(sizeArgs)) > 0 {
			ms.Len = sizeArgs[0]
		}
		if int32(len(sizeArgs)) > 1 {
			ms.Cap = sizeArgs[1]
		}
		fb.emit(ms.toInstr())
		return ssaMake(unsafe.Pointer(ms))
	}
	if u := types.AsTCMap(types.SafeUnderlying(typ)); u != nil {
		mm := &SSAMakeMap{}
		_ = mm
		mm.typ = typ
		mm.name = []byte(fb.nextName())
		if int32(len(sizeArgs)) > 0 {
			mm.Reserve = sizeArgs[0]
		}
		fb.emit(mm.toInstr())
		return ssaMake(unsafe.Pointer(mm))
	}
	if u := types.AsTCChan(types.SafeUnderlying(typ)); u != nil {

		if int32(len(sizeArgs)) > 0 {
			if c := (*SSAConst)(asSSAConst(sizeArgs[0])); c != nil {
				if ci := types.AsConstInt(c.val); ci != nil && (ci != nil && ci.V < 1) {
					reportCompileError(moxierun.Lit("channel capacity must be at least 1: a Moxie domain has one thread, so an unbuffered channel has no possible listener"))
					return SSAValue{}
				}
			}
		}
		mc := &SSAMakeChan{}
		_ = mc
		ssaTag(unsafe.Pointer(mc), instrMakeChan)
		mc.typ = typ
		mc.name = []byte(fb.nextName())
		if int32(len(sizeArgs)) > 0 {
			mc.Size = sizeArgs[0]
		}
		if int32(len(sizeArgs)) > 1 {
			mc.Budget = sizeArgs[1]
		}
		fb.emit(mc.toInstr())
		return ssaMake(unsafe.Pointer(mc))
	}
	return SSAValue{}
}

func (fb *ssaFuncBuilder) checkSpawnSignature(args []SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkSpawnSignature called on nil"))
	}
	if int32(len(args)) == 0 || ssaIsNil(args[0]) {
		return
	}
	sig := types.AsSignature(types.SafeUnderlying((args[0]).SSAType()))
	_ = sig
	ok := sig != nil
	_ = ok
	if !ok || sig == nil {
		return
	}
	if !isSpawnTargetSig(sig) {
		name := moxierun.Lit("spawn target")
		_ = name
		if fn := (*SSAFunction)(asSSAFunction(args[0])); fn != nil {
			name = []byte(fn.name)
		}
		reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: "), []byte(name), moxierun.Lit(" must be declared with exactly one result, (closed chan struct{}), which is the domain's breaker; a function without it cannot be spawned")}))
	}

	if sig.Params == nil {
		if int32(len(args)) > 1 {
			reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: the target takes no arguments but "), []byte(irItoa(int32(int32(len(args)) - 1))), moxierun.Lit(" were passed")}))
		}
		return
	}
	targetName := moxierun.Lit("the target")
	_ = targetName
	if fn := (*SSAFunction)(asSSAFunction(args[0])); fn != nil {
		targetName = []byte(fn.name)
	}
	if int32(int32(len(args)))-1 != sig.Params.Len() {
		reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: "), []byte(targetName), moxierun.Lit(" expects "), []byte(irItoa(sig.Params.Len())), moxierun.Lit(" arguments, got "), []byte(irItoa(int32(int32(len(args)) - 1)))}))
		return
	}
	for ai := int32(1); ai < int32(int32(len(args))); ai++ {
		if ssaIsNil(args[ai]) {
			return
		}
		at := (args[ai]).SSAType()
		_ = at
		pt := sig.Params.At(ai - 1).Typ
		_ = pt
		if isOwnershipType(at) || isOwnershipType(pt) {

			if !moxierun.BytesEqual([]byte(types.TypeString(at)), []byte(types.TypeString(pt))) {
				reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: argument "), []byte(irItoa(ai)), moxierun.Lit(" has type "), []byte(types.TypeString(at)), moxierun.Lit(" but the target's parameter "), []byte(irItoa(ai)), moxierun.Lit(" is "), []byte(types.TypeString(pt)), moxierun.Lit("; the spawn argument and the target parameter must agree")}))
				return
			}
			continue
		}
		au := types.SafeUnderlying(at)
		_ = au
		pu := types.SafeUnderlying(pt)
		_ = pu
		if au == nil || pu == nil {
			continue
		}
		if !moxierun.BytesEqual([]byte(types.TypeString(au)), []byte(types.TypeString(pu))) {
			reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("spawn: argument "), []byte(irItoa(ai)), moxierun.Lit(" has type "), []byte(types.TypeString(at)), moxierun.Lit(", "), []byte(targetName), moxierun.Lit(" expects "), []byte(types.TypeString(pt))}))
			return
		}
	}
}

func (fb *ssaFuncBuilder) reportUndefinedField(sel *syntax.SelectorExpr, t types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).reportUndefinedField called on nil"))
	}
	if sel == nil || sel.Sel == nil || int32(len(sel.Sel.Value)) == 0 {
		return
	}
	if fb.fn == nil || fb.fn.Pkg == nil || fb.fn.Pkg.Pkg == nil {
		return
	}

	if vpath := []byte(restrictPath([]byte(fb.fn.Pkg.Pkg.Path))); mxutil.HasPrefix([]byte(vpath), moxierun.Lit("moxielang.dev/src/x/")) || mxutil.HasPrefix([]byte(vpath), moxierun.Lit("src/x/")) {
		return
	}

	if ie, ok := syntax.AsIndexExpr(sel.X); ok {
		if types.AsTCMap(types.SafeUnderlying(fb.operandType(ie.X))) != nil {
			return
		}
	}
	if p := types.AsPointer(types.SafeUnderlying(t)); p != nil {
		t = p.Base
	}
	if t == nil {
		return
	}

	u := types.SafeUnderlying(t)
	_ = u
	if ifc := types.AsTCInterface(u); ifc != nil {
		if ifc.IsEmpty() {
			return
		}
	} else {
		if types.AsTypeParam(u) != nil {
			return
		}
		if types.AsSignature(u) != nil {
			return
		}
		if types.AsTuple(u) != nil {
			return
		}
		if types.AsPointer(u) != nil {
			return
		}
	}
	name := moxierun.Lit("")
	_ = name
	if t != nil {
		name = []byte(types.TypeString(t))
	}
	if moxierun.BytesEqual(name, moxierun.Lit("int64")) && moxierun.BytesEqual([]byte(sel.Sel.Value), moxierun.Lit("String")) {
	}
	addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), []byte(sel.Sel.Value), moxierun.Lit(" undefined (type "), []byte(name), moxierun.Lit(" has no field or method "), []byte(sel.Sel.Value), moxierun.Lit(")")}))
}

func (fb *ssaFuncBuilder) buildSelector(e *syntax.SelectorExpr) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildSelector called on nil"))
	}
	if name, ok := syntax.AsName(e.X); ok {
		obj := fb.lookupObject([]byte(name.Value))
		_ = obj
		if pn := types.AsPkgName(obj); pn != nil {
			return fb.buildPkgMember(pn, []byte(e.Sel.Value))
		}
	}

	if pe, okp := syntax.AsParenExpr(e.X); okp {
		if op, oko := syntax.AsOperation(pe.X); oko && op.Op == token.Mul && op.Y.IsNil() {
			if nm, okn := syntax.AsName(op.X); okn {
				if obj := fb.lookupObject([]byte(nm.Value)); obj != nil {
					if tn := types.AsTypeName(obj); tn != nil && (tn != nil && tn.Typ != nil) {
						mev := fb.buildMethodExprValue(e, func() types.Type {
							__moxie_recv := types.NewPointer(tn.Typ)
							_ = __moxie_recv
							return __moxie_recv.Type()
						}())
						_ = mev
						if !ssaIsNil(mev) {
							return mev
						}
						addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), []byte(e.Sel.Value), moxierun.Lit(" is not a method of ("), []byte(nm.Value), moxierun.Lit(")")}))
						return SSAValue{}
					}
				}
			}
		}
	}
	fa := fb.buildSelectorAddr(e)
	_ = fa
	if !ssaIsNil(fa) {
		elemType := (fa).SSAType()
		_ = elemType
		if p := types.AsPointer(types.SafeUnderlying(elemType)); p != nil {
			elemType = p.Base
		}
		return fb.emitLoad(fa, elemType)
	}
	recv := fb.buildExpr(e.X)
	_ = recv
	if ssaIsNil(recv) {
		return SSAValue{}
	}
	errsBeforeMv := compileErrorCount()
	_ = errsBeforeMv
	mv := fb.buildMethodValue(e, recv)
	_ = mv
	if ssaIsNil(mv) {

		if compileErrorCount() == errsBeforeMv {
			fb.reportUndefinedField(e, (recv).SSAType())
		}
	}
	return mv
}

func (fb *ssaFuncBuilder) buildMethodValue(sel *syntax.SelectorExpr, recv SSAValue) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildMethodValue called on nil"))
	}
	fn, fixedRecv := fb.resolveMethodCallWithRecv(sel, recv)
	_ = fn
	_ = fixedRecv
	if fn == nil || fn.Signature == nil {
		return SSAValue{}
	}

	if fb.fn != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil && (bst == nil || !bst.allowCaptures) && isUserPackagePath([]byte(restrictPath([]byte(fb.fn.Pkg.Pkg.Path)))) {
		addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("closure captures outer variable(s) [recv]; "), []byte(sel.Sel.Value), moxierun.Lit(" is a bound method value, and its receiver would have to "), moxierun.Lit("travel in an environment - call it, or defer the call")}))
		return SSAValue{}
	}
	methodSig := fn.Signature
	_ = methodSig
	var wrapperParams *types.Tuple
	_ = wrapperParams
	if methodSig.Params != nil && methodSig.Params.Len() > 0 {
		vars := make(varList, 0, methodSig.Params.Len())
		_ = vars
		for i := int32(0); i < methodSig.Params.Len(); i++ {
			vars.add(methodSig.Params.At(i))
		}
		wrapperParams = types.NewTuple(vars...)
	}
	wrapperSig := types.NewSignature(nil, wrapperParams, methodSig.Results, methodSig.Variadic)
	_ = wrapperSig
	name := moxierun.ConcatN([][]byte{[]byte(fb.fn.name), moxierun.Lit("__mval"), []byte(ssaItoa(int32(len(fb.fn.AnonFuncs)) + 1))})
	_ = name
	wrapper := &SSAFunction{kind: ValKindFunc, name: name, Signature: bindSignature(wrapperSig), Pkg: fb.fn.Pkg, Prog: fb.fn.Prog, parent: fb.fn}
	_ = wrapper
	growFuncs(&fb.fn.AnonFuncs, wrapper)
	recvType := (fixedRecv).SSAType()
	_ = recvType
	fv := &SSAFreeVar{kind: ValKindFreeVar, name: moxierun.Lit("recv"), typ: recvType, parent: wrapper}
	_ = fv
	growFreeVars(&wrapper.FreeVars, fv)
	if wrapperParams != nil {
		{
			var zzq32 *SSAParameter
			_ = zzq32
			for i := int32(0); i < wrapperParams.Len(); i++ {
				v := wrapperParams.At(i)
				_ = v
				zzq32 = &SSAParameter{kind: ValKindParam, name: []byte(v.Name), typ: v.Typ, parent: wrapper}
				growParams(&wrapper.Params, zzq32)
			}
		}
	}
	entry := (*SSABasicBlock)(NewSSABasicBlock(wrapper, moxierun.Lit("entry")))
	_ = entry
	args := make(ssaList, 0, 1+int32(len(wrapper.Params)))
	_ = args
	args.add(ssaMake(unsafe.Pointer(fv)))
	for _, p := range wrapper.Params {
		_ = p
		args.add(ssaMake(unsafe.Pointer(p)))
	}
	var retType types.Type
	_ = retType
	if methodSig.Results != nil && methodSig.Results.Len() == 1 {
		retType = methodSig.Results.At(0).Typ
	} else if methodSig.Results != nil && methodSig.Results.Len() > 1 {
		retType = methodSig.Results.Type()
	}
	call := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(fn)), Args: args}}
	_ = call
	ssaTag(unsafe.Pointer(call), instrCall)
	call.typ = retType
	call.name = moxierun.Lit("t1")
	setInstrBlock(call.toInstr(), entry)
	growInstrs(&entry.Instrs, call.toInstr())
	ret := &SSAReturn{}
	_ = ret
	ssaTag(unsafe.Pointer(ret), instrReturn)
	if retType != nil {
		ret.Results = []SSAValue{ssaMake(unsafe.Pointer(call))}
	}
	setInstrBlock(ret.toInstr(), entry)
	growInstrs(&entry.Instrs, ret.toInstr())
	mc := &SSAMakeClosure{Fn: ssaMake(unsafe.Pointer(wrapper)), Bindings: []SSAValue{fixedRecv}}
	_ = mc
	ssaTag(unsafe.Pointer(mc), instrMakeClosure)
	mc.typ = wrapperSig.Type()
	mc.name = []byte(fb.nextName())
	fb.emit(mc.toInstr())
	return ssaMake(unsafe.Pointer(mc))
}

func (fb *ssaFuncBuilder) buildMethodExprValue(sel *syntax.SelectorExpr, recvType types.Type) (out SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildMethodExprValue called on nil"))
	}

	fn, _ := fb.resolveMethodCallWithRecv(sel, ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: recvType, val: nil}))))
	_ = fn
	if fn == nil || fn.Signature == nil {
		return SSAValue{}
	}
	methodSig := fn.Signature
	_ = methodSig
	vars := make(varList, 1)
	_ = vars
	vars[0] = &types.TCVar{Name: moxierun.Lit("recv"), Typ: recvType}
	if methodSig.Params != nil {
		for i := int32(0); i < methodSig.Params.Len(); i++ {
			vars.add(methodSig.Params.At(i))
		}
	}
	wrapperSig := types.NewSignature(nil, types.NewTuple(vars...), methodSig.Results, methodSig.Variadic)
	_ = wrapperSig
	w := &SSAFunction{kind: ValKindFunc, name: moxierun.ConcatN([][]byte{[]byte(fb.fn.name), moxierun.Lit("__mexpr"), []byte(ssaItoa(int32(len(fb.fn.AnonFuncs)) + 1))}), Signature: bindSignature(wrapperSig), Pkg: fb.fn.Pkg, Prog: fb.fn.Prog, parent: fb.fn}
	_ = w
	growFuncs(&fb.fn.AnonFuncs, w)
	params := make([]SSAValue, int32(len(vars)))
	_ = params
	{
		var zzq33 *SSAParameter
		_ = zzq33
		for i := int32(0); i < int32(len(vars)); i++ {
			zzq33 = &SSAParameter{kind: ValKindParam, name: []byte(vars[i].Name), typ: vars[i].Typ, parent: w}
			growParams(&w.Params, zzq33)
			params[i] = ssaMake(unsafe.Pointer(zzq33))
		}
	}
	entry := (*SSABasicBlock)(NewSSABasicBlock(w, moxierun.Lit("entry")))
	_ = entry
	var retType types.Type
	_ = retType
	if methodSig.Results != nil && methodSig.Results.Len() == 1 {
		retType = methodSig.Results.At(0).Typ
	} else if methodSig.Results != nil && methodSig.Results.Len() > 1 {
		retType = methodSig.Results.Type()
	}
	call := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(fn)), Args: params}}
	_ = call
	ssaTag(unsafe.Pointer(call), instrCall)
	call.typ = retType
	call.name = moxierun.Lit("t1")
	setInstrBlock(call.toInstr(), entry)
	growInstrs(&entry.Instrs, call.toInstr())
	ret := &SSAReturn{}
	_ = ret
	ssaTag(unsafe.Pointer(ret), instrReturn)
	if retType != nil {
		ret.Results = []SSAValue{ssaMake(unsafe.Pointer(call))}
	}
	setInstrBlock(ret.toInstr(), entry)
	growInstrs(&entry.Instrs, ret.toInstr())
	mc := &SSAMakeClosure{Fn: ssaMake(unsafe.Pointer(w))}
	_ = mc
	ssaTag(unsafe.Pointer(mc), instrMakeClosure)
	mc.typ = wrapperSig.Type()
	mc.name = []byte(fb.nextName())
	fb.emit(mc.toInstr())
	return ssaMake(unsafe.Pointer(mc))
}

func (fb *ssaFuncBuilder) buildPushTargetAddr(e syntax.Expr) (a SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildPushTargetAddr called on nil"))
	}
	switch e.KindOf() {
	case syntax.ExprName:
		lv, _ := syntax.AsName(e)
		obj := fb.lookupObject([]byte(lv.Value))
		if obj == nil {
			return SSAValue{}
		}
		if alloc, ok := fb.vars.get(obj); ok {
			return alloc
		}
		if fv := fb.freeVarPtrs.get([]byte(lv.Value)); fv != nil {
			return ssaMake(unsafe.Pointer(fv))
		}
		if g := (*SSAGlobal)(fb.fn.Pkg.Members.globalOf([]byte(lv.Value))); g != nil {
			return ssaMake(unsafe.Pointer(g))
		}
	case syntax.ExprOperation:
		lv, _ := syntax.AsOperation(e)
		if lv.Y.IsNil() && lv.Op == token.Mul {
			return fb.buildExpr(lv.X)
		}
	case syntax.ExprSelector:
		lv, _ := syntax.AsSelectorExpr(e)
		s := fb.buildSelectorAddr(lv)
		if ssaIsNil(s) {
			fb.reportUndefinedField(lv, fb.operandType(lv.X))
		}
		return s
	case syntax.ExprIndex:
		lv, _ := syntax.AsIndexExpr(e)
		base := fb.buildExpr(lv.X)
		idx := fb.buildExpr(lv.Index)
		if ssaIsNil(base) || ssaIsNil(idx) {
			return SSAValue{}
		}

		if types.AsTCMap(types.SafeUnderlying((base).SSAType())) != nil {
			return SSAValue{}
		}

		ia := &SSAIndexAddr{X: base, Index: idx}
		ssaTag(unsafe.Pointer(ia), instrIndexAddr)
		ia.typ = func() types.Type {
			__moxie_recv := types.NewPointer(ssaElemType((base).SSAType()))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		ia.name = []byte(fb.nextName())
		fb.emit(ia.toInstr())
		return ssaMake(unsafe.Pointer(ia))
	}
	return SSAValue{}
}

func (fb *ssaFuncBuilder) buildFuncFieldCall(sel *syntax.SelectorExpr, argList []syntax.Expr, hasDots bool) (s SSAValue, handled bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildFuncFieldCall called on nil"))
	}
	recv := fb.buildExpr(sel.X)
	_ = recv
	if ssaIsNil(recv) || (recv).SSAType() == nil {
		return SSAValue{}, false
	}
	ft := fb.fieldType((recv).SSAType(), fb.fieldIndex((recv).SSAType(), []byte(sel.Sel.Value)))
	_ = ft
	if ft == nil {

		if path := fb.findEmbeddedFieldPath((recv).SSAType(), []byte(sel.Sel.Value)); int32(len(path)) > 0 {
			ft = fb.fieldTypeAtPath((recv).SSAType(), path)
		}
	}
	sig := types.AsSignature(types.SafeUnderlying(ft))
	_ = sig
	ok := sig != nil
	_ = ok
	if !ok {
		return SSAValue{}, false
	}
	addr := fb.buildSelectorAddr(sel)
	_ = addr
	if ssaIsNil(addr) {
		return SSAValue{}, false
	}
	fv := fb.emitLoad(addr, ft)
	_ = fv
	args := fb.buildArgs(argList)
	_ = args
	if sig.Variadic && !hasDots {
		args = fb.wrapVariadicArgs(args, sig)
	}
	args = fb.coerceArgsToInterface(args, sig)
	var retType types.Type
	_ = retType
	if sig.Results != nil && sig.Results.Len() == 1 {
		retType = sig.Results.At(0).Typ
	} else if sig.Results != nil && sig.Results.Len() > 1 {
		retType = sig.Results.Type()
	}
	call := &SSACall{Call: SSACallCommon{Value: fv, Args: args}}
	_ = call
	ssaTag(unsafe.Pointer(call), instrCall)
	call.typ = retType
	call.name = []byte(fb.nextName())
	fb.emit(call.toInstr())
	if retType == nil {
		return SSAValue{}, true
	}
	return ssaMake(unsafe.Pointer(call)), true
}

func (fb *ssaFuncBuilder) tryGenericMethodCall(sel *syntax.SelectorExpr, recv SSAValue, argList []syntax.Expr, hasDots bool, site token.Pos) (s SSAValue, handled bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).tryGenericMethodCall called on nil"))
	}
	typ := (recv).SSAType()
	_ = typ
	if typ == nil {
		return SSAValue{}, false
	}
	isPtr := false
	_ = isPtr
	if p := types.AsPointer(types.SafeUnderlying(typ)); p != nil {
		typ = p.Base
		isPtr = true
	}
	named := types.AsNamed(typ)
	_ = named
	ok := named != nil
	_ = ok
	if !ok || named.Obj == nil || int32(len(named.TArgs)) == 0 {
		return SSAValue{}, false
	}
	fn, sig, ok4 := fb.genericMethodInstance(named, []byte(sel.Sel.Value))
	_ = fn
	_ = sig
	_ = ok4
	if !ok4 || fn == nil || sig == nil || sig.Recv == nil {
		return SSAValue{}, false
	}
	fixed := recv
	_ = fixed
	if !isPtr {

		if addr := fb.buildOperandAddr(sel.X); !ssaIsNil(addr) {
			fixed = addr
		} else {
			alloc := &SSAAlloc{Comment: moxierun.Lit("gmethod.tmp")}
			_ = alloc
			ssaTag(unsafe.Pointer(alloc), instrAlloc)
			alloc.typ = func() types.Type {
				__moxie_recv := types.NewPointer((recv).SSAType())
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
			alloc.name = []byte(fb.nextName())
			fb.emit(alloc.toInstr())
			storeOp := &SSAStore{Addr: ssaMake(unsafe.Pointer(alloc)), Val: recv}
			_ = storeOp
			ssaTag(unsafe.Pointer(storeOp), instrStore)
			fb.emit(storeOp.toInstr())
			fixed = ssaMake(unsafe.Pointer(alloc))
		}
	}
	args := fb.buildArgs(argList)
	_ = args
	allArgs := make(ssaList, 0, int32(len(args))+1)
	_ = allArgs
	allArgs.add(fixed)
	for _, ma := range args {
		_ = ma
		allArgs.add(ma)
	}
	return fb.emitCallToSSAFunc(fn, allArgs, hasDots), true
}

func (fb *ssaFuncBuilder) genericMethodInstance(named *types.Named, methodName []byte) (fn *SSAFunction, sig *types.Signature, ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).genericMethodInstance called on nil"))
	}
	if named == nil || named.Obj == nil || int32(len(named.TArgs)) == 0 {
		return nil, nil, false
	}
	pkgPath := moxierun.Lit("")
	_ = pkgPath
	if named.Obj.Pkg != nil {
		pkgPath = []byte(named.Obj.Pkg.Path)
	}
	key := moxierun.ConcatN([][]byte{[]byte(pkgPath), moxierun.Lit("."), []byte(named.Obj.Name), moxierun.Lit("."), []byte(methodName)})
	_ = key
	fd := cctx.genericMethodDecls.get(key)
	_ = fd
	if fd == nil || fd.Recv == nil {
		return nil, nil, false
	}
	tparamNames := extractRecvTParamNames(fd.Recv.Type)
	_ = tparamNames
	if int32(len(tparamNames)) == 0 || int32(len(tparamNames)) > int32(len(named.TArgs)) {
		return nil, nil, false
	}
	typeSubst := typeByStr{}
	_ = typeSubst
	for __moxie_i, tn := range tparamNames {
		_ = __moxie_i
		_ = tn
		var i int32 = int32(__moxie_i)
		_ = i
		typeSubst.set([]byte(tn), named.TArgs[i])
	}
	callerPkg := moxierun.Lit("")
	_ = callerPkg
	if fb.fn != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil {
		callerPkg = []byte(fb.fn.Pkg.Pkg.Path)
	}
	recordGen(moxierun.Lit("M"), pkgPath, []byte(named.Obj.Name), []byte(methodName), callerPkg, named.TArgs, token.Pos{})

	var srcScope *types.Scope
	_ = srcScope
	if fb.fn != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil && moxierun.BytesEqual([]byte(fb.fn.Pkg.Pkg.Path), pkgPath) {
		srcScope = fb.fn.Pkg.Pkg.Scope
	}
	if srcScope == nil {
		srcScope = cctx.genericPkgScopes.get(pkgPath)
	}
	savedImports := cctx.sigDeclPkgImports
	_ = savedImports
	if fb.fn != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil && moxierun.BytesEqual([]byte(fb.fn.Pkg.Pkg.Path), pkgPath) {
		cctx.sigDeclPkgImports = fb.fn.Pkg.Pkg.Imports
	}

	saveDurable := durableBegin()
	_ = saveDurable

	dmemo := typeByType{}
	_ = dmemo
	for dsi := int32(0); dsi < typeSubst.idx.Slots(); dsi++ {
		if _, drow, okD := typeSubst.rowAt(dsi); okD {
			typeSubst.vals[drow] = durableType(typeSubst.vals[drow], &dmemo)
		}
	}
	sig = resolveMethodSigWithSubst(fd, typeSubst, srcScope)
	cctx.sigDeclPkgImports = savedImports
	if sig == nil || sig.Recv == nil {
		durableEnd(saveDurable)
		return nil, nil, false
	}
	mangledName := []byte(mangleGenericName(moxierun.ConcatN([][]byte{moxierun.Lit("(*"), []byte(named.Obj.Name), moxierun.Lit(")."), []byte(methodName)}), named.TArgs))
	_ = mangledName
	if int32(len(pkgPath)) != 0 {

		pfx := moxierun.Lit("")
		_ = pfx
		for j := int32(0); j < int32(len(pkgPath)); j++ {
			c := pkgPath[j]
			_ = c
			if c == '/' {
				pfx = moxierun.Concat([]byte(pfx), moxierun.Lit("_"))
			} else {
				pfx = moxierun.Concat([]byte(pfx), []byte([]byte{c}))
			}
		}
		mangledName = moxierun.ConcatN([][]byte{[]byte(pfx), moxierun.Lit("."), []byte(mangledName)})
	}
	if fn5 := (*SSAFunction)(fb.fn.Pkg.Members.funcOf([]byte(mangledName))); fn5 != nil {
		durableEnd(saveDurable)
		return fn5, sig, true
	}

	fn = &SSAFunction{kind: ValKindFunc, name: []byte(mangledName), Signature: bindSignature(sig), Pkg: fb.fn.Pkg, Prog: fb.fn.Prog}
	fb.fn.Pkg.SetMember([]byte(mangledName), newMemberFunc(fn))

	if sig.Recv != nil && sig.Recv.Typ != nil {
		if cctx.genericMethodInsts.len() == 0 {

			savedArena := runtime.CurrentArena()
			_ = savedArena
			runtime.SetCurrentArena(runtime.RootArena())
			cctx.genericMethodInsts.reserve(1024)
			runtime.SetCurrentArena(savedArena)
		}
		ownerPath := moxierun.Lit("")
		_ = ownerPath
		if fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil {
			ownerPath = []byte(fb.fn.Pkg.Pkg.Path)
		}
		cctx.genericMethodInsts.set(moxierun.ConcatN([][]byte{[]byte(ownerPath), moxierun.Lit("|"), []byte(mangledName)}), sig.Recv.Typ)
	}
	durableEnd(saveDurable)
	subFb := newSSAFuncBuilder(fn)
	_ = subFb
	subFb.typeSubst = typeSubst
	subFb.srcScope = srcScope
	subFb.srcPkgPath = pkgPath

	if fb.fn != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil && moxierun.BytesEqual([]byte(fb.fn.Pkg.Pkg.Path), pkgPath) {
		subFb.fileScope = fb.fn.Pkg.b.declScope(syntax.NewDecl(unsafe.Pointer(fd), syntax.DeclFunc))
	}
	subFb.buildBody(fd)
	return fn, sig, true
}

func (fb *ssaFuncBuilder) ensureIfaceInstMethods(concrete types.Type, ifaceType types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).ensureIfaceInstMethods called on nil"))
	}
	if concrete == nil || ifaceType == nil {
		return
	}

	t := concrete
	_ = t
	if p := types.AsPointer(t); p != nil {
		t = p.Base
	}
	named := types.AsNamed(t)
	_ = named
	ok := named != nil
	_ = ok
	if !ok || named == nil || named.Obj == nil || int32(len(named.TArgs)) == 0 {
		return
	}
	iface := types.AsTCInterface(types.SafeUnderlying(ifaceType))
	_ = iface
	ok2 := iface != nil
	_ = ok2
	if !ok2 || iface == nil || int32(len(iface.AllMethods)) == 0 {
		return
	}
	for i := int32(0); i < int32(int32(len(iface.AllMethods))); i++ {
		im := iface.AllMethods[i]
		_ = im
		if im == nil || int32(len(im.Name)) == 0 {
			continue
		}
		fb.genericMethodInstance(named, []byte(im.Name))
	}
}

func extractRecvTParamNames(t syntax.Expr) (names strlist) {
	switch t.KindOf() {
	case syntax.ExprOperation:
		tt, _ := syntax.AsOperation(t)
		if tt.Y.IsNil() {
			return extractRecvTParamNames(tt.X)
		}
	case syntax.ExprIndex:
		tt, _ := syntax.AsIndexExpr(t)
		if le, ok := syntax.AsListExpr(tt.Index); ok {
			for _, e := range le.ElemList {
				_ = e
				if n, ok2 := syntax.AsName(e); ok2 {
					names.add([]byte(n.Value))
				}
			}
		} else if n, ok2 := syntax.AsName(tt.Index); ok2 {
			names.add([]byte(n.Value))
		}
	}
	return [][]byte(names)
}

func resolveMethodSigWithSubst(fd *syntax.FuncDecl, typeSubst typeByStr, pkgScope *types.Scope) (s *types.Signature) {
	if fd == nil || fd.Type == nil {
		return nil
	}
	s = resolveSignatureWithSubst(fd.Type, typeSubst, pkgScope)
	if s == nil {
		return nil
	}
	if fd.Recv != nil {
		rt := resolveTypeExprWithSubst(fd.Recv.Type, typeSubst, pkgScope)
		_ = rt
		rname := moxierun.Lit("")
		_ = rname
		if fd.Recv.Name != nil {
			rname = []byte(fd.Recv.Name.Value)
		}
		s.Recv = types.NewTCVar(nil, rname, rt)
	}
	return s
}

func (fb *ssaFuncBuilder) ensureImportedSSAPackage(imported *types.TCPackage) (s unsafe.Pointer) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).ensureImportedSSAPackage called on nil"))
	}
	impPkg := (*SSAPackage)(fb.fn.Prog.ImportedPackage([]byte(imported.Path)))
	_ = impPkg
	if impPkg == nil {

		saveDurable := durableBegin()
		_ = saveDurable
		impPkg = &SSAPackage{Prog: fb.fn.Prog, Pkg: imported, Members: memberByStr{}}
		fb.fn.Prog.imported.set([]byte(imported.Path), impPkg)
		durableEnd(saveDurable)
	}
	return unsafe.Pointer(impPkg)
}

func (fb *ssaFuncBuilder) buildPkgMember(pn *types.PkgName, memberName []byte) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildPkgMember called on nil"))
	}
	imported := pn.Imported
	_ = imported
	if imported == nil {
		return SSAValue{}
	}
	obj := imported.Scope.Lookup([]byte(memberName))
	_ = obj
	if obj == nil {
		return SSAValue{}
	}

	if moxierun.BytesEqual([]byte(imported.Path), moxierun.Lit("runtime")) || moxierun.BytesEqual([]byte(imported.Path), moxierun.Lit("internal/goarch")) {
		if moxierun.BytesEqual([]byte(memberName), moxierun.Lit("GOOS")) {
			return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.Typ[types.TCString].Type(), val: func() types.ConstVal {
				__moxie_recv := (&types.ConstStr{Kind: types.ConstStrKind, S: []byte(compileTargetOS())})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()})))
		}
		if moxierun.BytesEqual([]byte(memberName), moxierun.Lit("GOARCH")) {
			return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.Typ[types.TCString].Type(), val: func() types.ConstVal {
				__moxie_recv := (&types.ConstStr{Kind: types.ConstStrKind, S: []byte(compileTargetArch())})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()})))
		}
	}
	if ob := types.AsTCConst(obj); ob != nil {
		return ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: ob.Typ, val: localizeConstVal(ob.Val, ob.Typ)})))
	}
	if ob := types.AsTCVar(obj); ob != nil {
		impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(imported))
		_ = impPkg
		g := (*SSAGlobal)(impPkg.Members.globalOf([]byte(memberName)))
		_ = g
		ok := g != nil
		_ = ok
		if !ok {

			saveDurable := durableBegin()
			_ = saveDurable
			g = &SSAGlobal{kind: ValKindGlobal, name: []byte(memberName), typ: ptrTypeOf(ob.Typ, []byte(memberName)), pkg: impPkg}
			impPkg.SetMember([]byte(memberName), newMemberGlobal(g))
			durableEnd(saveDurable)
		}
		return fb.emitLoad(ssaMake(unsafe.Pointer(g)), ob.Typ)
	}
	if ob := types.AsTCFunc(obj); ob != nil {
		impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(imported))
		_ = impPkg
		fn := (*SSAFunction)(impPkg.Func([]byte(memberName)))
		_ = fn
		if fn == nil {

			sig := types.AsSignature(ob.Typ)
			_ = sig

			saveDurable := durableBegin()
			_ = saveDurable
			fn = &SSAFunction{kind: ValKindFunc, name: []byte(memberName), object: ob, Signature: bindSignature(sig), Pkg: impPkg, Prog: fb.fn.Prog}
			if isNoContextExtern([]byte(imported.Path), []byte(memberName)) {
				fn.isExternC = true
			}
			impPkg.SetMember([]byte(memberName), newMemberFunc(fn))
			durableEnd(saveDurable)
		}
		return ssaMake(unsafe.Pointer(fn))
	}
	return SSAValue{}
}

func markAddrEscapingRec(v SSAValue, seen *ssaTab, depth int32) {
	if ssaIsNil(v) || depth > 32 || seen.Has(v) {
		return
	}
	seen.Add(v)
	if t := (*SSAAlloc)(asSSAAlloc(v)); t != nil {
		t.Heap = true
	}
	if t := (*SSAFieldAddr)(asSSAFieldAddr(v)); t != nil {
		markAddrEscapingRec(t.X, seen, depth+1)
	}
	if t := (*SSAIndexAddr)(asSSAIndexAddr(v)); t != nil {
		markAddrEscapingRec(t.X, seen, depth+1)
	}
	if t := (*SSASlice)(asSSASlice(v)); t != nil {
		markAddrEscapingRec(t.X, seen, depth+1)
	}
	if t := (*SSAChangeType)(asSSAChangeType(v)); t != nil {
		markAddrEscapingRec(t.X, seen, depth+1)
	}
	if t := (*SSAConvert)(asSSAConvert(v)); t != nil {
		markAddrEscapingRec(t.X, seen, depth+1)
	}
	if t := (*SSAPhi)(asSSAPhi(v)); t != nil {
		for _, edge := range t.Edges {
			_ = edge
			markAddrEscapingRec(edge, seen, depth+1)
		}
	}
}

func (fb *ssaFuncBuilder) markAddrEscaping(v SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).markAddrEscaping called on nil"))
	}
	seen := ssaTab{}
	_ = seen
	markAddrEscapingRec(v, &seen, 0)
}

func (fb *ssaFuncBuilder) buildSelectorAddr(e *syntax.SelectorExpr) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildSelectorAddr called on nil"))
	}
	var addr SSAValue
	_ = addr
	var structType types.Type
	_ = structType
	if inner, ok := syntax.AsSelectorExpr(e.X); ok {
		addr = fb.buildSelectorAddr(inner)
		if ssaIsNil(addr) {
			return SSAValue{}
		}
		structType = (addr).SSAType()
		if p2 := types.AsPointer(types.SafeUnderlying(structType)); p2 != nil {
			structType = p2.Base
		}
		if p3 := types.AsPointer(types.SafeUnderlying(structType)); p3 != nil {
			ld := &SSAUnOp{Op: OpMul, X: addr}
			_ = ld
			ssaTag(unsafe.Pointer(ld), instrUnOp)
			ld.typ = structType
			ld.name = []byte(fb.nextName())
			fb.emit(ld.toInstr())
			addr = ssaMake(unsafe.Pointer(ld))
			structType = p3.Base
		}
	} else if ie2, ok21 := syntax.AsIndexExpr(e.X); ok21 {
		x := fb.buildExpr(ie2.X)
		_ = x
		idx := fb.buildExpr(ie2.Index)
		_ = idx
		if ssaIsNil(x) || ssaIsNil(idx) {
			return SSAValue{}
		}
		if mt := types.AsTCMap(types.SafeUnderlying((x).SSAType())); mt != nil {

			lk := &SSALookup{X: x, Index: fb.coerceToInterface(idx, mt.Key)}
			_ = lk
			ssaTag(unsafe.Pointer(lk), instrLookup)
			lk.typ = mt.Elem
			lk.name = []byte(fb.nextName())
			fb.emit(lk.toInstr())
			elemT := mt.Elem
			_ = elemT
			addr = ssaMake(unsafe.Pointer(lk))
			structType = elemT
			if types.AsPointer(types.SafeUnderlying(elemT)) != nil {

				ld := fb.emitLoad(ssaMake(unsafe.Pointer(lk)), elemT)
				_ = ld
				addr = ld
				structType = elemT
			} else {

				alloc := &SSAAlloc{Comment: moxierun.Lit("mapval.fieldaddr.tmp")}
				_ = alloc
				ssaTag(unsafe.Pointer(alloc), instrAlloc)
				alloc.typ = func() types.Type {
					__moxie_recv := types.NewPointer(elemT)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
				alloc.name = []byte(fb.nextName())
				fb.emit(alloc.toInstr())
				fb.emitStore(ssaMake(unsafe.Pointer(alloc)), ssaMake(unsafe.Pointer(lk)))
				addr = ssaMake(unsafe.Pointer(alloc))
				structType = elemT
			}
		} else {
			ia := &SSAIndexAddr{X: x, Index: idx}
			_ = ia
			ssaTag(unsafe.Pointer(ia), instrIndexAddr)
			elemT := ssaIndexElemType((x).SSAType())
			_ = elemT
			ia.typ = func() types.Type {
				__moxie_recv := types.NewPointer(elemT)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
			ia.name = []byte(fb.nextName())
			fb.emit(ia.toInstr())
			addr = ssaMake(unsafe.Pointer(ia))
			structType = elemT
			if types.AsPointer(types.SafeUnderlying(elemT)) != nil {
				ld := fb.emitLoad(ssaMake(unsafe.Pointer(ia)), elemT)
				_ = ld
				addr = ld
				structType = elemT
			}
		}
	} else {

		var baseAddr SSAValue
		_ = baseAddr
		lookName := moxierun.Lit("")
		_ = lookName
		if name3, ok25 := syntax.AsName(e.X); ok25 {
			lookName = []byte(name3.Value)
		}
		if int32(len(lookName)) != 0 {
			obj := fb.lookupObject(lookName)
			_ = obj
			if obj != nil {
				if alloc, ok2 := fb.vars.get(obj); ok2 {
					baseAddr = alloc
				} else if g := (*SSAGlobal)(fb.fn.Pkg.Members.globalOf(lookName)); g != nil {
					baseAddr = ssaMake(unsafe.Pointer(g))
				} else if fv2 := fb.freeVarPtrs.get(lookName); fv2 != nil {
					baseAddr = ssaMake(unsafe.Pointer(fv2))
				}
			}
		}
		if !ssaIsNil(baseAddr) && (baseAddr).SSAType() != nil {

			bt := (baseAddr).SSAType()
			_ = bt
			var vt types.Type
			_ = vt
			if bp := types.AsPointer(types.SafeUnderlying(bt)); bp != nil {
				vt = bp.Base
			}
			valIsPtr := false
			_ = valIsPtr
			if vt != nil {
				if types.AsPointer(types.SafeUnderlying(vt)) != nil {
					valIsPtr = true
				}
			}
			if valIsPtr {
				addr = fb.emitLoad(baseAddr, vt)
				structType = vt
			} else {
				addr = baseAddr
				structType = bt
			}
		} else {
			x := fb.buildExpr(e.X)
			_ = x
			if ssaIsNil(x) || (x).SSAType() == nil {
				if name2, ok22 := syntax.AsName(e.X); ok22 {
					obj := fb.lookupObject([]byte(name2.Value))
					_ = obj
					if pn2 := types.AsPkgName(obj); pn2 != nil {
						return fb.buildPkgMemberAddr(pn2, []byte(e.Sel.Value))
					}
				}
				return SSAValue{}
			}
			baseType := (x).SSAType()
			_ = baseType
			addr = x
			if types.AsPointer(types.SafeUnderlying(baseType)) == nil {
				alloc := &SSAAlloc{Comment: moxierun.Lit("fieldaddr.tmp")}
				_ = alloc
				ssaTag(unsafe.Pointer(alloc), instrAlloc)
				alloc.typ = func() types.Type {
					__moxie_recv := types.NewPointer(baseType)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
				alloc.name = []byte(fb.nextName())
				fb.emit(alloc.toInstr())
				fb.emitStore(ssaMake(unsafe.Pointer(alloc)), x)
				addr = ssaMake(unsafe.Pointer(alloc))
				baseType = func() types.Type {
					__moxie_recv := types.NewPointer(baseType)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
			}
			structType = baseType
		}
		if p4 := types.AsPointer(types.SafeUnderlying(structType)); p4 != nil {
			structType = p4.Base
		}
	}
	fieldIdx := fb.fieldIndex(structType, []byte(e.Sel.Value))
	_ = fieldIdx
	if fieldIdx < 0 {
		_ = structType
	}

	if fieldIdx >= 0 && fb.isForeignNamed(structType) && !exportedFieldName([]byte(e.Sel.Value)) {
		reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("cannot refer to unexported field "), []byte(e.Sel.Value), moxierun.Lit(" of type "), []byte(types.TypeString(structType))}))
		return SSAValue{}
	}
	if fieldIdx >= 0 {
		if ssaIsNil(addr) {
			fb.failNilOperand(moxierun.Concat(moxierun.Lit("selectorAddr."), []byte(e.Sel.Value)))
		}
		fa := &SSAFieldAddr{X: addr, Field: fieldIdx}
		_ = fa
		ssaTag(unsafe.Pointer(fa), instrFieldAddr)
		fa.typ = func() types.Type {
			__moxie_recv := types.NewPointer(fb.fieldType(structType, fieldIdx))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		fa.name = []byte(fb.nextName())
		fb.emit(fa.toInstr())
		return ssaMake(unsafe.Pointer(fa))
	}
	path := fb.findEmbeddedFieldPath(structType, []byte(e.Sel.Value))
	_ = path
	if int32(len(path)) >= 2 && fb.isForeignNamed(structType) && !exportedFieldName([]byte(e.Sel.Value)) {
		reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("cannot refer to unexported field "), []byte(e.Sel.Value), moxierun.Lit(" of type "), []byte(types.TypeString(structType))}))
		return SSAValue{}
	}
	if int32(len(path)) >= 2 {
		cur := addr
		_ = cur
		curType := structType
		_ = curType
		{
			var zzq34 *SSAFieldAddr
			_ = zzq34
			var zzq35 *SSAUnOp
			_ = zzq35
			for __moxie_i, idx := range path {
				_ = __moxie_i
				_ = idx
				var pi int32 = int32(__moxie_i)
				_ = pi
				zzq34 = &SSAFieldAddr{X: cur, Field: idx}
				ssaTag(unsafe.Pointer(zzq34), instrFieldAddr)
				zzq34.typ = func() types.Type {
					__moxie_recv := types.NewPointer(fb.fieldType(curType, idx))
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
				zzq34.name = []byte(fb.nextName())
				fb.emit(zzq34.toInstr())
				curType = fb.fieldType(curType, idx)
				if pi < int32(len(path))-1 {
					if p := types.AsPointer(types.SafeUnderlying(curType)); p != nil {
						zzq35 = &SSAUnOp{Op: OpMul, X: ssaMake(unsafe.Pointer(zzq34))}
						ssaTag(unsafe.Pointer(zzq35), instrUnOp)
						zzq35.typ = curType
						zzq35.name = []byte(fb.nextName())
						fb.emit(zzq35.toInstr())
						cur = ssaMake(unsafe.Pointer(zzq35))
						curType = p.Base
						continue
					}
				}
				cur = ssaMake(unsafe.Pointer(zzq34))
			}
		}
		return cur
	}
	return SSAValue{}
}

func (fb *ssaFuncBuilder) buildIndex(e *syntax.IndexExpr) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildIndex called on nil"))
	}
	x := fb.buildExpr(e.X)
	_ = x
	idx := fb.buildExpr(e.Index)
	_ = idx
	if ssaIsNil(x) || ssaIsNil(idx) {
		return SSAValue{}
	}
	if (x).SSAType() == nil {
		return SSAValue{}
	}
	if t := types.AsTCMap(types.SafeUnderlying((x).SSAType())); t != nil {
		idx = fb.coerceToInterface(idx, t.Key)
		l := &SSALookup{X: x, Index: idx}
		_ = l
		ssaTag(unsafe.Pointer(l), instrLookup)
		l.typ = t.Elem
		l.name = []byte(fb.nextName())
		fb.emit(l.toInstr())
		return ssaMake(unsafe.Pointer(l))
	}
	if t := types.AsSlice(types.SafeUnderlying((x).SSAType())); t != nil {

		et := ssaElemType((x).SSAType())
		_ = et
		ia := &SSAIndexAddr{X: x, Index: idx}
		_ = ia
		ssaTag(unsafe.Pointer(ia), instrIndexAddr)
		ia.typ = func() types.Type {
			__moxie_recv := types.NewPointer(et)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		ia.name = []byte(fb.nextName())
		fb.emit(ia.toInstr())
		return fb.emitLoad(ssaMake(unsafe.Pointer(ia)), et)
	}
	if t := types.AsArray(types.SafeUnderlying((x).SSAType())); t != nil {

		et := ssaElemType((x).SSAType())
		_ = et
		ia := &SSAIndexAddr{X: x, Index: idx}
		_ = ia
		ssaTag(unsafe.Pointer(ia), instrIndexAddr)
		ia.typ = func() types.Type {
			__moxie_recv := types.NewPointer(et)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		ia.name = []byte(fb.nextName())
		fb.emit(ia.toInstr())
		return fb.emitLoad(ssaMake(unsafe.Pointer(ia)), et)
	}
	if t := types.AsBasic(types.SafeUnderlying((x).SSAType())); t != nil {

		et := ssaElemType((x).SSAType())
		_ = et
		ia := &SSAIndexAddr{X: x, Index: idx}
		_ = ia
		ssaTag(unsafe.Pointer(ia), instrIndexAddr)
		ia.typ = func() types.Type {
			__moxie_recv := types.NewPointer(et)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		ia.name = []byte(fb.nextName())
		fb.emit(ia.toInstr())
		return fb.emitLoad(ssaMake(unsafe.Pointer(ia)), et)
	}
	if t := types.AsPointer(types.SafeUnderlying((x).SSAType())); t != nil {

		if arr := types.AsArray(types.SafeUnderlying(t.Base)); arr != nil {
			ia2 := &SSAIndexAddr{X: x, Index: idx}
			_ = ia2
			ssaTag(unsafe.Pointer(ia2), instrIndexAddr)
			ia2.typ = func() types.Type {
				__moxie_recv := types.NewPointer(t.Base)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
			ia2.name = []byte(fb.nextName())
			fb.emit(ia2.toInstr())
			return fb.emitLoad(ssaMake(unsafe.Pointer(ia2)), arr.Elem)
		}
		fb.reportNotIndexable((x).SSAType())
		return SSAValue{}
	}
	fb.reportNotIndexable((x).SSAType())
	return SSAValue{}
}

func isIndexable(t types.Type) (ok bool) {
	if t == nil {
		return false
	}
	if u := types.AsSlice(types.SafeUnderlying(t)); u != nil {
		return true
	}
	if u := types.AsArray(types.SafeUnderlying(t)); u != nil {
		return true
	}
	if u := types.AsTCMap(types.SafeUnderlying(t)); u != nil {
		return true
	}
	if u := types.AsBasic(types.SafeUnderlying(t)); u != nil {
		return u.Info&types.IsString != 0
	}
	if u := types.AsTypeParam(types.SafeUnderlying(t)); u != nil {
		return true
	}
	if u := types.AsPointer(types.SafeUnderlying(t)); u != nil {

		if types.AsArray(types.SafeUnderlying(u.Base)) != nil {
			return true
		}
		return false
	}
	return false
}

func (fb *ssaFuncBuilder) reportNotIndexable(t types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).reportNotIndexable called on nil"))
	}
	name := moxierun.Lit("?")
	_ = name
	if t != nil {
		name = []byte(types.TypeString(t))
	}
	addCompileError(moxierun.Concat(moxierun.Lit("invalid operation: cannot index "), []byte(name)))
}

func (fb *ssaFuncBuilder) buildSlice(e *syntax.SliceExpr) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildSlice called on nil"))
	}

	x := fb.buildArrayAddr(e.X)
	_ = x
	if !ssaIsNil(x) {

		fb.markAddrEscaping(x)
	} else {
		x = fb.buildExpr(e.X)
	}
	if ssaIsNil(x) {
		return SSAValue{}
	}
	sl := &SSASlice{X: x}
	_ = sl
	ssaTag(unsafe.Pointer(sl), instrSlice)
	if int32(len(e.Index)) > 0 && !e.Index[0].IsNil() {
		sl.Low = fb.buildExpr(e.Index[0])
	}
	if int32(len(e.Index)) > 1 && !e.Index[1].IsNil() {
		sl.High = fb.buildExpr(e.Index[1])
	}
	if int32(len(e.Index)) > 2 && !e.Index[2].IsNil() {
		sl.Max = fb.buildExpr(e.Index[2])
	}
	sl.typ = ssaSliceOf((x).SSAType())
	sl.name = []byte(fb.nextName())
	fb.emit(sl.toInstr())
	return ssaMake(unsafe.Pointer(sl))
}

func (fb *ssaFuncBuilder) buildArrayAddr(x syntax.Expr) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildArrayAddr called on nil"))
	}
	switch x.KindOf() {
	case syntax.ExprParen:
		ex, _ := syntax.AsParenExpr(x)
		return fb.buildArrayAddr(ex.X)
	case syntax.ExprOperation:
		ex, _ := syntax.AsOperation(x)
		if ex.Y.IsNil() && ex.Op == token.Mul {

			p := fb.buildExpr(ex.X)
			_ = p
			if !ssaIsNil(p) {
				if pt := types.AsPointer(types.SafeUnderlying((p).SSAType())); pt != nil && (pt.Base != nil) {
					if types.AsArray(types.SafeUnderlying(pt.Base)) != nil {
						return p
					}
				}
			}
		}
	case syntax.ExprName:
		ex, _ := syntax.AsName(x)
		obj := fb.lookupObject([]byte(ex.Value))
		if obj == nil || types.ObjectType(obj) == nil {
			return SSAValue{}
		}
		if types.AsArray(types.SafeUnderlying(types.ObjectType(obj))) == nil {
			return SSAValue{}
		}
		if alloc, ok := fb.vars.get(obj); ok {
			return alloc
		}
		if fv := fb.freeVarPtrs.get([]byte(ex.Value)); fv != nil {
			return ssaMake(unsafe.Pointer(fv))
		}
		if fb.fn.Pkg != nil {
			if g := (*SSAGlobal)(fb.fn.Pkg.Members.globalOf([]byte(ex.Value))); g != nil {
				return ssaMake(unsafe.Pointer(g))
			}
		}
	case syntax.ExprSelector:
		ex, _ := syntax.AsSelectorExpr(x)

		if name, ok := syntax.AsName(ex.X); ok {
			if types.AsPkgName(fb.lookupObject([]byte(name.Value))) != nil {
				return SSAValue{}
			}
		}
		addr := fb.buildSelectorAddr(ex)
		if ssaIsNil(addr) {
			return SSAValue{}
		}
		if pt := types.AsPointer(types.SafeUnderlying((addr).SSAType())); pt != nil && (pt.Base != nil) {
			if types.AsArray(types.SafeUnderlying(pt.Base)) != nil {
				return addr
			}
		}

		return SSAValue{}
	case syntax.ExprIndex:
		ex, _ := syntax.AsIndexExpr(x)
		var base SSAValue
		if sel, ok2 := syntax.AsSelectorExpr(ex.X); ok2 {
			base = fb.buildSelectorAddr(sel)
		}
		if ssaIsNil(base) {
			base = fb.buildArrayAddr(ex.X)
		}
		if ssaIsNil(base) {
			base = fb.buildExpr(ex.X)
		}
		if ssaIsNil(base) {
			return SSAValue{}
		}
		bt := (base).SSAType()
		if pt := types.AsPointer(types.SafeUnderlying(bt)); pt != nil && (pt.Base != nil) {
			bt = pt.Base
		}
		elem := ssaElemType(bt)
		if elem == nil {
			return SSAValue{}
		}
		if types.AsArray(types.SafeUnderlying(elem)) == nil {
			return SSAValue{}
		}
		idx := fb.buildExpr(ex.Index)
		if ssaIsNil(idx) {
			return SSAValue{}
		}
		ia := &SSAIndexAddr{X: base, Index: idx}
		ssaTag(unsafe.Pointer(ia), instrIndexAddr)
		ia.typ = func() types.Type {
			__moxie_recv := types.NewPointer(elem)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		ia.name = []byte(fb.nextName())
		fb.emit(ia.toInstr())
		return ssaMake(unsafe.Pointer(ia))
	}
	return SSAValue{}
}

func (fb *ssaFuncBuilder) checkAssertOperand(x SSAValue) (ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkAssertOperand called on nil"))
	}
	if ssaIsNil(x) {
		return true
	}
	xt := (x).SSAType()
	_ = xt
	if xt == nil {
		return true
	}
	if types.AsTCInterface(types.SafeUnderlying(xt)) != nil {
		return true
	}
	if types.AsTypeParam(xt) != nil {
		return true
	}
	addCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("invalid type assertion: "), []byte(types.TypeString(xt)), moxierun.Lit(" is not an interface")}))
	return false
}

func (fb *ssaFuncBuilder) buildAssert(e *syntax.AssertExpr) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildAssert called on nil"))
	}
	x := fb.buildExpr(e.X)
	_ = x
	assertedType := durableForMember(fb.resolveType(e.Type))
	_ = assertedType
	if ssaIsNil(x) {
		return SSAValue{}
	}
	if !fb.checkAssertOperand(x) {
		return SSAValue{}
	}
	ta := &SSATypeAssert{X: x, AssertedType: assertedType, CommaOk: false}
	_ = ta
	ssaTag(unsafe.Pointer(ta), instrTypeAssert)
	ta.typ = assertedType
	ta.name = []byte(fb.nextName())
	fb.emit(ta.toInstr())
	return ssaMake(unsafe.Pointer(ta))
}

func (fb *ssaFuncBuilder) buildCompositeLit(e *syntax.CompositeLit) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildCompositeLit called on nil"))
	}
	var typ types.Type
	_ = typ
	if !e.Type.IsNil() {
		typ = fb.resolveType(e.Type)
	}
	if typ == nil {
		return SSAValue{}
	}
	if sl := types.AsSlice(types.SafeUnderlying(typ)); sl != nil {
		return fb.buildSliceLit(e, typ, sl)
	}

	if b := types.AsBasic(types.SafeUnderlying(typ)); b != nil && (b.Kind == types.TCString) {
		return fb.buildSliceLit(e, typ, types.NewSlice(types.Typ[types.Uint8].Type()))
	}
	if mt := types.AsTCMap(types.SafeUnderlying(typ)); mt != nil {
		return fb.buildMapLit(e, typ, mt)
	}
	if ar := types.AsArray(types.SafeUnderlying(typ)); ar != nil {
		return fb.buildArrayLit(e, typ, ar)
	}
	alloc := fb.emitAlloc(typ, 0)
	_ = alloc
	if litFullyCovers(e, typ) {
		alloc.NoZero = true
	}
	fb.buildCompositeLitInto(ssaMake(unsafe.Pointer(alloc)), e, typ)
	return fb.emitLoad(ssaMake(unsafe.Pointer(alloc)), typ)
}

func (fb *ssaFuncBuilder) buildMapLit(e *syntax.CompositeLit, typ types.Type, mt *types.TCMap) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildMapLit called on nil"))
	}
	mm := &SSAMakeMap{}
	_ = mm
	mm.typ = typ
	mm.name = []byte(fb.nextName())
	fb.emit(mm.toInstr())
	for _, el := range e.ElemList {
		_ = el
		if kv, ok := syntax.AsKeyValueExpr(el); ok {
			k := fb.mapLitElem(kv.Key, mt.Key)
			_ = k
			v := fb.mapLitElem(kv.Value, mt.Elem)
			_ = v
			if !ssaIsNil(k) && !ssaIsNil(v) {

				if kb := (*SSABinOp)(asSSABinOp(k)); kb != nil && (kb != nil && kb.untypedShift) {
					retypeUntypedShift(ssaMake(unsafe.Pointer(kb)), mt.Key)
				}
				if vb := (*SSABinOp)(asSSABinOp(v)); vb != nil && (vb != nil && vb.untypedShift) {
					retypeUntypedShift(ssaMake(unsafe.Pointer(vb)), mt.Elem)
				}
				fb.checkAssignable(k, mt.Key, moxierun.Lit("map literal"))
				fb.checkAssignable(v, mt.Elem, moxierun.Lit("map literal"))
				k = fb.coerceToInterface(k, mt.Key)
				v = fb.coerceToInterface(v, mt.Elem)
				fb.emit(func() SSAInstruction {
					__moxie_recv := (&SSAMapUpdate{Map: ssaMake(unsafe.Pointer(mm)), Key: k, Value: v})
					_ = __moxie_recv
					return __moxie_recv.toInstr()
				}())
			}
		}
	}
	return ssaMake(unsafe.Pointer(mm))
}

func (fb *ssaFuncBuilder) mapLitElem(e syntax.Expr, typ types.Type) (v SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).mapLitElem called on nil"))
	}
	if cl, ok := syntax.AsCompositeLit(e); ok && cl.Type.IsNil() {
		return fb.buildCompositeLitWithType(cl, typ)
	}
	return fb.buildExpr(e)
}

func (fb *ssaFuncBuilder) buildArrayLit(e *syntax.CompositeLit, typ types.Type, ar *types.Array) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildArrayLit called on nil"))
	}
	if ar.Len < 0 {
		ar = types.NewArray(ar.Elem, int64(int32(len(e.ElemList))))
		typ = ar.Type()
	}
	alloc := fb.emitAlloc(typ, 0)
	_ = alloc
	if litFullyCovers(e, typ) {
		alloc.NoZero = true
	}

	if text, bytes, cok := fb.constArrayLitText(e, ar); cok {
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAConstMemCpy{Dst: ssaMake(unsafe.Pointer(alloc)), ConstText: []byte(text), Bytes: bytes})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		return fb.emitLoad(ssaMake(unsafe.Pointer(alloc)), typ)
	}
	fb.buildCompositeLitInto(ssaMake(unsafe.Pointer(alloc)), e, typ)
	return fb.emitLoad(ssaMake(unsafe.Pointer(alloc)), typ)
}

var constArrayLitMinElems = int32(64)

func (fb *ssaFuncBuilder) constArrayLitText(e *syntax.CompositeLit, ar *types.Array) (text []byte, bytes int64, ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).constArrayLitText called on nil"))
	}
	n := int32(ar.Len)
	_ = n
	if n <= 0 {
		n = int32(int32(len(e.ElemList)))
	}
	if n < constArrayLitMinElems {
		return moxierun.Lit(""), 0, false
	}
	b := types.AsBasic(types.SafeUnderlying(ar.Elem))
	_ = b
	isBasic := b != nil
	_ = isBasic
	if !isBasic {
		return moxierun.Lit(""), 0, false
	}
	var width int32
	_ = width
	var llvmName []byte
	_ = llvmName
	var signed bool
	_ = signed
	switch b.Kind {
	case types.Int8:
		width, llvmName, signed = 1, moxierun.Lit("i8"), true
	case types.Uint8:
		width, llvmName = 1, moxierun.Lit("i8")
	case types.Int16:
		width, llvmName, signed = 2, moxierun.Lit("i16"), true
	case types.Uint16:
		width, llvmName = 2, moxierun.Lit("i16")
	case types.Int32:
		width, llvmName, signed = 4, moxierun.Lit("i32"), true
	case types.Uint32, types.Uintptr:
		width, llvmName = 4, moxierun.Lit("i32")
	case types.Int64:
		width, llvmName, signed = 8, moxierun.Lit("i64"), true
	case types.Uint64:
		width, llvmName = 8, moxierun.Lit("i64")
	default:
		return moxierun.Lit(""), 0, false
	}

	vals := make([]int64, n)
	_ = vals
	for i := int32(0); i < n; i++ {
		vals[i] = 0
	}
	next := int32(0)
	_ = next
	for _, el := range e.ElemList {
		_ = el
		idx := next
		_ = idx
		val := el
		_ = val
		if kv, isKV := syntax.AsKeyValueExpr(el); isKV {
			kvIdx, kok := fb.arrayLitKey(kv.Key)
			_ = kvIdx
			_ = kok
			if !kok || kvIdx < 0 || kvIdx >= n {
				return moxierun.Lit(""), 0, false
			}
			idx = kvIdx
			val = kv.Value
		}
		if idx < 0 || idx >= n {
			return moxierun.Lit(""), 0, false
		}
		v, vok := arrayLitElemInt(val)
		_ = v
		_ = vok
		if !vok {
			return moxierun.Lit(""), 0, false
		}
		vals[idx] = truncIntWidth(v, width, signed)
		next = idx + 1
	}
	buf := make(bytesBuf, 0, n*8)
	_ = buf
	buf = appendStrBytes(buf, moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(irItoa(n)), moxierun.Lit(" x "), []byte(llvmName), moxierun.Lit("] [")}))
	for i := int32(0); i < n; i++ {
		if i > 0 {
			buf.add(',')
		}
		buf = appendStrBytes(buf, moxierun.ConcatN([][]byte{moxierun.Lit(" "), []byte(llvmName), moxierun.Lit(" ")}))
		buf = appendStrBytes(buf, []byte(irItoa64(vals[i])))
	}
	buf = appendStrBytes(buf, moxierun.Lit("]"))
	return moxierun.Clone(buf), int64(n) * int64(width), true
}

func (fb *ssaFuncBuilder) arrayLitKey(el syntax.Expr) (v int32, ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).arrayLitKey called on nil"))
	}
	if k, kok := arrayLitElemInt(el); kok {
		return int32(k), true
	}
	c := (*SSAConst)(asSSAConst(fb.buildExpr(el)))
	_ = c
	isConst := c != nil
	_ = isConst
	if !isConst {
		return 0, false
	}
	ci := types.AsConstInt(c.val)
	_ = ci
	isInt := ci != nil
	_ = isInt
	if !isInt {
		return 0, false
	}
	return int32(ci.V), true
}

func arrayLitElemInt(el syntax.Expr) (v int64, ok bool) {
	switch el.KindOf() {
	case syntax.ExprBasicLit:
		ex, _ := syntax.AsBasicLit(el)
		if ex.Kind != token.IntLit && ex.Kind != token.RuneLit {
			return 0, false
		}
		cv := types.EvalBasicLitLocal(ex)
		ci := types.AsConstInt(cv)
		cok := ci != nil
		if !cok {
			return 0, false
		}
		return ci.V, true
	case syntax.ExprOperation:
		ex, _ := syntax.AsOperation(el)
		if ex.Op != token.Sub || !ex.Y.IsNil() {
			return 0, false
		}
		inner, iok := syntax.AsBasicLit(ex.X)
		if !iok || inner.Kind != token.IntLit {
			return 0, false
		}
		cv := types.EvalBasicLitLocal(inner)
		ci := types.AsConstInt(cv)
		cok := ci != nil
		if !cok {
			return 0, false
		}
		return -ci.V, true
	}
	return 0, false
}

func truncIntWidth(v int64, width int32, signed bool) (r int64) {
	switch width {
	case 1:
		if signed {
			return int64(int8(v))
		}
		return int64(uint8(v))
	case 2:
		if signed {
			return int64(int16(v))
		}
		return int64(uint16(v))
	case 4:
		if signed {
			return int64(int32(v))
		}
		return int64(uint32(v))
	}
	return v
}

func appendStrBytes(b []byte, s []byte) (r []byte) {
	r = b
	for i := int32(0); i < int32(int32(len(s))); i++ {
		growU8s(&r, s[i])
	}
	return []byte(r)
}

func (fb *ssaFuncBuilder) tryConstArrayMemcpy(lhs syntax.Expr, rhs syntax.Expr) (handled bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).tryConstArrayMemcpy called on nil"))
	}
	cl, ok := syntax.AsCompositeLit(rhs)
	_ = cl
	_ = ok
	if !ok || cl.Type.IsNil() {
		return false
	}
	typ := fb.resolveType(cl.Type)
	_ = typ
	if typ == nil {
		return false
	}
	ar := types.AsArray(types.SafeUnderlying(typ))
	_ = ar
	isArr := ar != nil
	_ = isArr
	if !isArr {
		return false
	}
	text, bytes, cok := fb.constArrayLitText(cl, ar)
	_ = text
	_ = bytes
	_ = cok
	if !cok {
		return false
	}
	var dst SSAValue
	_ = dst
	switch lhs.KindOf() {
	case syntax.ExprName:
		lv, _ := syntax.AsName(lhs)
		if moxierun.BytesEqual([]byte(lv.Value), moxierun.Lit("_")) {
			return false
		}
		obj := fb.lookupObject([]byte(lv.Value))
		if obj == nil {
			return false
		}
		if alloc, ok2 := fb.vars.get(obj); ok2 {
			dst = alloc
		} else if fv := fb.freeVarPtrs.get([]byte(lv.Value)); fv != nil {
			dst = ssaMake(unsafe.Pointer(fv))
		} else if g2 := (*SSAGlobal)(fb.fn.Pkg.Members.globalOf([]byte(lv.Value))); g2 != nil {
			dst = ssaMake(unsafe.Pointer(g2))
		} else if v := types.AsTCVar(obj); v != nil && v.Pkg != nil && v.Pkg != fb.fn.Pkg.Pkg {
			impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(v.Pkg))
			_ = impPkg
			g3 := (*SSAGlobal)(impPkg.Members.globalOf([]byte(lv.Value)))
			_ = g3
			ok7 := g3 != nil
			_ = ok7
			if !ok7 {
				g3 = &SSAGlobal{kind: ValKindGlobal, name: []byte(lv.Value), typ: ptrTypeOf(v.Typ, []byte(lv.Value)), pkg: impPkg}
				impPkg.SetMember([]byte(lv.Value), newMemberGlobal(g3))
			}
			dst = ssaMake(unsafe.Pointer(g3))
		}
	case syntax.ExprSelector:
		lv, _ := syntax.AsSelectorExpr(lhs)
		dst = fb.buildSelectorAddr(lv)
	case syntax.ExprOperation:
		lv, _ := syntax.AsOperation(lhs)
		if lv.Y.IsNil() && lv.Op == token.Mul {
			dst = fb.buildExpr(lv.X)
		}
	}
	if ssaIsNil(dst) {
		return false
	}
	fb.emit(func() SSAInstruction {
		__moxie_recv := (&SSAConstMemCpy{Dst: dst, ConstText: []byte(text), Bytes: bytes})
		_ = __moxie_recv
		return __moxie_recv.toInstr()
	}())
	return true
}

func (fb *ssaFuncBuilder) buildCompositeLitWithType(e *syntax.CompositeLit, typ types.Type) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildCompositeLitWithType called on nil"))
	}
	if sl := types.AsSlice(types.SafeUnderlying(typ)); sl != nil {
		return fb.buildSliceLit(e, typ, sl)
	}
	if ar := types.AsArray(types.SafeUnderlying(typ)); ar != nil {
		return fb.buildArrayLit(e, typ, ar)
	}
	if mt := types.AsTCMap(types.SafeUnderlying(typ)); mt != nil {
		return fb.buildMapLit(e, typ, mt)
	}
	alloc := fb.emitAlloc(typ, 0)
	_ = alloc
	if litFullyCovers(e, typ) {
		alloc.NoZero = true
	}
	fb.buildCompositeLitInto(ssaMake(unsafe.Pointer(alloc)), e, typ)
	return fb.emitLoad(ssaMake(unsafe.Pointer(alloc)), typ)
}

func (fb *ssaFuncBuilder) buildCompositeLitInto(dst SSAValue, e *syntax.CompositeLit, typ types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildCompositeLitInto called on nil"))
	}
	if ar := types.AsArray(types.SafeUnderlying(typ)); ar != nil {
		posIdx := int32(0)
		_ = posIdx
		{
			var zzq36 *SSAIndexAddr
			_ = zzq36
			for _, el := range e.ElemList {
				_ = el
				expr := syntax.Expr(el)
				_ = expr
				idx := posIdx
				_ = idx
				if kv, ok := syntax.AsKeyValueExpr(el); ok {
					expr = kv.Value
					if k, kok := fb.arrayLitKey(kv.Key); kok {
						idx = k
					}
				}

				posIdx = idx + 1
				zzq36 = &SSAIndexAddr{X: dst, Index: ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: types.Typ[types.Int32].Type(), val: func() types.ConstVal {
					__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: int64(idx)})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()})))}
				ssaTag(unsafe.Pointer(zzq36), instrIndexAddr)
				zzq36.typ = func() types.Type {
					__moxie_recv := types.NewPointer(ar.Elem)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
				zzq36.name = []byte(fb.nextName())
				fb.emit(zzq36.toInstr())
				fb.storeLitElem(ssaMake(unsafe.Pointer(zzq36)), expr, ar.Elem, moxierun.Lit("array or slice literal"))
			}
		}
		return
	}
	if types.AsTCStruct(types.SafeUnderlying(typ)) != nil {
		posIdx := int32(0)
		_ = posIdx
		foreign := fb.isForeignNamed(typ)
		_ = foreign
		{
			var zzq37 *SSAFieldAddr
			_ = zzq37
			for _, el := range e.ElemList {
				_ = el
				expr := syntax.Expr(el)
				_ = expr
				idx := posIdx
				_ = idx
				if kv, ok := syntax.AsKeyValueExpr(el); ok {
					expr = kv.Value
					if nm, ok2 := syntax.AsName(kv.Key); ok2 {

						if foreign && !exportedFieldName([]byte(nm.Value)) {
							reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("cannot refer to unexported field "), []byte(nm.Value), moxierun.Lit(" in struct literal of type "), []byte(types.TypeString(typ))}))
							continue
						}
						idx = fb.fieldIndex(typ, []byte(nm.Value))
					}
				} else if foreign {

					if st := types.AsTCStruct(types.SafeUnderlying(typ)); st != nil && (idx >= 0 && idx < st.NumFields() && !exportedFieldName([]byte(st.Field(idx).Name))) {
						reportCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("cannot refer to unexported field "), []byte(st.Field(idx).Name), moxierun.Lit(" in struct literal of type "), []byte(types.TypeString(typ))}))
						continue
					}
				}
				posIdx++
				if idx < 0 {
					continue
				}
				ft := fb.fieldType(typ, idx)
				_ = ft
				zzq37 = &SSAFieldAddr{X: dst, Field: idx}
				ssaTag(unsafe.Pointer(zzq37), instrFieldAddr)
				zzq37.typ = func() types.Type {
					__moxie_recv := types.NewPointer(ft)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
				zzq37.name = []byte(fb.nextName())
				fb.emit(zzq37.toInstr())
				fb.storeLitElem(ssaMake(unsafe.Pointer(zzq37)), expr, ft, moxierun.Lit("struct literal"))
			}
		}
		return
	}

	if p := types.AsPointer(types.SafeUnderlying(typ)); p != nil {
		if types.AsTCStruct(types.SafeUnderlying(p.Base)) != nil {
			alloc := fb.emitAlloc(p.Base, 0)
			_ = alloc
			if litFullyCovers(e, p.Base) {
				alloc.NoZero = true
			}

			fb.markAddrEscaping(ssaMake(unsafe.Pointer(alloc)))
			fb.buildCompositeLitInto(ssaMake(unsafe.Pointer(alloc)), e, p.Base)
			fb.emitStore(dst, ssaMake(unsafe.Pointer(alloc)))
			return
		}
	}

	if int32(len(e.ElemList)) == 0 {
		return
	}
	addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("composite literal of non-aggregate type "), []byte(types.TypeString(typ))}))
}

func (fb *ssaFuncBuilder) storeLitElem(dst SSAValue, expr syntax.Expr, elemTyp types.Type, what []byte) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).storeLitElem called on nil"))
	}
	if cl, ok := syntax.AsCompositeLit(expr); ok && cl.Type.IsNil() {
		fb.buildCompositeLitInto(dst, cl, elemTyp)
		return
	}
	v := fb.buildExpr(expr)
	_ = v
	if ssaIsNil(v) {
		return
	}

	if bin := (*SSABinOp)(asSSABinOp(v)); bin != nil && (bin != nil && bin.untypedShift) {
		retypeUntypedShift(ssaMake(unsafe.Pointer(bin)), elemTyp)
	}
	fb.checkAssignable(v, elemTyp, []byte(what))
	v = fb.coerceToInterface(v, elemTyp)
	fb.emitStore(dst, v)
}

func litFullyCovers(e *syntax.CompositeLit, typ types.Type) (ok bool) {
	if ar := types.AsArray(types.SafeUnderlying(typ)); ar != nil {
		if int64(int32(len(e.ElemList))) != ar.Len {
			return false
		}
		for _, el := range e.ElemList {
			_ = el
			if _, isKV := syntax.AsKeyValueExpr(el); isKV {
				return false
			}
		}
		return true
	}
	if st := types.AsTCStruct(types.SafeUnderlying(typ)); st != nil {
		if int32(int32(len(e.ElemList))) != int32(int32(len(st.Fields))) {
			return false
		}
		for _, el := range e.ElemList {
			_ = el
			if _, isKV := syntax.AsKeyValueExpr(el); isKV {
				return false
			}
		}
		return true
	}
	return false
}

func (fb *ssaFuncBuilder) buildSliceLit(e *syntax.CompositeLit, typ types.Type, sl *types.Slice) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildSliceLit called on nil"))
	}

	n := fb.sliceLitLen(e)
	_ = n
	nVal := &SSAConst{kind: ValKindConst, typ: types.Typ[types.Int32].Type(), val: func() types.ConstVal {
		__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: int64(n)})
		_ = __moxie_recv
		return __moxie_recv.Const()
	}()}
	_ = nVal
	ms := &SSAMakeSlice{}
	_ = ms
	ssaTag(unsafe.Pointer(ms), instrMakeSlice)
	ms.typ = typ
	ms.name = []byte(fb.nextName())
	ms.Len = ssaMake(unsafe.Pointer(nVal))
	ms.Cap = ssaMake(unsafe.Pointer(nVal))
	fb.emit(ms.toInstr())
	elemTyp := sl.Elem
	_ = elemTyp

	if text, bytes, cok := fb.constArrayLitText(e, types.NewArray(elemTyp, int64(n))); cok {
		zero := &SSAConst{kind: ValKindConst, typ: types.Typ[types.Int32].Type(), val: func() types.ConstVal {
			__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: 0})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}()}
		_ = zero
		dst := &SSAIndexAddr{X: ssaMake(unsafe.Pointer(ms)), Index: ssaMake(unsafe.Pointer(zero))}
		_ = dst
		ssaTag(unsafe.Pointer(dst), instrIndexAddr)
		dst.typ = func() types.Type {
			__moxie_recv := types.NewPointer(elemTyp)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		dst.name = []byte(fb.nextName())
		fb.emit(dst.toInstr())
		fb.emit(func() SSAInstruction {
			__moxie_recv := (&SSAConstMemCpy{Dst: ssaMake(unsafe.Pointer(dst)), ConstText: []byte(text), Bytes: bytes})
			_ = __moxie_recv
			return __moxie_recv.toInstr()
		}())
		return ssaMake(unsafe.Pointer(ms))
	}
	next := int32(0)
	_ = next
	{
		var zzq38 *SSAConst
		_ = zzq38
		var zzq39 *SSAIndexAddr
		_ = zzq39
		for _, el := range e.ElemList {
			_ = el
			idx := next
			_ = idx
			var expr syntax.Expr
			_ = expr
			if kv, ok := syntax.AsKeyValueExpr(el); ok {
				if k, kok := fb.arrayLitKey(kv.Key); kok && k >= 0 {
					idx = k
				}
				expr = kv.Value
			} else {
				expr = el
			}
			next = idx + 1
			var v SSAValue
			_ = v
			if cl, ok := syntax.AsCompositeLit(expr); ok && cl.Type.IsNil() {
				v = fb.buildCompositeLitWithType(cl, elemTyp)
			} else {
				v = fb.buildExpr(expr)
			}
			if ssaIsNil(v) {
				continue
			}
			if bin := (*SSABinOp)(asSSABinOp(v)); bin != nil && (bin != nil && bin.untypedShift) {
				retypeUntypedShift(ssaMake(unsafe.Pointer(bin)), elemTyp)
			}
			fb.checkAssignable(v, elemTyp, moxierun.Lit("array or slice literal"))
			zzq38 = &SSAConst{kind: ValKindConst, typ: types.Typ[types.Int32].Type(), val: func() types.ConstVal {
				__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: int64(idx)})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()}
			zzq39 = &SSAIndexAddr{X: ssaMake(unsafe.Pointer(ms)), Index: ssaMake(unsafe.Pointer(zzq38))}
			ssaTag(unsafe.Pointer(zzq39), instrIndexAddr)
			zzq39.typ = func() types.Type {
				__moxie_recv := types.NewPointer(elemTyp)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
			zzq39.name = []byte(fb.nextName())
			fb.emit(zzq39.toInstr())
			v = fb.coerceToInterface(v, elemTyp)
			fb.emitStore(ssaMake(unsafe.Pointer(zzq39)), v)
		}
	}
	return ssaMake(unsafe.Pointer(ms))
}

func (fb *ssaFuncBuilder) sliceLitLen(e *syntax.CompositeLit) (n int32) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).sliceLitLen called on nil"))
	}
	next := int32(0)
	_ = next
	for _, el := range e.ElemList {
		_ = el
		idx := next
		_ = idx
		if kv, ok := syntax.AsKeyValueExpr(el); ok {
			if k, kok := fb.arrayLitKey(kv.Key); kok && k >= 0 {
				idx = k
			}
		}
		if idx+1 > n {
			n = idx + 1
		}
		next = idx + 1
	}
	return
}

func sigHasNilSlot(sig *types.Signature) (ok bool) {
	if sig == nil {
		return true
	}
	if sig.Params != nil {
		for i := int32(0); i < sig.Params.Len(); i++ {
			if sig.Params.At(i) == nil || sig.Params.At(i).Typ == nil {
				return true
			}
		}
	}
	if sig.Results != nil {
		for i := int32(0); i < sig.Results.Len(); i++ {
			if sig.Results.At(i) == nil || sig.Results.At(i).Typ == nil {
				return true
			}
		}
	}
	return false
}

func (fb *ssaFuncBuilder) buildFuncLit(e *syntax.FuncLit) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildFuncLit called on nil"))
	}
	var sig *types.Signature
	_ = sig

	litScope := fb.resScope()
	_ = litScope
	if fb.localTypes.len() > 0 || fb.typeSubst.len() > 0 {
		ls := types.NewScope(litScope)
		_ = ls
		for lti := int32(0); lti < fb.localTypes.len(); lti++ {
			ln, lt := fb.localTypes.at(lti)
			_ = ln
			_ = lt
			ls.Insert(func() types.Object {
				__moxie_recv := types.NewTypeName(fb.fn.Pkg.Pkg, []byte(ln), lt)
				_ = __moxie_recv
				return __moxie_recv.Object()
			}())
		}

		for tsi := int32(0); tsi < fb.typeSubst.idx.Slots(); tsi++ {
			tn, trow, okT := fb.typeSubst.rowAt(tsi)
			_ = tn
			_ = trow
			_ = okT
			if okT {
				ls.Insert(func() types.Object {
					__moxie_recv := types.NewTypeName(fb.fn.Pkg.Pkg, []byte(tn), fb.typeSubst.vals[trow])
					_ = __moxie_recv
					return __moxie_recv.Object()
				}())
			}
		}
		litScope = ls
	}
	if sig == nil && e.Type != nil {
		sig = tcResolveFuncInline(e.Type, litScope)
	}

	if e.Type != nil && sigHasNilSlot(sig) {
		if alt := tcResolveFuncInline(e.Type, litScope); alt != nil && !sigHasNilSlot(alt) {
			sig = alt
		}
	}
	if fb.typeSubst.len() == 0 && e.Type != nil {

		reportUndefinedSignatureTypes(e.Type, litScope)
	}
	name := moxierun.ConcatN([][]byte{[]byte(fb.fn.name), moxierun.Lit("__anon"), []byte(ssaItoa(int32(len(fb.fn.AnonFuncs)) + 1))})
	_ = name
	anon := &SSAFunction{kind: ValKindFunc, name: name, Signature: bindSignature(sig), pos: 0, Pkg: fb.fn.Pkg, Prog: fb.fn.Prog, parent: fb.fn}
	_ = anon
	growFuncs(&fb.fn.AnonFuncs, anon)
	ab := newSSAFuncBuilder(anon)
	_ = ab
	ab.parent = fb

	ab.typeSubst = fb.typeSubst
	ab.srcScope = fb.srcScope
	ab.srcPkgPath = []byte(fb.srcPkgPath)
	ab.fileScope = fb.fileScope

	ab.localTypes = fb.localTypes
	d := &syntax.FuncDecl{Name: &syntax.Name{Value: name}, Type: e.Type, Body: e.Body}
	_ = d
	ab.buildBody(d)
	if int32(len(anon.FreeVars)) == 0 {
		mc0 := &SSAMakeClosure{Fn: ssaMake(unsafe.Pointer(anon))}
		_ = mc0
		ssaTag(unsafe.Pointer(mc0), instrMakeClosure)
		mc0.typ = sig.Type()
		mc0.name = []byte(fb.nextName())
		fb.emit(mc0.toInstr())
		return ssaMake(unsafe.Pointer(mc0))
	}
	bindings := make(ssaList, 0, int32(len(anon.FreeVars)))
	_ = bindings
	for _, fv := range anon.FreeVars {
		_ = fv
		obj := fb.lookupObject([]byte(fv.name))
		_ = obj
		if obj != nil {
			if addr, ok := fb.vars.get(obj); ok {
				if alloc := (*SSAAlloc)(asSSAAlloc(addr)); alloc != nil {
					alloc.Heap = true
				}
				bindings.add(addr)
			} else if pfv2 := fb.freeVarPtrs.get([]byte(fv.name)); pfv2 != nil {
				bindings.add(ssaMake(unsafe.Pointer(pfv2)))
			} else {

				addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.fn.name), moxierun.Lit(": closure capture '"), []byte(fv.name), moxierun.Lit("' has no live slot")}))
				bindings.add(ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: func() types.Type {
					__moxie_recv := types.NewPointer(fv.typ)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}(), val: nil}))))
			}
		} else if pfv := fb.freeVarPtrs.get([]byte(fv.name)); pfv != nil {
			bindings.add(ssaMake(unsafe.Pointer(pfv)))
		} else {
			addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.fn.name), moxierun.Lit(": closure capture '"), []byte(fv.name), moxierun.Lit("' has no live slot")}))
			bindings.add(ssaMake(unsafe.Pointer((&SSAConst{kind: ValKindConst, typ: func() types.Type {
				__moxie_recv := types.NewPointer(fv.typ)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}(), val: nil}))))
		}
	}
	mc := &SSAMakeClosure{Fn: ssaMake(unsafe.Pointer(anon)), Bindings: bindings}
	_ = mc
	ssaTag(unsafe.Pointer(mc), instrMakeClosure)
	mc.typ = sig.Type()
	mc.name = []byte(fb.nextName())
	fb.emit(mc.toInstr())
	return ssaMake(unsafe.Pointer(mc))
}

func (fb *ssaFuncBuilder) saveVars() (m ssaByObj) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).saveVars called on nil"))
	}
	saved := ssaByObj{}
	_ = saved
	for sv1 := int32(0); sv1 < fb.vars.n; sv1++ {
		if fb.vars.dead[sv1] != 0 {
			continue
		}
		k := fb.vars.objs[sv1]
		_ = k
		v := fb.vars.vals[sv1]
		_ = v
		saved.set(k, v)
	}
	return saved
}

func (fb *ssaFuncBuilder) saveVarScopes() (m intByObj) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).saveVarScopes called on nil"))
	}
	saved := intByObj{}
	_ = saved
	for sv2 := int32(0); sv2 < fb.varScope.n; sv2++ {
		if fb.varScope.dead[sv2] != 0 {
			continue
		}
		k := fb.varScope.objs[sv2]
		_ = k
		v := fb.varScope.vals[sv2]
		_ = v
		saved.set(k, v)
	}
	return saved
}

type scopeVars struct {
	prev  int32
	vars  ssaByObj
	scope intByObj
}

func (fb *ssaFuncBuilder) enterBlock() (s scopeVars) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).enterBlock called on nil"))
	}
	s.prev = fb.enterScope()
	s.vars = fb.saveVars()
	s.scope = fb.saveVarScopes()
	return s
}

func (fb *ssaFuncBuilder) exitBlock(s scopeVars) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).exitBlock called on nil"))
	}
	fb.vars = s.vars
	fb.varScope = s.scope
	fb.exitScope(s.prev)
}

func (fb *ssaFuncBuilder) removeVar(name []byte) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).removeVar called on nil"))
	}

	var matches []types.Object
	_ = matches
	for sv3 := int32(0); sv3 < fb.vars.n; sv3++ {
		if fb.vars.dead[sv3] != 0 {
			continue
		}
		o := fb.vars.objs[sv3]
		_ = o
		if moxierun.BytesEqual([]byte(types.ObjectName(o)), []byte(name)) {
			growObjects(&matches, o)
		}
	}
	for _, o := range matches {
		_ = o
		fb.vars.del(o)
	}
}

func (fb *ssaFuncBuilder) buildPkgMemberAddr(pn *types.PkgName, memberName []byte) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildPkgMemberAddr called on nil"))
	}
	imported := pn.Imported
	_ = imported
	if imported == nil {
		return SSAValue{}
	}
	obj := imported.Scope.Lookup([]byte(memberName))
	_ = obj
	if obj == nil {
		return SSAValue{}
	}
	if ob := types.AsTCConst(obj); ob != nil {
		return SSAValue{}
	}
	if ob := types.AsTCVar(obj); ob != nil {
		impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(imported))
		_ = impPkg
		g := (*SSAGlobal)(impPkg.Members.globalOf([]byte(memberName)))
		_ = g
		ok := g != nil
		_ = ok
		if !ok {

			saveDurable := durableBegin()
			_ = saveDurable
			g = &SSAGlobal{kind: ValKindGlobal, name: []byte(memberName), typ: ptrTypeOf(ob.Typ, []byte(memberName)), pkg: impPkg}
			impPkg.SetMember([]byte(memberName), newMemberGlobal(g))
			durableEnd(saveDurable)
		}
		return ssaMake(unsafe.Pointer(g))
	}
	return SSAValue{}
}

func (fb *ssaFuncBuilder) buildPkgCall(pn *types.PkgName, funcName []byte, argList []syntax.Expr, hasDots bool) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildPkgCall called on nil"))
	}
	imported := pn.Imported
	_ = imported
	if imported == nil {
		return SSAValue{}
	}
	if moxierun.BytesEqual([]byte(imported.Path), moxierun.Lit("os")) && moxierun.BytesEqual([]byte(funcName), moxierun.Lit("Exit")) && isUserPackagePath([]byte(restrictPath([]byte(fb.fn.Pkg.Pkg.Path)))) {

		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  warning: os.Exit does not run deferred cleanup in "), []byte(fb.fn.Pkg.Pkg.Path), moxierun.Lit("\n")}))
	}
	if moxierun.BytesEqual([]byte(imported.Path), moxierun.Lit("unsafe")) && (moxierun.BytesEqual([]byte(funcName), moxierun.Lit("Slice")) || moxierun.BytesEqual([]byte(funcName), moxierun.Lit("String"))) {

		return fb.buildUnsafeSlice(argList)
	}
	if moxierun.BytesEqual([]byte(imported.Path), moxierun.Lit("unsafe")) && (moxierun.BytesEqual([]byte(funcName), moxierun.Lit("SliceData")) || moxierun.BytesEqual([]byte(funcName), moxierun.Lit("StringData"))) {
		arg := fb.buildExpr(argList[0])
		_ = arg
		extract := &SSAExtract{Tuple: arg, Index: 0}
		_ = extract
		ssaTag(unsafe.Pointer(extract), instrExtract)

		var elemT types.Type = types.Typ[types.Uint8].Type()
		_ = elemT
		if moxierun.BytesEqual([]byte(funcName), moxierun.Lit("SliceData")) {
			if sl := types.AsSlice(types.SafeUnderlying((arg).SSAType())); sl != nil && (sl.Elem != nil) {
				elemT = sl.Elem
			}
		}
		extract.typ = func() types.Type {
			__moxie_recv := types.NewPointer(elemT)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
		extract.name = []byte(fb.nextName())
		setInstrBlock(extract.toInstr(), fb.currentBlock)
		growInstrs(&fb.currentBlock.Instrs, extract.toInstr())
		return ssaMake(unsafe.Pointer(extract))
	}
	if moxierun.BytesEqual([]byte(imported.Path), moxierun.Lit("unsafe")) && moxierun.BytesEqual([]byte(funcName), moxierun.Lit("Add")) {
		if int32(len(argList)) != 2 {
			return SSAValue{}
		}
		ptr := fb.buildExpr(argList[0])
		_ = ptr
		offset := fb.buildExpr(argList[1])
		_ = offset
		idx := &SSAIndexAddr{X: ptr, Index: offset}
		_ = idx
		ssaTag(unsafe.Pointer(idx), instrIndexAddr)

		var ptrType types.Type = types.Typ[types.UnsafePointer].Type()
		_ = ptrType
		if ptrObj := imported.Scope.Lookup(moxierun.Lit("Pointer")); ptrObj != nil {
			if tn := types.AsTypeName(ptrObj); tn != nil && (tn != nil && tn.Typ != nil) {
				ptrType = tn.Typ
			}
		}
		idx.typ = ptrType
		idx.byteStep = true
		idx.name = []byte(fb.nextName())
		setInstrBlock(idx.toInstr(), fb.currentBlock)
		growInstrs(&fb.currentBlock.Instrs, idx.toInstr())
		return ssaMake(unsafe.Pointer(idx))
	}
	if moxierun.BytesEqual([]byte(imported.Path), moxierun.Lit("unsafe")) && moxierun.BytesEqual([]byte(funcName), moxierun.Lit("Sizeof")) {

		sz := int64(8)
		_ = sz
		if int32(len(argList)) == 1 {

			if t := fb.operandType(argList[0]); t != nil {
				sz = types.TypeSize(t)
			}
		}
		return ssaMake(unsafe.Pointer(NewSSAConst(func() types.ConstVal {
			__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: sz})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}(), fb.wordType())))
	}
	if moxierun.BytesEqual([]byte(imported.Path), moxierun.Lit("unsafe")) && moxierun.BytesEqual([]byte(funcName), moxierun.Lit("Alignof")) {
		al := int64(8)
		_ = al
		if int32(len(argList)) == 1 {
			if t := fb.operandType(argList[0]); t != nil {
				al = types.TypeAlign(t)
			}
		}
		return ssaMake(unsafe.Pointer(NewSSAConst(func() types.ConstVal {
			__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: al})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}(), fb.wordType())))
	}
	if moxierun.BytesEqual([]byte(imported.Path), moxierun.Lit("unsafe")) && moxierun.BytesEqual([]byte(funcName), moxierun.Lit("TypeOf")) {
		if int32(len(argList)) != 1 {
			return SSAValue{}
		}
		arg := fb.buildExpr(argList[0])
		_ = arg
		if ssaIsNil(arg) || (arg).SSAType() == nil {
			return SSAValue{}
		}
		td := &SSATypeDesc{t: (arg).SSAType()}
		_ = td
		td.typ = types.Typ[types.UnsafePointer].Type()
		td.name = []byte(fb.nextName())
		setInstrBlock(td.toInstr(), fb.currentBlock)
		growInstrs(&fb.currentBlock.Instrs, td.toInstr())
		return ssaMake(unsafe.Pointer(td))
	}
	if moxierun.BytesEqual([]byte(imported.Path), moxierun.Lit("unsafe")) && moxierun.BytesEqual([]byte(funcName), moxierun.Lit("Offsetof")) {
		off := int64(0)
		_ = off
		if int32(len(argList)) == 1 {
			if o, offOK := fb.evalOffsetofArg(argList[0]); offOK {
				off = o
			}
		}
		return ssaMake(unsafe.Pointer(NewSSAConst(func() types.ConstVal {
			__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: off})
			_ = __moxie_recv
			return __moxie_recv.Const()
		}(), fb.wordType())))
	}
	if moxierun.BytesEqual([]byte(imported.Path), moxierun.Lit("internal/abi")) && (moxierun.BytesEqual([]byte(funcName), moxierun.Lit("Escape")) || moxierun.BytesEqual([]byte(funcName), moxierun.Lit("NoEscape"))) {

		if int32(len(argList)) == 1 {
			return fb.buildExpr(argList[0])
		}
		return SSAValue{}
	}
	if result, handled := fb.tryGenericPkgCall(pn, []byte(funcName), argList, hasDots, token.Pos{}); handled {
		return result
	}
	obj := imported.Scope.Lookup([]byte(funcName))
	_ = obj
	if obj == nil {

		if int32(len(getenv(moxierun.Lit("MOXIE_UNDEF_DBG")))) != 0 {
			hasShut := moxierun.Lit("n")
			_ = hasShut
			if imported.Scope.Lookup(moxierun.Lit("ShutdownChan")) != nil {
				hasShut = moxierun.Lit("y")
			}
			hasRoot := moxierun.Lit("n")
			_ = hasRoot
			if imported.Scope.Lookup(moxierun.Lit("RootArena")) != nil {
				hasRoot = moxierun.Lit("y")
			}
			hasCur := moxierun.Lit("n")
			_ = hasCur
			if imported.Scope.Lookup(moxierun.Lit("CurrentArena")) != nil {
				hasCur = moxierun.Lit("y")
			}
			regNames := int32(-1)
			_ = regNames
			var rp *types.TCPackage
			_ = rp
			if si := cctx.universe.Registry.SlotOf([]byte(imported.Path)); si >= 0 {
				rp = cctx.universe.Registry.RowAt(si)
			}
			if rp != nil && rp.Scope != nil {
				regNames = int32(int32(len(rp.Scope.Names())))
			}
			same := moxierun.Lit("n")
			_ = same
			var rp2 *types.TCPackage
			_ = rp2
			if si := cctx.universe.Registry.SlotOf([]byte(imported.Path)); si >= 0 {
				rp2 = cctx.universe.Registry.RowAt(si)
			}
			if rp2 == imported {
				same = moxierun.Lit("y")
			}
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  undefdbg pkg="), []byte(imported.Path), moxierun.Lit(" want="), []byte(funcName), moxierun.Lit(" names="), []byte(simpleItoa(int32(int32(len(imported.Scope.Names()))))), moxierun.Lit(" regnames="), []byte(simpleItoa(regNames)), moxierun.Lit(" same="), []byte(same), moxierun.Lit(" shut="), []byte(hasShut), moxierun.Lit(" root="), []byte(hasRoot), moxierun.Lit(" cur="), []byte(hasCur), moxierun.Lit("\n")}))
		}

		addCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("undefined: "), []byte(imported.Path), moxierun.Lit("."), []byte(funcName), moxierun.Lit(" (called from "), []byte(fb.fn.name), moxierun.Lit(")")}))
		return SSAValue{}
	}
	fn := types.AsTCFunc(obj)
	_ = fn
	ok := fn != nil
	_ = ok
	if !ok {
		return SSAValue{}
	}
	impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(imported))
	_ = impPkg
	ssaFn := (*SSAFunction)(impPkg.Func([]byte(funcName)))
	_ = ssaFn
	if ssaFn == nil {

		saveDurable := durableBegin()
		_ = saveDurable
		ssaFn = &SSAFunction{kind: ValKindFunc, name: []byte(funcName), object: fn, Signature: types.AsSignature(fn.Typ), Pkg: impPkg, Prog: fb.fn.Prog}
		if isNoContextExtern([]byte(imported.Path), []byte(funcName)) {
			ssaFn.isExternC = true
		}
		impPkg.SetMember([]byte(funcName), newMemberFunc(ssaFn))
		durableEnd(saveDurable)
	}
	args := fb.buildArgs(argList)
	_ = args
	var retType types.Type
	_ = retType
	if ssaFn.Signature != nil {
		fb.checkCallArgs(args, ssaFn.Signature, hasDots)
		if ssaFn.Signature.Variadic && !hasDots {
			args = fb.wrapVariadicArgs(args, ssaFn.Signature)
		}
		args = fb.coerceArgsToInterface(args, ssaFn.Signature)
		if ssaFn.Signature.Results != nil && ssaFn.Signature.Results.Len() == 1 {
			retType = ssaFn.Signature.Results.At(0).Typ
		} else if ssaFn.Signature.Results != nil && ssaFn.Signature.Results.Len() > 1 {
			retType = ssaFn.Signature.Results.Type()
		}
	}
	call := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(ssaFn)), Args: args}}
	_ = call
	ssaTag(unsafe.Pointer(call), instrCall)
	call.typ = retType
	call.name = []byte(fb.nextName())
	fb.emit(call.toInstr())
	if retType == nil {
		return SSAValue{}
	}
	return ssaMake(unsafe.Pointer(call))
}

func (fb *ssaFuncBuilder) buildUnsafeSlice(argList []syntax.Expr) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildUnsafeSlice called on nil"))
	}
	if int32(len(argList)) < 2 {
		return SSAValue{}
	}
	ptrVal := fb.buildExpr(argList[0])
	_ = ptrVal
	lenVal := fb.buildExpr(argList[1])
	_ = lenVal
	if ssaIsNil(ptrVal) || ssaIsNil(lenVal) {
		return SSAValue{}
	}
	var elemType types.Type
	_ = elemType
	if pt := types.AsPointer(types.SafeUnderlying((ptrVal).SSAType())); pt != nil {
		elemType = pt.Base
	}
	if elemType == nil {
		elemType = types.Typ[types.Uint8].Type()
	}
	ms := &SSAMakeSlice{Len: lenVal, Cap: lenVal, Data: ptrVal}
	_ = ms
	ssaTag(unsafe.Pointer(ms), instrMakeSlice)
	if b := types.AsBasic(elemType); b != nil && (b.Kind == types.Uint8) {
		ms.typ = types.Typ[types.TCString].Type()
	} else {
		ms.typ = func() types.Type {
			__moxie_recv := types.NewSlice(elemType)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	ms.name = []byte(fb.nextName())
	fb.emit(ms.toInstr())
	return ssaMake(unsafe.Pointer(ms))
}

func orderedType(t types.Type) (ok bool) {

	if byteSliceOrdered(t) {
		return true
	}
	b := types.AsBasic(types.SafeUnderlying(t))
	_ = b
	if b == nil {
		return false
	}
	if b.Info&types.IsOrdered != 0 {
		return true
	}

	return b.Info&types.IsUntyped != 0 && b.Info&(types.IsInteger|types.IsFloat|types.IsString) != 0
}

func byteSliceOrdered(t types.Type) (ok bool) {
	s := types.AsSlice(types.SafeUnderlying(t))
	_ = s
	if s == nil {
		return false
	}
	eb := types.AsBasic(types.SafeUnderlying(s.Elem))
	_ = eb
	return eb != nil && eb.Kind == types.Uint8
}

func cmpOpText(op SSAOp) (s []byte) {
	switch op {
	case OpLss:
		return moxierun.Lit("<")
	case OpLeq:
		return moxierun.Lit("<=")
	case OpGtr:
		return moxierun.Lit(">")
	case OpGeq:
		return moxierun.Lit(">=")
	}
	return moxierun.Lit("==")
}

func (fb *ssaFuncBuilder) checkCompareTypes(x SSAValue, y SSAValue, op SSAOp) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).checkCompareTypes called on nil"))
	}
	xt, yt := (x).SSAType(), (y).SSAType()
	_ = xt
	_ = yt
	if xt == nil || yt == nil {
		return
	}

	if op == OpLss || op == OpLeq || op == OpGtr || op == OpGeq {
		if !orderedType(xt) || !orderedType(yt) {
			bad := xt
			_ = bad
			if orderedType(xt) {
				bad = yt
			}
			reportCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("invalid operation: operator "), []byte(cmpOpText(op)), moxierun.Lit(" not defined on "), []byte(types.TypeString(bad))}))
			return
		}
	}
	xb := types.AsBasic(types.SafeUnderlying(xt))
	_ = xb
	yb := types.AsBasic(types.SafeUnderlying(yt))
	_ = yb
	if xb == nil || yb == nil {
		return
	}
	if xb.Info&types.IsUntyped != 0 || yb.Info&types.IsUntyped != 0 {
		return
	}
	if xb.Kind == yb.Kind {
		return
	}
	reportCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), moxierun.Lit("invalid operation: mismatched types "), []byte(types.TypeString(xt)), moxierun.Lit(" and "), []byte(types.TypeString(yt))}))
}

func (fb *ssaFuncBuilder) resScope() (sc *types.Scope) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).resScope called on nil"))
	}
	if fb.fileScope != nil {
		return fb.fileScope
	}
	if fb.srcScope != nil {
		return fb.srcScope
	}
	if fb.fn != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil {
		return fb.fn.Pkg.Pkg.Scope
	}
	return nil
}

func (fb *ssaFuncBuilder) lookupObject(name []byte) (o types.Object) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).lookupObject called on nil"))
	}
	for sv3 := int32(0); sv3 < fb.vars.n; sv3++ {
		if fb.vars.dead[sv3] != 0 {
			continue
		}
		obj := fb.vars.objs[sv3]
		_ = obj
		if moxierun.BytesEqual([]byte(types.ObjectName(obj)), []byte(name)) {
			return obj
		}
	}
	if fb.parent != nil {
		for sv5 := int32(0); sv5 < fb.parent.vars.n; sv5++ {
			if fb.parent.vars.dead[sv5] != 0 {
				continue
			}
			obj := fb.parent.vars.objs[sv5]
			_ = obj
			if moxierun.BytesEqual([]byte(types.ObjectName(obj)), []byte(name)) {
				return obj
			}
		}
	}

	if fb.fileScope != nil {
		if _, obj := fb.fileScope.LookupParent([]byte(name)); obj != nil && types.AsPkgName(obj) != nil {
			return obj
		}
	}
	if fb.srcScope != nil {
		if _, obj := fb.srcScope.LookupParent([]byte(name)); obj != nil {
			return obj
		}
	}
	if fb.fileScope != nil {
		if _, obj := fb.fileScope.LookupParent([]byte(name)); obj != nil {
			return obj
		}
	}
	if fb.fn.Pkg != nil {
		if _, obj := fb.fn.Pkg.Pkg.Scope.LookupParent([]byte(name)); obj != nil {
			return obj
		}
	}
	return nil
}

func (fb *ssaFuncBuilder) nameResolves(n *syntax.Name) (ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).nameResolves called on nil"))
	}
	if moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("nil")) {
		return true
	}
	if int32(len(fb.localConsts.ents)) > 0 {
		if fb.localConsts.get([]byte(n.Value)) != nil {
			return true
		}
	}
	if fb.lookupObject([]byte(n.Value)) != nil {
		return true
	}
	if fb.parent != nil {
		for p := fb.parent; p != nil; p = p.parent {
			if int32(len(p.localConsts.ents)) > 0 {
				if p.localConsts.get([]byte(n.Value)) != nil {
					return true
				}
			}
			for sv3 := int32(0); sv3 < p.vars.n; sv3++ {
				if p.vars.dead[sv3] != 0 {
					continue
				}
				pobj := p.vars.objs[sv3]
				_ = pobj
				if moxierun.BytesEqual([]byte(types.ObjectName(pobj)), []byte(n.Value)) {
					return true
				}
			}
			if p.freeVarPtrs.has([]byte(n.Value)) {
				return true
			}
		}
	}
	if fb.fn.Pkg != nil {
		if !fb.fn.Pkg.Members.isNone([]byte(n.Value)) {
			return true
		}
	}
	if _, isBuiltin := ssaBuiltinID([]byte(n.Value)); isBuiltin {
		return true
	}
	return false
}

func (fb *ssaFuncBuilder) getOrCreateFreeVar(name []byte, typ types.Type) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).getOrCreateFreeVar called on nil"))
	}
	for _, fv2 := range fb.fn.FreeVars {
		_ = fv2
		if moxierun.BytesEqual([]byte(fv2.name), []byte(name)) {
			return ssaMake(unsafe.Pointer(fv2))
		}
	}
	fv := &SSAFreeVar{kind: ValKindFreeVar, name: []byte(name), typ: typ, parent: fb.fn}
	_ = fv
	growFreeVars(&fb.fn.FreeVars, fv)
	fb.freeVarPtrs.set([]byte(name), fv)

	{
		var zzq40 *SSAFreeVar
		_ = zzq40
		for p := fb.parent; p != nil; p = p.parent {
			if p.freeVarPtrs.has([]byte(name)) {
				break
			}
			owns := false
			_ = owns
			for sv3 := int32(0); sv3 < p.vars.n; sv3++ {
				if p.vars.dead[sv3] != 0 {
					continue
				}
				pobj := p.vars.objs[sv3]
				_ = pobj
				if moxierun.BytesEqual([]byte(types.ObjectName(pobj)), []byte(name)) {
					owns = true
					break
				}
			}
			if owns {
				break
			}
			zzq40 = &SSAFreeVar{kind: ValKindFreeVar, name: []byte(name), typ: typ, parent: p.fn}
			growFreeVars(&p.fn.FreeVars, zzq40)
			p.freeVarPtrs.set([]byte(name), zzq40)
		}
	}
	return ssaMake(unsafe.Pointer(fv))
}

func (fb *ssaFuncBuilder) methodNeedsAddr(fn *SSAFunction, recv SSAValue) (ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).methodNeedsAddr called on nil"))
	}
	if fn == nil || ssaIsNil(recv) || fn.Signature == nil || fn.Signature.Recv == nil {
		return false
	}
	if types.AsPointer(types.SafeUnderlying(fn.Signature.Recv.Typ)) == nil {

		if !isNamedAggregate(fn.Signature.Recv.Typ) {
			return false
		}
	}
	if types.AsPointer(types.SafeUnderlying((recv).SSAType())) != nil {
		return false
	}
	return true
}

func (fb *ssaFuncBuilder) derefValueRecv(fn *SSAFunction, recv SSAValue) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).derefValueRecv called on nil"))
	}
	if fn == nil || ssaIsNil(recv) || fn.Signature == nil || fn.Signature.Recv == nil {
		return recv
	}

	if types.AsPointer(types.SafeUnderlying(fn.Signature.Recv.Typ)) != nil {
		return recv
	}

	if types.AsPointer(types.SafeUnderlying((recv).SSAType())) != nil {
		return recv
	}

	alloc := fb.emitAlloc((recv).SSAType(), 0)
	_ = alloc
	fb.emitStore(ssaMake(unsafe.Pointer(alloc)), recv)
	return ssaMake(unsafe.Pointer(alloc))
}

func builtinMethod(t types.Type, name []byte) (m *types.TCFunc) {
	if tt := types.AsBasic(t); tt != nil {
		for i := int32(0); i < tt.NumMethods(); i++ {
			if mm := tt.Method(i); moxierun.BytesEqual([]byte(mm.Name), []byte(name)) {
				return mm
			}
		}
	}
	if tt := types.AsNamed(t); tt != nil {
		for i := int32(0); i < tt.NumMethods(); i++ {
			if mm := tt.Method(i); moxierun.BytesEqual([]byte(mm.Name), []byte(name)) {
				return mm
			}
		}
	}
	return nil
}

func typeDeclName(t types.Type) (s []byte) {
	if tt := types.AsBasic(t); tt != nil {
		return []byte(tt.Name)
	}
	if tt := types.AsNamed(t); tt != nil {
		if tt.Obj != nil {
			return []byte(tt.Obj.Name)
		}
	}
	return moxierun.Lit("")
}

func (fb *ssaFuncBuilder) resolveBuiltinMethod(t types.Type, typeName []byte, sel *syntax.SelectorExpr, recv SSAValue) (rfn *SSAFunction, rrecv SSAValue, ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).resolveBuiltinMethod called on nil"))
	}
	if !buildTagTrue(moxierun.Lit("moxie.stringer")) {

		return nil, SSAValue{}, false
	}
	if int32(len(typeName)) == 0 || ssaIsNil(recv) || (recv).SSAType() == nil {
		return nil, SSAValue{}, false
	}
	m := builtinMethod(t, []byte(sel.Sel.Value))
	_ = m
	if m == nil || m.Signature() == nil {
		return nil, SSAValue{}, false
	}
	target := recv
	_ = target
	if types.AsPointer(types.SafeUnderlying((recv).SSAType())) == nil {

		alloc := fb.emitAlloc(t, 0)
		_ = alloc
		fb.emitStore(ssaMake(unsafe.Pointer(alloc)), recv)
		target = ssaMake(unsafe.Pointer(alloc))
	}

	mangled := moxierun.ConcatN([][]byte{moxierun.Lit("(*"), []byte(builtinAliasName([]byte(typeName))), moxierun.Lit(")."), []byte(sel.Sel.Value)})
	_ = mangled
	if fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil && moxierun.BytesEqual([]byte(fb.fn.Pkg.Pkg.Path), moxierun.Lit("runtime")) {

		fn := &SSAFunction{kind: ValKindFunc, name: mangled, Signature: m.Signature(), Pkg: fb.fn.Pkg, Prog: fb.fn.Prog}
		_ = fn
		return fn, target, true
	}
	var rtPkg *types.TCPackage
	_ = rtPkg
	if si := cctx.universe.Registry.SlotOf(moxierun.Lit("runtime")); si >= 0 {
		rtPkg = cctx.universe.Registry.RowAt(si)
	}
	if rtPkg == nil {

		stub := types.NewTCPackage(moxierun.Lit("runtime"), moxierun.Lit("runtime"))
		_ = stub
		stubPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(stub))
		_ = stubPkg
		return (*SSAFunction)(stubPkg.ExternalFunc(mangled, m.Signature())), target, true
	}
	impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(rtPkg))
	_ = impPkg
	return (*SSAFunction)(impPkg.ExternalFunc(mangled, m.Signature())), target, true
}

func (fb *ssaFuncBuilder) resolveMethodCallWithRecv(sel *syntax.SelectorExpr, recv SSAValue) (rfn *SSAFunction, rrecv SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).resolveMethodCallWithRecv called on nil"))
	}
	typ := (recv).SSAType()
	_ = typ
	if typ == nil {
		return nil, SSAValue{}
	}
	isPtr := false
	_ = isPtr
	if p5 := types.AsPointer(types.SafeUnderlying(typ)); p5 != nil {
		typ = p5.Base
		isPtr = true
	}

	if gn := types.AsNamed(typ); gn != nil && (int32(len(gn.TParams)) > 0 || int32(len(gn.TArgs)) > 0) {
		return nil, SSAValue{}
	}
	if types.AsTCInterface(types.SafeUnderlying(typ)) != nil {
		if named2 := types.AsNamed(typ); named2 != nil && named2.NumMethods() == 0 {
			return nil, SSAValue{}
		}
	}

	if basic := types.AsBasic(typ); basic != nil {
		resolved := types.UntypedToTyped(basic)
		_ = resolved
		if resolved == nil {
			resolved = basic.Type()
		}

		if constIntUnsigned(recv) {
			resolved = types.Typ[types.Uint64].Type()
		}
		if rt := types.AsBasic(resolved); rt != nil {
			if bfn, brc, okb := fb.resolveBuiltinMethod(rt.Type(), []byte(rt.Name), sel, recv); okb {
				return bfn, brc
			}
			return nil, SSAValue{}
		}
		if rt := types.AsNamed(resolved); rt != nil {
			typ = rt.Type()
		} else {
			return nil, SSAValue{}
		}
	}
	named := types.AsNamed(typ)
	_ = named
	ok := named != nil
	_ = ok
	if !ok {
		return nil, SSAValue{}
	}
	typeName := moxierun.Lit("")
	_ = typeName
	if named.Obj != nil {
		typeName = []byte(named.Obj.Name)
	}
	if int32(len(typeName)) == 0 {
		return nil, SSAValue{}
	}

	if named.Obj != nil && named.Obj.Pkg == nil {
		if bfn, brc, okb := fb.resolveBuiltinMethod(named.Type(), typeName, sel, recv); okb {
			return bfn, brc
		}
	}
	resolveNamed := named
	_ = resolveNamed

	samePackage := false
	_ = samePackage
	if resolveNamed.Obj != nil && resolveNamed.Obj.Pkg != nil {
		samePackage = moxierun.BytesEqual([]byte(resolveNamed.Obj.Pkg.Path), []byte(fb.fn.Pkg.Pkg.Path))
	}
	if !samePackage && resolveNamed.Obj != nil && resolveNamed.Obj.Pkg != nil {
		pkgPath := []byte(resolveNamed.Obj.Pkg.Path)
		_ = pkgPath
		nm := []byte(resolveNamed.Obj.Name)
		_ = nm
		if cctx.universe.Registry != nil {
			if pkg := cctx.universe.Registry.Get([]byte(pkgPath)); pkg != nil && pkg.Scope != nil {
				if obj := pkg.Scope.Lookup([]byte(nm)); obj != nil {
					if regType := types.ObjectType(obj); regType != nil {
						if regNamed := types.AsNamed(regType); regNamed != nil {
							resolveNamed = regNamed
							typeName = []byte(nm)
						}
					}
				}
			}
		}
	}
	if resolveNamed.NumMethods() == 0 {

		if resolveNamed.Obj != nil && resolveNamed.Obj.Pkg != nil {
			pkgPath := []byte(resolveNamed.Obj.Pkg.Path)
			_ = pkgPath
			nm := []byte(resolveNamed.Obj.Name)
			_ = nm
			if cctx.universe.Registry != nil {
				if pkg := cctx.universe.Registry.Get([]byte(pkgPath)); pkg != nil && pkg.Scope != nil {
					if obj := pkg.Scope.Lookup([]byte(nm)); obj != nil {
						if regNamed := types.AsNamed(types.ObjectType(obj)); regNamed != nil && (regNamed.NumMethods() > 0) {
							resolveNamed = regNamed
							typeName = []byte(nm)
						}
					}
				}
			}
		}
		if resolveNamed.NumMethods() == 0 {
			cur := resolveNamed.Type()
			_ = cur
			for depth := int32(0); depth < 10; depth++ {
				n2 := types.AsNamed(cur)
				_ = n2
				ok40 := n2 != nil
				_ = ok40
				if !ok40 || n2 == nil {
					break
				}
				if n2.NumMethods() > 0 {
					resolveNamed = n2
					if n2.Obj != nil && int32(len(n2.Obj.Name)) != 0 {
						typeName = []byte(n2.Obj.Name)
					}
					break
				}
				raw := n2.Under
				_ = raw
				if raw == nil || raw == cur {
					break
				}
				cur = raw
			}
		}
	}
	namedPkgPath := moxierun.Lit("")
	_ = namedPkgPath
	if resolveNamed.Obj != nil && resolveNamed.Obj.Pkg != nil {
		namedPkgPath = []byte(resolveNamed.Obj.Pkg.Path)
	}

	recvName := moxierun.ConcatN([][]byte{moxierun.Lit("(*"), []byte(typeName), moxierun.Lit(")")})
	_ = recvName
	samePackage = int32(len(namedPkgPath)) != 0 && moxierun.BytesEqual(namedPkgPath, []byte(fb.fn.Pkg.Pkg.Path))
	mangledName := moxierun.ConcatN([][]byte{[]byte(recvName), moxierun.Lit("."), []byte(sel.Sel.Value)})
	_ = mangledName
	if !samePackage && int32(len(namedPkgPath)) != 0 {
		mangledName = moxierun.ConcatN([][]byte{[]byte(namedPkgPath), moxierun.Lit("."), []byte(recvName), moxierun.Lit("."), []byte(sel.Sel.Value)})
	}
	var fn *SSAFunction
	_ = fn
	if samePackage {
		fn = (*SSAFunction)(fb.fn.Pkg.Members.funcOf(mangledName))
	}
	if fn == nil {
		for i := int32(0); i < resolveNamed.NumMethods(); i++ {
			m := resolveNamed.Method(i)
			_ = m
			if moxierun.BytesEqual([]byte(m.Name), []byte(sel.Sel.Value)) {
				if !samePackage && int32(len(namedPkgPath)) != 0 {

					impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(resolveNamed.Obj.Pkg))
					_ = impPkg
					fn = (*SSAFunction)(impPkg.ExternalFunc(moxierun.ConcatN([][]byte{[]byte(recvName), moxierun.Lit("."), []byte(sel.Sel.Value)}), m.Signature()))
				} else {
					fn = (*SSAFunction)(fb.fn.Pkg.ExternalFunc(mangledName, m.Signature()))
					if resolveNamed.Obj != nil && resolveNamed.Obj.Pkg == nil {
						fn.externalSymbol = moxierun.Concat(moxierun.Lit("runtime."), []byte(mangledName))
					}
				}
				break
			}
		}
	}
	if fn == nil && !samePackage && int32(len(namedPkgPath)) != 0 && resolveNamed.Obj != nil {
		impPkg3 := cctx.universe.Registry.Get(namedPkgPath)
		_ = impPkg3
		if impPkg3 != nil && impPkg3.Scope != nil {
			obj3 := impPkg3.Scope.Lookup([]byte(resolveNamed.Obj.Name))
			_ = obj3
			if obj3 != nil {
				if tn3 := types.AsTypeName(obj3); tn3 != nil {
					if named3 := types.AsNamed(tn3.Typ); named3 != nil {
						for i := int32(0); i < named3.NumMethods(); i++ {
							m := named3.Method(i)
							_ = m
							if moxierun.BytesEqual([]byte(m.Name), []byte(sel.Sel.Value)) {
								impSSA2 := (*SSAPackage)(fb.ensureImportedSSAPackage(impPkg3))
								_ = impSSA2
								fn = (*SSAFunction)(impSSA2.ExternalFunc(moxierun.ConcatN([][]byte{[]byte(recvName), moxierun.Lit("."), []byte(sel.Sel.Value)}), m.Signature()))
								break
							}
						}
					}
				}
			}
		}
	}
	if fn != nil {
		if fn.Signature != nil && fn.Signature.Recv != nil {
			recvParam := fn.Signature.Recv
			_ = recvParam
			recvIsPtr := types.AsPointer(types.SafeUnderlying(recvParam.Typ)) != nil
			_ = recvIsPtr
			if recvIsPtr && !isPtr {
				if nameExpr, ok41 := syntax.AsName(sel.X); ok41 {
					obj := fb.lookupObject([]byte(nameExpr.Value))
					_ = obj
					if obj != nil {
						if addr, ok3 := fb.vars.get(obj); ok3 {
							if alloc := (*SSAAlloc)(asSSAAlloc(addr)); alloc != nil {
								alloc.Heap = true
							}
							recv = addr
						}
					}

					if g := (*SSAGlobal)(fb.fn.Pkg.Members.globalOf([]byte(nameExpr.Value))); g != nil {
						recv = ssaMake(unsafe.Pointer(g))
					} else if tv := types.AsTCVar(obj); tv != nil && tv.Pkg != nil && tv.Pkg != fb.fn.Pkg.Pkg {
						impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(tv.Pkg))
						_ = impPkg
						if ig := (*SSAGlobal)(impPkg.Members.globalOf([]byte(nameExpr.Value))); ig != nil {
							recv = ssaMake(unsafe.Pointer(ig))
						}
					}
				} else if innerSel, ok42 := syntax.AsSelectorExpr(sel.X); ok42 {
					addr := fb.buildSelectorAddr(innerSel)
					_ = addr
					if !ssaIsNil(addr) {
						fb.markAddrEscaping(addr)
						recv = addr
					}
				}
			}
		}
		return fn, recv
	}
	st := types.AsTCStruct(types.SafeUnderlying(named.Type()))
	_ = st
	ok2 := st != nil
	_ = ok2
	if !ok2 {
		return nil, SSAValue{}
	}
	if !isPtr {
		fixed := false
		_ = fixed
		if innerSel, ok3 := syntax.AsSelectorExpr(sel.X); ok3 {
			addr := fb.buildSelectorAddr(innerSel)
			_ = addr
			if !ssaIsNil(addr) {
				fb.markAddrEscaping(addr)
				recv = addr
				fixed = true
			}
		}
		if !fixed {
			if nameExpr, ok3 := syntax.AsName(sel.X); ok3 {
				obj := fb.lookupObject([]byte(nameExpr.Value))
				_ = obj
				if obj != nil {
					if addr, ok4 := fb.vars.get(obj); ok4 {
						if alloc := (*SSAAlloc)(asSSAAlloc(addr)); alloc != nil {
							alloc.Heap = true
						}
						recv = addr
						fixed = true
					}
				}
			}
		}
		if !fixed {
			alloc := &SSAAlloc{Heap: true}
			_ = alloc
			ssaTag(unsafe.Pointer(alloc), instrAlloc)
			alloc.typ = func() types.Type {
				__moxie_recv := types.NewPointer((recv).SSAType())
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
			alloc.name = []byte(fb.nextName())
			fb.emit(alloc.toInstr())
			storeOp := &SSAStore{Addr: ssaMake(unsafe.Pointer(alloc)), Val: recv}
			_ = storeOp
			ssaTag(unsafe.Pointer(storeOp), instrStore)
			fb.emit(storeOp.toInstr())
			recv = ssaMake(unsafe.Pointer(alloc))
		}
	}
	{
		var zzq41 *SSAFieldAddr
		_ = zzq41
		var zzq42 *SSAUnOp
		_ = zzq42
		for i := int32(0); i < st.NumFields(); i++ {
			f := st.Field(i)
			_ = f
			if !f.Anonymous {
				continue
			}
			embedType := f.Typ
			_ = embedType
			embedNamed := types.AsNamed(embedType)
			_ = embedNamed
			ok3 := embedNamed != nil
			_ = ok3
			if !ok3 {
				if p := types.AsPointer(embedType); p != nil {
					embedNamed = types.AsNamed(p.Base)
					ok3 = embedNamed != nil
				}
			}
			if !ok3 || embedNamed.Obj == nil {
				continue
			}
			embedName := moxierun.ConcatN([][]byte{moxierun.Lit("(*"), []byte(embedNamed.Obj.Name), moxierun.Lit(")")})
			_ = embedName
			embedSamePkg := embedNamed.Obj.Pkg != nil && moxierun.BytesEqual([]byte(embedNamed.Obj.Pkg.Path), []byte(fb.fn.Pkg.Pkg.Path))
			_ = embedSamePkg
			embedMangledName := moxierun.ConcatN([][]byte{[]byte(embedName), moxierun.Lit("."), []byte(sel.Sel.Value)})
			_ = embedMangledName
			if !embedSamePkg && embedNamed.Obj.Pkg != nil {
				embedMangledName = moxierun.ConcatN([][]byte{[]byte(embedNamed.Obj.Pkg.Path), moxierun.Lit("."), []byte(embedName), moxierun.Lit("."), []byte(sel.Sel.Value)})
			}
			var embedFn *SSAFunction
			_ = embedFn
			if embedSamePkg {
				embedFn = (*SSAFunction)(fb.fn.Pkg.Members.funcOf(embedMangledName))
			}
			if embedFn == nil {
				for mi := int32(0); mi < int32(embedNamed.NumMethods()); mi++ {
					m := embedNamed.Method(int32(mi))
					_ = m
					if moxierun.BytesEqual([]byte(m.Name), []byte(sel.Sel.Value)) {
						if !embedSamePkg && embedNamed.Obj.Pkg != nil {
							impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(embedNamed.Obj.Pkg))
							_ = impPkg
							embedFn = (*SSAFunction)(impPkg.ExternalFunc(moxierun.ConcatN([][]byte{[]byte(embedName), moxierun.Lit("."), []byte(sel.Sel.Value)}), m.Signature()))
						} else {
							embedFn = (*SSAFunction)(fb.fn.Pkg.ExternalFunc(embedMangledName, m.Signature()))
						}
						break
					}
				}
			}
			if embedFn != nil {
				zzq41 = &SSAFieldAddr{X: recv, Field: i}
				ssaTag(unsafe.Pointer(zzq41), instrFieldAddr)
				zzq41.typ = func() types.Type {
					__moxie_recv := types.NewPointer(embedType)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
				zzq41.name = []byte(fb.nextName())
				fb.emit(zzq41.toInstr())
				var embedRecv SSAValue = ssaMake(unsafe.Pointer(zzq41))
				_ = embedRecv
				if types.AsPointer(types.SafeUnderlying(embedType)) != nil {
					zzq42 = &SSAUnOp{Op: OpMul, X: ssaMake(unsafe.Pointer(zzq41))}
					ssaTag(unsafe.Pointer(zzq42), instrUnOp)
					zzq42.typ = embedType
					zzq42.name = []byte(fb.nextName())
					fb.emit(zzq42.toInstr())
					embedRecv = ssaMake(unsafe.Pointer(zzq42))
				}
				return embedFn, embedRecv
			}
			embedSt := types.AsTCStruct(types.SafeUnderlying(embedNamed.Type()))
			_ = embedSt
			ok5 := embedSt != nil
			_ = ok5
			if !ok5 {
				continue
			}
			{
				var zzq43 *SSAFieldAddr
				_ = zzq43
				_ = zzq43
				var zzq44 *SSAUnOp
				_ = zzq44
				_ = zzq44
				var zzq45 *SSAFieldAddr
				_ = zzq45
				_ = zzq45
				var zzq46 *SSAUnOp
				_ = zzq46
				_ = zzq46
				{
					var zzq58 *SSAFieldAddr
					_ = zzq58
					var zzq59 *SSAUnOp
					_ = zzq59
					var zzq60 *SSAFieldAddr
					_ = zzq60
					var zzq61 *SSAUnOp
					_ = zzq61
					for j := int32(0); j < embedSt.NumFields(); j++ {
						f2 := embedSt.Field(j)
						_ = f2
						if !f2.Anonymous {
							continue
						}
						embed2Type := f2.Typ
						_ = embed2Type
						embed2Named := types.AsNamed(embed2Type)
						_ = embed2Named
						ok6 := embed2Named != nil
						_ = ok6
						if !ok6 {
							if p2 := types.AsPointer(embed2Type); p2 != nil {
								embed2Named = types.AsNamed(p2.Base)
								ok6 = embed2Named != nil
							}
						}
						if !ok6 || embed2Named.Obj == nil {
							continue
						}
						embed2Name := moxierun.ConcatN([][]byte{moxierun.Lit("(*"), []byte(embed2Named.Obj.Name), moxierun.Lit(")")})
						_ = embed2Name
						embed2SamePkg := embed2Named.Obj.Pkg != nil && moxierun.BytesEqual([]byte(embed2Named.Obj.Pkg.Path), []byte(fb.fn.Pkg.Pkg.Path))
						_ = embed2SamePkg
						embed2Mangled := moxierun.ConcatN([][]byte{[]byte(embed2Name), moxierun.Lit("."), []byte(sel.Sel.Value)})
						_ = embed2Mangled
						if !embed2SamePkg && embed2Named.Obj.Pkg != nil {
							embed2Mangled = moxierun.ConcatN([][]byte{[]byte(embed2Named.Obj.Pkg.Path), moxierun.Lit("."), []byte(embed2Name), moxierun.Lit("."), []byte(sel.Sel.Value)})
						}
						var embed2Fn *SSAFunction
						_ = embed2Fn
						if embed2SamePkg {
							embed2Fn = (*SSAFunction)(fb.fn.Pkg.Members.funcOf(embed2Mangled))
						}
						if embed2Fn == nil {
							for mi := int32(0); mi < int32(embed2Named.NumMethods()); mi++ {
								m := embed2Named.Method(int32(mi))
								_ = m
								if moxierun.BytesEqual([]byte(m.Name), []byte(sel.Sel.Value)) {
									if !embed2SamePkg && embed2Named.Obj.Pkg != nil {
										impPkg := (*SSAPackage)(fb.ensureImportedSSAPackage(embed2Named.Obj.Pkg))
										_ = impPkg
										embed2Fn = (*SSAFunction)(impPkg.ExternalFunc(moxierun.ConcatN([][]byte{[]byte(embed2Name), moxierun.Lit("."), []byte(sel.Sel.Value)}), m.Signature()))
									} else {
										embed2Fn = (*SSAFunction)(fb.fn.Pkg.ExternalFunc(embed2Mangled, m.Signature()))
									}
									break
								}
							}
						}
						if embed2Fn == nil {
							continue
						}
						zzq58 = &SSAFieldAddr{X: recv, Field: i}
						ssaTag(unsafe.Pointer(zzq58), instrFieldAddr)
						zzq58.typ = func() types.Type {
							__moxie_recv := types.NewPointer(embedType)
							_ = __moxie_recv
							return __moxie_recv.Type()
						}()
						zzq58.name = []byte(fb.nextName())
						fb.emit(zzq58.toInstr())
						var cur1 SSAValue = ssaMake(unsafe.Pointer(zzq58))
						_ = cur1
						curEmbedType := embedType
						_ = curEmbedType
						if p5 := types.AsPointer(types.SafeUnderlying(embedType)); p5 != nil {
							zzq59 = &SSAUnOp{Op: OpMul, X: ssaMake(unsafe.Pointer(zzq58))}
							ssaTag(unsafe.Pointer(zzq59), instrUnOp)
							zzq59.typ = embedType
							zzq59.name = []byte(fb.nextName())
							fb.emit(zzq59.toInstr())
							cur1 = ssaMake(unsafe.Pointer(zzq59))
							curEmbedType = p5.Base
						}
						_ = curEmbedType
						zzq60 = &SSAFieldAddr{X: cur1, Field: j}
						ssaTag(unsafe.Pointer(zzq60), instrFieldAddr)
						zzq60.typ = func() types.Type {
							__moxie_recv := types.NewPointer(embed2Type)
							_ = __moxie_recv
							return __moxie_recv.Type()
						}()
						zzq60.name = []byte(fb.nextName())
						fb.emit(zzq60.toInstr())
						var embedRecv2 SSAValue = ssaMake(unsafe.Pointer(zzq60))
						_ = embedRecv2
						if types.AsPointer(types.SafeUnderlying(embed2Type)) != nil {
							zzq61 = &SSAUnOp{Op: OpMul, X: ssaMake(unsafe.Pointer(zzq60))}
							ssaTag(unsafe.Pointer(zzq61), instrUnOp)
							zzq61.typ = embed2Type
							zzq61.name = []byte(fb.nextName())
							fb.emit(zzq61.toInstr())
							embedRecv2 = ssaMake(unsafe.Pointer(zzq61))
						}
						return embed2Fn, embedRecv2
					}
				}
			}
		}
	}
	return nil, SSAValue{}
}

func (fb *ssaFuncBuilder) buildEmbeddedIfaceMethodCall(sel *syntax.SelectorExpr, recv SSAValue, argExprs []syntax.Expr) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildEmbeddedIfaceMethodCall called on nil"))
	}
	if ssaIsNil(recv) || (recv).SSAType() == nil {
		return SSAValue{}
	}
	t := (recv).SSAType()
	_ = t
	isPtr := false
	_ = isPtr
	if p := types.AsPointer(types.SafeUnderlying(t)); p != nil {
		t = p.Base
		isPtr = true
	}
	st := types.AsTCStruct(types.SafeUnderlying(t))
	_ = st
	ok := st != nil
	_ = ok
	if !ok {
		return SSAValue{}
	}
	{
		var zzq47 *SSAFieldAddr
		_ = zzq47
		var zzq48 *SSAUnOp
		_ = zzq48
		var zzq49 *SSAInvoke
		_ = zzq49
		for i := int32(0); i < st.NumFields(); i++ {
			f := st.Field(i)
			_ = f
			if !f.Anonymous {
				continue
			}
			iface := types.AsTCInterface(types.SafeUnderlying(f.Typ))
			_ = iface
			ok2 := iface != nil
			_ = ok2
			if !ok2 {
				continue
			}
			var methodSig *types.Signature
			_ = methodSig
			for j := int32(0); j < iface.NumMethods(); j++ {
				m := iface.Method(j)
				_ = m
				if m != nil && moxierun.BytesEqual([]byte(m.Name), []byte(sel.Sel.Value)) {
					methodSig = m.Sig
					break
				}
			}
			if methodSig == nil {
				continue
			}
			var recvAddr SSAValue
			_ = recvAddr
			if isPtr {
				recvAddr = recv
			} else {
				alloc := fb.emitAlloc(t, 0)
				_ = alloc
				fb.emitStore(ssaMake(unsafe.Pointer(alloc)), recv)
				recvAddr = ssaMake(unsafe.Pointer(alloc))
			}
			zzq47 = &SSAFieldAddr{X: recvAddr, Field: i}
			ssaTag(unsafe.Pointer(zzq47), instrFieldAddr)
			zzq47.typ = func() types.Type {
				__moxie_recv := types.NewPointer(f.Typ)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
			zzq47.name = []byte(fb.nextName())
			fb.emit(zzq47.toInstr())
			var ifaceVal SSAValue = ssaMake(unsafe.Pointer(zzq47))
			_ = ifaceVal
			if types.AsPointer(types.SafeUnderlying(f.Typ)) == nil {
				zzq48 = &SSAUnOp{Op: OpMul, X: ssaMake(unsafe.Pointer(zzq47))}
				ssaTag(unsafe.Pointer(zzq48), instrUnOp)
				zzq48.typ = f.Typ
				zzq48.name = []byte(fb.nextName())
				fb.emit(zzq48.toInstr())
				ifaceVal = ssaMake(unsafe.Pointer(zzq48))
			}
			var retType types.Type
			_ = retType
			if methodSig.Results != nil {
				if methodSig.Results.Len() == 1 {
					retType = methodSig.Results.At(0).Typ
				} else if methodSig.Results.Len() > 1 {
					retType = methodSig.Results.Type()
				}
			}
			args := fb.buildArgs(argExprs)
			_ = args
			if methodSig.Variadic {
				args = fb.wrapVariadicArgs(args, methodSig)
			}
			zzq49 = &SSAInvoke{X: ifaceVal, MethodName: []byte(sel.Sel.Value), IfaceType: iface, Args: args}
			ssaTag(unsafe.Pointer(zzq49), instrInvoke)
			zzq49.typ = retType
			zzq49.name = []byte(fb.nextName())
			fb.emit(zzq49.toInstr())
			if retType == nil {
				return SSAValue{}
			}
			return ssaMake(unsafe.Pointer(zzq49))
		}
	}
	return SSAValue{}
}

func typeDeclPkg(t types.Type) (p *types.TCPackage) {
	if p1 := types.AsPointer(t); p1 != nil && (p1.Base != nil) {
		t = p1.Base
	}
	if n := types.AsNamed(t); n != nil && (n.Obj != nil) {
		return n.Obj.Pkg
	}
	return nil
}

func ifaceUnexportedMethod(I *types.TCInterface) (name []byte) {
	if I == nil {
		return moxierun.Lit("")
	}
	I.Complete()
	for i := int32(0); i < I.NumMethods(); i++ {
		if m := I.Method(i); m != nil && !isExportedName([]byte(m.Name)) {
			return []byte(m.Name)
		}
	}
	return moxierun.Lit("")
}

func ifaceHasMethod(I *types.TCInterface, name []byte) (ok bool) {
	if I == nil {
		return false
	}
	I.Complete()
	for i := int32(0); i < I.NumMethods(); i++ {
		if m := I.Method(i); m != nil && moxierun.BytesEqual([]byte(m.Name), []byte(name)) {
			return true
		}
	}
	return false
}

func (fb *ssaFuncBuilder) buildIfaceMethodCall(sel *syntax.SelectorExpr, recv SSAValue, argExprs []syntax.Expr) (s SSAValue, handled bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).buildIfaceMethodCall called on nil"))
	}
	typ := (recv).SSAType()
	_ = typ
	if p6 := types.AsPointer(types.SafeUnderlying(typ)); p6 != nil {
		typ = p6.Base
	}
	iface := types.AsTCInterface(types.SafeUnderlying(typ))
	_ = iface
	ok := iface != nil
	_ = ok
	if !ok {
		return SSAValue{}, false
	}
	if declPkg := typeDeclPkg((recv).SSAType()); declPkg != nil && fb.fn != nil && fb.fn.Pkg != nil && declPkg != fb.fn.Pkg.Pkg {

		if !isExportedName([]byte(sel.Sel.Value)) && ifaceHasMethod(iface, []byte(sel.Sel.Value)) {
			addCompileError(moxierun.ConcatN([][]byte{[]byte(fb.errPos()), []byte(sel.Sel.Value), moxierun.Lit(" undefined (cannot refer to unexported method "), []byte(sel.Sel.Value), moxierun.Lit(")")}))
			return SSAValue{}, true
		}
	}
	var methodSig *types.Signature
	_ = methodSig
	for i := int32(0); i < iface.NumMethods(); i++ {
		m := iface.Method(i)
		_ = m
		if m == nil {
			continue
		}
		if moxierun.BytesEqual([]byte(m.Name), []byte(sel.Sel.Value)) {
			methodSig = m.Sig
			break
		}
	}
	if methodSig == nil {
		return SSAValue{}, false
	}
	var retType types.Type
	_ = retType
	if methodSig.Results != nil {
		if methodSig.Results.Len() == 1 {
			retType = methodSig.Results.At(0).Typ
		} else if methodSig.Results.Len() > 1 {
			retType = methodSig.Results.Type()
		}
	}
	args := fb.buildArgs(argExprs)
	_ = args
	inv := &SSAInvoke{X: recv, MethodName: []byte(sel.Sel.Value), IfaceType: iface, Args: args}
	_ = inv
	ssaTag(unsafe.Pointer(inv), instrInvoke)
	inv.typ = retType
	inv.name = []byte(fb.nextName())
	fb.emit(inv.toInstr())
	if retType == nil {
		return SSAValue{}, true
	}
	return ssaMake(unsafe.Pointer(inv)), true
}

func (fb *ssaFuncBuilder) resolveType(e syntax.Expr) (t types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).resolveType called on nil"))
	}
	return fb.resolveTypeAST(e)
}

func (fb *ssaFuncBuilder) resolveTypeProbe(e syntax.Expr) (t types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).resolveTypeProbe called on nil"))
	}
	saved := fb.quietTypeErr
	_ = saved
	fb.quietTypeErr = true
	t = fb.resolveTypeAST(e)
	fb.quietTypeErr = saved
	return t
}

func (fb *ssaFuncBuilder) resolveTypeAST(e syntax.Expr) (t types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).resolveTypeAST called on nil"))
	}
	if e.IsNil() {
		return nil
	}
	switch e.KindOf() {
	case syntax.ExprName:
		ev, _ := syntax.AsName(e)
		if t2, ok44 := fb.typeSubst.get([]byte(ev.Value)); ok44 {
			return t2
		}
		if t3 := fb.localTypes.get([]byte(ev.Value)); t3 != nil {
			return t3
		}
		obj := fb.lookupObject([]byte(ev.Value))
		if tn := types.AsTypeName(obj); tn != nil {
			if tp := types.AsTypeParam(tn.Typ); tp != nil {
				if t4, ok46 := fb.typeSubst.get([]byte(tp.String())); ok46 {
					return t4
				}
			}
			return tn.Typ
		}
		if obj == nil {
			if !fb.quietTypeErr {

				addCompileError(moxierun.Concat(moxierun.Lit("undefined: "), []byte(ev.Value)))
			}
		}
		return nil
	case syntax.ExprOperation:
		ev, _ := syntax.AsOperation(e)
		if ev.Y.IsNil() && ev.Op == token.Mul {
			base := fb.resolveTypeAST(ev.X)
			_ = base
			if base != nil {
				return func() types.Type {
					__moxie_recv := types.NewPointer(base)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
			}
		}
	case syntax.ExprSliceType:
		ev, _ := syntax.AsSliceType(e)
		elem := fb.resolveTypeAST(ev.Elem)
		if elem != nil {
			if b := types.AsBasic(elem); b != nil && (b.Kind == types.Uint8) {
				return types.Typ[types.TCString].Type()
			}
			return func() types.Type {
				__moxie_recv := types.NewSlice(elem)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprArrayType:
		ev, _ := syntax.AsArrayType(e)
		if arrayTypeRemoved([]byte(fb.fn.Pkg.Pkg.Path), ev.Pos()) {
			return nil
		}
		elem := fb.resolveTypeAST(ev.Elem)
		if elem != nil {
			n := int64(-1)
			_ = n
			if lit, ok := syntax.AsBasicLit(ev.Len); ok {
				n = ssaParseInt64([]byte(lit.Value))
			} else if !ev.Len.IsNil() {
				cv := tcEvalConstExpr(ev.Len, fb.resScope(), -1)
				_ = cv
				if cv == nil && int32(len(fb.localConsts.ents)) > 0 {
					cv = fb.evalLocalConstExpr(ev.Len, -1)
				}
				if ci2 := types.AsConstInt(cv); ci2 != nil {
					n = ci2.V
				}
			}
			return func() types.Type {
				__moxie_recv := types.NewArray(elem, n)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprMapType:
		ev, _ := syntax.AsMapType(e)
		key := fb.resolveTypeAST(ev.Key)
		val := fb.resolveTypeAST(ev.Value)
		if key != nil && val != nil {
			bad, name := mapKeyInvalid(key)
			_ = bad
			_ = name
			if bad {
				addCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("invalid map key type "), []byte(name), moxierun.Lit(": "), []byte(genSiteString(ev.Key.Pos()))}))
			}
			return func() types.Type {
				__moxie_recv := types.NewTCMap(key, val)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprStructType:
		ev, _ := syntax.AsStructType(e)

		st := fb.resolveStructTypeAST(ev)
		if st == nil {
			return nil
		}
		return st.Type()
	case syntax.ExprChanType:
		ev, _ := syntax.AsChanType(e)
		elem := fb.resolveTypeAST(ev.Elem)
		if elem != nil {
			dir := types.TCSendRecv
			_ = dir
			if ev.Dir == syntax.SendOnly {
				dir = types.TCSendOnly
			} else if ev.Dir == syntax.RecvOnly {
				dir = types.TCRecvOnly
			}
			return func() types.Type {
				__moxie_recv := types.NewTCChan(dir, elem)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprInterfaceType:
		ev, _ := syntax.AsInterfaceType(e)
		return func() types.Type {
			__moxie_recv := fb.resolveInterfaceTypeAST(ev)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	case syntax.ExprFuncType:
		ev, _ := syntax.AsFuncType(e)
		return func() types.Type {
			__moxie_recv := fb.resolveFuncTypeAST(ev)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	case syntax.ExprSelector:
		ev, _ := syntax.AsSelectorExpr(e)
		if x, ok := syntax.AsName(ev.X); ok {
			obj := fb.lookupObject([]byte(x.Value))
			_ = obj
			if pn := types.AsPkgName(obj); pn != nil && (pn != nil && pn.Imported != nil) {
				sel := pn.Imported.Scope.Lookup([]byte(ev.Sel.Value))
				_ = sel
				if tn := types.AsTypeName(sel); tn != nil {
					return tn.Typ
				}
			}

			if !fb.quietTypeErr {
				if imp := cctx.universe.LookupByName([]byte(x.Value)); imp != nil && imp.Scope != nil {
					if types.AsTypeName(imp.Scope.Lookup([]byte(ev.Sel.Value))) != nil {
						addCompileError(moxierun.Concat(moxierun.Lit("undefined: "), []byte(x.Value)))
					}
				}
			}
		}
	case syntax.ExprIndex:
		ev, _ := syntax.AsIndexExpr(e)

		base := fb.resolveTypeAST(ev.X)
		if named := types.AsNamed(base); named != nil && (named.TArgs == nil && !ev.Index.IsNil()) {
			args := typeList{}
			_ = args
			if le, ok2 := syntax.AsListExpr(ev.Index); ok2 {
				for _, te := range le.ElemList {
					_ = te
					ta := fb.resolveTypeAST(te)
					_ = ta
					if ta == nil {
						return nil
					}
					args.add(ta)
				}
			} else {
				ta := fb.resolveTypeAST(ev.Index)
				_ = ta
				if ta == nil {
					return nil
				}
				args.add(ta)
			}
			if int32(len(args)) > 0 {
				declPkg := moxierun.Lit("")
				_ = declPkg
				if named.Obj != nil && named.Obj.Pkg != nil {
					declPkg = []byte(named.Obj.Pkg.Path)
				}
				callerPkg := moxierun.Lit("")
				_ = callerPkg
				if fb.fn != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil {
					callerPkg = []byte(fb.fn.Pkg.Pkg.Path)
				}
				tn := moxierun.Lit("")
				_ = tn
				if named.Obj != nil {
					tn = []byte(named.Obj.Name)
				}
				recordGen(moxierun.Lit("T"), declPkg, tn, moxierun.Lit(""), callerPkg, args, token.Pos{})
				inst := types.NewNamedFull(named.Obj, named.Under, named.Methods, named.TParams, args)
				_ = inst
				return inst.Type()
			}
		}
		return base
	case syntax.ExprParen:
		ev, _ := syntax.AsParenExpr(e)
		return fb.resolveTypeAST(ev.X)
	}
	return nil
}

func (fb *ssaFuncBuilder) resolveInterfaceTypeAST(e *syntax.InterfaceType) (t *types.TCInterface) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).resolveInterfaceTypeAST called on nil"))
	}
	var methods []*types.IfaceMethod
	_ = methods
	for _, f := range e.MethodList {
		_ = f
		if f.Name == nil {
			continue
		}
		ft, ok := syntax.AsFuncType(f.Type)
		_ = ft
		_ = ok
		if !ok {
			continue
		}
		sig := fb.resolveFuncTypeAST(ft)
		_ = sig
		if sig != nil {
			growIfaceMethods(&methods, types.NewTCIfaceMethod([]byte(f.Name.Value), sig))
		}
	}
	iface := types.NewTCInterface(methods, nil)
	_ = iface
	iface.Complete()
	return iface
}

func (fb *ssaFuncBuilder) resolveStructTypeAST(e *syntax.StructType) (t *types.TCStruct) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).resolveStructTypeAST called on nil"))
	}
	var fields []*types.TCVar
	_ = fields
	var tags [][]byte
	_ = tags
	for __moxie_i, f := range e.FieldList {
		_ = __moxie_i
		_ = f
		var i int32 = int32(__moxie_i)
		_ = i
		typ := fb.resolveTypeAST(f.Type)
		_ = typ
		if typ == nil {
			return nil
		}
		name := moxierun.Lit("")
		_ = name
		if f.Name != nil {
			name = []byte(f.Name.Value)
		} else {
			name = []byte(types.EmbeddedFieldName(f.Type))
			if int32(len(name)) == 0 {
				name = []byte(types.TypeBaseName(typ))
			}
		}
		growTCVars(&fields, types.NewTCField(fb.fn.Pkg.Pkg, name, typ, f.Name == nil))
		tag := moxierun.Lit("")
		_ = tag
		if i < int32(len(e.TagList)) && e.TagList[i] != nil {
			tag = []byte(types.TagText([]byte(e.TagList[i].Value)))
		}
		growStrings(&tags, tag)
	}
	return types.NewTCStruct(fields, tags)
}

func (fb *ssaFuncBuilder) resolveFuncTypeAST(ft *syntax.FuncType) (s *types.Signature) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).resolveFuncTypeAST called on nil"))
	}
	if ft == nil {
		return nil
	}
	var params varList
	_ = params
	for _, p := range ft.ParamList {
		_ = p
		typ := fb.resolveTypeAST(p.Type)
		_ = typ
		pname := moxierun.Lit("")
		_ = pname
		if p.Name != nil {
			pname = []byte(p.Name.Value)
		}
		params.add(types.NewTCVar(nil, pname, typ))
	}
	var results varList
	_ = results
	for _, r := range ft.ResultList {
		_ = r
		typ := fb.resolveTypeAST(r.Type)
		_ = typ
		rname := moxierun.Lit("")
		_ = rname
		if r.Name != nil {
			rname = []byte(r.Name.Value)
		}
		results.add(types.NewTCVar(nil, rname, typ))
	}
	var pTuple, rTuple *types.Tuple
	_ = pTuple
	_ = rTuple
	if int32(len(params)) > 0 {
		pTuple = types.NewTuple(params...)
	}
	if int32(len(results)) > 0 {
		rTuple = types.NewTuple(results...)
	}
	return types.NewSignature(nil, pTuple, rTuple, false)
}

func exportedFieldName(name []byte) (ok bool) {
	return int32(len(name)) > 0 && !(name[0] >= 'a' && name[0] <= 'z')
}

func (fb *ssaFuncBuilder) isForeignNamed(t types.Type) (ok bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).isForeignNamed called on nil"))
	}
	named := types.AsNamed(t)
	_ = named
	isN := named != nil
	_ = isN
	if !isN || named.Obj == nil || named.Obj.Pkg == nil {
		return false
	}

	cur := []byte(fb.srcPkgPath)
	_ = cur
	if int32(len(cur)) == 0 && fb.fn != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil {
		cur = []byte(fb.fn.Pkg.Pkg.Path)
	}
	if int32(len(cur)) == 0 {
		return false
	}
	return !moxierun.BytesEqual([]byte(named.Obj.Pkg.Path), []byte(cur))
}

func (fb *ssaFuncBuilder) fieldIndex(t types.Type, name []byte) (n int32) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).fieldIndex called on nil"))
	}
	if t == nil {
		return -1
	}
	if pt := types.AsPointer(types.SafeUnderlying(t)); pt != nil {
		t = pt.Base
	}
	if st := types.AsTCStruct(types.SafeUnderlying(t)); st != nil {
		for i := int32(0); i < st.NumFields(); i++ {
			if moxierun.BytesEqual([]byte(st.Field(i).Name), []byte(name)) {
				return i
			}
		}
	}
	return -1
}

func (fb *ssaFuncBuilder) findEmbeddedFieldPath(t types.Type, name []byte) (ss []int32) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).findEmbeddedFieldPath called on nil"))
	}
	if t == nil {
		return nil
	}
	if pt2 := types.AsPointer(types.SafeUnderlying(t)); pt2 != nil {
		t = pt2.Base
	}
	st := types.AsTCStruct(types.SafeUnderlying(t))
	_ = st
	ok := st != nil
	_ = ok
	if !ok {
		return nil
	}
	for i := int32(0); i < st.NumFields(); i++ {
		f := st.Field(i)
		_ = f
		if !f.Anonymous {
			continue
		}
		embedType := f.Typ
		_ = embedType
		if pt3 := types.AsPointer(types.SafeUnderlying(embedType)); pt3 != nil {
			embedType = pt3.Base
		}
		inner := fb.fieldIndex(embedType, []byte(name))
		_ = inner
		if inner >= 0 {
			return []int32{i, inner}
		}
		sub := fb.findEmbeddedFieldPath(embedType, []byte(name))
		_ = sub
		if int32(len(sub)) > 0 {
			return moxierun.ConcatSlice([]int32{i}, sub)
		}
	}
	return nil
}

func (fb *ssaFuncBuilder) fieldTypeAtPath(t types.Type, path []int32) (tv types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).fieldTypeAtPath called on nil"))
	}
	for i := int32(0); i < int32(int32(len(path))); i++ {
		t = fb.fieldType(t, path[i])
		if t == nil {
			return nil
		}
	}
	return t
}

func (fb *ssaFuncBuilder) fieldType(t types.Type, idx int32) (tv types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).fieldType called on nil"))
	}
	if t == nil {
		return nil
	}
	if pt := types.AsPointer(types.SafeUnderlying(t)); pt != nil {
		t = pt.Base
	}
	st := types.AsTCStruct(types.SafeUnderlying(t))
	_ = st
	isStruct := st != nil
	_ = isStruct
	if !isStruct || idx < 0 || idx >= st.NumFields() {
		return nil
	}
	ft := st.Field(idx).Typ
	_ = ft

	if gn := types.AsNamed(t); gn != nil && (int32(len(gn.TArgs)) > 0 && int32(len(namedTParams(gn))) > 0) {
		tparams := namedTParams(gn)
		_ = tparams
		merged := typeByStr{}
		_ = merged
		for msi := int32(0); msi < fb.typeSubst.idx.Slots(); msi++ {
			if mk, mrow, okM := fb.typeSubst.rowAt(msi); okM {
				merged.set([]byte(mk), fb.typeSubst.vals[mrow])
			}
		}
		var n int32 = int32(len(tparams))
		_ = n
		if int32(len(gn.TArgs)) < n {
			n = int32(len(gn.TArgs))
		}
		for i := int32(0); i < int32(n); i++ {
			merged.set([]byte(tparams[i].String()), gn.TArgs[i])
		}
		saved := fb.typeSubst
		_ = saved
		fb.typeSubst = merged
		out := fb.substTypeParams(ft)
		_ = out
		fb.typeSubst = saved
		return out
	}
	return fb.substTypeParams(ft)
}

func (fb *ssaFuncBuilder) substTypeParams(t types.Type) (tv types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).substTypeParams called on nil"))
	}
	if t == nil || fb.typeSubst.len() == 0 {
		return t
	}
	sub := tabFromTable(&fb.typeSubst)
	_ = sub
	return substTypeIn(t, &sub)
}

func substTypeIn(t types.Type, sub *typeStrTab) (tv types.Type) {
	if t == nil || sub == nil {
		return t
	}
	if tt := types.AsTypeParam(t); tt != nil {
		if r, ok := sub.get([]byte(tt.String())); ok {
			return r
		}
	}
	if tt := types.AsPointer(t); tt != nil {
		e := substTypeIn(tt.Base, sub)
		_ = e
		if e != tt.Base {
			return func() types.Type {
				__moxie_recv := types.NewPointer(e)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	}
	if tt := types.AsSlice(t); tt != nil {
		e := substTypeIn(tt.Elem, sub)
		_ = e
		if e != tt.Elem {
			return func() types.Type {
				__moxie_recv := types.NewSlice(e)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	}
	if tt := types.AsArray(t); tt != nil {
		e := substTypeIn(tt.Elem, sub)
		_ = e
		if e != tt.Elem {
			return func() types.Type {
				__moxie_recv := types.NewArray(e, tt.Len)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	}
	if tt := types.AsTCMap(t); tt != nil {
		k := substTypeIn(tt.Key, sub)
		_ = k
		v := substTypeIn(tt.Elem, sub)
		_ = v
		if k != tt.Key || v != tt.Elem {
			return func() types.Type {
				__moxie_recv := types.NewTCMap(k, v)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	}
	if tt := types.AsTCChan(t); tt != nil {
		e := substTypeIn(tt.Elem, sub)
		_ = e
		if e != tt.Elem {
			return func() types.Type {
				__moxie_recv := types.NewTCChan(tt.Dir, e)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	}
	if tt := types.AsTCStruct(t); tt != nil {
		changed := false
		_ = changed
		var fields []*types.TCVar
		_ = fields
		for i := int32(0); i < tt.NumFields(); i++ {
			f := tt.Field(i)
			_ = f
			nt := substTypeIn(f.Typ, sub)
			_ = nt
			if nt != f.Typ {
				changed = true
			}
			growTCVars(&fields, types.NewTCField(f.Pkg, []byte(f.Name), nt, f.Anonymous))
		}
		if changed {
			return func() types.Type {
				__moxie_recv := types.NewTCStruct(fields, tt.Tags)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	}
	if tt := types.AsNamed(t); tt != nil {
		tparams := namedTParams(tt)
		_ = tparams
		if int32(len(tparams)) == 0 {
			return t
		}
		inner := typeByStr{}
		_ = inner
		changed := false
		_ = changed
		if int32(len(tt.TArgs)) > 0 {
			var n int32 = int32(len(tparams))
			_ = n
			if int32(len(tt.TArgs)) < n {
				n = int32(len(tt.TArgs))
			}
			for i := int32(0); i < int32(n); i++ {
				a := substTypeIn(tt.TArgs[i], sub)
				_ = a
				if a != tt.TArgs[i] {
					changed = true
				}
				inner.set([]byte(tparams[i].String()), a)
			}
		} else {

			for i := int32(0); i < int32(int32(len(tparams))); i++ {
				if r, ok := sub.get([]byte(tparams[i].String())); ok {
					inner.set([]byte(tparams[i].String()), r)
					changed = true
				}
			}
		}
		if !changed {
			return t
		}

		args := typeList{}
		_ = args
		for i := int32(0); i < int32(int32(len(tt.TParams))); i++ {
			if r, ok := inner.get([]byte(tt.TParams[i].String())); ok {
				args.add(r)
			} else {
				args.add(tt.TParams[i].Type())
			}
		}
		return func() types.Type {
			__moxie_recv := types.NewNamedFull(tt.Obj, tt.Under, tt.Methods, tt.TParams, args)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if tt := types.AsSignature(t); tt != nil {
		changed := false
		_ = changed
		var params varList
		_ = params
		if tt.Params != nil {
			for i := int32(0); i < tt.Params.Len(); i++ {
				p := tt.Params.At(i)
				_ = p
				nt := substTypeIn(p.Typ, sub)
				_ = nt
				if nt != p.Typ {
					changed = true
					params.add(types.NewTCVar(nil, []byte(p.Name), nt))
				} else {
					params.add(p)
				}
			}
		}
		var results varList
		_ = results
		if tt.Results != nil {
			for i := int32(0); i < tt.Results.Len(); i++ {
				r := tt.Results.At(i)
				_ = r
				nt := substTypeIn(r.Typ, sub)
				_ = nt
				if nt != r.Typ {
					changed = true
					results.add(types.NewTCVar(nil, []byte(r.Name), nt))
				} else {
					results.add(r)
				}
			}
		}
		if changed {
			var pT *types.Tuple
			_ = pT
			if int32(len(params)) > 0 {
				pT = types.NewTuple(params...)
			}
			var rT *types.Tuple
			_ = rT
			if int32(len(results)) > 0 {
				rT = types.NewTuple(results...)
			}
			return func() types.Type {
				__moxie_recv := types.NewSignature(nil, pT, rT, tt.Variadic)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	}
	return t
}

func ssaExtractConst(v SSAValue) (s *SSAConst) {
	if c := (*SSAConst)(asSSAConst(v)); c != nil {
		return c
	}
	if conv := (*SSAConvert)(asSSAConvert(v)); conv != nil {
		if c := (*SSAConst)(asSSAConst(conv.X)); c != nil {
			return &SSAConst{kind: ValKindConst, typ: func() types.Type {
				__moxie_recv := (ssaMake(unsafe.Pointer(conv)))
				_ = __moxie_recv
				return __moxie_recv.SSAType()
			}(), val: c.val}
		}
	}
	return nil
}

func constValType(cv types.ConstVal) (t types.Type) {
	switch types.ConstKindOf(cv) {
	case types.ConstIntKind:
		return types.Typ[types.UntypedInt].Type()
	case types.ConstFloatKind:
		return types.Typ[types.UntypedFloat].Type()
	case types.ConstStrKind:
		return types.Typ[types.UntypedString].Type()
	case types.ConstBoolKind:
		return types.Typ[types.UntypedBool].Type()
	}
	return nil
}

func ssaExprNames(e syntax.Expr) (ns []*syntax.Name) {
	if e.IsNil() {
		return nil
	}
	if n, ok := syntax.AsName(e); ok {
		return []*syntax.Name{n}
	}
	if l, ok := syntax.AsListExpr(e); ok {
		var names nameList
		_ = names
		names = make([]*syntax.Name, 0, int32(len(l.ElemList)))
		for _, el := range l.ElemList {
			_ = el
			if n2, ok50 := syntax.AsName(el); ok50 {
				names.add(n2)
			}
		}
		return names
	}
	return nil
}

func localizeConstVal(val types.ConstVal, typ types.Type) (c types.ConstVal) {
	if val == nil {
		return nil
	}

	if typ != nil {
		return types.ConvertConstLocal(val, typ)
	}
	return val
}

func mangleGenericName(plainName []byte, typeArgs []types.Type) (s []byte) {

	if int32(len(typeArgs)) == 0 && runtime.SysMapTraceOn() {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("mangle-empty "), []byte(plainName), moxierun.Lit("\n")}))
	}
	s = moxierun.Concat([]byte(plainName), moxierun.Lit("__"))
	for __moxie_i, t := range typeArgs {
		_ = __moxie_i
		_ = t
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit("_"))
		}
		if t == nil {
			s = moxierun.Concat([]byte(s), moxierun.Lit("nil"))
		} else {
			ts := []byte(types.TypeString(t))
			_ = ts

			if nt := types.AsNamed(t); nt != nil && (nt.Obj != nil) {
				ts = moxierun.Concat([]byte(ts), []byte(localTypeTagOf(nt.Obj)))
			}
			for j := int32(0); j < int32(len(ts)); j++ {
				c := ts[j]
				_ = c
				if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
					s = moxierun.Concat([]byte(s), []byte([]byte{c}))
				} else if c == '.' {
					s = moxierun.Concat([]byte(s), moxierun.Lit("."))
				} else {
					s = moxierun.Concat([]byte(s), moxierun.Lit("_"))
				}
			}
		}
	}
	return []byte(s)
}

func resolveTypeExprWithSubst(e syntax.Expr, typeSubst typeByStr, pkgScope *types.Scope) (t types.Type) {
	if e.IsNil() {
		return nil
	}
	switch e.KindOf() {
	case syntax.ExprName:
		ev, _ := syntax.AsName(e)
		if t5, ok51 := typeSubst.get([]byte(ev.Value)); ok51 {
			return t5
		}
		_, obj := types.Universe.LookupParent([]byte(ev.Value))
		if obj != nil {
			if tn := types.AsTypeName(obj); tn != nil {
				return tn.Typ
			}
		}
		if pkgScope != nil {
			tobj := pkgScope.Lookup([]byte(ev.Value))
			_ = tobj
			if tobj != nil {
				if tn := types.AsTypeName(tobj); tn != nil {
					return tn.Typ
				}
			}
		}
		if cctx.universe.Registry != nil {
			for rsi := int32(0); rsi < cctx.universe.Registry.Rows(); rsi++ {
				if cctx.universe.Registry.DeadAt(rsi) {
					continue
				}
				pkg := cctx.universe.Registry.RowAt(rsi)
				_ = pkg
				if pkg == nil || pkg.Scope == nil {
					continue
				}
				tobj := pkg.Scope.Lookup([]byte(ev.Value))
				_ = tobj
				if tobj != nil {
					if tn := types.AsTypeName(tobj); tn != nil {
						return tn.Typ
					}
				}
			}
		}
		return nil
	case syntax.ExprDots:
		ev, _ := syntax.AsDotsType(e)
		elem := resolveTypeExprWithSubst(ev.Elem, typeSubst, pkgScope)
		if elem != nil {
			if b := types.AsBasic(elem); b != nil && (b.Kind == types.Uint8) {
				return types.Typ[types.TCString].Type()
			}
			return func() types.Type {
				__moxie_recv := types.NewSlice(elem)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}

		addCompileError(moxierun.Concat(moxierun.Lit("undefined: "), []byte(typeExprName(ev.Elem))))
		return nil
	case syntax.ExprSliceType:
		ev, _ := syntax.AsSliceType(e)
		elem := resolveTypeExprWithSubst(ev.Elem, typeSubst, pkgScope)
		if elem != nil {
			if b := types.AsBasic(elem); b != nil && (b.Kind == types.Uint8) {
				return types.Typ[types.TCString].Type()
			}
			return func() types.Type {
				__moxie_recv := types.NewSlice(elem)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprArrayType:
		ev, _ := syntax.AsArrayType(e)
		if arrayTypeRemoved([]byte(cctx.curPkgPath), ev.Pos()) {
			return nil
		}
		elem := resolveTypeExprWithSubst(ev.Elem, typeSubst, pkgScope)
		if elem != nil {
			n := int64(-1)
			_ = n
			if lit, ok := syntax.AsBasicLit(ev.Len); ok {
				n = ssaParseInt64([]byte(lit.Value))
			} else if !ev.Len.IsNil() && pkgScope != nil {
				cv := tcEvalConstExpr(ev.Len, pkgScope, -1)
				_ = cv
				if ci3 := types.AsConstInt(cv); ci3 != nil {
					n = ci3.V
				}
			}
			return func() types.Type {
				__moxie_recv := types.NewArray(elem, n)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprOperation:
		ev, _ := syntax.AsOperation(e)
		if ev.Y.IsNil() && ev.Op == token.Mul {
			base := resolveTypeExprWithSubst(ev.X, typeSubst, pkgScope)
			_ = base
			if base != nil {
				return func() types.Type {
					__moxie_recv := types.NewPointer(base)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
			}
		}
	case syntax.ExprMapType:
		ev, _ := syntax.AsMapType(e)
		key := resolveTypeExprWithSubst(ev.Key, typeSubst, pkgScope)
		val := resolveTypeExprWithSubst(ev.Value, typeSubst, pkgScope)
		if key != nil && val != nil {
			return func() types.Type {
				__moxie_recv := types.NewTCMap(key, val)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprChanType:
		ev, _ := syntax.AsChanType(e)
		elem := resolveTypeExprWithSubst(ev.Elem, typeSubst, pkgScope)
		if elem != nil {
			dir := types.TCSendRecv
			_ = dir
			if ev.Dir == syntax.SendOnly {
				dir = types.TCSendOnly
			} else if ev.Dir == syntax.RecvOnly {
				dir = types.TCRecvOnly
			}
			return func() types.Type {
				__moxie_recv := types.NewTCChan(dir, elem)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprInterfaceType:
		ev, _ := syntax.AsInterfaceType(e)
		return func() types.Type {
			__moxie_recv := resolveInterfaceFromAST(ev)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	case syntax.ExprFuncType:
		ev, _ := syntax.AsFuncType(e)
		return func() types.Type {
			__moxie_recv := resolveSignatureWithSubst(ev, typeSubst, pkgScope)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	case syntax.ExprIndex:
		ev, _ := syntax.AsIndexExpr(e)

		base := resolveTypeExprWithSubst(ev.X, typeSubst, pkgScope)
		args := resolveTypeArgsExpr(ev.Index, typeSubst, pkgScope)
		if named := types.AsNamed(base); named != nil && (named.TArgs == nil && int32(len(args)) > 0) {
			declPkg := moxierun.Lit("")
			_ = declPkg
			if named.Obj != nil && named.Obj.Pkg != nil {
				declPkg = []byte(named.Obj.Pkg.Path)
			}
			callerPkg := moxierun.Lit("")
			_ = callerPkg
			tn := moxierun.Lit("")
			_ = tn
			if named.Obj != nil {
				tn = []byte(named.Obj.Name)
			}
			recordGen(moxierun.Lit("T"), declPkg, tn, moxierun.Lit(""), callerPkg, args, token.Pos{})
			inst := types.NewNamedFull(named.Obj, named.Under, named.Methods, named.TParams, args)
			_ = inst
			return inst.Type()
		}
		return base
	case syntax.ExprSelector:
		ev, _ := syntax.AsSelectorExpr(e)
		if pkgName, ok := syntax.AsName(ev.X); ok {
			for _, im := range cctx.sigDeclPkgImports {
				_ = im
				if im != nil && moxierun.BytesEqual([]byte(im.Name), []byte(pkgName.Value)) && im.Scope != nil {
					if tn := types.AsTypeName(im.Scope.Lookup([]byte(ev.Sel.Value))); tn != nil {
						return tn.Typ
					}
				}
			}

			if pkgScope != nil {
				if pn := types.AsPkgName(pkgScope.Lookup([]byte(pkgName.Value))); pn != nil && (pn != nil && pn != nil && pn.Imported != nil && pn.Imported.Scope != nil) {
					if tn := types.AsTypeName(pn.Imported.Scope.Lookup([]byte(ev.Sel.Value))); tn != nil && (tn != nil && tn != nil) {
						return tn.Typ
					}
				}
			}

			if imp := cctx.universe.LookupByName([]byte(pkgName.Value)); imp != nil && imp.Scope != nil {
				if tn := types.AsTypeName(imp.Scope.Lookup([]byte(ev.Sel.Value))); tn != nil && (tn != nil && tn != nil) {
					addCompileError(moxierun.Concat(moxierun.Lit("undefined: "), []byte(pkgName.Value)))
				}
			}
		}
	}
	return nil
}

func resolveTypeArgsExpr(indexExpr syntax.Expr, typeSubst typeByStr, pkgScope *types.Scope) (ts []types.Type) {
	if indexExpr.IsNil() {
		return nil
	}
	if le, ok := syntax.AsListExpr(indexExpr); ok {
		for _, te := range le.ElemList {
			_ = te
			growTypes(&ts, resolveTypeExprWithSubst(te, typeSubst, pkgScope))
		}
	} else {
		growTypes(&ts, resolveTypeExprWithSubst(indexExpr, typeSubst, pkgScope))
	}
	return ts
}

func resolveSignatureWithSubst(ft *syntax.FuncType, typeSubst typeByStr, pkgScope *types.Scope) (s *types.Signature) {
	if ft == nil {
		return nil
	}
	var params varList
	_ = params
	variadic := false
	_ = variadic
	for _, p := range ft.ParamList {
		_ = p
		typ := resolveTypeExprWithSubst(p.Type, typeSubst, pkgScope)
		_ = typ
		name := moxierun.Lit("")
		_ = name
		if p.Name != nil {
			name = []byte(p.Name.Value)
		}
		params.add(types.NewTCVar(nil, name, typ))
	}
	if int32(len(ft.ParamList)) > 0 {
		last := ft.ParamList[int32(len(ft.ParamList))-1]
		_ = last
		if _, ok := syntax.AsDotsType(last.Type); ok {
			variadic = true
		}
	}
	var results varList
	_ = results
	for _, r := range ft.ResultList {
		_ = r
		typ := resolveTypeExprWithSubst(r.Type, typeSubst, pkgScope)
		_ = typ
		name := moxierun.Lit("")
		_ = name
		if r.Name != nil {
			name = []byte(r.Name.Value)
		}
		if typ == nil && r.Name != nil {
			if _, ok := syntax.AsName(r.Type); ok {
			}
		}
		results.add(types.NewTCVar(nil, name, typ))
	}
	var paramTuple *types.Tuple
	_ = paramTuple
	if int32(len(params)) > 0 {
		paramTuple = types.NewTuple(params...)
	}
	var resultTuple *types.Tuple
	_ = resultTuple
	if int32(len(results)) > 0 {
		resultTuple = types.NewTuple(results...)
	}
	return types.NewSignature(nil, paramTuple, resultTuple, variadic)
}

func matchTypeParam(paramType syntax.Expr, argType types.Type, tparams []*syntax.Field, typeMap *typeByStr) {
	if paramType.IsNil() || argType == nil {
		return
	}
	switch paramType.KindOf() {
	case syntax.ExprName:
		pt, _ := syntax.AsName(paramType)
		for _, tp := range tparams {
			_ = tp
			if tp.Name != nil && moxierun.BytesEqual([]byte(tp.Name.Value), []byte(pt.Value)) {
				typeMap.set([]byte(pt.Value), argType)
				return
			}
		}
	case syntax.ExprDots:
		pt, _ := syntax.AsDotsType(paramType)
		matchTypeParam(pt.Elem, argType, tparams, typeMap)
	case syntax.ExprOperation:
		pt, _ := syntax.AsOperation(paramType)

		if pt.Y.IsNil() && pt.Op == token.Mul {
			if p := types.AsPointer(types.SafeUnderlying(argType)); p != nil {
				matchTypeParam(pt.X, p.Base, tparams, typeMap)
			}
		}
	case syntax.ExprSliceType:
		pt, _ := syntax.AsSliceType(paramType)
		u := types.SafeUnderlying(argType)

		if b := types.AsBasic(u); b != nil && (b.Kind == types.TCString) {
			u = func() types.Type {
				__moxie_recv := types.NewSlice(types.Typ[types.Uint8].Type())
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
		if sl := types.AsSlice(u); sl != nil {
			matchTypeParam(pt.Elem, sl.Elem, tparams, typeMap)
		}
	case syntax.ExprFuncType:
		pt, _ := syntax.AsFuncType(paramType)
		sig := types.AsSignature(types.SafeUnderlying(argType))
		ok := sig != nil
		if !ok {
			return
		}
		for __moxie_i, p := range pt.ParamList {
			_ = __moxie_i
			_ = p
			var i int32 = int32(__moxie_i)
			_ = i
			if sig.Params != nil && i < int32(sig.Params.Len()) {
				matchTypeParam(p.Type, sig.Params.At(int32(i)).Typ, tparams, typeMap)
			}
		}
		for __moxie_i, r := range pt.ResultList {
			_ = __moxie_i
			_ = r
			var i int32 = int32(__moxie_i)
			_ = i
			if sig.Results != nil && i < int32(sig.Results.Len()) {
				matchTypeParam(r.Type, sig.Results.At(int32(i)).Typ, tparams, typeMap)
			}
		}
	case syntax.ExprMapType:

		pt, _ := syntax.AsMapType(paramType)
		if m := types.AsTCMap(types.SafeUnderlying(argType)); m != nil {
			matchTypeParam(pt.Key, m.Key, tparams, typeMap)
			matchTypeParam(pt.Value, m.Elem, tparams, typeMap)
		}
	case syntax.ExprChanType:

		pt, _ := syntax.AsChanType(paramType)
		if c := types.AsTCChan(types.SafeUnderlying(argType)); c != nil {
			matchTypeParam(pt.Elem, c.Elem, tparams, typeMap)
		}
	case syntax.ExprIndex:
		pt, _ := syntax.AsIndexExpr(paramType)

		argNamed := types.AsNamed(argType)
		ok := argNamed != nil
		if !ok {
			if p := types.AsPointer(types.SafeUnderlying(argType)); p != nil {
				argNamed = types.AsNamed(p.Base)
				ok = argNamed != nil
			}
		}
		if ok && argNamed.TArgs != nil {
			if le, ok2 := syntax.AsListExpr(pt.Index); ok2 {
				for __moxie_i, te := range le.ElemList {
					_ = __moxie_i
					_ = te
					var i int32 = int32(__moxie_i)
					_ = i
					if i < int32(int32(len(argNamed.TArgs))) {
						matchTypeParam(te, argNamed.TArgs[i], tparams, typeMap)
					}
				}
			} else if int32(int32(len(argNamed.TArgs))) == 1 {
				matchTypeParam(pt.Index, argNamed.TArgs[0], tparams, typeMap)
			}
		}
	}
}

func inferFromConstraints(tparams []*syntax.Field, typeMap *typeByStr) {
	for _, tp := range tparams {
		_ = tp
		if tp.Name == nil || tp.Type.IsNil() {
			continue
		}
		knownType, ok := typeMap.get([]byte(tp.Name.Value))
		_ = knownType
		_ = ok
		if !ok {
			continue
		}
		extractConstraintTypeParams(tp.Type, knownType, tparams, typeMap)
	}
}

func extractConstraintTypeParams(constraint syntax.Expr, concreteType types.Type, tparams []*syntax.Field, typeMap *typeByStr) {
	if constraint.IsNil() || concreteType == nil {
		return
	}
	switch constraint.KindOf() {
	case syntax.ExprOperation:
		c, _ := syntax.AsOperation(constraint)
		if c.Op == token.Tilde && c.Y.IsNil() {
			extractConstraintTypeParams(c.X, concreteType, tparams, typeMap)
		}
	case syntax.ExprSliceType:
		c, _ := syntax.AsSliceType(constraint)

		ct := concreteType
		u := types.SafeUnderlying(ct)
		if b := types.AsBasic(u); b != nil && (b.Kind == types.TCString) {
			ct = func() types.Type {
				__moxie_recv := types.NewSlice(types.Typ[types.Uint8].Type())
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
			u = ct
		}
		if sl := types.AsSlice(u); sl != nil {
			if name, ok2 := syntax.AsName(c.Elem); ok2 {
				for _, tp := range tparams {
					_ = tp
					if tp.Name != nil && moxierun.BytesEqual([]byte(tp.Name.Value), []byte(name.Value)) {
						if _, already := typeMap.get([]byte(name.Value)); !already {
							typeMap.set([]byte(name.Value), sl.Elem)
						}
					}
				}
			}
		}
	case syntax.ExprMapType:
		c, _ := syntax.AsMapType(constraint)

		if m := types.AsTCMap(types.SafeUnderlying(concreteType)); m != nil {
			if name, ok2 := syntax.AsName(c.Key); ok2 {
				for _, tp := range tparams {
					_ = tp
					if tp.Name != nil && moxierun.BytesEqual([]byte(tp.Name.Value), []byte(name.Value)) {
						if _, already := typeMap.get([]byte(name.Value)); !already {
							typeMap.set([]byte(name.Value), m.Key)
						}
					}
				}
			}
			if name, ok2 := syntax.AsName(c.Value); ok2 {
				for _, tp := range tparams {
					_ = tp
					if tp.Name != nil && moxierun.BytesEqual([]byte(tp.Name.Value), []byte(name.Value)) {
						if _, already := typeMap.get([]byte(name.Value)); !already {
							typeMap.set([]byte(name.Value), m.Elem)
						}
					}
				}
			}
		}
	}
}

func inferTypeArgsFromFunc(fd *syntax.FuncDecl, args []SSAValue) (ts []types.Type) {
	typeMap := typeByStr{}
	_ = typeMap
	if fd.Type != nil {
		for __moxie_i, param := range fd.Type.ParamList {
			_ = __moxie_i
			_ = param
			var i int32 = int32(__moxie_i)
			_ = i
			if i >= int32(len(args)) || ssaIsNil(args[i]) || (args[i]).SSAType() == nil {
				continue
			}
			matchTypeParam(param.Type, (args[i]).SSAType(), fd.TParamList, &typeMap)
		}
	}
	inferFromConstraints(fd.TParamList, &typeMap)
	var result typeList
	_ = result
	for _, tp := range fd.TParamList {
		_ = tp
		if tp.Name != nil {
			if tv, okTV := typeMap.get([]byte(tp.Name.Value)); okTV {
				result.add(tv)
			}
		}
	}
	return result
}

func (fb *ssaFuncBuilder) inferTypeArgsFromArgASTs(fd *syntax.FuncDecl, argList []syntax.Expr, typeArgs []types.Type) (ts []types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).inferTypeArgsFromArgASTs called on nil"))
	}

	anyNil := int32(len(typeArgs)) != int32(len(fd.TParamList))
	_ = anyNil
	for _, ta := range typeArgs {
		_ = ta
		if ta == nil {
			anyNil = true
		}
	}
	if !anyNil {
		return typeArgs
	}
	typeMap := typeByStr{}
	_ = typeMap
	for __moxie_i, tp := range fd.TParamList {
		_ = __moxie_i
		_ = tp
		var i int32 = int32(__moxie_i)
		_ = i
		if tp.Name != nil && i < int32(len(typeArgs)) && typeArgs[i] != nil {
			typeMap.set([]byte(tp.Name.Value), typeArgs[i])
		}
	}
	if fd.Type != nil {
		for __moxie_i, param := range fd.Type.ParamList {
			_ = __moxie_i
			_ = param
			var i int32 = int32(__moxie_i)
			_ = i
			if i >= int32(len(argList)) {
				break
			}
			argAST, argSubst, argScope := fb.declaredTypeAST(argList[i])
			_ = argAST
			_ = argSubst
			_ = argScope
			if argAST.IsNil() {
				continue
			}
			fb.unifyParamAST(param.Type, argAST, fd.TParamList, &typeMap, argSubst, argScope)
		}
	}
	inferFromConstraints(fd.TParamList, &typeMap)
	var result typeList
	_ = result
	for _, tp := range fd.TParamList {
		_ = tp
		if tp.Name != nil {
			if tv, okTV := typeMap.get([]byte(tp.Name.Value)); okTV {
				result.add(tv)
			}
		}
	}
	return result
}

func (fb *ssaFuncBuilder) declaredTypeAST(arg syntax.Expr) (e syntax.Expr, m typeByStr, sc *types.Scope) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).declaredTypeAST called on nil"))
	}
	switch arg.KindOf() {
	case syntax.ExprCall:
		a, _ := syntax.AsCallExpr(arg)
		path := moxierun.Lit("")
		fname := moxierun.Lit("")
		switch a.Fun.KindOf() {
		case syntax.ExprSelector:
			fun, _ := syntax.AsSelectorExpr(a.Fun)
			if pkgName, ok53 := syntax.AsName(fun.X); ok53 {
				if pn := types.AsPkgName(fb.lookupObject([]byte(pkgName.Value))); pn != nil && (pn != nil && pn.Imported != nil) {
					path = []byte(pn.Imported.Path)
					fname = []byte(fun.Sel.Value)
				}
			}
		case syntax.ExprName:
			fun, _ := syntax.AsName(a.Fun)
			path = []byte(fb.fn.Pkg.Pkg.Path)
			fname = []byte(fun.Value)
			if fb.srcScope != nil {
				for si := int32(0); si < cctx.genericPkgScopes.idx.Slots(); si++ {
					gPkg, grow, okK := cctx.genericPkgScopes.rowAt(si)
					_ = gPkg
					_ = grow
					_ = okK
					if !okK {
						continue
					}
					if cctx.genericPkgScopes.vals[grow] == fb.srcScope {
						path = []byte(gPkg)
						break
					}
				}
			}
		}
		if int32(len(fname)) == 0 {
			return syntax.Expr{}, moxierun.Clone(typeByStr{}), nil
		}
		callee := cctx.genericPkgLocalDecls.get(moxierun.ConcatN([][]byte{[]byte(path), moxierun.Lit("."), []byte(fname)}))
		if callee == nil {
			return syntax.Expr{}, moxierun.Clone(typeByStr{}), nil
		}
		if callee.Type == nil || int32(len(callee.Type.ResultList)) != 1 {
			return syntax.Expr{}, moxierun.Clone(typeByStr{}), nil
		}
		scope := cctx.genericPkgScopes.get(path)
		return callee.Type.ResultList[0].Type, moxierun.Clone(typeByStr{}), scope
	case syntax.ExprName:
		a, _ := syntax.AsName(arg)

		for cur := fb; cur != nil; cur = cur.parent {
			if cur.decl == nil || cur.decl.Type == nil {
				continue
			}
			for _, p := range cur.decl.Type.ParamList {
				_ = p
				if p.Name != nil && moxierun.BytesEqual([]byte(p.Name.Value), []byte(a.Value)) {
					return p.Type, moxierun.Clone(cur.typeSubst), cur.srcScope
				}
			}
		}
	}
	return syntax.Expr{}, moxierun.Clone(typeByStr{}), nil
}

func (fb *ssaFuncBuilder) unifyParamAST(paramAST syntax.Expr, argAST syntax.Expr, tparams []*syntax.Field, typeMap *typeByStr, argSubst typeByStr, argScope *types.Scope) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).unifyParamAST called on nil"))
	}
	if paramAST.IsNil() || argAST.IsNil() {
		return
	}
	switch paramAST.KindOf() {
	case syntax.ExprName:
		pt, _ := syntax.AsName(paramAST)
		for _, tp := range tparams {
			_ = tp
			if tp.Name != nil && moxierun.BytesEqual([]byte(tp.Name.Value), []byte(pt.Value)) {
				if _, already := typeMap.get([]byte(pt.Value)); already {
					return
				}
				t := resolveTypeExprWithSubst(argAST, argSubst, argScope)
				_ = t
				if t != nil {
					typeMap.set([]byte(pt.Value), t)
				}
				return
			}
		}
	case syntax.ExprOperation:
		pt, _ := syntax.AsOperation(paramAST)
		if pt.Y.IsNil() && pt.Op == token.Mul {
			if at, ok := syntax.AsOperation(argAST); ok && at.Y.IsNil() && at.Op == token.Mul {
				fb.unifyParamAST(pt.X, at.X, tparams, typeMap, argSubst, argScope)
			}
		}
	case syntax.ExprIndex:
		pt, _ := syntax.AsIndexExpr(paramAST)
		if at, ok := syntax.AsIndexExpr(argAST); ok {
			fb.unifyParamAST(pt.Index, at.Index, tparams, typeMap, argSubst, argScope)
		}
	case syntax.ExprList:
		pt, _ := syntax.AsListExpr(paramAST)
		if at, ok := syntax.AsListExpr(argAST); ok {
			for __moxie_i, el := range pt.ElemList {
				_ = __moxie_i
				_ = el
				var i int32 = int32(__moxie_i)
				_ = i
				if i < int32(len(at.ElemList)) {
					fb.unifyParamAST(el, at.ElemList[i], tparams, typeMap, argSubst, argScope)
				}
			}
		}
	case syntax.ExprSliceType:
		pt, _ := syntax.AsSliceType(paramAST)
		if at, ok := syntax.AsSliceType(argAST); ok {
			fb.unifyParamAST(pt.Elem, at.Elem, tparams, typeMap, argSubst, argScope)
		}
	case syntax.ExprDots:
		pt, _ := syntax.AsDotsType(paramAST)
		fb.unifyParamAST(pt.Elem, argAST, tparams, typeMap, argSubst, argScope)
	}
}

func (fb *ssaFuncBuilder) monomorphizeAndCall(fd *syntax.FuncDecl, plainName []byte, typeArgs []types.Type, args []SSAValue, targetPkg *SSAPackage, srcPkgPath []byte, hasDots bool, site token.Pos) (s SSAValue, handled bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).monomorphizeAndCall called on nil"))
	}
	for _, ta := range typeArgs {
		_ = ta
		if ta == nil {
			return SSAValue{}, false
		}
	}
	callerPkg := moxierun.Lit("")
	_ = callerPkg
	if fb.fn != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil {
		callerPkg = []byte(fb.fn.Pkg.Pkg.Path)
	}
	recordGen(moxierun.Lit("F"), []byte(srcPkgPath), []byte(plainName), moxierun.Lit(""), callerPkg, typeArgs, site)

	saveDurable := durableBegin()
	_ = saveDurable

	typeArgs = durableTypeArgs(typeArgs)
	mangledName := []byte(mangleGenericName([]byte(plainName), typeArgs))
	_ = mangledName
	if int32(len(srcPkgPath)) != 0 {

		pfx := moxierun.Lit("")
		_ = pfx
		for j := int32(0); j < int32(len(srcPkgPath)); j++ {
			c := srcPkgPath[j]
			_ = c
			if c == '/' {
				pfx = moxierun.Concat([]byte(pfx), moxierun.Lit("_"))
			} else {
				pfx = moxierun.Concat([]byte(pfx), []byte([]byte{c}))
			}
		}
		mangledName = moxierun.ConcatN([][]byte{[]byte(pfx), moxierun.Lit("."), []byte(mangledName)})
	}
	if fn5 := (*SSAFunction)(targetPkg.Members.funcOf([]byte(mangledName))); fn5 != nil {
		durableEnd(saveDurable)
		return fb.emitCallToSSAFunc(fn5, args, hasDots), true
	}
	typeSubst := typeByStr{}
	_ = typeSubst
	for __moxie_i, tp := range fd.TParamList {
		_ = __moxie_i
		_ = tp
		var i int32 = int32(__moxie_i)
		_ = i
		if tp.Name != nil && i < int32(len(typeArgs)) && typeArgs[i] != nil {
			typeSubst.set([]byte(tp.Name.Value), typeArgs[i])
		}
	}
	var srcScope *types.Scope
	_ = srcScope

	if fb.fn != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil && moxierun.BytesEqual([]byte(srcPkgPath), []byte(fb.fn.Pkg.Pkg.Path)) {
		srcScope = fb.fn.Pkg.Pkg.Scope
	}
	if srcScope == nil {
		srcScope = cctx.genericPkgScopes.get([]byte(srcPkgPath))
	}
	savedImports2 := cctx.sigDeclPkgImports
	_ = savedImports2

	if declImports := fb.declPkgImports([]byte(srcPkgPath)); declImports != nil {
		cctx.sigDeclPkgImports = declImports
	}

	sig := resolveSignatureWithSubst(fd.Type, typeSubst, srcScope)
	_ = sig
	if sig == nil {
		durableEnd(saveDurable)
		cctx.sigDeclPkgImports = savedImports2
		return SSAValue{}, false
	}
	fn := &SSAFunction{kind: ValKindFunc, name: []byte(mangledName), Signature: bindSignature(sig), Pkg: targetPkg, Prog: fb.fn.Prog}
	_ = fn
	targetPkg.SetMember([]byte(mangledName), newMemberFunc(fn))
	durableEnd(saveDurable)
	subFb := newSSAFuncBuilder(fn)
	_ = subFb
	subFb.typeSubst = typeSubst
	subFb.srcScope = srcScope
	subFb.srcPkgPath = []byte(srcPkgPath)

	if fd != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil && moxierun.BytesEqual([]byte(srcPkgPath), []byte(fb.fn.Pkg.Pkg.Path)) && fb.fn.Pkg.b != nil {
		subFb.fileScope = fb.fn.Pkg.b.declScope(syntax.NewDecl(unsafe.Pointer(fd), syntax.DeclFunc))
	} else if int32(len(cctx.sigDeclPkgImports)) > 0 {

		declImports := types.NewScope(nil)
		_ = declImports
		for _, imp := range cctx.sigDeclPkgImports {
			_ = imp
			if imp == nil || int32(len(imp.Name)) == 0 {
				continue
			}
			declImports.Insert(func() types.Object {
				__moxie_recv := types.NewPkgName(nil, []byte(imp.Name), imp)
				_ = __moxie_recv
				return __moxie_recv.Object()
			}())
		}
		subFb.fileScope = declImports
	}

	subFb.buildBody(fd)
	cctx.sigDeclPkgImports = savedImports2
	return fb.emitCallToSSAFunc(fn, args, hasDots), true
}

func (fb *ssaFuncBuilder) declPkgImports(srcPkgPath []byte) (out []*types.TCPackage) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).declPkgImports called on nil"))
	}
	if fb.fn != nil && fb.fn.Pkg != nil && fb.fn.Pkg.Pkg != nil && moxierun.BytesEqual([]byte(fb.fn.Pkg.Pkg.Path), []byte(srcPkgPath)) {
		return fb.fn.Pkg.Pkg.Imports
	}
	decl := cctx.universe.Registry.Get([]byte(srcPkgPath))
	_ = decl
	if decl == nil {
		return nil
	}
	for _, p := range cctx.universe.DirectImportPaths(decl) {
		_ = p
		if ip := cctx.universe.Registry.Get([]byte(p)); ip != nil {
			growTCPackages(&out, ip)
		}
	}
	return out
}

func (fb *ssaFuncBuilder) emitCallToSSAFunc(fn *SSAFunction, args []SSAValue, hasDots bool) (s SSAValue) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).emitCallToSSAFunc called on nil"))
	}
	if fn.Signature != nil {
		if fn.Signature.Variadic && !hasDots {
			args = fb.wrapVariadicArgs(args, fn.Signature)
		}
		args = fb.coerceArgsToInterface(args, fn.Signature)
	}
	var retType types.Type
	_ = retType
	if fn.Signature != nil && fn.Signature.Results != nil {
		if fn.Signature.Results.Len() == 1 {
			retType = fn.Signature.Results.At(0).Typ
		} else if fn.Signature.Results.Len() > 1 {
			retType = fn.Signature.Results.Type()
		}
	}
	call := &SSACall{Call: SSACallCommon{Value: ssaMake(unsafe.Pointer(fn)), Args: args}}
	_ = call
	ssaTag(unsafe.Pointer(call), instrCall)
	call.typ = retType
	call.name = []byte(fb.nextName())
	fb.emit(call.toInstr())
	if retType == nil {
		return SSAValue{}
	}
	return ssaMake(unsafe.Pointer(call))
}

func (fb *ssaFuncBuilder) tryGenericLocalCall(funcName []byte, argList []syntax.Expr, hasDots bool, site token.Pos) (s SSAValue, handled bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).tryGenericLocalCall called on nil"))
	}
	pkgPath := []byte(fb.fn.Pkg.Pkg.Path)
	_ = pkgPath
	key := moxierun.ConcatN([][]byte{[]byte(pkgPath), moxierun.Lit("."), []byte(funcName)})
	_ = key
	fd := cctx.genericFuncDecls.get(key)
	_ = fd
	if fd == nil && fb.srcScope != nil {
		for si := int32(0); si < cctx.genericPkgScopes.idx.Slots(); si++ {
			gPkg, grow, okK := cctx.genericPkgScopes.rowAt(si)
			_ = gPkg
			_ = grow
			_ = okK
			if !okK {
				continue
			}
			if cctx.genericPkgScopes.vals[grow] == fb.srcScope {
				key = moxierun.ConcatN([][]byte{[]byte(gPkg), moxierun.Lit("."), []byte(funcName)})
				fd = cctx.genericFuncDecls.get(key)
				if fd == nil && !moxierun.BytesEqual([]byte(gPkg), []byte(fb.fn.Pkg.Pkg.Path)) {

					fd = cctx.genericPkgLocalDecls.get(key)
				}
				if fd != nil {
					pkgPath = []byte(gPkg)
					break
				}
			}
		}
	}
	if fd == nil {
		return SSAValue{}, false
	}
	args := fb.buildArgs(argList)
	_ = args
	typeArgs := inferTypeArgsFromFunc(fd, args)
	_ = typeArgs
	typeArgs = fb.inferTypeArgsFromArgASTs(fd, argList, typeArgs)
	return fb.monomorphizeAndCall(fd, []byte(funcName), typeArgs, args, fb.fn.Pkg, []byte(pkgPath), hasDots, site)
}

func (fb *ssaFuncBuilder) tryGenericPkgCall(pn *types.PkgName, funcName []byte, argList []syntax.Expr, hasDots bool, site token.Pos) (s SSAValue, handled bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).tryGenericPkgCall called on nil"))
	}
	imported := pn.Imported
	_ = imported
	if imported == nil {
		return SSAValue{}, false
	}
	key := moxierun.ConcatN([][]byte{[]byte(imported.Path), moxierun.Lit("."), []byte(funcName)})
	_ = key
	fd := cctx.genericFuncDecls.get(key)
	_ = fd
	if fd == nil {
		return SSAValue{}, false
	}
	args := fb.buildArgs(argList)
	_ = args
	typeArgs := inferTypeArgsFromFunc(fd, args)
	_ = typeArgs
	typeArgs = fb.inferTypeArgsFromArgASTs(fd, argList, typeArgs)
	return fb.monomorphizeAndCall(fd, []byte(funcName), typeArgs, args, fb.fn.Pkg, []byte(imported.Path), hasDots, site)
}

func (fb *ssaFuncBuilder) tryGenericCallFromIndex(ie *syntax.IndexExpr, argList []syntax.Expr, hasDots bool, site token.Pos) (s SSAValue, handled bool) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).tryGenericCallFromIndex called on nil"))
	}
	switch ie.X.KindOf() {
	case syntax.ExprName:
		x, _ := syntax.AsName(ie.X)
		pkgPath := []byte(fb.fn.Pkg.Pkg.Path)
		key := moxierun.ConcatN([][]byte{[]byte(pkgPath), moxierun.Lit("."), []byte(x.Value)})
		fd := cctx.genericFuncDecls.get(key)
		if fd == nil && fb.srcScope != nil {
			for si := int32(0); si < cctx.genericPkgScopes.idx.Slots(); si++ {
				gPkg, grow, okK := cctx.genericPkgScopes.rowAt(si)
				_ = gPkg
				_ = grow
				_ = okK
				if !okK {
					continue
				}
				if cctx.genericPkgScopes.vals[grow] == fb.srcScope {
					key = moxierun.ConcatN([][]byte{[]byte(gPkg), moxierun.Lit("."), []byte(x.Value)})
					fd = cctx.genericFuncDecls.get(key)
					if fd != nil {
						pkgPath = []byte(gPkg)
						break
					}
				}
			}
		}
		if fd == nil {
			return SSAValue{}, false
		}
		typeArgs := fb.resolveExplicitTypeArgs(ie.Index, fd)
		args := fb.buildArgs(argList)
		return fb.monomorphizeAndCall(fd, []byte(x.Value), typeArgs, args, fb.fn.Pkg, []byte(pkgPath), hasDots, site)
	case syntax.ExprSelector:
		x, _ := syntax.AsSelectorExpr(ie.X)
		if pkgName, ok2 := syntax.AsName(x.X); ok2 {
			obj := fb.lookupObject([]byte(pkgName.Value))
			_ = obj
			if pn := types.AsPkgName(obj); pn != nil && (pn != nil && pn.Imported != nil) {
				key := moxierun.ConcatN([][]byte{[]byte(pn.Imported.Path), moxierun.Lit("."), []byte(x.Sel.Value)})
				_ = key
				fd := cctx.genericFuncDecls.get(key)
				_ = fd
				if fd == nil {
					return SSAValue{}, false
				}
				typeArgs := fb.resolveExplicitTypeArgs(ie.Index, fd)
				_ = typeArgs
				args := fb.buildArgs(argList)
				_ = args
				mono, handledMono := fb.monomorphizeAndCall(fd, []byte(x.Sel.Value), typeArgs, args, fb.fn.Pkg, []byte(pn.Imported.Path), hasDots, site)
				_ = mono
				_ = handledMono
				return mono, handledMono
			}
		}
	}
	return SSAValue{}, false
}

func (fb *ssaFuncBuilder) resolveExplicitTypeArgs(indexExpr syntax.Expr, fd *syntax.FuncDecl) (ts []types.Type) {
	if fb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaFuncBuilder).resolveExplicitTypeArgs called on nil"))
	}
	var typeExprs []syntax.Expr
	_ = typeExprs
	if le, ok := syntax.AsListExpr(indexExpr); ok {
		typeExprs = le.ElemList
	} else {
		typeExprs = []syntax.Expr{indexExpr}
	}
	var result typeList
	_ = result
	for _, te := range typeExprs {
		_ = te
		t := fb.resolveTypeAST(te)
		_ = t
		result.add(t)
	}
	if int32(len(result)) < int32(len(fd.TParamList)) {
		typeMap := typeByStr{}
		_ = typeMap
		for __moxie_i, tp := range fd.TParamList {
			_ = __moxie_i
			_ = tp
			var i int32 = int32(__moxie_i)
			_ = i
			if tp.Name != nil && i < int32(len(result)) && result[i] != nil {
				typeMap.set([]byte(tp.Name.Value), result[i])
			}
		}
		inferFromConstraints(fd.TParamList, &typeMap)
		result = nil
		for _, tp := range fd.TParamList {
			_ = tp
			if tp.Name != nil {
				if tv, okTV := typeMap.get([]byte(tp.Name.Value)); okTV {
					result.add(tv)
				}
			}
		}
	}
	return result
}

func resolveInterfaceFromAST(e *syntax.InterfaceType) (t *types.TCInterface) {
	var methods []*types.IfaceMethod
	_ = methods
	if e.MethodList != nil {
		for _, f := range e.MethodList {
			_ = f
			if f.Name != nil {
				m := types.NewTCIfaceMethod([]byte(f.Name.Value), nil)
				_ = m
				growIfaceMethods(&methods, m)
			}
		}
	}
	iface := types.NewTCInterface(methods, nil)
	_ = iface
	iface.Complete()
	return iface
}

func unparenExpr(e syntax.Expr) (inner syntax.Expr) {
	inner = e
	for {
		p, ok := syntax.AsParenExpr(inner)
		_ = p
		_ = ok
		if !ok {
			return inner
		}
		inner = p.X
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v ifaceWordPair) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v durableTraceFlag) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ssaPkgBuilder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v segScope) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v segImport) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v funcTraceState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v lblEnt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v lblTab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v cstEnt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v cstTab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v typEnt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v typTab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v scpEnt) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v scpTab) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ssaFuncBuilder) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ssaLoopState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ifaceAssign) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v retvalDiagState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v scopeVars) String() string {
	return string(moxierun.Render(v))
}
