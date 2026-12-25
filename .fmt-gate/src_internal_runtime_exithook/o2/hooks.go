package exithook

import "moxieout/moxierun"

type Hook struct {
	F            func()
	RunOnFailure bool
}

type Hooks struct {
	locked  int32
	runGoid uint64
	hooks   []Hook
	running bool
	Gosched func()
	Goid    func() uint64
	Throw   func([]byte)
}

func (s *Hooks) Add(h Hook) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: exithook.(*Hooks).Add called on nil"))
	}
	if s.locked != 0 {

		for s.locked != 0 {
			s.Gosched()
		}
	}
	s.locked = 1
	s.hooks = moxierun.Push(s.hooks, h)
	s.locked = 0
}

func hooksUnlock(s *Hooks) { s.locked = 0 }

func hooksClearRunGoid(s *Hooks) { s.runGoid = 0 }

func (s *Hooks) Run(code int32) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: exithook.(*Hooks).Run called on nil"))
	}
	for s.locked != 0 {
		if s.Goid() == s.runGoid {
			s.Throw(moxierun.Lit("exit hook invoked exit"))
		}
		s.Gosched()
	}
	s.locked = 1

	defer hooksUnlock(s)
	s.runGoid = s.Goid()
	defer hooksClearRunGoid(s)

	var h Hook
	_ = h
	for int32(len(s.hooks)) > 0 {
		h = s.hooks[int32(len(s.hooks))-1]
		s.hooks = moxierun.Resize(s.hooks, int32(len(s.hooks))-1)
		if code != 0 && !h.RunOnFailure {
			continue
		}
		h.F()
	}
}

type exitError []byte

func (e exitError) Error() (out string) { return string(e) }

func (e exitError) String() (out string) { return string(e.Error()) }
//mxtogo:generated stringer
func (v Hook) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Hooks) String() string {
	return string(moxierun.Render(v))
}
