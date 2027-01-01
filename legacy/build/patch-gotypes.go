// build/patch-gotypes.go — Patches $GOROOT/src/go/types for Moxie string=[]byte.
// Run: go run build/patch-gotypes.go <target-dir>
// Copies go/types to <target-dir>/src/go/types/ and applies 5 Moxie patches.
package main

import (
	"regexp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run build/patch-gotypes.go <goroot-target>")
		os.Exit(1)
	}
	target := os.Args[1]
	goroot := os.Getenv("GOROOT")
	if goroot == "" {
		out, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			fatal("cannot determine GOROOT: %v", err)
		}
		goroot = strings.TrimSpace(string(out))
	}

	srcDir := filepath.Join(goroot, "src", "go", "types")
	dstDir := filepath.Join(target, "src", "go", "types")

	// Copy go/types source.
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		fatal("mkdir: %v", err)
	}
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		fatal("readdir %s: %v", srcDir, err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(srcDir, e.Name()))
		if err != nil {
			fatal("read %s: %v", e.Name(), err)
		}
		if err := os.WriteFile(filepath.Join(dstDir, e.Name()), data, 0o644); err != nil {
			fatal("write %s: %v", e.Name(), err)
		}
	}
	// Copy testdata dir if it exists (needed for go/types to compile).
	tdSrc := filepath.Join(srcDir, "testdata")
	if info, err := os.Stat(tdSrc); err == nil && info.IsDir() {
		tdDst := filepath.Join(dstDir, "testdata")
		cpCmd := exec.Command("cp", "-a", tdSrc, tdDst)
		if out, err := cpCmd.CombinedOutput(); err != nil {
			fatal("copy testdata: %s: %v", out, err)
		}
	}

	layout27 = usesAccessors(dstDir)

	// Apply patches.
	patchPredicates(dstDir)
	patchOperand(dstDir)
	patchExpr(dstDir)
	patchSizes(dstDir)
	patchDecl(dstDir)
	patchRecording(dstDir)
	patchIdentical(dstDir)
	patchUnify(dstDir)
	patchTypeTerm(dstDir)
	patchSpawnBuiltin(dstDir)
	patchMoxieSliceBuiltins(dstDir)
	patchEdgeBuiltin(dstDir)
	patchTypeOfBuiltin(dstDir)
	patchRemovePredeclaredTypes(dstDir)
	patchChannelOwnershipTypes(dstDir)
	patchErrorString(dstDir)
	patchPanicRecoverString(dstDir)
	patchExportAccess(dstDir)
	patchScopeHashPrefix(dstDir)
	patchBuiltinMethods(dstDir)
	patchPtrRecvMethodSet(dstDir)
	patchArrayCapNegative(dstDir)
	patchTextCap(dstDir)
	patchRangeIndexType(dstDir)
	patchNamedTypeAssignability(dstDir)
	patchCompositeStringerAssignable(dstDir)
	patchChanFrameBudget(dstDir)
	patchShutdownBuiltin(dstDir)
	patchStringCompositeLit(dstDir)
	patchMakeString(dstDir)
	patchStringIndexMutable(dstDir)
	patchShortVarDeclPos(dstDir)
	patchPutBuiltin(dstDir)

	if layout27 {
		stripRemovedAPI(dstDir)
	}
	writeUnderShim(dstDir)
	fmt.Fprintf(os.Stderr, "patched go/types in %s\n", dstDir)
}

// patchPtrRecvMethodSet implements Moxie's method-set rule. Moxie bans value
// receivers, so a pointer-receiver method belongs to the method set of the
// value type T as well as *T: a value boxed into an interface is materialized
// into a fresh copy and the method runs on a pointer to that copy. Go's rule
// keeps a pointer-receiver method out of T's method set, which rejects
//
//	var e error = C(1)
//
// for a named type whose Error has a pointer receiver - and rejects the
// Errno-value-as-error returns that the stdlib produces once Errno's Error is
// a pointer receiver, which breaks the bootstrap. pkg/types (stage4) keeps the
// method in T's set deliberately (methodSet/collectMethods); this is the
// legacy mirror of that rule.
func patchPtrRecvMethodSet(dir string) {
	// methodset.go: include pointer-receiver methods in the value method set.
	// NewMethodSet is what the legacy compiler consults for a type's method
	// set (getTypeCode/getTypeMethodSet), so a value box needs the arm here.
	f := filepath.Join(dir, "methodset.go")
	src := mustRead(f)
	src = mustReplace(f, src,
		"\t\tif _, found := s[key]; !found && (indirect || !f.hasPtrRecv()) {",
		"\t\t// Moxie: all receivers are pointers, so a pointer-receiver method\n\t\t// is in the method set of the value type T as well as *T.\n\t\tif _, found := s[key]; !found {")
	mustWrite(f, src)

	// lookup.go: drop Go's addressability requirement for a pointer-receiver
	// method. In Moxie all receivers are pointers and a value expression is
	// auto-addressed into a copy, so a pointer-receiver method is callable on
	// a non-addressable value (Mk().Get()) exactly as it is in the value
	// type's method set. The same rule makes interface satisfaction
	// (missingMethod, which goes through this lookup) find Error on a value
	// whose Error has a pointer receiver.
	f = filepath.Join(dir, "lookup.go")
	src = mustRead(f)
	src = mustReplace(f, src,
		"\t\t\tif f, _ := obj.(*Func); f != nil {\n\t\t\t\t// determine if method has a pointer receiver\n\t\t\t\tif f.hasPtrRecv() && !indirect && !addressable {\n\t\t\t\t\treturn nil, nil, true // pointer/addressable receiver required\n\t\t\t\t}\n\t\t\t}",
		"\t\t\t// Moxie: all receivers are pointers and a value is auto-addressed\n\t\t\t// into a copy, so a pointer-receiver method is callable on a value\n\t\t\t// expression that is not addressable, and belongs to the value\n\t\t\t// type's method set. Go's addressability requirement is dropped.")
	mustWrite(f, src)
}

