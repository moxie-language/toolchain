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

func checkUseAfterFree(f *SSAFunction) {}

func strContains(s []byte, sub []byte) (ok bool) {
	if int32(len(sub)) == 0 {
		return true
	}
	n := int32(int32(len(sub)))
	_ = n
	for i := int32(0); i+n <= int32(int32(len(s))); i++ {
		if moxierun.BytesEqual([]byte(s[i:i+n]), []byte(sub)) {
			return true
		}
	}
	return false
}

func targetIsMoxieModule() (ok bool) {
	if bst == nil {
		return false
	}
	return moxierun.BytesEqual([]byte(bst.rootModPrefix), moxierun.Lit("moxielang.dev"))
}

func isUserPackagePath(path []byte) (ok bool) {
	if moxierun.BytesEqual([]byte(path), moxierun.Lit("main")) || moxierun.BytesEqual([]byte(path), moxierun.Lit("command-line-arguments")) {
		return true
	}

	if mxutil.HasPrefix([]byte(path), moxierun.Lit("moxielang.dev/src/")) || mxutil.HasPrefix([]byte(path), moxierun.Lit("moxielang.dev/pkg/")) {
		return false
	}
	if mxutil.HasPrefix([]byte(path), moxierun.Lit("src/")) || mxutil.HasPrefix([]byte(path), moxierun.Lit("pkg/")) {
		return false
	}
	for i := int32(0); i < int32(int32(len(path))); i++ {
		if path[i] == '.' {
			return true
		}
	}
	return false
}

func toolchainPackage(path []byte) (ok bool) {
	if moxierun.BytesEqual([]byte(path), moxierun.Lit("main")) || moxierun.BytesEqual([]byte(path), moxierun.Lit("command-line-arguments")) {
		return true
	}
	if mxutil.HasPrefix([]byte(path), moxierun.Lit("moxielang.dev/")) || mxutil.HasPrefix([]byte(path), moxierun.Lit("golang.org/x/")) {
		return true
	}

	for i := int32(0); i < int32(int32(len(path))); i++ {
		if path[i] == '.' {
			return false
		}
	}
	return true
}

func hasSlashPkgSegment(path []byte) (ok bool) {
	for i := int32(0); i+4 <= int32(int32(len(path))); i++ {
		if path[i] == '/' && path[i+1] == 'p' && path[i+2] == 'k' && path[i+3] == 'g' && path[i+4] == '/' {
			return true
		}
	}
	return false
}

func checkNamedReturns(d *syntax.FuncDecl, pkgPath []byte) {
	if d == nil || d.Type == nil || d.Name == nil {
		return
	}

	if mxutil.HasPrefix([]byte(d.Name.Value), moxierun.Lit("__moxie_")) {
		return
	}
	if !isUserPackagePath([]byte(restrictPath([]byte(pkgPath)))) {
		return
	}
	for _, r := range d.Type.ResultList {
		_ = r
		if r.Name == nil {
			addCompileError(moxierun.Concat([]byte(d.Name.Value), moxierun.Lit(": unnamed return values are not allowed: name all return values")))
			return
		}
	}
}

func checkParenCallTarget(e *syntax.CallExpr, pkgPath []byte) {
	if e == nil {
		return
	}
	pe, ok := syntax.AsParenExpr(e.Fun)
	_ = pe
	_ = ok
	if !ok || syntaxIsTypeExpr(pe.X) {
		return
	}
	if !isUserPackagePath([]byte(restrictPath([]byte(pkgPath)))) {
		return
	}
	addCompileError(moxierun.Lit("parenthesized call target is not allowed: write f(x), not (f)(x)"))
}

func declErr(msg []byte) {
	addCompileError([]byte(msg))
}

func stringLiteralExpr(e syntax.Expr) (ok bool) {
	switch e.KindOf() {
	case syntax.ExprBasicLit:
		t, _ := syntax.AsBasicLit(e)
		return t.Kind == token.StringLit
	case syntax.ExprOperation:
		t, _ := syntax.AsOperation(e)
		return (t.Op == token.Add || t.Op == token.Or) && stringLiteralExpr(t.X) && stringLiteralExpr(t.Y)
	case syntax.ExprParen:
		t, _ := syntax.AsParenExpr(e)
		return stringLiteralExpr(t.X)
	}
	return false
}

func syntaxIsTypeExpr(e syntax.Expr) (ok bool) {
	switch e.KindOf() {
	case syntax.ExprOperation:
		t, _ := syntax.AsOperation(e)
		return t.Y.IsNil() && t.Op == token.Mul
	case syntax.ExprArrayType:
		return true
	case syntax.ExprSliceType:
		return true
	case syntax.ExprMapType:
		return true
	case syntax.ExprChanType:
		return true
	case syntax.ExprFuncType:
		return true
	case syntax.ExprStructType:
		return true
	case syntax.ExprInterfaceType:
		return true
	}
	return false
}

func restrictPath(path []byte) (r []byte) {
	if moxierun.BytesEqual([]byte(path), moxierun.Lit("main")) && bst != nil && int32(len(bst.testSrcPkgPath)) != 0 {
		return []byte(bst.testSrcPkgPath)
	}
	return []byte(path)
}

func testWrapsLibrary() (ok bool) {
	if bst == nil || int32(len(bst.testSrcPkgPath)) == 0 {
		return false
	}
	return !moxierun.BytesEqual([]byte(bst.testSrcPkgPath), moxierun.Lit("main")) && !moxierun.BytesEqual([]byte(bst.testSrcPkgPath), moxierun.Lit("command-line-arguments"))
}

func ssaGlobalRoot(v SSAValue, depth int32) (s []byte) {
	if ssaIsNil(v) || depth > 12 {
		return moxierun.Lit("")
	}
	if x := (*SSAGlobal)(asSSAGlobal(v)); x != nil {
		if depth > 0 {

			declTyp := x.typ
			_ = declTyp
			if x.object != nil && x.object.Typ != nil {
				declTyp = x.object.Typ
			}
			if types.AsPointer(types.SafeUnderlying(declTyp)) != nil {
				return moxierun.Lit("")
			}
		}
		return []byte(x.name)
	}
	if x := (*SSAFieldAddr)(asSSAFieldAddr(v)); x != nil {
		return []byte(ssaGlobalRoot(x.X, depth+1))
	}
	if x := (*SSAIndexAddr)(asSSAIndexAddr(v)); x != nil {
		return []byte(ssaGlobalRoot(x.X, depth+1))
	}
	if x := (*SSAUnOp)(asSSAUnOp(v)); x != nil {
		return []byte(ssaGlobalRoot(x.X, depth+1))
	}
	if x := (*SSAChangeType)(asSSAChangeType(v)); x != nil {
		return []byte(ssaGlobalRoot(x.X, depth+1))
	}
	if x := (*SSAConvert)(asSSAConvert(v)); x != nil {
		return []byte(ssaGlobalRoot(x.X, depth+1))
	}
	return moxierun.Lit("")
}

