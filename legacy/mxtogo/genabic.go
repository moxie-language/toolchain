package mxtogo

import (
	"go/ast"
	"go/types"
)

// valueOnlyParams is the whole-program answer to whether a generic function's
// parameter can be a reference parameter.
//
// A slice parameter is the caller's header, so the call site passes its address.
// A generic function's own type parameter can also be a slice - `S ~[]E` - and a
// caller that hands such a value to a `[]E` parameter would have to pass `*S`,
// which Go cannot convert to `*[]E`. The ABI is one per function, so a single
// such call anywhere in the program forces that parameter onto the value
// convention for every call. That is what this map records, keyed by callee and
// parameter index, computed once before any file is rewritten so the declaration
// and every call site read the same answer.
var valueOnlyParams = map[*types.Func]map[int]bool{}

// valueOnlySliceParams reports, per function and parameter index, whether a call
// in the program hands that parameter a type parameter.
func valueOnlySliceParams(progs []*Program, emitted map[string]bool) (out map[*types.Func]map[int]bool) {
	out = map[*types.Func]map[int]bool{}
	for _, prog := range progs {
		for _, pkg := range prog.Packages() {
			if !emitted[pkg.ImportPath] {
				continue
			}
			info := pkg.TypeInfo()
			if info == nil {
				continue
			}
			for _, file := range pkg.Files {
				ast.Inspect(file, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					fn := calleeFunc(info, call)
					if fn == nil {
						return true
					}
					sig := sigOf(fn.Type())
					if sig == nil || sig.TypeParams().Len() == 0 {
						return true
					}
					for i, a := range call.Args {
						if i >= sig.Params().Len() {
							break
						}
						if sig.Variadic() && i >= sig.Params().Len()-1 {
							break
						}
						if _, isParam := info.TypeOf(a).(*types.TypeParam); !isParam {
							continue
						}
						m := out[fn]
						if m == nil {
							m = map[int]bool{}
							out[fn] = m
						}
						m[i] = true
					}
					return true
				})
			}
		}
	}
	return out
}

// valueOnlyParam reports whether the program hands parameter i of fn a type
// parameter, which keeps that parameter on the value convention.
func valueOnlyParam(fn *types.Func, i int) bool {
	if fn == nil {
		return false
	}
	return valueOnlyParams[fn][i]
}