// patchBuiltinMethods lets a builtin type carry methods. src/runtime/stringer.mx
// declares String() on every builtin, and fmt dispatches through Stringer; Go
// forbids methods on non-local types, so without this the file cannot be
// compiled and the loader papers over it by deleting "missing method" errors.
// The method set is stored on the Basic itself (the Typ singletons are shared,
// so the methods are universal) and receiver base name resolution is taught to
// accept a universe type name.
func patchBuiltinMethods(dir string) {
	// basic.go: a side table of methods on builtin types. A field on Basic
	// would break the unkeyed literals that initialise Typ.
	f := filepath.Join(dir, "basic.go")
	src := mustRead(f)
	src = mustReplace(f, src,
		"// Kind returns the kind of basic type b.\nfunc (b *Basic) Kind() BasicKind { return b.kind }",
		"// Kind returns the kind of basic type b.\nfunc (b *Basic) Kind() BasicKind { return b.kind }\n\n// Moxie: methods declared on the builtin type (src/runtime/stringer.mx).\n// A map keyed by the Basic keeps the struct unchanged: Typ is initialised\n// with unkeyed literals. The Typ entries are universe singletons, so a\n// method recorded here is in the method set everywhere.\nvar basicMethods = map[*Basic][]*Func{}\n\n// defBuiltinStringMethods declares the builtin String() methods in the\n// universe, exactly as Moxie's own universe does. A package may be\n// type-checked before the runtime that declares them, and fmt.Stringer\n// satisfaction is decided at check time, so the method must already be\n// visible. The runtime's real declaration replaces the placeholder.\nfunc defBuiltinStringMethods() {\n\tfor _, b := range []*Basic{\n\t\tTyp[Bool],\n\t\tTyp[Int8], Typ[Int16], Typ[Int32], Typ[Int64],\n\t\tTyp[Uint8], Typ[Uint16], Typ[Uint32], Typ[Uint64],\n\t\tTyp[Float32], Typ[Float64],\n\t\tTyp[String],\n\t\tTyp[Uintptr],\n\t} {\n\t\t// The receiver is part of the signature even for a placeholder: SSA's\n\t\t// MethodValue dereferences it, and a receiver-less method crashed the\n\t\t// compiler on every wasm build (named types over builtins -\n\t\t// interrupt.State was the first). The runtime's real declaration\n\t\t// replaces it when that package is checked.\n\t\tsig := NewSignatureType(NewVar(nopos, nil, \"b\", NewPointer(b)), nil, nil, nil, NewTuple(NewVar(nopos, nil, \"\", Typ[String])), false)\n\t\tbasicMethods[b] = []*Func{NewFunc(nopos, nil, \"String\", sig)}\n\t}\n}\n\n// basicAddMethod records a method on the builtin type. A re-check of the\n// same package replaces its own object (the SSA package is built from the\n// newest pass); a declaration from another package is a redeclaration and\n// the existing method is returned so the caller can report it.\nfunc basicCanon(t *Basic) *Basic {\n\t// byte and rune are separate Basic values in go/types but the same type\n\t// as uint8 and int32, so their methods live on the canonical entry.\n\tswitch t.kind {\n\tcase Byte:\n\t\treturn Typ[Uint8]\n\tcase Rune:\n\t\treturn Typ[Int32]\n\t}\n\treturn t\n}\n\nfunc basicAddMethod(t *Basic, m *Func) *Func {\n\tt = basicCanon(t)\n\tfor i, e := range basicMethods[t] {\n\t\t// The universe placeholder for a builtin String() has no package, so\n\t\t// sameId never matches it against a declaration that has one: compare\n\t\t// the name and let the real method take the slot.\n\t\tif e.Pkg() == nil && m.Pkg() != nil && e.Name() == m.Name() {\n\t\t\tbasicMethods[t][i] = m\n\t\t\treturn nil\n\t\t}\n\t\tif e.sameId(m.Pkg(), m.Name(), false) {\n\t\t\tif e.Pkg() == nil || (m.Pkg() != nil && e.Pkg().Path() == m.Pkg().Path()) {\n\t\t\t\tbasicMethods[t][i] = m\n\t\t\t\treturn nil\n\t\t\t}\n\t\t\treturn e\n\t\t}\n\t}\n\tbasicMethods[t] = append(basicMethods[t], m)\n\treturn nil\n}\nfunc basicNumMethods(t *Basic) int    { return len(basicMethods[basicCanon(t)]) }\nfunc basicMethod(t *Basic, i int) *Func { return basicMethods[basicCanon(t)][i] }\n\n// basicLookupMethod returns the index and method with the given package and name.\nfunc basicLookupMethod(t *Basic, pkg *Package, name string, foldCase bool) (int, *Func) {\n\tt = basicCanon(t)\n\tfor i, m := range basicMethods[t] {\n\t\tif m.sameId(pkg, name, foldCase) {\n\t\t\treturn i, m\n\t\t}\n\t}\n\treturn 0, nil\n}")
	mustWrite(f, src)

	// call.go: a selector on an untyped constant works on its fixed-width
	// default type. Moxie's defaults are int32/float64/string because int and
	// uint are not in the universe; Default() would hand back Typ[Int], which
	// has no methods and no LLVM type. Rebinding x.typ (not only the lookup
	// argument) is what makes SSA emit the call at that width - with a local
	// conversion the lookup found String() but the builder then panicked with
	// "unknown basic type: untyped int".
	f = filepath.Join(dir, "call.go")
	src = mustRead(f)
	src = mustReplace(f, src,
		"\tobj, index, indirect = lookupFieldOrMethod(x.typ, x.mode == variable, check.pkg, sel, false)",
		"\t// Moxie: an untyped constant's selector works on its fixed-width\n\t// default type; int and uint are not in the universe.\n\tif b, ok := x.typ.(*Basic); ok {\n\t\tswitch b.kind {\n\t\tcase UntypedBool:\n\t\t\tx.typ = Typ[Bool]\n\t\tcase UntypedInt:\n\t\t\tx.typ = Typ[Int32]\n\t\tcase UntypedRune:\n\t\t\tx.typ = Typ[Int32]\n\t\tcase UntypedFloat:\n\t\t\tx.typ = Typ[Float64]\n\t\tcase UntypedString:\n\t\t\tx.typ = Typ[String]\n\t\t}\n\t}\n\tobj, index, indirect = lookupFieldOrMethod(x.typ, x.mode == variable, check.pkg, sel, false)")
	mustWrite(f, src)

	// resolver.go: accept a universe type name as a receiver base, and attach
	// the method to the type when the base is a builtin.
	f = filepath.Join(dir, "resolver.go")
	src = mustRead(f)
	src = mustReplace(f, src,
		"\tfor name != nil {\n\t\t// name must denote an object found in the current package scope\n\t\t// (note that dot-imported objects are not in the package scope!)\n\t\tobj := check.pkg.scope.Lookup(name.Name)\n\t\tif obj == nil {\n\t\t\tbreak\n\t\t}",
		"\tfor name != nil {\n\t\t// name must denote an object found in the current package scope\n\t\t// (note that dot-imported objects are not in the package scope!)\n\t\tobj := check.pkg.scope.Lookup(name.Name)\n\t\tif obj == nil {\n\t\t\t// Moxie: a builtin type may be the receiver base type\n\t\t\t// (func (n int32) String()). Its methods are registered on the\n\t\t\t// type object itself, not in check.methods.\n\t\t\tif uobj := Universe.Lookup(name.Name); uobj != nil {\n\t\t\t\tif utn, ok := uobj.(*TypeName); ok {\n\t\t\t\t\treturn ptr, utn\n\t\t\t\t}\n\t\t\t}\n\t\t\tbreak\n\t\t}")
	src = mustReplace(f, src,
		"\t\tptr, base := check.resolveBaseTypeName(m.ptr, m.recv)\n\t\tif base != nil {\n\t\t\tm.obj.hasPtrRecv_ = ptr\n\t\t\tcheck.methods[base] = append(check.methods[base], m.obj)\n\t\t}",
		"\t\tptr, base := check.resolveBaseTypeName(m.ptr, m.recv)\n\t\tif base != nil {\n\t\t\tm.obj.hasPtrRecv_ = ptr\n\t\t\tif base.pkg == nil {\n\t\t\t\t// Moxie: a builtin receiver base - record the method on it.\n\t\t\t\tif basic, ok := base.typ.(*Basic); ok {\n\t\t\t\t\tif alt := basicAddMethod(basic, m.obj); alt != nil {\n\t\t\t\t\t\tcheck.errorf(m.obj, DuplicateMethod, \"method %s.%s already declared\", basic.name, m.obj.Name())\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tcheck.methods[base] = append(check.methods[base], m.obj)\n\t\t}")
	mustWrite(f, src)

	// universe.go: declare the builtin String() methods in the universe.
	f = filepath.Join(dir, "universe.go")
	src = mustRead(f)
	src = mustReplace(f, src,
		"\tdefPredeclaredFuncs()\n\n\tuniverseIota = Universe.Lookup(\"iota\")",
		"\tdefPredeclaredFuncs()\n\n\t// Moxie: the builtin String() methods are part of the universe.\n\tdefBuiltinStringMethods()\n\n\tuniverseIota = Universe.Lookup(\"iota\")")
	mustWrite(f, src)

	// signature.go: allow the Basic receiver base.
	f = filepath.Join(dir, "signature.go")
	src = mustRead(f)
	src = mustReplace(f, src,
		"\tcase *Basic:\n\t\tcheck.errorf(pos, InvalidRecv, \"cannot define new methods on non-local type %s\", rtyp)",
		"\tcase *Basic:\n\t\t// Moxie: a builtin type may carry methods (src/runtime/stringer.mx);\n\t\t// the method set is recorded on the type itself.")
	mustWrite(f, src)

	// methodset.go: include the builtin methods in the method set, and let a
	// byte slice report string's methods (string and []byte are one type).
	f = filepath.Join(dir, "methodset.go")
	src = mustRead(f)
	src = mustReplace(f, src,
		"\t\t\tswitch t := under(typ).(type) {\n\t\t\tcase *Struct:",
		"\t\t\t// Moxie: a builtin type may carry methods.\n\t\t\tif basic, ok := under(typ).(*Basic); ok {\n\t\t\t\tfor i := 0; i < basicNumMethods(basic); i++ {\n\t\t\t\t\tm := basicMethod(basic, i)\n\t\t\t\t\tif _, dup := mset[m.Id()]; dup {\n\t\t\t\t\t\tcontinue // the type declares its own method of that name\n\t\t\t\t\t}\n\t\t\t\t\tmset = mset.addOne(m, concat(e.index, i), e.indirect, e.multiples)\n\t\t\t\t}\n\t\t\t}\n\t\t\t// Moxie: []byte is the string type, whose method set carries String().\n\t\t\tif _, isSlice := Unalias(typ).(*Slice); isSlice && isByteSlice(typ) {\n\t\t\t\tbasic := Typ[String]\n\t\t\t\tfor i := 0; i < basicNumMethods(basic); i++ {\n\t\t\t\t\tmset = mset.addOne(basicMethod(basic, i), concat(e.index, i), e.indirect, e.multiples)\n\t\t\t\t}\n\t\t\t}\n\n\t\t\tswitch t := under(typ).(type) {\n\t\t\tcase *Struct:")
	mustWrite(f, src)

	// lookup.go: find the builtin methods when resolving a selector, and the
	// string methods for a byte slice.
	f = filepath.Join(dir, "lookup.go")
	src = mustRead(f)
	src = mustReplace(f, src,
		"\t\t\tswitch t := under(typ).(type) {\n\t\t\tcase *Struct:\n\t\t\t\t// look for a matching field and collect embedded types",
		"\t\t\t// Moxie: a builtin type may carry methods.\n\t\t\tif basic, ok := under(typ).(*Basic); ok {\n\t\t\t\tif i, m := basicLookupMethod(basic, pkg, name, foldCase); m != nil {\n\t\t\t\t\tindex = concat(e.index, i)\n\t\t\t\t\tif obj != nil || e.multiples {\n\t\t\t\t\t\treturn nil, index, false\n\t\t\t\t\t}\n\t\t\t\t\tobj = m\n\t\t\t\t\tindirect = e.indirect\n\t\t\t\t\tcontinue\n\t\t\t\t}\n\t\t\t}\n\t\t\t// Moxie: []byte is the string type, whose method set carries String().\n\t\t\tif _, isSlice := Unalias(typ).(*Slice); isSlice && isByteSlice(typ) {\n\t\t\t\tif i, m := basicLookupMethod(Typ[String], pkg, name, foldCase); m != nil {\n\t\t\t\t\tindex = concat(e.index, i)\n\t\t\t\t\tif obj != nil || e.multiples {\n\t\t\t\t\t\treturn nil, index, false\n\t\t\t\t\t}\n\t\t\t\t\tobj = m\n\t\t\t\t\tindirect = e.indirect\n\t\t\t\t\tcontinue\n\t\t\t\t}\n\t\t\t}\n\n\t\t\tswitch t := under(typ).(type) {\n\t\t\tcase *Struct:\n\t\t\t\t// look for a matching field and collect embedded types")
	mustWrite(f, src)
}

