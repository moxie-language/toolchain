package impl

import (
	"moxieout/bytes"
	"moxieout/moxierun"
)

type implementation struct {
	Package   []byte
	Name      []byte
	Available bool
	Toggle    *bool
}

type registry struct {
	all []implementation
}

var registered registry

func (r *registry) add(pkg []byte, name []byte, avail *bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: impl.(*registry).add called on nil"))
	}
	r.all = moxierun.Push(r.all, implementation{Package: pkg, Name: name, Available: *avail, Toggle: avail})
}

func Register(pkg []byte, name []byte, avail *bool) {
	if bytes.Contains(pkg, moxierun.Lit("/")) {
		moxierun.Fatal(moxierun.Lit("impl: package name must not contain slashes"))
	}
	registered.add(pkg, name, avail)
}

func Packages() (pkgs [][]byte) {
	seen := map[string]bool{}
	_ = seen
	for _, i := range registered.all {
		_ = i
		if !seen[string([]byte(i.Package))] {
			pkgs = moxierun.Push(pkgs, i.Package)
			seen[string([]byte(i.Package))] = true
		}
	}
	return pkgs
}

func List(pkg []byte) (names [][]byte) {
	for _, i := range registered.all {
		_ = i
		if moxierun.BytesEqual(i.Package, pkg) {
			names = moxierun.Push(names, i.Name)
		}
	}
	return names
}

func available(pkg []byte, name []byte) (ok bool) {
	for _, i := range registered.all {
		_ = i
		if moxierun.BytesEqual(i.Package, pkg) && moxierun.BytesEqual(i.Name, name) {
			return i.Available
		}
	}
	moxierun.Fatal(moxierun.Lit("unknown implementation"))
	panic("moxie: unreachable")
}

func Select(pkg []byte, name []byte) (ok bool) {
	if int32(len(name)) == 0 {
		for _, i := range registered.all {
			_ = i
			if moxierun.BytesEqual(i.Package, pkg) {
				*i.Toggle = false
			}
		}
		return true
	}
	if !available(pkg, name) {
		return false
	}
	for _, i := range registered.all {
		_ = i
		if moxierun.BytesEqual(i.Package, pkg) {
			*i.Toggle = moxierun.BytesEqual(i.Name, name)
		}
	}
	return true
}

func Reset(pkg []byte) {
	for _, i := range registered.all {
		_ = i
		if moxierun.BytesEqual(i.Package, pkg) {
			*i.Toggle = i.Available
			return
		}
	}
}

//mxtogo:generated stringer
func (v implementation) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v registry) String() string {
	return string(moxierun.Render(v))
}
