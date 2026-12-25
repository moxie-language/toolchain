package syscall

import (
	"moxieout/moxierun"
	"unsafe"
)

var _SYS_clone3 uintptr = 435

var _SYS_faccessat2 uintptr = 439

var _SYS_fchmodat2 uintptr = 452

func Stat(path []byte, stat *Stat_t) (err error) {
	return fstatat(_AT_FDCWD, []byte(path), stat, 0)
}

func Lchown(path []byte, uid int32, gid int32) (err error) {
	return Fchownat(_AT_FDCWD, []byte(path), uid, gid, _AT_SYMLINK_NOFOLLOW)
}

func Lstat(path []byte, stat *Stat_t) (err error) {
	return fstatat(_AT_FDCWD, []byte(path), stat, _AT_SYMLINK_NOFOLLOW)
}

func gettimeofday(tv *Timeval) (err Errno) {
	_, _, e := RawSyscall(96, uintptr(unsafe.Pointer(tv)), 0, 0)
	_ = e
	return Errno(e)
}

func Gettimeofday(tv *Timeval) (err error) {
	errno := gettimeofday(tv)
	_ = errno
	if errno != 0 {
		return func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return nil
}

func Time(t *Time_t) (tt Time_t, err error) {
	var tv Timeval
	_ = tv
	errno := gettimeofday(&tv)
	_ = errno
	if errno != 0 {
		return 0, func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	if t != nil {
		*t = Time_t(tv.Sec)
	}
	return Time_t(tv.Sec), nil
}

func setTimespec(sec int64, nsec int64) (rtimespec Timespec) {
	return Timespec{Sec: sec, Nsec: nsec}
}

func setTimeval(sec int64, usec int64) (rtimeval Timeval) {
	return Timeval{Sec: sec, Usec: usec}
}

func (iov *Iovec) SetLen(length int32) {
	if iov == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Iovec).SetLen called on nil"))
	}
	iov.Len = uint64(length)
}

func (msghdr *Msghdr) SetControllen(length int32) {
	if msghdr == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Msghdr).SetControllen called on nil"))
	}
	msghdr.Controllen = uint64(length)
}

func (cmsg *Cmsghdr) SetLen(length int32) {
	if cmsg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*Cmsghdr).SetLen called on nil"))
	}
	cmsg.Len = uint64(length)
}
