package poll

import (
	"moxieout/internal/syscall/unix"
	"moxieout/syscall"
)

func supportCopyFileRange() (okay bool) { return initKernelVersionGE53() }

var _kernelVersionGE53Cached bool

var _kernelVersionGE53Done bool

func initKernelVersionGE53() (okay bool) {
	if !_kernelVersionGE53Done {
		_kernelVersionGE53Done = true
		major, minor := unix.KernelVersion()
		_ = major
		_ = minor

		_kernelVersionGE53Cached = major > 5 || (major == 5 && minor >= 3)
	}
	return _kernelVersionGE53Cached
}

var maxCopyFileRangeRound int64 = 0x7ffff000

func handleCopyFileRangeErr(err error, copied int64, written int64) (rhandled bool, rerr error) {
	switch err {
	case syscall.ENOSYS:

		return false, nil
	case syscall.EXDEV, syscall.EINVAL, syscall.EIO, syscall.EOPNOTSUPP, syscall.EPERM:

		return false, nil
	case nil:
		if copied == 0 {

			if written == 0 {
				return false, nil
			}

		}
	}
	return true, err
}