func isInitFuncName(name []byte) (ok bool) {
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("init")) {
		return true
	}

	for i := int32(int32(len(name))) - 1; i >= 0; i-- {
		if name[i] == '.' {
			name = []byte(name[i+1:])
			break
		}
	}
	for i := int32(0); i+1 < int32(int32(len(name))); i++ {
		if name[i] == '_' && name[i+1] == '_' {
			name = []byte(moxierun.Resize(name, i))
			break
		}
	}
	if moxierun.BytesEqual([]byte(name), moxierun.Lit("init")) {
		return true
	}
	return int32(len(name)) > 4 && moxierun.BytesEqual([]byte(name[:4]), moxierun.Lit("init"))
}

func checkGlobalMutation(f *SSAFunction) {
	if f == nil || f.Blocks == nil || f.Pkg == nil || f.Pkg.Pkg == nil {
		return
	}
	if !isUserPackagePath([]byte(restrictPath([]byte(f.Pkg.Pkg.Path)))) {
		return
	}
	if moxierun.BytesEqual([]byte(f.name), moxierun.Lit("__varinit")) || isInitFuncName([]byte(f.name)) {
		return
	}

	if moxierun.BytesEqual([]byte(f.name), moxierun.Lit("main")) && !moxierun.BytesEqual([]byte(f.Pkg.Pkg.Path), moxierun.Lit("main")) {
		return
	}
	checkGlobalStores(f, 0)
}

func checkGlobalStores(f *SSAFunction, depth int32) {
	if f == nil || f.Blocks == nil || depth > 32 {
		return
	}
	for _, b := range f.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			switch instr.kind {
			case instrStore:
				i := (*SSAStore)(asStore(instr))
				if int32(len(ssaGlobalRoot(i.Addr, 0))) != 0 {
					addCompileError(moxierun.Concat([]byte(f.name), moxierun.Lit(": package globals are immutable outside init: mutate through the methods of a sovereign self-mutating type")))
				}
			case instrMapUpdate:
				i := (*SSAMapUpdate)(asMapUpdate(instr))
				if int32(len(ssaGlobalRoot(i.Map, 0))) != 0 {
					addCompileError(moxierun.Concat([]byte(f.name), moxierun.Lit(": package globals are immutable outside init: mutate through the methods of a sovereign self-mutating type")))
				}
			case instrMakeClosure:
				i := (*SSAMakeClosure)(asMakeClosure(instr))
				if cf := (*SSAFunction)(asSSAFunction(i.Fn)); cf != nil {
					checkGlobalStores(cf, depth+1)
				}
			}
		}
	}
}

func scanWasmSpawnTarget(p *SSAPackage, f *SSAFunction) {
	if !moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) || p == nil || f == nil || f.Blocks == nil {
		return
	}
	if p.wasmSpawnIndex.Slots() == 0 {
		p.wasmSpawnIndex = mxutil.StrTab{}
	}
	{
		for _, b := range f.Blocks {
			_ = b
			for _, instr := range b.Instrs {
				_ = instr
				c := (*SSACall)(asCall(instr))
				_ = c
				if c == nil {
					continue
				}
				bi := (*SSABuiltin)(asSSABuiltin(c.Call.Value))
				_ = bi
				ok3 := bi != nil
				_ = ok3
				if !ok3 || bi.id != types.BuiltinSpawn || int32(len(c.Call.Args)) == 0 {
					continue
				}
				target := (*SSAFunction)(asSSAFunction(c.Call.Args[0]))
				_ = target
				ok4 := target != nil
				_ = ok4
				if !ok4 {
					continue
				}
				if p.wasmSpawnIndex.Has([]byte(target.name)) {
					continue
				}
				t := &wasmSpawnTarget{fn: target, fnIdx: int32(int32(len(p.wasmSpawnTargets)))}
				_ = t
				if target.Signature != nil && target.Signature.Params != nil {
					for i := int32(0); i < target.Signature.Params.Len(); i++ {
						pt := target.Signature.Params.At(i).Typ
						_ = pt
						if types.AsTCChan(types.SafeUnderlying(pt)) != nil {
							growI32s(&t.chanParamIdx, i)
						} else {
							growI32s(&t.scalarIdx, i)
						}
					}
				}
				growWasmSpawnTargets(&p.wasmSpawnTargets, t)
				p.wasmSpawnIndex.Set([]byte(target.name), t.fnIdx)
			}
		}
	}
}

func checkSovereignLoopDeclOf(p *SSAPackage, fn *SSAFunction) {
	if p == nil || p.b == nil || fn == nil || fn.Signature == nil || fn.Signature.Recv == nil {
		return
	}
	fd := p.b.funcDecls.get([]byte(fn.name))
	_ = fd
	if fd == nil || fd.Body == nil {
		return
	}

	if !recvWritesReceiver(p, fn) {
		return
	}
	var named *types.Named
	_ = named
	if ptr := types.AsPointer(types.SafeUnderlying(fn.Signature.Recv.Typ)); ptr != nil {
		if n := types.AsNamed(ptr.Base); n != nil {
			named = n
		}
	}
	if named == nil || !ssaIsSovereignNamedType(p, named) {
		return
	}

	scanSovLoopDecls(p, []byte(fn.name), nil, fd.Body.List, false)
}

func sovLoopErr(name []byte, msg []byte) {
	addCompileError(moxierun.ConcatN([][]byte{[]byte(name), moxierun.Lit(": "), []byte(msg)}))
}

func shadowErr(fnName []byte, ident []byte) {
	addCompileError(moxierun.ConcatN([][]byte{[]byte(fnName), moxierun.Lit(": '"), []byte(ident), moxierun.Lit("' shadows declaration in enclosing scope")}))
}

