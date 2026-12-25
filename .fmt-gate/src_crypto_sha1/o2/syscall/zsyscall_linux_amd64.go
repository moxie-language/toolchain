package syscall

import "unsafe"

func faccessat(dirfd int32, path []byte, mode uint32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_FACCESSAT, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(mode))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func faccessat2(dirfd int32, path []byte, mode uint32, flags int32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall6(_SYS_faccessat2, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(mode), uintptr(flags), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func fchmodat(dirfd int32, path []byte, mode uint32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_FCHMODAT, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(mode))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func fchmodat2(dirfd int32, path []byte, mode uint32, flags int32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall6(_SYS_fchmodat2, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(mode), uintptr(flags), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func linkat(olddirfd int32, oldpath []byte, newdirfd int32, newpath []byte, flags int32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(oldpath))
	if err != nil {
		return
	}
	var _b1 []byte
	_ = _b1
	_b1, err = ByteSliceFromString([]byte(newpath))
	if err != nil {
		return
	}
	_, _, e1 := Syscall6(SYS_LINKAT, uintptr(olddirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(newdirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b1))), uintptr(flags), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func openat(dirfd int32, path []byte, flags int32, mode uint32) (fd int32, err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return fd, err
	}
	r0, _, e1 := Syscall6(SYS_OPENAT, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(flags), uintptr(mode), 0, 0)
	_ = r0
	_ = e1
	fd = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return fd, err
}

func pipe2(p *int32, flags int32) (err error) {
	_, _, e1 := RawSyscall(SYS_PIPE2, uintptr(unsafe.Pointer(p)), uintptr(flags), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func readlinkat(dirfd int32, path []byte, buf []byte) (n int32, err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return n, err
	}
	var _p1 unsafe.Pointer
	_ = _p1
	if int32(len(buf)) > 0 {
		_p1 = unsafe.Pointer(&buf[0])
	} else {
		_p1 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := Syscall6(SYS_READLINKAT, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(_p1), uintptr(int32(len(buf))), 0, 0)
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func symlinkat(oldpath []byte, newdirfd int32, newpath []byte) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(oldpath))
	if err != nil {
		return
	}
	var _b1 []byte
	_ = _b1
	_b1, err = ByteSliceFromString([]byte(newpath))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_SYMLINKAT, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(newdirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b1))))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func unlinkat(dirfd int32, path []byte, flags int32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_UNLINKAT, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(flags))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func utimensat(dirfd int32, path []byte, times *Timespec, flag int32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall6(SYS_UTIMENSAT, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(unsafe.Pointer(times)), uintptr(flag), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Getcwd(buf []byte) (n int32, err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(buf)) > 0 {
		_p0 = unsafe.Pointer(&buf[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := Syscall(SYS_GETCWD, uintptr(_p0), uintptr(int32(len(buf))), 0)
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func wait4(pid int32, wstatus *_C_int, options int32, rusage *Rusage) (wpid int32, err error) {
	r0, _, e1 := Syscall6(SYS_WAIT4, uintptr(pid), uintptr(unsafe.Pointer(wstatus)), uintptr(options), uintptr(unsafe.Pointer(rusage)), 0, 0)
	_ = r0
	_ = e1
	wpid = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return wpid, err
}

func ptrace(request int32, pid int32, addr uintptr, data uintptr) (err error) {
	_, _, e1 := Syscall6(SYS_PTRACE, uintptr(request), uintptr(pid), uintptr(addr), uintptr(data), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func ptracePtr(request int32, pid int32, addr uintptr, data unsafe.Pointer) (err error) {
	_, _, e1 := Syscall6(SYS_PTRACE, uintptr(request), uintptr(pid), uintptr(addr), uintptr(data), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func reboot(magic1 uint32, magic2 uint32, cmd int32, arg []byte) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(arg))
	if err != nil {
		return
	}
	_, _, e1 := Syscall6(SYS_REBOOT, uintptr(magic1), uintptr(magic2), uintptr(cmd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func mount(source []byte, target []byte, fstype []byte, flags uintptr, data *byte) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(source))
	if err != nil {
		return
	}
	var _b1 []byte
	_ = _b1
	_b1, err = ByteSliceFromString([]byte(target))
	if err != nil {
		return
	}
	var _b2 []byte
	_ = _b2
	_b2, err = ByteSliceFromString([]byte(fstype))
	if err != nil {
		return
	}
	_, _, e1 := Syscall6(SYS_MOUNT, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(unsafe.Pointer(unsafe.SliceData(_b1))), uintptr(unsafe.Pointer(unsafe.SliceData(_b2))), uintptr(flags), uintptr(unsafe.Pointer(data)), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Acct(path []byte) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_ACCT, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Chdir(path []byte) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_CHDIR, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Chroot(path []byte) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_CHROOT, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Close(fd int32) (err error) {
	_, _, e1 := Syscall(SYS_CLOSE, uintptr(fd), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Dup(oldfd int32) (fd int32, err error) {
	r0, _, e1 := Syscall(SYS_DUP, uintptr(oldfd), 0, 0)
	_ = r0
	_ = e1
	fd = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return fd, err
}

func Dup3(oldfd int32, newfd int32, flags int32) (err error) {
	_, _, e1 := Syscall(SYS_DUP3, uintptr(oldfd), uintptr(newfd), uintptr(flags))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func EpollCreate1(flag int32) (fd int32, err error) {
	r0, _, e1 := RawSyscall(SYS_EPOLL_CREATE1, uintptr(flag), 0, 0)
	_ = r0
	_ = e1
	fd = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return fd, err
}

func EpollCtl(epfd int32, op int32, fd int32, event *EpollEvent) (err error) {
	_, _, e1 := RawSyscall6(SYS_EPOLL_CTL, uintptr(epfd), uintptr(op), uintptr(fd), uintptr(unsafe.Pointer(event)), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Fallocate(fd int32, mode uint32, off int64, nbytes int64) (err error) {
	_, _, e1 := Syscall6(SYS_FALLOCATE, uintptr(fd), uintptr(mode), uintptr(off), uintptr(nbytes), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Fchdir(fd int32) (err error) {
	_, _, e1 := Syscall(SYS_FCHDIR, uintptr(fd), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Fchmod(fd int32, mode uint32) (err error) {
	_, _, e1 := Syscall(SYS_FCHMOD, uintptr(fd), uintptr(mode), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Fchownat(dirfd int32, path []byte, uid int32, gid int32, flags int32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall6(SYS_FCHOWNAT, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(uid), uintptr(gid), uintptr(flags), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func fcntl(fd int32, cmd int32, arg int32) (val int32, err error) {
	r0, _, e1 := Syscall(SYS_FCNTL, uintptr(fd), uintptr(cmd), uintptr(arg))
	_ = r0
	_ = e1
	val = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return val, err
}

func Fdatasync(fd int32) (err error) {
	_, _, e1 := Syscall(SYS_FDATASYNC, uintptr(fd), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Flock(fd int32, how int32) (err error) {
	_, _, e1 := Syscall(SYS_FLOCK, uintptr(fd), uintptr(how), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Fsync(fd int32) (err error) {
	_, _, e1 := Syscall(SYS_FSYNC, uintptr(fd), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Getdents(fd int32, buf []byte) (n int32, err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(buf)) > 0 {
		_p0 = unsafe.Pointer(&buf[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := Syscall(SYS_GETDENTS64, uintptr(fd), uintptr(_p0), uintptr(int32(len(buf))))
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func Getpgid(pid int32) (pgid int32, err error) {
	r0, _, e1 := RawSyscall(SYS_GETPGID, uintptr(pid), 0, 0)
	_ = r0
	_ = e1
	pgid = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return pgid, err
}

func Getpid() (pid int32) {
	r0, _ := rawSyscallNoError(SYS_GETPID, 0, 0, 0)
	_ = r0
	pid = int32(r0)
	return
}

func Getppid() (ppid int32) {
	r0, _ := rawSyscallNoError(SYS_GETPPID, 0, 0, 0)
	_ = r0
	ppid = int32(r0)
	return
}

func Getpriority(which int32, who int32) (prio int32, err error) {
	r0, _, e1 := Syscall(SYS_GETPRIORITY, uintptr(which), uintptr(who), 0)
	_ = r0
	_ = e1
	prio = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return prio, err
}

func Getrusage(who int32, rusage *Rusage) (err error) {
	_, _, e1 := RawSyscall(SYS_GETRUSAGE, uintptr(who), uintptr(unsafe.Pointer(rusage)), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Gettid() (tid int32) {
	r0, _ := rawSyscallNoError(SYS_GETTID, 0, 0, 0)
	_ = r0
	tid = int32(r0)
	return
}

func Getxattr(path []byte, attr []byte, dest []byte) (sz int32, err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return sz, err
	}
	var _b1 []byte
	_ = _b1
	_b1, err = ByteSliceFromString([]byte(attr))
	if err != nil {
		return sz, err
	}
	var _p2 unsafe.Pointer
	_ = _p2
	if int32(len(dest)) > 0 {
		_p2 = unsafe.Pointer(&dest[0])
	} else {
		_p2 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := Syscall6(SYS_GETXATTR, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(unsafe.Pointer(unsafe.SliceData(_b1))), uintptr(_p2), uintptr(int32(len(dest))), 0, 0)
	_ = r0
	_ = e1
	sz = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return sz, err
}

func InotifyAddWatch(fd int32, pathname []byte, maskv uint32) (watchdesc int32, err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(pathname))
	if err != nil {
		return watchdesc, err
	}
	r0, _, e1 := Syscall(SYS_INOTIFY_ADD_WATCH, uintptr(fd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(maskv))
	_ = r0
	_ = e1
	watchdesc = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return watchdesc, err
}

func InotifyInit1(flags int32) (fd int32, err error) {
	r0, _, e1 := RawSyscall(SYS_INOTIFY_INIT1, uintptr(flags), 0, 0)
	_ = r0
	_ = e1
	fd = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return fd, err
}

func InotifyRmWatch(fd int32, watchdesc uint32) (success int32, err error) {
	r0, _, e1 := RawSyscall(SYS_INOTIFY_RM_WATCH, uintptr(fd), uintptr(watchdesc), 0)
	_ = r0
	_ = e1
	success = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return success, err
}

func Kill(pid int32, sig Signal) (err error) {
	_, _, e1 := RawSyscall(SYS_KILL, uintptr(pid), uintptr(sig), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Klogctl(typ int32, buf []byte) (n int32, err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(buf)) > 0 {
		_p0 = unsafe.Pointer(&buf[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := Syscall(SYS_SYSLOG, uintptr(typ), uintptr(_p0), uintptr(int32(len(buf))))
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func Listxattr(path []byte, dest []byte) (sz int32, err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return sz, err
	}
	var _p1 unsafe.Pointer
	_ = _p1
	if int32(len(dest)) > 0 {
		_p1 = unsafe.Pointer(&dest[0])
	} else {
		_p1 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := Syscall(SYS_LISTXATTR, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(_p1), uintptr(int32(len(dest))))
	_ = r0
	_ = e1
	sz = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return sz, err
}

func Mkdirat(dirfd int32, path []byte, mode uint32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_MKDIRAT, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(mode))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Mknodat(dirfd int32, path []byte, mode uint32, dev int32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall6(SYS_MKNODAT, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(mode), uintptr(dev), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Nanosleep(time *Timespec, leftover *Timespec) (err error) {
	_, _, e1 := Syscall(SYS_NANOSLEEP, uintptr(unsafe.Pointer(time)), uintptr(unsafe.Pointer(leftover)), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func PivotRoot(newroot []byte, putold []byte) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(newroot))
	if err != nil {
		return
	}
	var _b1 []byte
	_ = _b1
	_b1, err = ByteSliceFromString([]byte(putold))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_PIVOT_ROOT, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(unsafe.Pointer(unsafe.SliceData(_b1))), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func prlimit1(pid int32, resource int32, newlimit *Rlimit, old *Rlimit) (err error) {
	_, _, e1 := RawSyscall6(SYS_PRLIMIT64, uintptr(pid), uintptr(resource), uintptr(unsafe.Pointer(newlimit)), uintptr(unsafe.Pointer(old)), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func read(fd int32, p []byte) (n int32, err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(p)) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := Syscall(SYS_READ, uintptr(fd), uintptr(_p0), uintptr(int32(len(p))))
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func Removexattr(path []byte, attr []byte) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	var _b1 []byte
	_ = _b1
	_b1, err = ByteSliceFromString([]byte(attr))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_REMOVEXATTR, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(unsafe.Pointer(unsafe.SliceData(_b1))), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Setdomainname(p []byte) (err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(p)) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	_, _, e1 := Syscall(SYS_SETDOMAINNAME, uintptr(_p0), uintptr(int32(len(p))), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Sethostname(p []byte) (err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(p)) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	_, _, e1 := Syscall(SYS_SETHOSTNAME, uintptr(_p0), uintptr(int32(len(p))), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Setpgid(pid int32, pgid int32) (err error) {
	_, _, e1 := RawSyscall(SYS_SETPGID, uintptr(pid), uintptr(pgid), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Setsid() (pid int32, err error) {
	r0, _, e1 := RawSyscall(SYS_SETSID, 0, 0, 0)
	_ = r0
	_ = e1
	pid = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return pid, err
}

func Settimeofday(tv *Timeval) (err error) {
	_, _, e1 := RawSyscall(SYS_SETTIMEOFDAY, uintptr(unsafe.Pointer(tv)), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Setpriority(which int32, who int32, prio int32) (err error) {
	_, _, e1 := Syscall(SYS_SETPRIORITY, uintptr(which), uintptr(who), uintptr(prio))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Setxattr(path []byte, attr []byte, data []byte, flags int32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	var _b1 []byte
	_ = _b1
	_b1, err = ByteSliceFromString([]byte(attr))
	if err != nil {
		return
	}
	var _p2 unsafe.Pointer
	_ = _p2
	if int32(len(data)) > 0 {
		_p2 = unsafe.Pointer(&data[0])
	} else {
		_p2 = unsafe.Pointer(&_zero)
	}
	_, _, e1 := Syscall6(SYS_SETXATTR, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(unsafe.Pointer(unsafe.SliceData(_b1))), uintptr(_p2), uintptr(int32(len(data))), uintptr(flags), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Sync() {
	Syscall(SYS_SYNC, 0, 0, 0)
	return
}

func Tee(rfd int32, wfd int32, nbytes int32, flags int32) (n int64, err error) {
	r0, _, e1 := Syscall6(SYS_TEE, uintptr(rfd), uintptr(wfd), uintptr(nbytes), uintptr(flags), 0, 0)
	_ = r0
	_ = e1
	n = int64(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func Tgkill(tgid int32, tid int32, sig Signal) (err error) {
	_, _, e1 := RawSyscall(SYS_TGKILL, uintptr(tgid), uintptr(tid), uintptr(sig))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Times(tms *Tms) (ticks uintptr, err error) {
	r0, _, e1 := RawSyscall(SYS_TIMES, uintptr(unsafe.Pointer(tms)), 0, 0)
	_ = r0
	_ = e1
	ticks = uintptr(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return ticks, err
}

func Umask(maskv int32) (oldmask int32) {
	r0, _ := rawSyscallNoError(SYS_UMASK, uintptr(maskv), 0, 0)
	_ = r0
	oldmask = int32(r0)
	return
}

func Unmount(target []byte, flags int32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(target))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_UMOUNT2, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(flags), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Unshare(flags int32) (err error) {
	_, _, e1 := Syscall(SYS_UNSHARE, uintptr(flags), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func write(fd int32, p []byte) (n int32, err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(p)) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := Syscall(SYS_WRITE, uintptr(fd), uintptr(_p0), uintptr(int32(len(p))))
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func exitThread(code int32) (err error) {
	_, _, e1 := Syscall(SYS_EXIT, uintptr(code), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func readlen(fd int32, p *byte, np int32) (n int32, err error) {
	r0, _, e1 := Syscall(SYS_READ, uintptr(fd), uintptr(unsafe.Pointer(p)), uintptr(np))
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func munmap(addr uintptr, length uintptr) (err error) {
	_, _, e1 := Syscall(SYS_MUNMAP, uintptr(addr), uintptr(length), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Madvise(b []byte, advice int32) (err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(b)) > 0 {
		_p0 = unsafe.Pointer(&b[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	_, _, e1 := Syscall(SYS_MADVISE, uintptr(_p0), uintptr(int32(len(b))), uintptr(advice))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Mprotect(b []byte, prot int32) (err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(b)) > 0 {
		_p0 = unsafe.Pointer(&b[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	_, _, e1 := Syscall(SYS_MPROTECT, uintptr(_p0), uintptr(int32(len(b))), uintptr(prot))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Mlock(b []byte) (err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(b)) > 0 {
		_p0 = unsafe.Pointer(&b[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	_, _, e1 := Syscall(SYS_MLOCK, uintptr(_p0), uintptr(int32(len(b))), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Munlock(b []byte) (err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(b)) > 0 {
		_p0 = unsafe.Pointer(&b[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	_, _, e1 := Syscall(SYS_MUNLOCK, uintptr(_p0), uintptr(int32(len(b))), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Mlockall(flags int32) (err error) {
	_, _, e1 := Syscall(SYS_MLOCKALL, uintptr(flags), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Munlockall() (err error) {
	_, _, e1 := Syscall(SYS_MUNLOCKALL, 0, 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Dup2(oldfd int32, newfd int32) (err error) {
	_, _, e1 := Syscall(SYS_DUP2, uintptr(oldfd), uintptr(newfd), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Fchown(fd int32, uid int32, gid int32) (err error) {
	_, _, e1 := Syscall(SYS_FCHOWN, uintptr(fd), uintptr(uid), uintptr(gid))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Fstat(fd int32, stat *Stat_t) (err error) {
	_, _, e1 := Syscall(SYS_FSTAT, uintptr(fd), uintptr(unsafe.Pointer(stat)), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Ftruncate(fd int32, length int64) (err error) {
	_, _, e1 := Syscall(SYS_FTRUNCATE, uintptr(fd), uintptr(length), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Getegid() (egid int32) {
	r0, _ := rawSyscallNoError(SYS_GETEGID, 0, 0, 0)
	_ = r0
	egid = int32(r0)
	return
}

func Geteuid() (euid int32) {
	r0, _ := rawSyscallNoError(SYS_GETEUID, 0, 0, 0)
	_ = r0
	euid = int32(r0)
	return
}

func Getgid() (gid int32) {
	r0, _ := rawSyscallNoError(SYS_GETGID, 0, 0, 0)
	_ = r0
	gid = int32(r0)
	return
}

func Getuid() (uid int32) {
	r0, _ := rawSyscallNoError(SYS_GETUID, 0, 0, 0)
	_ = r0
	uid = int32(r0)
	return
}

func InotifyInit() (fd int32, err error) {
	r0, _, e1 := RawSyscall(SYS_INOTIFY_INIT, 0, 0, 0)
	_ = r0
	_ = e1
	fd = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return fd, err
}

func Ioperm(from int32, num int32, on int32) (err error) {
	_, _, e1 := Syscall(SYS_IOPERM, uintptr(from), uintptr(num), uintptr(on))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Iopl(level int32) (err error) {
	_, _, e1 := Syscall(SYS_IOPL, uintptr(level), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Listen(s int32, n int32) (err error) {
	_, _, e1 := Syscall(SYS_LISTEN, uintptr(s), uintptr(n), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Pause() (err error) {
	_, _, e1 := Syscall(SYS_PAUSE, 0, 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func pread(fd int32, p []byte, offset int64) (n int32, err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(p)) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := Syscall6(SYS_PREAD64, uintptr(fd), uintptr(_p0), uintptr(int32(len(p))), uintptr(offset), 0, 0)
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func pwrite(fd int32, p []byte, offset int64) (n int32, err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(p)) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := Syscall6(SYS_PWRITE64, uintptr(fd), uintptr(_p0), uintptr(int32(len(p))), uintptr(offset), 0, 0)
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func Renameat(olddirfd int32, oldpath []byte, newdirfd int32, newpath []byte) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(oldpath))
	if err != nil {
		return
	}
	var _b1 []byte
	_ = _b1
	_b1, err = ByteSliceFromString([]byte(newpath))
	if err != nil {
		return
	}
	_, _, e1 := Syscall6(SYS_RENAMEAT, uintptr(olddirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(newdirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b1))), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Seek(fd int32, offset int64, whence int32) (off int64, err error) {
	r0, _, e1 := Syscall(SYS_LSEEK, uintptr(fd), uintptr(offset), uintptr(whence))
	_ = r0
	_ = e1
	off = int64(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return off, err
}

func sendfile(outfd int32, infd int32, offset *int64, count int32) (written int32, err error) {
	r0, _, e1 := Syscall6(SYS_SENDFILE, uintptr(outfd), uintptr(infd), uintptr(unsafe.Pointer(offset)), uintptr(count), 0, 0)
	_ = r0
	_ = e1
	written = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return written, err
}

func Setfsgid(gid int32) (err error) {
	_, _, e1 := Syscall(SYS_SETFSGID, uintptr(gid), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Setfsuid(uid int32) (err error) {
	_, _, e1 := Syscall(SYS_SETFSUID, uintptr(uid), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Shutdown(fd int32, how int32) (err error) {
	_, _, e1 := Syscall(SYS_SHUTDOWN, uintptr(fd), uintptr(how), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Splice(rfd int32, roff *int64, wfd int32, woff *int64, nbytes int32, flags int32) (n int64, err error) {
	r0, _, e1 := Syscall6(SYS_SPLICE, uintptr(rfd), uintptr(unsafe.Pointer(roff)), uintptr(wfd), uintptr(unsafe.Pointer(woff)), uintptr(nbytes), uintptr(flags))
	_ = r0
	_ = e1
	n = int64(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func SyncFileRange(fd int32, off int64, n int64, flags int32) (err error) {
	_, _, e1 := Syscall6(SYS_SYNC_FILE_RANGE, uintptr(fd), uintptr(off), uintptr(n), uintptr(flags), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Truncate(path []byte, length int64) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_TRUNCATE, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(length), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func accept4(s int32, rsa []byte, addrlen *_Socklen, flags int32) (fd int32, err error) {
	r0, _, e1 := Syscall6(SYS_ACCEPT4, uintptr(s), uintptr(abiBufferOf(rsa)), uintptr(unsafe.Pointer(addrlen)), uintptr(flags), 0, 0)
	_ = r0
	_ = e1
	fd = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return fd, err
}

func bind(s int32, addr unsafe.Pointer, addrlen _Socklen) (err error) {
	_, _, e1 := Syscall(SYS_BIND, uintptr(s), uintptr(addr), uintptr(addrlen))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func connect(s int32, addr unsafe.Pointer, addrlen _Socklen) (err error) {
	_, _, e1 := Syscall(SYS_CONNECT, uintptr(s), uintptr(addr), uintptr(addrlen))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func fstatat(fd int32, path []byte, stat *Stat_t, flags int32) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall6(SYS_NEWFSTATAT, uintptr(fd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(unsafe.Pointer(stat)), uintptr(flags), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func getgroups(n int32, list *_Gid_t) (nn int32, err error) {
	r0, _, e1 := RawSyscall(SYS_GETGROUPS, uintptr(n), uintptr(unsafe.Pointer(list)), 0)
	_ = r0
	_ = e1
	nn = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return nn, err
}

func getsockopt(s int32, level int32, name int32, val unsafe.Pointer, vallen *_Socklen) (err error) {
	_, _, e1 := Syscall6(SYS_GETSOCKOPT, uintptr(s), uintptr(level), uintptr(name), uintptr(val), uintptr(unsafe.Pointer(vallen)), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func setsockopt(s int32, level int32, name int32, val unsafe.Pointer, vallen uintptr) (err error) {
	_, _, e1 := Syscall6(SYS_SETSOCKOPT, uintptr(s), uintptr(level), uintptr(name), uintptr(val), uintptr(vallen), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func socket(domain int32, typ int32, proto int32) (fd int32, err error) {
	r0, _, e1 := RawSyscall(SYS_SOCKET, uintptr(domain), uintptr(typ), uintptr(proto))
	_ = r0
	_ = e1
	fd = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return fd, err
}

func socketpair(domain int32, typ int32, proto int32, fd *int32) (err error) {
	_, _, e1 := RawSyscall6(SYS_SOCKETPAIR, uintptr(domain), uintptr(typ), uintptr(proto), uintptr(unsafe.Pointer(fd)), 0, 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func getpeername(fd int32, rsa []byte, addrlen *_Socklen) (err error) {
	_, _, e1 := RawSyscall(SYS_GETPEERNAME, uintptr(fd), uintptr(abiBufferOf(rsa)), uintptr(unsafe.Pointer(addrlen)))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func getsockname(fd int32, rsa []byte, addrlen *_Socklen) (err error) {
	_, _, e1 := RawSyscall(SYS_GETSOCKNAME, uintptr(fd), uintptr(abiBufferOf(rsa)), uintptr(unsafe.Pointer(addrlen)))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func recvfrom(fd int32, p []byte, flags int32, from []byte, fromlen *_Socklen) (n int32, err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(p)) > 0 {
		_p0 = unsafe.Pointer(&p[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := Syscall6(SYS_RECVFROM, uintptr(fd), uintptr(_p0), uintptr(int32(len(p))), uintptr(flags), uintptr(abiBufferOf(from)), uintptr(unsafe.Pointer(fromlen)))
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func sendto(s int32, buf []byte, flags int32, to unsafe.Pointer, addrlen _Socklen) (err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(buf)) > 0 {
		_p0 = unsafe.Pointer(&buf[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	_, _, e1 := Syscall6(SYS_SENDTO, uintptr(s), uintptr(_p0), uintptr(int32(len(buf))), uintptr(flags), uintptr(to), uintptr(addrlen))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func recvmsg(s int32, msg *Msghdr, flags int32) (n int32, err error) {
	r0, _, e1 := Syscall(SYS_RECVMSG, uintptr(s), uintptr(unsafe.Pointer(msg)), uintptr(flags))
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func sendmsg(s int32, msg *Msghdr, flags int32) (n int32, err error) {
	r0, _, e1 := Syscall(SYS_SENDMSG, uintptr(s), uintptr(unsafe.Pointer(msg)), uintptr(flags))
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func mmap(addr uintptr, length uintptr, prot int32, flags int32, fd int32, offset int64) (xaddr uintptr, err error) {
	r0, _, e1 := Syscall6(SYS_MMAP, uintptr(addr), uintptr(length), uintptr(prot), uintptr(flags), uintptr(fd), uintptr(offset))
	_ = r0
	_ = e1
	xaddr = uintptr(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return xaddr, err
}

func EpollWait(epfd int32, events []EpollEvent, msec int32) (n int32, err error) {
	var _p0 unsafe.Pointer
	_ = _p0
	if int32(len(events)) > 0 {
		_p0 = unsafe.Pointer(&events[0])
	} else {
		_p0 = unsafe.Pointer(&_zero)
	}
	r0, _, e1 := Syscall6(SYS_EPOLL_WAIT, uintptr(epfd), uintptr(_p0), uintptr(int32(len(events))), uintptr(msec), 0, 0)
	_ = r0
	_ = e1
	n = int32(r0)
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return n, err
}

func futimesat(dirfd int32, path []byte, times *Timeval) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_FUTIMESAT, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(unsafe.Pointer(times)))
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Utime(path []byte, buf *Utimbuf) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_UTIME, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(unsafe.Pointer(buf)), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func utimes(path []byte, times *Timeval) (err error) {
	var _b0 []byte
	_ = _b0
	_b0, err = ByteSliceFromString([]byte(path))
	if err != nil {
		return
	}
	_, _, e1 := Syscall(SYS_UTIMES, uintptr(unsafe.Pointer(unsafe.SliceData(_b0))), uintptr(unsafe.Pointer(times)), 0)
	_ = e1
	if e1 != 0 {
		err = errnoErr(e1)
	}
	return
}
