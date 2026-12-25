package net

import (
	"moxieout/context"
	"moxieout/internal/itoa"
	"moxieout/moxierun"
	"moxieout/net/netip"
	"moxieout/syscall"
)

type UDPAddr struct {
	IP   IP
	Port int32
	Zone []byte
}

func (a *UDPAddr) AddrPort() (raddrPort netip.AddrPort) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPAddr).AddrPort called on nil"))
	}
	if a == nil {
		return netip.AddrPort{}
	}
	na, _ := netip.AddrFromSlice(a.IP)
	_ = na
	na = na.WithZone(a.Zone)
	return netip.AddrPortFrom(na, uint16(a.Port))
}

func (a *UDPAddr) Network() (rb []byte) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPAddr).Network called on nil"))
	}
	return moxierun.Lit("udp")
}

func (a *UDPAddr) String() (rs string) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPAddr).String called on nil"))
	}
	if a == nil {
		return string(moxierun.Lit("<nil>"))
	}
	ip := []byte(ipEmptyString(a.IP))
	_ = ip
	if int32(len(a.Zone)) != 0 {
		return string(JoinHostPort(moxierun.ConcatN([][]byte{[]byte(ip), moxierun.Lit("%"), []byte(a.Zone)}), itoa.Itoa(a.Port)))
	}
	return string(JoinHostPort(ip, itoa.Itoa(a.Port)))
}

func (a *UDPAddr) isWildcard() (rok bool) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPAddr).isWildcard called on nil"))
	}
	if a == nil || moxierun.BytesEqual(a.IP, nil) {
		return true
	}
	return a.IP.IsUnspecified()
}

func (a *UDPAddr) opAddr() (raddr2 Addr) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPAddr).opAddr called on nil"))
	}
	if a == nil {
		return nil
	}
	return a
}

func ResolveUDPAddr(network []byte, address []byte) (ruDPAddr *UDPAddr, rerr error) {
	switch {
	case moxierun.BytesEqual(network, moxierun.Lit("udp")), moxierun.BytesEqual(network, moxierun.Lit("udp4")), moxierun.BytesEqual(network, moxierun.Lit("udp6")):
	case moxierun.BytesEqual(network, moxierun.Lit("")):
		network = moxierun.Lit("udp")
	default:
		return nil, func() error {
			__moxie_iface := UnknownNetworkError(network)
			return &__moxie_iface
		}()
	}
	addrs, err := func() ([]Addr, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.internetAddrList(context.Background(), network, address)
	}()
	_ = addrs
	_ = err
	if err != nil {
		return nil, err
	}
	return addrListForResolve(addrs, network, address).(*UDPAddr), nil
}

func UDPAddrFromAddrPort(addr netip.AddrPort) (ruDPAddr *UDPAddr) {
	return &UDPAddr{IP: func() []byte {
		__moxie_recv := addr.Addr()
		_ = __moxie_recv
		return __moxie_recv.AsSlice()
	}(), Zone: []byte(func() []byte {
		__moxie_recv := addr.Addr()
		_ = __moxie_recv
		return __moxie_recv.Zone()
	}()), Port: int32(addr.Port())}
}

type addrPortUDPAddr struct {
	netip.AddrPort
}

func (x *addrPortUDPAddr) Network() (rb []byte) {
	if x == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*addrPortUDPAddr).Network called on nil"))
	}
	return moxierun.Lit("udp")
}

type UDPConn struct {
	conn
}

func (c *UDPConn) SyscallConn() (rrawConn syscall.RawConn, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).SyscallConn called on nil"))
	}
	if !c.ok() {
		return nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	return newRawConn(c.fd), nil
}

func (c *UDPConn) ReadFromUDP(b []byte) (n int32, addr *UDPAddr, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).ReadFromUDP called on nil"))
	}

	return c.readFromUDP(b, &UDPAddr{})
}

