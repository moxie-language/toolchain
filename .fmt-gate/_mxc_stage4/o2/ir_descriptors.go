package main

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/token"
	"moxieout/moxielang.dev/pkg/types"
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

var rtKindBool int32 = 1

var rtKindInt int32 = 2

var rtKindInt8 int32 = 3

var rtKindInt16 int32 = 4

var rtKindInt32 int32 = 5

var rtKindInt64 int32 = 6

var rtKindUint int32 = 7

var rtKindUint8 int32 = 8

var rtKindUint16 int32 = 9

var rtKindUint32 int32 = 10

var rtKindUint64 int32 = 11

var rtKindUintptr int32 = 12

var rtKindFloat32 int32 = 13

var rtKindFloat64 int32 = 14

var rtKindComplex64 int32 = 15

var rtKindComplex128 int32 = 16

var rtKindBytes int32 = 17

var rtKindUnsafePointer int32 = 18

var rtKindChan int32 = 19

var rtKindInterface int32 = 20

var rtKindPointer int32 = 21

var rtKindSlice int32 = 22

var rtKindArray int32 = 23

var rtKindFunc int32 = 24

var rtKindMap int32 = 25

var rtKindStruct int32 = 26

var rtFlagNamed int32 = 32

var rtFlagComparable int32 = 64

var rtFlagIsBinary int32 = 128

var rtKindInvalid int32 = 0

func basicTypeDescName(k types.BasicKind) (s []byte) {
	switch k {
	case types.Bool, types.UntypedBool:
		return moxierun.Lit("bool")
	case types.Int8:
		return moxierun.Lit("int8")
	case types.Int16:
		return moxierun.Lit("int16")
	case types.Int32, types.UntypedInt, types.UntypedRune:
		return moxierun.Lit("int32")
	case types.Int64:
		return moxierun.Lit("int64")
	case types.Uint8:
		return moxierun.Lit("uint8")
	case types.Uint16:
		return moxierun.Lit("uint16")
	case types.Uint32:
		return moxierun.Lit("uint32")
	case types.Uint64:
		return moxierun.Lit("uint64")
	case types.Uintptr:
		return moxierun.Lit("uintptr")
	case types.Float32:
		return moxierun.Lit("float32")
	case types.Float64, types.UntypedFloat:
		return moxierun.Lit("float64")
	case types.TCString, types.UntypedString:
		return moxierun.Lit("bytes")
	case types.UnsafePointer:
		return moxierun.Lit("unsafe.Pointer")
	}
	return moxierun.Lit("invalid")
}

func (e *irEmitter) typeDescName(t types.Type) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).typeDescName called on nil"))
	}
	if t == nil {
		return moxierun.Lit("basic:invalid")
	}
	if hit, ok := e.descNames.get(t); ok {
		return []byte(hit)
	}
	if e.compileArena == nil || runtime.CurrentArena() != e.compileArena {
		return []byte(e.typeDescNameInner(t))
	}
	s = []byte(e.typeDescNameInner(t))
	e.descNames.set(t, []byte(s))
	return []byte(s)
}

