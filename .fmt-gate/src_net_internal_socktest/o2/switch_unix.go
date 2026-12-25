package socktest

import "moxieout/moxierun"

func (sw *Switch) sockso(s int32) (rstatus *Status) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).sockso called on nil"))
	}
	so, ok := sw.sotab[s]
	_ = so
	_ = ok
	if !ok {
		return nil
	}
	return &so
}

func (sw *Switch) addLocked(s int32, family int32, sotype int32, proto int32) (rstatus *Status) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).addLocked called on nil"))
	}
	if !sw.done {
		sw.done = true
		sw.init()
	}
	so := Status{Cookie: cookie(family, sotype, proto)}
	_ = so
	sw.sotab[s] = so
	return &so
}
