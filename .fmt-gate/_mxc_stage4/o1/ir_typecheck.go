package main

import (
	"moxieout/moxielang.dev/pkg/mxsrc"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/syntax"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/runtime"
	"unsafe"
)

func silentErrh(err error) {
}

func collectParseError(err error) {
	pe := err.Error()
	_ = pe
	if se, ok := err.(*syntax.Error); ok {
		file, srcLine := concatLineToFile(int32(se.Pos.Line()))
		_ = file
		_ = srcLine
		if int32(len(file)) != 0 {
			pe = string(moxierun.ConcatN([][]byte{[]byte(file), moxierun.Lit(":"), []byte(simpleItoa(srcLine)), moxierun.Lit(":"), []byte(simpleItoa(int32(se.Pos.Col()))), moxierun.Lit(": "), []byte(se.Msg)}))
		}
	}
	growStrings(&cctx.parseErrors, []byte(pe))
}

func parseErrorReport() (s []byte) {
	var errSegs strlist
	_ = errSegs
	errSegs.add(moxierun.Lit("; parse error parseErrs="))
	errSegs.add([]byte(simpleItoa(int32(len(cctx.parseErrors)))))
	errSegs.add(moxierun.Lit("\n"))
	for _, pe := range cctx.parseErrors {
		_ = pe
		errSegs.add(moxierun.Lit("; "))
		errSegs.add([]byte(pe))
		errSegs.add(moxierun.Lit("\n"))
	}
	return []byte(joinStrs(errSegs))
}

type embedInfo struct {
	path     []byte
	elemType []byte
}

type linkDataInfo struct {
	target []byte
	length int32
}

type compileCtx struct {
	tcPkg                *types.TCPackage
	durScopes            int32
	durBytes             uint64
	durBegUsed           uint64
	tcFile               *syntax.File
	tcMxh                []byte
	parseErrors          [][]byte
	compileErrors        [][]byte
	constErrN            int32
	constErrPkg          [][]byte
	constErrMsg          [][]byte
	constValMap          int64ByStr
	bindingConsts        int64ByStr
	embedVars            embedByStr
	linkDataVars         linkDataByStr
	linknameMap          []strPair
	externGlobals        []strPair
	wasmImportMap        strsTab
	tcPkgSrc             []byte
	compilePkgDir        []byte
	compileTargetTriple  []byte
	concatSourceMap      []srcSpan
	genericPkgLocalDecls declByStr
	genericMethodInsts   typeByStr
	mxhGenerics          setByStr
	pkgGenerics          [][]byte
	genericPkgScopes     scopeByStr
	sigDeclPkgImports    []*types.TCPackage
	typeDescPkgPath      []byte
	parseTypePkgScope    *types.Scope
	genManifestPath      []byte
	genManifestBuf       []byte
	genManifestN         int32
	genericFuncDecls     declByStr
	genericMethodDecls   declByStr
	memT0                int64
	irResults            [][]byte
	compileExportMap     []strPair
	compileArena         *runtime.Arena
	memberArena          *runtime.Arena
	recvClassArena       *runtime.Arena
	recvClassCache       mxutil.StrTab
	recvClassBusy        bool
	recvClassProvisional mxutil.StrTab
	sovTypeCache         mxutil.StrTab
	scanDrainTick        int32
	parseArena           *runtime.Arena
	scanPhase            int32
	genericArena         *runtime.Arena
	scannedGeneric       mxutil.StrTab
	mxhLoaded            strSetGrow
	dispMethodsByPkg     mxutil.StrTab
	typeDB               *TypeDB
	dispIfaceMethods     mxutil.StrTab
	dispLastUse          mxutil.StrTab
	dispTier2Arena       arenaByStr
	ssaProbeNet          uint64
	peakRSSKB            int64
	peakAt               []byte
	emitDiag             bool
	blkDiagOn            bool
	blkDiagNano          int64
	blkDiagN             int32
	instrNano            []int64
	instrCount           []int32
	blkDiagT0            int64
	binopNilX            int32
	binopRecNano         int64
	dispProviders        []dispProvider
	dispProvIndex        mxutil.StrTab
	pkgNeeds             strsTab
	buildArena           *runtime.Arena
	pkgByPath            pkgTab
	pkgOrder             mxutil.StrTab
	graphCacheBase       []byte
	curPkgIdx            int32
	arenaCheckBase       uint64
	loadArena            *runtime.Arena
	universe             *types.UniverseState
	irOutputFile         []byte
	curPkgPath           []byte
	synthFuncs           ptrTab
	lastMxhData          []byte
	shArenaRef           *runtime.Arena
	shArenaPrev          uint64
	checkArena           *runtime.Arena
	shOuter              [][]byte
	localTypeReg         typeByStr
	localTypeTag         strByTypeName
	localTypeSeq         int32
}

type wasmSpawnTarget struct {
	fn           *SSAFunction
	fnIdx        int32
	chanParamIdx []int32
	scalarIdx    []int32
}

var cctx *compileCtx

func initCompileCtx() {
	if cctx == nil {
		cctx = &compileCtx{}
	}
	if moxierun.BytesEqual(cctx.genManifestBuf, nil) {
		cctx.genManifestBuf = make([]byte, 1<<20)
	}

	if cctx.constErrPkg == nil {
		cctx.constErrPkg = make([][]byte, 8)
		cctx.constErrMsg = make([][]byte, 8)
		cctx.instrNano = make([]int64, 40)
		cctx.instrCount = make([]int32, 40)
	}

	cctx.emitDiag = int32(len(getenv(moxierun.Lit("MOXIE_EMIT_DIAG")))) != 0
	cctx.blkDiagOn = int32(len(getenv(moxierun.Lit("MOXIE_BLK_DIAG")))) != 0
}

func manifestTypeName(t types.Type) (s []byte) {
	if t == nil {
		return moxierun.Lit("?")
	}
	if x := types.AsBasic(t); x != nil {
		return []byte(x.Name)
	}
	if x := types.AsNamed(t); x != nil {
		if x.Obj == nil {
			return moxierun.Lit("?")
		}
		if x.Obj.Pkg != nil && int32(len(x.Obj.Pkg.Path)) != 0 {
			return []byte(moxierun.ConcatN([][]byte{[]byte(x.Obj.Pkg.Path), moxierun.Lit("."), []byte(x.Obj.Name)}))
		}
		return []byte(x.Obj.Name)
	}
	if x := types.AsPointer(t); x != nil {
		return []byte(moxierun.Concat(moxierun.Lit("*"), []byte(manifestTypeName(x.Elem()))))
	}
	if x := types.AsSlice(t); x != nil {
		return []byte(moxierun.Concat(moxierun.Lit("[]"), []byte(manifestTypeName(x.Elem))))
	}
	if x := types.AsArray(t); x != nil {
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(irItoa64(x.Len)), moxierun.Lit("]"), []byte(manifestTypeName(x.Elem))}))
	}
	if x := types.AsTCMap(t); x != nil {
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("map["), []byte(manifestTypeName(x.Key)), moxierun.Lit("]"), []byte(manifestTypeName(x.Elem))}))
	}
	if x := types.AsTCChan(t); x != nil {
		return []byte(moxierun.Concat(moxierun.Lit("chan "), []byte(manifestTypeName(x.Elem))))
	}
	if x := types.AsTypeParam(t); x != nil {
		if x.Obj == nil {
			return moxierun.Lit("?")
		}
		return []byte(x.Obj.Name)
	}
	if types.AsSignature(t) != nil {
		return moxierun.Lit("func")
	}
	return moxierun.Lit("?")
}

func genSiteString(pos token.Pos) (s []byte) {
	if !pos.IsKnown() {
		return moxierun.Lit("")
	}
	f, l := concatLineToFile(int32(pos.Line()))
	_ = f
	_ = l
	return []byte(moxierun.ConcatN([][]byte{[]byte(f), moxierun.Lit(":"), []byte(simpleItoa(l)), moxierun.Lit(":"), []byte(simpleItoa(int32(pos.Col())))}))
}

func recordGen(kind []byte, pkg []byte, decl []byte, method []byte, caller []byte, args []types.Type, site token.Pos) {
	initCompileCtx()
	if int32(len(cctx.genManifestPath)) == 0 {
		return
	}
	line := moxierun.ConcatN([][]byte{[]byte(kind), moxierun.Lit("\t"), []byte(pkg), moxierun.Lit("\t"), []byte(decl), moxierun.Lit("\t"), []byte(method), moxierun.Lit("\t"), []byte(caller), moxierun.Lit("\t")})
	_ = line
	for i := int32(0); i < int32(len(args)); i++ {
		if i > 0 {
			line = moxierun.Concat([]byte(line), moxierun.Lit(","))
		}
		line = moxierun.Concat([]byte(line), []byte(manifestTypeName(args[i])))
	}
	line = moxierun.ConcatN([][]byte{[]byte(line), moxierun.Lit("\t"), []byte(genSiteString(site))})

	if cctx.genManifestN+int32(int32(len(line)))+1 > int32(int32(len(cctx.genManifestBuf))) {
		return
	}
	for i := int32(0); i < int32(int32(len(line))); i++ {
		cctx.genManifestBuf[cctx.genManifestN] = line[i]
		cctx.genManifestN++
	}
	cctx.genManifestBuf[cctx.genManifestN] = '\n'
	cctx.genManifestN++
}

func resolveGenManifestFlag(args [][]byte) {
	var flag = moxierun.Lit("-gen-manifest=")
	_ = flag
	for i := int32(0); i < int32(len(args)); i++ {
		a := []byte(args[i])
		_ = a
		if int32(len(a)) >= int32(len(flag)) && moxierun.BytesEqual([]byte(a[:int32(len(flag))]), flag) {
			cctx.genManifestPath = []byte(a[int32(len(flag)):])
		}
	}
}

func writeGenManifest() {
	if cctx == nil || int32(len(cctx.genManifestPath)) == 0 || cctx.genManifestN == 0 {
		return
	}

	lines := strlist{}
	_ = lines
	start := int32(0)
	_ = start
	for i := int32(0); i < cctx.genManifestN; i++ {
		if cctx.genManifestBuf[i] == '\n' {
			lines.add(moxierun.Reslice(cctx.genManifestBuf, int32(start), int32(i)))
			start = i + 1
		}
	}
	for i := int32(0); i < int32(len(lines)); i++ {
		for j := int32(i + 1); j < int32(len(lines)); j++ {
			if moxierun.BytesEqual([]byte(lines[i]), []byte(lines[j])) {
				lines[j] = moxierun.Lit("")
			}
		}
	}
	uniq := strlist{}
	_ = uniq
	for i := int32(0); i < int32(len(lines)); i++ {
		if int32(len(lines[i])) != 0 {
			uniq.add([]byte(lines[i]))
		}
	}
	for i := int32(1); i < int32(len(uniq)); i++ {
		for j := int32(i); j > 0 && moxierun.BytesLess([]byte(uniq[j]), []byte(uniq[j-1])); j-- {
			uniq[j], uniq[j-1] = uniq[j-1], uniq[j]
		}
	}
	out := bytesBuf{}
	_ = out
	for i := int32(0); i < int32(len(uniq)); i++ {
		out = moxierun.ConcatN([][]byte{[]byte(out), []byte([]byte(uniq[i])), moxierun.Lit("\n")})
	}
	os.WriteFile(cctx.genManifestPath, out, 0644)
}

func reportCompileError(msg []byte) {
	initCompileCtx()
	addCompileError([]byte(msg))
}

func reportConstOverflow(pkgName []byte, msg []byte) {
	if cctx.constErrN >= int32(int32(len(cctx.constErrPkg))) {
		return
	}
	i := cctx.constErrN
	_ = i
	cctx.constErrPkg[i] = pkgName
	cctx.constErrMsg[i] = msg
	cctx.constErrN = i + 1
}

func compileErrorCount() (n int32) {
	if cctx == nil {
		return 0
	}
	return int32(int32(len(cctx.compileErrors)))
}

func stripUnusedConsts(src []byte) (out []byte) {

	refs := mxutil.StrTab{}
	_ = refs
	i := int32(0)
	_ = i
	for i < int32(len(src)) {

		declStart := int32(-1)
		_ = declStart
		declEnd := int32(-1)
		_ = declEnd
		ls := i
		_ = ls
		for ls < int32(len(src)) && (src[ls] == ' ' || src[ls] == '\t') {
			ls++
		}
		if ls+6 <= int32(len(src)) && src[ls] == 'c' && src[ls+1] == 'o' && src[ls+2] == 'n' && src[ls+3] == 's' && src[ls+4] == 't' && src[ls+5] == ' ' {
			ns := ls + 6
			_ = ns
			for ns < int32(len(src)) && (src[ns] == ' ' || src[ns] == '\t') {
				ns++
			}
			ne := ns
			_ = ne
			for ne < int32(len(src)) && isIdentCont(src[ne]) {
				ne++
			}
			if ne > ns {
				declStart = ns
				declEnd = ne
			}
		}
		for i < int32(len(src)) && src[i] != '\n' {
			if isIdentStart(src[i]) {
				j := i + 1
				_ = j
				for j < int32(len(src)) && isIdentCont(src[j]) {
					j++
				}
				if !(i == declStart && j == declEnd) {
					refs.Set(moxierun.Reslice(src, int32(i), int32(j)), 1)
				}
				i = j
				continue
			}
			i++
		}
		if i < int32(len(src)) {
			i++
		}
	}

	out = make([]byte, int32(len(src)))
	o := int32(0)
	_ = o
	i = 0
	for i < int32(len(src)) {

		ls := i
		_ = ls
		for ls < int32(len(src)) && (src[ls] == ' ' || src[ls] == '\t') {
			ls++
		}
		if ls+6 < int32(len(src)) && src[ls] == 'c' && src[ls+1] == 'o' && src[ls+2] == 'n' && src[ls+3] == 's' && src[ls+4] == 't' && src[ls+5] == ' ' {

			ns := ls + 6
			_ = ns
			for ns < int32(len(src)) && (src[ns] == ' ' || src[ns] == '\t') {
				ns++
			}
			ne := ns
			_ = ne
			for ne < int32(len(src)) && isIdentCont(src[ne]) {
				ne++
			}
			if ne > ns {
				cname := moxierun.Reslice(src, int32(ns), int32(ne))
				_ = cname
				exported := cname[0] >= 'A' && cname[0] <= 'Z'
				_ = exported
				if !refs.Has([]byte(cname)) && !exported && constLineIsComplete(src, ls, ne) {

					out[o] = '/'
					o++
					out[o] = '/'
					o++
					for i < int32(len(src)) && src[i] != '\n' {
						i++
					}
					if i < int32(len(src)) {
						out[o] = '\n'
						o++
						i++
					}
					continue
				}
			}
		}

		for i < int32(len(src)) && src[i] != '\n' {
			out[o] = src[i]
			o++
			i++
		}
		if i < int32(len(src)) {
			out[o] = '\n'
			o++
			i++
		}
	}
	return []byte(moxierun.Reslice(out, int32(0), int32(o)))
}

func constLineIsComplete(src []byte, lineStart int32, nameEnd int32) (ok bool) {
	le := lineStart
	_ = le
	for le < int32(len(src)) && src[le] != '\n' {
		le++
	}

	end := le
	_ = end
	inStr := false
	_ = inStr
	var quote byte = 0
	_ = quote
	depth := int32(0)
	_ = depth
	for k := lineStart; k+1 < le; k++ {
		c := src[k]
		_ = c
		if inStr {
			if c == '\\' {
				k++
				continue
			}
			if c == quote {
				inStr = false
			}
			continue
		}
		if c == '"' || c == '\'' || c == '`' {
			inStr = true
			quote = c
			continue
		}
		if c == '/' && src[k+1] == '/' {
			end = k
			break
		}
		if c == '(' || c == '[' || c == '{' {
			depth++
		} else if c == ')' || c == ']' || c == '}' {
			if depth > 0 {
				depth--
			}
		}
	}

	if depth != 0 || inStr {
		return false
	}
	last := end
	_ = last
	for last > nameEnd && (src[last-1] == ' ' || src[last-1] == '\t' || src[last-1] == '\r') {
		last--
	}
	if last <= nameEnd {
		return false
	}
	sawAssign := false
	_ = sawAssign
	for k := nameEnd; k < last; k++ {
		if src[k] == '=' {
			sawAssign = true
			break
		}
	}
	if !sawAssign {
		return false
	}
	switch src[last-1] {
	case '=', '+', '-', '*', '/', '%', '|', '&', '^', '<', '>', '(', '[', '{', ',', '.', ':', '!':
		return false
	}
	return true
}

