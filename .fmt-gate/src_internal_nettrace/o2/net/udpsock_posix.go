package net

import (
	"moxieout/context"
	"moxieout/moxierun"
	"moxieout/net/netip"
	"moxieout/syscall"
)

func sockaddrToUDP(sa syscall.Sockaddr) (raddr Addr) {
	switch saV := sa.(type) {
	case *syscall.SockaddrInet4:
		return &UDPAddr{IP: moxierun.Reslice(saV.Addr, int32(0), int32(len(saV.Addr))), Port: saV.Port}
	case *syscall.SockaddrInet6:
		return &UDPAddr{IP: moxierun.Reslice(saV.Addr, int32(0), int32(len(saV.Addr))), Port: saV.Port, Zone: func() []byte {
			__moxie_recv := _zoneCache()
			_ = __moxie_recv
			return __moxie_recv.name(int32(saV.ZoneId))
		}()}
	}
	return nil
}

func (a *UDPAddr) family() (rn int32) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPAddr).family called on nil"))
	}
	if a == nil || int32(len(a.IP)) <= IPv4len {
		return syscall.AF_INET
	}
	if !moxierun.BytesEqual(a.IP.To4(), nil) {
		return syscall.AF_INET
	}
	return syscall.AF_INET6
}

func (a *UDPAddr) sockaddr(family int32) (rsockaddr syscall.Sockaddr, rerr error) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPAddr).sockaddr called on nil"))
	}
	if a == nil {
		return nil, nil
	}
	return ipToSockaddr(family, a.IP, a.Port, a.Zone)
}

func (a *UDPAddr) toLocal(net []byte) (rsockaddr sockaddr) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPAddr).toLocal called on nil"))
	}
	return &UDPAddr{loopbackIP(net), a.Port, a.Zone}
}

func (c *UDPConn) readFrom(b []byte, addr *UDPAddr) (rn int32, ruDPAddr *UDPAddr, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).readFrom called on nil"))
	}
	var n int32
	_ = n
	var err error
	_ = err
	switch c.fd.family {
	case syscall.AF_INET:
		from := syscall.NewSockaddrInet4(0, nil)
		n, err = c.fd.readFromInet4(b, &from)
		if err == nil {
			ip := from.Addr
			_ = ip
			*addr = UDPAddr{IP: moxierun.Reslice(ip, int32(0), int32(len(ip))), Port: from.Port}
		}
	case syscall.AF_INET6:
		from := syscall.NewSockaddrInet6(0, 0, nil)
		n, err = c.fd.readFromInet6(b, &from)
		if err == nil {
			ip := from.Addr
			_ = ip
			*addr = UDPAddr{IP: moxierun.Reslice(ip, int32(0), int32(len(ip))), Port: from.Port, Zone: func() []byte {
				__moxie_recv := _zoneCache()
				_ = __moxie_recv
				return __moxie_recv.name(int32(from.ZoneId))
			}()}
		}
	}
	if err != nil {

		addr = nil
	}
	return n, addr, err
}

func (c *UDPConn) readFromAddrPort(b []byte) (n int32, addr netip.AddrPort, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).readFromAddrPort called on nil"))
	}
	var ip netip.Addr
	_ = ip
	var port int32
	_ = port
	switch c.fd.family {
	case syscall.AF_INET:
		from := syscall.NewSockaddrInet4(0, nil)
		n, err = c.fd.readFromInet4(b, &from)
		if err == nil {
			ip = netip.AddrFrom4(from.Addr)
			port = from.Port
		}
	case syscall.AF_INET6:
		from := syscall.NewSockaddrInet6(0, 0, nil)
		n, err = c.fd.readFromInet6(b, &from)
		if err == nil {
			ip = func() netip.Addr {
				__moxie_recv := netip.AddrFrom16(from.Addr)
				_ = __moxie_recv
				return __moxie_recv.WithZone(func() []byte {
					__moxie_recv := _zoneCache()
					return __moxie_recv.name(int32(from.ZoneId))
				}())
			}()
			port = from.Port
		}
	}
	if err == nil {
		addr = netip.AddrPortFrom(ip, uint16(port))
	}
	return n, addr, err
}