func patchPredicates(dir string) {
	f := filepath.Join(dir, "predicates.go")
	src := mustRead(f)

	// Patch 1: Add isByteSlice helper after isString.
	src = mustReplace(f, src,
		"func isString(t Type) bool         { return isBasic(t, IsString) }\n",
		`func isString(t Type) bool         { return isBasic(t, IsString) }
func isByteSlice(t Type) bool {
	if s, ok := under(t).(*Slice); ok {
		if b, ok := s.elem.(*Basic); ok && b.kind == Byte {
			return true
		}
	}
	return false
}
// isUnnamedByteSlice is isByteSlice for the IDENTITY patches. Only the unnamed
// []byte is identical to string: a named slice over byte is a type of its own
// with its own method set, and treating it as identical collapsed its
// conversions to []byte. A K value boxed in an interface then carried the
// []byte type code, and every subsequent i.(K) was false.
func isUnnamedByteSlice(t Type) bool {
	if _, ok := Unalias(t).(*Slice); !ok {
		return false
	}
	return isByteSlice(t)
}
`)

	// Patch 2: Add slice comparability — any slice of comparable elements is comparable.
	src = mustReplace(f, src,
		"\tdefault:\n\t\treturn typeErrorf(\"\")\n\t}\n\n\treturn nil\n}",
		"\tcase *Slice:\n\t\t// Moxie: slices of comparable types are comparable.\n\t\t// Length check + element-wise comparison at runtime.\n\t\treturn comparableType(t.elem, dynamic, seen)\n\n\tdefault:\n\t\treturn typeErrorf(\"\")\n\t}\n\n\treturn nil\n}")

	mustWrite(f, src)
}

func patchOperand(dir string) {
	f := filepath.Join(dir, "operand.go")
	src := mustRead(f)

	// Patch 3: string↔[]byte mutual assignability.
	src = mustReplace(f, src,
		"\t// T is an interface type, but not a type parameter, and V implements T.\n\t// Also handle the case where T is a pointer to an interface so that we get\n\t// the Checker.implements error cause.",
		"\t// Moxie: string and []byte are mutually assignable.\n\tif (isString(Vu) && isByteSlice(Tu)) || (isByteSlice(Vu) && isString(Tu)) {\n\t\treturn true, 0\n\t}\n\n\t// T is an interface type, but not a type parameter, and V implements T.\n\t// Also handle the case where T is a pointer to an interface so that we get\n\t// the Checker.implements error cause.")

	mustWrite(f, src)
}

func patchExpr(dir string) {
	f := filepath.Join(dir, "expr.go")
	src := mustRead(f)

	// Patch 4: Untyped string → []byte implicit conversion.
	// For constants, return Typ[String] (not []byte) because slices aren't
	// valid constant types. The assignableTo patch handles string→[]byte.
	// Go 1.27 moved this into implicitTypeAndValue and switched operand accessors to
	// methods; the 1.25 spelling is kept as a fallback so a build against either
	// toolchain patches the same behaviour.
	mxInsert := "\t// Moxie: untyped string → []byte implicit conversion (string=[]byte unification).\n" +
		"\t// For constants, return Typ[String] because slices aren't valid constant types.\n" +
		"\tif b, ok := x.typ().(*Basic); ok && b.kind == UntypedString && isByteSlice(target) {\n" +
		"\t\tif x.mode() == constant_ {\n" +
		"\t\t\treturn Typ[String], x.val, 0\n" +
		"\t\t}\n" +
		"\t\treturn target, nil, 0\n" +
		"\t}\n\n"
	src = mustReplaceAlt(f, src,
		[]string{
			// go1.27
			"\tswitch u := target.Underlying().(type) {\n\tcase *Basic:\n\t\tif x.mode() == constant_ {",
			// go1.25 and earlier
			"\tswitch u := under(target).(type) {\n\tcase *Basic:\n\t\tif x.mode == constant_ {",
		},
		[]string{
			mxInsert + "\tswitch u := target.Underlying().(type) {\n\tcase *Basic:\n\t\tif x.mode() == constant_ {",
			"\t// Moxie: untyped string → []byte implicit conversion (string=[]byte unification).\n" +
				"\t// For constants, return Typ[String] because slices aren't valid constant types.\n" +
				"\tif x.typ.(*Basic).kind == UntypedString && isByteSlice(target) {\n" +
				"\t\tif x.mode == constant_ {\n" +
				"\t\t\treturn Typ[String], x.val, 0\n" +
				"\t\t}\n" +
				"\t\treturn target, nil, 0\n" +
				"\t}\n\n" +
				"\tswitch u := under(target).(type) {\n\tcase *Basic:\n\t\tif x.mode == constant_ {",
		})

	// Patch 7: Allow | on matching slice types (slice concatenation).
	// Also allow | when either operand is a string (string=[]byte unification).
	// After matchTypes + patch 4, an untyped string constant paired with []byte
	// becomes typed String (not []byte, since constants cannot be slice-typed),
	// so we must detect slice-ness on either side.
	src = mustReplaceAlt(f, src,
		[]string{
			"\tif !check.op(binaryOpPredicates, x, op) {\n\t\tx.invalidate()\n\t\treturn\n\t}",
			"\tif !check.op(binaryOpPredicates, x, op) {\n\t\tx.mode = invalid\n\t\treturn\n\t}",
		},
		[]string{
			"\t// Moxie: | on matching slice types is concatenation.\n"+
				"\t_, mxSliceX := x.typ().Underlying().(*Slice)\n"+
				"\t_, mxSliceY := y.typ().Underlying().(*Slice)\n"+
				"\tmxSliceConcat := mxSliceX || mxSliceY || isString(x.typ()) || isString(y.typ())\n"+
				"\tif !(op == token.OR && mxSliceConcat) && !check.op(binaryOpPredicates, x, op) {\n"+
				"\t\tx.invalidate()\n"+
				"\t\treturn\n"+
				"\t}",
			"\t// Moxie: | on matching slice types is concatenation.\n\t_, mxSliceX := under(x.typ).(*Slice)\n\t_, mxSliceY := under(y.typ).(*Slice)\n\tmxSliceConcat := mxSliceX || mxSliceY || isString(x.typ) || isString(y.typ)\n\tif !(op == token.OR && mxSliceConcat) && !check.op(binaryOpPredicates, x, op) {\n\t\tx.mode = invalid\n\t\treturn\n\t}",
		})

	// Patch 12: allow untyped string ↔ []byte conversion in matchTypes.mayConvert.
	// Without this, `"lit" | boundary` (where boundary is []byte) fails because
	// mayConvert short-circuits on allString mismatch, leaving the mixed-kind
	// operands for the binary-op predicate check which then rejects them.
	src = mustReplace(f, src,
		"\t\t// A string type can only convert to another string type.\n\t\tif allString(x.typ) != allString(y.typ) {\n\t\t\treturn false\n\t\t}",
		"\t\t// A string type can only convert to another string type.\n\t\tif allString(x.typ) != allString(y.typ) {\n\t\t\t// Moxie: string and []byte unify — allow conversion in either direction.\n\t\t\tif allString(x.typ) && isByteSlice(y.typ) {\n\t\t\t\treturn true\n\t\t\t}\n\t\t\tif isByteSlice(x.typ) && allString(y.typ) {\n\t\t\t\treturn true\n\t\t\t}\n\t\t\treturn false\n\t\t}")

	mustWrite(f, src)
}

func patchSizes(dir string) {
	f := filepath.Join(dir, "sizes.go")
	src := mustRead(f)

	// Patch 5: String size = 3 words (ptr, len, cap — matching []byte layout).
	src = mustReplace(f, src,
		"\t\tif k == String {\n\t\t\treturn s.WordSize * 2\n\t\t}",
		"\t\tif k == String {\n\t\t\t// Moxie: string=[]byte — 3-word struct (ptr, len, cap).\n\t\t\treturn s.WordSize * 3\n\t\t}")

	mustWrite(f, src)
}

func patchDecl(dir string) {
	f := filepath.Join(dir, "decl.go")
	src := mustRead(f)

	// Patch 6: Allow []byte as a valid constant type (string=[]byte unification).
	// With string=[]byte, named types like `type X []byte` should accept string constants.
	src = mustReplace(f, src,
		"\t\tif !isConstType(t) {",
		"\t\tif !isConstType(t) && !isByteSlice(t) {")

	mustWrite(f, src)
}

func patchRecording(dir string) {
	f := filepath.Join(dir, "recording.go")
	src := mustRead(f)

	// Patch 11: Allow []byte as a valid constant type in type recording.
	// With string=[]byte, string constants may have []byte type.
	src = mustReplace(f, src,
		"assert(!isValid(typ) || allBasic(typ, IsConstType))",
		"assert(!isValid(typ) || allBasic(typ, IsConstType) || isByteSlice(typ))")

	mustWrite(f, src)
}

func patchIdentical(dir string) {
	f := filepath.Join(dir, "predicates.go")
	src := mustRead(f)

	// Patch 9: string ↔ []byte identity in comparer.identical.
	// Makes Identical(string, []byte) true, propagating through all composite
	// types: []string = [][]byte, map[string]V = map[[]byte]V, etc.
	src = mustReplace(f, src,
		"\tswitch x := x.(type) {\n\tcase *Basic:\n\t\t// Basic types are singletons except for the rune and byte\n\t\t// aliases, thus we cannot solely rely on the x == y check\n\t\t// above. See also comment in TypeName.IsAlias.\n\t\tif y, ok := y.(*Basic); ok {\n\t\t\treturn x.kind == y.kind\n\t\t}",
		"\t// Moxie: string and the UNNAMED []byte are identical types.\n\tif (isString(x) && isUnnamedByteSlice(y)) || (isUnnamedByteSlice(x) && isString(y)) {\n\t\treturn true\n\t}\n\n\tswitch x := x.(type) {\n\tcase *Basic:\n\t\t// Basic types are singletons except for the rune and byte\n\t\t// aliases, thus we cannot solely rely on the x == y check\n\t\t// above. See also comment in TypeName.IsAlias.\n\t\tif y, ok := y.(*Basic); ok {\n\t\t\treturn x.kind == y.kind\n\t\t}")

	mustWrite(f, src)
}