func isIdentStart(c byte) (ok bool) {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isIdentCont(c byte) (ok bool) {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

type fileImportScope struct {
	outStart int32
	scope    *types.Scope
}

func declLine(d syntax.Decl) (line int32) {
	switch d.KindOf() {
	case syntax.DeclImport:
		dd, _ := syntax.AsImportDecl(d)
		return int32(func() uint32 {
			__moxie_recv := dd.Pos()
			_ = __moxie_recv
			return __moxie_recv.Line()
		}())
	case syntax.DeclConst:
		dd, _ := syntax.AsConstDecl(d)
		return int32(func() uint32 {
			__moxie_recv := dd.Pos()
			_ = __moxie_recv
			return __moxie_recv.Line()
		}())
	case syntax.DeclType:
		dd, _ := syntax.AsTypeDecl(d)
		return int32(func() uint32 {
			__moxie_recv := dd.Pos()
			_ = __moxie_recv
			return __moxie_recv.Line()
		}())
	case syntax.DeclVar:
		dd, _ := syntax.AsVarDecl(d)
		return int32(func() uint32 {
			__moxie_recv := dd.Pos()
			_ = __moxie_recv
			return __moxie_recv.Line()
		}())
	case syntax.DeclFunc:
		dd, _ := syntax.AsFuncDecl(d)
		return int32(func() uint32 {
			__moxie_recv := dd.Pos()
			_ = __moxie_recv
			return __moxie_recv.Line()
		}())
	}
	return 0
}

func pkgFileImportScopes(out *[]fileImportScope, pkgScope *types.Scope) {
	segs := mxutil.ConcatImportSegs()
	_ = segs
	for si := int32(0); si < int32(len(segs)); si++ {
		seg := segs[si]
		_ = seg
		sc := types.NewScope(pkgScope)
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
			if moxierun.BytesEqual([]byte(alias), moxierun.Lit("_")) {
				continue
			}
			imported := cctx.universe.Registry.Get([]byte(path))
			_ = imported
			if imported == nil {
				continue
			}
			if moxierun.BytesEqual([]byte(alias), moxierun.Lit(".")) {

				if imported.Scope != nil {
					for _, n := range imported.Scope.Names() {
						_ = n
						obj := imported.Scope.Lookup([]byte(n))
						_ = obj
						if obj != nil && sc.Lookup([]byte(n)) == nil {
							sc.Insert(obj)
						}
					}
				}
				continue
			}
			localName := []byte(alias)
			_ = localName
			if int32(len(localName)) == 0 {
				localName = []byte(imported.Name)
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
				__moxie_recv := types.NewPkgName(nil, []byte(localName), imported)
				_ = __moxie_recv
				return __moxie_recv.Object()
			}())
		}
		growFileImportScopes(out, fileImportScope{outStart: seg.OutStart, scope: sc})
	}
}

func fileScopeAt(scopes []fileImportScope, pkgScope *types.Scope, line int32) (sc *types.Scope) {
	sc = pkgScope
	for i := int32(0); i < int32(len(scopes)); i++ {
		if scopes[i].outStart <= line {
			sc = scopes[i].scope
		}
	}
	return sc
}

func injectedImportScope(pkgScope *types.Scope) (sc *types.Scope) {
	sc = types.NewScope(pkgScope)
	if imp := cctx.universe.Registry.Get(moxierun.Lit("runtime")); imp != nil && imp.Scope != nil {
		sc.Insert(func() types.Object {
			__moxie_recv := types.NewPkgName(nil, moxierun.Lit("runtime"), imp)
			_ = __moxie_recv
			return __moxie_recv.Object()
		}())
	}
	if imp := cctx.universe.Registry.Get(moxierun.Lit("unsafe")); imp != nil && imp.Scope != nil {
		sc.Insert(func() types.Object {
			__moxie_recv := types.NewPkgName(nil, moxierun.Lit("unsafe"), imp)
			_ = __moxie_recv
			return __moxie_recv.Object()
		}())
	}
	return sc
}

var hexDigitsText = moxierun.Lit("0123456789abcdef")

func hexByteText(b byte) (s []byte) {
	s = make([]byte, 4)
	s[0] = '0'
	s[1] = 'x'
	s[2] = hexDigitsText[b>>4]
	s[3] = hexDigitsText[b&0xf]
	return
}

func expandEmbeds(src []byte, pkgDir []byte) (out []byte) {
	out = src
	var body []byte
	_ = body
	n := int32(0)
	_ = n
	i := int32(0)
	_ = i
	for i < int32(int32(len(src))) {
		j := i
		_ = j
		for j < int32(int32(len(src))) && src[j] != '\n' {
			j++
		}
		line := []byte(mxutil.TrimSpace(moxierun.Reslice(src, int32(i), int32(j))))
		_ = line
		if mxutil.HasPrefix([]byte(line), moxierun.Lit("//:embed ")) {
			pat := []byte(mxutil.TrimSpace([]byte(line[9:])))
			_ = pat
			k := j + 1
			_ = k
			for k < int32(int32(len(src))) {
				m := k
				_ = m
				for m < int32(int32(len(src))) && src[m] != '\n' {
					m++
				}
				decl := []byte(mxutil.TrimSpace(moxierun.Reslice(src, int32(k), int32(m))))
				_ = decl
				if int32(len(decl)) == 0 || mxutil.HasPrefix([]byte(decl), moxierun.Lit("//")) {
					k = m + 1
					continue
				}
				name := []byte(decl)
				_ = name
				for x := int32(0); x < int32(int32(len(decl))); x++ {
					c := decl[x]
					_ = c
					if c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || x > 0 && c >= '0' && c <= '9' {
						continue
					}
					name = []byte(decl[:x])
					break
				}
				if int32(len(name)) > 0 {
					if data, ok := mxutil.ReadFile([]byte(mxutil.JoinPath([]byte(pkgDir), []byte(pat)))); ok {
						body = moxierun.Push(body, []byte(name)...)
						body = moxierun.Push(body, moxierun.Lit(" = []byte{")...)
						for b := int32(0); b < int32(int32(len(data))); b++ {
							if b > 0 {
								body = moxierun.Push(body, moxierun.Lit(",")...)
							}
							body = moxierun.Push(body, hexByteText(data[b])...)
						}
						body = moxierun.Push(body, moxierun.Lit("}\n")...)
						n++
					}
				}
				break
			}
		}
		i = j + 1
	}
	if n == 0 {
		return []byte(out)
	}

	if at := findInitBody(src); at >= 0 {

		res := make([]byte, int32(len(src))+int32(len(body)))
		_ = res
		for a := int32(0); a < at; a++ {
			res[a] = src[a]
		}
		for b := int32(0); b < int32(int32(len(body))); b++ {
			res[at+b] = body[b]
		}
		for c := at; c < int32(int32(len(src))); c++ {
			res[c+int32(int32(len(body)))] = src[c]
		}
		return []byte(res)
	}
	out = moxierun.Push(out, moxierun.Lit("\nfunc init() {\n")...)
	out = moxierun.Push(out, body...)
	out = moxierun.Push(out, moxierun.Lit("}\n")...)
	return
}

func findInitBody(src []byte) (at int32) {
	at = -1
	needle := moxierun.Lit("func init() {")
	_ = needle
	for i := int32(0); i+int32(int32(len(needle))) <= int32(int32(len(src))); i++ {
		hit := true
		_ = hit
		for j := int32(0); j < int32(int32(len(needle))); j++ {
			if src[i+j] != needle[j] {
				hit = false
				break
			}
		}
		if hit {
			return i + int32(int32(len(needle)))
		}
	}
	return -1
}

