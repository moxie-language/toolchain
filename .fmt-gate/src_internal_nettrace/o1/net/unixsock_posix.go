package net

import (
	"moxieout/context"
	"moxieout/errors"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
)

func unixSocket(ctx context.Context, net []byte, laddr sockaddr, raddr sockaddr, mode []byte, ctxCtrlFn func(context.Context, []byte, []byte, syscall.RawConn) error) (rnetFD *netFD, rerr error) {
	var sotype int32
	_ = sotype
	switch {
	case moxierun.BytesEqual(net, moxierun.Lit("unix")):
		sotype = syscall.SOCK_STREAM
	case moxierun.BytesEqual(net, moxierun.Lit("unixgram")):
		sotype = syscall.SOCK_DGRAM
	case moxierun.BytesEqual(net, moxierun.Lit("unixpacket")):
		sotype = syscall.SOCK_SEQPACKET
	default:
		return nil, func() error {
			__moxie_iface := UnknownNetworkError(net)
			return &__moxie_iface
		}()
	}
	switch {
	case moxierun.BytesEqual(mode, moxierun.Lit("dial")):
		if laddr != nil && laddr.isWildcard() {
			laddr = nil
		}
		if raddr != nil && raddr.isWildcard() {
			raddr = nil
		}
		if raddr == nil && (sotype != syscall.SOCK_DGRAM || laddr == nil) {
			return nil, errMissingAddress
		}
	case moxierun.BytesEqual(mode, moxierun.Lit("listen")):
	default:
		return nil, errors.New(moxierun.Concat(moxierun.Lit("unknown mode: "), []byte(mode)))
	}
	fd, err := socket(ctx, net, syscall.AF_UNIX, sotype, 0, false, laddr, raddr, ctxCtrlFn)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	return fd, nil
}

func sockaddrToUnix(sa syscall.Sockaddr) (raddr2 Addr) {
	if s, ok := sa.(*syscall.SockaddrUnix); ok {
		return &UnixAddr{Name: []byte(s.Name), Net: moxierun.Lit("unix")}
	}
	return nil
}

func sockaddrToUnixgram(sa syscall.Sockaddr) (raddr2 Addr) {
	if s, ok := sa.(*syscall.SockaddrUnix); ok {
		return &UnixAddr{Name: []byte(s.Name), Net: moxierun.Lit("unixgram")}
	}
	return nil
}

func sockaddrToUnixpacket(sa syscall.Sockaddr) (raddr2 Addr) {
	if s, ok := sa.(*syscall.SockaddrUnix); ok {
		return &UnixAddr{Name: []byte(s.Name), Net: moxierun.Lit("unixpacket")}
	}
	return nil
}

func sotypeToNet(sotype int32) (rb []byte) {
	switch sotype {
	case syscall.SOCK_STREAM:
		return moxierun.Lit("unix")
	case syscall.SOCK_DGRAM:
		return moxierun.Lit("unixgram")
	case syscall.SOCK_SEQPACKET:
		return moxierun.Lit("unixpacket")
	default:
		moxierun.Fatal(moxierun.Lit("sotypeToNet unknown socket type"))
	}
	panic("moxie: unreachable")
}

func (a *UnixAddr) family() (rn int32) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixAddr).family called on nil"))
	}
	return syscall.AF_UNIX
}

func (a *UnixAddr) sockaddr(family int32) (rsockaddr syscall.Sockaddr, rerr error) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixAddr).sockaddr called on nil"))
	}
	if a == nil {
		return nil, nil
	}
	return &syscall.SockaddrUnix{Name: a.Name}, nil
}

func (a *UnixAddr) toLocal(net []byte) (rsockaddr sockaddr) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixAddr).toLocal called on nil"))
	}
	return a
}

func (c *UnixConn) readFrom(b []byte) (rn int32, runixAddr *UnixAddr, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).readFrom called on nil"))
	}
	var addr *UnixAddr
	_ = addr
	n, sa, err := c.fd.readFrom(b)
	_ = n
	_ = sa
	_ = err
	switch saV := sa.(type) {
	case *syscall.SockaddrUnix:
		if int32(len(saV.Name)) != 0 {
			addr = &UnixAddr{Name: []byte(saV.Name), Net: sotypeToNet(c.fd.sotype)}
		}
	}
	return n, addr, err
}