func scanSovLoopDecls(p *SSAPackage, name []byte, f *syntax.File, stmts []syntax.Stmt, inLoop bool) {
	for _, s := range stmts {
		_ = s
		if s.IsNil() {
			continue
		}
		switch s.KindOf() {
		case syntax.StmtDecl:
			st, _ := syntax.AsDeclStmt(s)
			if inLoop {
				for _, d := range st.DeclList {
					_ = d
					vd, ok := syntax.AsVarDecl(d)
					_ = vd
					_ = ok
					if !ok {
						continue
					}
					if what := []byte(sovLoopAllocates(p, f, vd.Values)); int32(len(what)) != 0 {
						sovLoopErr([]byte(name), moxierun.ConcatN([][]byte{moxierun.Lit("variable declaration of "), []byte(what), moxierun.Lit(" inside a loop in a self-mutating method allocates in the receiver's sovereign arena on every iteration: move the loop scratch into a helper function")}))
					}
				}
			}
		case syntax.StmtAssign:
			st, _ := syntax.AsAssignStmt(s)

			if inLoop && st.Op == token.Def {
				if what := []byte(sovLoopAllocates(p, f, st.Rhs)); int32(len(what)) != 0 {
					sovLoopErr([]byte(name), moxierun.ConcatN([][]byte{moxierun.Lit("':=' of "), []byte(what), moxierun.Lit(" inside a loop in a self-mutating method allocates in the receiver's sovereign arena on every iteration: move the loop scratch into a helper function")}))
				}
			}
		case syntax.StmtFor:
			st, _ := syntax.AsForStmt(s)
			if st.Body != nil {
				scanSovLoopDecls(p, []byte(name), f, st.Body.List, true)
			}
		case syntax.StmtBlock:
			st, _ := syntax.AsBlockStmt(s)
			scanSovLoopDecls(p, []byte(name), f, st.List, inLoop)
		case syntax.StmtIf:
			st, _ := syntax.AsIfStmt(s)
			if st.Then != nil {
				scanSovLoopDecls(p, []byte(name), f, st.Then.List, inLoop)
			}
			if !st.Else.IsNil() {
				scanSovLoopDecls(p, []byte(name), f, []syntax.Stmt{st.Else}, inLoop)
			}
		case syntax.StmtSwitch:
			st, _ := syntax.AsSwitchStmt(s)
			for _, c := range st.Body {
				_ = c
				if c != nil {
					scanSovLoopDecls(p, []byte(name), f, c.Body, inLoop)
				}
			}
		case syntax.StmtSelect:
			st, _ := syntax.AsSelectStmt(s)
			for _, c := range st.Body {
				_ = c
				if c != nil {
					scanSovLoopDecls(p, []byte(name), f, c.Body, inLoop)
				}
			}
		case syntax.StmtLabeled:
			st, _ := syntax.AsLabeledStmt(s)
			if !st.Stmt.IsNil() {
				scanSovLoopDecls(p, []byte(name), f, []syntax.Stmt{st.Stmt}, inLoop)
			}
		}
	}
}

func sovLoopAllocates(p *SSAPackage, f *syntax.File, e syntax.Expr) (what []byte) {
	w, ok := sovLoopLiteralKind(e)
	_ = w
	_ = ok
	if ok {
		return []byte(moxierun.Concat(moxierun.Lit("a "), []byte(w)))
	}
	return moxierun.Lit("")
}

func sovLoopLiteralKind(e syntax.Expr) (what []byte, ok bool) {
	lit, isLit := syntax.AsCompositeLit(e)
	_ = lit
	_ = isLit
	if !isLit {
		if op, isOp := syntax.AsOperation(e); isOp && op.Y.IsNil() && op.Op == token.And {
			lit, isLit = syntax.AsCompositeLit(op.X)
		}
	}
	if !isLit {
		return moxierun.Lit(""), false
	}
	if lit.Type.IsNil() {
		return moxierun.Lit("composite literal"), true
	}
	return []byte(sovAggregateKind(lit.Type)), true
}

func sovAggregateKind(t syntax.Expr) (what []byte) {
	switch t.KindOf() {
	case syntax.ExprSliceType:
		return moxierun.Lit("slice literal")
	case syntax.ExprArrayType:
		return moxierun.Lit("array literal")
	case syntax.ExprMapType:
		return moxierun.Lit("map literal")
	}
	return moxierun.Lit("struct literal")
}

func inNameList(names [][]byte, name []byte) (ok bool) {
	for _, n := range names {
		_ = n
		if moxierun.BytesEqual([]byte(n), []byte(name)) {
			return true
		}
	}
	return false
}

func concatNames(a [][]byte, b [][]byte) (out strlist) {
	out = a
	for _, s := range b {
		_ = s
		out.add([]byte(s))
	}
	return [][]byte(out)
}

type shadowWalker struct {
	fn     []byte
	outer  [][]byte
	scopes [][][]byte
}

func shPush(w *shadowWalker) {
	growStrLists(&w.scopes, [][]byte{})
}

func shPop(w *shadowWalker) {
	if int32(len(w.scopes)) > 1 {
		w.scopes = moxierun.Resize(w.scopes, int32(len(w.scopes))-1)
	}
}

func shDeclare(w *shadowWalker, name []byte) {
	if int32(len(name)) == 0 || moxierun.BytesEqual([]byte(name), moxierun.Lit("_")) {
		return
	}
	if inNameList(w.outer, []byte(name)) || types.Universe.Lookup([]byte(name)) != nil {
		shadowErr([]byte(w.fn), []byte(name))
	} else {
		for i := int32(0); i < int32(len(w.scopes))-1; i++ {
			if inNameList(w.scopes[i], []byte(name)) {
				shadowErr([]byte(w.fn), []byte(name))
				break
			}
		}
	}
	top := w.scopes[int32(len(w.scopes))-1]
	_ = top
	growStrings(&top, []byte(name))
	w.scopes[int32(len(w.scopes))-1] = top
}

func shDeclField(w *shadowWalker, f *syntax.Field) {
	if f == nil || f.Name == nil {
		return
	}
	shDeclare(w, []byte(f.Name.Value))
}

func shDeclFields(w *shadowWalker, fs []*syntax.Field) {
	for _, f := range fs {
		_ = f
		shDeclField(w, f)
	}
}

func shDeclSig(w *shadowWalker, ft *syntax.FuncType) {
	if ft == nil {
		return
	}
	shDeclFields(w, ft.ParamList)
	shDeclFields(w, ft.ResultList)
}

func shDecl(w *shadowWalker, d syntax.Decl) {
	switch d.KindOf() {
	case syntax.DeclVar:
		t, _ := syntax.AsVarDecl(d)
		for _, n := range t.NameList {
			_ = n
			if n != nil {
				shDeclare(w, []byte(n.Value))
			}
		}
	case syntax.DeclConst:
		t, _ := syntax.AsConstDecl(d)
		for _, n := range t.NameList {
			_ = n
			if n != nil {
				shDeclare(w, []byte(n.Value))
			}
		}
	case syntax.DeclType:
		t, _ := syntax.AsTypeDecl(d)
		if t.Name != nil {
			shDeclare(w, []byte(t.Name.Value))
		}
	case syntax.DeclFunc:
		t, _ := syntax.AsFuncDecl(d)
		if t.Name != nil {
			shDeclare(w, []byte(t.Name.Value))
		}
		shDeclField(w, t.Recv)
		shPush(w)
		shDeclSig(w, t.Type)
		if t.Body != nil {
			shPush(w)
			shStmts(w, t.Body.List)
			shPop(w)
		}
		shPop(w)
	}
}