func typeCheckPkg(src []byte, name []byte, arena *runtime.Arena, pkgDir []byte) (tcOK bool) {
	shortName := []byte(name)
	_ = shortName
	for i := int32(int32(len(name)) - 1); i >= 0; i-- {
		if name[i] == '/' {
			shortName = []byte(name[i+1:])
			break
		}
	}
	src = expandEmbeds(src, []byte(pkgDir))
	src = stripUnusedConsts(src)

	src = rewriteShutdownWord(src)

	rw := mxsrc.RewriteChanMakeLiterals(src)
	_ = rw
	src = mxsrc.RewriteSliceMakeLiterals(rw)
	src = mxsrc.RewriteEdgeDecls(src)

	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) && mxsrc.LIndex(src, moxierun.Lit("__edgealloc(")) >= 0 {
		addCompileError(moxierun.Lit("edge[In, Out]{depth} is not implemented on wasm yet: the pair needs the SAB channel transport"))
	}
	src = stripDuplicatePackageClauses2(src)
	if int32(len(src)) == 0 {
		return false
	}
	cctx.parseErrors = nil
	cctx.pkgGenerics = nil
	cctx.constValMap.clear()
	cctx.bindingConsts.clear()
	cctx.tcPkgSrc = make([]byte, int32(len(src)))
	copy(cctx.tcPkgSrc, src)
	cctx.compileExportMap = scanExportPragmas(cctx.tcPkgSrc)
	file, _ := syntax.ParseBytesArena(token.NewFileBase(moxierun.Concat([]byte(name), moxierun.Lit(".mx"))), src, collectParseError, nil, 0, arena)
	_ = file

	if file == nil || int32(len(cctx.parseErrors)) > 0 {
		return false
	}

	tcDeclSaved := runtime.CurrentArena()
	_ = tcDeclSaved
	runtime.SetCurrentArena(runtime.RootArena())
	pkg := newTCPackageWithUniverse([]byte(name), []byte(shortName))
	_ = pkg
	scope := pkg.Scope
	_ = scope

	if file.PkgName != nil && int32(len(file.PkgName.Value)) != 0 {
		pkg.Name = []byte(file.PkgName.Value)
	}

	file, nsynth := injectBuiltinString(file, []byte(pkg.Name), []byte(name), arena, []byte(pkgDir))
	_ = file
	_ = nsynth
	if nsynth > 0 {

		for si := int32(0); si < nsynth && si < int32(int32(len(file.DeclList))); si++ {
			if fd, isFn := syntax.AsFuncDecl(file.DeclList[si]); isFn && fd != nil {
				cctx.synthFuncs.Set(unsafe.Pointer(fd), 1)
			}
		}
	}

	var fileScopes []fileImportScope
	_ = fileScopes
	pkgFileImportScopes(&fileScopes, scope)
	injScope := injectedImportScope(scope)
	_ = injScope
	memLine(moxierun.Lit("     tyP1"))
	for _, d := range file.DeclList {
		_ = d
		switch d.KindOf() {
		case syntax.DeclImport:

			dd, _ := syntax.AsImportDecl(d)
			if dd.Path == nil {
				continue
			}
			path := []byte(dd.Path.Value)
			if int32(len(path)) >= 2 && path[0] == '"' {
				path = []byte(path[1 : int32(len(path))-1])
			}
			if dd.LocalPkgName == nil {
				continue
			}
			localName := []byte(dd.LocalPkgName.Value)
			if moxierun.BytesEqual([]byte(localName), moxierun.Lit("_")) {
				addCompileError(moxierun.Concat(moxierun.Lit("blank imports are not supported: import "), []byte(path)))
				continue
			}
			if moxierun.BytesEqual([]byte(localName), moxierun.Lit(".")) {

				if !toolchainPackage([]byte(name)) {
					addCompileError(moxierun.Concat(moxierun.Lit("dot imports are not supported in user code: import "), []byte(path)))
				}
				continue
			}
		case syntax.DeclVar:
			dd, _ := syntax.AsVarDecl(d)
			for _, n := range dd.NameList {
				_ = n
				scope.Insert(func() types.Object {
					__moxie_recv := types.NewTCVar(pkg, []byte(n.Value), nil)
					_ = __moxie_recv
					return __moxie_recv.Object()
				}())
			}
		case syntax.DeclFunc:
			dd, _ := syntax.AsFuncDecl(d)
			if dd.Recv == nil && dd.Name != nil && !moxierun.BytesEqual([]byte(dd.Name.Value), moxierun.Lit("init")) {
				scope.Insert(func() types.Object {
					__moxie_recv := types.NewTCFunc(pkg, []byte(dd.Name.Value), nil)
					_ = __moxie_recv
					return __moxie_recv.Object()
				}())
			}
		case syntax.DeclType:
			dd, _ := syntax.AsTypeDecl(d)
			tn := types.NewTypeName(pkg, []byte(dd.Name.Value), nil)
			scope.Insert(tn.Object())
			types.NewNamed(tn, nil)
		case syntax.DeclConst:
			dd, _ := syntax.AsConstDecl(d)
			for _, n := range dd.NameList {
				_ = n
				scope.Insert(func() types.Object {
					__moxie_recv := types.NewTCConst(pkg, []byte(n.Value), nil, nil)
					_ = __moxie_recv
					return __moxie_recv.Object()
				}())
			}
		}
	}

	memLine(moxierun.Lit("     tyP2"))
	for _, d := range file.DeclList {
		_ = d
		td, ok := syntax.AsTypeDecl(d)
		_ = td
		_ = ok
		if !ok || td.Name == nil || int32(len(td.TParamList)) == 0 {
			continue
		}
		obj := scope.Lookup([]byte(td.Name.Value))
		_ = obj
		tn := types.AsTypeName(obj)
		_ = tn
		ok2 := tn != nil
		_ = ok2
		if !ok2 || tn == nil {
			continue
		}
		named := types.AsNamed(tn.Typ)
		_ = named
		ok3 := named != nil
		_ = ok3
		if !ok3 || named == nil {
			continue
		}
		for _, tp := range td.TParamList {
			_ = tp
			if tp.Name == nil || int32(len(tp.Name.Value)) == 0 {
				continue
			}
			if namedTParam(named, []byte(tp.Name.Value)) != nil {
				continue
			}
			growTypeParams(&named.TParams, types.NewTypeParam(types.NewTypeName(pkg, []byte(tp.Name.Value), nil), nil))
		}
	}

	boundAlias := mxutil.StrTab{}
	_ = boundAlias
	for pass := int32(0); pass < 8; pass++ {
		progress := false
		_ = progress
		memLine(moxierun.Lit("     tyP3"))
		for _, d := range file.DeclList {
			_ = d
			td, ok := syntax.AsTypeDecl(d)
			_ = td
			_ = ok
			if !ok || td.Name == nil || !td.Alias || td.Type.IsNil() || boundAlias.Has([]byte(td.Name.Value)) {
				continue
			}
			fs := fileScopeAt(fileScopes, injScope, declLine(d))
			_ = fs
			obj := scope.Lookup([]byte(td.Name.Value))
			_ = obj
			tn := types.AsTypeName(obj)
			_ = tn
			ok2 := tn != nil
			_ = ok2
			if !ok2 || tn == nil {
				continue
			}
			target := resolveTypeExprWithSubst(td.Type, typeByStr{}, fs)
			_ = target
			if target == nil {
				continue
			}
			if types.AsTCInterface(types.SafeUnderlying(target)) != nil {
				continue
			}
			tn.Typ = target
			boundAlias.Set([]byte(td.Name.Value), 1)
			progress = true
		}
		if !progress {
			break
		}
	}
	memLine(moxierun.Lit("     tyP4"))
	for _, d := range file.DeclList {
		_ = d
		if td, ok := syntax.AsTypeDecl(d); ok {
			if td.Alias && boundAlias.Has([]byte(td.Name.Value)) {
				continue
			}
			obj := scope.Lookup([]byte(td.Name.Value))
			_ = obj
			if tn := types.AsTypeName(obj); tn != nil && (tn != nil && tn != nil) {
				if n := types.AsNamed(tn.Typ); n != nil && (n != nil && n.Under == nil) {
					if !td.Type.IsNil() {
						under := resolveTypeExprWithSubst(td.Type, typeByStr{}, fileScopeAt(fileScopes, injScope, declLine(d)))
						_ = under
						if under != nil {
							n.Under = under
						}
					}
				}
			}
		}
	}
	var curConstGroup *syntax.Group
	_ = curConstGroup
	var prevConstValues syntax.Expr
	_ = prevConstValues
	var prevConstType syntax.Expr
	_ = prevConstType
	iotaVal := int64(-1)
	_ = iotaVal
	for constPass := int32(0); constPass < 2; constPass++ {
		curConstGroup = nil
		prevConstValues = syntax.Expr{}
		prevConstType = syntax.Expr{}
		iotaVal = int64(-1)
		memLine(moxierun.Lit("     tyP5"))
		for _, d := range file.DeclList {
			_ = d
			if cd, ok := syntax.AsConstDecl(d); ok {
				if cd.Group == nil || cd.Group != curConstGroup {
					curConstGroup = cd.Group
					iotaVal = int64(0)
					prevConstValues = syntax.Expr{}
					prevConstType = syntax.Expr{}
				} else {
					iotaVal++
				}
				valExpr := cd.Values
				_ = valExpr
				typeExpr := cd.Type
				_ = typeExpr
				if valExpr.IsNil() {
					valExpr = prevConstValues
					if typeExpr.IsNil() {
						typeExpr = prevConstType
					}
				}
				if !cd.Values.IsNil() {
					prevConstValues = cd.Values
				}
				if !cd.Type.IsNil() {
					prevConstType = cd.Type
				}
				fs := fileScopeAt(fileScopes, injScope, declLine(d))
				_ = fs
				typ := tcResolveNameInline(typeExpr, fs)
				_ = typ
				if typ == nil && !valExpr.IsNil() {

					if c := tcSelectorConst(valExpr, fs); c != nil && c.Typ != nil {
						typ = c.Typ
					}
				}
				if typ == nil && !valExpr.IsNil() {
					typ = tcInferConstTypeFromExpr(valExpr, fs)
				}
				var val types.ConstVal
				_ = val
				if !valExpr.IsNil() {
					val = tcEvalConstExpr(valExpr, fs, iotaVal)
				}
				if typ == nil && val != nil {
					typ = types.UntypedTypeOfCV(val)
				}
				for _, n := range cd.NameList {
					_ = n
					if val != nil {
						if ci := types.AsConstInt(val); ci != nil {

							saved := runtime.CurrentArena()
							_ = saved
							runtime.SetCurrentArena(runtime.RootArena())
							if cctx.constValMap.len() == 0 {
								cctx.constValMap.reserve(256)
							}
							cctx.constValMap.set([]byte(n.Value), ci.V)
							runtime.SetCurrentArena(saved)
						}
					}
					obj := scope.Lookup([]byte(n.Value))
					_ = obj
					if obj != nil {
						if c := types.AsTCConst(obj); c != nil {
							if constPass == 0 || c.Val == nil {

								if typ != nil && val != nil {
									val = types.ConvertConstLocal(val, typ)
								}
								c.Typ = typ
								c.Val = val
							}
						}
					}
				}
			}
		}
	}
	memLine(moxierun.Lit("     tyP6"))

	for _, d := range file.DeclList {
		_ = d
		vd, isVar := syntax.AsVarDecl(d)
		_ = vd
		_ = isVar
		if !isVar || vd == nil {
			continue
		}
		for __moxie_i, vn := range vd.NameList {
			_ = __moxie_i
			_ = vn
			var vi int32 = int32(__moxie_i)
			_ = vi
			ve := varInitValueExpr(vd, int32(vi))
			_ = ve
			if ve.IsNil() {
				continue
			}
			if bv, okE := evalBindingConst(ve, scope, 0); okE {
				saved := runtime.CurrentArena()
				_ = saved
				runtime.SetCurrentArena(runtime.RootArena())
				if cctx.bindingConsts.len() == 0 {
					cctx.bindingConsts.reserve(256)
				}
				cctx.bindingConsts.set([]byte(vn.Value), bv)
				runtime.SetCurrentArena(saved)
			}
		}
	}
	for _, d := range file.DeclList {
		_ = d
		if td, ok := syntax.AsTypeDecl(d); ok {
			if td.Alias && boundAlias.Has([]byte(td.Name.Value)) {
				continue
			}

			tScope := fileScopeAt(fileScopes, injScope, declLine(d))
			_ = tScope
			obj := scope.Lookup([]byte(td.Name.Value))
			_ = obj
			if obj != nil {
				if tn := types.AsTypeName(obj); tn != nil {
					named := types.AsNamed(tn.Typ)
					_ = named
					ok3 := named != nil
					_ = ok3
					if ok3 {
						if int32(len(td.TParamList)) > 0 {

							tScope = types.NewScope(tScope)
							for _, tp := range td.TParamList {
								_ = tp
								if tp.Name != nil && int32(len(tp.Name.Value)) != 0 {
									tpv := namedTParam(named, []byte(tp.Name.Value))
									_ = tpv
									if tpv == nil {
										tpv = types.NewTypeParam(types.NewTypeName(pkg, []byte(tp.Name.Value), nil), nil)
										growTypeParams(&named.TParams, tpv)
									}
									tScope.Insert(func() types.Object {
										__moxie_recv := types.NewTypeName(pkg, []byte(tp.Name.Value), tpv.Type())
										_ = __moxie_recv
										return __moxie_recv.Object()
									}())
								}
							}
						}
						typ := tcResolveNameInline(td.Type, tScope)
						_ = typ
						if typ != nil {
							named.Under = typ
						}
					}
				}
			}

			if undef := []byte(firstUnresolvedTypeName(td.Type, tScope)); int32(len(undef)) != 0 {
				addCompileError(moxierun.Concat(moxierun.Lit("undefined: "), []byte(undef)))
			}
		}
	}
	memLine(moxierun.Lit("     tyP7"))
	for _, d := range file.DeclList {
		_ = d
		if td, ok := syntax.AsTypeDecl(d); ok {
			if td.Alias && boundAlias.Has([]byte(td.Name.Value)) {
				continue
			}
			obj := scope.Lookup([]byte(td.Name.Value))
			_ = obj
			if obj != nil {
				if tn := types.AsTypeName(obj); tn != nil {
					if named := types.AsNamed(tn.Typ); named != nil {
						if iface := types.AsTCInterface(named.Underlying()); iface != nil && (int32(len(iface.Embeds)) > 0) {
							iface.Completed = false
							iface.AllMethods = nil
							iface.Complete()
						}
					}
				}
			}
		}
	}
	memLine(moxierun.Lit("     tyP8"))
	for _, d := range file.DeclList {
		_ = d
		switch d.KindOf() {
		case syntax.DeclVar:
			dd, _ := syntax.AsVarDecl(d)
			vfs := fileScopeAt(fileScopes, injScope, declLine(d))
			declared := tcResolveNameInline(dd.Type, vfs)
			if arr := types.AsArray(declared); arr != nil && (arr.Len < 0 && !dd.Values.IsNil()) {
				if cl, ok2 := syntax.AsCompositeLit(dd.Values); ok2 {
					declared = func() types.Type {
						__moxie_recv := types.NewArray(arr.Elem, int64(int32(len(cl.ElemList))))
						_ = __moxie_recv
						return __moxie_recv.Type()
					}()
				}
			}
			for __moxie_i, n := range dd.NameList {
				_ = __moxie_i
				_ = n
				var i int32 = int32(__moxie_i)
				_ = i
				typ := declared
				_ = typ
				if typ == nil {

					typ = varInitType(dd, int32(i), vfs)
				}
				if typ == nil {
					continue
				}

				if ve := varInitValueExpr(dd, int32(i)); !ve.IsNil() {
					if cv := tcEvalConstExpr(ve, vfs, -1); cv != nil {
						if ci := types.AsConstInt(cv); ci != nil {

							saved := runtime.CurrentArena()
							_ = saved
							runtime.SetCurrentArena(runtime.RootArena())
							if cctx.constValMap.len() == 0 {
								cctx.constValMap.reserve(256)
							}
							cctx.constValMap.set([]byte(n.Value), ci.V)
							runtime.SetCurrentArena(saved)
						}
					}
				}
				obj := scope.Lookup([]byte(n.Value))
				_ = obj
				if obj != nil {
					if v := types.AsTCVar(obj); v != nil && (v != nil && v.Typ == nil) {
						v.Typ = typ
					}
				}
			}
		case syntax.DeclFunc:
			dd, _ := syntax.AsFuncDecl(d)
			if dd.Recv != nil {
				argNames, allNames := recvIndexArgNames(dd.Recv.Type)
				_ = argNames
				_ = allNames
				bad := !allNames
				_ = bad
				if !bad && int32(len(argNames)) > 0 {
					bad = !recvArgsAreTypeParams(argNames, scope)
				}
				if bad {
					reportCompileError(moxierun.Lit("method receiver must name the type's type parameters: write *table[K, V], not an instantiation (*table[string, *node]); a generic type's field offsets are only known per instantiation"))
				}
			}
			if dd.Recv == nil && !moxierun.BytesEqual([]byte(dd.Name.Value), moxierun.Lit("init")) {
				if int32(len(dd.TParamList)) > 0 {

					growStrings(&cctx.pkgGenerics, []byte(dd.Name.Value))
					continue
				}
				ffs := fileScopeAt(fileScopes, injScope, declLine(d))
				_ = ffs
				sig := tcResolveFuncInline(dd.Type, ffs)
				_ = sig
				reportUndefinedSignatureTypes(dd.Type, ffs)
				obj := scope.Lookup([]byte(dd.Name.Value))
				_ = obj
				if obj != nil {
					if fn := types.AsTCFunc(obj); fn != nil && (fn != nil && sig != nil) {
						fn.Typ = sig.Type()
					}
				}
			}
		}
	}

	memLine(moxierun.Lit("     tyP9"))
	for _, d := range file.DeclList {
		_ = d
		if fd, ok := syntax.AsFuncDecl(d); ok && fd.Recv != nil {
			if recvTypeHasIndex(fd.Recv.Type) {
				rn := []byte(genericRecvTypeName(fd.Recv.Type))
				_ = rn
				if int32(len(rn)) != 0 {
					growStrings(&cctx.pkgGenerics, moxierun.ConcatN([][]byte{[]byte(rn), moxierun.Lit("."), []byte(fd.Name.Value)}))
				}
			}
			fs := fileScopeAt(fileScopes, injScope, declLine(d))
			_ = fs
			recvType := tcResolveRecvType(fd.Recv, fs)
			_ = recvType
			if recvType == nil {
				continue
			}
			sig := tcResolveFuncInlineWithRecv(fd.Type, fd.Recv, fs)
			_ = sig
			if !recvTypeHasIndex(fd.Recv.Type) {

				reportUndefinedSignatureTypes(fd.Type, fs)
			}
			fn := types.NewTCFunc(pkg, []byte(fd.Name.Value), sig.Type())
			_ = fn
			isPtr := false
			_ = isPtr
			var named *types.Named
			_ = named
			if pt := types.AsPointer(recvType); pt != nil {
				named = types.AsNamed(pt.Base)
				isPtr = true
			} else {
				named = types.AsNamed(recvType)
			}
			if named != nil {

				if named.Obj != nil && named.Obj.Pkg == nil {
					continue
				}
				if isPtr {
					fn.PtrRecv = true
				}
				named.AddMethod(fn)
			}
		}
	}
	memLine(moxierun.Lit("     tyP10"))
	for _, d := range file.DeclList {
		_ = d
		if vd, ok := syntax.AsVarDecl(d); ok {
			for __moxie_i, n := range vd.NameList {
				_ = __moxie_i
				_ = n
				var i int32 = int32(__moxie_i)
				_ = i
				obj := scope.Lookup([]byte(n.Value))
				_ = obj
				if obj == nil {
					continue
				}
				v := types.AsTCVar(obj)
				_ = v
				ok2 := v != nil
				_ = ok2
				if !ok2 || v.Typ != nil {
					continue
				}
				if !vd.Values.IsNil() {

					v.Typ = varInitType(vd, int32(i), fileScopeAt(fileScopes, injScope, declLine(d)))
				}
			}
		}
	}
	runtime.SetCurrentArena(tcDeclSaved)

	edgeAffinityFile(file, []byte(name))

	if pkg == nil {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  tcp-nilpkg "), []byte(name), moxierun.Lit("\n")}))
	}
	if file == nil {
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  tcp-nilfile "), []byte(name), moxierun.Lit("\n")}))
	}
	cctx.tcPkg = pkg
	cctx.tcFile = file
	if pkg != nil {
		cctx.tcMxh = []byte(generateMxh(pkg))
	}
	return pkg != nil && file != nil
}

func scanParse(src []byte, name []byte, arena *runtime.Arena) (file *syntax.File) {
	rw := rewriteShutdownWord(src)
	_ = rw
	rw = mxsrc.RewriteChanMakeLiterals(rw)
	rw = mxsrc.RewriteSliceMakeLiterals(rw)
	rw = stripDuplicatePackageClauses2(rw)
	if int32(len(rw)) == 0 {
		return nil
	}
	f, _ := syntax.ParseBytesArena(token.NewFileBase(moxierun.Concat([]byte(name), moxierun.Lit(".mx"))), rw, silentErrh, nil, 0, arena)
	_ = f
	return f
}

func fileHasGeneric(file *syntax.File) (ok bool) {
	memLine(moxierun.Lit("     tyP11"))
	for _, d := range file.DeclList {
		_ = d
		fd, isFn := syntax.AsFuncDecl(d)
		_ = fd
		_ = isFn
		if !isFn {
			continue
		}
		if fd.Recv == nil && fd.Name != nil && !moxierun.BytesEqual([]byte(fd.Name.Value), moxierun.Lit("init")) && int32(len(fd.TParamList)) > 0 {
			return true
		}
		if fd.Recv != nil && recvTypeHasIndex(fd.Recv.Type) {
			return true
		}
	}
	return false
}

func rootFuncDeclMap(out *declByStr) { out.reserve(4096) }

func rootScopeMap(out *scopeByStr) { out.reserve(1024) }

