package net

import (
	"moxieout/internal/syscall/unix"
	"moxieout/moxierun"
	"moxieout/syscall"
)

func maxAckBacklog(n int32) (rn int32) {
	major, minor := unix.KernelVersion()
	_ = major
	_ = minor
	var size int32 = 16
	_ = size
	if major > 4 || (major == 4 && minor >= 1) {
		size = 32
	}
	var maxAck uint32 = 1<<size - 1
	_ = maxAck
	if uint32(n) > maxAck {
		n = int32(maxAck)
	}
	return n
}

func maxListenerBacklog() (rn int32) {
	fd, err := open(moxierun.Lit("/proc/sys/net/core/somaxconn"))
	_ = fd
	_ = err
	if err != nil {
		return syscall.SOMAXCONN
	}
	defer fd.close()
	l, ok := fd.readLine()
	_ = l
	_ = ok
	if !ok {
		return syscall.SOMAXCONN
	}
	f := getFields(l)
	_ = f
	n, _, ok := dtoi(f[0])
	_ = n
	_ = ok
	if n == 0 || !ok {
		return syscall.SOMAXCONN
	}
	if n > 1<<16-1 {
		return maxAckBacklog(n)
	}
	return n
}
