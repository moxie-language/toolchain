package main

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"

	"moxieout/moxielang.dev/pkg/types"
)

//export moxie_compile_to_ir
func moxie_compile_to_ir(srcPtr unsafe.Pointer, srcLen int32, namePtr unsafe.Pointer, nameLen int32, triplePtr unsafe.Pointer, tripleLen int32) (n int32) {
	runtime.InitCShared()
	initCompileCtx()
	src := unsafe.Slice((*byte)(srcPtr), srcLen)
	_ = src
	name := unsafe.Slice((*byte)(namePtr), nameLen)
	_ = name
	triple := unsafe.Slice((*byte)(triplePtr), tripleLen)
	_ = triple

	ir := []byte(CompileToIR(src, []byte(name), []byte(triple), moxierun.Lit("")))
	_ = ir

	idx := int32(int32(len(cctx.irResults)))
	_ = idx
	growStrings(&cctx.irResults, []byte(ir))
	return idx
}

//export moxie_compile_ir_len
func moxie_compile_ir_len(h int32) (n int32) {
	runtime.InitCShared()
	if h < 0 || int32(h) >= int32(len(cctx.irResults)) {
		return 0
	}
	return int32(int32(len(cctx.irResults[h])))
}

//export moxie_compile_ir_copy
func moxie_compile_ir_copy(h int32, dst unsafe.Pointer, capVal int32) (n int32) {
	runtime.InitCShared()
	if h < 0 || int32(h) >= int32(len(cctx.irResults)) {
		return 0
	}
	ir := []byte(cctx.irResults[h])
	_ = ir
	n = int32(int32(len(ir)))
	if n > capVal {
		n = capVal
	}
	if n > 0 {
		buf := unsafe.Slice((*byte)(dst), n)
		_ = buf
		copy(buf, ir[:n])
	}
	return n
}

//export moxie_compile_ir_free
func moxie_compile_ir_free(h int32) {
	runtime.InitCShared()
	if h >= 0 && int32(h) < int32(len(cctx.irResults)) {
		cctx.irResults[h] = moxierun.Lit("")
	}
}

//export moxie_register_package
func moxie_register_package(pathPtr unsafe.Pointer, pathLen int32, namePtr unsafe.Pointer, nameLen int32) {
	runtime.InitCShared()
	path := unsafe.Slice((*byte)(pathPtr), pathLen)
	_ = path
	name := unsafe.Slice((*byte)(namePtr), nameLen)
	_ = name
	cctx.universe.Registry.Set([]byte(path), types.NewTCPackage([]byte(path), []byte(name)))
}

//export moxie_register_func
func moxie_register_func(pkgPathPtr unsafe.Pointer, pkgPathLen int32, namePtr unsafe.Pointer, nameLen int32, sigPtr unsafe.Pointer, sigLen int32) {
	runtime.InitCShared()
	pkgPath := unsafe.Slice((*byte)(pkgPathPtr), pkgPathLen)
	_ = pkgPath
	name := unsafe.Slice((*byte)(namePtr), nameLen)
	_ = name
	sigDesc := unsafe.Slice((*byte)(sigPtr), sigLen)
	_ = sigDesc
	var pkg *types.TCPackage
	_ = pkg
	if si := cctx.universe.Registry.SlotOf([]byte(pkgPath)); si >= 0 {
		pkg = cctx.universe.Registry.RowAt(si)
	}
	if pkg == nil {
		return
	}
	old := cctx.parseTypePkgScope
	_ = old
	cctx.parseTypePkgScope = pkg.Scope
	sig := parseSignatureDesc([]byte(sigDesc))
	_ = sig
	cctx.parseTypePkgScope = old
	pkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCFunc(pkg, []byte(name), sig.Type())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
}

//export moxie_register_var
func moxie_register_var(pkgPathPtr unsafe.Pointer, pkgPathLen int32, namePtr unsafe.Pointer, nameLen int32, typDescPtr unsafe.Pointer, typDescLen int32) {
	runtime.InitCShared()
	pkgPath := unsafe.Slice((*byte)(pkgPathPtr), pkgPathLen)
	_ = pkgPath
	name := unsafe.Slice((*byte)(namePtr), nameLen)
	_ = name
	typDesc := unsafe.Slice((*byte)(typDescPtr), typDescLen)
	_ = typDesc
	var pkg *types.TCPackage
	_ = pkg
	if si := cctx.universe.Registry.SlotOf([]byte(pkgPath)); si >= 0 {
		pkg = cctx.universe.Registry.RowAt(si)
	}
	if pkg == nil {
		return
	}
	typ := parseTypeDesc([]byte(typDesc))
	_ = typ
	pkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCVar(pkg, []byte(name), typ)
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
}