func ScanGenericDecls(src []byte, name []byte) {

	if cctx.scannedGeneric.Has([]byte(name)) {
		return
	}

	if cctx.scanPhase == 1 {
		own, okOwn := cctx.pkgOrder.Get([]byte(name))
		_ = own
		_ = okOwn
		last, okLast := cctx.dispLastUse.Get([]byte(name))
		_ = last
		_ = okLast
		if okOwn && okLast && last <= own {
			return
		}
	}
	sgSave := runtime.CurrentArena()
	_ = sgSave
	runtime.SetCurrentArena(runtime.RootArena())
	cctx.scannedGeneric.Set([]byte(name), 1)
	runtime.SetCurrentArena(sgSave)

	if cctx.mxhGenerics.a != nil {
		gens := cctx.mxhGenerics.setAt([]byte(name))
		_ = gens
		if gens != nil && gens.len() == 0 {
			return
		}
	}
	if cctx.genericArena == nil {

		cctx.genericArena = runtime.ArenaNew(64 * 1024 * 1024)
	}

	scan := runtime.ArenaNew(uintptr(int32(len(src)))*200 + 4*1024*1024)
	_ = scan
	scanSave := runtime.CurrentArena()
	_ = scanSave
	runtime.SetCurrentArena(scan)
	probe := scanParse(src, []byte(name), scan)
	_ = probe
	hasGeneric := probe != nil && fileHasGeneric(probe)
	_ = hasGeneric
	runtime.SetCurrentArena(scanSave)
	runtime.ArenaFree(scan)
	if !hasGeneric {
		return
	}

	genSave := runtime.CurrentArena()
	_ = genSave
	runtime.SetCurrentArena(cctx.genericArena)
	defer runtime.SetCurrentArena(genSave)
	u0 := runtime.ArenaUsed(cctx.genericArena)
	_ = u0
	file := scanParse(src, []byte(name), cctx.genericArena)
	_ = file
	if file == nil {
		return
	}
	u1 := runtime.ArenaUsed(cctx.genericArena)
	_ = u1
	shortName := []byte(name)
	_ = shortName
	for i := int32(int32(len(name)) - 1); i >= 0; i-- {
		if name[i] == '/' {
			shortName = []byte(name[i+1:])
			break
		}
	}
	thePkg := newTCPackageWithUniverse([]byte(name), []byte(shortName))
	_ = thePkg
	scope := thePkg.Scope
	_ = scope
	memLine(moxierun.Lit("     tyP12"))
	for _, d := range file.DeclList {
		_ = d
		if id, ok := syntax.AsImportDecl(d); ok {
			if id.Path == nil {
				continue
			}
			path := []byte(id.Path.Value)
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
			if id.LocalPkgName != nil {
				localName = []byte(id.LocalPkgName.Value)
			}
			if moxierun.BytesEqual([]byte(localName), moxierun.Lit("_")) {
				continue
			}
			if moxierun.BytesEqual([]byte(localName), moxierun.Lit(".")) {
				if !toolchainPackage([]byte(name)) {
					addCompileError(moxierun.Concat(moxierun.Lit("dot imports are not supported in user code: import "), []byte(path)))
					continue
				}
				if imported.Scope != nil {
					for _, n := range imported.Scope.Names() {
						_ = n
						obj := imported.Scope.Lookup([]byte(n))
						_ = obj
						if obj != nil && scope.Lookup([]byte(n)) == nil {
							scope.Insert(obj)
						}
					}
				}
				continue
			}
			if scope.Lookup([]byte(localName)) == nil {
				scope.Insert(func() types.Object {
					__moxie_recv := types.NewPkgName(thePkg, []byte(localName), imported)
					_ = __moxie_recv
					return __moxie_recv.Object()
				}())
			}
		}
	}

	regPkg := cctx.universe.Registry.Get([]byte(name))
	_ = regPkg

	var curConstGroup *syntax.Group
	_ = curConstGroup
	var prevConstValues syntax.Expr
	_ = prevConstValues
	var prevConstType syntax.Expr
	_ = prevConstType
	iotaVal := int64(-1)
	_ = iotaVal
	memLine(moxierun.Lit("     tyP13"))
	for _, d := range file.DeclList {
		_ = d
		switch d.KindOf() {
		case syntax.DeclFunc:
			dd, _ := syntax.AsFuncDecl(d)
			if dd.Recv == nil && dd.Name != nil && !moxierun.BytesEqual([]byte(dd.Name.Value), moxierun.Lit("init")) {

				if int32(len(dd.Name.Value)) > 4096 || int32(len(name)) > 4096 {
					mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("BADKEY pkg="), []byte(name), moxierun.Lit(" pkglen="), []byte(mxutil.SimpleItoa(int32(len(name)))), moxierun.Lit(" decl="), []byte(dd.Name.Value), moxierun.Lit(" decllen="), []byte(mxutil.SimpleItoa(int32(len(dd.Name.Value)))), moxierun.Lit("\n")}))
				}
				if int32(len(dd.TParamList)) > 0 {
					cctx.genericFuncDecls.set(moxierun.ConcatN([][]byte{[]byte(name), moxierun.Lit("."), []byte(dd.Name.Value)}), dd)
				} else {
					cctx.genericPkgLocalDecls.set(moxierun.ConcatN([][]byte{[]byte(name), moxierun.Lit("."), []byte(dd.Name.Value)}), dd)
				}
			}
			if dd.Recv != nil && dd.Name != nil && recvTypeHasIndex(dd.Recv.Type) {
				rn := []byte(genericRecvTypeName(dd.Recv.Type))
				_ = rn
				if int32(len(rn)) != 0 {
					cctx.genericMethodDecls.set(moxierun.ConcatN([][]byte{[]byte(name), moxierun.Lit("."), []byte(rn), moxierun.Lit("."), []byte(dd.Name.Value)}), dd)
				}
			}
			if dd.Recv == nil && dd.Name != nil {
				if scope.Lookup([]byte(dd.Name.Value)) == nil {
					if ro := regScopeLookup(regPkg, []byte(dd.Name.Value)); ro != nil {
						scope.Insert(ro)
					} else {
						scope.Insert(func() types.Object {
							__moxie_recv := types.NewTCFunc(thePkg, []byte(dd.Name.Value), nil)
							_ = __moxie_recv
							return __moxie_recv.Object()
						}())
					}
				}
			}
		case syntax.DeclType:
			dd, _ := syntax.AsTypeDecl(d)
			existing := scope.Lookup([]byte(dd.Name.Value))
			if existing == nil {
				if ro := regScopeLookup(regPkg, []byte(dd.Name.Value)); ro != nil {
					scope.Insert(ro)
					continue
				}
				tn := types.NewTypeName(thePkg, []byte(dd.Name.Value), nil)
				_ = tn
				named := types.NewNamed(tn, nil)
				_ = named
				if !dd.Type.IsNil() {
					under := resolveTypeExprWithSubst(dd.Type, typeByStr{}, scope)
					_ = under
					if under != nil {
						named.Under = under
					}
				}
				scope.Insert(tn.Object())
			} else if tn := types.AsTypeName(existing); tn != nil {
				if n := types.AsNamed(tn.Typ); n != nil && (n.Under == nil) {
					if !dd.Type.IsNil() {
						under := resolveTypeExprWithSubst(dd.Type, typeByStr{}, scope)
						_ = under
						if under != nil {
							n.Under = under
						}
					}
				}
			}
		case syntax.DeclConst:
			dd, _ := syntax.AsConstDecl(d)

			if dd.Group == nil || dd.Group != curConstGroup {
				curConstGroup = dd.Group
				iotaVal = int64(0)
				prevConstValues = syntax.Expr{}
				prevConstType = syntax.Expr{}
			} else {
				iotaVal++
			}
			valExpr := dd.Values
			typeExpr := dd.Type
			if valExpr.IsNil() {
				valExpr = prevConstValues
				if typeExpr.IsNil() {
					typeExpr = prevConstType
				}
			}
			if !dd.Values.IsNil() {
				prevConstValues = dd.Values
			}
			if !dd.Type.IsNil() {
				prevConstType = dd.Type
			}
			typ := tcResolveNameInline(typeExpr, scope)
			if typ == nil && !valExpr.IsNil() {

				if c := tcSelectorConst(valExpr, scope); c != nil && c.Typ != nil {
					typ = c.Typ
				}
			}
			if typ == nil && !valExpr.IsNil() {
				typ = tcInferConstTypeFromExpr(valExpr, scope)
			}
			var val types.ConstVal
			if !valExpr.IsNil() {
				val = tcEvalConstExpr(valExpr, scope, iotaVal)
			}
			if typ == nil && val != nil {
				typ = types.UntypedTypeOfCV(val)
			}
			if typ != nil && val != nil {
				val = types.ConvertConstLocal(val, typ)
			}
			for _, cn := range dd.NameList {
				_ = cn
				if scope.Lookup([]byte(cn.Value)) == nil {
					if ro := regScopeLookup(regPkg, []byte(cn.Value)); ro != nil {
						scope.Insert(ro)
					} else {
						scope.Insert(func() types.Object {
							__moxie_recv := types.NewTCConst(thePkg, []byte(cn.Value), typ, val)
							_ = __moxie_recv
							return __moxie_recv.Object()
						}())
					}
				}
			}
		case syntax.DeclVar:
			dd, _ := syntax.AsVarDecl(d)

			var declType types.Type
			if !dd.Type.IsNil() {
				declType = resolveTypeExprWithSubst(dd.Type, typeByStr{}, scope)
			}
			for __moxie_i, vn := range dd.NameList {
				_ = __moxie_i
				_ = vn
				var i int32 = int32(__moxie_i)
				_ = i
				if scope.Lookup([]byte(vn.Value)) == nil {
					if ro := regScopeLookup(regPkg, []byte(vn.Value)); ro != nil {
						scope.Insert(ro)
					} else if declType != nil {
						scope.Insert(func() types.Object {
							__moxie_recv := types.NewTCVar(thePkg, []byte(vn.Value), declType)
							_ = __moxie_recv
							return __moxie_recv.Object()
						}())
					} else {

						scope.Insert(func() types.Object {
							__moxie_recv := types.NewTCVar(thePkg, []byte(vn.Value), varInitType(dd, int32(i), scope))
							_ = __moxie_recv
							return __moxie_recv.Object()
						}())
					}
				}
			}
		}
	}
	cctx.genericPkgScopes.set([]byte(name), scope)
	u2 := runtime.ArenaUsed(cctx.genericArena)
	_ = u2
	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  genscan "), []byte(name), moxierun.Lit(" src="), []byte(simpleItoa(int32(int32(len(src)) >> 10))), moxierun.Lit("KB parse="), []byte(simpleItoa(int32((u1 - u0) >> 10))), moxierun.Lit("KB scope="), []byte(simpleItoa(int32((u2 - u1) >> 10))), moxierun.Lit("KB tot="), []byte(simpleItoa(int32(u2 >> 20))), moxierun.Lit("MB\n")}))
}

func recvTypeHasIndex(t syntax.Expr) (ok bool) {
	switch t.KindOf() {
	case syntax.ExprOperation:
		tt, _ := syntax.AsOperation(t)
		if tt.Y.IsNil() {
			return recvTypeHasIndex(tt.X)
		}
	case syntax.ExprIndex:
		return true
	case syntax.ExprList:
		tt, _ := syntax.AsListExpr(t)
		for _, e := range tt.ElemList {
			_ = e
			if recvTypeHasIndex(e) {
				return true
			}
		}
	}
	return false
}

func recvIndexArgNames(t syntax.Expr) (names strlist, ok bool) {
	switch t.KindOf() {
	case syntax.ExprOperation:
		tt, _ := syntax.AsOperation(t)
		if tt.Y.IsNil() {
			return recvIndexArgNames(tt.X)
		}
	case syntax.ExprIndex:
		tt, _ := syntax.AsIndexExpr(t)
		switch tt.Index.KindOf() {
		case syntax.ExprList:
			in, _ := syntax.AsListExpr(tt.Index)
			for _, a := range in.ElemList {
				_ = a
				n, isName := syntax.AsName(a)
				_ = n
				_ = isName
				if !isName {
					return moxierun.Clone(names), false
				}
				names.add([]byte(n.Value))
			}
			return moxierun.Clone(names), true
		default:
			n, isName := syntax.AsName(tt.Index)
			if !isName {
				return moxierun.Clone(names), false
			}
			names.add([]byte(n.Value))
			return moxierun.Clone(names), true
		}
	}
	return moxierun.Clone(names), true
}

func recvArgsAreTypeParams(names strlist, scope *types.Scope) (ok bool) {
	for i := int32(0); i < int32(len(names)); i++ {
		if scope == nil {

			return true
		}
		tn := types.AsTypeName(scope.Lookup([]byte(names[i])))
		_ = tn
		if tn == nil {

			if cctx.universe != nil && cctx.universe.Scope != nil {
				tn = types.AsTypeName(cctx.universe.Scope.Lookup([]byte(names[i])))
			}
		}
		if tn == nil {

			continue
		}
		if types.AsTypeParam(tn.Typ) == nil {

			return false
		}
	}
	return true
}

func recvIndexArgsAreTypeParams(t syntax.Expr) (ok bool) {
	switch t.KindOf() {
	case syntax.ExprOperation:
		tt, _ := syntax.AsOperation(t)
		if tt.Y.IsNil() {
			return recvIndexArgsAreTypeParams(tt.X)
		}
	case syntax.ExprIndex:
		tt, _ := syntax.AsIndexExpr(t)
		switch tt.Index.KindOf() {
		case syntax.ExprList:
			in, _ := syntax.AsListExpr(tt.Index)
			for _, a := range in.ElemList {
				_ = a
				if _, isName := syntax.AsName(a); !isName {
					return false
				}
			}
		default:
			if _, isName := syntax.AsName(tt.Index); !isName {
				return false
			}
		}
		return true
	}
	return true
}

func genericRecvTypeName(t syntax.Expr) (name []byte) {
	switch t.KindOf() {
	case syntax.ExprOperation:
		tt, _ := syntax.AsOperation(t)
		if tt.Y.IsNil() {
			return []byte(genericRecvTypeName(tt.X))
		}
	case syntax.ExprIndex:
		tt, _ := syntax.AsIndexExpr(t)
		return []byte(genericRecvTypeName(tt.X))
	case syntax.ExprName:
		tt, _ := syntax.AsName(t)
		return []byte(tt.Value)
	}
	return moxierun.Lit("")
}

func regScopeLookup(regPkg *types.TCPackage, n []byte) (o types.Object) {
	if regPkg == nil || regPkg.Scope == nil {
		return nil
	}
	return regPkg.Scope.Lookup([]byte(n))
}

func TypeCheckOnly(src []byte, name []byte, mxhPath []byte, pkgDir []byte) {
	if runtime.SovCheckpoint() {
		interruptNow()
	}
	memLine(moxierun.Concat(moxierun.Lit("   tc-in "), []byte(name)))
	cctx.scanPhase = 1

	cctx.compileErrors = nil
	arenaSize := uintptr(int32(len(src))) * 50
	_ = arenaSize
	if arenaSize < 4*1024*1024 {
		arenaSize = 4 * 1024 * 1024
	}
	arena := runtime.ArenaNew(arenaSize)
	_ = arena

	tcSave := runtime.CurrentArena()
	_ = tcSave
	runtime.SetCurrentArena(arena)
	if typeCheckPkg(src, []byte(name), arena, []byte(pkgDir)) {

		mxhData := []byte(cctx.tcMxh)
		_ = mxhData
		cctx.tcPkg = nil
		cctx.tcFile = nil
		runtime.SetCurrentArena(tcSave)

		if dumpDir := []byte(getenv(moxierun.Lit("MOXIE_DUMP_MXH"))); int32(len(dumpDir)) != 0 && int32(len(mxhData)) > 0 {
			cacheWrite([]byte(mxutil.JoinPath([]byte(dumpDir), moxierun.Concat([]byte(safeName([]byte(name))), moxierun.Lit(".mxh")))), []byte(mxhData))
		}
		if int32(len(mxhPath)) != 0 && int32(len(mxhData)) > 0 {

			cacheWrite([]byte(mxhPath), []byte(mxhData))
		} else if int32(len(mxhPath)) != 0 {

			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  tc-EMPTY-MXH "), []byte(name), moxierun.Lit(" not written\n")}))
		}

	} else {
		runtime.SetCurrentArena(tcSave)
		mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  tc-FAIL "), []byte(name), moxierun.Lit(" perr="), []byte(simpleItoa(int32(int32(len(cctx.parseErrors))))), moxierun.Lit(" cerr="), []byte(simpleItoa(int32(int32(len(cctx.compileErrors))))), moxierun.Lit("\n")}))
		for i := int32(0); i < int32(int32(len(cctx.parseErrors))) && i < 3; i++ {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    perr: "), []byte(cctx.parseErrors[i]), moxierun.Lit("\n")}))
		}
		for i := int32(0); i < int32(int32(len(cctx.compileErrors))) && i < 3; i++ {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("    cerr: "), []byte(cctx.compileErrors[i]), moxierun.Lit("\n")}))
		}
	}
	ScanGenericDecls(src, []byte(name))
	runtime.ArenaFree(arena)
	memLine(moxierun.Concat(moxierun.Lit("   tc-out "), []byte(name)))
}