func shDecls(w *shadowWalker, ds []syntax.Decl) {
	for _, d := range ds {
		_ = d
		shDecl(w, d)
	}
}

func shLHS(w *shadowWalker, e syntax.Expr) {
	if e.IsNil() {
		return
	}
	if le, ok := syntax.AsListExpr(e); ok {
		for _, x := range le.ElemList {
			_ = x
			shLHS(w, x)
		}
		return
	}
	if n, ok := syntax.AsName(e); ok {
		shDeclare(w, []byte(n.Value))
	}
}

func shSimple(w *shadowWalker, sx syntax.Stmt) {
	if sx.IsNil() {
		return
	}
	switch sx.KindOf() {
	case syntax.StmtAssign:
		t, _ := syntax.AsAssignStmt(sx)
		if t.Op == token.Def {
			shLHS(w, t.Lhs)
		}
	case syntax.StmtRange:
		t, _ := syntax.AsRangeClause(sx)
		if t.Def {
			shLHS(w, t.Lhs)
		}
	}
}

func shDeclStmt(w *shadowWalker, st syntax.Stmt) {
	if st.IsNil() {
		return
	}
	switch st.KindOf() {
	case syntax.StmtDecl:
		t, _ := syntax.AsDeclStmt(st)
		shDecls(w, t.DeclList)
	case syntax.StmtAssign:
		t, _ := syntax.AsAssignStmt(st)
		if t.Op == token.Def {
			shLHS(w, t.Lhs)
		}
	case syntax.StmtLabeled:
		t, _ := syntax.AsLabeledStmt(st)
		shDeclStmt(w, t.Stmt)
	}
}

func shStmt(w *shadowWalker, st syntax.Stmt) {
	if st.IsNil() {
		return
	}
	switch st.KindOf() {
	case syntax.StmtLabeled:
		t, _ := syntax.AsLabeledStmt(st)
		shStmt(w, t.Stmt)
	case syntax.StmtBlock:
		t, _ := syntax.AsBlockStmt(st)
		shPush(w)
		shStmts(w, t.List)
		shPop(w)
	case syntax.StmtIf:
		t, _ := syntax.AsIfStmt(st)
		shPush(w)
		shSimple(w, t.Init)
		if t.Then != nil {
			shPush(w)
			shStmts(w, t.Then.List)
			shPop(w)
		}
		shStmt(w, t.Else)
		shPop(w)
	case syntax.StmtFor:
		t, _ := syntax.AsForStmt(st)
		shPush(w)
		shSimple(w, t.Init)
		if t.Body != nil {
			shPush(w)
			shStmts(w, t.Body.List)
			shPop(w)
		}
		shPop(w)
	case syntax.StmtSwitch:
		t, _ := syntax.AsSwitchStmt(st)
		shPush(w)
		shSimple(w, t.Init)

		if g, ok := syntax.AsTypeSwitchGuard(t.Tag); ok && g.Lhs != nil {
			shDeclare(w, []byte(g.Lhs.Value))
		}
		for _, c := range t.Body {
			_ = c
			if c == nil {
				continue
			}
			shPush(w)
			shStmts(w, c.Body)
			shPop(w)
		}
		shPop(w)
	case syntax.StmtSelect:
		t, _ := syntax.AsSelectStmt(st)
		shPush(w)
		for _, c := range t.Body {
			_ = c
			if c == nil {
				continue
			}
			shPush(w)
			shSimple(w, c.Comm)
			shStmts(w, c.Body)
			shPop(w)
		}
		shPop(w)
	}
}

func shStmts(w *shadowWalker, ss []syntax.Stmt) {

	for _, st := range ss {
		_ = st
		shDeclStmt(w, st)
	}
	for _, st := range ss {
		_ = st
		shStmt(w, st)
	}
}

func packageDeclNames(files []*syntax.File) (names strlist) {
	for _, f := range files {
		_ = f
		if f == nil {
			continue
		}
		for _, d := range f.DeclList {
			_ = d
			switch d.KindOf() {
			case syntax.DeclFunc:
				t, _ := syntax.AsFuncDecl(d)
				if t.Recv == nil && t.Name != nil {
					names.add([]byte(t.Name.Value))
				}
			case syntax.DeclType:
				t, _ := syntax.AsTypeDecl(d)
				if t.Name != nil {
					names.add([]byte(t.Name.Value))
				}
			case syntax.DeclVar:
				t, _ := syntax.AsVarDecl(d)
				for _, n := range t.NameList {
					_ = n
					if n != nil {
						names.add([]byte(n.Value))
					}
				}
			case syntax.DeclConst:
				t, _ := syntax.AsConstDecl(d)
				for _, n := range t.NameList {
					_ = n
					if n != nil {
						names.add([]byte(n.Value))
					}
				}
			}
		}
	}
	return names
}

func importNamesOf(f *syntax.File) (names strlist) {
	for _, d := range f.DeclList {
		_ = d
		im, ok := syntax.AsImportDecl(d)
		_ = im
		_ = ok
		if !ok || im.Path == nil {
			continue
		}
		path := []byte(im.Path.Value)
		_ = path
		if int32(len(path)) >= 2 && path[0] == '"' {
			path = []byte(path[1 : int32(len(path))-1])
		}
		imported := cctx.universe.Registry.Get([]byte(path))
		_ = imported
		if imported == nil {
			continue
		}
		localName := []byte(imported.Name)
		_ = localName
		if im.LocalPkgName != nil {
			localName = []byte(im.LocalPkgName.Value)
		}
		if moxierun.BytesEqual([]byte(localName), moxierun.Lit(".")) {
			names = appendExportedNames(names, imported.Scope)
			continue
		}
		if int32(len(localName)) == 0 || moxierun.BytesEqual([]byte(localName), moxierun.Lit("_")) {
			continue
		}
		names.add([]byte(localName))
	}
	return [][]byte(names)
}

func appendExportedNames(names [][]byte, sc *types.Scope) (out strlist) {
	out = names
	if sc == nil {
		return [][]byte(out)
	}
	for _, n := range sc.Names() {
		_ = n
		if !isExportedName([]byte(n)) {
			continue
		}
		out.add([]byte(n))
	}
	return [][]byte(out)
}

func isExportedName(n []byte) (ok bool) {
	if int32(len(n)) == 0 {
		return false
	}
	return n[0] >= 'A' && n[0] <= 'Z'
}