func (c *UDPConn) readMsg(b []byte, oob []byte) (n int32, oobn int32, flags int32, addr netip.AddrPort, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).readMsg called on nil"))
	}
	switch c.fd.family {
	case syscall.AF_INET:
		sa := syscall.NewSockaddrInet4(0, nil)
		n, oobn, flags, err = c.fd.readMsgInet4(b, oob, 0, &sa)
		ip := netip.AddrFrom4(sa.Addr)
		addr = netip.AddrPortFrom(ip, uint16(sa.Port))
	case syscall.AF_INET6:
		sa := syscall.NewSockaddrInet6(0, 0, nil)
		n, oobn, flags, err = c.fd.readMsgInet6(b, oob, 0, &sa)
		ip := func() netip.Addr {
			__moxie_recv := netip.AddrFrom16(sa.Addr)
			_ = __moxie_recv
			return __moxie_recv.WithZone(func() []byte {
				__moxie_recv := _zoneCache()
				return __moxie_recv.name(int32(sa.ZoneId))
			}())
		}()
		addr = netip.AddrPortFrom(ip, uint16(sa.Port))
	}
	return n, oobn, flags, addr, err
}

func (c *UDPConn) writeTo(b []byte, addr *UDPAddr) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).writeTo called on nil"))
	}
	if c.fd.isConnected {
		return 0, ErrWriteToConnected
	}
	if addr == nil {
		return 0, errMissingAddress
	}
	switch c.fd.family {
	case syscall.AF_INET:
		sa, err := ipToSockaddrInet4(addr.IP, addr.Port)
		if err != nil {
			return 0, err
		}
		return c.fd.writeToInet4(b, &sa)
	case syscall.AF_INET6:
		sa, err := ipToSockaddrInet6(addr.IP, addr.Port, addr.Zone)
		if err != nil {
			return 0, err
		}
		return c.fd.writeToInet6(b, &sa)
	default:
		return 0, &AddrError{Err: moxierun.Lit("invalid address family"), Addr: []byte(addr.IP.String())}
	}
	panic("moxie: unreachable")
}

func (c *UDPConn) writeToAddrPort(b []byte, addr netip.AddrPort) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).writeToAddrPort called on nil"))
	}
	if c.fd.isConnected {
		return 0, ErrWriteToConnected
	}
	if !addr.IsValid() {
		return 0, errMissingAddress
	}
	switch c.fd.family {
	case syscall.AF_INET:
		sa, err := addrPortToSockaddrInet4(addr)
		if err != nil {
			return 0, err
		}
		return c.fd.writeToInet4(b, &sa)
	case syscall.AF_INET6:
		sa, err := addrPortToSockaddrInet6(addr)
		if err != nil {
			return 0, err
		}
		return c.fd.writeToInet6(b, &sa)
	default:
		return 0, &AddrError{Err: moxierun.Lit("invalid address family"), Addr: []byte(func() string {
			__moxie_recv := addr.Addr()
			_ = __moxie_recv
			return __moxie_recv.String()
		}())}
	}
	panic("moxie: unreachable")
}