func CompileToIR(src []byte, name []byte, triple []byte, pkgDir []byte) (s []byte) {

	if runtime.SovCheckpoint() {
		interruptNow()
	}
	cctx.compileTargetTriple = []byte(triple)
	cctx.curPkgPath = []byte(name)
	cctx.scanPhase = 2
	for i := int32(0); i < cctx.constErrN; i++ {
		if moxierun.BytesEqual([]byte(cctx.constErrPkg[i]), []byte(name)) {
			return []byte(moxierun.Concat([]byte(moxierun.Concat(moxierun.Lit(";"), moxierun.Lit("moxie: "))), []byte(cctx.constErrMsg[i])))
		}
	}
	scanEmbedPragmas(src, []byte(cctx.compilePkgDir))
	scanLinkdataPragmas(src)
	cctx.linknameMap = scanLinknameMap(src)
	cctx.externGlobals = scanExternGlobals(src)
	scanWasmImportMap(src, []byte(name), &cctx.wasmImportMap)

	compileArenaSize := uintptr(int32(len(src))) * 64
	_ = compileArenaSize
	if compileArenaSize < 16*1024*1024 {
		compileArenaSize = 16 * 1024 * 1024
	}
	if compileArenaSize > 128*1024*1024 {
		compileArenaSize = 128 * 1024 * 1024
	}

	cctx.compileErrors = nil

	ScanGenericDecls(src, []byte(name))
	memLine(moxierun.Concat(moxierun.Lit("   ci-pre "), []byte(name)))

	runtime.ResetBigAllocs()
	arena := runtime.ArenaNew(compileArenaSize)
	_ = arena

	cctx.compileArena = arena
	cSave := runtime.CurrentArena()
	_ = cSave
	runtime.SetCurrentArena(arena)
	if !typeCheckPkg(src, []byte(name), arena, []byte(pkgDir)) {
		cctx.tcPkg = nil
		cctx.tcFile = nil
	}
	pkg := cctx.tcPkg
	_ = pkg
	file := cctx.tcFile
	_ = file
	memLine(moxierun.Concat(moxierun.Lit("   ci-tc "), []byte(name)))

	regLive := false
	_ = regLive
	prevReg := (*types.TCPackage)(nil)
	_ = prevReg
	if pkg != nil && cctx.universe != nil && cctx.universe.Registry != nil {
		saveReg := runtime.CurrentArena()
		_ = saveReg
		runtime.SetCurrentArena(runtime.RootArena())
		keyReg := []byte(rootCopyStr([]byte(name)))
		_ = keyReg
		prevReg = cctx.universe.Registry.Get([]byte(keyReg))
		cctx.universe.Registry.Set([]byte(keyReg), pkg)
		regTrace(moxierun.Lit("new-live"), []byte(name), pkg)
		runtime.SetCurrentArena(saveReg)
		regLive = true
	}

	if pkg != nil && file != nil {

		var mxhKept []byte
		_ = mxhKept
		keepStrInto(&mxhKept, []byte(cctx.tcMxh))
		runtime.SetCurrentArena(cSave)

		cctx.lastMxhData = []byte(mxhKept)
		runtime.SetCurrentArena(arena)
	}
	runtime.SetCurrentArena(cSave)
	if file == nil {
		res := []byte(parseErrorReport())
		_ = res
		resCopy := make([]byte, int32(len(res)))
		_ = resCopy
		copy(resCopy, res)
		if regLive {
			regTrace(moxierun.Lit("del-live"), []byte(name), pkg)
			regRestoreLive([]byte(name), prevReg)
		}
		runtime.ArenaFree(arena)
		cctx.compileArena = nil
		cctx.localTypeReg.clear()
		cctx.localTypeTag.clear()
		return []byte(resCopy)
	}

	runtime.SetCurrentArena(arena)
	mxutil.WriteStr(2, moxierun.Lit("    SSA build\n"))
	prog := NewSSAProgram()
	_ = prog
	ssaPkg := prog.CreatePackage(pkg, []*syntax.File{file})
	_ = ssaPkg

	nfn, nbody := int32(0), int32(0)
	_ = nfn
	_ = nbody
	for mi9 := int32(0); mi9 < ssaPkg.Members.n; mi9++ {
		mem := ssaPkg.Members.vals[mi9]
		_ = mem
		if fn := (*SSAFunction)(memberFunc(mem)); fn != nil {
			nfn++
			if ssaPkg.HasBody([]byte(fn.name)) {
				nbody++
			}
		}
	}
	memLine(moxierun.ConcatN([][]byte{moxierun.Lit("   ci-ssa "), []byte(name), moxierun.Lit(" members="), []byte(simpleItoa(ssaPkg.Members.len())), moxierun.Lit(" fn="), []byte(simpleItoa(nfn)), moxierun.Lit(" bodies="), []byte(simpleItoa(nbody))}))

	if ssaPkg.Pkg != nil && moxierun.BytesEqual([]byte(ssaPkg.Pkg.Name), moxierun.Lit("main")) && ssaPkg.HasBody(moxierun.Lit("main")) {
		if mf := (*SSAFunction)(ssaPkg.Func(moxierun.Lit("main"))); mf != nil && mf.Blocks == nil {
			ssaPkg.BuildBody(moxierun.Lit("main"))
		}
	}
	checkTerminationSelects(ssaPkg)
	if int32(len(cctx.compileErrors)) > 0 {

		var errSegs strlist
		_ = errSegs
		for _, ce := range cctx.compileErrors {
			_ = ce
			errSegs.add(moxierun.ConcatN([][]byte{moxierun.Lit("; "), []byte(ce), moxierun.Lit("\n")}))
		}

		cctx.compileErrors = nil
		res := []byte(joinStrs(errSegs))
		_ = res
		runtime.SetCurrentArena(cSave)
		resCopy := make([]byte, int32(len(res)))
		_ = resCopy
		copy(resCopy, res)
		if regLive {
			regTrace(moxierun.Lit("del-live"), []byte(name), pkg)
			regRestoreLive([]byte(name), prevReg)
		}
		runtime.ArenaFree(arena)
		cctx.compileArena = nil
		cctx.localTypeReg.clear()
		cctx.localTypeTag.clear()
		return []byte(resCopy)
	}

	emitter := &irEmitter{}
	_ = emitter
	emitter.init(ssaPkg, []byte(triple), int32(int32(len(cctx.tcPkgSrc))))
	mxutil.WriteStr(2, moxierun.Lit("    IR emit\n"))
	if int32(len(cctx.irOutputFile)) != 0 {

		runtime.SetCurrentArena(cSave)
		f, ferr := os.Create(cctx.irOutputFile)
		_ = f
		_ = ferr
		runtime.SetCurrentArena(arena)
		if ferr == nil {
			emitter.outFile = f
		} else {
			mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("IR FILE CREATE FAILED: "), []byte(ferr.Error()), moxierun.Lit("\n")}))
		}
	}
	ir := []byte(emitIR(emitter))
	_ = ir

	runtime.SovDrainCompactions(8)
	if emitter.outFile != nil {
		emitter.outFile.Close()
		emitter.outFile = nil
	}

	if int32(len(cctx.compileErrors)) > 0 {
		var errSegs strlist
		_ = errSegs
		for _, ce := range cctx.compileErrors {
			_ = ce
			errSegs.add(moxierun.ConcatN([][]byte{moxierun.Lit("; "), []byte(ce), moxierun.Lit("\n")}))
		}
		cctx.compileErrors = nil
		res := []byte(joinStrs(errSegs))
		_ = res
		runtime.SetCurrentArena(cSave)
		resCopy := make([]byte, int32(len(res)))
		_ = resCopy
		copy(resCopy, res)
		if regLive {
			regTrace(moxierun.Lit("del-live"), []byte(name), pkg)
			regRestoreLive([]byte(name), prevReg)
		}
		runtime.ArenaFree(arena)
		cctx.compileArena = nil
		cctx.localTypeReg.clear()
		cctx.localTypeTag.clear()
		return []byte(resCopy)
	}

	runtime.SetCurrentArena(cSave)
	var result []byte
	_ = result
	if int32(len(ir)) > 0 {
		heapIR := make([]byte, int32(len(ir)))
		_ = heapIR
		copy(heapIR, ir)
		result = heapIR
	}

	if regLive {
		regTrace(moxierun.Lit("del-live"), []byte(name), pkg)
		regRestoreLive([]byte(name), prevReg)
	}
	runtime.ArenaFree(arena)
	cctx.compileArena = nil
	cctx.localTypeReg.clear()
	cctx.localTypeTag.clear()
	memLine(moxierun.Concat(moxierun.Lit("   ci-free "), []byte(name)))
	return []byte(result)
}

