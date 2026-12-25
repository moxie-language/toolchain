package types

import (
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxielang.dev/pkg/typeapi"
	"moxieout/moxierun"
)

func predeclaredAlias(T Type) (u Type, ok bool) {
	n := AsNamed(T)
	_ = n
	if n == nil || n.Obj == nil {
		return nil, false
	}
	if moxierun.BytesEqual([]byte(n.Obj.Name), moxierun.Lit("byte")) || moxierun.BytesEqual([]byte(n.Obj.Name), moxierun.Lit("rune")) {
		return n.Under, true
	}
	return nil, false
}

func basicOf(T Type) (b *Basic) {
	if a, isAlias := predeclaredAlias(T); isAlias {
		T = a
	}
	b = AsBasic(SafeUnderlying(T))
	return b
}

func TextType(T Type) (ok bool) { return isTextType(T) }

func Identical(T Type, U Type) (ok bool) {
	if T == U {
		return true
	}
	if T == nil || U == nil {
		return false
	}

	if a, isAlias := predeclaredAlias(T); isAlias {
		T = a
	}
	if a, isAlias := predeclaredAlias(U); isAlias {
		U = a
	}
	if t := AsBasic(T); t != nil {
		u := AsBasic(U)
		_ = u
		if u == nil {
			if t.Info&IsString != 0 {
				if sl := AsSlice(U); sl != nil {
					eb := basicOf(sl.Elem)
					_ = eb
					if eb != nil && eb.Kind == Uint8 {
						return true
					}
				}
			}
			return false
		}
		tk := normaliseKind(t.Kind)
		_ = tk
		uk := normaliseKind(u.Kind)
		_ = uk
		if tk == uk {
			return true
		}
		if t.Info&IsString != 0 && u.Info&IsString != 0 {
			return true
		}
		return false
	}
	if t := AsPointer(T); t != nil {
		u := AsPointer(U)
		_ = u
		return u != nil && Identical(t.Base, u.Base)
	}
	if t := AsArray(T); t != nil {
		u := AsArray(U)
		_ = u
		return u != nil && t.Len == u.Len && Identical(t.Elem, u.Elem)
	}
	if t := AsSlice(T); t != nil {
		u := AsSlice(U)
		_ = u
		if u == nil {

			if b := AsBasic(U); b != nil && b.Info&IsString != 0 {
				eb := basicOf(t.Elem)
				_ = eb
				if eb != nil && eb.Kind == Uint8 {
					return true
				}
			}
			return false
		}
		return Identical(t.Elem, u.Elem)
	}
	if t := AsTCMap(T); t != nil {
		u := AsTCMap(U)
		_ = u
		return u != nil && Identical(t.Key, u.Key) && Identical(t.Elem, u.Elem)
	}
	if t := AsTCChan(T); t != nil {
		u := AsTCChan(U)
		_ = u
		return u != nil && t.Dir == u.Dir && Identical(t.Elem, u.Elem)
	}
	if t := AsTCStruct(T); t != nil {
		u := AsTCStruct(U)
		_ = u
		if u == nil || t.NumFields() != u.NumFields() {
			return false
		}
		for __moxie_i := range t.Fields {
			_ = __moxie_i
			var i int32 = int32(__moxie_i)
			_ = i
			tf := t.Fields[i]
			_ = tf
			uf := u.Fields[i]
			_ = uf
			if !moxierun.BytesEqual([]byte(tf.Name), []byte(uf.Name)) || tf.Anonymous != uf.Anonymous {
				return false
			}
			if !Identical(tf.Typ, uf.Typ) {
				return false
			}
		}
		return true
	}
	if t := AsTCInterface(T); t != nil {
		u := AsTCInterface(U)
		_ = u
		if u == nil {
			return false
		}
		if t.NumMethods() != u.NumMethods() {
			return false
		}
		for __moxie_i, tm := range t.AllMethods {
			_ = __moxie_i
			_ = tm
			var i int32 = int32(__moxie_i)
			_ = i
			um := u.AllMethods[i]
			_ = um
			if !moxierun.BytesEqual([]byte(tm.Name), []byte(um.Name)) || !Identical(tm.Sig.Type(), um.Sig.Type()) {
				return false
			}
		}
		return true
	}
	if t := AsSignature(T); t != nil {
		u := AsSignature(U)
		_ = u
		if u == nil {
			return false
		}
		if t.Variadic != u.Variadic {
			return false
		}
		if !identicalTuples(t.Params, u.Params) || !identicalTuples(t.Results, u.Results) {
			return false
		}
		return true
	}
	if t := AsNamed(T); t != nil {
		u := AsNamed(U)
		_ = u
		if u == nil || t.Obj != u.Obj {
			return false
		}

		if int32(len(t.TArgs)) != int32(len(u.TArgs)) {
			return false
		}
		for i := int32(0); i < int32(int32(len(t.TArgs))); i++ {
			if !Identical(t.TArgs[i], u.TArgs[i]) {
				return false
			}
		}
		return true
	}
	if t := AsTypeParam(T); t != nil {
		u := AsTypeParam(U)
		_ = u
		return u != nil && t.Id == u.Id
	}
	if t := AsTuple(T); t != nil {
		u := AsTuple(U)
		_ = u
		return u != nil && identicalTuples(t, u)
	}
	return false
}