func (pb *ssaPkgBuilder) checkImportConflicts(files []*syntax.File) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).checkImportConflicts called on nil"))
	}
	pkgNames := packageDeclNames(files)
	_ = pkgNames

	names := make([][][]byte, int32(len(pb.segImports)))
	_ = names
	for si := int32(0); si < int32(len(pb.segImports)); si++ {
		names[si] = pb.importedNamesOf(pb.segImports[si])
	}
	for si := int32(0); si < int32(len(pb.segImports)); si++ {
		imp := pb.segImports[si]
		_ = imp
		for sj := int32(si + 1); sj < int32(len(pb.segImports)); sj++ {
			other := pb.segImports[sj]
			_ = other
			if other.seg != imp.seg || moxierun.BytesEqual([]byte(other.path), []byte(imp.path)) {
				continue
			}
			for _, a := range names[si] {
				_ = a
				for _, b := range names[sj] {
					_ = b
					if moxierun.BytesEqual([]byte(a), []byte(b)) {
						addCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("'"), []byte(a), moxierun.Lit("' is imported twice in one file: alias one of the imports")}))
					}
				}
			}
		}
		for _, n := range names[si] {
			_ = n
			if inNameList(pkgNames, []byte(n)) {
				addCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("'"), []byte(n), moxierun.Lit("' collides with an imported package name: alias the import or rename the declaration")}))
			}
		}
	}
}

func (pb *ssaPkgBuilder) importedNamesOf(imp segImport) (names strlist) {
	if pb == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*ssaPkgBuilder).importedNamesOf called on nil"))
	}
	if !imp.dot {
		names.add([]byte(imp.local))
		return [][]byte(names)
	}
	if imp.target == nil || imp.target.Scope == nil {
		return [][]byte(names)
	}
	for _, n := range imp.target.Scope.Names() {
		_ = n
		if !isExportedName([]byte(n)) {
			continue
		}
		names.add([]byte(n))
	}
	return [][]byte(names)
}

func shMark() {
	if cctx == nil || cctx.shArenaRef == nil {
		return
	}
	cctx.shArenaPrev = runtime.ArenaUsed(cctx.shArenaRef)
}

func shMarkReport(name []byte) {
	if cctx == nil || cctx.shArenaRef == nil {
		return
	}
	cur := runtime.ArenaUsed(cctx.shArenaRef)
	_ = cur
	if cur >= cctx.shArenaPrev+(2<<20) {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  shbig fn="), []byte(name), moxierun.Lit(" d="), []byte(simpleItoa(int32((cur - cctx.shArenaPrev) >> 20))), moxierun.Lit("MB total="), []byte(simpleItoa(int32(cur >> 20))), moxierun.Lit("MB\n")}))
	}
	cctx.shArenaPrev = cur
}

func checkShadowing(files []*syntax.File) {
	pkgNames := packageDeclNames(files)
	_ = pkgNames
	imports := packageImportNames(files)
	_ = imports

	checkOuterNames(&cctx.shOuter, pkgNames, imports)
	outer := cctx.shOuter
	_ = outer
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
			if !ok || fd.Name == nil {
				continue
			}
			shMark()

			w := &shadowWalker{fn: []byte(fd.Name.Value), outer: outer, scopes: [][][]byte{[][]byte{}}}
			_ = w
			shDeclField(w, fd.Recv)
			shDeclSig(w, fd.Type)

			if fd.Body != nil {
				shStmts(w, fd.Body.List)
			}
			shMarkReport([]byte(fd.Name.Value))
			checkPointReset()
		}
	}
}

func checkSubsliceCopyTargets(files []*syntax.File, pkgPath []byte) {
	if !isUserPackagePath([]byte(restrictPath([]byte(pkgPath)))) {
		return
	}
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
			if !ok || fd.Body == nil {
				continue
			}
			subsliceCopyStmtList(fd.Body.List)
		}
	}
}

func subsliceCopyStmtList(ss []syntax.Stmt) {
	for _, st := range ss {
		_ = st
		subsliceCopyStmt(st)
	}
}

func subsliceCopyStmt(st syntax.Stmt) {
	if st.IsNil() {
		return
	}
	switch st.KindOf() {
	case syntax.StmtAssign:
		t, _ := syntax.AsAssignStmt(st)
		subsliceCopyExpr(t.Lhs)
		subsliceCopyExpr(t.Rhs)
	case syntax.StmtExpr:
		t, _ := syntax.AsExprStmt(st)
		subsliceCopyExpr(t.X)
	case syntax.StmtLabeled:
		t, _ := syntax.AsLabeledStmt(st)
		subsliceCopyStmt(t.Stmt)
	case syntax.StmtBlock:
		t, _ := syntax.AsBlockStmt(st)
		subsliceCopyStmtList(t.List)
	case syntax.StmtIf:
		t, _ := syntax.AsIfStmt(st)
		if t.Then != nil {
			subsliceCopyStmtList(t.Then.List)
		}
		subsliceCopyStmt(t.Else)
	case syntax.StmtFor:
		t, _ := syntax.AsForStmt(st)
		if t.Body != nil {
			subsliceCopyStmtList(t.Body.List)
		}
	case syntax.StmtSwitch:
		t, _ := syntax.AsSwitchStmt(st)
		for _, c := range t.Body {
			_ = c
			if c != nil {
				subsliceCopyStmtList(c.Body)
			}
		}
	case syntax.StmtSelect:
		t, _ := syntax.AsSelectStmt(st)
		for _, c := range t.Body {
			_ = c
			if c != nil {
				subsliceCopyStmtList(c.Body)
			}
		}
	}
}

func subsliceCopyExpr(e syntax.Expr) {
	if e.IsNil() {
		return
	}
	switch e.KindOf() {
	case syntax.ExprList:
		t, _ := syntax.AsListExpr(e)
		for _, x := range t.ElemList {
			_ = x
			subsliceCopyExpr(x)
		}
	case syntax.ExprCall:
		t, _ := syntax.AsCallExpr(e)
		if id, ok := syntax.AsName(t.Fun); ok && moxierun.BytesEqual([]byte(id.Value), moxierun.Lit("copy")) && t.ArgList != nil && int32(len(t.ArgList)) > 0 {
			dst := t.ArgList[0]
			_ = dst
			for {
				if paren, ok2 := syntax.AsParenExpr(dst); ok2 {
					dst = paren.X
					continue
				}
				break
			}
			if _, isSlice := syntax.AsSliceExpr(dst); isSlice {
				addCompileError(moxierun.Lit("a subslice is a copy, so copying into it is not allowed: write the elements or resize the slice"))
			}
		}
		for _, a := range t.ArgList {
			_ = a
			subsliceCopyExpr(a)
		}
	}
}

func checkSubsliceStores(files []*syntax.File, pkgPath []byte) {
	if !isUserPackagePath([]byte(restrictPath([]byte(pkgPath)))) {
		return
	}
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
			if !ok || fd.Body == nil {
				continue
			}
			subsliceStmtList(fd.Body.List)
		}
	}
}