func tcInferTypeFromExpr(e syntax.Expr, scope *types.Scope) (t types.Type) {
	switch e.KindOf() {
	case syntax.ExprBasicLit:
		ex, _ := syntax.AsBasicLit(e)
		switch ex.Kind {
		case token.StringLit:
			return types.Typ[types.TCString].Type()
		case token.IntLit:
			return types.Typ[types.Int32].Type()
		case token.FloatLit:
			return types.Typ[types.Float64].Type()
		}
	case syntax.ExprName:
		ex, _ := syntax.AsName(e)
		if moxierun.BytesEqual([]byte(ex.Value), moxierun.Lit("true")) || moxierun.BytesEqual([]byte(ex.Value), moxierun.Lit("false")) {
			return types.Typ[types.Bool].Type()
		}
		if t0 := tcResolveNameInline(e, scope); t0 != nil {
			return t0
		}

		if scope != nil {
			if _, obj := scope.LookupParent([]byte(ex.Value)); obj != nil {
				if tv := types.AsTCVar(obj); tv != nil {
					return tv.Typ
				}
			}
		}
		return nil
	case syntax.ExprCall:
		ex, _ := syntax.AsCallExpr(e)

		if sel, ok := syntax.AsSelectorExpr(ex.Fun); ok {
			if pg, ok2 := syntax.AsName(sel.X); ok2 && moxierun.BytesEqual([]byte(pg.Value), moxierun.Lit("unsafe")) {
				switch {
				case moxierun.BytesEqual([]byte(sel.Sel.Value), moxierun.Lit("Sizeof")), moxierun.BytesEqual([]byte(sel.Sel.Value), moxierun.Lit("Alignof")), moxierun.BytesEqual([]byte(sel.Sel.Value), moxierun.Lit("Offsetof")):

					if cctx.universe != nil && cctx.universe.Uintptr != nil && cctx.universe.Uintptr.Typ != nil {
						return cctx.universe.Uintptr.Typ
					}
					return types.Typ[types.Uintptr].Type()
				}
			}
		}
		resolved := tcResolveNameInline(ex.Fun, scope)
		if resolved != nil {
			return resolved
		}
		return tcResolveFuncReturn(ex.Fun, scope)
	case syntax.ExprSelector:
		ex, _ := syntax.AsSelectorExpr(e)

		if pkgName, ok := syntax.AsName(ex.X); ok && scope != nil {
			_, pkgObj := scope.LookupParent([]byte(pkgName.Value))
			_ = pkgObj
			if pn := types.AsPkgName(pkgObj); pn != nil && (pn != nil && pn.Imported != nil) {
				if obj := pn.Imported.Scope.Lookup([]byte(ex.Sel.Value)); obj != nil {
					return types.ObjectType(obj)
				}
			}
		}
		return nil
	case syntax.ExprParen:
		ex, _ := syntax.AsParenExpr(e)
		return tcInferTypeFromExpr(ex.X, scope)
	case syntax.ExprCompositeLit:
		ex, _ := syntax.AsCompositeLit(e)
		tt := tcResolveNameInline(ex.Type, scope)
		if arr := types.AsArray(tt); arr != nil && (arr.Len < 0) {
			return func() types.Type {
				__moxie_recv := types.NewArray(arr.Elem, int64(int32(len(ex.ElemList))))
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
		return tt
	case syntax.ExprOperation:
		ex, _ := syntax.AsOperation(e)
		if ex.Y.IsNil() {
			if ex.Op == token.And {
				return func() types.Type {
					__moxie_recv := types.NewPointer(tcInferTypeFromExpr(ex.X, scope))
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
			}
			if ex.Op == token.Mul {
				if p := types.AsPointer(types.SafeUnderlying(tcInferTypeFromExpr(ex.X, scope))); p != nil {
					return p.Base
				}
				return nil
			}
			if ex.Op == token.Not {
				return types.Typ[types.Bool].Type()
			}

			return tcInferTypeFromExpr(ex.X, scope)
		}
	}
	return nil
}

func tcInferConstTypeFromExpr(e syntax.Expr, scope *types.Scope) (t types.Type) {
	if bl, ok := syntax.AsBasicLit(e); ok {
		switch bl.Kind {
		case token.IntLit:
			return types.Typ[types.UntypedInt].Type()
		case token.FloatLit:
			return types.Typ[types.UntypedFloat].Type()
		}
	}
	if n, ok := syntax.AsName(e); ok && (moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("true")) || moxierun.BytesEqual([]byte(n.Value), moxierun.Lit("false"))) {
		return types.Typ[types.UntypedBool].Type()
	}

	if n, ok2 := syntax.AsName(e); ok2 && scope != nil {
		if _, obj := scope.LookupParent([]byte(n.Value)); obj != nil {
			if c := types.AsTCConst(obj); c != nil && (c != nil && c.Typ != nil) {
				return c.Typ
			}
		}
	}
	if _, ok3 := syntax.AsSelectorExpr(e); ok3 {
		if c := tcSelectorConst(e, scope); c != nil && c.Typ != nil {
			return c.Typ
		}
	}

	if op, ok := syntax.AsOperation(e); ok && !op.Y.IsNil() {
		switch op.Op {
		case token.Eql, token.Neq, token.Lss, token.Leq, token.Gtr, token.Geq, token.OrOr, token.AndAnd:
			return nil
		}
		xt := tcInferConstTypeFromExpr(op.X, scope)
		_ = xt
		yt := tcInferConstTypeFromExpr(op.Y, scope)
		_ = yt
		xtu := !constTypeIsTyped(xt)
		_ = xtu
		ytu := !constTypeIsTyped(yt)
		_ = ytu
		if !xtu && ytu {
			return xt
		}
		if !ytu && xtu {
			return yt
		}
		if !xtu && !ytu {
			return xt
		}
		return nil
	}
	return tcInferTypeFromExpr(e, scope)
}

func constTypeIsTyped(t types.Type) (ok bool) {
	if t == nil {
		return false
	}
	if b := types.AsBasic(types.SafeUnderlying(t)); b != nil && (b.Info&types.IsUntyped != 0) {
		return false
	}
	return true
}

func varInitValueExpr(d *syntax.VarDecl, i int32) (e syntax.Expr) {
	if d == nil || d.Values.IsNil() {
		return e
	}
	e = d.Values
	if le, isList := syntax.AsListExpr(e); isList {
		if i >= int32(int32(len(le.ElemList))) {
			return syntax.Expr{}
		}
		return le.ElemList[i]
	}
	if int32(int32(len(d.NameList))) != 1 {
		return syntax.Expr{}
	}
	return e
}

func varInitType(d *syntax.VarDecl, i int32, scope *types.Scope) (t types.Type) {
	if d.Values.IsNil() {
		return nil
	}
	e := d.Values
	_ = e
	if le, isList := syntax.AsListExpr(e); isList {
		if int32(int32(len(le.ElemList))) != int32(int32(len(d.NameList))) || i >= int32(int32(len(le.ElemList))) {
			return nil
		}
		e = le.ElemList[i]
	} else if int32(int32(len(d.NameList))) != 1 {

		return nil
	}
	return varInitExprType(e, scope)
}

func varInitExprType(e syntax.Expr, scope *types.Scope) (t types.Type) {
	switch e.KindOf() {
	case syntax.ExprCall:
		ex, _ := syntax.AsCallExpr(e)
		if id, ok := syntax.AsName(ex.Fun); ok && (moxierun.BytesEqual([]byte(id.Value), moxierun.Lit("len")) || moxierun.BytesEqual([]byte(id.Value), moxierun.Lit("cap"))) {
			return types.Typ[types.Int32].Type()
		}
	case syntax.ExprBasicLit:
		ex, _ := syntax.AsBasicLit(e)
		if ex.Kind == token.RuneLit {

			return types.Typ[types.Int32].Type()
		}
	case syntax.ExprOperation:

		op, _ := syntax.AsOperation(e)
		switch op.Op {
		case token.Eql, token.Neq, token.Lss, token.Leq, token.Gtr, token.Geq, token.AndAnd, token.OrOr:
			return types.Typ[types.Bool].Type()
		}

		if op.Y.IsNil() {
			switch op.Op {
			case token.And:

				if lt := varInitExprType(op.X, scope); lt != nil {
					if u := untypedType(lt); !u {
						return func() types.Type {
							__moxie_recv := types.NewPointer(lt)
							_ = __moxie_recv
							return __moxie_recv.Type()
						}()
					}
				}
				return nil
			case token.Mul:

				if p := types.AsPointer(types.SafeUnderlying(varInitExprType(op.X, scope))); p != nil {
					return p.Base
				}
				return nil
			}
		}

		if lt := varInitExprType(op.X, scope); lt != nil && !untypedType(lt) && tcEvalConstExpr(op.X, scope, -1) == nil {
			return lt
		}
		if rt := varInitExprType(op.Y, scope); rt != nil && !untypedType(rt) && tcEvalConstExpr(op.Y, scope, -1) == nil {
			return rt
		}
	}
	t = tcInferConstTypeFromExpr(e, scope)
	if t == nil {

		if cv := tcEvalConstExpr(e, scope, -1); cv != nil {
			t = types.UntypedTypeOfCV(cv)
		}
	}
	return defaultTypedVar(t)
}

func untypedType(t types.Type) (ok bool) {
	b := types.AsBasic(types.SafeUnderlying(t))
	_ = b
	return b != nil && b.Info&types.IsUntyped != 0
}

func tcResolveFuncReturn(e syntax.Expr, scope *types.Scope) (t types.Type) {
	var obj types.Object
	_ = obj
	switch e.KindOf() {
	case syntax.ExprName:
		ex, _ := syntax.AsName(e)
		if scope != nil {
			_, obj = scope.LookupParent([]byte(ex.Value))
		}
	case syntax.ExprSelector:
		ex, _ := syntax.AsSelectorExpr(e)
		pkgName, ok1 := syntax.AsName(ex.X)
		if !ok1 {
			return nil
		}
		if scope != nil {
			_, pkgObj := scope.LookupParent([]byte(pkgName.Value))
			_ = pkgObj
			if pn := types.AsPkgName(pkgObj); pn != nil && (pn != nil && pn.Imported != nil) {
				obj = pn.Imported.Scope.Lookup([]byte(ex.Sel.Value))
			}
		}
		if obj == nil {
			if imp := cctx.universe.LookupByName([]byte(pkgName.Value)); imp != nil {
				obj = imp.Scope.Lookup([]byte(ex.Sel.Value))
			}
		}
	}
	if obj == nil {
		return nil
	}
	if c := types.AsTCConst(obj); c != nil {
		if c.Typ != nil {
			return c.Typ
		}
		if c.Val != nil {
			return types.UntypedTypeOfCV(c.Val)
		}
		return nil
	}
	fn := types.AsTCFunc(obj)
	_ = fn
	ok := fn != nil
	_ = ok
	if !ok {
		return nil
	}
	sig := types.AsSignature(fn.Typ)
	_ = sig
	ok = sig != nil
	if !ok || sig.Results == nil || sig.Results.Len() == 0 {
		return nil
	}

	if sig.Results.Len() == 1 {
		if v := sig.Results.At(0); v != nil {
			return v.Typ
		}
		return nil
	}
	for i := int32(0); i < sig.Results.Len(); i++ {
		if sig.Results.At(i) == nil {
			return nil
		}
	}
	return func() types.Type {
		__moxie_recv := types.NewTuple(sig.Results.Vars...)
		_ = __moxie_recv
		return __moxie_recv.Type()
	}()
}

func compileTargetArch() (s []byte) {
	if mxutil.HasPrefix([]byte(cctx.compileTargetTriple), moxierun.Lit("x86_64")) {
		return moxierun.Lit("amd64")
	}
	if mxutil.HasPrefix([]byte(cctx.compileTargetTriple), moxierun.Lit("aarch64")) {
		return moxierun.Lit("arm64")
	}
	if mxutil.HasPrefix([]byte(cctx.compileTargetTriple), moxierun.Lit("wasm32")) {
		return moxierun.Lit("wasm")
	}
	return moxierun.Lit("amd64")
}

func compileTargetOS() (s []byte) {
	if mxsrc.LIndexByte([]byte(cctx.compileTargetTriple), '-') >= 0 {
		rest := []byte(cctx.compileTargetTriple[mxsrc.LIndexByte([]byte(cctx.compileTargetTriple), '-')+1:])
		_ = rest
		if mxsrc.LIndexByte([]byte(rest), '-') >= 0 {
			osName := []byte(rest[mxsrc.LIndexByte([]byte(rest), '-')+1:])
			_ = osName
			if mxutil.HasPrefix([]byte(osName), moxierun.Lit("linux")) {
				return moxierun.Lit("linux")
			}
			if mxutil.HasPrefix([]byte(osName), moxierun.Lit("darwin")) {
				return moxierun.Lit("darwin")
			}
			if mxutil.HasPrefix([]byte(osName), moxierun.Lit("js")) || mxutil.HasPrefix([]byte(osName), moxierun.Lit("wasi")) {
				return moxierun.Lit("js")
			}
		}
	}
	return moxierun.Lit("linux")
}

func resolveArrayLenFromSrc(p token.Pos, cmap int64ByStr) (n int64) {
	line := p.Line()
	_ = line
	col := p.Col()
	_ = col
	if line == 0 || col == 0 || moxierun.BytesEqual(cctx.tcPkgSrc, nil) {
		return -1
	}
	var off int32 = 0
	_ = off
	curLine := uint32(1)
	_ = curLine
	for off < int32(len(cctx.tcPkgSrc)) && curLine < line {
		if cctx.tcPkgSrc[off] == '\n' {
			curLine++
		}
		off++
	}
	off += int32(col) - 1
	if off >= int32(len(cctx.tcPkgSrc)) || cctx.tcPkgSrc[off] != '[' {
		return -1
	}
	off++
	for off < int32(len(cctx.tcPkgSrc)) && cctx.tcPkgSrc[off] == ' ' {
		off++
	}
	var start int32 = off
	_ = start
	for off < int32(len(cctx.tcPkgSrc)) {
		c := cctx.tcPkgSrc[off]
		_ = c
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
			off++
		} else {
			break
		}
	}
	if off == start {
		return -1
	}
	name := moxierun.Reslice(cctx.tcPkgSrc, int32(start), int32(off))
	_ = name
	if v, ok := cmap.get([]byte(name)); ok {
		if off < int32(len(cctx.tcPkgSrc)) && cctx.tcPkgSrc[off] == '+' {
			off++
			for off < int32(len(cctx.tcPkgSrc)) && cctx.tcPkgSrc[off] == ' ' {
				off++
			}
			var numStart int32 = off
			_ = numStart
			for off < int32(len(cctx.tcPkgSrc)) && cctx.tcPkgSrc[off] >= '0' && cctx.tcPkgSrc[off] <= '9' {
				off++
			}
			if off > numStart {
				addend := int64(0)
				_ = addend
				for i := int32(numStart); i < off; i++ {
					addend = addend*10 + int64(cctx.tcPkgSrc[i]-'0')
				}
				return v + addend
			}
		}
		return v
	}
	n = int64(0)
	isNum := true
	_ = isNum
	for i := int32(start); i < off; i++ {
		c := cctx.tcPkgSrc[i]
		_ = c
		if c >= '0' && c <= '9' {
			n = n*10 + int64(c-'0')
		} else {
			isNum = false
			break
		}
	}
	if isNum && off > start {
		for off < int32(len(cctx.tcPkgSrc)) && (cctx.tcPkgSrc[off] == ' ' || cctx.tcPkgSrc[off] == '\t') {
			off++
		}
		if off+2 < int32(len(cctx.tcPkgSrc)) && cctx.tcPkgSrc[off] == '<' && cctx.tcPkgSrc[off+1] == '<' {
			off += 2
			for off < int32(len(cctx.tcPkgSrc)) && (cctx.tcPkgSrc[off] == ' ' || cctx.tcPkgSrc[off] == '\t') {
				off++
			}
			shiftVal := resolveLocalConst(cctx.tcPkgSrc, off, cmap)
			_ = shiftVal
			if shiftVal >= 0 {
				return n << uint32(shiftVal)
			}
		}
		return n
	}
	return -1
}

func resolveLocalConst(src []byte, off int32, cmap int64ByStr) (n int64) {
	start := off
	_ = start
	for off < int32(len(src)) && ((src[off] >= 'a' && src[off] <= 'z') || (src[off] >= 'A' && src[off] <= 'Z') || (src[off] >= '0' && src[off] <= '9') || src[off] == '_') {
		off++
	}
	if off == start {
		return -1
	}
	name := moxierun.Reslice(src, int32(start), int32(off))
	_ = name
	if v, ok := cmap.get([]byte(name)); ok {
		return v
	}
	n = int64(0)
	isNum := true
	_ = isNum
	for i := start; i < off; i++ {
		if src[i] >= '0' && src[i] <= '9' {
			n = n*10 + int64(src[i]-'0')
		} else {
			isNum = false
			break
		}
	}
	if isNum {
		return n
	}
	cname := moxierun.ConcatN([][]byte{moxierun.Lit("const "), []byte(name), moxierun.Lit(" = ")})
	_ = cname
	cb := []byte(cname)
	_ = cb
	for i := int32(0); i <= int32(int32(len(src)))-int32(int32(len(cb))); i++ {
		if moxierun.BytesEqual(moxierun.Reslice(src, int32(i), int32(i+int32(int32(len(cb))))), cname) {
			valOff := i + int32(int32(len(cb)))
			_ = valOff
			val := int64(0)
			_ = val
			found := false
			_ = found
			for valOff < int32(int32(len(src))) && src[valOff] >= '0' && src[valOff] <= '9' {
				val = val*10 + int64(src[valOff]-'0')
				valOff++
				found = true
			}
			if found {
				return val
			}
		}
	}
	return -1
}

func tcConstExprBasic(e syntax.Expr, scope *types.Scope) (b *types.Basic) {
	switch e.KindOf() {
	case syntax.ExprName:
		ex, _ := syntax.AsName(e)
		if scope != nil {
			_, obj := scope.LookupParent([]byte(ex.Value))
			_ = obj
			if k := types.AsTCConst(obj); k != nil && (k != nil && k.Typ != nil) {
				if bb := types.AsBasic(types.SafeUnderlying(k.Typ)); bb != nil {
					return bb
				}
			}
		}
	case syntax.ExprParen:
		ex, _ := syntax.AsParenExpr(e)
		return tcConstExprBasic(ex.X, scope)
	case syntax.ExprCall:
		ex, _ := syntax.AsCallExpr(e)
		if t := tcResolveNameInline(ex.Fun, scope); t != nil {
			if bb := types.AsBasic(types.SafeUnderlying(t)); bb != nil {
				return bb
			}
		}
	case syntax.ExprOperation:
		ex, _ := syntax.AsOperation(e)
		if bb := tcConstExprBasic(ex.X, scope); bb != nil && bb.Info&types.IsUntyped == 0 {
			return bb
		}
		if !ex.Y.IsNil() {
			return tcConstExprBasic(ex.Y, scope)
		}
	}
	return nil
}

func evalBindingConst(e syntax.Expr, scope *types.Scope, depth int32) (v int64, ok bool) {
	if e.IsNil() || depth > 16 {
		return 0, false
	}
	switch e.KindOf() {
	case syntax.ExprBasicLit:
		ex, _ := syntax.AsBasicLit(e)
		if ex.Kind != token.IntLit {
			return 0, false
		}
		return irParseInt64([]byte(ex.Value)), true
	case syntax.ExprParen:
		ex, _ := syntax.AsParenExpr(e)
		return evalBindingConst(ex.X, scope, depth+1)
	case syntax.ExprName:
		ex, _ := syntax.AsName(e)
		if bv, found := cctx.bindingConsts.get([]byte(ex.Value)); found {
			return bv, true
		}
	case syntax.ExprOperation:
		ex, _ := syntax.AsOperation(e)
		if ex.Y.IsNil() {
			inner, okIn := evalBindingConst(ex.X, scope, depth+1)
			_ = inner
			_ = okIn
			if !okIn {
				return 0, false
			}
			switch ex.Op {
			case token.Sub:
				return -inner, true
			case token.Xor:
				return ^inner, true
			case token.Add:
				return inner, true
			}
			return 0, false
		}
		lv, okL := evalBindingConst(ex.X, scope, depth+1)
		if !okL {
			return 0, false
		}
		rv, okR := evalBindingConst(ex.Y, scope, depth+1)
		if !okR {
			return 0, false
		}
		switch ex.Op {
		case token.Add:
			return lv + rv, true
		case token.Sub:
			return lv - rv, true
		case token.Mul:
			return lv * rv, true
		case token.Div:
			if rv == 0 {
				return 0, false
			}
			return lv / rv, true
		case token.Rem:
			if rv == 0 {
				return 0, false
			}
			return lv % rv, true
		case token.Shl:
			if rv < 0 || rv > 62 {
				return 0, false
			}
			return lv << uint32(rv), true
		case token.Shr:
			if rv < 0 || rv > 63 {
				return 0, false
			}
			return lv >> uint32(rv), true
		case token.And:
			return lv & rv, true
		case token.Or:
			return lv | rv, true
		case token.Xor:
			return lv ^ rv, true
		case token.AndNot:
			return lv &^ rv, true
		}
	}
	return 0, false
}

func tcConcatChain(ex *syntax.Operation, scope *types.Scope, iotaVal int64) (out []byte, ok bool) {
	segs := make([][]byte, 0)
	_ = segs
	cur := ex
	_ = cur
	for {
		rs := types.AsConstStr(tcEvalConstExpr(cur.Y, scope, iotaVal))
		_ = rs
		if rs == nil {
			return moxierun.Lit(""), false
		}
		segs = moxierun.Push(segs, []byte(rs.S))
		lx, isOp := syntax.AsOperation(cur.X)
		_ = lx
		_ = isOp
		if !isOp || lx.Op != token.Or {
			ls := types.AsConstStr(tcEvalConstExpr(cur.X, scope, iotaVal))
			_ = ls
			if ls == nil {
				return moxierun.Lit(""), false
			}
			segs = moxierun.Push(segs, []byte(ls.S))
			break
		}
		cur = lx
	}
	total := int32(0)
	_ = total
	for _, s := range segs {
		_ = s
		total += int32(int32(len(s)))
	}
	buf := make([]byte, total)
	_ = buf
	off := int32(0)
	_ = off
	for i := int32(int32(len(segs)) - 1); i >= 0; i-- {
		off += mxutil.CopyAt(buf, off, []byte(segs[i]))
	}
	return []byte(buf), true
}

func tcEvalConstExpr(e syntax.Expr, scope *types.Scope, iotaVal int64) (c types.ConstVal) {
	if e.IsNil() {
		return nil
	}
	switch e.KindOf() {
	case syntax.ExprBasicLit:
		ex, _ := syntax.AsBasicLit(e)
		return types.EvalBasicLitLocal(ex)
	case syntax.ExprName:
		ex, _ := syntax.AsName(e)
		if moxierun.BytesEqual([]byte(ex.Value), moxierun.Lit("iota")) && iotaVal >= 0 {
			return func() types.ConstVal {
				__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: iotaVal})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
		if scope != nil {
			_, obj := scope.LookupParent([]byte(ex.Value))
			_ = obj
			if k := types.AsTCConst(obj); k != nil && (k != nil && k.Val != nil) {
				return k.Val
			}
		}
		if v, ok := cctx.constValMap.get([]byte(ex.Value)); ok {
			return func() types.ConstVal {
				__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: v})
				_ = __moxie_recv
				return __moxie_recv.Const()
			}()
		}
	case syntax.ExprOperation:
		ex, _ := syntax.AsOperation(e)
		if ex.Y.IsNil() {
			xr := tcEvalConstExpr(ex.X, scope, iotaVal)
			_ = xr
			if xr == nil {
				return nil
			}
			r := types.EvalUnaryLocal(ex.Op, xr)
			_ = r

			if r != nil && ex.Op == token.Xor {
				if b := tcConstExprBasic(ex.X, scope); b != nil {
					r = types.MaskConstToBasic(r, b)
				}
			}
			return r
		}
		if ex.Op == token.Or {
			if s, ok := tcConcatChain(ex, scope, iotaVal); ok {
				return func() types.ConstVal {
					__moxie_recv := (&types.ConstStr{Kind: types.ConstStrKind, S: []byte(s)})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
		}
		xr2 := tcEvalConstExpr(ex.X, scope, iotaVal)
		yr := tcEvalConstExpr(ex.Y, scope, iotaVal)
		if xr2 == nil || yr == nil {
			return nil
		}

		if ex.Op == token.Add {
			xs := types.AsConstStr(xr2) != nil
			_ = xs
			ys := types.AsConstStr(yr) != nil
			_ = ys
			if xs || ys {
				reportConstOverflow([]byte(cctx.curPkgPath), moxierun.Concat([]byte(genSiteString(ex.Pos())), moxierun.Lit(": '+' is not allowed for text concatenation, use | operator")))
				return nil
			}
		}
		br, cerr := types.EvalBinaryChecked(ex.Op, xr2, yr)
		if int32(len(cerr)) != 0 {
			reportConstOverflow([]byte(cctx.curPkgPath), []byte(cerr))
		}
		return br
	case syntax.ExprParen:
		ex, _ := syntax.AsParenExpr(e)
		return tcEvalConstExpr(ex.X, scope, iotaVal)
	case syntax.ExprCall:
		ex, _ := syntax.AsCallExpr(e)
		if id, ok := syntax.AsName(ex.Fun); ok && moxierun.BytesEqual([]byte(id.Value), moxierun.Lit("len")) && int32(len(ex.ArgList)) == 1 {
			if lit, ok2 := syntax.AsBasicLit(ex.ArgList[0]); ok2 && lit.Kind == token.StringLit {
				lv := types.EvalBasicLitLocal(lit)
				_ = lv
				if cs := types.AsConstStr(lv); cs != nil {
					return func() types.ConstVal {
						__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: int64(int32(len(cs.S)))})
						_ = __moxie_recv
						return __moxie_recv.Const()
					}()
				}
			}
			inner := tcEvalConstExpr(ex.ArgList[0], scope, iotaVal)
			_ = inner
			if cs := types.AsConstStr(inner); cs != nil {
				return func() types.ConstVal {
					__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: int64(int32(len(cs.S)))})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
		}
		if sel, ok := syntax.AsSelectorExpr(ex.Fun); ok {
			if pg, ok2 := syntax.AsName(sel.X); ok2 && moxierun.BytesEqual([]byte(pg.Value), moxierun.Lit("unsafe")) {
				switch {
				case moxierun.BytesEqual([]byte(sel.Sel.Value), moxierun.Lit("Sizeof")), moxierun.BytesEqual([]byte(sel.Sel.Value), moxierun.Lit("Alignof")), moxierun.BytesEqual([]byte(sel.Sel.Value), moxierun.Lit("Offsetof")):
					return func() types.ConstVal {
						__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: 8})
						_ = __moxie_recv
						return __moxie_recv.Const()
					}()
				}
			}
		}
		if int32(len(ex.ArgList)) != 1 {
			return nil
		}
		inner2 := tcEvalConstExpr(ex.ArgList[0], scope, iotaVal)
		if inner2 == nil {
			return nil
		}
		targetType := tcResolveNameInline(ex.Fun, scope)
		if targetType == nil {
			return inner2
		}
		return types.ConvertConstLocal(inner2, targetType)
	case syntax.ExprSelector:
		ex, _ := syntax.AsSelectorExpr(e)
		pkgName, ok := syntax.AsName(ex.X)
		if !ok {
			return nil
		}
		if moxierun.BytesEqual([]byte(pkgName.Value), moxierun.Lit("runtime")) {
			if moxierun.BytesEqual([]byte(ex.Sel.Value), moxierun.Lit("GOARCH")) {
				return func() types.ConstVal {
					__moxie_recv := (&types.ConstStr{Kind: types.ConstStrKind, S: []byte(compileTargetArch())})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
			if moxierun.BytesEqual([]byte(ex.Sel.Value), moxierun.Lit("GOOS")) {
				return func() types.ConstVal {
					__moxie_recv := (&types.ConstStr{Kind: types.ConstStrKind, S: []byte(compileTargetOS())})
					_ = __moxie_recv
					return __moxie_recv.Const()
				}()
			}
		}
		var imported *types.TCPackage
		if scope != nil {
			_, obj := scope.LookupParent([]byte(pkgName.Value))
			_ = obj
			if pn := types.AsPkgName(obj); pn != nil && (pn != nil && pn.Imported != nil) {
				imported = pn.Imported
			}
		}
		if imported == nil {
			imported = cctx.universe.Registry.Get([]byte(pkgName.Value))
		}
		if imported == nil {
			return nil
		}
		member := imported.Scope.Lookup([]byte(ex.Sel.Value))
		if member == nil {
			return nil
		}
		if k := types.AsTCConst(member); k != nil && (k != nil && k.Val != nil) {
			return k.Val
		}
		return nil
	}
	return nil
}

