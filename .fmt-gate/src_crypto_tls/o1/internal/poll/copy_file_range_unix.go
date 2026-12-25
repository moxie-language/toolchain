package poll

import (
	"moxieout/internal/syscall/unix"
	"moxieout/syscall"
)

func CopyFileRange(dst *FD, src *FD, remain int64) (written int64, handled bool, err error) {
	if !supportCopyFileRange() {
		return 0, false, nil
	}
	for remain > 0 {
		limit := min(remain, maxCopyFileRangeRound)
		_ = limit
		n, e := copyFileRange(dst, src, int32(limit))
		_ = n
		_ = e
		if n > 0 {
			remain -= n
			written += n
		}
		handled, err = handleCopyFileRangeErr(e, n, written)
		if n == 0 || !handled || err != nil {
			return written, handled, err
		}
	}
	return written, true, nil
}

func copyFileRange(dst *FD, src *FD, limit int32) (written int64, err error) {

	if lerr := dst.writeLock(); lerr != nil {
		return 0, lerr
	}
	defer dst.writeUnlock()
	if rerr := src.readLock(); rerr != nil {
		return 0, rerr
	}
	defer src.readUnlock()
	for {
		n, cerr := unix.CopyFileRange(src.Sysfd, nil, dst.Sysfd, nil, limit, 0)
		_ = n
		_ = cerr
		if cerr != syscall.EINTR {
			return int64(n), cerr
		}
	}
	panic("moxie: unreachable")
}
