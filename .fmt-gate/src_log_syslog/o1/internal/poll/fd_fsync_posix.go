package poll

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func (fd *FD) Fsync() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Fsync called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	for {
		rerr = syscall.Fsync(fd.Sysfd)
		if rerr != syscall.EINTR {
			return rerr
		}
	}
	panic("moxie: unreachable")
}
