package unix

import (
	"moxieout/syscall"
	"unsafe"
)

func Unlinkat(dirfd int32, path []byte, flags int32) (rerr error) {
	pb, err := syscall.ByteSliceFromString([]byte(path))
	_ = pb
	_ = err
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall(unlinkatTrap, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(pb))), uintptr(flags))
	_ = errno
	if errno != 0 {
		return func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return nil
}

func Openat(dirfd int32, path []byte, flags int32, perm uint32) (out int32, rerr error) {
	pb, err := syscall.ByteSliceFromString([]byte(path))
	_ = pb
	_ = err
	if err != nil {
		return 0, err
	}
	fd, _, errno := syscall.Syscall6(openatTrap, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(pb))), uintptr(flags), uintptr(perm), 0, 0)
	_ = fd
	_ = errno
	if errno != 0 {
		return 0, func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return int32(fd), nil
}

func Readlinkat(dirfd int32, path []byte, buf []byte) (out int32, rerr error) {
	p0b, err := syscall.ByteSliceFromString([]byte(path))
	_ = p0b
	_ = err
	if err != nil {
		return 0, err
	}
	var p1 unsafe.Pointer
	_ = p1
	if int32(len(buf)) > 0 {
		p1 = unsafe.Pointer(&buf[0])
	} else {
		p1 = unsafe.Pointer(&_zero)
	}
	n, _, errno := syscall.Syscall6(readlinkatTrap, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(p0b))), uintptr(p1), uintptr(int32(len(buf))), 0, 0)
	_ = n
	_ = errno
	if errno != 0 {
		return 0, func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return int32(n), nil
}

func Mkdirat(dirfd int32, path []byte, mode uint32) (rerr error) {
	pb, err := syscall.ByteSliceFromString([]byte(path))
	_ = pb
	_ = err
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(mkdiratTrap, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(pb))), uintptr(mode), 0, 0, 0)
	_ = errno
	if errno != 0 {
		return func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return nil
}

func Fchmodat(dirfd int32, path []byte, mode uint32, flags int32) (rerr error) {
	pb, err := syscall.ByteSliceFromString([]byte(path))
	_ = pb
	_ = err
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(fchmodatTrap, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(pb))), uintptr(mode), uintptr(flags), 0, 0)
	_ = errno
	if errno != 0 {
		return func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return nil
}

func Fchownat(dirfd int32, path []byte, uid int32, gid int32, flags int32) (rerr error) {
	pb, err := syscall.ByteSliceFromString([]byte(path))
	_ = pb
	_ = err
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(fchownatTrap, uintptr(dirfd), uintptr(unsafe.Pointer(unsafe.SliceData(pb))), uintptr(uid), uintptr(gid), uintptr(flags), 0)
	_ = errno
	if errno != 0 {
		return func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return nil
}

func Renameat(olddirfd int32, oldpath []byte, newdirfd int32, newpath []byte) (rerr error) {
	oldpb, err := syscall.ByteSliceFromString([]byte(oldpath))
	_ = oldpb
	_ = err
	if err != nil {
		return err
	}
	newpb, err := syscall.ByteSliceFromString([]byte(newpath))
	_ = newpb
	_ = err
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(renameatTrap, uintptr(olddirfd), uintptr(unsafe.Pointer(unsafe.SliceData(oldpb))), uintptr(newdirfd), uintptr(unsafe.Pointer(unsafe.SliceData(newpb))), 0, 0)
	_ = errno
	if errno != 0 {
		return func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return nil
}

func Linkat(olddirfd int32, oldpath []byte, newdirfd int32, newpath []byte, flag int32) (rerr error) {
	oldpb, err := syscall.ByteSliceFromString([]byte(oldpath))
	_ = oldpb
	_ = err
	if err != nil {
		return err
	}
	newpb, err := syscall.ByteSliceFromString([]byte(newpath))
	_ = newpb
	_ = err
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(linkatTrap, uintptr(olddirfd), uintptr(unsafe.Pointer(unsafe.SliceData(oldpb))), uintptr(newdirfd), uintptr(unsafe.Pointer(unsafe.SliceData(newpb))), uintptr(flag), 0)
	_ = errno
	if errno != 0 {
		return func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return nil
}

func Symlinkat(oldpath []byte, newdirfd int32, newpath []byte) (rerr error) {
	oldpb, err := syscall.ByteSliceFromString([]byte(oldpath))
	_ = oldpb
	_ = err
	if err != nil {
		return err
	}
	newpb, err := syscall.ByteSliceFromString([]byte(newpath))
	_ = newpb
	_ = err
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall(symlinkatTrap, uintptr(unsafe.Pointer(unsafe.SliceData(oldpb))), uintptr(newdirfd), uintptr(unsafe.Pointer(unsafe.SliceData(newpb))))
	_ = errno
	if errno != 0 {
		return func() error {
			__moxie_iface := errno
			return &__moxie_iface
		}()
	}
	return nil
}