func patchUnify(dir string) {
	f := filepath.Join(dir, "unify.go")
	src := mustRead(f)

	// Patch 10: string ↔ []byte unification in the type unifier.
	// Generic constraint satisfaction uses unify(), not Identical().
	src = mustReplace(f, src,
		"\t// nothing to do if x == y\n\tif x == y || Unalias(x) == Unalias(y) {\n\t\treturn true\n\t}",
		"\t// nothing to do if x == y\n\tif x == y || Unalias(x) == Unalias(y) {\n\t\treturn true\n\t}\n\n\t// Moxie: string and the UNNAMED []byte unify (string=[]byte).\n\tif (isString(x) && isUnnamedByteSlice(y)) || (isUnnamedByteSlice(x) && isString(y)) {\n\t\treturn true\n\t}")

	mustWrite(f, src)
}

func patchTypeTerm(dir string) {
	f := filepath.Join(dir, "typeterm.go")
	src := mustRead(f)

	// Patch 8: Generic constraint satisfaction — []byte satisfies ~string.
	// term.includes checks Identical(x.typ, under(t)). With string=[]byte,
	// []byte must satisfy ~string in constraint unions like cmp.Ordered.
	src = mustReplace(f, src,
		"\treturn Identical(x.typ, u)\n}",
		"\tif Identical(x.typ, u) {\n\t\treturn true\n\t}\n\t// Moxie: []byte satisfies ~string (string=[]byte unification).\n\tif isString(x.typ) && isByteSlice(t) {\n\t\treturn true\n\t}\n\tif isByteSlice(x.typ) && isString(t) {\n\t\treturn true\n\t}\n\treturn false\n}")

	mustWrite(f, src)
}

func patchSpawnBuiltin(dir string) {
	// Patch universe.go: add _Spawn builtin ID and predeclaredFuncs entry.
	f := filepath.Join(dir, "universe.go")
	src := mustRead(f)

	// Add _Spawn after _Recover in the builtinId enum.
	src = mustReplace(f, src,
		"\t_Recover\n\n\t// package unsafe",
		"\t_Recover\n\t_Spawn\n\n\t// package unsafe")

	// Add spawn entry in predeclaredFuncs after _Recover.
	// nargs=1 (minimum: the function), variadic=true, statement-kind so the
	// call can be used as an expression statement (its primary use) while
	// still allowing `ch := spawn(...)` to consume the lifecycle handle.
	src = mustReplace(f, src,
		"\t_Recover: {\"recover\", 0, false, statement},",
		"\t_Recover: {\"recover\", 0, false, statement},\n\t_Spawn:   {\"spawn\", 1, true, statement},")

	mustWrite(f, src)

	// Patch builtins.go: add type-checking handler for spawn.
	f = filepath.Join(dir, "builtins.go")
	src = mustRead(f)

	// Insert spawn handler after the _Recover case, before _Add.
	src = mustReplace(f, src,
		"\tcase _Recover:\n\t\t// recover() interface{}\n\t\tx.mode = value\n\t\tx.typ = &emptyInterface\n\t\tif check.recordTypes() {\n\t\t\tcheck.recordBuiltinType(call.Fun, makeSig(x.typ))\n\t\t}\n\n\tcase _Add:",
		`	case _Recover:
		// recover() interface{}
		x.mode = value
		x.typ = &emptyInterface
		if check.recordTypes() {
			check.recordBuiltinType(call.Fun, makeSig(x.typ))
		}

	case _Spawn:
		// spawn(fn, args...) chan struct{}
		// spawn("transport", fn, args...) chan struct{}
		// First argument must be a function or a transport string constant.
		// Remaining arguments are validated by the compiler at SSA level
		// (must implement moxie.Codec, channels must have Codec element types).
		if nargs < 1 {
			return
		}
		if _, ok := under(x.typ).(*Signature); !ok {
			if !isString(x.typ) {
				check.errorf(x, InvalidCall, invalidOp+"first argument to spawn must be a function or transport string, got %s", x)
				return
			}
			// Transport string — second arg must be a function.
			if nargs < 2 {
				check.errorf(x, WrongArgCount, invalidOp+"spawn with transport string requires a function argument")
				return
			}
			if _, ok := under(args[1].typ).(*Signature); !ok {
				check.errorf(args[1], InvalidCall, invalidOp+"second argument to spawn must be a function when first is a transport string, got %s", args[1])
				return
			}
		}
		// spawn returns the target's breaker channel: the target declares
		// (closed chan struct{}) and the caller's value must be typed as the
		// target returned it. The default (a target whose signature is not
		// available yet) is the same chan struct{}.
		fnArg := 0
		if isString(x.typ) {
			fnArg = 1
		}
		x.mode = value
		x.typ = NewChan(SendRecv, NewStruct(nil, nil))
		if fnArg < len(args) {
			if sig, ok := under(args[fnArg].typ).(*Signature); ok && sig.Results().Len() == 1 {
				x.typ = sig.Results().At(0).typ
			}
		}
		// Synthesize a signature for the spawn ident so the SSA builder
		// can construct a *Builtin with a *types.Signature when it visits
		// the call. Without this, fn.instanceType(e).(*types.Signature)
		// at builder.go:814 panics: the universe entry has no signature.
		if check.recordTypes() {
			params := make([]Type, nargs)
			for i, a := range args {
				params[i] = a.typ
			}
			check.recordBuiltinType(call.Fun, makeSig(x.typ, params...))
		}

	case _Add:`)

	mustWrite(f, src)
}

func patchMoxieSliceBuiltins(dir string) {
	// Patch universe.go: add _Push, _Pop, _Resize builtin IDs and
	// predeclaredFuncs entries after _Spawn.
	f := filepath.Join(dir, "universe.go")
	src := mustRead(f)

	src = mustReplace(f, src,
		"\t_Recover\n\t_Spawn\n\n\t// package unsafe",
		"\t_Recover\n\t_Spawn\n\t_Push\n\t_Pop\n\t_Resize\n\n\t// package unsafe")

	src = mustReplace(f, src,
		"\t_Spawn:   {\"spawn\", 1, true, statement},",
		"\t_Spawn:   {\"spawn\", 1, true, statement},\n\t_Push:    {\"push\", 1, true, statement},\n\t_Pop:     {\"pop\", 1, false, statement},\n\t_Resize:  {\"resize\", 2, false, statement},")

	// make/new are not predeclared in Moxie: the loader lowers literal
	// []T{:n} / chan T{} syntax to the internal __slicealloc/__ptralloc
	// names, which retain the make/new builtin semantics. User-written
	// make(...)/new(...) therefore resolve as undefined.
	src = mustReplace(f, src,
		"\t_Make:    {\"make\", 1, true, expression},",
		"\t_Make:    {\"__slicealloc\", 1, true, expression},")
	src = mustReplace(f, src,
		"\t_New:     {\"new\", 1, false, expression},",
		"\t_New:     {\"__ptralloc\", 1, false, expression},")

	// append is removed outright: no spelling of it resolves, and there is no
	// internal alias left for the compiler to lower. push/pop/resize are the
	// slice mutators.
	src = mustReplace(f, src,
		"\t_Append:  {\"append\", 1, true, expression},\n",
		"")

	// complex numbers are removed from Moxie: the complex/real/imag builtins
	// resolve as undefined.
	src = mustReplace(f, src,
		"\t_Complex: {\"complex\", 2, false, expression},\n",
		"")
	src = mustReplace(f, src,
		"\t_Imag:    {\"imag\", 1, false, expression},\n",
		"")
	src = mustReplace(f, src,
		"\t_Real:    {\"real\", 1, false, expression},\n",
		"")

	mustWrite(f, src)

	// Patch builtins.go: allow ... on push and add type-checking handlers for
	// push/pop/resize.
	f = filepath.Join(dir, "builtins.go")
	src = mustRead(f)

	src = mustReplace(f, src,
		"\t// append is the only built-in that permits the use of ... for the last argument\n\tbin := predeclaredFuncs[id]\n\tif hasDots(call) && id != _Append {",
		"\t// push and put permit the use of ... for the last argument\n\tbin := predeclaredFuncs[id]\n\tif hasDots(call) && id != _Push && id != _Put {")

	src = mustReplace(f, src,
		"\tcase _Recover:\n\t\t// recover() interface{}\n\t\tx.mode = value\n\t\tx.typ = &emptyInterface\n\t\tif check.recordTypes() {\n\t\t\tcheck.recordBuiltinType(call.Fun, makeSig(x.typ))\n\t\t}\n\n\tcase _Spawn:",
		`	case _Recover:
		// recover() interface{}
		x.mode = value
		x.typ = &emptyInterface
		if check.recordTypes() {
			check.recordBuiltinType(call.Fun, makeSig(x.typ))
		}

	case _Push:
		// push(s S, elems ...E) S, where E is the element type of S.
		// Mirrors _Append's element conversion: untyped constants are
		// converted to E, and spread push(s, e...) with e assignable to
		// S or []E is accepted. Type parameters (S ~[]E) are resolved
		// via sliceElem, same as append.
		if nargs < 1 {
			return
		}
		E, err := sliceElem(x)
		if err != nil {
			if !isString(args[0].typ) {
				check.errorf(x, InvalidCall, "invalid push: %s", err.format(check))
				return
			}
			// string=[]byte: the element type is byte, and a string is a
			// slice of them.
			E = universeByte
		}
		// Each argument is EITHER one element of S OR a slice assignable to S:
		// push(b, '"', k) appends a byte and then all of k, and push(dst, src)
		// appends src whole. Both spellings mean append, so there is no ellipsis
		// to write and no reason to make the caller say which of its values are
		// long. The element type decides per argument.
		for _, a := range args[1:] {
			if a.mode == invalid {
				continue
			}
			if AssignableTo(a.typ, E) || AssignableTo(a.typ, args[0].typ) {
				continue
			}
			check.errorf(a, InvalidCall,
				"cannot use %s (%s) in push: it is neither an element nor a %s",
				a, a.typ, args[0].typ)
		}
		// push is a statement: it writes the slice and has no value. A caller
		// that wanted the grown header says so with resize.
		x.mode = novalue

	case _Pop:
		// pop(s) returns the last element of s.
		if nargs != 1 {
			check.errorf(x, WrongArgCount, invalidOp+"pop requires exactly one argument")
			return
		}
		switch t := under(args[0].typ).(type) {
		case *Slice:
			x.mode = value
			x.typ = t.elem
		default:
			if isString(args[0].typ) {
				x.mode = value
				x.typ = Typ[Byte]
			} else {
				check.errorf(args[0], InvalidCall, invalidOp+"first argument to pop must be a slice, got %s", args[0])
			}
		}
		if check.recordTypes() && x.mode == value {
			check.recordBuiltinType(call.Fun, makeSig(x.typ, args[0].typ))
		}
	case _Resize:
		// resize(s, n) sets the length of s, which is the caller's header. It is
		// a statement like push: it has no value.
		// The n argument is
		// checked against int32 so untyped constants are converted.
		if nargs < 2 {
			return
		}
		// A type parameter constrained by ~[]byte has no *Slice under it, so
		// the slice-ness test goes through sliceElem, the same way push does:
		// time.parseNanoseconds[bytes []byte] resizes its value.
		if _, err := sliceElem(x); err == nil {
			x.mode = novalue
		} else if isString(args[0].typ) {
			x.mode = novalue
		} else {
			check.errorf(args[0], InvalidCall, invalidOp+"first argument to resize must be a slice, got %s", args[0])
		}
		// The length argument may be any integer type, as a slice index may be:
		// math/big passes a uint32. Untyped constants keep their untyped kind
		// and the emitter widens or truncates to the slice header's width.
		var lenTyp Type = Typ[Int32]
		if args[1].typ != nil && isInteger(args[1].typ) {
			lenTyp = args[1].typ
		}
		sig := makeSig(args[0].typ, args[0].typ, lenTyp)
		check.arguments(call, sig, nil, nil, args, nil)
		if check.recordTypes() {
			check.recordBuiltinType(call.Fun, sig)
		}

	case _Spawn:`)

	mustWrite(f, src)
}