func tcSelectorConst(e syntax.Expr, scope *types.Scope) (c *types.TCConst) {
	sel, ok := syntax.AsSelectorExpr(e)
	_ = sel
	_ = ok
	if !ok {
		return nil
	}
	id, ok2 := syntax.AsName(sel.X)
	_ = id
	_ = ok2
	if !ok2 {
		return nil
	}
	if scope != nil {
		_, obj := scope.LookupParent([]byte(id.Value))
		_ = obj
		if pn := types.AsPkgName(obj); pn != nil && (pn != nil && pn.Imported != nil && pn.Imported.Scope != nil) {
			if k := types.AsTCConst(pn.Imported.Scope.Lookup([]byte(sel.Sel.Value))); k != nil {
				return k
			}
		}
	}
	if imp := cctx.universe.LookupByName([]byte(id.Value)); imp != nil && imp.Scope != nil {
		if k := types.AsTCConst(imp.Scope.Lookup([]byte(sel.Sel.Value))); k != nil {
			return k
		}
	}
	return nil
}

func firstQualifiedTypeName(e syntax.Expr) (name []byte) {
	switch e.KindOf() {
	case syntax.ExprSelector:
		ex, _ := syntax.AsSelectorExpr(e)
		_ = ex
		return []byte(typeExprName(e))
	case syntax.ExprOperation:
		ex, _ := syntax.AsOperation(e)
		if ex.Y.IsNil() && !ex.X.IsNil() {
			return []byte(firstQualifiedTypeName(ex.X))
		}
	case syntax.ExprSliceType:
		ex, _ := syntax.AsSliceType(e)
		return []byte(firstQualifiedTypeName(ex.Elem))
	case syntax.ExprArrayType:
		ex, _ := syntax.AsArrayType(e)
		return []byte(firstQualifiedTypeName(ex.Elem))
	case syntax.ExprDots:
		ex, _ := syntax.AsDotsType(e)
		return []byte(firstQualifiedTypeName(ex.Elem))
	case syntax.ExprChanType:
		ex, _ := syntax.AsChanType(e)
		return []byte(firstQualifiedTypeName(ex.Elem))
	case syntax.ExprMapType:
		ex, _ := syntax.AsMapType(e)
		if q := []byte(firstQualifiedTypeName(ex.Key)); int32(len(q)) != 0 {
			return []byte(q)
		}
		return []byte(firstQualifiedTypeName(ex.Value))
	case syntax.ExprIndex:
		ex, _ := syntax.AsIndexExpr(e)
		return []byte(firstQualifiedTypeName(ex.X))
	case syntax.ExprFuncType:
		ex, _ := syntax.AsFuncType(e)
		for _, f := range ex.ParamList {
			_ = f
			if f != nil {
				if q := []byte(firstQualifiedTypeName(f.Type)); int32(len(q)) != 0 {
					return []byte(q)
				}
			}
		}
		for _, f := range ex.ResultList {
			_ = f
			if f != nil {
				if q := []byte(firstQualifiedTypeName(f.Type)); int32(len(q)) != 0 {
					return []byte(q)
				}
			}
		}
	}
	return moxierun.Lit("")
}

func firstUnresolvedTypeName(e syntax.Expr, scope *types.Scope) (name []byte) {
	switch e.KindOf() {
	case syntax.ExprName:
		ex, _ := syntax.AsName(e)
		if tcResolveNameInline(e, scope) == nil {
			return []byte(ex.Value)
		}
	case syntax.ExprSelector:
		ex, _ := syntax.AsSelectorExpr(e)
		_ = ex
		if tcResolveNameInline(e, scope) == nil {
			return []byte(typeExprName(e))
		}
	case syntax.ExprOperation:
		ex, _ := syntax.AsOperation(e)
		if ex.Y.IsNil() && !ex.X.IsNil() {
			return []byte(firstUnresolvedTypeName(ex.X, scope))
		}
	case syntax.ExprSliceType:
		ex, _ := syntax.AsSliceType(e)
		return []byte(firstUnresolvedTypeName(ex.Elem, scope))
	case syntax.ExprArrayType:
		ex, _ := syntax.AsArrayType(e)
		return []byte(firstUnresolvedTypeName(ex.Elem, scope))
	case syntax.ExprDots:
		ex, _ := syntax.AsDotsType(e)
		return []byte(firstUnresolvedTypeName(ex.Elem, scope))
	case syntax.ExprChanType:
		ex, _ := syntax.AsChanType(e)
		return []byte(firstUnresolvedTypeName(ex.Elem, scope))
	case syntax.ExprMapType:
		ex, _ := syntax.AsMapType(e)
		if q := []byte(firstUnresolvedTypeName(ex.Key, scope)); int32(len(q)) != 0 {
			return []byte(q)
		}
		return []byte(firstUnresolvedTypeName(ex.Value, scope))
	case syntax.ExprIndex:
		ex, _ := syntax.AsIndexExpr(e)
		if q := []byte(firstUnresolvedTypeName(ex.X, scope)); int32(len(q)) != 0 {
			return []byte(q)
		}
		return []byte(firstUnresolvedTypeName(ex.Index, scope))
	case syntax.ExprList:
		ex, _ := syntax.AsListExpr(e)

		for _, el := range ex.ElemList {
			_ = el
			if !el.IsNil() {
				if q := []byte(firstUnresolvedTypeName(el, scope)); int32(len(q)) != 0 {
					return []byte(q)
				}
			}
		}
	case syntax.ExprStructType:
		ex, _ := syntax.AsStructType(e)
		for _, f := range ex.FieldList {
			_ = f
			if f != nil {
				if q := []byte(firstUnresolvedTypeName(f.Type, scope)); int32(len(q)) != 0 {
					return []byte(q)
				}
			}
		}
	case syntax.ExprFuncType:
		ex, _ := syntax.AsFuncType(e)
		for _, f := range ex.ParamList {
			_ = f
			if f != nil {
				if q := []byte(firstUnresolvedTypeName(f.Type, scope)); int32(len(q)) != 0 {
					return []byte(q)
				}
			}
		}
		for _, f := range ex.ResultList {
			_ = f
			if f != nil {
				if q := []byte(firstUnresolvedTypeName(f.Type, scope)); int32(len(q)) != 0 {
					return []byte(q)
				}
			}
		}
	case syntax.ExprInterfaceType:
		ex, _ := syntax.AsInterfaceType(e)
		for _, f := range ex.MethodList {
			_ = f
			if f != nil {
				if q := []byte(firstUnresolvedTypeName(f.Type, scope)); int32(len(q)) != 0 {
					return []byte(q)
				}
			}
		}
	}
	return moxierun.Lit("")
}

func reportUndefinedSignatureTypes(ft *syntax.FuncType, scope *types.Scope) {
	if ft == nil {
		return
	}
	reportUndefinedFieldTypes(ft.ParamList, scope)
	reportUndefinedFieldTypes(ft.ResultList, scope)
}

func reportUndefinedFieldTypes(fields []*syntax.Field, scope *types.Scope) {
	for _, f := range fields {
		_ = f
		if f == nil || f.Type.IsNil() {
			continue
		}

		if name := []byte(firstUnresolvedTypeName(f.Type, scope)); int32(len(name)) != 0 {

			addCompileError(moxierun.Concat(moxierun.Lit("undefined: "), []byte(name)))
		}
	}
}

func typeExprName(e syntax.Expr) (s []byte) {
	switch e.KindOf() {
	case syntax.ExprName:
		x, _ := syntax.AsName(e)
		return []byte(x.Value)
	case syntax.ExprSelector:
		x, _ := syntax.AsSelectorExpr(e)
		if n, ok := syntax.AsName(x.X); ok {
			return []byte(moxierun.ConcatN([][]byte{[]byte(n.Value), moxierun.Lit("."), []byte(x.Sel.Value)}))
		}
	}
	return moxierun.Lit("")
}

func arrayTypeRemoved(pkgPath []byte, pos token.Pos) (removed bool) {
	if !isUserPackagePath([]byte(restrictPath([]byte(pkgPath)))) {
		return false
	}
	addCompileError(moxierun.Concat(moxierun.Lit("fixed-size arrays are not a type: write a slice with its length and capacity: "), []byte(genSiteString(pos))))
	return true
}

func mapKeyInvalid(key types.Type) (bad bool, name []byte) {
	if key == nil {
		return false, moxierun.Lit("")
	}
	u := types.SafeUnderlying(key)
	_ = u
	if u == nil {
		return false, moxierun.Lit("")
	}
	if types.AsSlice(u) != nil || types.AsTCMap(u) != nil || types.AsSignature(u) != nil {
		return true, []byte(types.TypeString(key))
	}
	return false, moxierun.Lit("")
}

