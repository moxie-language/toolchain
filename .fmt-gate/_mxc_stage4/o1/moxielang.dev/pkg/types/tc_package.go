package types

import "moxieout/moxierun"

type TCPackage struct {
	Path      []byte
	Name      []byte
	Scope     *Scope
	Imports   []*TCPackage
	Completed bool
	Synthetic bool
}

func NewTCPackage(path []byte, name []byte) (t *TCPackage) {
	t = (&TCPackage{})
	t.Path = []byte(path)
	t.Name = []byte(name)
	t.Scope = NewScope(nil)
	return t
}

func NewTCPackageWithParent(path []byte, name []byte, parent *Scope) (t *TCPackage) {
	t = (&TCPackage{})
	t.Path = []byte(path)
	t.Name = []byte(name)
	t.Scope = NewScope(parent)

	t.Scope.tab = newScopeTab()
	return t
}

func (p *TCPackage) MarkComplete() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCPackage).MarkComplete called on nil"))
	}
	p.Completed = true
}

func (p TCPackage) String() (s string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("package "), []byte(p.Name), moxierun.Lit(" ("), []byte(p.Path), moxierun.Lit(")")}))
}

func (p *TCPackage) Release() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: types.(*TCPackage).Release called on nil"))
	}
	if p.Scope != nil {
		p.Scope.Release()
		p.Scope = nil
	}
	p.Imports = nil
}