func subsliceStmtList(ss []syntax.Stmt) {
	for _, st := range ss {
		_ = st
		subsliceStmt(st)
	}
}

func subsliceStmt(st syntax.Stmt) {
	if st.IsNil() {
		return
	}
	switch st.KindOf() {
	case syntax.StmtAssign:
		t, _ := syntax.AsAssignStmt(st)
		subsliceTargets(t.Lhs)
	case syntax.StmtLabeled:
		t, _ := syntax.AsLabeledStmt(st)
		subsliceStmt(t.Stmt)
	case syntax.StmtBlock:
		t, _ := syntax.AsBlockStmt(st)
		subsliceStmtList(t.List)
	case syntax.StmtIf:
		t, _ := syntax.AsIfStmt(st)
		if t.Then != nil {
			subsliceStmtList(t.Then.List)
		}
		subsliceStmt(t.Else)
	case syntax.StmtFor:
		t, _ := syntax.AsForStmt(st)
		if t.Body != nil {
			subsliceStmtList(t.Body.List)
		}
	case syntax.StmtSwitch:
		t, _ := syntax.AsSwitchStmt(st)
		for _, c := range t.Body {
			_ = c
			if c != nil {
				subsliceStmtList(c.Body)
			}
		}
	case syntax.StmtSelect:
		t, _ := syntax.AsSelectStmt(st)
		for _, c := range t.Body {
			_ = c
			if c != nil {
				subsliceStmtList(c.Body)
			}
		}
	}
}

func subsliceTargets(e syntax.Expr) {
	if e.IsNil() {
		return
	}
	if le, ok := syntax.AsListExpr(e); ok {
		for _, x := range le.ElemList {
			_ = x
			subsliceTargets(x)
		}
		return
	}
	if subsliceTarget(e) {
		addCompileError(moxierun.Lit("a subslice is a copy, so a write through it is not allowed: resize the slice and push the value"))
	}
}

func subsliceTarget(e syntax.Expr) (ok bool) {
	switch e.KindOf() {
	case syntax.ExprIndex:
		t, _ := syntax.AsIndexExpr(e)
		if _, isSlice := syntax.AsSliceExpr(t.X); isSlice {
			return true
		}
		return subsliceTarget(t.X)
	case syntax.ExprSelector:
		t, _ := syntax.AsSelectorExpr(e)
		if _, isSlice := syntax.AsSliceExpr(t.X); isSlice {
			return true
		}
		return subsliceTarget(t.X)
	}
	return false
}

func packageImportNames(files []*syntax.File) (names strlist) {
	for _, f := range files {
		_ = f
		if f == nil {
			continue
		}
		for _, nm := range importNamesOf(f) {
			_ = nm
			if !inNameList(names, []byte(nm)) {
				names.add([]byte(nm))
			}
		}
	}
	return [][]byte(names)
}

func mergeAllocs(tab *ssaTab, vals *[][]*SSAAlloc, key SSAValue, srcs []*SSAAlloc) (changed bool) {
	slot, isNew := tab.Slot(key, int32(int32(len(*vals))))
	_ = slot
	_ = isNew
	var cur []*SSAAlloc
	_ = cur
	if isNew {

		growAllocLists(vals, nil)
	} else {
		cur = (*vals)[slot]
	}
	for _, s := range srcs {
		_ = s
		if s == nil {
			continue
		}
		found := false
		_ = found
		for _, c := range cur {
			_ = c
			if c == s {
				found = true
				break
			}
		}
		if !found {

			growAllocs(&cur, s)
			changed = true
		}
	}
	if isNew || changed {
		(*vals)[slot] = cur
	}
	return changed
}

func markReturnEscapes(f *SSAFunction) {

	derivedTab := ssaTab{}
	_ = derivedTab
	derivedVals := [][]*SSAAlloc{}
	_ = derivedVals
	storedTab := ssaTab{}
	_ = storedTab
	storedVals := [][]*SSAAlloc{}
	_ = storedVals
	for _, b := range f.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			if a := (*SSAAlloc)(asAlloc(instr)); a != nil {
				slot, isNew := derivedTab.Slot(ssaMake(unsafe.Pointer(a)), int32(int32(len(derivedVals))))
				_ = slot
				_ = isNew
				if isNew {
					growAllocLists(&derivedVals, []*SSAAlloc{a})
				} else {
					derivedVals[slot] = []*SSAAlloc{a}
				}
			}
		}
	}
	changed := true
	_ = changed
	for changed {
		changed = false
		for _, b := range f.Blocks {
			_ = b
			for _, instr := range b.Instrs {
				_ = instr
				var dst SSAValue
				_ = dst
				var srcs []*SSAAlloc
				_ = srcs
				switch instr.kind {
				case instrSlice:
					i := (*SSASlice)(asSlice(instr))
					dst = ssaMake(unsafe.Pointer(i))
					if sl, ok := derivedTab.Get(i.X); ok {
						srcs = derivedVals[sl]
					}
				case instrFieldAddr:
					i := (*SSAFieldAddr)(asFieldAddr(instr))
					dst = ssaMake(unsafe.Pointer(i))
					if sl, ok := derivedTab.Get(i.X); ok {
						srcs = derivedVals[sl]
					}
				case instrIndexAddr:
					i := (*SSAIndexAddr)(asIndexAddr(instr))
					dst = ssaMake(unsafe.Pointer(i))
					if sl, ok := derivedTab.Get(i.X); ok {
						srcs = derivedVals[sl]
					}
				case instrChangeType:
					i := (*SSAChangeType)(asChangeType(instr))
					dst = ssaMake(unsafe.Pointer(i))
					if sl, ok := derivedTab.Get(i.X); ok {
						srcs = derivedVals[sl]
					}
				case instrConvert:
					i := (*SSAConvert)(asConvert(instr))
					dst = ssaMake(unsafe.Pointer(i))
					if sl, ok := derivedTab.Get(i.X); ok {
						srcs = derivedVals[sl]
					}
				case instrMakeInterface:
					i := (*SSAMakeInterface)(asMakeInterface(instr))
					dst = ssaMake(unsafe.Pointer(i))
					if sl, ok := derivedTab.Get(i.X); ok {
						srcs = derivedVals[sl]
					}
				case instrPhi:
					i := (*SSAPhi)(asPhi(instr))
					dst = ssaMake(unsafe.Pointer(i))
					for _, edge := range i.Edges {
						_ = edge
						if sl, ok := derivedTab.Get(edge); ok {
							srcs = moxierun.ConcatSlice(srcs, derivedVals[sl])
						}
					}
				case instrUnOp:
					i := (*SSAUnOp)(asUnOp(instr))
					if i.Op == OpMul {
						dst = ssaMake(unsafe.Pointer(i))
						if sl, ok := derivedTab.Get(i.X); ok {
							for _, a := range derivedVals[sl] {
								_ = a
								if sl2, ok2 := storedTab.Get(ssaMake(unsafe.Pointer(a))); ok2 {
									srcs = moxierun.ConcatSlice(srcs, storedVals[sl2])
								}
							}
						}
					}
				case instrStore:
					i := (*SSAStore)(asStore(instr))
					if sl, ok := derivedTab.Get(i.Val); ok && int32(len(derivedVals[sl])) > 0 {
						d := derivedVals[sl]
						_ = d
						if sl2, ok2 := derivedTab.Get(i.Addr); ok2 {
							for _, a := range derivedVals[sl2] {
								_ = a
								if mergeAllocs(&storedTab, &storedVals, ssaMake(unsafe.Pointer(a)), d) {
									changed = true
								}
							}
						}
					}
				}
				if !ssaIsNil(dst) && int32(len(srcs)) > 0 {
					if mergeAllocs(&derivedTab, &derivedVals, dst, srcs) {
						changed = true
					}
				}
			}
		}
	}
	for _, b := range f.Blocks {
		_ = b
		for _, instr := range b.Instrs {
			_ = instr
			r := (*SSAReturn)(asReturn(instr))
			_ = r
			if r == nil {
				continue
			}
			for _, res := range r.Results {
				_ = res
				var work []*SSAAlloc
				_ = work
				if sl, ok := derivedTab.Get(res); ok {
					work = derivedVals[sl]
				}
				seen := ptrTab{}
				_ = seen
				for wi := int32(0); wi < int32(len(work)); wi++ {
					a := work[wi]
					_ = a
					if a == nil {
						continue
					}
					if seen.Has(unsafe.Pointer(a)) {
						continue
					}
					seen.Add(unsafe.Pointer(a))
					a.Heap = true
					if sl, ok := storedTab.Get(ssaMake(unsafe.Pointer(a))); ok {
						work = moxierun.ConcatSlice(work, storedVals[sl])
					}
				}
			}
		}
	}
}

