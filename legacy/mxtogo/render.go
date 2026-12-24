package mxtogo

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
)

// declaredStringers is the package-wide set of types with a declared String
// method. A String method in one file must suppress the generated one in every
// other file of the package.
func declaredStringers(files []*ast.File) map[string]bool {
	declared := map[string]bool{}
	for _, file := range files {
		for _, name := range fileStringers(file) {
			declared[name] = true
		}
	}
	return declared
}

func fileStringers(file *ast.File) []string {
	var out []string
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv == nil || len(fd.Recv.List) != 1 || fd.Name.Name != "String" {
			continue
		}
		if fd.Doc != nil && len(fd.Doc.List) > 0 && fd.Doc.List[0].Text == "//mxtogo:generated stringer" {
			continue
		}
		if name := receiverBase(fd.Recv.List[0].Type); name != "" {
			out = append(out, name)
		}
	}
	return out
}

// addStringers gives every struct and named func type without a declared
// String method the builtin renderer. A declared method always wins.
func addStringers(file *ast.File, declared map[string]bool) {
	var add []ast.Decl
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts := spec.(*ast.TypeSpec)
			if ts.TypeParams != nil || declared[ts.Name.Name] {
				continue
			}
			switch t := ts.Type.(type) {
			case *ast.StructType:
				add = append(add, stringerMethod(ts.Name.Name, &ast.CallExpr{
					Fun:  &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("Render")},
					Args: []ast.Expr{ast.NewIdent("v")},
				}))
			case *ast.FuncType:
				text := "func" + strings.ReplaceAll(exprString(t), "[]byte", "string")[4:]
				add = append(add, stringerMethod(ts.Name.Name, &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(text)}))
			}
		}
	}
	file.Decls = append(file.Decls, add...)
}

func receiverBase(e ast.Expr) string {
	switch v := e.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.StarExpr:
		return receiverBase(v.X)
	case *ast.IndexExpr:
		return receiverBase(v.X)
	case *ast.IndexListExpr:
		return receiverBase(v.X)
	}
	return ""
}

func stringerMethod(name string, ret ast.Expr) *ast.FuncDecl {
	return &ast.FuncDecl{
		Doc: &ast.CommentGroup{List: []*ast.Comment{{Text: "//mxtogo:generated stringer"}}},
		Recv: &ast.FieldList{List: []*ast.Field{{
			Names: []*ast.Ident{ast.NewIdent("v")},
			Type:  ast.NewIdent(name),
		}}},
		Name: ast.NewIdent("String"),
		Type: &ast.FuncType{
			Params:  &ast.FieldList{},
			Results: &ast.FieldList{List: []*ast.Field{{Type: ast.NewIdent("string")}}},
		},
		Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ReturnStmt{Results: []ast.Expr{ret}}}},
	}
}