func (e *irEmitter) typeDescNameInner(t types.Type) (s []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).typeDescNameInner called on nil"))
	}
	if t == nil {
		return moxierun.Lit("basic:invalid")
	}
	if b := types.AsBasic(t); b != nil {
		if b == nil {
			mxutil.WriteStr(2, moxierun.Lit("DBG DESC typed-nil Basic\n"))
			return moxierun.Lit("basic:invalid")
		}
		return []byte(moxierun.Concat(moxierun.Lit("basic:"), []byte(basicTypeDescName(b.Kind))))
	}
	if named := types.AsNamed(t); named != nil {
		if named == nil {
			mxutil.WriteStr(2, moxierun.Lit("DBG DESC typed-nil Named\n"))
			return moxierun.Lit("named:unknown")
		}
		if named.Obj == nil {
			return moxierun.Lit("named:unknown")
		}

		nm := moxierun.Lit("named:")
		_ = nm
		if named.Obj.Pkg == nil {
			nm = moxierun.Concat([]byte(nm), []byte(named.Obj.Name))
		} else {
			nm = moxierun.ConcatN([][]byte{[]byte(nm), []byte(normalizePkgPath([]byte(named.Obj.Pkg.Path))), moxierun.Lit("."), []byte(named.Obj.Name)})
		}

		nm = moxierun.Concat([]byte(nm), []byte(localTypeTagOf(named.Obj)))
		if int32(len(named.TArgs)) > 0 {
			nm = moxierun.Concat([]byte(nm), moxierun.Lit("["))
			for __moxie_i, ta := range named.TArgs {
				_ = __moxie_i
				_ = ta
				var i int32 = int32(__moxie_i)
				_ = i
				if i > 0 {
					nm = moxierun.Concat([]byte(nm), moxierun.Lit(","))
				}
				nm = moxierun.Concat([]byte(nm), []byte(e.typeDescName(ta)))
			}
			nm = moxierun.Concat([]byte(nm), moxierun.Lit("]"))
		}
		return []byte(nm)
	}
	if p := types.AsPointer(t); p != nil {
		if p == nil {
			mxutil.WriteStr(2, moxierun.Lit("DBG DESC typed-nil Pointer\n"))
			return moxierun.Lit("pointer:basic:invalid")
		}
		return []byte(moxierun.Concat(moxierun.Lit("pointer:"), []byte(e.typeDescName(p.Base))))
	}
	if sl := types.AsSlice(t); sl != nil {
		if sl == nil {
			mxutil.WriteStr(2, moxierun.Lit("DBG DESC typed-nil Slice\n"))
			return moxierun.Lit("slice:basic:invalid")
		}
		if b := types.AsBasic(types.SafeUnderlying(sl.Elem)); b != nil && (b != nil && b.Kind == types.Uint8) {
			return moxierun.Lit("basic:bytes")
		}
		return []byte(moxierun.Concat(moxierun.Lit("slice:"), []byte(e.typeDescName(sl.Elem))))
	}
	if arr := types.AsArray(t); arr != nil {
		if arr == nil {
			mxutil.WriteStr(2, moxierun.Lit("DBG DESC typed-nil Array\n"))
			return moxierun.Lit("array:0:basic:invalid")
		}
		al := arr.Len
		_ = al
		if al < 0 {
			al = 0
		}
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("array:"), []byte(token.Itoa64(al)), moxierun.Lit(":"), []byte(e.typeDescName(arr.Elem))}))
	}
	if m := types.AsTCMap(t); m != nil {
		if m == nil {
			mxutil.WriteStr(2, moxierun.Lit("DBG DESC typed-nil TCMap\n"))
			return moxierun.Lit("map:{basic:invalid,basic:invalid}")
		}
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("map:{"), []byte(e.typeDescName(m.Key)), moxierun.Lit(","), []byte(e.typeDescName(m.Elem)), moxierun.Lit("}")}))
	}
	if ch := types.AsTCChan(t); ch != nil {
		if ch == nil {
			mxutil.WriteStr(2, moxierun.Lit("DBG DESC typed-nil TCChan\n"))
			return moxierun.Lit("chan:sr:basic:invalid")
		}
		dir := moxierun.Lit("sr:")
		_ = dir
		if ch.Dir == types.TCSendOnly {
			dir = moxierun.Lit("s:")
		} else if ch.Dir == types.TCRecvOnly {
			dir = moxierun.Lit("r:")
		}
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("chan:"), []byte(dir), []byte(e.typeDescName(ch.Elem))}))
	}
	if iface := types.AsTCInterface(t); iface != nil {
		if iface == nil {
			mxutil.WriteStr(2, moxierun.Lit("DBG DESC typed-nil TCInterface\n"))
			return moxierun.Lit("interface:{}")
		}

		cnt := iface.NumMethods()
		_ = cnt
		nparts := 4*cnt + 2
		_ = nparts
		parts := make([][]byte, nparts)
		_ = parts
		k := int32(0)
		_ = k
		parts[k] = moxierun.Lit("interface:{")
		k++
		for i := int32(0); i < cnt; i++ {
			if i > 0 {
				parts[k] = moxierun.Lit(",")
				k++
			}
			m := iface.Method(i)
			_ = m
			if m == nil {
				continue
			}
			nm := []byte(m.Name)
			_ = nm
			if !(int32(len(nm)) > 0 && nm[0] >= 'A' && nm[0] <= 'Z') {
				nm = moxierun.Concat([]byte(moxierun.Concat(moxierun.Lit("?"), moxierun.Lit("."))), []byte(nm))
			}
			parts[k] = nm
			parts[k+1] = moxierun.Lit(":")
			parts[k+2] = e.typeDescName(m.Sig.Type())
			k += 3
		}
		parts[k] = moxierun.Lit("}")
		k++
		return []byte(joinStrs(moxierun.Reslice(parts, int32(0), int32(k))))
	}
	if st := types.AsTCStruct(t); st != nil {
		if st == nil {
			mxutil.WriteStr(2, moxierun.Lit("DBG DESC typed-nil TCStruct\n"))
			return moxierun.Lit("struct:{}")
		}
		nf := st.NumFields()
		_ = nf
		nparts := 6*nf + 2
		_ = nparts
		parts := make([][]byte, nparts)
		_ = parts
		k := int32(0)
		_ = k
		parts[k] = moxierun.Lit("struct:{")
		k++
		for i := int32(0); i < nf; i++ {
			if i > 0 {
				parts[k] = moxierun.Lit(",")
				k++
			}
			f := st.Field(i)
			_ = f
			if f == nil {
				mxutil.WriteStr(2, moxierun.Lit("DBG DESC nil struct field\n"))
				continue
			}
			if f.Anonymous {
				parts[k] = moxierun.Lit("#")
				k++
			}
			parts[k] = f.Name
			parts[k+1] = moxierun.Lit(":")
			parts[k+2] = e.typeDescName(f.Typ)
			k += 3
			if tag := []byte(st.Tag(i)); int32(len(tag)) != 0 {
				parts[k] = moxierun.ConcatN([][]byte{moxierun.Lit("`"), []byte(tag), moxierun.Lit("`")})
				k++
			}
		}
		parts[k] = moxierun.Lit("}")
		k++
		return []byte(joinStrs(moxierun.Reslice(parts, int32(0), int32(k))))
	}
	if sig := types.AsSignature(t); sig != nil {
		if sig == nil {
			mxutil.WriteStr(2, moxierun.Lit("DBG DESC typed-nil Signature\n"))
			return moxierun.Lit("func:{}{}")
		}
		np, nr := int32(0), int32(0)
		_ = np
		_ = nr
		if sig.Params != nil {
			np = int32(sig.Params.Len())
		}
		if sig.Results != nil {
			nr = int32(sig.Results.Len())
		}
		nparts := 2*np + 2*nr + 4
		_ = nparts
		parts := make([][]byte, nparts)
		_ = parts
		k := int32(0)
		_ = k
		parts[k] = moxierun.Lit("func:{")
		k++
		for i := int32(0); i < np; i++ {
			if i > 0 {
				parts[k] = moxierun.Lit(",")
				k++
			}
			pt := sig.Params.At(i)
			_ = pt
			if pt == nil || pt.Typ == nil {
				continue
			}
			parts[k] = e.typeDescName(pt.Typ)
			k++
		}
		parts[k] = moxierun.Lit("}{")
		k++
		for i := int32(0); i < nr; i++ {
			if i > 0 {
				parts[k] = moxierun.Lit(",")
				k++
			}
			rt := sig.Results.At(i)
			_ = rt
			if rt == nil || rt.Typ == nil {
				continue
			}
			parts[k] = e.typeDescName(rt.Typ)
			k++
		}
		parts[k] = moxierun.Lit("}")
		k++
		return []byte(joinStrs(moxierun.Reslice(parts, int32(0), int32(k))))
	}
	return moxierun.Lit("basic:invalid")
}

func runtimeKindOf(t types.Type) (k int32) {
	u := types.SafeUnderlying(t)
	_ = u
	if tt := types.AsBasic(u); tt != nil {
		switch tt.Kind {
		case types.Bool, types.UntypedBool:
			return rtKindBool
		case types.Int8:
			return rtKindInt8
		case types.Int16:
			return rtKindInt16
		case types.Int32, types.UntypedInt, types.UntypedRune:
			return rtKindInt32
		case types.Int64:
			return rtKindInt64
		case types.Uint8:
			return rtKindUint8
		case types.Uint16:
			return rtKindUint16
		case types.Uint32:
			return rtKindUint32
		case types.Uint64:
			return rtKindUint64
		case types.Uintptr:
			return rtKindUintptr
		case types.Float32:
			return rtKindFloat32
		case types.Float64, types.UntypedFloat:
			return rtKindFloat64
		case types.TCString, types.UntypedString:
			return rtKindBytes
		case types.UnsafePointer:
			return rtKindUnsafePointer
		}
	}
	if tt := types.AsPointer(u); tt != nil {
		return rtKindPointer
	}
	if tt := types.AsSlice(u); tt != nil {

		if b := types.AsBasic(types.SafeUnderlying(tt.Elem)); b != nil && (b.Kind == types.Uint8) {
			return rtKindBytes
		}
		return rtKindSlice
	}
	if tt := types.AsArray(u); tt != nil {
		return rtKindArray
	}
	if tt := types.AsTCMap(u); tt != nil {
		return rtKindMap
	}
	if tt := types.AsTCChan(u); tt != nil {
		return rtKindChan
	}
	if tt := types.AsTCInterface(u); tt != nil {
		return rtKindInterface
	}
	if tt := types.AsSignature(u); tt != nil {
		return rtKindFunc
	}
	if tt := types.AsTCStruct(u); tt != nil {
		return rtKindStruct
	}
	return rtKindInvalid
}

func typeDescComparable(t types.Type) (ok bool) {
	if t == nil {
		return false
	}
	u := types.SafeUnderlying(t)
	_ = u
	if tt := types.AsBasic(u); tt != nil {
		return tt.Kind != types.UnsafePointer
	}
	if tt := types.AsPointer(u); tt != nil {
		return true
	}
	if tt := types.AsTCChan(u); tt != nil {
		return true
	}
	if tt := types.AsTCInterface(u); tt != nil {
		return true
	}
	if tt := types.AsSlice(u); tt != nil {
		return false
	}
	if tt := types.AsTCMap(u); tt != nil {
		return false
	}
	if tt := types.AsSignature(u); tt != nil {
		return false
	}
	if tt := types.AsArray(u); tt != nil {
		return typeDescComparable(tt.Elem)
	}
	if tt := types.AsTCStruct(u); tt != nil {
		for i := int32(0); i < tt.NumFields(); i++ {
			if !typeDescComparable(tt.Field(i).Typ) {
				return false
			}
		}
		return true
	}
	return false
}

