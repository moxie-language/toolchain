package poll

import (
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/syscall"
)

func (fd *FD) eofError(n int32, err error) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).eofError called on nil"))
	}
	if n == 0 && err == nil && fd.ZeroReadIsEOF {
		return io.EOF
	}
	return err
}

func (fd *FD) Shutdown(how int32) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Shutdown called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	return syscall.Shutdown(fd.Sysfd, how)
}

func (fd *FD) Fchown(uid int32, gid int32) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Fchown called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	for {
		rerr = syscall.Fchown(fd.Sysfd, uid, gid)
		if rerr != syscall.EINTR {
			return rerr
		}
	}
	panic("moxie: unreachable")
}

func (fd *FD) Ftruncate(size int64) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Ftruncate called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	for {
		rerr = syscall.Ftruncate(fd.Sysfd, size)
		if rerr != syscall.EINTR {
			return rerr
		}
	}
	panic("moxie: unreachable")
}

func (fd *FD) RawControl(f syscall.RawConnControlAction) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).RawControl called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	f.RawControlAction(uintptr(fd.Sysfd))
	return nil
}