func checkDuplicateCasesOf(p *SSAPackage, f *SSAFunction) {
	if p == nil || p.Pkg == nil || p.Pkg.Scope == nil || f == nil || p.b == nil {
		return
	}
	d := p.b.funcDecls.get([]byte(f.name))
	_ = d
	if d == nil || d.Body == nil {
		return
	}
	dupCaseStmts(d.Body.List, p.Pkg.Scope)
}

func dupCaseStmts(list []syntax.Stmt, scope *types.Scope) {
	for _, s := range list {
		_ = s
		switch s.KindOf() {
		case syntax.StmtBlock:
			st, _ := syntax.AsBlockStmt(s)
			dupCaseStmts(st.List, scope)
		case syntax.StmtIf:
			st, _ := syntax.AsIfStmt(s)
			if st.Then != nil {
				dupCaseStmts(st.Then.List, scope)
			}
			if !st.Else.IsNil() {
				dupCaseStmts([]syntax.Stmt{st.Else}, scope)
			}
		case syntax.StmtFor:
			st, _ := syntax.AsForStmt(s)
			if st.Body != nil {
				dupCaseStmts(st.Body.List, scope)
			}
		case syntax.StmtSwitch:
			st, _ := syntax.AsSwitchStmt(s)
			dupCaseClauses(st.Body, scope)
			for _, cc := range st.Body {
				_ = cc
				if cc != nil {
					dupCaseStmts(cc.Body, scope)
				}
			}
		case syntax.StmtSelect:
			st, _ := syntax.AsSelectStmt(s)
			for _, cc := range st.Body {
				_ = cc
				if cc != nil {
					dupCaseStmts(cc.Body, scope)
				}
			}
		}
	}
}

func dupCaseClauses(clauses []*syntax.CaseClause, scope *types.Scope) {
	seen := mxutil.StrTab{}
	_ = seen
	for _, cc := range clauses {
		_ = cc
		if cc == nil {
			continue
		}
		var exprs []syntax.Expr
		_ = exprs
		if l, ok := syntax.AsListExpr(cc.Cases); ok {
			exprs = l.ElemList
		} else if !cc.Cases.IsNil() {
			exprs = []syntax.Expr{cc.Cases}
		}
		for _, e := range exprs {
			_ = e
			cv := tcEvalConstExpr(e, scope, -1)
			_ = cv
			if cv == nil {
				continue
			}
			key := []byte(dupCaseKey(cv))
			_ = key
			if int32(len(key)) == 0 {
				continue
			}
			if seen.Has([]byte(key)) {
				addCompileError(moxierun.Lit("duplicate case in switch"))
			}
			seen.Set([]byte(key), 1)
		}
	}
}

func dupCaseKey(cv types.ConstVal) (k []byte) {
	if c := types.AsConstInt(cv); c != nil {
		return []byte(moxierun.Concat(moxierun.Lit("i"), []byte(irItoa64(c.V))))
	}
	return moxierun.Lit("")
}

func checkMissingReturn(files []*syntax.File) {
	for _, f := range files {
		_ = f
		if f == nil {
			continue
		}
		decls := f.DeclList
		_ = decls
		for _, d := range decls {
			_ = d
			fd, ok := syntax.AsFuncDecl(d)
			_ = fd
			_ = ok
			if !ok || fd == nil || fd.Body == nil || fd.Type == nil {
				continue
			}
			if int32(len(fd.Type.ResultList)) == 0 {
				continue
			}
			if stmtsTerminate(fd.Body.List, moxierun.Lit("")) {
				continue
			}
			where := []byte(fd.Name.Value)
			_ = where
			if fd.Recv != nil {
				where = moxierun.Concat([]byte(where), moxierun.Lit(" (method)"))
			}
			addCompileError(moxierun.Concat([]byte(where), moxierun.Lit(": missing return")))
		}
	}
}

func stmtsTerminate(list []syntax.Stmt, label []byte) (ok bool) {
	for i := int32(int32(len(list))) - 1; i >= 0; i-- {
		if _, isEmpty := syntax.AsEmptyStmt(list[i]); isEmpty {
			continue
		}
		return stmtTerminates(list[i], []byte(label))
	}
	return false
}

