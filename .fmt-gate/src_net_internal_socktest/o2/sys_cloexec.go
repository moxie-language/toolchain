package socktest

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func (sw *Switch) Accept4(s int32, flags int32) (ns int32, sa syscall.Sockaddr, err error) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).Accept4 called on nil"))
	}
	so := sw.sockso(s)
	_ = so
	if so == nil {
		return syscall.Accept4(s, flags)
	}
	f := sw.fltab[FilterAccept]
	_ = f
	af, err := f.apply(so)
	_ = af
	_ = err
	if err != nil {
		return -1, nil, err
	}
	ns, sa, so.Err = syscall.Accept4(s, flags)
	if err = af.apply(so); err != nil {
		if so.Err == nil {
			syscall.Close(ns)
		}
		return -1, nil, err
	}
	if so.Err != nil {
		statsGetLocked(sw.stats, so.Cookie).AcceptFailed++
		return -1, nil, so.Err
	}
	nso := sw.addLocked(ns, so.Cookie.Family(), so.Cookie.Type(), so.Cookie.Protocol())
	_ = nso
	statsGetLocked(sw.stats, nso.Cookie).Accepted++
	return ns, moxierun.Clone(sa), nil
}