func descPtrSize() (n int32) {
	if moxierun.BytesEqual([]byte(mxutil.TargetArch()), moxierun.Lit("wasm")) {
		return 4
	}
	return 8
}

func typeDescSize(t types.Type) (sz int32) {
	u := types.SafeUnderlying(t)
	_ = u
	if tt := types.AsBasic(u); tt != nil {
		switch tt.Kind {
		case types.Bool, types.UntypedBool, types.Int8, types.Uint8:
			return 1
		case types.Int16, types.Uint16:
			return 2
		case types.Int32, types.Uint32, types.Float32, types.UntypedInt, types.UntypedRune:
			return 4
		case types.Int64, types.Uint64, types.Float64, types.UntypedFloat:
			return 8
		case types.TCString, types.UntypedString:
			return descPtrSize() * 3
		case types.UnsafePointer:
			return descPtrSize()
		}
	}
	if tt := types.AsPointer(u); tt != nil {
		return descPtrSize()
	}
	if tt := types.AsTCMap(u); tt != nil {
		return descPtrSize()
	}
	if tt := types.AsTCChan(u); tt != nil {
		return descPtrSize()
	}
	if tt := types.AsSignature(u); tt != nil {

		return descPtrSize() * 2
	}
	if tt := types.AsSlice(u); tt != nil {
		return descPtrSize() * 3
	}
	if tt := types.AsTCInterface(u); tt != nil {
		return descPtrSize() * 2
	}
	if tt := types.AsArray(u); tt != nil {

		es := typeDescSize(tt.Elem)
		_ = es
		ea := typeDescAlign(tt.Elem)
		_ = ea
		if ea <= 0 {
			ea = 1
		}
		n := int32(tt.Len)
		_ = n
		if n <= 0 {
			return 0
		}
		stride := (es + ea - 1) &^ (ea - 1)
		_ = stride
		return n * stride
	}
	if tt := types.AsTCStruct(u); tt != nil {
		off := int32(0)
		_ = off
		maxal := int32(1)
		_ = maxal
		for i := int32(0); i < tt.NumFields(); i++ {
			fa := typeDescAlign(tt.Field(i).Typ)
			_ = fa
			if fa > maxal {
				maxal = fa
			}
			off = (off + fa - 1) &^ (fa - 1)
			off += typeDescSize(tt.Field(i).Typ)
		}
		return (off + maxal - 1) &^ (maxal - 1)
	}
	return 0
}

func typeDescAlign(t types.Type) (al int32) {
	u := types.SafeUnderlying(t)
	_ = u
	if tt := types.AsBasic(u); tt != nil {
		if tt.Kind == types.TCString || tt.Kind == types.UntypedString {

			return descPtrSize()
		}
		s := typeDescSize(tt.Type())
		_ = s
		if s > 4 {
			return 8
		}
		if s == 0 {
			return 1
		}
		return s
	}
	if tt := types.AsPointer(u); tt != nil {
		return descPtrSize()
	}
	if tt := types.AsTCMap(u); tt != nil {
		return descPtrSize()
	}
	if tt := types.AsTCChan(u); tt != nil {
		return descPtrSize()
	}
	if tt := types.AsSignature(u); tt != nil {
		return descPtrSize()
	}
	if tt := types.AsSlice(u); tt != nil {
		return descPtrSize()
	}
	if tt := types.AsTCInterface(u); tt != nil {
		return descPtrSize()
	}
	if tt := types.AsArray(u); tt != nil {
		return typeDescAlign(tt.Elem)
	}
	if tt := types.AsTCStruct(u); tt != nil {
		maxal := int32(1)
		_ = maxal
		for i := int32(0); i < tt.NumFields(); i++ {
			fa := typeDescAlign(tt.Field(i).Typ)
			_ = fa
			if fa > maxal {
				maxal = fa
			}
		}
		return maxal
	}
	return 8
}

func structFieldOffset(t *types.TCStruct, i int32) (off int32) {
	off = 0
	for j := int32(0); j < i; j++ {
		align := typeDescAlign(t.Field(j).Typ)
		_ = align
		off = (off + align - 1) &^ (align - 1)
		off += typeDescSize(t.Field(j).Typ)
	}
	fa := typeDescAlign(t.Field(i).Typ)
	_ = fa
	return (off + fa - 1) &^ (fa - 1)
}

func uvarintBytes(n uint32) (b ibuf) {
	for n >= 0x80 {
		b.add(byte(n) | 0x80)
		n >>= 7
	}
	b.add(byte(n))
	return b
}

func descGlobalName(tail []byte) (s []byte) {
	return []byte(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Lit("\""), moxierun.Lit("reflect/types.type:"))), []byte(irEscapeString([]byte(tail))), moxierun.Lit("\"")}))
}

func (e *irEmitter) emitPkgpath(pkgpath []byte) (name []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitPkgpath called on nil"))
	}
	ppName := moxierun.Lit("reflect/types.type.pkgpath.empty")
	_ = ppName
	if int32(len(pkgpath)) != 0 {
		ppName = moxierun.Concat(moxierun.Lit("reflect/types.type.pkgpath:"), []byte(pkgpath))
	}
	if moxierun.BytesEqual(e.emittedPkgpaths.used, nil) {
		e.emittedPkgpaths = newStrSetGrow(runtime.CurrentArena())
	}
	if e.emittedPkgpaths.has(ppName) {
		return []byte(ppName)
	}
	e.emittedPkgpaths.add(ppName)
	e.w(moxierun.Concat([]byte(irQuoteName(ppName)), moxierun.Lit(" = private constant [")))
	e.w([]byte(irItoa64(int64(int32(len(pkgpath)) + 1))))
	e.w(moxierun.Lit(" x i8] c\""))
	e.w([]byte(irEscapeString([]byte(pkgpath))))
	e.w(moxierun.Lit("\\00\", align 1\n"))
	return []byte(ppName)
}

func (e *irEmitter) arenaString(s []byte) (out []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).arenaString called on nil"))
	}
	if int32(len(s)) == 0 {
		return moxierun.Lit("")
	}
	ptr := runtime.ArenaAlloc(e.compileArena, uintptr(int32(len(s))))
	_ = ptr
	buf := unsafe.Slice((*byte)(ptr), int32(len(s)))
	_ = buf
	n := int32(int32(len(s)))
	_ = n
	for i := int32(0); i < n; i++ {
		buf[i] = s[i]
	}
	return []byte(buf)
}

func (e *irEmitter) collectTypeDesc(t types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).collectTypeDesc called on nil"))
	}
	if t == nil || e.fingerprintOnly {
		return
	}

	tail := []byte(e.typeDescName(t))
	_ = tail
	if _, ok := e.pendTypeDescs.get([]byte(tail)); ok {
		return
	}
	saved := runtime.CurrentArena()
	_ = saved
	runtime.SetCurrentArena(e.compileArena)
	e.pendTypeDescs.set([]byte(e.arenaString([]byte(tail))), t)
	runtime.SetCurrentArena(saved)
}