// patchEdgeBuiltin installs __edgealloc, the internal builtin the
// `edge[In, Out]{depth}` declaration lowers to: it takes the two Edge
// destinations by address, a zero Edge value whose TYPE carries In and Out, and
// the depth, and produces no value. The compiler's SSA lowering reads the type
// from the third argument and emits runtime.EdgeMake; the checker only has to
// accept the shape.
func patchEdgeBuiltin(dir string) {
	f := filepath.Join(dir, "universe.go")
	src := mustRead(f)

	src = mustReplace(f, src,
		"\t_Push\n\t_Pop\n\t_Resize\n\n\t// package unsafe",
		"\t_Push\n\t_Pop\n\t_Resize\n\t_EdgeAlloc\n\n\t// package unsafe")

	src = mustReplace(f, src,
		"\t_Resize:  {\"resize\", 2, false, statement},",
		"\t_Resize:  {\"resize\", 2, false, statement},\n\t_EdgeAlloc: {\"__edgealloc\", 4, false, statement},")

	mustWrite(f, src)

	f = filepath.Join(dir, "builtins.go")
	src = mustRead(f)
	src = mustReplace(f, src,
		"\tcase _Push:",
		`	case _EdgeAlloc:
		// __edgealloc(&parent, &child, Edge[In, Out]{}, depth): the declared
		// ownership pair. The compiler's lowering reads the Edge type from the
		// third argument for the two element sizes and frame budgets; the
		// runtime call takes the two destinations and writes the four handles.
		if nargs != 4 {
			check.errorf(x, WrongArgCount, invalidOp+"__edgealloc takes (&parent, &child, Edge[In, Out]{}, depth)")
			return
		}
		x.mode = novalue

	case _Push:`)
	mustWrite(f, src)
}

func patchTypeOfBuiltin(dir string) {
	// Patch universe.go: add _TypeOf builtin ID and predeclaredFuncs entry.
	f := filepath.Join(dir, "universe.go")
	src := mustRead(f)

	src = mustReplace(f, src,
		"\t_StringData\n\n\t// testing support",
		"\t_StringData\n\t_TypeOf\n\n\t// testing support")

	src = mustReplace(f, src,
		"\t_StringData: {\"StringData\", 1, false, expression},",
		"\t_StringData: {\"StringData\", 1, false, expression},\n\t_TypeOf:     {\"TypeOf\", 1, false, expression},")

	mustWrite(f, src)

	// Patch builtins.go: type-check handler for unsafe.TypeOf.
	f = filepath.Join(dir, "builtins.go")
	src = mustRead(f)

	src = mustReplace(f, src,
		`		x.typ = Typ[Uintptr]

	case _Slice:`,
		`		x.typ = Typ[Uintptr]

	case _TypeOf:
		// unsafe.TypeOf(x T) unsafe.Pointer
		check.assignment(x, nil, "argument to unsafe.TypeOf")
		if x.mode == invalid {
			return
		}
		x.mode = value
		if check.recordTypes() {
			check.recordBuiltinType(call.Fun, makeSig(Typ[UnsafePointer], x.typ))
		}
		x.typ = Typ[UnsafePointer]

	case _Slice:`)

	mustWrite(f, src)
}

func patchRemovePredeclaredTypes(dir string) {
	// int, uint, complex64, complex128 are not predeclared in Moxie: they
	// resolve as undefined identifiers (a user may define their own). uintptr
	// is kept - it is the pointer-sized integer for unsafe.Pointer arithmetic.
	f := filepath.Join(dir, "universe.go")
	src := mustRead(f)
	src = mustReplace(f, src,
		"func defPredeclaredTypes() {\n\tfor _, t := range Typ {\n\t\tdef(NewTypeName(nopos, nil, t.name, t))\n\t}",
		"func defPredeclaredTypes() {\n\tfor _, t := range Typ {\n\t\tswitch t.name {\n\t\tcase \"int\", \"uint\", \"complex64\", \"complex128\":\n\t\t\tcontinue // Moxie: not predeclared - undefined\n\t\t}\n\t\tdef(NewTypeName(nopos, nil, t.name, t))\n\t}")

	// Removed builtins (make/new renamed, append/complex/real/imag dropped)
	// leave zero-value slots in predeclaredFuncs; skip empty names.
	src = mustReplace(f, src,
		"func defPredeclaredFuncs() {\n\tfor i := range predeclaredFuncs {\n\t\tid := builtinId(i)\n\t\tif id == _Assert || id == _Trace {\n\t\t\tcontinue // only define these in testing environment\n\t\t}\n\t\tdef(newBuiltin(id))\n\t}\n}",
		"func defPredeclaredFuncs() {\n\tfor i := range predeclaredFuncs {\n\t\tid := builtinId(i)\n\t\tif id == _Assert || id == _Trace {\n\t\t\tcontinue // only define these in testing environment\n\t\t}\n\t\tif predeclaredFuncs[i].name == \"\" {\n\t\t\tcontinue // Moxie: removed builtin\n\t\t}\n\t\tdef(newBuiltin(id))\n\t}\n}")

	// any (empty interface) is not predeclared in Moxie. The alias objects
	// stay defined (go/types internals reference them for formatting) but are
	// not inserted into the Universe scope, so "any" resolves as undefined.
	src = mustReplaceAlt(f, src,
		[]string{
			"\tuniverseAny = Universe.Lookup(\"any\")\n\tuniverseComparable = Universe.Lookup(\"comparable\")",
			"\t\tuniverseAnyAlias.setColor(black)\n\t\t_ = NewAlias(universeAnyAlias, universeAnyNoAlias.Type().Underlying()) // Link TypeName and Alias\n\t\tdef(universeAnyAlias)",
		},
		[]string{
			"\tuniverseComparable = Universe.Lookup(\"comparable\")\n" +
				"\t// Moxie: any is not predeclared - undefined. The universe entry is removed\n" +
				"\t// rather than left alias-linked, so a program naming it gets the same error as\n" +
				"\t// any other undefined name.\n" +
				"\tdelete(Universe.elems, \"any\")\n" +
				"\tuniverseAny = nil",
			"\t\tuniverseAnyAlias.setColor(black)\n\t\t_ = NewAlias(universeAnyAlias, universeAnyNoAlias.Type().Underlying()) // Link TypeName and Alias\n\t\t// Moxie: any is not predeclared - undefined",
		})
	mustWrite(f, src)
}

