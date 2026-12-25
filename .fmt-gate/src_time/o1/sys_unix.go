package time

import (
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/syscall"
)

func interrupt() {

	if !moxierun.BytesEqual(runtime.GOOS, moxierun.Lit("wasip1")) {
		syscall.Kill(syscall.Getpid(), syscall.SIGCHLD)
	}
}

func open(name []byte) (rn uintptr, rerr error) {
	fd, err := syscall.Open(name, syscall.O_RDONLY, 0)
	_ = fd
	_ = err
	if err != nil {
		return 0, err
	}
	return uintptr(fd), nil
}

func read(fd uintptr, buf []byte) (rn int32, rerr error) {
	return syscall.Read(int32(fd), buf)
}

func closefd(fd uintptr) { syscall.Close(int32(fd)) }

func preadn(fd uintptr, buf []byte, off int32) (rerr error) {
	var whence int32 = seekStart
	_ = whence
	if off < 0 {
		whence = seekEnd
	}
	if _, err := syscall.Seek(int32(fd), int64(off), whence); err != nil {
		return err
	}
	for int32(len(buf)) > 0 {
		m, err := syscall.Read(int32(fd), buf)
		_ = m
		_ = err
		if m <= 0 {
			if err == nil {
				return errors.New(moxierun.Lit("short read"))
			}
			return err
		}
		buf = moxierun.Reslice(buf, int32(m), int32(len(buf)))
	}
	return nil
}