func registerLocalType(named *types.Named) {
	if named == nil || named.Obj == nil || named.Obj.Pkg == nil {
		return
	}

	key := moxierun.ConcatN([][]byte{[]byte(normalizePkgPath([]byte(named.Obj.Pkg.Path))), moxierun.Lit("."), []byte(named.Obj.Name), []byte(localTypeTagOf(named.Obj))})
	_ = key
	if _, ok := cctx.localTypeReg.get(key); ok {
		return
	}
	saved := runtime.CurrentArena()
	_ = saved
	runtime.SetCurrentArena(cctx.compileArena)
	if cctx.localTypeReg.len() == 0 {
		cctx.localTypeReg.reserve(1024)
	}
	cctx.localTypeReg.set([]byte(compileArenaString(key)), named.Type())
	runtime.SetCurrentArena(saved)
}

func localTypeTagOf(tn *types.TypeName) (tag []byte) {
	if tn == nil || cctx == nil {
		return moxierun.Lit("")
	}
	if v, ok := cctx.localTypeTag.get(tn); ok {
		return []byte(v)
	}
	return moxierun.Lit("")
}

func tagLocalType(tn *types.TypeName) {
	if tn == nil || cctx == nil {
		return
	}
	saved := runtime.CurrentArena()
	_ = saved
	runtime.SetCurrentArena(cctx.compileArena)
	if _, ok := cctx.localTypeTag.get(tn); !ok {
		cctx.localTypeSeq++
		cctx.localTypeTag.set(tn, []byte(compileArenaString(moxierun.Concat(moxierun.Lit("#"), []byte(simpleItoa(cctx.localTypeSeq))))))
	}
	runtime.SetCurrentArena(saved)
}

func compileArenaString(s []byte) (out []byte) {
	if int32(len(s)) == 0 {
		return moxierun.Lit("")
	}
	ptr := runtime.ArenaAlloc(cctx.compileArena, uintptr(int32(len(s))))
	_ = ptr
	buf := unsafe.Slice((*byte)(ptr), int32(len(s)))
	_ = buf
	n := int32(int32(len(s)))
	_ = n
	for i := int32(0); i < n; i++ {
		buf[i] = s[i]
	}
	return []byte(buf)
}

func (e *irEmitter) emitBasicIdentities() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitBasicIdentities called on nil"))
	}
	st := []byte(e.sliceType())
	_ = st
	basicNames := [][]byte{moxierun.Lit("bool"), moxierun.Lit("int8"), moxierun.Lit("int16"), moxierun.Lit("int32"), moxierun.Lit("int64"), moxierun.Lit("uint8"), moxierun.Lit("uint16"), moxierun.Lit("uint32"), moxierun.Lit("uint64"), moxierun.Lit("uintptr"), moxierun.Lit("float32"), moxierun.Lit("float64"), moxierun.Lit("bytes")}
	_ = basicNames
	for _, bn := range basicNames {
		_ = bn
		sym := moxierun.ConcatN([][]byte{moxierun.Lit("basic:"), []byte(bn), moxierun.Lit(".String$identity")})
		_ = sym
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("define internal "), []byte(st), moxierun.Lit(" "), []byte(irQuoteName(sym)), moxierun.Lit("(ptr %idp, ptr %idc) {\n")}))
		e.w(moxierun.Lit("entry:\n"))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("  %idr = load "), []byte(st), moxierun.Lit(", ptr %idp\n")}))
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("  ret "), []byte(st), moxierun.Lit(" %idr\n")}))
		e.w(moxierun.Lit("}\n"))
	}
}

func (e *irEmitter) collectTypeDescFromTail(tail []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).collectTypeDescFromTail called on nil"))
	}
	if int32(len(tail)) == 0 || e.fingerprintOnly {
		return
	}
	saved := runtime.CurrentArena()
	_ = saved
	runtime.SetCurrentArena(e.compileArena)
	if _, ok := e.pendTypeDescs.get([]byte(tail)); !ok {
		e.pendTypeDescs.set([]byte(e.arenaString([]byte(tail))), types.Typ[types.Invalid].Type())
	}
	runtime.SetCurrentArena(saved)
}

func (e *irEmitter) emitTypeDescs() {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitTypeDescs called on nil"))
	}
	e.w(moxierun.Lit("%runtime.structField = type { ptr, ptr }\n"))
	var tails [][]byte
	_ = tails
	for si := int32(0); si < e.pendTypeDescs.idx.Slots(); si++ {
		t, okT := e.pendTypeDescs.idx.KeyAt(si)
		_ = t
		_ = okT
		if okT {
			growStrings(&tails, []byte(t))
		}
	}
	for i := int32(1); i < int32(len(tails)); i++ {
		for j := int32(i); j > 0 && moxierun.BytesLess([]byte(tails[j]), []byte(tails[j-1])); j-- {
			tails[j], tails[j-1] = tails[j-1], tails[j]
		}
	}
	for _, tail := range tails {
		_ = tail
		e.emitTypeDesc([]byte(tail))
	}
}

func (e *irEmitter) emitTypeDesc(tail []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitTypeDesc called on nil"))
	}
	for _, t := range e.emittedTails {
		_ = t
		if moxierun.BytesEqual([]byte(t), []byte(tail)) {
			return
		}
	}
	growStrings(&e.emittedTails, []byte(tail))
	tt := e.typeFromTail([]byte(tail))
	_ = tt
	if tt == nil || tt == types.Typ[types.Invalid].Type() {
		e.w(moxierun.Concat([]byte(irQuoteName(moxierun.Concat(moxierun.Lit("reflect/types.type:"), []byte(tail)))), moxierun.Lit(" = linkonce_odr constant { i8, ptr } { i8 0, ptr null }, align 8\n")))
		return
	}
	e.emitTypeDescValue(tt)
}

func tailAtoi64(s []byte) (n int64) {
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int64(c-'0')
	}
	return n
}

func tailSplitTop(s []byte) (parts strlist) {

	depth := int32(0)
	_ = depth
	start := int32(0)
	_ = start
	inTag := false
	_ = inTag
	for i := int32(0); i < int32(int32(len(s))); i++ {
		c := s[i]
		_ = c
		if c == '`' {

			inTag = !inTag
			continue
		}
		if inTag {
			continue
		}
		if c == '{' || c == '[' {
			depth++
		} else if c == '}' || c == ']' {
			depth--
		} else if c == ',' && depth == 0 {
			parts.add([]byte(s[start:i]))
			start = i + 1
		}
	}
	parts.add([]byte(s[start:]))
	return parts
}

func takeBraceGroup(s []byte, from int32) (content []byte, next int32, ok bool) {
	depth := int32(0)
	_ = depth
	start := from + 1
	_ = start
	for i := from; i < int32(int32(len(s))); i++ {
		c := s[i]
		_ = c
		if c == '{' {
			depth++
		} else if c == '}' {
			depth--
			if depth == 0 {
				return []byte(s[start:i]), i + 1, true
			}
		}
	}
	return moxierun.Lit(""), from, false
}