//export moxie_register_const
func moxie_register_const(pkgPathPtr unsafe.Pointer, pkgPathLen int32, namePtr unsafe.Pointer, nameLen int32, typDescPtr unsafe.Pointer, typDescLen int32, val int64) {
	runtime.InitCShared()
	pkgPath := unsafe.Slice((*byte)(pkgPathPtr), pkgPathLen)
	_ = pkgPath
	name := unsafe.Slice((*byte)(namePtr), nameLen)
	_ = name
	typDesc := unsafe.Slice((*byte)(typDescPtr), typDescLen)
	_ = typDesc
	var pkg *types.TCPackage
	_ = pkg
	if si := cctx.universe.Registry.SlotOf([]byte(pkgPath)); si >= 0 {
		pkg = cctx.universe.Registry.RowAt(si)
	}
	if pkg == nil {
		return
	}
	typ := parseTypeDesc([]byte(typDesc))
	_ = typ
	pkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCConst(pkg, []byte(name), typ, func() types.ConstVal {
			__moxie_recv := (&types.ConstInt{Kind: types.ConstIntKind, V: val})
			return __moxie_recv.Const()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
}

//export moxie_register_const_string
func moxie_register_const_string(pkgPathPtr unsafe.Pointer, pkgPathLen int32, namePtr unsafe.Pointer, nameLen int32, valPtr unsafe.Pointer, valLen int32) {
	runtime.InitCShared()
	pkgPath := unsafe.Slice((*byte)(pkgPathPtr), pkgPathLen)
	_ = pkgPath
	name := unsafe.Slice((*byte)(namePtr), nameLen)
	_ = name
	val := unsafe.Slice((*byte)(valPtr), valLen)
	_ = val
	var pkg *types.TCPackage
	_ = pkg
	if si := cctx.universe.Registry.SlotOf([]byte(pkgPath)); si >= 0 {
		pkg = cctx.universe.Registry.RowAt(si)
	}
	if pkg == nil {
		return
	}
	pkg.Scope.Insert(func() types.Object {
		__moxie_recv := types.NewTCConst(pkg, []byte(name), types.Typ[types.UntypedString].Type(), func() types.ConstVal {
			__moxie_recv := (&types.ConstStr{Kind: types.ConstStrKind, S: []byte(val)})
			return __moxie_recv.Const()
		}())
		_ = __moxie_recv
		return __moxie_recv.Object()
	}())
}

//export moxie_register_iface
func moxie_register_iface(pkgPathPtr unsafe.Pointer, pkgPathLen int32, namePtr unsafe.Pointer, nameLen int32, methodsPtr unsafe.Pointer, methodsLen int32) {
	runtime.InitCShared()
	pkgPath := unsafe.Slice((*byte)(pkgPathPtr), pkgPathLen)
	_ = pkgPath
	name := unsafe.Slice((*byte)(namePtr), nameLen)
	_ = name
	methodsDesc := unsafe.Slice((*byte)(methodsPtr), methodsLen)
	_ = methodsDesc
	var pkg *types.TCPackage
	_ = pkg
	if si := cctx.universe.Registry.SlotOf([]byte(pkgPath)); si >= 0 {
		pkg = cctx.universe.Registry.RowAt(si)
	}
	if pkg == nil {
		return
	}
	var methods ifaceMethodList
	_ = methods
	if int32(len(methodsDesc)) != 0 {
		parts := splitSemicolon([]byte(methodsDesc))
		_ = parts
		for _, p := range parts {
			_ = p
			var eqIdx int32 = -1
			_ = eqIdx
			for i := int32(0); i < int32(len(p)); i++ {
				if p[i] == '=' {
					eqIdx = i
					break
				}
			}
			if eqIdx < 0 {
				continue
			}
			mname := []byte(p[:eqIdx])
			_ = mname
			msig := parseSignatureDesc([]byte(p[eqIdx+1:]))
			_ = msig
			methods.add(types.NewTCIfaceMethod([]byte(mname), msig))
		}
	}
	iface := types.NewTCInterface(methods, nil)
	_ = iface
	iface.Complete()
	tn := types.NewTypeName(pkg, []byte(name), iface.Type())
	_ = tn
	pkg.Scope.Insert(tn.Object())
}

//export moxie_register_type
func moxie_register_type(pkgPathPtr unsafe.Pointer, pkgPathLen int32, namePtr unsafe.Pointer, nameLen int32, underlyingPtr unsafe.Pointer, underlyingLen int32) {
	runtime.InitCShared()
	pkgPath := unsafe.Slice((*byte)(pkgPathPtr), pkgPathLen)
	_ = pkgPath
	name := unsafe.Slice((*byte)(namePtr), nameLen)
	_ = name
	var pkg *types.TCPackage
	_ = pkg
	if si := cctx.universe.Registry.SlotOf([]byte(pkgPath)); si >= 0 {
		pkg = cctx.universe.Registry.RowAt(si)
	}
	if pkg == nil {
		return
	}
	var underlying types.Type
	_ = underlying
	if underlyingLen > 0 {
		desc := unsafe.Slice((*byte)(underlyingPtr), underlyingLen)
		_ = desc
		underlying = parseTypeDesc([]byte(desc))
	} else {
		underlying = func() types.Type {
			__moxie_recv := types.NewTCStruct(nil, nil)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	tn := types.NewTypeName(pkg, []byte(name), nil)
	_ = tn
	types.NewNamed(tn, underlying)
	pkg.Scope.Insert(tn.Object())
}

//export moxie_register_method
func moxie_register_method(pkgPathPtr unsafe.Pointer, pkgPathLen int32, typeNamePtr unsafe.Pointer, typeNameLen int32, methodNamePtr unsafe.Pointer, methodNameLen int32, sigPtr unsafe.Pointer, sigLen int32, ptrRecv int32) {
	runtime.InitCShared()
	pkgPath := unsafe.Slice((*byte)(pkgPathPtr), pkgPathLen)
	_ = pkgPath
	typeName := unsafe.Slice((*byte)(typeNamePtr), typeNameLen)
	_ = typeName
	methodName := unsafe.Slice((*byte)(methodNamePtr), methodNameLen)
	_ = methodName
	sigDesc := unsafe.Slice((*byte)(sigPtr), sigLen)
	_ = sigDesc
	var pkg *types.TCPackage
	_ = pkg
	if si := cctx.universe.Registry.SlotOf([]byte(pkgPath)); si >= 0 {
		pkg = cctx.universe.Registry.RowAt(si)
	}
	if pkg == nil {
		return
	}
	obj := pkg.Scope.Lookup([]byte(typeName))
	_ = obj
	if obj == nil {
		return
	}
	tn := types.AsTypeName(obj)
	_ = tn
	ok := tn != nil
	_ = ok
	if !ok {
		return
	}
	named := types.AsNamed(tn.Typ)
	_ = named
	ok = named != nil
	if !ok {
		return
	}
	old := cctx.parseTypePkgScope
	_ = old
	cctx.parseTypePkgScope = pkg.Scope
	sig := parseSignatureDesc([]byte(sigDesc))
	_ = sig
	cctx.parseTypePkgScope = old
	var recvType types.Type = named.Type()
	_ = recvType
	if ptrRecv != 0 {
		recvType = func() types.Type {
			__moxie_recv := types.NewPointer(named.Type())
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	sig = types.NewSignature(types.NewTCVar(pkg, moxierun.Lit(""), recvType), sig.Params, sig.Results, sig.Variadic)
	fn := types.NewTCFunc(pkg, []byte(methodName), sig.Type())
	_ = fn
	if ptrRecv != 0 {
		fn.PtrRecv = true
	}
	named.AddMethod(fn)
}

func splitSemicolon(s []byte) (ss [][]byte) {
	var parts strlist
	_ = parts
	var start int32 = 0
	_ = start
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] == ';' {
			parts.add([]byte(s[start:i]))
			start = i + 1
		}
	}
	parts.add([]byte(s[start:]))
	return parts
}

//export moxie_clear_imports
func moxie_clear_imports() {
	runtime.InitCShared()
	cctx.universe.Registry.Clear()
}

func mxhHexEncode(s []byte) (out []byte) {
	digits := moxierun.Lit("0123456789abcdef")
	_ = digits
	b := make(bytesBuf, 0, int32(len(s))*2)
	_ = b
	for i := int32(0); i < int32(int32(len(s))); i++ {
		c := s[i]
		_ = c
		b.add(digits[c>>4])
		b.add(digits[c&15])
	}
	return b
}

func mxhHexVal(c byte) (v byte, ok bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	}
	return 0, false
}

func mxhHexDecode(s []byte) (out []byte, ok bool) {
	if int32(len(s))%2 != 0 {
		return moxierun.Lit(""), false
	}
	b := make(bytesBuf, 0, int32(len(s))/2)
	_ = b
	for i := int32(0); i < int32(int32(len(s))); i += 2 {
		hi, ok1 := mxhHexVal(s[i])
		_ = hi
		_ = ok1
		lo, ok2 := mxhHexVal(s[i+1])
		_ = lo
		_ = ok2
		if !ok1 || !ok2 {
			return moxierun.Lit(""), false
		}
		b.add(hi<<4 | lo)
	}
	return moxierun.Clone(b), true
}

func mxhSplitFieldTag(f []byte) (body []byte, tag []byte) {
	depth := int32(0)
	_ = depth
	mark := int32(-1)
	_ = mark
	for i := int32(0); i < int32(int32(len(f))); i++ {
		switch f[i] {
		case '{', '[', '(':
			depth++
		case '}', ']', ')':
			if depth > 0 {
				depth--
			}
		case '#':
			if depth == 0 {
				mark = i
			}
		}
	}
	if mark < 0 {
		return []byte(f), moxierun.Lit("")
	}
	dec, _ := mxhHexDecode([]byte(f[mark+1:]))
	_ = dec
	return []byte(f[:mark]), []byte(dec)
}

func parseTypeDesc(desc []byte) (t types.Type) {
	switch {
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("bool")):
		return types.Typ[types.Bool].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("int8")):
		return types.Typ[types.Int8].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("int16")):
		return types.Typ[types.Int16].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("int32")):
		return types.Typ[types.Int32].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("int64")):
		return types.Typ[types.Int64].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("uint8")), moxierun.BytesEqual([]byte(desc), moxierun.Lit("byte")):
		return types.Typ[types.Uint8].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("uint16")):
		return types.Typ[types.Uint16].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("uint32")):
		return types.Typ[types.Uint32].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("uint64")):
		return types.Typ[types.Uint64].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("float32")):
		return types.Typ[types.Float32].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("float64")):
		return types.Typ[types.Float64].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("string")):
		return types.Typ[types.TCString].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("ptr")):
		return types.Typ[types.UnsafePointer].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("untyped_bool")):
		return types.Typ[types.UntypedBool].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("untyped_int")):
		return types.Typ[types.UntypedInt].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("untyped_rune")):
		return types.Typ[types.UntypedRune].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("untyped_float")):
		return types.Typ[types.UntypedFloat].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("untyped_string")):
		return types.Typ[types.UntypedString].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("untyped_nil")):
		return types.Typ[types.UntypedNil].Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("error")):
		errorSig := types.NewSignature(nil, nil, types.NewTuple(types.NewTCVar(nil, moxierun.Lit(""), types.Typ[types.TCString].Type())), false)
		errorIface := types.NewTCInterface([]*types.IfaceMethod{types.NewTCIfaceMethod(moxierun.Lit("Error"), errorSig), types.NewTCIfaceMethod(moxierun.Lit("String"), errorSig)}, nil)
		errorIface.Complete()
		return errorIface.Type()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("struct")), moxierun.BytesEqual([]byte(desc), moxierun.Lit("struct{}")):
		return func() types.Type {
			__moxie_recv := types.NewTCStruct(nil, nil)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	case moxierun.BytesEqual([]byte(desc), moxierun.Lit("__any")):
		emptyIface := types.NewTCInterface(nil, nil)
		emptyIface.Complete()
		return emptyIface.Type()
	}

	if int32(len(desc)) > 1 && desc[0] == '$' {
		tpName := []byte(desc[1:])
		_ = tpName
		tn := types.NewTypeName(nil, []byte(tpName), nil)
		_ = tn
		return func() types.Type {
			__moxie_recv := types.NewTypeParam(tn, nil)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if int32(len(desc)) > 7 && moxierun.BytesEqual([]byte(desc[:7]), moxierun.Lit("struct{")) && desc[int32(len(desc))-1] == '}' {
		inner := []byte(desc[7 : int32(len(desc))-1])
		_ = inner
		if int32(len(inner)) == 0 {
			return func() types.Type {
				__moxie_recv := types.NewTCStruct(nil, nil)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
		fields := splitCommaBalanced([]byte(inner))
		_ = fields
		vars := make(varList, 0, int32(len(fields)))
		_ = vars
		tags := make(strlist, 0, int32(len(fields)))
		_ = tags
		for _, f0 := range fields {
			_ = f0
			f, ftag := mxhSplitFieldTag([]byte(f0))
			_ = f
			_ = ftag
			var ci int32 = -1
			_ = ci
			for k := int32(0); k < int32(len(f)); k++ {
				if f[k] == ':' {
					ci = k
					break
				}
			}
			if ci < 0 {
				continue
			}
			fname := []byte(f[:ci])
			_ = fname
			anon := false
			_ = anon
			if int32(len(fname)) > 0 && fname[0] == '@' {
				fname = []byte(fname[1:])
				anon = true
			}
			ftype := parseTypeDesc([]byte(f[ci+1:]))
			_ = ftype
			v := types.NewTCVar(nil, []byte(fname), ftype)
			_ = v
			v.Anonymous = anon
			vars.add(v)
			tags.add([]byte(ftag))
		}
		return func() types.Type {
			__moxie_recv := types.NewTCStruct(vars, tags)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if int32(len(desc)) > 2 && desc[0] == '[' && desc[1] == ']' {
		elem := parseTypeDesc([]byte(desc[2:]))
		_ = elem
		if b := types.AsBasic(elem); b != nil && (b.Kind == types.Uint8) {
			return types.Typ[types.TCString].Type()
		}
		return func() types.Type {
			__moxie_recv := types.NewSlice(elem)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if int32(len(desc)) > 2 && desc[0] == '[' && desc[1] != ']' {
		closeBrack := int32(-1)
		_ = closeBrack
		for k := int32(1); k < int32(int32(len(desc))); k++ {
			if desc[k] == ']' {
				closeBrack = k
				break
			}
		}
		if closeBrack > 1 {
			n := types.ParseIntLocal([]byte(desc[1:closeBrack]))
			_ = n
			elem := parseTypeDesc([]byte(desc[closeBrack+1:]))
			_ = elem
			return func() types.Type {
				__moxie_recv := types.NewArray(elem, n)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	}
	if int32(len(desc)) > 1 && desc[0] == '*' {
		return func() types.Type {
			__moxie_recv := types.NewPointer(parseTypeDesc([]byte(desc[1:])))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if int32(len(desc)) > 5 && moxierun.BytesEqual([]byte(desc[:5]), moxierun.Lit("func(")) && desc[int32(len(desc))-1] == ')' {
		return func() types.Type {
			__moxie_recv := parseSignatureDesc([]byte(desc[5 : int32(len(desc))-1]))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if int32(len(desc)) > 5 && moxierun.BytesEqual([]byte(desc[:5]), moxierun.Lit("chan:")) {
		return func() types.Type {
			__moxie_recv := types.NewTCChan(types.TCSendRecv, parseTypeDesc([]byte(desc[5:])))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if int32(len(desc)) > 7 && moxierun.BytesEqual([]byte(desc[:7]), moxierun.Lit("chan<-:")) {
		return func() types.Type {
			__moxie_recv := types.NewTCChan(types.TCSendOnly, parseTypeDesc([]byte(desc[7:])))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if int32(len(desc)) > 7 && moxierun.BytesEqual([]byte(desc[:7]), moxierun.Lit("<-chan:")) {
		return func() types.Type {
			__moxie_recv := types.NewTCChan(types.TCRecvOnly, parseTypeDesc([]byte(desc[7:])))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if int32(len(desc)) > 4 && moxierun.BytesEqual([]byte(desc[:4]), moxierun.Lit("map[")) {
		depth := int32(0)
		_ = depth
		closeBrack := int32(-1)
		_ = closeBrack
		for k := int32(4); k < int32(int32(len(desc))); k++ {
			if desc[k] == '[' {
				depth++
			} else if desc[k] == ']' {
				if depth == 0 {
					closeBrack = k
					break
				}
				depth--
			}
		}
		if closeBrack > 4 {
			key := parseTypeDesc([]byte(desc[4:closeBrack]))
			_ = key
			val := parseTypeDesc([]byte(desc[closeBrack+1:]))
			_ = val
			return func() types.Type {
				__moxie_recv := types.NewTCMap(key, val)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
	}
	dotIdx := int32(-1)
	_ = dotIdx
	for i := int32(int32(len(desc))) - 1; i >= 0; i-- {
		if desc[i] == '.' {
			dotIdx = i
			break
		}
	}
	if dotIdx > 0 {
		pkgPath := []byte(desc[:dotIdx])
		_ = pkgPath
		typeName := []byte(desc[dotIdx+1:])
		_ = typeName
		extPkg := (*types.TCPackage)(nil)
		_ = extPkg
		if si := cctx.universe.Registry.SlotOf([]byte(pkgPath)); si >= 0 {
			extPkg = cctx.universe.Registry.RowAt(si)
		}
		if extPkg != nil {
			obj := extPkg.Scope.Lookup([]byte(typeName))
			_ = obj
			if tn := types.AsTypeName(obj); tn != nil && tn.Typ != nil {
				return tn.Typ
			}
		}
	}
	if cctx.parseTypePkgScope != nil {
		obj := cctx.parseTypePkgScope.Lookup([]byte(desc))
		_ = obj
		if tn := types.AsTypeName(obj); tn != nil && (tn != nil && tn.Typ != nil) {
			return tn.Typ
		}
	}

	if types.Universe != nil {
		obj := types.Universe.Lookup([]byte(desc))
		_ = obj
		if tn := types.AsTypeName(obj); tn != nil && (tn != nil && tn.Typ != nil) {
			return tn.Typ
		}
	}

	mxutil.WriteStr(2, moxierun.ConcatN([][]byte{moxierun.Lit("  warning: unresolved mxh type descriptor '"), []byte(desc), moxierun.Lit("'\n")}))
	return types.Typ[types.Int32].Type()
}

func parseSignatureDesc(desc []byte) (s *types.Signature) {
	var arrow int32 = -1
	_ = arrow
	var depth int32 = 0
	_ = depth
	for i := int32(0); i < int32(len(desc))-1; i++ {
		switch desc[i] {
		case '{', '[', '(':
			depth++
		case '}', ']', ')':
			depth--
		case '-':
			if depth == 0 && desc[i+1] == '>' {
				arrow = i
			}
		}
		if arrow >= 0 {
			break
		}
	}
	var paramStr, resultStr []byte
	_ = paramStr
	_ = resultStr
	if arrow >= 0 {
		paramStr = []byte(desc[:arrow])
		resultStr = []byte(desc[arrow+2:])
	} else {
		paramStr = []byte(desc)
	}
	variadic := false
	_ = variadic
	var params varList
	_ = params
	if int32(len(paramStr)) != 0 {
		parts := splitCommaBalanced([]byte(paramStr))
		_ = parts
		params = make(varList, 0, int32(len(parts)))
		for __moxie_i, p := range parts {
			_ = __moxie_i
			_ = p
			var pi int32 = int32(__moxie_i)
			_ = pi
			if pi == int32(len(parts))-1 && int32(len(p)) > 3 && moxierun.BytesEqual([]byte(p[:3]), moxierun.Lit("...")) {
				variadic = true
				params.add(types.NewTCVar(nil, moxierun.Lit(""), func() types.Type {
					__moxie_recv := types.NewSlice(parseTypeDesc([]byte(p[3:])))
					_ = __moxie_recv
					return __moxie_recv.Type()
				}()))
				continue
			}
			params.add(types.NewTCVar(nil, moxierun.Lit(""), parseTypeDesc([]byte(p))))
		}
	}
	var results varList
	_ = results
	if int32(len(resultStr)) != 0 {
		parts := splitCommaBalanced([]byte(resultStr))
		_ = parts
		results = make(varList, 0, int32(len(parts)))
		for _, r := range parts {
			_ = r
			results.add(types.NewTCVar(nil, moxierun.Lit(""), parseTypeDesc([]byte(r))))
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

func splitCommaBalanced(s []byte) (ss [][]byte) {

	n := int32(1)
	_ = n
	depth := int32(0)
	_ = depth
	inTag := false
	_ = inTag
	for i := int32(0); i < int32(len(s)); i++ {
		switch s[i] {
		case '`':
			inTag = !inTag
		case '{', '[', '(':
			if !inTag {
				depth++
			}
		case '}', ']', ')':
			if !inTag {
				depth--
			}
		case ',':
			if depth == 0 && !inTag {
				n++
			}
		}
	}
	parts := make(strlist, 0, n)
	_ = parts
	start := int32(0)
	_ = start
	depth = 0
	inTag = false
	for i := int32(0); i < int32(len(s)); i++ {
		switch s[i] {
		case '`':
			inTag = !inTag
		case '{', '[', '(':
			if !inTag {
				depth++
			}
		case '}', ']', ')':
			if !inTag {
				depth--
			}
		case ',':
			if depth == 0 && !inTag {
				parts.add([]byte(s[start:i]))
				start = i + 1
			}
		}
	}
	parts.add([]byte(s[start:]))
	return parts
}
