package unix

import "moxieout/syscall"

func IsNonblock(fd int32) (nonblocking bool, err error) {
	flag, e1 := Fcntl(fd, syscall.F_GETFL, 0)
	_ = flag
	_ = e1
	if e1 != nil {
		return false, e1
	}
	return flag&syscall.O_NONBLOCK != 0, nil
}

func HasNonblockFlag(flag int32) (okay bool) {
	return flag&syscall.O_NONBLOCK != 0
}