// patchChannelOwnershipTypes adds Moxie's declared channel ownership types to
// the go/types universe: Sender[T] (chan<- T), Receiver[T] (<-chan T) and
// Edge[In, Out] (the complementary pair). They are BUILTIN generics because a
// user generic parameter must carry a concrete non-empty constraint, and
// Edge's parameters must accept any element type; the exemption therefore
// belongs to the declaration, in the universe, not to a special case at every
// use site. The empty interface is used only as the internal constraint (the
// type set of all types); Moxie's source-level ban on interface{} is about
// user declarations, and it is why these cannot be written in builtin.mx.
func patchChannelOwnershipTypes(dir string) {
	f := filepath.Join(dir, "universe.go")
	src := mustRead(f)

	// Install after the basic-alias loop, still inside defPredeclaredTypes:
	// the function continues with the `any` alias handling, so the end of the
	// Typ loop is not the end of the function.
	src = mustReplace(f, src,
		"\tfor _, t := range basicAliases {\n\t\tdef(NewTypeName(nopos, nil, t.name, t))\n\t}",
		"\tfor _, t := range basicAliases {\n\t\tdef(NewTypeName(nopos, nil, t.name, t))\n\t}\n\tdefChannelOwnershipTypes()")

	src = src + `
// defChannelOwnershipTypes installs Sender, Receiver and Edge (Moxie: the
// declared channel ownership types of docs/memory-model.md, D19). The empty
// interface is the internal constraint (all types); it is never named by user
// code, which cannot spell it.
func defChannelOwnershipTypes() {
	con := &emptyInterface

	// NewTypeName with a nil type is WHITE (colorFor(nil)); the universe's own
	// names are black. Set the colour explicitly and leave the type nil so
	// NewNamed installs the named type on the object (it only does so when the
	// object has no type yet).
	tpS := NewTypeParam(NewTypeName(nopos, nil, "T", nil), con)
	senderTN := NewTypeName(nopos, nil, "Sender", nil)
	senderTN.setColor(black)
	sender := NewNamed(senderTN, NewChan(SendOnly, tpS), nil)
	sender.SetTypeParams([]*TypeParam{tpS})
	// def() sends an EXPORTED name to the unsafe package scope, and these
	// three are exported names that must be predeclared, so insert directly.
	Universe.Insert(senderTN)

	tpR := NewTypeParam(NewTypeName(nopos, nil, "T", nil), con)
	receiverTN := NewTypeName(nopos, nil, "Receiver", nil)
	receiverTN.setColor(black)
	receiver := NewNamed(receiverTN, NewChan(RecvOnly, tpR), nil)
	receiver.SetTypeParams([]*TypeParam{tpR})
	Universe.Insert(receiverTN)

	in := NewTypeParam(NewTypeName(nopos, nil, "In", nil), con)
	out := NewTypeParam(NewTypeName(nopos, nil, "Out", nil), con)
	recvIn, err := Instantiate(nil, receiver, []Type{in}, false)
	if err != nil {
		panic(err)
	}
	sendOut, err := Instantiate(nil, sender, []Type{out}, false)
	if err != nil {
		panic(err)
	}
	// The third word is the pair record address, typed uintptr so the argument
	// codec copies it verbatim rather than following it.
	fields := []*Var{
		NewField(nopos, nil, "Recv", recvIn, false),
		NewField(nopos, nil, "Send", sendOut, false),
		NewField(nopos, nil, "pair", Typ[Uintptr], false),
	}
	edgeTN := NewTypeName(nopos, nil, "Edge", nil)
	edgeTN.setColor(black)
	edge := NewNamed(edgeTN, NewStruct(fields, []string{"", "", ""}), nil)
	edge.SetTypeParams([]*TypeParam{in, out})
	Universe.Insert(edgeTN)
}
`
	mustWrite(f, src)
}

func patchErrorString(dir string) {
	f := filepath.Join(dir, "universe.go")
	src := mustRead(f)

	// Add String() method to the error interface alongside Error().
	// Moxie stdlib calls err.String() everywhere; error must satisfy stringer.
	src = mustReplace(f, src,
		"\t\t// interface{ Error() string }\n\t\tityp := &Interface{methods: []*Func{err}, complete: true}",
		"\t\t// Moxie: error also has String() so it satisfies stringer.\n\t\tstrFn := NewFunc(nopos, nil, \"String\", sig)\n\n\t\t// interface{ Error() string; String() string }\n\t\tityp := &Interface{methods: []*Func{err, strFn}, complete: true}")

	mustWrite(f, src)
}

func patchPanicRecoverString(dir string) {
	// Moxie: panic takes a string, recover returns a string. The empty
	// interface is elided, so these builtins no longer box/unbox to
	// interface{}. Callers pass a string (or an error's .Error()/.String()).
	f := filepath.Join(dir, "builtins.go")
	src := mustRead(f)

	src = mustReplace(f, src,
		"\t\tcheck.assignment(x, &emptyInterface, \"argument to panic\")",
		"\t\tcheck.assignment(x, Typ[String], \"argument to panic\")")

	src = mustReplace(f, src,
		"\tcase _Recover:\n\t\t// recover() interface{}\n\t\tx.mode = value\n\t\tx.typ = &emptyInterface",
		"\tcase _Recover:\n\t\t// recover() string\n\t\tx.mode = value\n\t\tx.typ = Typ[String]")

	mustWrite(f, src)
}

// patchTextCap lets cap() take text. In Moxie a string is a []byte, so its
// capacity is its length and cap(s) is as well defined as len(s); Go rejects the
// argument outright, and the check ran before any lowering could rewrite it.
func patchTextCap(dir string) {
	f := filepath.Join(dir, "builtins.go")
	src := mustRead(f)
	// The concrete case and the type-parameter predicate both gate on id == _Len.
	src = mustReplace(f, src,
		"\t\tcase *Basic:\n\t\t\tif isString(t) && id == _Len {",
		"\t\tcase *Basic:\n\t\t\tif isString(t) {")
	src = mustReplace(f, src,
		"\t\t\t\tcase *Basic:\n\t\t\t\t\tif isString(t) && id == _Len {",
		"\t\t\t\tcase *Basic:\n\t\t\t\t\tif isString(t) {")
	mustWrite(f, src)
}

func patchArrayCapNegative(dir string) {
	// Moxie: an array's capacity is NEGATIVE. The negative value is the sentinel
	// that says the extent cannot change (mxutil's capFixed), so a growth guard
	// answers "no room" instead of allocating, and cap(arr[:]) is the same
	// storage with the sign flipped - a slice of an array stays
	// length-changeable. len() keeps the type's length: only cap carries the
	// sentinel. See W7 in the release notes.
	//
	// This has to happen here rather than in the compiler: Go makes
	// cap(anArrayVar) a CONSTANT, so go/types folds it and no lowering pass ever
	// sees a cap expression to rewrite (measured: patching the vendored go/ssa
	// had no effect for exactly this reason).
	f := filepath.Join(dir, "builtins.go")
	src := mustRead(f)
	src = mustReplace(f, src,
		"\t\t\tif !check.hasCallOrRecv {\n\t\t\t\tmode = constant_\n\t\t\t\tif t.len >= 0 {\n\t\t\t\t\tval = constant.MakeInt64(t.len)\n\t\t\t\t} else {",
		"\t\t\tif !check.hasCallOrRecv {\n\t\t\t\tmode = constant_\n\t\t\t\tif t.len >= 0 {\n\t\t\t\t\tif id == _Cap {\n\t\t\t\t\t\tval = constant.MakeInt64(-t.len)\n\t\t\t\t\t} else {\n\t\t\t\t\t\tval = constant.MakeInt64(t.len)\n\t\t\t\t\t}\n\t\t\t\t} else {")
	mustWrite(f, src)
}

func mustRead(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		fatal("read %s: %v", path, err)
	}
	return string(data)
}

func mustWrite(path string, content string) {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		fatal("write %s: %v", path, err)
	}
}

func mustReplace(file, src, old, new string) string {
	if layout27 {
		// The anchor may already be in the new spelling while the replacement, authored
		// against the old one, still needs converting - a patch that inserts code has an
		// anchor of unchanged text and a body full of operand accesses.
		if strings.Contains(src, old) {
			new = to27(file, new)
		} else if c := to27(file, old); strings.Contains(src, c) {
			old, new = c, to27(file, new)
		}
	}
	if !strings.Contains(src, old) {
		fatal("patch target not found in %s:\n---\n%s\n---", file, old)
	}
	count := strings.Count(src, old)
	if count != 1 {
		fatal("patch target appears %d times in %s (expected 1)", count, file)
	}
	return strings.Replace(src, old, new, 1)
}

func patchScopeHashPrefix(dir string) {
	f := filepath.Join(dir, "scope.go")
	src := mustRead(f)

	// Add stripHash helper before Lookup.
	src = mustReplaceAlt(f, src,
		[]string{
			"func (s *Scope) Lookup(name string) Object { return resolve(name, s.elems[name]) }",
			"func (s *Scope) Lookup(name string) Object {\n\tobj := resolve(name, s.elems[name])",
		},
		[]string{
			"// stripHash removes a leading # from a Moxie export-annotated name.\n// #foo and foo are the same identifier; # is an annotation, not part of the name.\nfunc stripHash(name string) string {\n\tif len(name) > 0 && name[0] == '#' {\n\t\treturn name[1:]\n\t}\n\treturn name\n}\n\nfunc (s *Scope) Lookup(name string) Object { return resolve(stripHash(name), s.elems[name]) }",
			"// stripHash removes a leading # from a Moxie export-annotated name.\n// #foo and foo are the same identifier; # is an annotation, not part of the name.\nfunc stripHash(name string) string {\n\tif len(name) > 0 && name[0] == '#' {\n\t\treturn name[1:]\n\t}\n\treturn name\n}\n\nfunc (s *Scope) Lookup(name string) Object {\n\tname = stripHash(name)\n\tobj := resolve(name, s.elems[name])",
		})

	// Patch insert to strip # from key.
	src = mustReplace(f, src,
		"func (s *Scope) insert(name string, obj Object) {\n\tif s.elems == nil {\n\t\ts.elems = make(map[string]Object)\n\t}\n\ts.elems[name] = obj\n}",
		"func (s *Scope) insert(name string, obj Object) {\n\tname = stripHash(name)\n\tif s.elems == nil {\n\t\ts.elems = make(map[string]Object)\n\t}\n\ts.elems[name] = obj\n}")

	// Patch Insert to strip # from name for lookup.
	src = mustReplace(f, src,
		"func (s *Scope) Insert(obj Object) Object {\n\tname := obj.Name()\n\tif alt := s.Lookup(name); alt != nil {",
		"func (s *Scope) Insert(obj Object) Object {\n\tname := stripHash(obj.Name())\n\tif alt := s.Lookup(name); alt != nil {")

	mustWrite(f, src)
}

func patchExportAccess(dir string) {
	f := filepath.Join(dir, "call.go")
	src := mustRead(f)

	// Moxie: all identifiers are accessible cross-package.
	// Capital/# prefix marks stable API, not access control.
	// Remove the unexported name error so pkg.lowercaseName compiles.
	src = mustReplace(f, src,
		"\t\t\t\tif !exp.Exported() {\n\t\t\t\t\tcheck.errorf(e.Sel, UnexportedName, \"name %s not exported by package %s\", sel, pkg.name)\n\t\t\t\t\t// ok to continue\n\t\t\t\t}",
		"\t\t\t\t// Moxie: all identifiers accessible cross-package.\n\t\t\t\t// Capital/# prefix marks stable API contract, not access control.\n\t\t\t\t_ = exp.Exported()")

	mustWrite(f, src)
}

