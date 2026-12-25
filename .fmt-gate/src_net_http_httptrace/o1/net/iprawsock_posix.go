package net

import (
	"moxieout/context"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"moxieout/syscall"
)

func sockaddrToIP(sa syscall.Sockaddr) (raddr2 Addr) {
	switch saV := sa.(type) {
	case *syscall.SockaddrInet4:
		return &IPAddr{IP: moxierun.Reslice(saV.Addr, int32(0), int32(len(saV.Addr)))}
	case *syscall.SockaddrInet6:
		return &IPAddr{IP: moxierun.Reslice(saV.Addr, int32(0), int32(len(saV.Addr))), Zone: func() []byte {
			__moxie_recv := _zoneCache()
			_ = __moxie_recv
			return __moxie_recv.name(int32(saV.ZoneId))
		}()}
	}
	return nil
}

func (a *IPAddr) family() (rn int32) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPAddr).family called on nil"))
	}
	if a == nil || int32(len(a.IP)) <= IPv4len {
		return syscall.AF_INET
	}
	if !moxierun.BytesEqual(a.IP.To4(), nil) {
		return syscall.AF_INET
	}
	return syscall.AF_INET6
}

func (a *IPAddr) sockaddr(family int32) (rsockaddr syscall.Sockaddr, rerr error) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPAddr).sockaddr called on nil"))
	}
	if a == nil {
		return nil, nil
	}
	return ipToSockaddr(family, a.IP, 0, a.Zone)
}

func (a *IPAddr) toLocal(net []byte) (rsockaddr sockaddr) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPAddr).toLocal called on nil"))
	}
	return &IPAddr{loopbackIP(net), a.Zone}
}

func (c *IPConn) readFrom(b []byte) (rn int32, riPAddr *IPAddr, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPConn).readFrom called on nil"))
	}

	var addr *IPAddr
	_ = addr
	n, sa, err := c.fd.readFrom(b)
	_ = n
	_ = sa
	_ = err
	switch saV := sa.(type) {
	case *syscall.SockaddrInet4:
		addr = &IPAddr{IP: moxierun.Reslice(saV.Addr, int32(0), int32(len(saV.Addr)))}
		n = stripIPv4Header(n, b)
	case *syscall.SockaddrInet6:
		addr = &IPAddr{IP: moxierun.Reslice(saV.Addr, int32(0), int32(len(saV.Addr))), Zone: func() []byte {
			__moxie_recv := _zoneCache()
			_ = __moxie_recv
			return __moxie_recv.name(int32(saV.ZoneId))
		}()}
	}
	return n, addr, err
}

func stripIPv4Header(n int32, b []byte) (rn int32) {
	if int32(len(b)) < 20 {
		return n
	}
	l := int32(b[0]&0x0f) << 2
	_ = l
	if 20 > l || l > int32(len(b)) {
		return n
	}
	if b[0]>>4 != 4 {
		return n
	}
	mxutil.CopyFrom(b, b, l)
	return n - l
}

func (c *IPConn) readMsg(b []byte, oob []byte) (n int32, oobn int32, flags int32, addr *IPAddr, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPConn).readMsg called on nil"))
	}
	var sa syscall.Sockaddr
	_ = sa
	n, oobn, flags, sa, err = c.fd.readMsg(b, oob, 0)
	switch saV := sa.(type) {
	case *syscall.SockaddrInet4:
		addr = &IPAddr{IP: moxierun.Reslice(saV.Addr, int32(0), int32(len(saV.Addr)))}
	case *syscall.SockaddrInet6:
		addr = &IPAddr{IP: moxierun.Reslice(saV.Addr, int32(0), int32(len(saV.Addr))), Zone: func() []byte {
			__moxie_recv := _zoneCache()
			_ = __moxie_recv
			return __moxie_recv.name(int32(saV.ZoneId))
		}()}
	}
	return n, oobn, flags, addr, err
}

func (c *IPConn) writeTo(b []byte, addr *IPAddr) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPConn).writeTo called on nil"))
	}
	if c.fd.isConnected {
		return 0, ErrWriteToConnected
	}
	if addr == nil {
		return 0, errMissingAddress
	}
	sa, err := addr.sockaddr(c.fd.family)
	_ = sa
	_ = err
	if err != nil {
		return 0, err
	}
	return c.fd.writeTo(b, sa)
}

func (c *IPConn) writeMsg(b []byte, oob []byte, addr *IPAddr) (n int32, oobn int32, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPConn).writeMsg called on nil"))
	}
	if c.fd.isConnected {
		return 0, 0, ErrWriteToConnected
	}
	if addr == nil {
		return 0, 0, errMissingAddress
	}
	sa, err := addr.sockaddr(c.fd.family)
	_ = sa
	_ = err
	if err != nil {
		return 0, 0, err
	}
	return c.fd.writeMsg(b, oob, sa)
}

func (sd *sysDialer) dialIP(ctx context.Context, laddr *IPAddr, raddr *IPAddr) (riPConn *IPConn, rerr error) {
	if sd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysDialer).dialIP called on nil"))
	}
	network, proto, err := parseNetwork(ctx, sd.network, true)
	_ = network
	_ = proto
	_ = err
	if err != nil {
		return nil, err
	}
	switch {
	case moxierun.BytesEqual([]byte(network), moxierun.Lit("ip")), moxierun.BytesEqual([]byte(network), moxierun.Lit("ip4")), moxierun.BytesEqual([]byte(network), moxierun.Lit("ip6")):
	default:
		return nil, func() error {
			__moxie_iface := UnknownNetworkError(sd.network)
			return &__moxie_iface
		}()
	}
	ctrlCtxFn := sd.Dialer.ControlContext
	_ = ctrlCtxFn
	fd, err := internetSocket(ctx, network, laddr, raddr, syscall.SOCK_RAW, proto, moxierun.Lit("dial"), ctrlCtxFn)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	return newIPConn(fd), nil
}

func (sl *sysListener) listenIP(ctx context.Context, laddr *IPAddr) (riPConn *IPConn, rerr error) {
	if sl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysListener).listenIP called on nil"))
	}
	network, proto, err := parseNetwork(ctx, sl.network, true)
	_ = network
	_ = proto
	_ = err
	if err != nil {
		return nil, err
	}
	switch {
	case moxierun.BytesEqual([]byte(network), moxierun.Lit("ip")), moxierun.BytesEqual([]byte(network), moxierun.Lit("ip4")), moxierun.BytesEqual([]byte(network), moxierun.Lit("ip6")):
	default:
		return nil, func() error {
			__moxie_iface := UnknownNetworkError(sl.network)
			return &__moxie_iface
		}()
	}
	ctrlCtxFn := sl.ListenConfig.ControlContext
	_ = ctrlCtxFn
	fd, err := internetSocket(ctx, network, laddr, nil, syscall.SOCK_RAW, proto, moxierun.Lit("listen"), ctrlCtxFn)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	return newIPConn(fd), nil
}
