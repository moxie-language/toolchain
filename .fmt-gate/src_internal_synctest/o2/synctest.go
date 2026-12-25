package synctest

import (
	"moxieout/internal/abi"
	"moxieout/moxierun"
	"unsafe"
)

func Run(f func()) { moxierun.Fatal(moxierun.Lit("mxtogo: linkname Run is not implemented")) }

func Wait() { moxierun.Fatal(moxierun.Lit("mxtogo: linkname Wait is not implemented")) }

func IsInBubble() (okay bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname IsInBubble is not implemented"))
	panic("moxie: unreachable")
}

type Association int32

const (
	Unbubbled     = Association(0)
	CurrentBubble = Association(1)
	OtherBubble   = Association(2)
)

func Associate[T any](p *T) (assoc Association) {

	escapedP := abi.Escape(unsafe.Pointer(p))
	_ = escapedP
	return Association(associate(escapedP))
}

func associate(p unsafe.Pointer) (status int32) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname associate is not implemented"))
	panic("moxie: unreachable")
}

func Disassociate[T any](p *T) { disassociate(unsafe.Pointer(p)) }

func disassociate(b unsafe.Pointer) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname disassociate is not implemented"))
}

func IsAssociated[T any](p *T) (okay bool) {
	return isAssociated(unsafe.Pointer(p))
}

func isAssociated(p unsafe.Pointer) (okay bool) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname isAssociated is not implemented"))
	panic("moxie: unreachable")
}

func acquire() (p unsafe.Pointer) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname acquire is not implemented"))
	panic("moxie: unreachable")
}

func release(unsafe.Pointer) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname release is not implemented"))
}

func inBubble(unsafe.Pointer, func()) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname inBubble is not implemented"))
}

type Bubble struct {
	b unsafe.Pointer
}

func Acquire() (bub *Bubble) {
	if b := acquire(); b != nil {
		return &Bubble{b}
	}
	return nil
}

func (b *Bubble) Release() {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: synctest.(*Bubble).Release called on nil"))
	}
	if b == nil {
		return
	}
	release(b.b)
	b.b = nil
}

func (b *Bubble) Run(f func()) {
	if b == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: synctest.(*Bubble).Run called on nil"))
	}
	if b == nil {
		f()
	} else {
		inBubble(b.b, f)
	}
}

//mxtogo:generated stringer
func (v Bubble) String() string {
	return string(moxierun.Render(v))
}
