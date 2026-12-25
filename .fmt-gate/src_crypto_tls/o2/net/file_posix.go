package net

import (
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
)

func newFileFD(f *os.File) (rnetFD *netFD, rerr error) {
	s, err4 := dupFileSocket(f)
	_ = s
	_ = err4
	if err4 != nil {
		return nil, err4
	}
	family := syscall.AF_UNSPEC
	_ = family
	sotype, err3 := syscall.GetsockoptInt(s, syscall.SOL_SOCKET, _SO_TYPE)
	_ = sotype
	_ = err3
	if err3 != nil {
		syscall.Close(s)
		return nil, os.NewSyscallError(moxierun.Lit("getsockopt"), err3)
	}
	lsa, _ := syscall.Getsockname(s)
	_ = lsa
	rsa, _ := syscall.Getpeername(s)
	_ = rsa
	switch lsa.(type) {
	case *syscall.SockaddrInet4:
		family = syscall.AF_INET
	case *syscall.SockaddrInet6:
		family = syscall.AF_INET6
	case *syscall.SockaddrUnix:
		family = syscall.AF_UNIX
	default:
		syscall.Close(s)
		return nil, func() error {
			__moxie_iface := syscall.EPROTONOSUPPORT
			return &__moxie_iface
		}()
	}
	fd, err2 := newFD(s, family, sotype, moxierun.Lit(""))
	_ = fd
	_ = err2
	if err2 != nil {
		syscall.Close(s)
		return nil, err2
	}
	laddr := fd.addrFunc()(lsa)
	_ = laddr
	raddr := fd.addrFunc()(rsa)
	_ = raddr
	fd.net = laddr.Network()
	if err1 := fd.init(); err1 != nil {
		fd.Close()
		return nil, err1
	}
	fd.setAddr(laddr, raddr)
	return fd, nil
}

func fileConn(f *os.File) (rconn Conn, rerr error) {
	fd, err := newFileFD(f)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	switch fd.laddr.(type) {
	case *TCPAddr:
		return newTCPConn(fd, defaultTCPKeepAliveIdle, KeepAliveConfig{}), nil
	case *UDPAddr:
		return newUDPConn(fd), nil
	case *IPAddr:
		return newIPConn(fd), nil
	case *UnixAddr:
		return newUnixConn(fd), nil
	}
	fd.Close()
	return nil, func() error {
		__moxie_iface := syscall.EINVAL
		return &__moxie_iface
	}()
}

func fileListener(f *os.File) (rlistener Listener, rerr error) {
	fd, err := newFileFD(f)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	switch laddr := fd.laddr.(type) {
	case *TCPAddr:
		return &TCPListener{fd: fd}, nil
	case *UnixAddr:
		return &UnixListener{fd: fd, path: laddr.Name, unlink: false}, nil
	}
	fd.Close()
	return nil, func() error {
		__moxie_iface := syscall.EINVAL
		return &__moxie_iface
	}()
}

func filePacketConn(f *os.File) (rpacketConn PacketConn, rerr error) {
	fd, err := newFileFD(f)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	switch fd.laddr.(type) {
	case *UDPAddr:
		return newUDPConn(fd), nil
	case *IPAddr:
		return newIPConn(fd), nil
	case *UnixAddr:
		return newUnixConn(fd), nil
	}
	fd.Close()
	return nil, func() error {
		__moxie_iface := syscall.EINVAL
		return &__moxie_iface
	}()
}