func basicFromTail(bn []byte) (t types.Type) {
	switch {
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("bool")):
		return types.Typ[types.Bool].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("int8")):
		return types.Typ[types.Int8].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("int16")):
		return types.Typ[types.Int16].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("int32")):
		return types.Typ[types.Int32].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("int64")):
		return types.Typ[types.Int64].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("uint8")):
		return types.Typ[types.Uint8].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("uint16")):
		return types.Typ[types.Uint16].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("uint32")):
		return types.Typ[types.Uint32].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("uint64")):
		return types.Typ[types.Uint64].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("uintptr")):
		return types.Typ[types.Uintptr].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("float32")):
		return types.Typ[types.Float32].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("float64")):
		return types.Typ[types.Float64].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("bytes")):
		return types.Typ[types.TCString].Type()
	case moxierun.BytesEqual([]byte(bn), moxierun.Lit("unsafe.Pointer")):
		return types.Typ[types.UnsafePointer].Type()
	}
	return types.Typ[types.Invalid].Type()
}

func (e *irEmitter) instantiateTail(t types.Type, targs []types.Type) (out types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).instantiateTail called on nil"))
	}
	if int32(len(targs)) == 0 || t == nil {
		return t
	}
	gn := types.AsNamed(t)
	_ = gn
	ok := gn != nil
	_ = ok
	if !ok || gn == nil {
		return t
	}
	return func() types.Type {
		__moxie_recv := types.NewNamedFull(gn.Obj, gn.Under, gn.Methods, namedTParams(gn), targs)
		_ = __moxie_recv
		return __moxie_recv.Type()
	}()
}

func tailStripTArgs(rest []byte) (base []byte, targs [][]byte) {
	if int32(len(rest)) == 0 || rest[int32(len(rest))-1] != ']' {
		return []byte(rest), nil
	}
	depth := int32(0)
	_ = depth
	open := int32(-1)
	_ = open
	for i := int32(0); i < int32(int32(len(rest))); i++ {
		switch rest[i] {
		case '[':
			if depth == 0 {
				open = i
			}
			depth++
		case ']':
			depth--
		}
	}
	if open < 0 || depth != 0 {
		return []byte(rest), nil
	}
	return []byte(rest[:open]), moxierun.Clone(tailSplitTop([]byte(rest[open+1 : int32(len(rest))-1])))
}

func (e *irEmitter) typeFromTail(tail []byte) (t types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).typeFromTail called on nil"))
	}
	if cstate.enterTail() {
		return types.Typ[types.Invalid].Type()
	}
	rv := e.typeFromTailInner([]byte(tail))
	_ = rv
	cstate.leaveTail()
	return rv
}

