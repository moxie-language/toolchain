package poll

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func (fd *FD) SetsockoptByte(level int32, name int32, arg byte) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).SetsockoptByte called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	return syscall.SetsockoptByte(fd.Sysfd, level, name, arg)
}
