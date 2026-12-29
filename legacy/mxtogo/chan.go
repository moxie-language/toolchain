package mxtogo

// Channel lowering for domain-isolated targets. The host backend keeps Go
// channels; every other backend uses moxierun.Chan, whose sends route through
// the domain transport and whose receives are fed by the frame pump.

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

func chanTypeOf(t types.Type) (types.Type, bool) {
	if t == nil {
		return nil, false
	}
	c, ok := t.Underlying().(*types.Chan)
	if !ok {
		return nil, false
	}
	return c.Elem(), true
}

func (e *emitter) chanSel(name string) ast.Expr {
	return &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent(name)}
}

func chanWrap(t ast.Expr) ast.Expr {
	return &ast.StarExpr{X: &ast.IndexExpr{X: &ast.SelectorExpr{X: ast.NewIdent("moxierun"), Sel: ast.NewIdent("Chan")}, Index: t}}
}

func (e *emitter) rewriteChanOps(file *ast.File) {
	e.rewriteChanTree(file)
}

func (e *emitter) rewriteChanTree(root ast.Node) {
	seq := 0
	astutil.Apply(root, func(c *astutil.Cursor) bool {
		switch n := c.Node().(type) {
		case *ast.SelectStmt:
			for _, st := range n.Body.List {
				if cl, ok := st.(*ast.CommClause); ok {
					e.rewriteChanTree(&ast.BlockStmt{List: cl.Body})
				}
			}
			return false
		case *ast.RangeStmt:
			_, ok := chanTypeOf(e.info.TypeOf(n.X))
			if !ok {
				return true
			}
			seq++
			e.rewriteChanTree(n.Body)
			c.Replace(e.chanRange(n, seq))
			return false
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok && (id.Name == "make" || id.Name == "__ptralloc" || id.Name == "__slicealloc") && len(n.Args) >= 1 {
				if ct, ok := n.Args[0].(*ast.ChanType); ok {
					arg := ast.Expr(&ast.BasicLit{Kind: token.INT, Value: "1"})
					if len(n.Args) > 1 {
						arg = n.Args[1]
					}
					c.Replace(&ast.CallExpr{
						Fun:  &ast.IndexExpr{X: e.chanSel("NewChan"), Index: ct.Value},
						Args: []ast.Expr{arg},
					})
					return false
				}
			}
		case *ast.SendStmt:
			c.Replace(&ast.ExprStmt{X: &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: n.Chan, Sel: ast.NewIdent("Send")},
				Args: []ast.Expr{n.Value},
			}})
			return false
		case *ast.AssignStmt:
			if len(n.Rhs) == 1 && len(n.Lhs) == 2 {
				if u, ok := n.Rhs[0].(*ast.UnaryExpr); ok && u.Op == token.ARROW {
					n.Rhs[0] = &ast.CallExpr{Fun: &ast.SelectorExpr{X: u.X, Sel: ast.NewIdent("RecvOK")}}
					return false
				}
			}
		case *ast.UnaryExpr:
			if n.Op == token.ARROW {
				c.Replace(&ast.CallExpr{Fun: &ast.SelectorExpr{X: n.X, Sel: ast.NewIdent("Recv")}})
				return false
			}
		}
		return true
	}, func(c *astutil.Cursor) bool {
		switch n := c.Node().(type) {
		case *ast.ChanType:
			c.Replace(chanWrap(n.Value))
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok {
				switch id.Name {
				case "close":
					if len(n.Args) == 1 {
						c.Replace(&ast.CallExpr{
							Fun: &ast.SelectorExpr{X: n.Args[0], Sel: ast.NewIdent("Close")},
						})
					}
				case "len", "cap":
					if len(n.Args) == 1 {
						if _, ok := chanTypeOf(e.info.TypeOf(n.Args[0])); ok {
							method := "Len"
							if id.Name == "cap" {
								method = "Cap"
							}
							c.Replace(&ast.CallExpr{
								Fun:  ast.NewIdent("int32"),
								Args: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: n.Args[0], Sel: ast.NewIdent(method)}}},
							})
						}
					}
				}
			}
		}
		return true
	})
}

