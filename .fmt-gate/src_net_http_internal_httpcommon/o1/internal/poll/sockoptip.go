package poll

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func (fd *FD) SetsockoptIPv6Mreq(level int32, name int32, mreq *syscall.IPv6Mreq) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).SetsockoptIPv6Mreq called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	return syscall.SetsockoptIPv6Mreq(fd.Sysfd, level, name, mreq)
}