func tcResolveNameInline(e syntax.Expr, scope *types.Scope) (t types.Type) {
	if e.IsNil() {
		return nil
	}
	switch e.KindOf() {
	case syntax.ExprName:
		ex, _ := syntax.AsName(e)
		var obj types.Object
		if scope != nil {
			_, obj = scope.LookupParent([]byte(ex.Value))
		}
		if obj == nil {

			_, obj = types.Universe.LookupParent([]byte(ex.Value))
		}
		if obj != nil {
			if tn := types.AsTypeName(obj); tn != nil {
				return tn.Typ
			}
		}
	case syntax.ExprSelector:
		ex, _ := syntax.AsSelectorExpr(e)

		pkgName, ok := syntax.AsName(ex.X)
		if ok && scope != nil {
			_, pkgObj := scope.LookupParent([]byte(pkgName.Value))
			_ = pkgObj
			if pn := types.AsPkgName(pkgObj); pn != nil && (pn != nil && pn.Imported != nil) {
				typeObj := pn.Imported.Scope.Lookup([]byte(ex.Sel.Value))
				_ = typeObj
				if typeObj != nil {
					if tn := types.AsTypeName(typeObj); tn != nil && (tn != nil && tn != nil) {
						return tn.Typ
					}
				}
			}
		}

	case syntax.ExprIndex:
		ex, _ := syntax.AsIndexExpr(e)

		base := tcResolveNameInline(ex.X, scope)
		if named := types.AsNamed(base); named != nil && (named.TArgs == nil && !ex.Index.IsNil()) {
			var args []types.Type
			_ = args
			if le, ok2 := syntax.AsListExpr(ex.Index); ok2 {
				for _, te := range le.ElemList {
					_ = te
					ta := tcResolveNameInline(te, scope)
					_ = ta
					if ta == nil {
						return base
					}
					growTypes(&args, ta)
				}
			} else {
				ta := tcResolveNameInline(ex.Index, scope)
				_ = ta
				if ta == nil {
					return base
				}
				growTypes(&args, ta)
			}
			if int32(len(args)) > 0 {
				return func() types.Type {
					__moxie_recv := types.NewNamedFull(named.Obj, named.Under, named.Methods, named.TParams, args)
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()
			}
		}
		return base
	case syntax.ExprOperation:
		ex, _ := syntax.AsOperation(e)
		if ex.Y.IsNil() && ex.Op == token.Mul {
			base := tcResolveNameInline(ex.X, scope)
			_ = base
			if base == nil {
				return nil
			}
			return func() types.Type {
				__moxie_recv := types.NewPointer(base)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprSliceType:
		ex, _ := syntax.AsSliceType(e)
		elem := tcResolveNameInline(ex.Elem, scope)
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
		ex, _ := syntax.AsArrayType(e)
		if arrayTypeRemoved([]byte(cctx.curPkgPath), ex.Pos()) {
			return nil
		}
		elem := tcResolveNameInline(ex.Elem, scope)
		if elem != nil {
			n := int64(-1)
			_ = n
			if lit, ok := syntax.AsBasicLit(ex.Len); ok {
				n = irParseInt64([]byte(lit.Value))
			} else if !ex.Len.IsNil() {
				cv := tcEvalConstExpr(ex.Len, scope, -1)
				_ = cv
				if cv != nil {
					if ci := types.AsConstInt(cv); ci != nil {
						n = ci.V
					}
				}
				if n == -1 && cctx.bindingConsts.len() > 0 {
					if bv, okE := evalBindingConst(ex.Len, scope, 0); okE {
						n = bv
					}
				}
				if n == -1 && cctx.constValMap.len() > 0 {
					epos := ex.Pos()
					_ = epos
					n = resolveArrayLenFromSrc(epos, cctx.constValMap)
				}
			}
			if n < 0 {

				addCompileError(moxierun.Concat(moxierun.Lit("array length is not a constant: "), []byte(genSiteString(ex.Pos()))))
			}
			return func() types.Type {
				__moxie_recv := types.NewArray(elem, n)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprMapType:
		ex, _ := syntax.AsMapType(e)
		key := tcResolveNameInline(ex.Key, scope)
		val := tcResolveNameInline(ex.Value, scope)
		if key != nil && val != nil {
			bad, name := mapKeyInvalid(key)
			_ = bad
			_ = name
			if bad {
				addCompileError(moxierun.ConcatN([][]byte{moxierun.Lit("invalid map key type "), []byte(name), moxierun.Lit(": "), []byte(genSiteString(ex.Key.Pos()))}))
			}
			return func() types.Type {
				__moxie_recv := types.NewTCMap(key, val)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprStructType:
		ex, _ := syntax.AsStructType(e)
		var fields []*types.TCVar
		var tags [][]byte
		for __moxie_i, field := range ex.FieldList {
			_ = __moxie_i
			_ = field
			var i int32 = int32(__moxie_i)
			_ = i
			typ := tcResolveNameInline(field.Type, scope)
			_ = typ
			fname := moxierun.Lit("")
			_ = fname
			if field.Name != nil {
				fname = []byte(field.Name.Value)
			} else {
				fname = []byte(types.EmbeddedFieldName(field.Type))
				if int32(len(fname)) == 0 {
					fname = []byte(types.TypeBaseName(typ))
				}
			}
			growTCVars(&fields, types.NewTCField(nil, fname, typ, field.Name == nil))
			tag := moxierun.Lit("")
			_ = tag
			if i < int32(len(ex.TagList)) && ex.TagList[i] != nil {
				tag = []byte(types.TagText([]byte(ex.TagList[i].Value)))
			}
			growStrings(&tags, tag)
		}
		return func() types.Type {
			__moxie_recv := types.NewTCStruct(fields, tags)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	case syntax.ExprFuncType:
		ex, _ := syntax.AsFuncType(e)
		return func() types.Type {
			__moxie_recv := tcResolveFuncInline(ex, scope)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	case syntax.ExprInterfaceType:
		ex, _ := syntax.AsInterfaceType(e)
		return func() types.Type {
			__moxie_recv := tcResolveInterfaceInline(ex, scope)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	case syntax.ExprChanType:
		ex, _ := syntax.AsChanType(e)
		elem := tcResolveNameInline(ex.Elem, scope)
		if elem != nil {
			dir := types.TCSendRecv
			_ = dir
			if ex.Dir == syntax.SendOnly {
				dir = types.TCSendOnly
			} else if ex.Dir == syntax.RecvOnly {
				dir = types.TCRecvOnly
			}
			return func() types.Type {
				__moxie_recv := types.NewTCChan(dir, elem)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	case syntax.ExprDots:
		ex, _ := syntax.AsDotsType(e)
		elem := tcResolveNameInline(ex.Elem, scope)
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

		addCompileError(moxierun.Concat(moxierun.Lit("undefined: "), []byte(typeExprName(ex.Elem))))
		return nil
	}
	return nil
}

func tcResolveInterfaceInline(e *syntax.InterfaceType, scope *types.Scope) (t *types.TCInterface) {
	var methods []*types.IfaceMethod
	_ = methods
	var embeds []types.Type
	_ = embeds
	for _, f := range e.MethodList {
		_ = f
		if f.Name == nil {
			typ := tcResolveNameInline(f.Type, scope)
			_ = typ
			if typ != nil {
				growTypes(&embeds, typ)
			}
			continue
		}
		ft, ok := syntax.AsFuncType(f.Type)
		_ = ft
		_ = ok
		if !ok {
			continue
		}
		sig := tcResolveFuncInline(ft, scope)
		_ = sig
		if sig != nil {
			growIfaceMethods(&methods, types.NewTCIfaceMethod([]byte(f.Name.Value), sig))
		}
	}
	iface := types.NewTCInterface(methods, embeds)
	_ = iface
	iface.Complete()
	return iface
}

func tcResolveRecvType(recv *syntax.Field, scope *types.Scope) (t types.Type) {
	if recv == nil {
		return nil
	}
	return tcResolveNameInline(recv.Type, scope)
}

func tcResolveFuncInlineWithRecv(ft *syntax.FuncType, recv *syntax.Field, scope *types.Scope) (s *types.Signature) {
	if ft == nil {
		return nil
	}
	var recvVar *types.TCVar
	_ = recvVar
	if recv != nil {
		recvTyp := tcResolveNameInline(recv.Type, scope)
		_ = recvTyp
		recvName := moxierun.Lit("")
		_ = recvName
		if recv.Name != nil {
			recvName = []byte(recv.Name.Value)
		}
		recvVar = types.NewTCVar(nil, recvName, recvTyp)
	}
	params := tcResolveFieldList(ft.ParamList, scope)
	_ = params
	results := tcResolveFieldList(ft.ResultList, scope)
	_ = results
	variadic := false
	_ = variadic
	if int32(len(ft.ParamList)) > 0 {
		lastP := ft.ParamList[int32(len(ft.ParamList))-1]
		_ = lastP
		if !lastP.Type.IsNil() {
			if _, ok := syntax.AsDotsType(lastP.Type); ok {
				variadic = true
			}
		}
	}
	return types.NewSignature(recvVar, params, results, variadic)
}

func tcResolveFieldList(fields []*syntax.Field, scope *types.Scope) (t *types.Tuple) {
	if int32(len(fields)) == 0 {
		return nil
	}
	var vars varList
	_ = vars
	for _, f := range fields {
		_ = f
		typ := tcResolveNameInline(f.Type, scope)
		_ = typ
		pname := moxierun.Lit("")
		_ = pname
		if f.Name != nil {
			pname = []byte(f.Name.Value)
		}
		vars.add(types.NewTCVar(nil, pname, typ))
	}
	return types.NewTuple(vars...)
}

func tcResolveFuncInline(ft *syntax.FuncType, scope *types.Scope) (s *types.Signature) {
	if ft == nil || scope == nil {
		return nil
	}
	var params varList
	_ = params
	for _, p := range ft.ParamList {
		_ = p
		if p == nil {
			continue
		}
		typ := tcResolveNameInline(p.Type, scope)
		_ = typ
		if typ == nil && !p.Type.IsNil() {

			if q := []byte(firstQualifiedTypeName(p.Type)); int32(len(q)) != 0 {
				addCompileError(moxierun.Concat(moxierun.Lit("undefined: "), []byte(q)))
			}
		}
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
		if r == nil {
			continue
		}
		typ := tcResolveNameInline(r.Type, scope)
		_ = typ
		if typ == nil && !r.Type.IsNil() {
			if _, ok1 := syntax.AsName(r.Type); ok1 {
			} else if op, ok2 := syntax.AsOperation(r.Type); ok2 && op.Op == token.Mul && op.Y.IsNil() {
				if _, ok3 := syntax.AsName(op.X); ok3 {
				} else if _, ok4 := syntax.AsSelectorExpr(op.X); ok4 {
				}
			} else if _, ok5 := syntax.AsSelectorExpr(r.Type); ok5 {
				_ = ok5
			}
		}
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
		lastP := ft.ParamList[int32(len(ft.ParamList))-1]
		_ = lastP
		if !lastP.Type.IsNil() {
			if _, ok := syntax.AsDotsType(lastP.Type); ok {
				variadic = true
			}
		}
	}
	var pTuple *types.Tuple
	_ = pTuple
	if int32(len(params)) > 0 {
		pTuple = types.NewTuple(params...)
	}
	var rTuple *types.Tuple
	_ = rTuple
	if int32(len(results)) > 0 {
		rTuple = types.NewTuple(results...)
	}
	return types.NewSignature(nil, pTuple, rTuple, variadic)
}

func namedTParam(n *types.Named, name []byte) (tp *types.TypeParam) {
	if n == nil {
		return nil
	}
	for i := int32(0); i < int32(int32(len(n.TParams))); i++ {
		if n.TParams[i] != nil && n.TParams[i].Obj != nil && moxierun.BytesEqual([]byte(n.TParams[i].Obj.Name), []byte(name)) {
			return n.TParams[i]
		}
	}
	return nil
}

func renderSkipPkg(pkgPath []byte) (ok bool) {
	switch {
	case moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("array")), moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("errors")), moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("moxielang.dev/pkg/mxregexp")), moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("moxielang.dev/pkg/mxutil")), moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("internal/binary")), moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("internal/task")), moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("io")), moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("math/bits")), moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("moxie")), moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("runtime")), moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("runtime/interrupt")), moxierun.BytesEqual([]byte(pkgPath), moxierun.Lit("unsafe")):
		return true
	}
	return false
}

func injectRecvBaseName(t syntax.Expr) (name []byte) {
	switch t.KindOf() {
	case syntax.ExprName:
		r, _ := syntax.AsName(t)
		return []byte(r.Value)
	case syntax.ExprOperation:
		r, _ := syntax.AsOperation(t)
		if r.Y.IsNil() && r.Op == token.Mul {
			return []byte(injectRecvBaseName(r.X))
		}
	case syntax.ExprParen:
		r, _ := syntax.AsParenExpr(t)
		return []byte(injectRecvBaseName(r.X))
	case syntax.ExprIndex:
		r, _ := syntax.AsIndexExpr(t)
		return []byte(injectRecvBaseName(r.X))
	}
	return moxierun.Lit("")
}

func injectTypeText(e syntax.Expr) (s []byte) {
	switch e.KindOf() {
	case syntax.ExprNone:
		return moxierun.Lit("")
	case syntax.ExprName:
		t, _ := syntax.AsName(e)
		return []byte(t.Value)
	case syntax.ExprSelector:
		t, _ := syntax.AsSelectorExpr(e)
		return []byte(moxierun.ConcatN([][]byte{[]byte(injectTypeText(t.X)), moxierun.Lit("."), []byte(t.Sel.Value)}))
	case syntax.ExprOperation:
		t, _ := syntax.AsOperation(e)
		if t.Y.IsNil() && t.Op == token.Mul {
			return []byte(moxierun.Concat(moxierun.Lit("*"), []byte(injectTypeText(t.X))))
		}
	case syntax.ExprParen:
		t, _ := syntax.AsParenExpr(e)
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("("), []byte(injectTypeText(t.X)), moxierun.Lit(")")}))
	case syntax.ExprSliceType:
		t, _ := syntax.AsSliceType(e)
		return []byte(moxierun.Concat(moxierun.Lit("[]"), []byte(injectTypeText(t.Elem))))
	case syntax.ExprArrayType:
		t, _ := syntax.AsArrayType(e)
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(injectTypeText(t.Len)), moxierun.Lit("]"), []byte(injectTypeText(t.Elem))}))
	case syntax.ExprMapType:
		t, _ := syntax.AsMapType(e)
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("map["), []byte(injectTypeText(t.Key)), moxierun.Lit("]"), []byte(injectTypeText(t.Value))}))
	case syntax.ExprChanType:
		t, _ := syntax.AsChanType(e)
		return []byte(moxierun.Concat(moxierun.Lit("chan "), []byte(injectTypeText(t.Elem))))
	case syntax.ExprDots:
		t, _ := syntax.AsDotsType(e)
		return []byte(moxierun.Concat(moxierun.Lit("..."), []byte(injectTypeText(t.Elem))))
	case syntax.ExprInterfaceType:
		return moxierun.Lit("interface{}")
	case syntax.ExprFuncType:
		t, _ := syntax.AsFuncType(e)
		return []byte(injectFuncText(t))
	case syntax.ExprStructType:
		return moxierun.Lit("struct{}")
	}
	return moxierun.Lit("any")
}

func injectFieldsText(list []*syntax.Field) (s []byte) {
	for __moxie_i, f := range list {
		_ = __moxie_i
		_ = f
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			s = moxierun.Concat([]byte(s), moxierun.Lit(", "))
		}
		if f.Name != nil {
			s = moxierun.ConcatN([][]byte{[]byte(s), []byte(f.Name.Value), moxierun.Lit(" ")})
		}
		s = moxierun.Concat([]byte(s), []byte(injectTypeText(f.Type)))
	}
	return []byte(s)
}

func injectFuncText(t *syntax.FuncType) (s []byte) {
	params := []byte(injectFieldsText(t.ParamList))
	_ = params
	results := []byte(injectFieldsText(t.ResultList))
	_ = results
	s = moxierun.ConcatN([][]byte{moxierun.Lit("func("), []byte(params), moxierun.Lit(")")})
	if int32(len(results)) == 0 {
		return []byte(s)
	}
	if int32(len(t.ResultList)) > 1 {
		return []byte(moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(" ("), []byte(results), moxierun.Lit(")")}))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(s), moxierun.Lit(" "), []byte(results)}))
}

func injectEsc(s []byte) (out []byte) {
	for i := int32(0); i < int32(int32(len(s))); i++ {
		c := s[i]
		_ = c
		switch c {
		case '"':
			out = moxierun.Concat([]byte(out), moxierun.Lit("\\\""))
		case '\\':
			out = moxierun.Concat([]byte(out), moxierun.Lit("\\\\"))
		case '\n':
			out = moxierun.Concat([]byte(out), moxierun.Lit("\\n"))
		case '\t':
			out = moxierun.Concat([]byte(out), moxierun.Lit("\\t"))
		default:
			out = moxierun.Concat([]byte(out), []byte(string(c)))
		}
	}
	return []byte(out)
}

func injectBuiltinString(file *syntax.File, pkgName []byte, pkgPath []byte, arena *runtime.Arena, pkgDir []byte) (out *syntax.File, nsynth int32) {
	out = file
	if file == nil || int32(len(pkgName)) == 0 || !renderUserPkg([]byte(pkgDir)) || renderSkipPkg([]byte(pkgPath)) {
		return file, 0
	}
	declared := newStrSet(runtime.CurrentArena(), 64)
	_ = declared
	for _, d := range file.DeclList {
		_ = d
		fd, ok := syntax.AsFuncDecl(d)
		_ = fd
		_ = ok
		if !ok || fd.Recv == nil || fd.Name == nil || !moxierun.BytesEqual([]byte(fd.Name.Value), moxierun.Lit("String")) {
			continue
		}
		if n := []byte(injectRecvBaseName(fd.Recv.Type)); int32(len(n)) != 0 {
			declared.add([]byte(n))
		}
	}
	methods := moxierun.Lit("")
	_ = methods
	needRuntime := false
	_ = needRuntime
	needUnsafe := false
	_ = needUnsafe
	for _, d := range file.DeclList {
		_ = d
		td, ok := syntax.AsTypeDecl(d)
		_ = td
		_ = ok
		if !ok || td.Name == nil || td.Alias || int32(len(td.TParamList)) > 0 {
			continue
		}
		if declared.has([]byte(td.Name.Value)) {
			continue
		}

		if !injectExportedName([]byte(td.Name.Value)) && !injectMentioned([]byte(td.Name.Value)) {
			continue
		}
		switch td.Type.KindOf() {
		case syntax.ExprStructType:
			t, _ := syntax.AsStructType(td.Type)

			embedded := false
			for _, f := range t.FieldList {
				_ = f
				if f.Name == nil {
					embedded = true
				}
			}
			if embedded {
				continue
			}
			needRuntime = true
			needUnsafe = true
			methods = moxierun.ConcatN([][]byte{[]byte(methods), moxierun.Lit("func (p *"), []byte(td.Name.Value), moxierun.Lit(") String() (s string) {\n"), moxierun.Lit("\treturn runtime.RenderValue((*runtime.RawType)(unsafe.TypeOf(*p)), unsafe.Pointer(p))\n}\n\n")})
		case syntax.ExprFuncType:
			t, _ := syntax.AsFuncType(td.Type)
			methods = moxierun.ConcatN([][]byte{[]byte(methods), moxierun.Lit("func (p *"), []byte(td.Name.Value), moxierun.Lit(") String() (s string) { return \""), []byte(injectEsc([]byte(injectFuncText(t)))), moxierun.Lit("\" }\n\n")})
		}
	}
	if int32(len(methods)) == 0 {
		return file, 0
	}
	src := moxierun.ConcatN([][]byte{moxierun.Lit("package "), []byte(pkgName), moxierun.Lit("\n")})
	_ = src
	if needRuntime || needUnsafe {
		src = moxierun.Concat([]byte(src), moxierun.Lit("\nimport (\n"))
		if needRuntime {
			src = moxierun.Concat([]byte(src), moxierun.Lit("\t\"runtime\"\n"))
		}
		if needUnsafe {
			src = moxierun.Concat([]byte(src), moxierun.Lit("\t\"unsafe\"\n"))
		}
		src = moxierun.Concat([]byte(src), moxierun.Lit(")\n"))
	}
	src = moxierun.ConcatN([][]byte{[]byte(src), moxierun.Lit("\n"), []byte(methods)})
	synth, _ := syntax.ParseBytesArena(token.NewFileBase(moxierun.Concat([]byte(pkgPath), moxierun.Lit(".string.mx"))), []byte(src), collectParseError, nil, 0, arena)
	_ = synth
	if synth == nil || int32(len(synth.DeclList)) == 0 {
		return file, 0
	}
	decls := make([]syntax.Decl, int32(len(synth.DeclList))+int32(len(file.DeclList)))
	_ = decls
	for __moxie_i, d := range synth.DeclList {
		_ = __moxie_i
		_ = d
		var i int32 = int32(__moxie_i)
		_ = i
		decls[i] = d
	}
	var base int32 = int32(len(synth.DeclList))
	_ = base
	for __moxie_i, d := range file.DeclList {
		_ = __moxie_i
		_ = d
		var i int32 = int32(__moxie_i)
		_ = i
		decls[base+i] = d
	}
	file.DeclList = decls

	return file, int32(int32(len(synth.DeclList)))
}

func renderUserPkg(pkgDir []byte) (ok bool) {
	if int32(len(pkgDir)) == 0 {
		return false
	}
	root := []byte(moxieRoot())
	_ = root
	srcDir := []byte(mxutil.JoinPath([]byte(root), moxierun.Lit("src")))
	_ = srcDir
	pkgDirRoot := []byte(mxutil.JoinPath([]byte(root), moxierun.Lit("pkg")))
	_ = pkgDirRoot
	if moxierun.BytesEqual([]byte(pkgDir), []byte(srcDir)) || mxutil.HasPrefix([]byte(pkgDir), moxierun.Concat([]byte(srcDir), moxierun.Lit("/"))) {
		return false
	}
	if moxierun.BytesEqual([]byte(pkgDir), []byte(pkgDirRoot)) || mxutil.HasPrefix([]byte(pkgDir), moxierun.Concat([]byte(pkgDirRoot), moxierun.Lit("/"))) {
		return false
	}
	return true
}

func injectExportedName(name []byte) (ok bool) {
	if int32(len(name)) == 0 {
		return false
	}
	return name[0] >= 'A' && name[0] <= 'Z'
}

func injectIsIdentByte(b byte) (ok bool) {
	return b == '_' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

func injectMentioned(name []byte) (ok bool) {
	src := cctx.tcPkgSrc
	_ = src
	n := int32(int32(len(src)))
	_ = n
	nl := int32(int32(len(name)))
	_ = nl
	if nl == 0 {
		return false
	}
	seen := int32(0)
	_ = seen
	for i := int32(0); i+nl <= n; i++ {
		if src[i] != name[0] {
			continue
		}
		if i > 0 && injectIsIdentByte(src[i-1]) {
			continue
		}
		match := true
		_ = match
		for j := int32(0); j < nl; j++ {
			if src[i+j] != name[j] {
				match = false
				break
			}
		}
		if !match {
			continue
		}
		if i+nl < n && injectIsIdentByte(src[i+nl]) {
			continue
		}
		seen++
		if seen >= 2 {
			return true
		}
	}
	return false
}

//mxtogo:generated stringer
func (v embedInfo) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v linkDataInfo) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v compileCtx) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v wasmSpawnTarget) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v fileImportScope) String() string {
	return string(moxierun.Render(v))
}