func (e *irEmitter) typeFromTailInner(tail []byte) (t types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).typeFromTailInner called on nil"))
	}
	if mxutil.HasPrefix([]byte(tail), moxierun.Lit("basic:")) {
		return basicFromTail([]byte(tail[int32(len(moxierun.Lit("basic:"))):]))
	}
	if mxutil.HasPrefix([]byte(tail), moxierun.Lit("pointer:")) {
		return func() types.Type {
			__moxie_recv := types.NewPointer(e.typeFromTail([]byte(tail[int32(len(moxierun.Lit("pointer:"))):])))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if mxutil.HasPrefix([]byte(tail), moxierun.Lit("slice:")) {
		return func() types.Type {
			__moxie_recv := types.NewSlice(e.typeFromTail([]byte(tail[int32(len(moxierun.Lit("slice:"))):])))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if mxutil.HasPrefix([]byte(tail), moxierun.Lit("array:")) {
		rest := []byte(tail[int32(len(moxierun.Lit("array:"))):])
		_ = rest
		var ci int32 = -1
		_ = ci
		for i := int32(0); i < int32(len(rest)); i++ {
			if rest[i] == ':' {
				ci = i
				break
			}
		}
		if ci < 0 {
			return types.Typ[types.Invalid].Type()
		}
		return func() types.Type {
			__moxie_recv := types.NewArray(e.typeFromTail([]byte(rest[ci+1:])), tailAtoi64([]byte(rest[:ci])))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if mxutil.HasPrefix([]byte(tail), moxierun.Lit("map:{")) {
		inner := []byte(tail[int32(len(moxierun.Lit("map:{"))) : int32(len(tail))-1])
		_ = inner
		parts := tailSplitTop([]byte(inner))
		_ = parts
		if int32(len(parts)) != 2 {
			return types.Typ[types.Invalid].Type()
		}
		return func() types.Type {
			__moxie_recv := types.NewTCMap(e.typeFromTail([]byte(parts[0])), e.typeFromTail([]byte(parts[1])))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if mxutil.HasPrefix([]byte(tail), moxierun.Lit("chan:")) {
		rest := []byte(tail[int32(len(moxierun.Lit("chan:"))):])
		_ = rest
		dir := types.TCSendRecv
		_ = dir
		if mxutil.HasPrefix([]byte(rest), moxierun.Lit("s:")) {
			dir = types.TCSendOnly
			rest = []byte(rest[2:])
		} else if mxutil.HasPrefix([]byte(rest), moxierun.Lit("r:")) {
			dir = types.TCRecvOnly
			rest = []byte(rest[2:])
		} else if mxutil.HasPrefix([]byte(rest), moxierun.Lit("sr:")) {
			rest = []byte(rest[3:])
		}
		return func() types.Type {
			__moxie_recv := types.NewTCChan(dir, e.typeFromTail([]byte(rest)))
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if mxutil.HasPrefix([]byte(tail), moxierun.Lit("interface:{")) {
		inner := []byte(tail[int32(len(moxierun.Lit("interface:{"))) : int32(len(tail))-1])
		_ = inner
		var methods []*types.IfaceMethod
		_ = methods
		if int32(len(inner)) != 0 {
			ms := tailSplitTop([]byte(inner))
			_ = ms
			for i := int32(0); i < int32(len(ms)); i++ {
				m := []byte(ms[i])
				_ = m
				if int32(len(m)) == 0 {
					continue
				}
				var ci int32 = -1
				_ = ci
				for j := int32(0); j < int32(len(m)); j++ {
					if m[j] == ':' {
						ci = j
						break
					}
				}
				if ci < 0 {
					continue
				}
				mname := []byte(m[:ci])
				_ = mname
				if mxutil.HasPrefix([]byte(mname), moxierun.Lit("?.")) {
					mname = []byte(mname[2:])
				}
				msig := e.typeFromTail([]byte(m[ci+1:]))
				_ = msig
				ss := types.AsSignature(msig)
				_ = ss
				isSig := ss != nil
				_ = isSig
				if isSig {
					growIfaceMethods(&methods, types.NewTCIfaceMethod([]byte(mname), ss))
				}
			}
		}
		if int32(len(methods)) == 0 {
			return func() types.Type {
				__moxie_recv := types.NewTCInterface(nil, nil)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}()
		}
		ifc := types.NewTCInterface(methods, nil)
		_ = ifc
		ifc.AllMethods = methods
		ifc.Completed = true
		return ifc.Type()
	}
	if mxutil.HasPrefix([]byte(tail), moxierun.Lit("func:{")) {
		rest := []byte(tail[int32(len(moxierun.Lit("func:"))):])
		_ = rest
		pContent, next, ok := takeBraceGroup([]byte(rest), 0)
		_ = pContent
		_ = next
		_ = ok
		if !ok {
			return types.Typ[types.Invalid].Type()
		}
		var params varList
		_ = params
		if int32(len(pContent)) != 0 {
			ps := tailSplitTop([]byte(pContent))
			_ = ps
			for i := int32(0); i < int32(len(ps)); i++ {
				if int32(len(ps[i])) == 0 {
					continue
				}
				params.add(types.NewTCVar(nil, moxierun.Lit(""), e.typeFromTail([]byte(ps[i]))))
			}
		}
		var results varList
		_ = results
		if next < int32(int32(len(rest))) && rest[next] == '{' {
			rContent, _, ok2 := takeBraceGroup([]byte(rest), next)
			_ = rContent
			_ = ok2
			if ok2 && int32(len(rContent)) != 0 {
				rs := tailSplitTop([]byte(rContent))
				_ = rs
				for i := int32(0); i < int32(len(rs)); i++ {
					if int32(len(rs[i])) == 0 {
						continue
					}
					results.add(types.NewTCVar(nil, moxierun.Lit(""), e.typeFromTail([]byte(rs[i]))))
				}
			}
		}
		return func() types.Type {
			__moxie_recv := types.NewSignature(nil, types.NewTuple(params...), types.NewTuple(results...), false)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if mxutil.HasPrefix([]byte(tail), moxierun.Lit("struct:{")) {
		inner := []byte(tail[int32(len(moxierun.Lit("struct:{"))) : int32(len(tail))-1])
		_ = inner
		fields := tailSplitTop([]byte(inner))
		_ = fields
		var flds []*types.TCVar
		_ = flds
		var tags [][]byte
		_ = tags
		for i := int32(0); i < int32(len(fields)); i++ {
			f := []byte(fields[i])
			_ = f
			if int32(len(f)) == 0 {
				continue
			}
			var ci int32 = -1
			_ = ci
			for j := int32(0); j < int32(len(f)); j++ {
				if f[j] == ':' {
					ci = j
					break
				}
			}
			if ci < 0 {
				continue
			}
			fname := []byte(f[:ci])
			_ = fname
			ftail := []byte(f[ci+1:])
			_ = ftail
			anon := false
			_ = anon
			if int32(len(fname)) > 0 && fname[0] == '#' {
				anon = true
				fname = []byte(fname[1:])
			}

			tag := moxierun.Lit("")
			_ = tag
			inTag := false
			_ = inTag
			var lastOpen int32 = -1
			_ = lastOpen
			for j := int32(0); j < int32(len(ftail)); j++ {
				if ftail[j] == '`' {
					if inTag {
						inTag = false
					} else {
						inTag = true
						lastOpen = j
					}
				}
			}
			if !inTag && lastOpen >= 0 && int32(len(ftail)) > 0 && ftail[int32(len(ftail))-1] == '`' {
				tag = []byte(ftail[lastOpen+1 : int32(len(ftail))-1])
				ftail = []byte(moxierun.Resize(ftail, lastOpen))
			}
			ft := e.typeFromTail([]byte(ftail))
			_ = ft
			growTCVars(&flds, types.NewTCField(nil, []byte(fname), ft, anon))
			growStrings(&tags, tag)
		}
		return func() types.Type {
			__moxie_recv := types.NewTCStruct(flds, tags)
			_ = __moxie_recv
			return __moxie_recv.Type()
		}()
	}
	if mxutil.HasPrefix([]byte(tail), moxierun.Lit("named:")) {
		rest := []byte(tail[int32(len(moxierun.Lit("named:"))):])
		_ = rest
		var targs []types.Type
		_ = targs
		rest, argTails := tailStripTArgs([]byte(rest))
		_ = rest
		_ = argTails
		for _, a := range argTails {
			_ = a
			growTypes(&targs, e.typeFromTail([]byte(a)))
		}
		pkgPath := moxierun.Lit("")
		_ = pkgPath
		name := []byte(rest)
		_ = name
		var dot int32 = -1
		_ = dot
		for i := int32(int32(len(rest)) - 1); i >= 0; i-- {
			if rest[i] == '.' {
				dot = i
				break
			}
		}
		if dot >= 0 {
			pkgPath = []byte(rest[:dot])
			name = []byte(rest[dot+1:])
		}
		lookupScopeParent := func(sc *types.Scope, n []byte) types.Object {
			found, obj := sc.LookupParent([]byte(n))
			_ = found
			_ = obj
			_ = found
			return obj
		}
		_ = lookupScopeParent
		if e.pkg != nil && e.pkg.Pkg != nil && e.pkg.Pkg.Scope != nil {
			if int32(len(pkgPath)) == 0 || moxierun.BytesEqual([]byte(normalizePkgPath([]byte(e.pkg.Pkg.Path))), pkgPath) {
				if obj := lookupScopeParent(e.pkg.Pkg.Scope, []byte(name)); obj != nil {
					if tn := types.AsTypeName(obj); tn != nil && (tn != nil && tn.Typ != nil) {
						return e.instantiateTail(tn.Typ, targs)
					}
				}
			}
		}
		if types.ImportRegistry != nil {
			for rsi := int32(0); rsi < types.ImportRegistry.Rows(); rsi++ {
				if types.ImportRegistry.DeadAt(rsi) {
					continue
				}
				p := types.ImportRegistry.RowAt(rsi)
				_ = p
				if p != nil && p.Scope != nil {
					if int32(len(pkgPath)) == 0 || moxierun.BytesEqual([]byte(normalizePkgPath([]byte(p.Path))), pkgPath) {
						if obj := lookupScopeParent(p.Scope, []byte(name)); obj != nil {
							if tn := types.AsTypeName(obj); tn != nil && (tn != nil && tn.Typ != nil) {
								return e.instantiateTail(tn.Typ, targs)
							}
						}
					}
				}
			}
		}
		if int32(len(pkgPath)) == 0 && types.Universe != nil {
			if obj := lookupScopeParent(types.Universe, []byte(name)); obj != nil {
				if tn := types.AsTypeName(obj); tn != nil && (tn != nil && tn.Typ != nil) {
					return e.instantiateTail(tn.Typ, targs)
				}
			}
		}

		if lt, ok := cctx.localTypeReg.get([]byte(rest)); ok {
			return e.instantiateTail(lt, targs)
		}
		return types.Typ[types.Invalid].Type()
	}
	return types.Typ[types.Invalid].Type()
}

func (e *irEmitter) needTypeDesc(t types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).needTypeDesc called on nil"))
	}
	if t == nil {
		return
	}
	e.emitTypeDesc([]byte(e.typeDescName(t)))
}

func (e *irEmitter) emitTypeDescValue(t types.Type) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitTypeDescValue called on nil"))
	}
	if named := types.AsNamed(t); named != nil {
		e.emitNamedDesc(t, named)
		return
	}
	u := types.SafeUnderlying(t)
	_ = u
	if u == nil {
		return
	}
	if moxierun.BytesEqual([]byte(e.typeDescName(t)), moxierun.Lit("basic:bytes")) {

		pt := types.NewPointer(t)
		_ = pt
		ptTail := []byte(e.typeDescName(pt.Type()))
		_ = ptTail
		e.needTypeDesc(pt.Type())
		e.w(moxierun.ConcatN([][]byte{[]byte(moxierun.Concat(moxierun.Concat(moxierun.Lit("@\""), moxierun.Lit("reflect/types.type:basic:bytes")), moxierun.Lit("\" = linkonce_odr constant { i8, ptr } { i8 "))), []byte(irItoa64(int64(rtKindBytes | rtFlagComparable))), moxierun.Lit(", ptr @"), []byte(descGlobalName([]byte(ptTail))), moxierun.Lit(" }, align 8\n")}))
		return
	}
	gname := []byte(descGlobalName([]byte(e.typeDescName(t))))
	_ = gname
	meta := runtimeKindOf(t)
	_ = meta
	if typeDescComparable(t) {
		meta |= rtFlagComparable
	}
	if tt := types.AsBasic(u); tt != nil {
		pt := types.NewPointer(t)
		_ = pt
		ptTail := []byte(e.typeDescName(pt.Type()))
		_ = ptTail
		e.needTypeDesc(pt.Type())
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("@"), []byte(gname), moxierun.Lit(" = linkonce_odr constant { i8, ptr } { i8 "), []byte(irItoa64(int64(meta))), moxierun.Lit(", ptr @"), []byte(descGlobalName([]byte(ptTail))), moxierun.Lit(" }, align 8\n")}))
	}
	if tt := types.AsPointer(u); tt != nil {
		elem := tt.Base
		_ = elem
		e.needTypeDesc(elem)
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("@"), []byte(gname), moxierun.Lit(" = linkonce_odr constant { i8, i16, ptr } { i8 "), []byte(irItoa64(int64(meta))), moxierun.Lit(", i16 0, ptr @"), []byte(descGlobalName([]byte(e.typeDescName(elem)))), moxierun.Lit(" }, align 8\n")}))
	}
	if tt := types.AsSlice(u); tt != nil {
		elem := tt.Elem
		_ = elem
		e.needTypeDesc(elem)
		pt := types.NewPointer(t)
		_ = pt
		ptTail := []byte(e.typeDescName(pt.Type()))
		_ = ptTail
		e.needTypeDesc(pt.Type())
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("@"), []byte(gname), moxierun.Lit(" = linkonce_odr constant { i8, i16, ptr, ptr } { i8 "), []byte(irItoa64(int64(meta))), moxierun.Lit(", i16 0, ptr @"), []byte(descGlobalName([]byte(ptTail))), moxierun.Lit(", ptr @"), []byte(descGlobalName([]byte(e.typeDescName(elem)))), moxierun.Lit(" }, align 8\n")}))
	}
	if tt := types.AsArray(u); tt != nil {
		elem := tt.Elem
		_ = elem
		e.needTypeDesc(elem)
		pt := types.NewPointer(t)
		_ = pt
		ptTail := []byte(e.typeDescName(pt.Type()))
		_ = ptTail
		e.needTypeDesc(pt.Type())
		sliceOf := types.NewSlice(elem)
		_ = sliceOf
		e.needTypeDesc(sliceOf.Type())

		ipt := []byte(e.intptrType())
		_ = ipt
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("@"), []byte(gname), moxierun.Lit(" = linkonce_odr constant { i8, i16, ptr, ptr, "), []byte(ipt), moxierun.Lit(", ptr } { i8 "), []byte(irItoa64(int64(meta))), moxierun.Lit(", i16 0, ptr @"), []byte(descGlobalName([]byte(ptTail))), moxierun.Lit(", ptr @"), []byte(descGlobalName([]byte(e.typeDescName(elem)))), moxierun.Lit(", "), []byte(ipt), moxierun.Lit(" "), []byte(token.Itoa64(tt.Len)), moxierun.Lit(", ptr @"), []byte(descGlobalName([]byte(e.typeDescName(sliceOf.Type())))), moxierun.Lit(" }, align 8\n")}))
	}
	if tt := types.AsTCMap(u); tt != nil {
		e.needTypeDesc(tt.Key)
		e.needTypeDesc(tt.Elem)
		pt := types.NewPointer(t)
		_ = pt
		ptTail := []byte(e.typeDescName(pt.Type()))
		_ = ptTail
		e.needTypeDesc(pt.Type())
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("@"), []byte(gname), moxierun.Lit(" = linkonce_odr constant { i8, i16, ptr, ptr, ptr } { i8 "), []byte(irItoa64(int64(meta))), moxierun.Lit(", i16 0, ptr @"), []byte(descGlobalName([]byte(ptTail))), moxierun.Lit(", ptr @"), []byte(descGlobalName([]byte(e.typeDescName(tt.Elem)))), moxierun.Lit(", ptr @"), []byte(descGlobalName([]byte(e.typeDescName(tt.Key)))), moxierun.Lit(" }, align 8\n")}))
	}
	if tt := types.AsTCChan(u); tt != nil {
		e.needTypeDesc(tt.Elem)
		pt := types.NewPointer(t)
		_ = pt
		ptTail := []byte(e.typeDescName(pt.Type()))
		_ = ptTail
		e.needTypeDesc(pt.Type())
		dir := int64(0)
		_ = dir
		if tt.Dir == types.TCSendOnly {
			dir = 1
		} else if tt.Dir == types.TCRecvOnly {
			dir = 2
		}
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("@"), []byte(gname), moxierun.Lit(" = linkonce_odr constant { i8, i16, ptr, ptr } { i8 "), []byte(irItoa64(int64(meta))), moxierun.Lit(", i16 "), []byte(token.Itoa64(dir)), moxierun.Lit(", ptr @"), []byte(descGlobalName([]byte(ptTail))), moxierun.Lit(", ptr @"), []byte(descGlobalName([]byte(e.typeDescName(tt.Elem)))), moxierun.Lit(" }, align 8\n")}))
	}
	if tt := types.AsTCInterface(u); tt != nil {
		pt := types.NewPointer(t)
		_ = pt
		ptTail := []byte(e.typeDescName(pt.Type()))
		_ = ptTail
		e.needTypeDesc(pt.Type())
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("@"), []byte(gname), moxierun.Lit(" = linkonce_odr constant { i8, ptr } { i8 "), []byte(irItoa64(int64(meta))), moxierun.Lit(", ptr @"), []byte(descGlobalName([]byte(ptTail))), moxierun.Lit(" }, align 8\n")}))
	}
	if tt := types.AsSignature(u); tt != nil {
		pt := types.NewPointer(t)
		_ = pt
		ptTail := []byte(e.typeDescName(pt.Type()))
		_ = ptTail
		e.needTypeDesc(pt.Type())
		e.w(moxierun.ConcatN([][]byte{moxierun.Lit("@"), []byte(gname), moxierun.Lit(" = linkonce_odr constant { i8, ptr } { i8 "), []byte(irItoa64(int64(meta))), moxierun.Lit(", ptr @"), []byte(descGlobalName([]byte(ptTail))), moxierun.Lit(" }, align 8\n")}))
	}
	if tt := types.AsTCStruct(u); tt != nil {
		pt := types.NewPointer(t)
		_ = pt
		ptTail := []byte(e.typeDescName(pt.Type()))
		_ = ptTail
		e.needTypeDesc(pt.Type())
		e.emitStructDesc(t, tt, []byte(gname), meta, []byte(descGlobalName([]byte(ptTail))))
	}
}

