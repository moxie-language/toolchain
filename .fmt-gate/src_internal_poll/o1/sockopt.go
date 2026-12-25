package poll

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func (fd *FD) SetsockoptInt(level int32, name int32, arg int32) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).SetsockoptInt called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	return syscall.SetsockoptInt(fd.Sysfd, level, name, arg)
}

func (fd *FD) SetsockoptInet4Addr(level int32, name int32, arg []byte) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).SetsockoptInet4Addr called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	return syscall.SetsockoptInet4Addr(fd.Sysfd, level, name, arg)
}

func (fd *FD) SetsockoptLinger(level int32, name int32, l *syscall.Linger) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).SetsockoptLinger called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	return syscall.SetsockoptLinger(fd.Sysfd, level, name, l)
}

func (fd *FD) GetsockoptInt(level int32, name int32) (rval int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).GetsockoptInt called on nil"))
	}
	if err := fd.incref(); err != nil {
		return -1, err
	}
	defer fd.decref()
	return syscall.GetsockoptInt(fd.Sysfd, level, name)
}