func (c *UDPConn) readFromUDP(b []byte, addr *UDPAddr) (rn int32, ruDPAddr *UDPAddr, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).readFromUDP called on nil"))
	}
	if !c.ok() {
		return 0, nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, addr, err := c.readFrom(b, addr)
	_ = n
	_ = addr
	_ = err
	if err != nil {
		err = &OpError{Op: moxierun.Lit("read"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return n, addr, err
}

func (c *UDPConn) ReadFrom(b []byte) (rn int32, raddr2 Addr, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).ReadFrom called on nil"))
	}
	n, addr, err := c.readFromUDP(b, &UDPAddr{})
	_ = n
	_ = addr
	_ = err
	if addr == nil {

		return n, nil, err
	}
	return n, addr, err
}

func (c *UDPConn) ReadFromUDPAddrPort(b []byte) (n int32, addr netip.AddrPort, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).ReadFromUDPAddrPort called on nil"))
	}
	if !c.ok() {
		return 0, netip.AddrPort{}, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, addr, err = c.readFromAddrPort(b)
	if err != nil {
		err = &OpError{Op: moxierun.Lit("read"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return n, addr, err
}

func (c *UDPConn) ReadMsgUDP(b []byte, oob []byte) (n int32, oobn int32, flags int32, addr *UDPAddr, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).ReadMsgUDP called on nil"))
	}
	var ap netip.AddrPort
	_ = ap
	n, oobn, flags, ap, err = c.ReadMsgUDPAddrPort(b, oob)
	if ap.IsValid() {
		addr = UDPAddrFromAddrPort(ap)
	}
	return n, oobn, flags, addr, err
}

func (c *UDPConn) ReadMsgUDPAddrPort(b []byte, oob []byte) (n int32, oobn int32, flags int32, addr netip.AddrPort, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).ReadMsgUDPAddrPort called on nil"))
	}
	if !c.ok() {
		return 0, 0, 0, netip.AddrPort{}, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, oobn, flags, addr, err = c.readMsg(b, oob)
	if err != nil {
		err = &OpError{Op: moxierun.Lit("read"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return n, oobn, flags, addr, err
}

func (c *UDPConn) WriteToUDP(b []byte, addr *UDPAddr) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).WriteToUDP called on nil"))
	}
	if !c.ok() {
		return 0, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, err := c.writeTo(b, addr)
	_ = n
	_ = err
	if err != nil {
		err = &OpError{Op: moxierun.Lit("write"), Net: c.fd.net, Source: c.fd.laddr, Addr: addr.opAddr(), Err: err}
	}
	return n, err
}

func (c *UDPConn) WriteToUDPAddrPort(b []byte, addr netip.AddrPort) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).WriteToUDPAddrPort called on nil"))
	}
	if !c.ok() {
		return 0, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, err := c.writeToAddrPort(b, addr)
	_ = n
	_ = err
	if err != nil {
		err = &OpError{Op: moxierun.Lit("write"), Net: c.fd.net, Source: c.fd.laddr, Addr: func() Addr {
			__moxie_iface_tmp := addrPortUDPAddr{addr}
			return &__moxie_iface_tmp
		}(), Err: err}
	}
	return n, err
}

func (c *UDPConn) WriteTo(b []byte, addr Addr) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).WriteTo called on nil"))
	}
	if !c.ok() {
		return 0, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	a, ok := addr.(*UDPAddr)
	_ = a
	_ = ok
	if !ok {
		return 0, &OpError{Op: moxierun.Lit("write"), Net: c.fd.net, Source: c.fd.laddr, Addr: addr, Err: syscall.EINVAL}
	}
	n, err1 := c.writeTo(b, a)
	_ = n
	_ = err1
	if err1 != nil {
		err1 = &OpError{Op: moxierun.Lit("write"), Net: c.fd.net, Source: c.fd.laddr, Addr: a.opAddr(), Err: err1}
	}
	return n, err1
}