func identicalTuples(a *Tuple, b *Tuple) (ok bool) {
	la, lb := tupleLen(a), tupleLen(b)
	_ = la
	_ = lb
	if la != lb {
		return false
	}
	for i := int32(0); i < la; i++ {
		if !Identical(a.Vars[i].Typ, b.Vars[i].Typ) {
			return false
		}
	}
	return true
}

func tupleLen(t *Tuple) (n int32) {
	if t == nil {
		return 0
	}
	return t.Len()
}

func normaliseKind(k BasicKind) (b BasicKind) {
	return k
}

func Assignable(V Type, T Type) (ok bool) {
	if V == nil || T == nil {
		return V == T
	}

	if Identical(V, T) {
		return true
	}

	if isTextType(V) && isTextType(T) {
		return true
	}

	if bv := AsBasic(V); bv != nil && bv.Info&IsUntyped != 0 {
		return untypedAssignable(bv, T)
	}

	if V == Typ[UntypedNil].Type() {
		return isNilable(T)
	}

	vu, tu := SafeUnderlying(V), SafeUnderlying(T)
	_ = vu
	_ = tu
	if Identical(vu, tu) {
		if AsNamed(V) == nil || AsNamed(T) == nil {
			return true
		}
	}

	iface := AsTCInterface(SafeUnderlying(T))
	_ = iface
	if iface != nil {
		return Implements(V, iface)
	}

	if tc := AsTCChan(T); tc != nil {
		if vc := AsTCChan(V); vc != nil {
			if Identical(tc.Elem, vc.Elem) {
				return vc.Dir == TCSendRecv || vc.Dir == tc.Dir
			}
		}
	}
	return false
}

func ConcreteAssignTypes(V Type, T Type) (ok bool) {
	if V == nil || T == nil {
		return false
	}
	if AsTypeParam(V) != nil {
		return false
	}
	if AsTypeParam(T) != nil {
		return false
	}
	if AsTypeParam(SafeUnderlying(V)) != nil {
		return false
	}
	if AsTypeParam(SafeUnderlying(T)) != nil {
		return false
	}
	if AsTCInterface(SafeUnderlying(V)) != nil {
		return false
	}
	if AsTCInterface(SafeUnderlying(T)) != nil {
		return false
	}

	if hasUntyped(V) || hasUntyped(T) {
		return false
	}
	return true
}

func hasUntyped(T Type) (ok bool) {
	if T == nil {
		return false
	}
	u := SafeUnderlying(T)
	_ = u
	if b := AsBasic(u); b != nil {
		return b.Info&IsUntyped != 0
	}
	if p := AsPointer(u); p != nil {
		return hasUntyped(p.Base)
	}
	if sl := AsSlice(u); sl != nil {
		return hasUntyped(sl.Elem)
	}
	if a := AsArray(u); a != nil {
		return hasUntyped(a.Elem)
	}
	if m := AsTCMap(u); m != nil {
		return hasUntyped(m.Key) || hasUntyped(m.Elem)
	}
	return false
}

