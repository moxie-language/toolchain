package testlog

import "moxieout/moxierun"

func PanicOnExit0() (v bool) { return panicOnExit0.get() }

type panicState struct {
	val bool
}

var panicOnExit0 panicState

func (p *panicState) get() (v bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testlog.(*panicState).get called on nil"))
	}
	return p.val
}

func (p *panicState) set(v bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: testlog.(*panicState).set called on nil"))
	}
	p.val = v
}

func SetPanicOnExit0(v bool) { panicOnExit0.set(v) }
//mxtogo:generated stringer
func (v panicState) String() string {
	return string(moxierun.Render(v))
}