func (c *UDPConn) writeMsg(b []byte, oob []byte, addr *UDPAddr) (n int32, oobn int32, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).writeMsg called on nil"))
	}
	if c.fd.isConnected && addr != nil {
		return 0, 0, ErrWriteToConnected
	}
	if !c.fd.isConnected && addr == nil {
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

func (c *UDPConn) writeMsgAddrPort(b []byte, oob []byte, addr netip.AddrPort) (n int32, oobn int32, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).writeMsgAddrPort called on nil"))
	}
	if c.fd.isConnected && addr.IsValid() {
		return 0, 0, ErrWriteToConnected
	}
	if !c.fd.isConnected && !addr.IsValid() {
		return 0, 0, errMissingAddress
	}
	switch c.fd.family {
	case syscall.AF_INET:
		sa, err2 := addrPortToSockaddrInet4(addr)
		if err2 != nil {
			return 0, 0, err2
		}
		return c.fd.writeMsgInet4(b, oob, &sa)
	case syscall.AF_INET6:
		sa, err1 := addrPortToSockaddrInet6(addr)
		if err1 != nil {
			return 0, 0, err1
		}
		return c.fd.writeMsgInet6(b, oob, &sa)
	default:
		return 0, 0, &AddrError{Err: moxierun.Lit("invalid address family"), Addr: []byte(func() string {
			__moxie_recv := addr.Addr()
			_ = __moxie_recv
			return __moxie_recv.String()
		}())}
	}
	panic("moxie: unreachable")
}

func (sd *sysDialer) dialUDP(ctx context.Context, laddr *UDPAddr, raddr *UDPAddr) (ruDPConn *UDPConn, rerr error) {
	if sd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysDialer).dialUDP called on nil"))
	}
	ctrlCtxFn := sd.Dialer.ControlContext
	_ = ctrlCtxFn
	fd, err := internetSocket(ctx, sd.network, laddr, raddr, syscall.SOCK_DGRAM, 0, moxierun.Lit("dial"), ctrlCtxFn)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	return newUDPConn(fd), nil
}

func (sl *sysListener) listenUDP(ctx context.Context, laddr *UDPAddr) (ruDPConn *UDPConn, rerr error) {
	if sl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysListener).listenUDP called on nil"))
	}
	ctrlCtxFn := sl.ListenConfig.ControlContext
	_ = ctrlCtxFn
	fd, err := internetSocket(ctx, sl.network, laddr, nil, syscall.SOCK_DGRAM, 0, moxierun.Lit("listen"), ctrlCtxFn)
	_ = fd
	_ = err
	if err != nil {
		return nil, err
	}
	return newUDPConn(fd), nil
}

func (sl *sysListener) listenMulticastUDP(ctx context.Context, ifi *Interface, gaddr *UDPAddr) (ruDPConn *UDPConn, rerr error) {
	if sl == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*sysListener).listenMulticastUDP called on nil"))
	}
	ctrlCtxFn := sl.ListenConfig.ControlContext
	_ = ctrlCtxFn
	fd, err3 := internetSocket(ctx, sl.network, gaddr, nil, syscall.SOCK_DGRAM, 0, moxierun.Lit("listen"), ctrlCtxFn)
	_ = fd
	_ = err3
	if err3 != nil {
		return nil, err3
	}
	c := newUDPConn(fd)
	_ = c
	if ip4 := gaddr.IP.To4(); !moxierun.BytesEqual(ip4, nil) {
		if err2 := listenIPv4MulticastUDP(c, ifi, ip4); err2 != nil {
			c.Close()
			return nil, err2
		}
	} else {
		if err1 := listenIPv6MulticastUDP(c, ifi, gaddr.IP); err1 != nil {
			c.Close()
			return nil, err1
		}
	}
	return c, nil
}

func listenIPv4MulticastUDP(c *UDPConn, ifi *Interface, ip IP) (rerr error) {
	if ifi != nil {
		if err := setIPv4MulticastInterface(c.fd, ifi); err != nil {
			return err
		}
	}
	if err := setIPv4MulticastLoopback(c.fd, false); err != nil {
		return err
	}
	if err := joinIPv4Group(c.fd, ifi, ip); err != nil {
		return err
	}
	return nil
}

func listenIPv6MulticastUDP(c *UDPConn, ifi *Interface, ip IP) (rerr error) {
	if ifi != nil {
		if err := setIPv6MulticastInterface(c.fd, ifi); err != nil {
			return err
		}
	}
	if err := setIPv6MulticastLoopback(c.fd, false); err != nil {
		return err
	}
	if err := joinIPv6Group(c.fd, ifi, ip); err != nil {
		return err
	}
	return nil
}
