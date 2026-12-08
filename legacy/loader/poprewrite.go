package loader

import (
	"fmt"
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/ast/astutil"
)

// rewritePopExpressions supports pop as a FUNCTION: `v := pop(s)` returns the
// last element and shortens the slice by one. The statement form is rewritten
// first (rewritePopStatements), so what is left here is a pop whose value is
// used. It is hoisted into two statements before the one that uses it:
//
//	v := f(pop(s))  ->  __popv1 := s[len(s)-1]
//	                    s = resize(s, len(s)-1)
//	                    v := f(__popv1)
//
// The element is read BEFORE the shrink, which is the only order that returns
// the element that was last. Two shapes are reported instead of rewritten: a
// multi-element pop (which has no single value to return) and a pop whose slice
// cannot be assigned (there is nowhere to store the shorter header).
func rewritePopExpressions(files []*ast.File) (n int, bad []token.Pos) {
	seq := 0
	for _, f := range files {
		ast.Inspect(f, func(node ast.Node) bool {
			blk, ok := node.(*ast.BlockStmt)
			if !ok {
				return true
			}
			for i := 0; i < len(blk.List); i++ {
				var pre []ast.Stmt
				out := astutil.Apply(blk.List[i], func(c *astutil.Cursor) bool {
					call, isCall := c.Node().(*ast.CallExpr)
					if !isCall {
						return true
					}
					fun, isIdent := call.Fun.(*ast.Ident)
					if !isIdent || fun.Name != "pop" || len(call.Args) == 0 {
						return true
					}
					if len(call.Args) > 1 {
						bad = append(bad, call.Pos())
						return true
					}
					target := call.Args[0]
					if !assignableExpr(target) {
						bad = append(bad, call.Pos())
						return true
					}
					seq++
					tmp := fmt.Sprintf("__popv%d", seq)
					lastIdx := &ast.BinaryExpr{
						X:  &ast.CallExpr{Fun: ast.NewIdent("len"), Lparen: call.Lparen, Args: []ast.Expr{target}},
						Op: token.SUB,
						Y:  &ast.BasicLit{Kind: token.INT, Value: "1", ValuePos: call.Lparen},
					}
					pre = append(pre,
						&ast.AssignStmt{
							Lhs: []ast.Expr{ast.NewIdent(tmp)},
							Tok: token.DEFINE,
							Rhs: []ast.Expr{&ast.IndexExpr{X: target, Lbrack: call.Lparen, Index: lastIdx}},
						},
						&ast.AssignStmt{
							Lhs: []ast.Expr{target},
							Tok: token.ASSIGN,
							Rhs: []ast.Expr{&ast.CallExpr{
								Fun:    ast.NewIdent("resize"),
								Lparen: call.Lparen,
								Args: []ast.Expr{target, &ast.BinaryExpr{
									X:  &ast.CallExpr{Fun: ast.NewIdent("len"), Lparen: call.Lparen, Args: []ast.Expr{target}},
									Op: token.SUB,
									Y:  &ast.BasicLit{Kind: token.INT, Value: "1", ValuePos: call.Lparen},
								}},
							}},
						})
					c.Replace(ast.NewIdent(tmp))
					n++
					return false
				}, nil)
				if len(pre) == 0 {
					continue
				}
				st, isStmt := out.(ast.Stmt)
				if !isStmt {
					continue
				}
				ins := append(pre, st)
				rest := append([]ast.Stmt{}, blk.List[i+1:]...)
				blk.List = append(blk.List[:i:i], ins...)
				blk.List = append(blk.List, rest...)
				i += len(ins) - 1
			}
			return true
		})
	}
	return n, bad
}

// rewritePopStatements turns a statement-position pop into an explicit
// resize assignment:
//
//	pop(s)        ->  s = resize(s, len(s)-1)
//	pop(s, xs...) ->  s = resize(s, len(s)-len(xs))
//
// pop returns an element, so only the statement form means "shorten the
// slice"; the second form is the symmetric counterpart of push(s, xs...) and
// removes as many elements as xs holds. The rewrite runs before the first
// type-check, so the checker and the SSA builder only ever see the resize
// builtin, which already has the statement store-back. Stage4's front end
// implements the same shrink directly (emitPopShrink).
func rewritePopStatements(files []*ast.File) (n int, remaining []token.Pos) {
	for _, f := range files {
		ast.Inspect(f, func(node ast.Node) bool {
			blk, ok := node.(*ast.BlockStmt)
			if !ok {
				return true
			}
			for i, st := range blk.List {
				es, ok := st.(*ast.ExprStmt)
				if !ok {
					continue
				}
				call, ok := es.X.(*ast.CallExpr)
				if !ok || len(call.Args) == 0 || len(call.Args) > 2 {
					continue
				}
				fun, ok := call.Fun.(*ast.Ident)
				if !ok || fun.Name != "pop" {
					continue
				}
				if len(call.Args) == 2 && !call.Ellipsis.IsValid() {
					continue
				}
				target := call.Args[0]
				if !assignableExpr(target) {
					continue
				}
				var count ast.Expr
				lenPos := call.Lparen
				if len(call.Args) == 2 {
					count = &ast.CallExpr{Fun: ast.NewIdent("len"), Lparen: lenPos, Args: []ast.Expr{call.Args[1]}}
				} else {
					one := &ast.BasicLit{Kind: token.INT, Value: "1", ValuePos: lenPos}
					count = one
				}
				lenSelf := &ast.CallExpr{Fun: ast.NewIdent("len"), Lparen: lenPos, Args: []ast.Expr{target}}
				sub := &ast.BinaryExpr{X: lenSelf, Op: token.SUB, Y: count}
				resize := &ast.CallExpr{Fun: ast.NewIdent("resize"), Lparen: lenPos, Args: []ast.Expr{target, sub}}
				blk.List[i] = &ast.AssignStmt{Lhs: []ast.Expr{target}, Tok: token.ASSIGN, TokPos: call.Pos(), Rhs: []ast.Expr{resize}}
				n++
			}
			return true
		})
	}
	return n, remaining
}

// assignableExpr reports whether e can appear on the left of an assignment,
// which is exactly what pop's slice argument must be for the statement form to
// have anywhere to store the shortened header.
func assignableExpr(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name != "_"
	case *ast.SelectorExpr:
		return true
	case *ast.IndexExpr:
		return true
	case *ast.StarExpr:
		return true
	}
	return false
}