func Nilable(T Type) (ok bool) { return isNilable(T) }

func isNilable(T Type) (ok bool) {
	u := SafeUnderlying(T)
	_ = u
	if u == nil {
		return false
	}
	switch u.TypeTag {
	case typeapi.TagPointer, typeapi.TagSlice, typeapi.TagMap, typeapi.TagChan, typeapi.TagSignature, typeapi.TagInterface:
		return true
	}

	return isTextType(T)
}

func untypedAssignable(V *Basic, T Type) (ok bool) {
	b := AsBasic(SafeUnderlying(T))
	_ = b
	if b == nil {
		return false
	}
	switch V.Kind {
	case UntypedBool:
		return b.Info&IsBoolean != 0
	case UntypedInt, UntypedRune:
		return b.Info&IsInteger != 0 || b.Info&IsFloat != 0
	case UntypedFloat:
		return b.Info&IsFloat != 0
	case UntypedString:
		return b.Info&IsString != 0
	}
	return false
}

func isTextType(T Type) (ok bool) {
	u := SafeUnderlying(T)
	_ = u
	if b := AsBasic(u); b != nil && b.Info&IsString != 0 {
		return true
	}
	if sl := AsSlice(u); sl != nil {
		eb := basicOf(sl.Elem)
		_ = eb
		if eb != nil && eb.Kind == Uint8 {
			return true
		}
	}
	return false
}

func Implements(T Type, I *TCInterface) (ok bool) {
	if I.IsEmpty() {
		return true
	}

	ms := methodSet(T)
	_ = ms
	for _, im := range I.AllMethods {
		_ = im
		var m *TCFunc
		_ = m
		if si := ms.slotOf([]byte(im.Name)); si >= 0 {
			m = ms.vals[si]
			ok = true
		}
		if !ok {
			return false
		}
		if !Identical(func() Type {
			__moxie_recv := m.Signature()
			_ = __moxie_recv
			return __moxie_recv.Type()
		}(), im.Sig.Type()) {
			return false
		}
	}
	return true
}

type funcByStr struct {
	idx  mxutil.StrTab
	vals []*TCFunc
	n    int32
}

func (t *funcByStr) slotOf(k []byte) (i int32) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*funcByStr).slotOf called on nil"))
	}
	if v, ok := t.idx.Get([]byte(k)); ok {
		return v
	}
	return -1
}

func (t *funcByStr) set(k []byte, v *TCFunc) {
	if t == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*funcByStr).set called on nil"))
	}
	slot, isNew := t.idx.Get([]byte(k))
	_ = slot
	_ = isNew
	if !isNew {
		slot = t.n
		t.idx.Set([]byte(k), slot)
		if t.n >= int32(int32(len(t.vals))) {
			growFuncs(&t.vals, v)
		} else {
			t.vals[t.n] = v
		}
		t.n++
		return
	}
	t.vals[slot] = v
}

func methodSet(T Type) (m funcByStr) {
	ms := funcByStr{}
	_ = ms
	collectMethods(T, &ms, false)
	return ms
}

func collectMethods(T Type, ms *funcByStr, ptrOk bool) {
	collectMethodsDepth(T, ms, ptrOk, 0)
}

