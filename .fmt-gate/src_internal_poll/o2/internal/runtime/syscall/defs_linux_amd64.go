package syscall

import "moxieout/moxierun"

var SYS_CLOSE uintptr = 3

var SYS_MPROTECT int32 = 10

var SYS_FCNTL int32 = 72

var SYS_PRCTL int32 = 157

var SYS_EPOLL_CTL uintptr = 233

var SYS_EPOLL_PWAIT uintptr = 281

var SYS_EPOLL_CREATE1 uintptr = 291

var SYS_EPOLL_PWAIT2 int32 = 441

var SYS_EVENTFD2 uintptr = 290

var SYS_OPENAT uintptr = 257

var SYS_PREAD64 uintptr = 17

var SYS_READ uintptr = 0

var EFD_NONBLOCK int32 = 0x800

var O_LARGEFILE int32 = 0x0

type EpollEvent struct {
	Events uint32
	DataLo uint32
	DataHi uint32
}

func EpollData(e *EpollEvent) (v uintptr) {
	return uintptr(e.DataLo) | uintptr(e.DataHi)<<32
}

func SetEpollData(e *EpollEvent, v uintptr) {
	e.DataLo = uint32(v)
	e.DataHi = uint32(v >> 32)
}
//mxtogo:generated stringer
func (v EpollEvent) String() string {
	return string(moxierun.Render(v))
}
