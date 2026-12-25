package socktest

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func (sw *Switch) Socket(family int32, sotype int32, proto int32) (s int32, err error) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).Socket called on nil"))
	}
	if !sw.done {
		sw.done = true
		sw.init()
	}
	so := &Status{Cookie: cookie(family, sotype, proto)}
	_ = so
	f := sw.fltab[FilterSocket]
	_ = f
	af, err := f.apply(so)
	_ = af
	_ = err
	if err != nil {
		return -1, err
	}
	s, so.Err = syscall.Socket(family, sotype, proto)
	if err = af.apply(so); err != nil {
		if so.Err == nil {
			syscall.Close(s)
		}
		return -1, err
	}
	if so.Err != nil {
		statsGetLocked(sw.stats, so.Cookie).OpenFailed++
		return -1, so.Err
	}
	nso := sw.addLocked(s, family, sotype, proto)
	_ = nso
	statsGetLocked(sw.stats, nso.Cookie).Opened++
	return s, nil
}

func (sw *Switch) Close(s int32) (err error) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).Close called on nil"))
	}
	so := sw.sockso(s)
	_ = so
	if so == nil {
		return syscall.Close(s)
	}
	f := sw.fltab[FilterClose]
	_ = f
	af, err := f.apply(so)
	_ = af
	_ = err
	if err != nil {
		return err
	}
	so.Err = syscall.Close(s)
	if err = af.apply(so); err != nil {
		return err
	}
	if so.Err != nil {
		statsGetLocked(sw.stats, so.Cookie).CloseFailed++
		return so.Err
	}
	delete(sw.sotab, s)
	statsGetLocked(sw.stats, so.Cookie).Closed++
	return nil
}

func (sw *Switch) Connect(s int32, sa syscall.Sockaddr) (err error) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).Connect called on nil"))
	}
	so := sw.sockso(s)
	_ = so
	if so == nil {
		return syscall.Connect(s, sa)
	}
	f := sw.fltab[FilterConnect]
	_ = f
	af, err := f.apply(so)
	_ = af
	_ = err
	if err != nil {
		return err
	}
	so.Err = syscall.Connect(s, sa)
	if err = af.apply(so); err != nil {
		return err
	}
	if so.Err != nil {
		statsGetLocked(sw.stats, so.Cookie).ConnectFailed++
		return so.Err
	}
	statsGetLocked(sw.stats, so.Cookie).Connected++
	return nil
}

func (sw *Switch) Listen(s int32, backlog int32) (err error) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).Listen called on nil"))
	}
	so := sw.sockso(s)
	_ = so
	if so == nil {
		return syscall.Listen(s, backlog)
	}
	f := sw.fltab[FilterListen]
	_ = f
	af, err := f.apply(so)
	_ = af
	_ = err
	if err != nil {
		return err
	}
	so.Err = syscall.Listen(s, backlog)
	if err = af.apply(so); err != nil {
		return err
	}
	if so.Err != nil {
		statsGetLocked(sw.stats, so.Cookie).ListenFailed++
		return so.Err
	}
	statsGetLocked(sw.stats, so.Cookie).Listened++
	return nil
}

func (sw *Switch) Accept(s int32) (ns int32, sa syscall.Sockaddr, err error) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).Accept called on nil"))
	}
	so := sw.sockso(s)
	_ = so
	if so == nil {
		return syscall.Accept(s)
	}
	f := sw.fltab[FilterAccept]
	_ = f
	af, err := f.apply(so)
	_ = af
	_ = err
	if err != nil {
		return -1, nil, err
	}
	ns, sa, so.Err = syscall.Accept(s)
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

func (sw *Switch) GetsockoptInt(s int32, level int32, opt int32) (soerr int32, err error) {
	if sw == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: socktest.(*Switch).GetsockoptInt called on nil"))
	}
	so := sw.sockso(s)
	_ = so
	if so == nil {
		return syscall.GetsockoptInt(s, level, opt)
	}
	f := sw.fltab[FilterGetsockoptInt]
	_ = f
	af, err := f.apply(so)
	_ = af
	_ = err
	if err != nil {
		return -1, err
	}
	soerr, so.Err = syscall.GetsockoptInt(s, level, opt)
	so.SocketErr = syscall.Errno(soerr)
	if err = af.apply(so); err != nil {
		return -1, err
	}
	if so.Err != nil {
		return -1, so.Err
	}
	if opt == syscall.SO_ERROR && (so.SocketErr == syscall.Errno(0) || so.SocketErr == syscall.EISCONN) {
		statsGetLocked(sw.stats, so.Cookie).Connected++
	}
	return soerr, nil
}