func collectMethodsDepth(T Type, ms *funcByStr, ptrOk bool, depth int32) {
	if depth > 12 {
		return
	}
	if u := AsSlice(SafeUnderlying(T)); u != nil && isTextType(T) {

		if AsNamed(T) == nil {
			collectMethodsDepth(Typ[TCString].Type(), ms, false, depth+1)
			return
		}
	}
	if t := AsBasic(T); t != nil {

		for _, m := range t.Methods {
			_ = m
			if ms.slotOf([]byte(m.Name)) < 0 {
				ms.set([]byte(m.Name), m)
			}
		}
	}
	if t := AsNamed(T); t != nil {
		for _, m := range t.Methods {
			_ = m
			if ms.slotOf([]byte(m.Name)) < 0 {
				ms.set([]byte(m.Name), m)
			}
		}
		if ptrOk {
			collectMethodsDepth(func() Type {
				__moxie_recv := NewPointer(T)
				_ = __moxie_recv
				return __moxie_recv.Type()
			}(), ms, false, depth+1)
		}
		collectMethodsDepth(t.Under, ms, ptrOk, depth+1)
	}
	if t := AsPointer(T); t != nil {
		if named := AsNamed(t.Base); named != nil {
			for _, m := range named.Methods {
				_ = m
				if ms.slotOf([]byte(m.Name)) < 0 {
					ms.set([]byte(m.Name), m)
				}
			}
		}
		if t.Base != nil {
			collectMethodsDepth(t.Base, ms, false, depth+1)
		}
	}
	if t := AsTCStruct(T); t != nil {
		for _, f := range t.Fields {
			_ = f
			if f == nil || !f.Anonymous || f.Typ == nil {
				continue
			}
			base := f.Typ
			_ = base
			if p := AsPointer(base); p != nil && p.Base != nil {
				base = p.Base
			}
			collectMethodsDepth(base, ms, true, depth+1)
		}
	}
	if t := AsTCInterface(T); t != nil {
		t.Complete()
		for _, m := range t.AllMethods {
			_ = m
			if m == nil {
				continue
			}
			if ms.slotOf([]byte(m.Name)) < 0 {
				ms.set([]byte(m.Name), NewTCFunc(nil, []byte(m.Name), m.Sig.Type()))
			}
		}
	}
}

func IfaceMethodSetLocal(T Type, localPkg *TCPackage) (ok bool) {
	if T == nil {
		return false
	}
	if u := AsNamed(T); u != nil {
		return localPkg != nil && u.Obj != nil && u.Obj.Pkg == localPkg
	}
	if u := AsPointer(T); u != nil {
		if named := AsNamed(u.Base); named != nil {
			return localPkg != nil && named.Obj != nil && named.Obj.Pkg == localPkg
		}
		if methodlessUnderlying(SafeUnderlying(u.Type())) {
			return true
		}
		return false
	}
	if methodlessUnderlying(SafeUnderlying(T)) {
		return true
	}
	return false
}

func methodlessUnderlying(u Type) (ok bool) {
	if u == nil {
		return false
	}
	switch u.TypeTag {
	case typeapi.TagBasic, typeapi.TagSlice, typeapi.TagArray, typeapi.TagMap, typeapi.TagChan, typeapi.TagSignature:
		return true
	}
	return false
}

func IfaceCheckConclusive(T Type, I *TCInterface) (ok bool) {
	if T == nil || I == nil {
		return false
	}
	I.Complete()
	if I.IsEmpty() {
		return false
	}
	for _, m := range I.AllMethods {
		_ = m
		if m == nil || m.Sig == nil {
			return false
		}
	}
	if hasUntyped(T) || hasUntyped(I.Type()) {
		return false
	}
	if hasTypeParams(T) || hasTypeParams(I.Type()) {
		return false
	}
	return true
}

func HasMethod(T Type, name []byte) (ok bool) {
	if T == nil || int32(len(name)) == 0 {
		return false
	}
	return hasMethodNamed(T, []byte(name), 0)
}

func IfaceMissingMethod(T Type, I *TCInterface) (missing []byte) {
	if I == nil {
		return moxierun.Lit("")
	}
	I.Complete()
	if I.IsEmpty() {
		return moxierun.Lit("")
	}
	for _, im := range I.AllMethods {
		_ = im
		if im == nil {
			continue
		}
		if !hasMethodNamed(T, []byte(im.Name), 0) {
			return []byte(im.Name)
		}
	}
	return moxierun.Lit("")
}

