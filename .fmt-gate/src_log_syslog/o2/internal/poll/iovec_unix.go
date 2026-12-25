package poll

import "moxieout/syscall"

func newIovecWithBase(base *byte) (iov syscall.Iovec) {
	return syscall.Iovec{Base: base}
}
