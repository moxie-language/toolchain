package mxtogo

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"sync"
)

// shimSliceParams maps a moxierun function name to the parameter positions that
// are slices in the emitted Go. The emitter synthesises calls to these
// functions (push lowers to PushText, `<` on text to BytesLess, `|` to ConcatN)
// and a synthesised selector carries no type information, so the ABI has to be
// read from the declarations the program links against.
var (
	shimABIOnce sync.Once
	shimABI     map[string][]string
)

func shimABIOf(name string) ([]string, bool) {
	shimABIOnce.Do(func() {
		shimABI = map[string][]string{}
		sources := [][]byte{
			runtimeSource, runtimeIOHost, runtimeIOWasm, runtimeCodec,
			runtimeSpawnProcess, runtimeEntryWasm, runtimeDomain, runtimeGCHost,
			runtimeSpawnStd, runtimeSpawnWasm, runtimeShim,
		}
		for _, src := range sources {
			f, err := parser.ParseFile(token.NewFileSet(), "moxierun.go", src, 0)
			if err != nil {
				continue
			}
			for _, decl := range f.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || fd.Recv != nil || fd.Type.TypeParams != nil && len(fd.Type.TypeParams.List) > 0 {
					continue
				}
				var marks []string
				for _, p := range fd.Type.Params.List {
					mark := ""
					switch t := p.Type.(type) {
					case *ast.StarExpr:
						// The shim takes a pointer to the slice: that IS the
						// reference convention this table describes.
						if at, ok := t.X.(*ast.ArrayType); ok && at.Len == nil {
							mark = types.ExprString(at)
						}
					}
					n := len(p.Names)
					if n == 0 {
						n = 1
					}
					for i := 0; i < n; i++ {
						marks = append(marks, mark)
					}
				}
				shimABI[fd.Name.Name] = marks
			}
		}
	})
	m, ok := shimABI[name]
	return m, ok
}