func (c *UnixConn) readMsg(b []byte, oob []byte) (n int32, oobn int32, flags int32, addr *UnixAddr, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).readMsg called on nil"))
	}
	var sa syscall.Sockaddr
	_ = sa
	n, oobn, flags, sa, err = c.fd.readMsg(b, oob, readMsgFlags)
	if readMsgFlags == 0 && err == nil && oobn > 0 {
		setReadMsgCloseOnExec(moxierun.Reslice(oob, int32(0), int32(oobn)))
	}
	switch saV := sa.(type) {
	case *syscall.SockaddrUnix:
		if int32(len(saV.Name)) != 0 {
			addr = &UnixAddr{Name: []byte(saV.Name), Net: sotypeToNet(c.fd.sotype)}
		}
	}
	return n, oobn, flags, addr, err
}

func (c *UnixConn) writeTo(b []byte, addr *UnixAddr) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).writeTo called on nil"))
	}
	if c.fd.isConnected {
		return 0, ErrWriteToConnected
	}
	if addr == nil {
		return 0, errMissingAddress
	}
	if !moxierun.BytesEqual(addr.Net, sotypeToNet(c.fd.sotype)) {
		return 0, func() error {
			__moxie_iface := syscall.EAFNOSUPPORT
			return &__moxie_iface
		}()
	}
	sa := &syscall.SockaddrUnix{Name: addr.Name}
	_ = sa
	return c.fd.writeTo(b, sa)
}

func (c *UnixConn) writeMsg(b []byte, oob []byte, addr *UnixAddr) (n int32, oobn int32, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).writeMsg called on nil"))
	}
	if c.fd.sotype == syscall.SOCK_DGRAM && c.fd.isConnected {
		return 0, 0, ErrWriteToConnected
	}
	var sa syscall.Sockaddr
	_ = sa
	if addr != nil {
		if !moxierun.BytesEqual(addr.Net, sotypeToNet(c.fd.sotype)) {
			return 0, 0, func() error {
				__moxie_iface := syscall.EAFNOSUPPORT
				return &__moxie_iface
			}()
		}
		sa = &syscall.SockaddrUnix{Name: addr.Name}
	}
	return c.fd.writeMsg(b, oob, sa)
}

func (sd *sysDialer) dialUnix(ctx context.Context, laddr *UnixAddr, raddr *UnixAddr) (runixConn *UnixConn, rerr error) {
	if sd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysDialer).dialUnix called on nil"))
	}
	ctrlCtxFn := sd.Dialer.ControlContext
	_ = ctrlCtxFn
	fd, err := unixSocket(ctx, sd.network, laddr, raddr, moxierun.Lit("dial"), ctrlCtxFn)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	return newUnixConn(fd), nil
}

func (ln *UnixListener) accept() (runixConn *UnixConn, rerr error) {
	if ln == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixListener).accept called on nil"))
	}
	fd, err := ln.fd.accept()
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	return newUnixConn(fd), nil
}

func (ln *UnixListener) close() (rerr error) {
	if ln == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixListener).close called on nil"))
	}

	if !ln.unlinkDone {
		ln.unlinkDone = true
		if ln.path[0] != '@' && ln.unlink {
			syscall.Unlink(ln.path)
		}
	}
	return ln.fd.Close()
}

func (ln *UnixListener) file() (rfile *os.File, rerr error) {
	if ln == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixListener).file called on nil"))
	}
	f, err := ln.fd.dup()
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (l *UnixListener) SetUnlinkOnClose(unlink bool) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixListener).SetUnlinkOnClose called on nil"))
	}
	l.unlink = unlink
}

func (sl *sysListener) listenUnix(ctx context.Context, laddr *UnixAddr) (runixListener *UnixListener, rerr error) {
	if sl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysListener).listenUnix called on nil"))
	}
	ctrlCtxFn := sl.ListenConfig.ControlContext
	_ = ctrlCtxFn
	fd, err := unixSocket(ctx, sl.network, laddr, nil, moxierun.Lit("listen"), ctrlCtxFn)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	return &UnixListener{fd: fd, path: []byte(fd.laddr.String()), unlink: true}, nil
}

func (sl *sysListener) listenUnixgram(ctx context.Context, laddr *UnixAddr) (runixConn *UnixConn, rerr error) {
	if sl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysListener).listenUnixgram called on nil"))
	}
	ctrlCtxFn := sl.ListenConfig.ControlContext
	_ = ctrlCtxFn
	fd, err := unixSocket(ctx, sl.network, laddr, nil, moxierun.Lit("listen"), ctrlCtxFn)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	return newUnixConn(fd), nil
}