// patchChanFrameBudget lets `__slicealloc(chan T, depth, bytes)` carry a second
// size argument. Moxie states a spawn channel's frame byte budget next to its
// declared depth, and that budget may be a run-time expression (relay policy
// read from config). Go's make validation allows one size argument for a
// channel and treats two as slice len/cap, which does not apply to a channel.
func patchChanFrameBudget(dir string) {
	f := filepath.Join(dir, "builtins.go")
	src := mustRead(f)

	src = mustReplace(f, src,
		"\t\tvar min int // minimum number of arguments\n\t\tswitch u.(type) {\n\t\tcase *Slice:\n\t\t\tmin = 2\n\t\tcase *Map, *Chan:\n\t\t\tmin = 1\n\t\tdefault:",
		"\t\tvar min int // minimum number of arguments\n\t\tmax := 0  // maximum number of size arguments\n\t\tswitch u.(type) {\n\t\tcase *Slice:\n\t\t\tmin = 2\n\t\t\tmax = 2\n\t\tcase *Map:\n\t\t\tmin = 1\n\t\t\tmax = 1\n\t\tcase *Chan:\n\t\t\tmin = 1\n\t\t\tmax = 2 // depth, then the frame byte budget\n\t\tdefault:")

	src = mustReplace(f, src,
		"\t\tif nargs < min || min+1 < nargs {\n\t\t\tcheck.errorf(call, WrongArgCount, invalidOp+\"%v expects %d or %d arguments; found %d\", call, min, min+1, nargs)\n\t\t\treturn\n\t\t}",
		"\t\tif nargs < min || max+1 < nargs {\n\t\t\tcheck.errorf(call, WrongArgCount, invalidOp+\"%v expects %d to %d arguments; found %d\", call, min, max+1, nargs)\n\t\t\treturn\n\t\t}")

	src = mustReplace(f, src,
		"\t\tif len(sizes) == 2 && sizes[0] > sizes[1] {",
		"\t\tif _, isSlice := u.(*Slice); isSlice && len(sizes) == 2 && sizes[0] > sizes[1] {")

	mustWrite(f, src)
}

// patchShutdownBuiltin adds the __shutdown builtin: the call that names the
// domain's termination channel, which the predeclared word `shutdown` is lowered
// to. It is a zero-argument expression returning chan struct{} - the same handle
// on both sides, so a select arm and a direct receive see the same close.
func patchShutdownBuiltin(dir string) {
	f := filepath.Join(dir, "universe.go")
	src := mustRead(f)

	src = mustReplace(f, src,
		"\t_Resize\n\t_EdgeAlloc\n\n\t// package unsafe",
		"\t_Resize\n\t_EdgeAlloc\n\t_Shutdown\n\n\t// package unsafe")

	src = mustReplace(f, src,
		"\t_Resize:  {\"resize\", 2, false, statement},",
		"\t_Resize:  {\"resize\", 2, false, statement},\n\t_Shutdown:  {\"__shutdown\", 0, false, expression},")

	mustWrite(f, src)

	f = filepath.Join(dir, "builtins.go")
	src = mustRead(f)

	src = mustReplace(f, src,
		"\tcase _Recover:\n\t\t// recover() string",
		`	case _Shutdown:
		// __shutdown() chan struct{}: the domain's termination channel, closed
		// when the process is told to stop. The handle is the runtime's, so
		// every call names the same channel; the element is the empty struct
		// because the close is the whole message.
		if nargs != 0 {
			check.errorf(call, WrongArgCount, invalidOp+"__shutdown takes no arguments")
			return
		}
		x.mode = value
		x.typ = NewChan(SendRecv, NewStruct(nil, nil))
		if check.recordTypes() {
			check.recordBuiltinType(call.Fun, makeSig(x.typ))
		}

	case _Recover:
		// recover() string`)

	mustWrite(f, src)
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "patch-gotypes: "+format+"\n", args...)
	os.Exit(1)
}

// patchPutBuiltin adds the put builtin: push's write half with no growth. It runs
// LAST, after every other builtin patch, because the const block and the
// predeclaredFuncs map get extended by several patches in sequence and each one
// anchors on the text the previous one left behind.
func patchPutBuiltin(dir string) {
	f := filepath.Join(dir, "universe.go")
	src := mustRead(f)

	src = mustReplace(f, src,
		"\t_EdgeAlloc\n\t_Shutdown\n\n\t// package unsafe",
		"\t_EdgeAlloc\n\t_Shutdown\n\t_Put\n\n\t// package unsafe")

	src = mustReplace(f, src,
		"\t_Shutdown:  {\"__shutdown\", 0, false, expression},",
		"\t_Shutdown:  {\"__shutdown\", 0, false, expression},\n\t_Put:  {\"put\", 1, true, statement},")

	mustWrite(f, src)

	f = filepath.Join(dir, "builtins.go")
	src = mustRead(f)
	src = mustReplace(f, src, "\tcase _Push:", "\tcase _Push, _Put:")
	mustWrite(f, src)
}

// mustReplaceAlt replaces the first of several spellings that is present. A patch that
// tracks go/types has to survive the source moving between releases, and a build against a
// different toolchain should patch the same behaviour rather than fail.
func mustReplaceAlt(file, src string, olds, news []string) string {
	for i := range olds {
		if strings.Contains(src, olds[i]) {
			repl := news[i]
			if layout27 && i > 0 {
				repl = to27(file, repl)
			}
			return strings.Replace(src, olds[i], repl, 1)
		}
	}
	fatal("patch target not found in %s (tried %d spellings):\n---\n%s\n---", file, len(olds), olds[0])
	return src
}

// patchRangeIndexType makes a range loop's key an int32.
//
// Moxie has no int or uint - they are not predeclared, so a name typed as one is a type the
// language does not have. go/types gives a slice, array or string range a key of Typ[Int],
// which then fails against every Moxie function taking an int32 (`SetLoggers(i)`), so the key
// is typed int32 here, matching len() and indexing.
func patchRangeIndexType(dir string) {
	f := filepath.Join(dir, "range.go")
	src := mustRead(f)
	src = mustReplace(f, src,
		"\t\tif isString(typ) {\n\t\t\treturn Typ[Int], universeRune, \"\", true // use 'rune' name",
		"\t\tif isString(typ) {\n\t\t\treturn Typ[Int32], universeRune, \"\", true // use 'rune' name")
	src = mustReplace(f, src,
		"\tcase *Array:\n\t\treturn Typ[Int], typ.elem, \"\", true",
		"\tcase *Array:\n\t\treturn Typ[Int32], typ.elem, \"\", true")
	src = mustReplace(f, src,
		"\tcase *Slice:\n\t\treturn Typ[Int], typ.elem, \"\", true",
		"\tcase *Slice:\n\t\treturn Typ[Int32], typ.elem, \"\", true")
	mustWrite(f, src)
}

// patchNamedTypeAssignability makes a value assignable to a named type with the same
// underlying type.
//
// Moxie has no int and no implicit widening, so a name over a builtin type is a name for a
// width, not a new kind of value: `Level = level` where Level is LogLevel and level is int32
// is the same 32-bit integer, and a range key (int32) passed to a LogLevel parameter is the
// same key. Go keeps the types distinct and demands a conversion; Moxie's types carry no
// extra invariant, so the conversion would be noise.
func patchNamedTypeAssignability(dir string) {
	f := filepath.Join(dir, "operand.go")
	src := mustRead(f)
	src = mustReplace(f, src,
		"\t// x's type is identical to T\n"+
			"\tif Identical(V, T) {\n"+
			"\t\treturn true, 0\n"+
			"\t}",
		"\t// x's type is identical to T\n"+
			"\tif Identical(V, T) {\n"+
			"\t\treturn true, 0\n"+
			"\t}\n"+
			"\n"+
			"\t// Moxie: a named type over a builtin is transparent for assignment.\n"+
			"\tif _, okV := under(V).(*Basic); okV {\n"+
			"\t\tif _, okT := under(T).(*Basic); okT && Identical(under(V), under(T)) {\n"+
			"\t\t\treturn true, 0\n"+
			"\t\t}\n"+
			"\t}")
	mustWrite(f, src)
}

// layout27 is true when the sources are the post-go1.26 layout: the operand's storage is
// typ_/mode_ behind accessor methods, and under() no longer exists. The 62 patches are
// written in the older spelling, so each anchor and each replacement is converted on the
// way in - the file itself is never rewritten, because a whole-file pass cannot tell an
// assignment from a comparison and corrupted both.
var layout27 bool

var (
	// Assignments: the storage is renamed, so the left side becomes typ_/mode_. The
	// character after "=" is part of the match so a comparison (==) is never rewritten.
	mxAssign27 = regexp.MustCompile(`(?:\bx|\by|\ba|args\[[^\]]+\])\.(?:typ|mode) =[^=]`)
	mxAccess27 = regexp.MustCompile(`((?:\bx|\by|\ba|args\[[^\]]+\])\.(?:typ|mode))\b`)
	mxUnder27  = regexp.MustCompile(`under\((\w+(?:\[[^\]]*\])?)\)`)
	mxSetColor27 = regexp.MustCompile(`(^|\n)[ \t]*\w+\.setColor\(black\)`)
)

