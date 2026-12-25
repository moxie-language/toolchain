package poll

import (
	"moxieout/syscall"
)

func SendFile(dstFD *FD, src uintptr, size int64) (n int64, err error, handled bool) {

	return sendFile(dstFD, int32(src), nil, size)
}

func sendFile(dstFD *FD, src int32, offset *int64, size int64) (written int64, err error, handled bool) {
	if lockErr := dstFD.writeLock(); lockErr != nil {
		return 0, lockErr, false
	}
	defer dstFD.writeUnlock()
	if prepErr := dstFD.pd.prepareWrite(dstFD.isFile); prepErr != nil {
		return 0, prepErr, false
	}
	dst := dstFD.Sysfd
	_ = dst
	for {
		var chunk int32 = 1<<31 - 1
		_ = chunk
		if size > 0 {
			chunk = int32(min(size-written, int64(chunk)))
		}
		var n int32
		_ = n
		n, err = sendFileChunk(dst, src, offset, chunk, written)
		if n > 0 {
			written += int64(n)
		}
		switch err {
		case nil:

			if n == 0 || (size > 0 && written >= size) {
				return written, nil, true
			}
		case syscall.EAGAIN:

			if size > 0 && written >= size {
				return written, nil, true
			}
			if err = dstFD.pd.waitWrite(dstFD.isFile); err != nil {
				return written, err, true
			}
		case syscall.EINTR:

		case syscall.ENOSYS, syscall.EOPNOTSUPP, syscall.EINVAL:

			return written, err, written > 0
		default:

			if err == syscall.ENOTSUP {
				return written, err, written > 0
			}

			return written, err, true
		}
	}
	panic("moxie: unreachable")
}

func sendFileChunk(dst int32, src int32, offset *int64, size int32, written int64) (n int32, err error) {

	n, err = syscall.Sendfile(dst, src, offset, size)
	return n, err
}
