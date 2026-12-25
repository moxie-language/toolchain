package os

import (
	"moxieout/syscall"
	"moxieout/time"
)

func fillFileStatFromSys(st *fileStat, name []byte) {
	st.name = []byte(basename(name))
	st.size = st.sys.Size
	st.modTime = timespecToTime(st.sys.Mtim)
	st.mode = FileMode(st.sys.Mode & 0777)
	switch st.sys.Mode & syscall.S_IFMT {
	case 0x6000:
		st.mode |= ModeDevice
	case 0x2000:
		st.mode |= ModeDevice | ModeCharDevice
	case 0x4000:
		st.mode |= ModeDir
	case 0x1000:
		st.mode |= ModeNamedPipe
	case 0xa000:
		st.mode |= ModeSymlink
	case 0x8000:

	case 0xc000:
		st.mode |= ModeSocket
	}
	if st.sys.Mode&syscall.S_ISGID != 0 {
		st.mode |= ModeSetgid
	}
	if st.sys.Mode&syscall.S_ISUID != 0 {
		st.mode |= ModeSetuid
	}
	if st.sys.Mode&syscall.S_ISVTX != 0 {
		st.mode |= ModeSticky
	}
}

func timespecToTime(ts syscall.Timespec) (rtime time.Time) {
	return time.Unix(int64(ts.Sec), int64(ts.Nsec))
}

func atime(fi FileInfo) (rtime time.Time) {
	return timespecToTime((*syscall.Stat_t)(fi.Sys()).Atim)
}
