package unix

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func RecvfromInet4(fd int32, p []byte, flags int32, from *syscall.SockaddrInet4) (n int32, err error) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname RecvfromInet4 is not implemented"))
	panic("moxie: unreachable")
}

func RecvfromInet6(fd int32, p []byte, flags int32, from *syscall.SockaddrInet6) (n int32, err error) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname RecvfromInet6 is not implemented"))
	panic("moxie: unreachable")
}

func SendtoInet4(fd int32, p []byte, flags int32, to *syscall.SockaddrInet4) (err error) {
	return syscall.Sendto(fd, p, flags, to)
}

func SendtoInet6(fd int32, p []byte, flags int32, to *syscall.SockaddrInet6) (err error) {
	return syscall.Sendto(fd, p, flags, to)
}

func SendmsgNInet4(fd int32, p []byte, oob []byte, to *syscall.SockaddrInet4, flags int32) (n int32, err error) {
	return syscall.SendmsgN(fd, p, oob, to, flags)
}

func SendmsgNInet6(fd int32, p []byte, oob []byte, to *syscall.SockaddrInet6, flags int32) (n int32, err error) {
	return syscall.SendmsgN(fd, p, oob, to, flags)
}

func RecvmsgInet4(fd int32, p []byte, oob []byte, flags int32, from *syscall.SockaddrInet4) (n int32, oobn int32, recvflags int32, err error) {
	n, oobn, recvflags, _, err = syscall.Recvmsg(fd, p, oob, flags)
	return n, oobn, recvflags, err
}

func RecvmsgInet6(fd int32, p []byte, oob []byte, flags int32, from *syscall.SockaddrInet6) (n int32, oobn int32, recvflags int32, err error) {
	n, oobn, recvflags, _, err = syscall.Recvmsg(fd, p, oob, flags)
	return n, oobn, recvflags, err
}
