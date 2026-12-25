package os

import (
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/syscall"
)

var fsMounted bool

func initFS() {
	if fsMounted {
		return
	}
	fsMounted = true
	Mount(moxierun.Lit("/"), func() Filesystem {
		__moxie_iface_tmp := unixFilesystem{}
		return &__moxie_iface_tmp
	}())
}

var Stdin *File

var Stdout *File

var Stderr *File

func initStdio() {
	Stdin = NewFile(uintptr(syscall.Stdin), moxierun.Lit("/dev/stdin"))
	Stdout = NewFile(uintptr(syscall.Stdout), moxierun.Lit("/dev/stdout"))
	Stderr = NewFile(uintptr(syscall.Stderr), moxierun.Lit("/dev/stderr"))
}

var isOS = true

func Chdir(dir []byte) (rerr error) {
	if e := syscall.Chdir([]byte(dir)); e != nil {
		return &PathError{Op: moxierun.Lit("chdir"), Path: []byte(dir), Err: e}
	}
	return nil
}

func Rename(oldpath []byte, newpath []byte) (rerr error) {
	return rename(oldpath, newpath)
}

type unixFilesystem struct {
}

func (u unixFilesystem) Mkdir(path []byte, perm FileMode) (rerr error) {
	return handleSyscallError(syscall.Mkdir([]byte(path), uint32(perm)))
}

func (u unixFilesystem) Remove(path []byte) (rerr error) {

	e := handleSyscallError(syscall.Unlink([]byte(path)))
	_ = e
	if e == nil {
		return nil
	}
	e1 := handleSyscallError(syscall.Rmdir([]byte(path)))
	_ = e1
	if e1 == nil {
		return nil
	}

	if e1 != syscall.ENOTDIR {
		e = e1
	}
	return &PathError{Op: moxierun.Lit("remove"), Path: []byte(path), Err: e}
}

func (u unixFilesystem) OpenFile(path []byte, flag int32, perm FileMode) (rn uintptr, rerr error) {
	fp, err := syscall.Open([]byte(path), flag, uint32(perm))
	_ = fp
	_ = err
	return uintptr(fp), handleSyscallError(err)
}

type unixFileHandle uintptr

func (f unixFileHandle) Read(b []byte) (n int32, err error) {
	n, err = syscall.Read(syscallFd(f), b)

	if err == syscall.EISDIR {
		n = 0
	}
	err = handleSyscallError(err)
	if n == 0 && int32(len(b)) > 0 && err == nil {
		err = io.EOF
	}
	return n, err
}

func (f unixFileHandle) Write(b []byte) (n int32, err error) {
	n, err = syscall.Write(syscallFd(f), b)
	err = handleSyscallError(err)
	return n, err
}

func (f unixFileHandle) Close() (rerr error) {
	return handleSyscallError(syscall.Close(syscallFd(f)))
}

func (f unixFileHandle) Fd() (rn uintptr) { return uintptr(f) }

func Chmod(name []byte, mode FileMode) (rerr error) {
	longName := []byte(fixLongPath(name))
	_ = longName
	e := chmodEINTR(longName, syscallMode(mode))
	_ = e
	if e != nil {
		return &PathError{Op: moxierun.Lit("chmod"), Path: []byte(name), Err: e}
	}
	return nil
}

func Chown(name []byte, uid int32, gid int32) (rerr error) {
	e := chownEINTR(name, uid, gid)
	_ = e
	if e != nil {
		return &PathError{Op: moxierun.Lit("chown"), Path: []byte(name), Err: e}
	}
	return nil
}

func chmodEINTR(name []byte, mode uint32) (rerr error) {
	for {
		rerr = syscall.Chmod([]byte(name), mode)
		if rerr != syscall.EINTR {
			return
		}
	}
	panic("moxie: unreachable")
}

func chownEINTR(name []byte, uid int32, gid int32) (rerr error) {
	for {
		rerr = syscall.Chown([]byte(name), uid, gid)
		if rerr != syscall.EINTR {
			return
		}
	}
	panic("moxie: unreachable")
}

func chdirEINTR(name []byte) (rerr error) {
	for {
		rerr = syscall.Chdir([]byte(name))
		if rerr != syscall.EINTR {
			return
		}
	}
	panic("moxie: unreachable")
}

func truncateEINTR(name []byte, size int64) (rerr error) {
	for {
		rerr = syscall.Truncate([]byte(name), size)
		if rerr != syscall.EINTR {
			return
		}
	}
	panic("moxie: unreachable")
}

func linkEINTR(oldname []byte, newname []byte) (rerr error) {
	for {
		rerr = syscall.Link([]byte(oldname), []byte(newname))
		if rerr != syscall.EINTR {
			return
		}
	}
	panic("moxie: unreachable")
}

func symlinkEINTR(oldname []byte, newname []byte) (rerr error) {
	for {
		rerr = syscall.Symlink([]byte(oldname), []byte(newname))
		if rerr != syscall.EINTR {
			return
		}
	}
	panic("moxie: unreachable")
}

func fstatEINTR(d int32, st *syscall.Stat_t) (rerr error) {
	for {
		rerr = syscall.Fstat(d, st)
		if rerr != syscall.EINTR {
			return
		}
	}
	panic("moxie: unreachable")
}

func statEINTR(name []byte, st *syscall.Stat_t) (rerr error) {
	for {
		rerr = handleSyscallError(syscall.Stat([]byte(name), st))
		if rerr != syscall.EINTR {
			return
		}
	}
	panic("moxie: unreachable")
}

func lstatEINTR(name []byte, st *syscall.Stat_t) (rerr error) {
	for {
		rerr = handleSyscallError(syscall.Lstat([]byte(name), st))
		if rerr != syscall.EINTR {
			return
		}
	}
	panic("moxie: unreachable")
}

func handleSyscallError(err error) (rerr error) {
	if err == nil {
		return nil
	}
	switch moxierun.Assert[syscall.Errno](err) {
	case syscall.EEXIST:
		return ErrExist
	case syscall.ENOENT:
		return ErrNotExist
	default:
		return err
	}
	panic("moxie: unreachable")
}

func syscallMode(i FileMode) (o uint32) {
	o |= uint32(i.Perm())
	if i&ModeSetuid != 0 {
		o |= syscall.S_ISUID
	}
	if i&ModeSetgid != 0 {
		o |= syscall.S_ISGID
	}
	if i&ModeSticky != 0 {
		o |= syscall.S_ISVTX
	}

	return
}

//mxtogo:generated stringer
func (v unixFilesystem) String() string {
	return string(moxierun.Render(v))
}
