package syntax

import "moxieout/moxierun"

func growDecls(out *[]Decl, v Decl) {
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
	ns := make([]Decl, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growExprs(out *[]Expr, v Expr) {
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
	ns := make([]Expr, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growStmts(out *[]Stmt, v Stmt) {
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
	ns := make([]Stmt, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growNames(out *[]*Name, v *Name) {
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
	ns := make([]*Name, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growFields(out *[]*Field, v *Field) {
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
	ns := make([]*Field, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growBasicLits(out *[]*BasicLit, v *BasicLit) {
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
	ns := make([]*BasicLit, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growCaseClauses(out *[]*CaseClause, v *CaseClause) {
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
	ns := make([]*CaseClause, nc)
	_ = ns
	copy(ns, s)
	ns = moxierun.Resize(ns, n+1)
	ns[n] = v
	*out = ns
}

func growCommClauses(out *[]*CommClause, v *CommClause) {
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
	ns := make([]*CommClause, nc)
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
