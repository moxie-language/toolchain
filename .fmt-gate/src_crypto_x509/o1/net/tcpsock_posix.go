package net

import (
	"moxieout/context"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
)

func sockaddrToTCP(sa syscall.Sockaddr) (raddr2 Addr) {
	switch saV := sa.(type) {
	case *syscall.SockaddrInet4:
		return &TCPAddr{IP: moxierun.Reslice(saV.Addr, int32(0), int32(len(saV.Addr))), Port: saV.Port}
	case *syscall.SockaddrInet6:
		return &TCPAddr{IP: moxierun.Reslice(saV.Addr, int32(0), int32(len(saV.Addr))), Port: saV.Port, Zone: func() []byte {
			__moxie_recv := _zoneCache()
			_ = __moxie_recv
			return __moxie_recv.name(int32(saV.ZoneId))
		}()}
	}
	return nil
}

func (a *TCPAddr) family() (rn int32) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPAddr).family called on nil"))
	}
	if a == nil || int32(len(a.IP)) <= IPv4len {
		return syscall.AF_INET
	}
	if !moxierun.BytesEqual(a.IP.To4(), nil) {
		return syscall.AF_INET
	}
	return syscall.AF_INET6
}

func (a *TCPAddr) sockaddr(family int32) (rsockaddr syscall.Sockaddr, rerr error) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPAddr).sockaddr called on nil"))
	}
	if a == nil {
		return nil, nil
	}
	return ipToSockaddr(family, a.IP, a.Port, a.Zone)
}

func (a *TCPAddr) toLocal(net []byte) (rsockaddr sockaddr) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPAddr).toLocal called on nil"))
	}
	return &TCPAddr{loopbackIP(net), a.Port, a.Zone}
}

func (c *TCPConn) readFrom(r io.Reader) (rn int64, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).readFrom called on nil"))
	}
	if n, err, handled := spliceFrom(c.fd, r); handled {
		return n, err
	}
	if n, err, handled := sendFile(c.fd, r); handled {
		return n, err
	}
	return genericReadFrom(c, r)
}

func (c *TCPConn) writeTo(w io.Writer) (rn int64, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).writeTo called on nil"))
	}
	if n, err, handled := spliceTo(w, c.fd); handled {
		return n, err
	}
	return genericWriteTo(c, w)
}

func (sd *sysDialer) dialTCP(ctx context.Context, laddr *TCPAddr, raddr *TCPAddr) (rtCPConn *TCPConn, rerr error) {
	if sd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysDialer).dialTCP called on nil"))
	}
	return sd.doDialTCP(ctx, laddr, raddr)
}

func (sd *sysDialer) doDialTCP(ctx context.Context, laddr *TCPAddr, raddr *TCPAddr) (rtCPConn *TCPConn, rerr error) {
	if sd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysDialer).doDialTCP called on nil"))
	}
	return sd.doDialTCPProto(ctx, laddr, raddr, 0)
}

func (sd *sysDialer) doDialTCPProto(ctx context.Context, laddr *TCPAddr, raddr *TCPAddr, proto int32) (rtCPConn *TCPConn, rerr error) {
	if sd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysDialer).doDialTCPProto called on nil"))
	}
	ctrlCtxFn := sd.Dialer.ControlContext
	_ = ctrlCtxFn
	fd, err := internetSocket(ctx, sd.network, laddr, raddr, syscall.SOCK_STREAM, proto, moxierun.Lit("dial"), ctrlCtxFn)
	_ = fd
	_ = err

	for i := int32(0); i < 2 && (laddr == nil || laddr.Port == 0) && (selfConnect(fd, err) || spuriousENOTAVAIL(err)); i++ {
		if err == nil {
			fd.Close()
		}
		fd, err = internetSocket(ctx, sd.network, laddr, raddr, syscall.SOCK_STREAM, proto, moxierun.Lit("dial"), ctrlCtxFn)
	}
	if err != nil {
		return nil, err
	}
	return newTCPConn(fd, sd.Dialer.KeepAlive, sd.Dialer.KeepAliveConfig), nil
}

func selfConnect(fd *netFD, err error) (rok bool) {

	if err != nil {
		return false
	}

	if fd.laddr == nil || fd.raddr == nil {
		return true
	}
	l := fd.laddr.(*TCPAddr)
	_ = l
	r := fd.raddr.(*TCPAddr)
	_ = r
	return l.Port == r.Port && l.IP.Equal(r.IP)
}

func spuriousENOTAVAIL(err error) (rok bool) {
	if op, ok := err.(*OpError); ok {
		err = op.Err
	}
	if sys, ok := err.(*os.SyscallError); ok {
		err = sys.Err
	}
	return err == syscall.EADDRNOTAVAIL
}

func (ln *TCPListener) ok() (rok bool) {
	if ln == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPListener).ok called on nil"))
	}
	return ln != nil && ln.fd != nil
}

func (ln *TCPListener) accept() (rtCPConn *TCPConn, rerr error) {
	if ln == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPListener).accept called on nil"))
	}
	fd, err := ln.fd.accept()
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	return newTCPConn(fd, ln.lc.KeepAlive, ln.lc.KeepAliveConfig), nil
}

func (ln *TCPListener) close() (rerr error) {
	if ln == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPListener).close called on nil"))
	}
	return ln.fd.Close()
}

func (ln *TCPListener) file() (rfile *os.File, rerr error) {
	if ln == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPListener).file called on nil"))
	}
	f, err := ln.fd.dup()
	_ = f
	_ = err
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (sl *sysListener) listenTCP(ctx context.Context, laddr *TCPAddr) (rtCPListener *TCPListener, rerr error) {
	if sl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysListener).listenTCP called on nil"))
	}
	return sl.listenTCPProto(ctx, laddr, 0)
}

func (sl *sysListener) listenTCPProto(ctx context.Context, laddr *TCPAddr, proto int32) (rtCPListener *TCPListener, rerr error) {
	if sl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysListener).listenTCPProto called on nil"))
	}
	ctrlCtxFn := sl.ListenConfig.ControlContext
	_ = ctrlCtxFn
	fd, err := internetSocket(ctx, sl.network, laddr, nil, syscall.SOCK_STREAM, proto, moxierun.Lit("listen"), ctrlCtxFn)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	return &TCPListener{fd: fd, lc: sl.ListenConfig}, nil
}