// to27 converts patch text from the go1.25 spelling to the go1.26 one.
//
// Existing calls are hidden behind a marker while the pass runs, and the accessor rule ends
// with a word boundary so `typ_` is not treated as `typ`: both were how an earlier attempt
// produced `x.typ_()` and `x.typ()()`.
func to27(file, text string) string {
	if !layout27 || skipConvert(file) {
		return text
	}
	text = strings.ReplaceAll(text, ".typ()", ".mxTypCall")
	text = strings.ReplaceAll(text, ".mode()", ".mxModeCall")
	text = mxAssign27.ReplaceAllStringFunc(text, func(m string) string {
		return strings.Replace(m, " =", "_ =", 1)
	})
	text = mxAccess27.ReplaceAllString(text, "${1}()")
	text = mxUnder27.ReplaceAllString(text, "${1}.Underlying()")
	text = strings.ReplaceAll(text, ".mxTypCall", ".typ()")
	text = strings.ReplaceAll(text, ".mxModeCall", ".mode()")
	// TypeName lost setColor in go1.26; the calls we append are colouring for go/types'
	// own tests and mean nothing to Moxie.
	text = mxSetColor27.ReplaceAllString(text, "$1")
	return text
}

// skipConvert names files where `x` is not an operand, so the accessor rewrite would corrupt
// them: typeterm and typetext hold a struct with a `typ Type` field called x.
func skipConvert(file string) bool {
	switch filepath.Base(file) {
	case "typeterm.go", "typetext.go":
		return true
	}
	return false
}

// usesAccessors reports whether the copied package is the newer layout.
func usesAccessors(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		if strings.Contains(mustRead(filepath.Join(dir, e.Name())), "func (x *operand) typ() Type") {
			return true
		}
	}
	return false
}

// stripRemovedAPI removes calls the patches add that a newer go/types no longer has.
//
// `setColor` on a TypeName and the `black` colour constant were part of go/types' own debug
// colouring; go1.26 dropped them. The ownership types the patch adds do not need colouring,
// so the calls are removed rather than guarded.
func stripRemovedAPI(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	re := regexp.MustCompile(`(?m)^[ \t]*\w+\.setColor\(black\)\n`)
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		src := mustRead(path)
		if out := re.ReplaceAllString(src, ""); out != src {
			mustWrite(path, out)
		}
	}
}

// writeUnderShim gives the patched package back the `under` helper the patches are written
// against: go1.26 removed it in favour of Type.Underlying. Skipped when the target still
// defines under.
func writeUnderShim(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		if strings.Contains(mustRead(filepath.Join(dir, e.Name())), "func under(") {
			return
		}
	}
	shim := "package types\n\n// under is the pre-1.26 spelling of Type.Underlying.\nfunc under(t Type) Type {\n\tif t == nil {\n\t\treturn Typ[Invalid]\n\t}\n\treturn t.Underlying()\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "moxie_under.go"), []byte(shim), 0o644); err != nil {
		fatal("write shim: %v", err)
	}
}

// patchCompositeStringerAssignable makes a slice, array or map assignable to fmt.Stringer.
//
// Moxie's rule is that every type has a String, so a composite can be printed. The generated
// Go cannot express a method on a slice or a map and there is no reflection to walk one at run
// time, so the backend renders it; this is what lets the source pass fmt an unlabeled
// composite in the first place.
func patchCompositeStringerAssignable(dir string) {
	f := filepath.Join(dir, "operand.go")
	src := mustRead(f)
	src = mustReplace(f, src,
		"\t// Moxie: a named type over a builtin is transparent for assignment.\n"+
			"\tif _, okV := under(V).(*Basic); okV {\n"+
			"\t\tif _, okT := under(T).(*Basic); okT && Identical(under(V), under(T)) {\n"+
			"\t\t\treturn true, 0\n"+
			"\t\t}\n"+
			"\t}",
		"\t// Moxie: a named type over a builtin is transparent for assignment.\n"+
			"\tif _, okV := under(V).(*Basic); okV {\n"+
			"\t\tif _, okT := under(T).(*Basic); okT && Identical(under(V), under(T)) {\n"+
			"\t\t\treturn true, 0\n"+
			"\t\t}\n"+
			"\t}\n"+
			"\n"+
			"\t// Moxie: every type has a String, so a composite is assignable to fmt.Stringer.\n"+
			"\tif mn, ok := T.(*Named); ok {\n"+
			"\t\tif mo := mn.Obj(); mo != nil && mo.Pkg() != nil && mo.Pkg().Path() == \"fmt\" && mo.Name() == \"Stringer\" {\n"+
			"\t\t\tswitch under(V).(type) {\n"+
			"\t\t\tcase *Slice, *Array, *Map:\n"+
			"\t\t\t\treturn true, 0\n"+
			"\t\t\t}\n"+
			"\t\t}\n"+
			"\t}")
	mustWrite(f, src)
}

// patchStringCompositeLit makes a string type a valid composite literal type.
//
// A string is a []byte in Moxie, so string{b[i]} builds a one-byte slice and is not the error
// Go reports ("invalid composite literal type string"). Only the type the literal is CHECKED
// against is replaced - the recorded type stays what was written, so a named string type keeps
// its name.
func patchStringCompositeLit(dir string) {
	f := filepath.Join(dir, "literals.go")
	src := mustRead(f)
	src = mustReplace(f, src,
		"\tswitch u, _ := commonUnder(base, nil); utyp := u.(type) {",
		"\tif isString(base) {\n"+
			"\t\t// Moxie: string is []byte, so a composite literal of a string type\n"+
			"\t\t// builds a byte slice.\n"+
			"\t\tbase = NewSlice(universeByte)\n"+
			"\t}\n"+
			"\tswitch u, _ := commonUnder(base, nil); utyp := u.(type) {")
	mustWrite(f, src)
}

// patchMakeString makes `string{:n}` allocate bytes.
//
// A string is a []byte in Moxie, so the allocation form that replaces make must accept it for the
// same reason the composite literal does. go/types sees a basic type where it wants a slice and
// answers "cannot make string: type must be slice, map, or channel". The type is replaced for the
// check only, so what was written stays what the expression is recorded as.
func patchMakeString(dir string) {
	f := filepath.Join(dir, "builtins.go")
	src := mustRead(f)
	src = mustReplace(f, src,
		"\t\targ0 := argList[0]\n"+
			"\t\tT := check.varType(arg0)\n"+
			"\t\tif !isValid(T) {\n"+
			"\t\t\treturn\n"+
			"\t\t}\n"+
			"\n"+
			"\t\tu, err := commonUnder(T, func(_, u Type) *typeError {",
		"\t\targ0 := argList[0]\n"+
			"\t\tT := check.varType(arg0)\n"+
			"\t\tif !isValid(T) {\n"+
			"\t\t\treturn\n"+
			"\t\t}\n"+
			"\t\t// Moxie: a string is a []byte, so `string{:n}` allocates bytes exactly as\n"+
			"\t\t// `[]byte{:n}` does. Replaced for the check only, so the expression keeps the\n"+
			"\t\t// type that was written.\n"+
			"\t\tif isString(T) {\n"+
			"\t\t\tT = NewSlice(universeByte)\n"+
			"\t\t}\n"+
			"\n"+
			"\t\tu, err := commonUnder(T, func(_, u Type) *typeError {")
	mustWrite(f, src)
}

// patchStringIndexMutable makes an element of a string assignable.
//
// A string is a mutable []byte, so `s[i] = c` is a write to memory the program owns, exactly as
// `b[i] = c` on a slice is. go/types types a string index as a value - the language it knows has
// immutable strings - and the assignment is then rejected with "cannot assign to dst[w] (neither
// addressable nor a map index expression)". The mode is variable here, as a slice's already is.
func patchStringIndexMutable(dir string) {
	f := filepath.Join(dir, "index.go")
	src := mustRead(f)
	src = mustReplace(f, src,
		"\t\t\t// an indexed string always yields a byte value\n"+
			"\t\t\t// (not a constant) even if the string and the\n"+
			"\t\t\t// index are constant\n"+
			"\t\t\tx.mode_ = value",
		"\t\t\t// an indexed string always yields a byte value\n"+
			"\t\t\t// (not a constant) even if the string and the\n"+
			"\t\t\t// index are constant\n"+
			"\t\t\t// Moxie: a string is a mutable []byte, so the element is a variable and\n"+
			"\t\t\t// `s[i] = c` assigns into it, the same way `b[i] = c` does on a slice.\n"+
			"\t\t\tx.mode_ = variable")
	mustWrite(f, src)
}

// patchShortVarDeclPos gives a redeclaration error the position of its first name.
//
// The loader rewrites statements, so the statement it hands the checker can carry no position
// while the names in it still do; the diagnostic then printed as "-: no new variables on left
// side of :=" and the editor had nothing to underline. The name's own position is where the
// reader looks anyway.
func patchShortVarDeclPos(dir string) {
	f := filepath.Join(dir, "assignments.go")
	src := mustRead(f)
	src = mustReplace(f, src,
		"\tif len(newVars) == 0 && !hasErr {\n"+
			"\t\tcheck.softErrorf(pos, NoNewVar, \"no new variables on left side of :=\")\n"+
			"\t\treturn\n"+
			"\t}",
		"\tif len(newVars) == 0 && !hasErr {\n"+
			"\t\t// Moxie: every name on the left is reported, at its own position, so an editor\n"+
			"\t\t// can mark each one. Go reports the statement once, which leaves the reader\n"+
			"\t\t// working out which names it meant.\n"+
			"\t\treported := false\n"+
			"\t\tfor _, e := range lhs {\n"+
			"\t\t\tif id, ok := e.(*ast.Ident); ok && id.Name != \"_\" {\n"+
			"\t\t\t\tcheck.softErrorf(id, NoNewVar, \"%s already declared; use = to assign\", id.Name)\n"+
			"\t\t\t\treported = true\n"+
			"\t\t\t}\n"+
			"\t\t}\n"+
			"\t\tif !reported {\n"+
			"\t\t\tat := pos\n"+
			"\t\t\tif !at.Pos().IsValid() && len(lhs) > 0 {\n"+
			"\t\t\t\tat = lhs[0]\n"+
			"\t\t\t}\n"+
			"\t\t\tcheck.softErrorf(at, NoNewVar, \"no new variables on left side of :=\")\n"+
			"\t\t}\n"+
			"\t\treturn\n"+
			"\t}")
	mustWrite(f, src)
}