// chanSelect lowers a Moxie select to ordered polling. Source order is the
// priority order; a blocking select yields between passes.
func (e *emitter) chanSelect(n *ast.SelectStmt, seq int) ast.Stmt {
	label := fmt.Sprintf("__moxie_select_%d", seq)
	body := &ast.BlockStmt{}
	hasDefault := false
	for _, stmt := range n.Body.List {
		cl, ok := stmt.(*ast.CommClause)
		if !ok {
			continue
		}
		if cl.Comm == nil {
			hasDefault = true
			continue
		}
		var cond ast.Expr
		var init ast.Stmt
		var pre []ast.Stmt
		switch comm := cl.Comm.(type) {
		case *ast.SendStmt:
			cond = &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: comm.Chan, Sel: ast.NewIdent("TrySend")},
				Args: []ast.Expr{comm.Value},
			}
		case *ast.ExprStmt:
			u, ok := comm.X.(*ast.UnaryExpr)
			if !ok || u.Op != token.ARROW {
				continue
			}
			u.X = e.chanOperand(u.X)
			init = &ast.AssignStmt{
				Lhs: []ast.Expr{ast.NewIdent("_"), ast.NewIdent("_"), ast.NewIdent(fmt.Sprintf("__moxie_ready_%d", seq))},
				Tok: token.DEFINE,
				Rhs: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: u.X, Sel: ast.NewIdent("Poll")}}},
			}
			cond = ast.NewIdent(fmt.Sprintf("__moxie_ready_%d", seq))
		case *ast.AssignStmt:
			if len(comm.Rhs) != 1 {
				continue
			}
			u, ok := comm.Rhs[0].(*ast.UnaryExpr)
			if !ok || u.Op != token.ARROW {
				continue
			}
			u.X = e.chanOperand(u.X)
			vName := ast.NewIdent(fmt.Sprintf("__moxie_v_%d", seq))
			okName := ast.NewIdent(fmt.Sprintf("__moxie_ok_%d", seq))
			readyName := ast.NewIdent(fmt.Sprintf("__moxie_ready_%d", seq))
			okLhs := ast.Expr(okName)
			if len(comm.Lhs) < 2 {
				okLhs = ast.NewIdent("_")
			}
			init = &ast.AssignStmt{
				Lhs: []ast.Expr{vName, okLhs, readyName},
				Tok: token.DEFINE,
				Rhs: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: u.X, Sel: ast.NewIdent("Poll")}}},
			}
			cond = readyName
			tok := token.DEFINE
			if comm.Tok == token.ASSIGN {
				tok = token.ASSIGN
			}
			var lhs []ast.Expr
			var rhs []ast.Expr
			if len(comm.Lhs) == 1 {
				lhs = []ast.Expr{comm.Lhs[0]}
				rhs = []ast.Expr{vName}
			} else {
				lhs = []ast.Expr{comm.Lhs[0], comm.Lhs[1]}
				rhs = []ast.Expr{vName, okName}
			}
			pre = append(pre, &ast.AssignStmt{Lhs: lhs, Tok: tok, Rhs: rhs})
		default:
			continue
		}
		arm := append(append([]ast.Stmt{}, pre...), cl.Body...)
		arm = append(arm, &ast.BranchStmt{Tok: token.BREAK, Label: ast.NewIdent(label)})
		body.List = append(body.List, &ast.IfStmt{Init: init, Cond: cond, Body: &ast.BlockStmt{List: arm}})
	}
	if hasDefault {
		var def []ast.Stmt
		for _, stmt := range n.Body.List {
			cl := stmt.(*ast.CommClause)
			if cl.Comm == nil {
				def = cl.Body
			}
		}
		def = append(append([]ast.Stmt{}, def...), &ast.BranchStmt{Tok: token.BREAK, Label: ast.NewIdent(label)})
		body.List = append(body.List, &ast.BlockStmt{List: def})
	} else {
		body.List = append(body.List, &ast.ExprStmt{X: &ast.CallExpr{Fun: e.chanSel("Yield")}})
	}
	stmt := &ast.LabeledStmt{
		Label: ast.NewIdent(label),
		Stmt:  &ast.ForStmt{Body: body},
	}
	terminal := !hasDefault
	for _, st := range n.Body.List {
		cl, ok := st.(*ast.CommClause)
		if !ok || cl.Comm == nil {
			continue
		}
		if !endsTerminal(cl.Body) {
			terminal = false
			break
		}
	}
	if terminal {
		return &ast.BlockStmt{List: []ast.Stmt{stmt, &ast.ExprStmt{X: &ast.CallExpr{
			Fun:  ast.NewIdent("panic"),
			Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: `"unreachable"`}},
		}}}}
	}
	return stmt
}

func (e *emitter) chanOperand(x ast.Expr) ast.Expr {
	if id, ok := x.(*ast.Ident); ok && id.Name == "__shutdown" {
		return &ast.CallExpr{Fun: e.chanSel("ShutdownChan")}
	}
	return x
}

