package syscall

import (
	"moxieout/moxierun"
	"unsafe"
)

func Syscall6(num uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, a6 uintptr) (r1 uintptr, r2 uintptr, errno uintptr) {
	__moxie_r1, __moxie_r2, __moxie_err := moxierun.Syscall6(num, a1, a2, a3, a4, a5, a6)
	_ = __moxie_r1
	_ = __moxie_r2
	_ = __moxie_err
	return __moxie_r1, __moxie_r2, __moxie_err
}

func EpollCreate1(flags int32) (fd int32, errno uintptr) {
	r1, _, e := Syscall6(SYS_EPOLL_CREATE1, uintptr(flags), 0, 0, 0, 0, 0)
	_ = r1
	_ = e
	return int32(r1), e
}

var _zero uintptr

func EpollWait(epfd int32, events []EpollEvent, maxev int32, waitms int32) (n int32, errno uintptr) {
	var ev unsafe.Pointer
	_ = ev
	if int32(len(events)) > 0 {
		ev = unsafe.Pointer(&events[0])
	} else {
		ev = unsafe.Pointer(&_zero)
	}
	r1, _, e := Syscall6(SYS_EPOLL_PWAIT, uintptr(epfd), uintptr(ev), uintptr(maxev), uintptr(waitms), 0, 0)
	_ = r1
	_ = e
	return int32(r1), e
}

func EpollCtl(epfd int32, op int32, fd int32, event *EpollEvent) (errno uintptr) {
	_, _, e := Syscall6(SYS_EPOLL_CTL, uintptr(epfd), uintptr(op), uintptr(fd), uintptr(unsafe.Pointer(event)), 0, 0)
	_ = e
	return e
}

func Eventfd(initval int32, flags int32) (fd int32, errno uintptr) {
	r1, _, e := Syscall6(SYS_EVENTFD2, uintptr(initval), uintptr(flags), 0, 0, 0, 0)
	_ = r1
	_ = e
	return int32(r1), e
}

func Open(path *byte, mode int32, perm uint32) (fd int32, errno uintptr) {
	var dfd int32 = AT_FDCWD
	_ = dfd
	r1, _, e := Syscall6(SYS_OPENAT, uintptr(dfd), uintptr(unsafe.Pointer(path)), uintptr(mode|O_LARGEFILE), uintptr(perm), 0, 0)
	_ = r1
	_ = e
	return int32(r1), e
}

func Close(fd int32) (errno uintptr) {
	_, _, e := Syscall6(SYS_CLOSE, uintptr(fd), 0, 0, 0, 0, 0)
	_ = e
	return e
}

func Read(fd int32, p []byte) (n int32, errno uintptr) {
	var p0 unsafe.Pointer
	_ = p0
	if int32(len(p)) > 0 {
		p0 = unsafe.Pointer(&p[0])
	} else {
		p0 = unsafe.Pointer(&_zero)
	}
	r1, _, e := Syscall6(SYS_READ, uintptr(fd), uintptr(p0), uintptr(int32(len(p))), 0, 0, 0)
	_ = r1
	_ = e
	return int32(r1), e
}

func Pread(fd int32, p []byte, offset int64) (n int32, errno uintptr) {
	var p0 unsafe.Pointer
	_ = p0
	if int32(len(p)) > 0 {
		p0 = unsafe.Pointer(&p[0])
	} else {
		p0 = unsafe.Pointer(&_zero)
	}

	r1, _, e := Syscall6(SYS_PREAD64, uintptr(fd), uintptr(p0), uintptr(int32(len(p))), uintptr(offset), 0, 0)
	_ = r1
	_ = e
	return int32(r1), e
}