func hasMethodNamed(T Type, name []byte, depth int32) (ok bool) {
	if T == nil || depth > 12 {
		return false
	}
	if u := AsSlice(SafeUnderlying(T)); u != nil && isTextType(T) {
		if AsNamed(T) == nil {
			return hasMethodNamed(Typ[TCString].Type(), []byte(name), depth+1)
		}
	}
	if t := AsBasic(T); t != nil {
		for _, m := range t.Methods {
			_ = m
			if moxierun.BytesEqual([]byte(m.Name), []byte(name)) {
				return true
			}
		}
	}
	if t := AsNamed(T); t != nil {
		for _, m := range t.Methods {
			_ = m
			if moxierun.BytesEqual([]byte(m.Name), []byte(name)) {
				return true
			}
		}
		if hasMethodNamed(t.Under, []byte(name), depth+1) {
			return true
		}
	}
	if t := AsPointer(T); t != nil {
		if named := AsNamed(t.Base); named != nil {
			for _, m := range named.Methods {
				_ = m
				if moxierun.BytesEqual([]byte(m.Name), []byte(name)) {
					return true
				}
			}
		}
		if t.Base != nil {
			return hasMethodNamed(t.Base, []byte(name), depth+1)
		}
	}
	if t := AsTCStruct(T); t != nil {
		for _, f := range t.Fields {
			_ = f
			if f == nil || !f.Anonymous || f.Typ == nil {
				continue
			}
			base := f.Typ
			_ = base
			if p := AsPointer(base); p != nil && p.Base != nil {
				base = p.Base
			}
			if hasMethodNamed(base, []byte(name), depth+1) {
				return true
			}
		}
	}
	if t := AsTCInterface(T); t != nil {
		t.Complete()
		for _, m := range t.AllMethods {
			_ = m
			if m != nil && moxierun.BytesEqual([]byte(m.Name), []byte(name)) {
				return true
			}
		}
	}
	return false
}

func hasTypeParams(T Type) (ok bool) { return hasTypeParamsDepth(T, 0) }

func hasTypeParamsDepth(T Type, depth int32) (ok bool) {
	if T == nil || depth > 12 {
		return false
	}
	if tp := AsTypeParam(T); tp != nil {
		return true
	}
	if nm := AsNamed(T); nm != nil && nm.TArgs != nil {
		return true
	}
	u := SafeUnderlying(T)
	_ = u
	if AsTypeParam(u) != nil {
		return true
	}
	if n := AsNamed(u); n != nil {
		return n.TArgs != nil
	}
	if p := AsPointer(u); p != nil {
		return hasTypeParamsDepth(p.Base, depth+1)
	}
	if sl := AsSlice(u); sl != nil {
		return hasTypeParamsDepth(sl.Elem, depth+1)
	}
	if a := AsArray(u); a != nil {
		return hasTypeParamsDepth(a.Elem, depth+1)
	}
	if m := AsTCMap(u); m != nil {
		return hasTypeParamsDepth(m.Key, depth+1) || hasTypeParamsDepth(m.Elem, depth+1)
	}
	if c := AsTCChan(u); c != nil {
		return hasTypeParamsDepth(c.Elem, depth+1)
	}
	if sig := AsSignature(u); sig != nil {
		if hasTypeParamsDepth(sig.Params.Type(), depth+1) {
			return true
		}
		return hasTypeParamsDepth(sig.Results.Type(), depth+1)
	}
	if tup := AsTuple(u); tup != nil {
		for i := int32(0); i < tup.Len(); i++ {
			if v := tup.At(i); v != nil && hasTypeParamsDepth(v.Typ, depth+1) {
				return true
			}
		}
	}
	if iface := AsTCInterface(u); iface != nil {
		iface.Complete()
		for _, m := range iface.AllMethods {
			_ = m
			if m != nil && hasTypeParamsDepth(m.Sig.Type(), depth+1) {
				return true
			}
		}
	}
	return false
}

//mxtogo:generated stringer
func (v funcByStr) String() string {
	return string(moxierun.Render(v))
}