func (e *emitter) chanRange(n *ast.RangeStmt, seq int) ast.Stmt {
	val := ast.Expr(ast.NewIdent("_"))
	if n.Key != nil {
		val = n.Key
	}
	ok := ast.NewIdent(fmt.Sprintf("__moxie_ok_%d", seq))
	recv := &ast.AssignStmt{
		Lhs: []ast.Expr{val, ok},
		Tok: token.DEFINE,
		Rhs: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: n.X, Sel: ast.NewIdent("RecvOK")}}},
	}
	return &ast.ForStmt{Body: &ast.BlockStmt{List: []ast.Stmt{
		recv,
		&ast.IfStmt{Cond: &ast.UnaryExpr{Op: token.NOT, X: ok}, Body: &ast.BlockStmt{List: []ast.Stmt{&ast.BranchStmt{Tok: token.BREAK}}}},
		n.Body,
	}}}
}

func renameMain(file *ast.File) {
	for _, decl := range file.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if ok && fd.Recv == nil && fd.Name.Name == "main" {
			fd.Name = ast.NewIdent("__moxie_main")
			return
		}
	}
}

func findFunc(files []*ast.File, name string) *ast.FuncDecl {
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if ok && fd.Recv == nil && fd.Name.Name == name {
				return fd
			}
		}
	}
	return nil
}

func chanElemExpr(t ast.Expr) (ast.Expr, bool) {
	star, ok := t.(*ast.StarExpr)
	if !ok {
		return nil, false
	}
	idx, ok := star.X.(*ast.IndexExpr)
	if !ok {
		return nil, false
	}
	sel, ok := idx.X.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Chan" {
		return nil, false
	}
	return idx.Index, true
}

func renderExpr(fset *token.FileSet, e ast.Expr) (string, error) {
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, e); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// writeEntryFile emits the launcher: one wrapper per spawn target that binds
// its arguments from the domain start frame, and a main that selects main or a
// wrapper by --moxie-entry.
func writeEntryFile(p *Program, dir string, targets map[string]bool) error {
	names := make([]string, 0, len(targets))
	for n := range targets {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("package main\n\nimport \"moxieout/moxierun\"\n\n")
	for _, name := range names {
		fd := findFunc(p.Main.Files, name)
		if fd == nil {
			return fmt.Errorf("spawn target %s not found in the main package", name)
		}
		var params []*ast.Field
		if fd.Type.Params != nil {
			params = fd.Type.Params.List
		}
		var flat []ast.Expr
		for _, f := range params {
			for range f.Names {
				flat = append(flat, f.Type)
			}
		}
		if len(flat) == 0 {
			return fmt.Errorf("spawn target %s has no breaker parameter", name)
		}
		fmt.Fprintf(&b, "func __moxie_entry_%s() {\n\td := moxierun.DomainStart()\n\t_ = d\n", name)
		var call []string
		for i, t := range flat[:len(flat)-1] {
			// A reference parameter is a synthesized pointer to the slice or map
			// the target declares (docs/plan-slice-params.md): the value is
			// bound as its own type and the address is passed, because there is
			// no caller variable in a domain start frame. A source-level pointer
			// parameter has a position, so it is bound as a pointer.
			ref := false
			if st, ok := t.(*ast.StarExpr); ok && !st.Pos().IsValid() {
				ref = true
				t = st.X
			}
			if elem, ok := chanElemExpr(t); ok {
				s, err := renderExpr(p.Fset, elem)
				if err != nil {
					return err
				}
				fmt.Fprintf(&b, "\ta%d := moxierun.BindChan[%s](d, %d)\n", i, s, i)
			} else {
				s, err := renderExpr(p.Fset, t)
				if err != nil {
					return err
				}
				fmt.Fprintf(&b, "\ta%d := moxierun.BindValue[%s](d, %d)\n", i, s, i)
			}
			if ref {
				call = append(call, fmt.Sprintf("&a%d", i))
			} else {
				call = append(call, fmt.Sprintf("a%d", i))
			}
		}
		b.WriteString("\tclosed := moxierun.NewChan[struct{}](1)\n")
		call = append(call, "closed")
		fmt.Fprintf(&b, "\t%s(%s)\n}\n\n", name, strings.Join(call, ", "))
	}
	b.WriteString("func main() {\n\tdefer moxierun.EntryDone()\n\tswitch moxierun.EntryArg() {\n")
	// The program itself is a named entry too, so a supervisor can start N
	// copies of the same binary with the same parameter it uses for targets.
	b.WriteString("\tcase \"main\":\n\t\t__moxie_main()\n")
	for _, name := range names {
		fmt.Fprintf(&b, "\tcase %q:\n\t\t__moxie_entry_%s()\n", name, name)
	}
	b.WriteString("\tdefault:\n\t\t__moxie_main()\n\t}\n}\n")
	src, err := format.Source([]byte(b.String()))
	if err != nil {
		return fmt.Errorf("entry source: %w", err)
	}
	return os.WriteFile(filepath.Join(dir, "moxie_entries.go"), src, 0o644)
}
