package main

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"

	"moxieout/moxielang.dev/pkg/syntax"
	"moxieout/moxielang.dev/pkg/types"
)

func growStrings(out *[][]byte, v []byte) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([][]byte, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growBytes(out *[]byte, v byte) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]byte, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growInstrs(out *[]SSAInstruction, v SSAInstruction) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]SSAInstruction, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growParams(out *[]*SSAParameter, v *SSAParameter) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*SSAParameter, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growAllocs(out *[]*SSAAlloc, v *SSAAlloc) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*SSAAlloc, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growEmitKVs(out *[]emitKV, v emitKV) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]emitKV, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growI32s(out *[]int32, v int32) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]int32, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growFuncs(out *[]*SSAFunction, v *SSAFunction) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*SSAFunction, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growStrLists(out *[][][]byte, v [][]byte) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([][][]byte, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growBlocks(out *[]*SSABasicBlock, v *SSABasicBlock) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*SSABasicBlock, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growLoopStates(out *[]ssaLoopState, v ssaLoopState) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]ssaLoopState, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growFreeVars(out *[]*SSAFreeVar, v *SSAFreeVar) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*SSAFreeVar, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growValues(out *[]SSAValue, v SSAValue) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]SSAValue, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growTypes(out *[]types.Type, v types.Type) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]types.Type, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growObjects(out *[]types.Object, v types.Object) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]types.Object, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growI64s(out *[]int64, v int64) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]int64, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growPkgs(out *[]*SSAPackage, v *SSAPackage) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*SSAPackage, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growFuncDecls(out *[]*syntax.FuncDecl, v *syntax.FuncDecl) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*syntax.FuncDecl, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growScopes(out *[]*types.Scope, v *types.Scope) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*types.Scope, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growEmbedInfos(out *[]*embedInfo, v *embedInfo) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*embedInfo, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growLinkDataInfos(out *[]*linkDataInfo, v *linkDataInfo) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*linkDataInfo, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growArenas(out *[]*runtime.Arena, v *runtime.Arena) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*runtime.Arena, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growPtrSlices(out *[][]unsafe.Pointer, v []unsafe.Pointer) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([][]unsafe.Pointer, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growImplLists(out *[][]ifaceImpl, v []ifaceImpl) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([][]ifaceImpl, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growTypeFacts(out *[]*TypeFact, v *TypeFact) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*TypeFact, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growStrSets(out *[]strSetGrow, v strSetGrow) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]strSetGrow, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growU8s(out *[]uint8, v uint8) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]uint8, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growPtrs(out *[]unsafe.Pointer, v unsafe.Pointer) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]unsafe.Pointer, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growStrsTabs(out *[]strsTab, v strsTab) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]strsTab, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growStrIntTabs(out *[]strIntTab, v strIntTab) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]strIntTab, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growTCVars(out *[]*types.TCVar, v *types.TCVar) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*types.TCVar, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growSegImports(out *[]segImport, v segImport) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]segImport, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growIfaceMethods(out *[]*types.IfaceMethod, v *types.IfaceMethod) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*types.IfaceMethod, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growSegScopes(out *[]segScope, v segScope) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]segScope, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growVarDecls(out *[]*syntax.VarDecl, v *syntax.VarDecl) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*syntax.VarDecl, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growIfaceAssigns(out *[]ifaceAssign, v ifaceAssign) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]ifaceAssign, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growSelectStates(out *[]*SSASelectState, v *SSASelectState) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*SSASelectState, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growRoots(out *[]*SSARoot, v *SSARoot) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*SSARoot, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growDispProviders(out *[]dispProvider, v dispProvider) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]dispProvider, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growManifestEntries(out *[]manifestEntry, v manifestEntry) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]manifestEntry, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growPkgInfos(out *[]*pkgInfo, v *pkgInfo) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*pkgInfo, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growPhiTruncs(out *[]phiTrunc, v phiTrunc) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]phiTrunc, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growSSACalls(out *[]*SSACall, v *SSACall) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*SSACall, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growAllocLists(out *[][]*SSAAlloc, v []*SSAAlloc) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([][]*SSAAlloc, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growSignatures(out *[]*types.Signature, v *types.Signature) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*types.Signature, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growTCPackages(out *[]*types.TCPackage, v *types.TCPackage) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*types.TCPackage, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growWasmSpawnTargets(out *[]*wasmSpawnTarget, v *wasmSpawnTarget) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*wasmSpawnTarget, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growTypeParams(out *[]*types.TypeParam, v *types.TypeParam) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*types.TypeParam, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growFields(out *[]*syntax.Field, v *syntax.Field) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*syntax.Field, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growNames(out *[]*syntax.Name, v *syntax.Name) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*syntax.Name, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growStrPairs(out *[]strPair, v strPair) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]strPair, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growImpls(out *[]ifaceImpl, v ifaceImpl) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]ifaceImpl, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growSrcSpans(out *[]srcSpan, v srcSpan) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]srcSpan, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growMethods(out *[]*types.IfaceMethod, v *types.IfaceMethod) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]*types.IfaceMethod, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growMembers(out *[]SSAMember, v SSAMember) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]SSAMember, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growInvokeArgList(out *invokeArgList, v invokeArg) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make(invokeArgList, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growImplList(out *implList, v ifaceImpl) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make(implList, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growNameList(out *nameList, v *syntax.Name) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make(nameList, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growFileSpans(out *[]fileSpan, v fileSpan) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]fileSpan, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growFileImportScopes(out *[]fileImportScope, v fileImportScope) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	if n < int32(cap(s)) {
		s = moxierun.Resize(s, n+1)
		s[n] = v
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < 4 {
		nc = 4
	}
	ns := make([]fileImportScope, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growBytesN(out *[]byte, src []byte) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	m := int32(int32(len(src)))
	_ = m
	if n+m <= int32(cap(s)) {
		s = moxierun.Resize(s, n+m)
		for i := int32(0); i < m; i++ {
			s[n+i] = src[i]
		}
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < n+m {
		nc = n + m
	}
	if nc < 4 {
		nc = 4
	}
	ns := make([]byte, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+m)
	for i := int32(0); i < m; i++ {
		ns[n+i] = src[i]
	}
	*out = ns
}

func growBytesNBuf(out *bytesBuf, src []byte) {
	s := *out
	_ = s
	n := int32(int32(len(s)))
	_ = n
	m := int32(int32(len(src)))
	_ = m
	if n+m <= int32(cap(s)) {
		s = moxierun.Resize(s, n+m)
		for i := int32(0); i < m; i++ {
			s[n+i] = src[i]
		}
		*out = s
		return
	}
	var nc int32 = int32(cap(s)) * 2
	_ = nc
	if nc < n+m {
		nc = n + m
	}
	if nc < 4 {
		nc = 4
	}
	ns := make(bytesBuf, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+m)
	for i := int32(0); i < m; i++ {
		ns[n+i] = src[i]
	}
	*out = ns
}
