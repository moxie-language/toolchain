package poll

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func (fd *FD) SetsockoptIPMreqn(level int32, name int32, mreq *syscall.IPMreqn) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).SetsockoptIPMreqn called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	return syscall.SetsockoptIPMreqn(fd.Sysfd, level, name, mreq)
}