func (e *irEmitter) emitNamedDesc(t types.Type, named *types.Named) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitNamedDesc called on nil"))
	}
	gname := []byte(descGlobalName([]byte(e.typeDescName(t))))
	_ = gname
	_ = gname
	meta := rtKindOfNamed(named) | rtFlagNamed
	_ = meta
	if typeDescComparable(t) {
		meta |= rtFlagComparable
	}
	pkgpath := moxierun.Lit("")
	_ = pkgpath
	pkgname := moxierun.Lit("")
	_ = pkgname
	name := moxierun.Lit("unknown")
	_ = name
	if named.Obj != nil {
		name = []byte(named.Obj.Name)
		if named.Obj.Pkg != nil {
			pkgpath = []byte(normalizePkgPath([]byte(named.Obj.Pkg.Path)))
			pkgname = []byte(named.Obj.Pkg.Name)
		}
	}
	ppName := []byte(e.emitPkgpath(pkgpath))
	_ = ppName
	ptTail := []byte(e.typeDescName(func() types.Type {
		__moxie_recv := types.NewPointer(t)
		_ = __moxie_recv
		return __moxie_recv.Type()
	}()))
	_ = ptTail
	e.needTypeDesc(func() types.Type {
		__moxie_recv := types.NewPointer(t)
		_ = __moxie_recv
		return __moxie_recv.Type()
	}())
	e.needTypeDesc(named.Under)
	nameStr := moxierun.ConcatN([][]byte{[]byte(pkgname), moxierun.Lit("."), []byte(name)})
	_ = nameStr
	gnameRaw := moxierun.Concat(moxierun.Lit("reflect/types.type:"), []byte(e.typeDescName(t)))
	_ = gnameRaw
	e.w(moxierun.Concat([]byte(irQuoteName(gnameRaw)), moxierun.Lit(" = linkonce_odr constant { i8, i16, ptr, ptr, ptr, [")))
	e.w([]byte(irItoa64(int64(int32(len(nameStr)) + 1))))
	e.w(moxierun.Lit(" x i8] } { i8 "))
	e.w([]byte(irItoa64(int64(meta))))
	e.w(moxierun.Lit(", i16 0, ptr @"))
	e.w([]byte(descGlobalName([]byte(ptTail))))
	e.w(moxierun.Lit(", ptr @"))
	e.w([]byte(descGlobalName([]byte(e.typeDescName(named.Under)))))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(irQuoteName([]byte(ppName))))
	e.w(moxierun.Lit(", ["))
	e.w([]byte(irItoa64(int64(int32(len(nameStr)) + 1))))
	e.w(moxierun.Lit(" x i8] c\""))
	e.w([]byte(irEscapeString(nameStr)))
	e.w(moxierun.Lit("\\00\" }, align 8\n"))
}

