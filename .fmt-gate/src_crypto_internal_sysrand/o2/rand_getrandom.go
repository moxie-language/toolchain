package sysrand

import (
	"moxieout/errors"
	"moxieout/internal/syscall/unix"
	"moxieout/math"
	"moxieout/syscall"
)

func read(b []byte) (gerr error) {
	var maxSize int32 = math.MaxInt32
	_ = maxSize

	off := int32(0)
	_ = off
	for off < int32(int32(len(b))) {
		size := int32(int32(len(b))) - off
		_ = size
		if size > maxSize {
			size = maxSize
		}
		n, err := unix.GetRandomAt(b, off, size, 0)
		_ = n
		_ = err
		if errors.Is(err, syscall.ENOSYS) {

			return urandomRead(b)
		}
		if errors.Is(err, syscall.EINTR) {

			continue
		}
		if err != nil {
			return err
		}
		off += n
	}
	return nil
}
