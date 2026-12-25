package net

import (
	"moxieout/context"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
)

func socket(ctx context.Context, net []byte, family int32, sotype int32, proto int32, ipv6only bool, laddr sockaddr, raddr sockaddr, ctrlCtxFn func(context.Context, []byte, []byte, syscall.RawConn) error) (fd *netFD, err error) {
	s, err4 := sysSocket(family, sotype, proto)
	_ = s
	_ = err4
	if err4 != nil {
		return nil, err4
	}
	if err4 = setDefaultSockopts(s, family, sotype, ipv6only); err4 != nil {
		syscall.Close(s)
		return nil, err4
	}
	if fd, err4 = newFD(s, family, sotype, net); err4 != nil {
		syscall.Close(s)
		return nil, err4
	}

	if laddr != nil && raddr == nil {
		switch sotype {
		case syscall.SOCK_STREAM, syscall.SOCK_SEQPACKET:
			if err2 := fd.listenStream(ctx, laddr, listenerBacklog(), ctrlCtxFn); err2 != nil {
				fd.Close()
				return nil, err2
			}
			return fd, nil
		case syscall.SOCK_DGRAM:
			if err1 := fd.listenDatagram(ctx, laddr, ctrlCtxFn); err1 != nil {
				fd.Close()
				return nil, err1
			}
			return fd, nil
		}
	}
	if err3 := fd.dial(ctx, laddr, raddr, ctrlCtxFn); err3 != nil {
		fd.Close()
		return nil, err3
	}
	return fd, nil
}

func (fd *netFD) ctrlNetwork() (rb []byte) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).ctrlNetwork called on nil"))
	}
	switch {
	case moxierun.BytesEqual(fd.net, moxierun.Lit("unix")), moxierun.BytesEqual(fd.net, moxierun.Lit("unixgram")), moxierun.BytesEqual(fd.net, moxierun.Lit("unixpacket")):
		return []byte(fd.net)
	}
	switch fd.net[int32(len(fd.net))-1] {
	case '4', '6':
		return []byte(fd.net)
	}
	if fd.family == syscall.AF_INET {
		return []byte(moxierun.Concat([]byte(fd.net), moxierun.Lit("4")))
	}
	return []byte(moxierun.Concat([]byte(fd.net), moxierun.Lit("6")))
}

func (fd *netFD) dial(ctx context.Context, laddr sockaddr, raddr sockaddr, ctrlCtxFn func(context.Context, []byte, []byte, syscall.RawConn) error) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).dial called on nil"))
	}
	var c *rawConn
	_ = c
	if ctrlCtxFn != nil {
		c = newRawConn(fd)
		var ctrlAddr []byte
		_ = ctrlAddr
		if raddr != nil {
			ctrlAddr = []byte(raddr.String())
		} else if laddr != nil {
			ctrlAddr = []byte(laddr.String())
		}
		if err2 := ctrlCtxFn(ctx, fd.ctrlNetwork(), ctrlAddr, c); err2 != nil {
			return err2
		}
	}
	var lsa syscall.Sockaddr
	_ = lsa
	var err3 error
	_ = err3
	if laddr != nil {
		if lsa, err3 = laddr.sockaddr(fd.family); err3 != nil {
			return err3
		} else if lsa != nil {
			if err3 = syscall.Bind(fd.pfd.Sysfd, lsa); err3 != nil {
				return os.NewSyscallError(moxierun.Lit("bind"), err3)
			}
		}
	}
	var rsa syscall.Sockaddr
	_ = rsa
	var crsa syscall.Sockaddr
	_ = crsa
	if raddr != nil {
		if rsa, err3 = raddr.sockaddr(fd.family); err3 != nil {
			return err3
		}
		if crsa, err3 = fd.connect(ctx, lsa, rsa); err3 != nil {
			return err3
		}
		fd.isConnected = true
	} else {
		if err1 := fd.init(); err1 != nil {
			return err1
		}
	}

	lsa, _ = syscall.Getsockname(fd.pfd.Sysfd)
	if crsa != nil {
		fd.setAddr(fd.addrFunc()(lsa), fd.addrFunc()(crsa))
	} else if rsa, _ = syscall.Getpeername(fd.pfd.Sysfd); rsa != nil {
		fd.setAddr(fd.addrFunc()(lsa), fd.addrFunc()(rsa))
	} else {
		fd.setAddr(fd.addrFunc()(lsa), raddr)
	}
	return nil
}

func (fd *netFD) listenStream(ctx context.Context, laddr sockaddr, backlog int32, ctrlCtxFn func(context.Context, []byte, []byte, syscall.RawConn) error) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).listenStream called on nil"))
	}
	var err2 error
	_ = err2
	if err2 = setDefaultListenerSockopts(fd.pfd.Sysfd); err2 != nil {
		return err2
	}
	var lsa syscall.Sockaddr
	_ = lsa
	if lsa, err2 = laddr.sockaddr(fd.family); err2 != nil {
		return err2
	}
	if ctrlCtxFn != nil {
		c := newRawConn(fd)
		_ = c
		if err1 := ctrlCtxFn(ctx, fd.ctrlNetwork(), []byte(laddr.String()), c); err1 != nil {
			return err1
		}
	}
	if err2 = syscall.Bind(fd.pfd.Sysfd, lsa); err2 != nil {
		return os.NewSyscallError(moxierun.Lit("bind"), err2)
	}
	if err2 = syscall.Listen(fd.pfd.Sysfd, backlog); err2 != nil {
		return os.NewSyscallError(moxierun.Lit("listen"), err2)
	}
	if err2 = fd.init(); err2 != nil {
		return err2
	}
	lsa, _ = syscall.Getsockname(fd.pfd.Sysfd)
	fd.setAddr(fd.addrFunc()(lsa), nil)
	return nil
}

func (fd *netFD) listenDatagram(ctx context.Context, laddr sockaddr, ctrlCtxFn func(context.Context, []byte, []byte, syscall.RawConn) error) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).listenDatagram called on nil"))
	}
	switch addr := laddr.(type) {
	case *UDPAddr:

		if !moxierun.BytesEqual(addr.IP, nil) && addr.IP.IsMulticast() {
			if err1 := setDefaultMulticastSockopts(fd.pfd.Sysfd); err1 != nil {
				return err1
			}
			a := *addr
			_ = a
			switch fd.family {
			case syscall.AF_INET:
				a.IP = IPv4zero()
			case syscall.AF_INET6:
				a.IP = IPv6unspecified()
			}
			laddr = &a
		}
	}
	var err3 error
	_ = err3
	var lsa syscall.Sockaddr
	_ = lsa
	if lsa, err3 = laddr.sockaddr(fd.family); err3 != nil {
		return err3
	}
	if ctrlCtxFn != nil {
		c := newRawConn(fd)
		_ = c
		if err2 := ctrlCtxFn(ctx, fd.ctrlNetwork(), []byte(laddr.String()), c); err2 != nil {
			return err2
		}
	}
	if err3 = syscall.Bind(fd.pfd.Sysfd, lsa); err3 != nil {
		return os.NewSyscallError(moxierun.Lit("bind"), err3)
	}
	if err3 = fd.init(); err3 != nil {
		return err3
	}
	lsa, _ = syscall.Getsockname(fd.pfd.Sysfd)
	fd.setAddr(fd.addrFunc()(lsa), nil)
	return nil
}