func stmtTerminates(s syntax.Stmt, label []byte) (ok bool) {
	switch s.KindOf() {
	case syntax.StmtLabeled:
		st, _ := syntax.AsLabeledStmt(s)
		inner := moxierun.Lit("")
		if st.Label != nil {
			inner = []byte(st.Label.Value)
		}
		if st.Stmt.IsNil() {
			return false
		}
		return stmtTerminates(st.Stmt, inner)
	case syntax.StmtExpr:
		st, _ := syntax.AsExprStmt(s)
		call, isCall := syntax.AsCallExpr(st.X)
		if !isCall || call == nil {
			return false
		}
		name, isName := syntax.AsName(call.Fun)
		return isName && moxierun.BytesEqual([]byte(name.Value), moxierun.Lit("panic"))
	case syntax.StmtReturn:
		return true
	case syntax.StmtBranch:
		st, _ := syntax.AsBranchStmt(s)

		return st.Tok == token.Goto
	case syntax.StmtBlock:
		st, _ := syntax.AsBlockStmt(s)
		return stmtsTerminate(st.List, moxierun.Lit(""))
	case syntax.StmtIf:
		st, _ := syntax.AsIfStmt(s)
		if st.Then == nil || st.Else.IsNil() {
			return false
		}
		return stmtsTerminate(st.Then.List, moxierun.Lit("")) && stmtTerminates(st.Else, moxierun.Lit(""))
	case syntax.StmtSwitch:
		st, _ := syntax.AsSwitchStmt(s)
		return switchTerminates(st.Body, []byte(label))
	case syntax.StmtSelect:
		st, _ := syntax.AsSelectStmt(s)
		for _, cc := range st.Body {
			_ = cc
			if cc == nil {
				return false
			}
			if !stmtsTerminate(cc.Body, moxierun.Lit("")) || hasBreakList(cc.Body, []byte(label), true) {
				return false
			}
		}
		return true
	case syntax.StmtFor:
		st, _ := syntax.AsForStmt(s)

		if _, isRange := syntax.AsRangeClause(st.Init); isRange {
			return false
		}
		if !st.Cond.IsNil() || st.Body == nil {
			return false
		}
		return !hasBreakList(st.Body.List, []byte(label), true)
	}
	return false
}

func switchTerminates(body []*syntax.CaseClause, label []byte) (ok bool) {
	hasDefault := false
	_ = hasDefault
	for _, cc := range body {
		_ = cc
		if cc == nil {
			return false
		}
		if cc.Cases.IsNil() {
			hasDefault = true
		}
		if !stmtsTerminate(cc.Body, moxierun.Lit("")) || hasBreakList(cc.Body, []byte(label), true) {
			return false
		}
	}
	return hasDefault
}

func hasBreakList(list []syntax.Stmt, label []byte, implicit bool) (ok bool) {
	for _, s := range list {
		_ = s
		if hasBreakIn(s, []byte(label), implicit) {
			return true
		}
	}
	return false
}

func hasBreakIn(s syntax.Stmt, label []byte, implicit bool) (ok bool) {
	switch s.KindOf() {
	case syntax.StmtLabeled:
		st, _ := syntax.AsLabeledStmt(s)
		if st.Stmt.IsNil() {
			return false
		}
		return hasBreakIn(st.Stmt, []byte(label), implicit)
	case syntax.StmtBranch:
		st, _ := syntax.AsBranchStmt(s)
		if st.Tok != token.Break {
			return false
		}
		if st.Label == nil {
			return implicit
		}
		return moxierun.BytesEqual([]byte(st.Label.Value), []byte(label))
	case syntax.StmtBlock:
		st, _ := syntax.AsBlockStmt(s)
		return hasBreakList(st.List, []byte(label), implicit)
	case syntax.StmtIf:
		st, _ := syntax.AsIfStmt(s)
		if st.Then != nil && hasBreakList(st.Then.List, []byte(label), implicit) {
			return true
		}
		if !st.Else.IsNil() && hasBreakIn(st.Else, []byte(label), implicit) {
			return true
		}
		return false
	case syntax.StmtSwitch:
		st, _ := syntax.AsSwitchStmt(s)

		if int32(len(label)) == 0 {
			return false
		}
		for _, cc := range st.Body {
			_ = cc
			if cc != nil && hasBreakList(cc.Body, []byte(label), false) {
				return true
			}
		}
		return false
	case syntax.StmtSelect:
		st, _ := syntax.AsSelectStmt(s)
		if int32(len(label)) == 0 {
			return false
		}
		for _, cc := range st.Body {
			_ = cc
			if cc != nil && hasBreakList(cc.Body, []byte(label), false) {
				return true
			}
		}
		return false
	case syntax.StmtFor:
		st, _ := syntax.AsForStmt(s)
		if int32(len(label)) == 0 || st.Body == nil {
			return false
		}
		return hasBreakList(st.Body.List, []byte(label), false)
	}
	return false
}

func checkClosureCaptureOf(p *SSAPackage, f *SSAFunction) {
	if p == nil || p.Pkg == nil || f == nil {
		return
	}
	if bst != nil && bst.allowCaptures {
		return
	}
	if !isUserPackagePath([]byte(restrictPath([]byte(p.Pkg.Path)))) {

		if bst != nil && bst.reportCaptures {
			reportCaptureFunc(f, 0)
		}
		return
	}
	checkCaptureFunc(f, 0)
}

func reportCaptureFunc(f *SSAFunction, depth int32) {
	if f == nil || depth > 32 {
		return
	}
	captured := moxierun.Lit("")
	_ = captured
	for i := int32(0); i < int32(int32(len(f.FreeVars))); i++ {
		if i > 0 {
			captured = moxierun.Concat([]byte(captured), moxierun.Lit(", "))
		}
		captured = moxierun.Concat([]byte(captured), []byte(f.FreeVars[i].name))
	}
	if int32(len(captured)) != 0 {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("capture: "), []byte(f.name), moxierun.Lit(" ["), []byte(captured), moxierun.Lit("]\n")}))
	}
	for _, af := range f.AnonFuncs {
		_ = af
		reportCaptureFunc(af, depth+1)
	}
}

func checkCaptureFunc(f *SSAFunction, depth int32) {
	if f == nil || depth > 32 {
		return
	}
	captured := moxierun.Lit("")
	_ = captured
	for i := int32(0); i < int32(int32(len(f.FreeVars))); i++ {
		if i > 0 {
			captured = moxierun.Concat([]byte(captured), moxierun.Lit(", "))
		}
		captured = moxierun.Concat([]byte(captured), []byte(f.FreeVars[i].name))
	}
	if int32(len(captured)) != 0 {
		addCompileError(moxierun.ConcatN([][]byte{[]byte(f.name), moxierun.Lit(": closure captures outer variable(s) ["), []byte(captured), moxierun.Lit("]; pass as explicit parameter(s)")}))
	}
	for _, af := range f.AnonFuncs {
		_ = af
		checkCaptureFunc(af, depth+1)
	}
}

//mxtogo:generated stringer
func (v shadowWalker) String() string {
	return string(moxierun.Render(v))
}
