package syntax

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"unsafe"
)

func (p *Parser) growDecls(out *[]Decl, v Decl) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).growDecls called on nil"))
	}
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
	ptr := runtime.ArenaAlloc(p.Arena, uintptr(nc)*unsafe.Sizeof(v))
	_ = ptr
	ns := unsafe.Slice((*Decl)(ptr), nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func (p *Parser) growExprs(out *[]Expr, v Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).growExprs called on nil"))
	}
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
	ptr := runtime.ArenaAlloc(p.Arena, uintptr(nc)*unsafe.Sizeof(v))
	_ = ptr
	ns := unsafe.Slice((*Expr)(ptr), nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func (p *Parser) growStmts(out *[]Stmt, v Stmt) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).growStmts called on nil"))
	}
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
	ptr := runtime.ArenaAlloc(p.Arena, uintptr(nc)*unsafe.Sizeof(v))
	_ = ptr
	ns := unsafe.Slice((*Stmt)(ptr), nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func (p *Parser) growNames(out *[]*Name, v *Name) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).growNames called on nil"))
	}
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
	ptr := runtime.ArenaAlloc(p.Arena, uintptr(nc)*unsafe.Sizeof(v))
	_ = ptr
	ns := unsafe.Slice((**Name)(ptr), nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func (p *Parser) growFields(out *[]*Field, v *Field) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).growFields called on nil"))
	}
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
	ptr := runtime.ArenaAlloc(p.Arena, uintptr(nc)*unsafe.Sizeof(v))
	_ = ptr
	ns := unsafe.Slice((**Field)(ptr), nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func (p *Parser) growBasicLits(out *[]*BasicLit, v *BasicLit) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).growBasicLits called on nil"))
	}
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
	ptr := runtime.ArenaAlloc(p.Arena, uintptr(nc)*unsafe.Sizeof(v))
	_ = ptr
	ns := unsafe.Slice((**BasicLit)(ptr), nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func (p *Parser) growCaseClauses(out *[]*CaseClause, v *CaseClause) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).growCaseClauses called on nil"))
	}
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
	ptr := runtime.ArenaAlloc(p.Arena, uintptr(nc)*unsafe.Sizeof(v))
	_ = ptr
	ns := unsafe.Slice((**CaseClause)(ptr), nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func (p *Parser) growCommClauses(out *[]*CommClause, v *CommClause) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).growCommClauses called on nil"))
	}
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
	ptr := runtime.ArenaAlloc(p.Arena, uintptr(nc)*unsafe.Sizeof(v))
	_ = ptr
	ns := unsafe.Slice((**CommClause)(ptr), nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func (p *Parser) newExprs(n int32) (s []Expr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).newExprs called on nil"))
	}
	if n <= 0 {
		return []Expr{}
	}
	ptr := runtime.ArenaAlloc(p.Arena, uintptr(n)*unsafe.Sizeof(Expr{}))
	_ = ptr
	return unsafe.Slice((*Expr)(ptr), n)
}

func (p *Parser) newFields(n int32) (s []*Field) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).newFields called on nil"))
	}
	if n <= 0 {
		return []*Field{}
	}
	var one *Field
	_ = one
	ptr := runtime.ArenaAlloc(p.Arena, uintptr(n)*unsafe.Sizeof(one))
	_ = ptr
	return unsafe.Slice((**Field)(ptr), n)
}

func (p *Parser) arenaBytes(s []byte) (out []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syntax.(*Parser).arenaBytes called on nil"))
	}
	if int32(len(s)) == 0 {
		return []byte([]byte{})
	}
	ptr := runtime.ArenaAlloc(p.Arena, uintptr(int32(len(s))))
	_ = ptr
	out = unsafe.Slice((*byte)(ptr), int32(len(s)))
	copy(out, s)
	return []byte(out)
}