func rtKindOfNamed(named *types.Named) (k int32) {
	if named == nil || named.Under == nil {
		return rtKindInvalid
	}
	return runtimeKindOf(named.Under)
}

func (e *irEmitter) emitStructDesc(t types.Type, st *types.TCStruct, gname []byte, meta int32, ptGlobal []byte) {
	if e == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: main.(*irEmitter).emitStructDesc called on nil"))
	}
	tail := []byte(e.typeDescName(t))
	_ = tail
	nf := st.NumFields()
	_ = nf
	size := typeDescSize(t)
	_ = size
	pkgpath := moxierun.Lit("")
	_ = pkgpath
	if nf > 0 {
		if st.Field(0).Pkg != nil {
			pkgpath = []byte(normalizePkgPath([]byte(st.Field(0).Pkg.Path)))
		}
	}
	ppName := []byte(e.emitPkgpath(pkgpath))
	_ = ppName
	var fieldRefs [][]byte
	_ = fieldRefs
	for i := int32(0); i < nf; i++ {
		f := st.Field(i)
		_ = f
		ft := f.Typ
		_ = ft
		e.needTypeDesc(ft)
		ftGlobal := []byte(descGlobalName([]byte(e.typeDescName(ft))))
		_ = ftGlobal
		off := structFieldOffset(st, i)
		_ = off
		var flags uint8
		_ = flags
		if f.Anonymous {
			flags |= 1
		}
		if int32(len(st.Tag(i))) != 0 {
			flags |= 2
		}
		if f.Exported() {
			flags |= 4
		}
		var data ibuf
		_ = data
		data.add(flags)
		vv := uvarintBytes(uint32(off))
		_ = vv
		for _, vb := range vv {
			_ = vb
			data.add(vb)
		}
		for j := int32(0); j < int32(int32(len(f.Name))); j++ {
			data.add(f.Name[j])
		}
		data.add(0)
		tag := []byte(st.Tag(i))
		_ = tag
		if int32(len(tag)) != 0 {
			data.add(byte(int32(len(tag))))
			for j := int32(0); j < int32(int32(len(tag))); j++ {
				data.add(tag[j])
			}
		}
		dgName := moxierun.ConcatN([][]byte{moxierun.Lit("reflect/types.type:"), []byte(tail), moxierun.Lit("."), []byte(f.Name)})
		_ = dgName
		e.w(moxierun.Concat([]byte(irQuoteName(dgName)), moxierun.Lit(" = private constant [")))
		e.w([]byte(irItoa64(int64(int32(len(data))))))
		e.w(moxierun.Lit(" x i8] c\""))
		e.w([]byte(irEscapeString(data)))
		e.w(moxierun.Lit("\", align 1\n"))
		growStrings(&fieldRefs, moxierun.ConcatN([][]byte{moxierun.Lit("%runtime.structField { ptr @"), []byte(ftGlobal), moxierun.Lit(", ptr "), []byte(irQuoteName(dgName)), moxierun.Lit(" }")}))
	}
	e.w(moxierun.ConcatN([][]byte{moxierun.Lit("@"), []byte(gname), moxierun.Lit(" = linkonce_odr constant { i8, i16, ptr, ptr, i32, i16, [")}))
	e.w([]byte(irItoa64(int64(nf))))
	e.w(moxierun.Lit(" x %runtime.structField] } { i8 "))
	e.w([]byte(irItoa64(int64(meta))))
	e.w(moxierun.Lit(", i16 0, ptr @"))
	e.w([]byte(ptGlobal))
	e.w(moxierun.Lit(", ptr "))
	e.w([]byte(irQuoteName([]byte(ppName))))
	e.w(moxierun.Lit(", i32 "))
	e.w([]byte(irItoa64(int64(size))))
	e.w(moxierun.Lit(", i16 "))
	e.w([]byte(irItoa64(int64(nf))))
	e.w(moxierun.Lit(", ["))
	e.w([]byte(irItoa64(int64(nf))))
	e.w(moxierun.Lit(" x %runtime.structField] ["))
	for __moxie_i, fr := range fieldRefs {
		_ = __moxie_i
		_ = fr
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			e.w(moxierun.Lit(", "))
		}
		e.w([]byte(fr))
	}
	e.w(moxierun.Lit("] }, align 8\n"))
}