func (c *UDPConn) WriteMsgUDP(b []byte, oob []byte, addr *UDPAddr) (n int32, oobn int32, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).WriteMsgUDP called on nil"))
	}
	if !c.ok() {
		return 0, 0, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, oobn, err = c.writeMsg(b, oob, addr)
	if err != nil {
		err = &OpError{Op: moxierun.Lit("write"), Net: c.fd.net, Source: c.fd.laddr, Addr: addr.opAddr(), Err: err}
	}
	return n, oobn, err
}

func (c *UDPConn) WriteMsgUDPAddrPort(b []byte, oob []byte, addr netip.AddrPort) (n int32, oobn int32, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UDPConn).WriteMsgUDPAddrPort called on nil"))
	}
	if !c.ok() {
		return 0, 0, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, oobn, err = c.writeMsgAddrPort(b, oob, addr)
	if err != nil {
		err = &OpError{Op: moxierun.Lit("write"), Net: c.fd.net, Source: c.fd.laddr, Addr: func() Addr {
			__moxie_iface_tmp := addrPortUDPAddr{addr}
			return &__moxie_iface_tmp
		}(), Err: err}
	}
	return n, oobn, err
}

func newUDPConn(fd *netFD) (ruDPConn *UDPConn) { return &UDPConn{conn{fd}} }

func DialUDP(network []byte, laddr *UDPAddr, raddr *UDPAddr) (ruDPConn *UDPConn, rerr error) {
	switch {
	case moxierun.BytesEqual(network, moxierun.Lit("udp")), moxierun.BytesEqual(network, moxierun.Lit("udp4")), moxierun.BytesEqual(network, moxierun.Lit("udp6")):
	default:
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: network, Source: laddr.opAddr(), Addr: raddr.opAddr(), Err: UnknownNetworkError(network)}
	}
	if raddr == nil {
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: network, Source: laddr.opAddr(), Addr: nil, Err: errMissingAddress}
	}
	sd := &sysDialer{network: network, address: []byte(raddr.String())}
	_ = sd
	c, err := sd.dialUDP(context.Background(), laddr, raddr)
	_ = c
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: network, Source: laddr.opAddr(), Addr: raddr.opAddr(), Err: err}
	}
	return c, nil
}

func ListenUDP(network []byte, laddr *UDPAddr) (ruDPConn *UDPConn, rerr error) {
	switch {
	case moxierun.BytesEqual(network, moxierun.Lit("udp")), moxierun.BytesEqual(network, moxierun.Lit("udp4")), moxierun.BytesEqual(network, moxierun.Lit("udp6")):
	default:
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: laddr.opAddr(), Err: UnknownNetworkError(network)}
	}
	if laddr == nil {
		laddr = &UDPAddr{}
	}
	sl := &sysListener{network: network, address: []byte(laddr.String())}
	_ = sl
	c, err := sl.listenUDP(context.Background(), laddr)
	_ = c
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: laddr.opAddr(), Err: err}
	}
	return c, nil
}

func ListenMulticastUDP(network []byte, ifi *Interface, gaddr *UDPAddr) (ruDPConn *UDPConn, rerr error) {
	switch {
	case moxierun.BytesEqual(network, moxierun.Lit("udp")), moxierun.BytesEqual(network, moxierun.Lit("udp4")), moxierun.BytesEqual(network, moxierun.Lit("udp6")):
	default:
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: gaddr.opAddr(), Err: UnknownNetworkError(network)}
	}
	if gaddr == nil || moxierun.BytesEqual(gaddr.IP, nil) {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: gaddr.opAddr(), Err: errMissingAddress}
	}
	sl := &sysListener{network: network, address: []byte(gaddr.String())}
	_ = sl
	c, err := sl.listenMulticastUDP(context.Background(), ifi, gaddr)
	_ = c
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: gaddr.opAddr(), Err: err}
	}
	return c, nil
}

//mxtogo:generated stringer
func (v addrPortUDPAddr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v UDPConn) String() string {
	return string(moxierun.Render(v))
}
