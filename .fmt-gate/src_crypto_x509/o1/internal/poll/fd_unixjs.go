package poll

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

type SysFile struct {
	iovecs *[]syscall.Iovec
}

func (s *SysFile) init() {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*SysFile).init called on nil"))
	}
}

func (s *SysFile) destroy(fd int32) (rerr error) {
	if s == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*SysFile).destroy called on nil"))
	}

	return syscall.Close(fd)
}

func dupCloseOnExecOld(fd int32) (rfd int32, rname []byte, rerr error) {
	newfd, err := syscall.Dup(fd)
	_ = newfd
	_ = err
	if err != nil {
		return -1, moxierun.Lit("dup"), err
	}
	syscall.CloseOnExec(newfd)
	return newfd, moxierun.Lit(""), nil
}

func (fd *FD) Fchdir() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Fchdir called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	return syscall.Fchdir(fd.Sysfd)
}

func (fd *FD) ReadDirent(buf []byte) (rn int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).ReadDirent called on nil"))
	}
	if err := fd.incref(); err != nil {
		return 0, err
	}
	defer fd.decref()
	for {
		n, err := ignoringEINTRIO(syscall.ReadDirent, fd.Sysfd, buf)
		_ = n
		_ = err
		if err != nil {
			n = 0
			if err == syscall.EAGAIN && fd.pd.pollable() {
				if err = fd.pd.waitRead(fd.isFile); err == nil {
					continue
				}
			}
		}

		return n, err
	}
	panic("moxie: unreachable")
}

func (fd *FD) Seek(offset int64, whence int32) (rn int64, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Seek called on nil"))
	}
	if err := fd.incref(); err != nil {
		return 0, err
	}
	defer fd.decref()
	return syscall.Seek(fd.Sysfd, offset, whence)
}

//mxtogo:generated stringer
func (v SysFile) String() string {
	return string(moxierun.Render(v))
}
