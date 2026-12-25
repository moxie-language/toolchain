package net

import (
	"moxieout/context"
	"moxieout/moxierun"
	"moxieout/syscall"
)

type IPAddr struct {
	IP   IP
	Zone []byte
}

func (a *IPAddr) Network() (rb []byte) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPAddr).Network called on nil"))
	}
	return moxierun.Lit("ip")
}

func (a *IPAddr) String() (rs string) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPAddr).String called on nil"))
	}
	if a == nil {
		return string(moxierun.Lit("<nil>"))
	}
	ip := []byte(ipEmptyString(a.IP))
	_ = ip
	if int32(len(a.Zone)) != 0 {
		return string(moxierun.ConcatN([][]byte{[]byte(ip), moxierun.Lit("%"), []byte(a.Zone)}))
	}
	return string(ip)
}

func (a *IPAddr) isWildcard() (rok bool) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPAddr).isWildcard called on nil"))
	}
	if a == nil || moxierun.BytesEqual(a.IP, nil) {
		return true
	}
	return a.IP.IsUnspecified()
}

func (a *IPAddr) opAddr() (raddr2 Addr) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPAddr).opAddr called on nil"))
	}
	if a == nil {
		return nil
	}
	return a
}

func ResolveIPAddr(network []byte, address []byte) (riPAddr *IPAddr, rerr error) {
	if int32(len(network)) == 0 {

		network = moxierun.Lit("ip")
	}
	afnet, _, err := parseNetwork(context.Background(), network, false)
	_ = afnet
	_ = err
	if err != nil {
		return nil, err
	}
	switch {
	case moxierun.BytesEqual([]byte(afnet), moxierun.Lit("ip")), moxierun.BytesEqual([]byte(afnet), moxierun.Lit("ip4")), moxierun.BytesEqual([]byte(afnet), moxierun.Lit("ip6")):
	default:
		return nil, func() error {
			__moxie_iface := UnknownNetworkError(network)
			return &__moxie_iface
		}()
	}
	addrs, err := func() ([]Addr, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.internetAddrList(context.Background(), afnet, address)
	}()
	_ = addrs
	_ = err
	if err != nil {
		return nil, err
	}
	return addrListForResolve(addrs, network, address).(*IPAddr), nil
}

type IPConn struct {
	conn
}

func (c *IPConn) SyscallConn() (rrawConn syscall.RawConn, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPConn).SyscallConn called on nil"))
	}
	if !c.ok() {
		return nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	return newRawConn(c.fd), nil
}

func (c *IPConn) ReadFromIP(b []byte) (rn int32, riPAddr *IPAddr, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPConn).ReadFromIP called on nil"))
	}
	if !c.ok() {
		return 0, nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, addr, err := c.readFrom(b)
	_ = n
	_ = addr
	_ = err
	if err != nil {
		err = &OpError{Op: moxierun.Lit("read"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return n, addr, err
}

func (c *IPConn) ReadFrom(b []byte) (rn int32, raddr2 Addr, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPConn).ReadFrom called on nil"))
	}
	if !c.ok() {
		return 0, nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, addr, err := c.readFrom(b)
	_ = n
	_ = addr
	_ = err
	if err != nil {
		err = &OpError{Op: moxierun.Lit("read"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	if addr == nil {
		return n, nil, err
	}
	return n, addr, err
}

func (c *IPConn) ReadMsgIP(b []byte, oob []byte) (n int32, oobn int32, flags int32, addr *IPAddr, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPConn).ReadMsgIP called on nil"))
	}
	if !c.ok() {
		return 0, 0, 0, nil, func() error {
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

func (c *IPConn) WriteToIP(b []byte, addr *IPAddr) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPConn).WriteToIP called on nil"))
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

func (c *IPConn) WriteTo(b []byte, addr Addr) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPConn).WriteTo called on nil"))
	}
	if !c.ok() {
		return 0, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	a, ok := addr.(*IPAddr)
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

func (c *IPConn) WriteMsgIP(b []byte, oob []byte, addr *IPAddr) (n int32, oobn int32, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPConn).WriteMsgIP called on nil"))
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

func newIPConn(fd *netFD) (riPConn *IPConn) { return &IPConn{conn{fd}} }

func DialIP(network []byte, laddr *IPAddr, raddr *IPAddr) (riPConn *IPConn, rerr error) {
	if raddr == nil {
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: network, Source: laddr.opAddr(), Addr: nil, Err: errMissingAddress}
	}
	sd := &sysDialer{network: network, address: []byte(raddr.String())}
	_ = sd
	c, err := sd.dialIP(context.Background(), laddr, raddr)
	_ = c
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: network, Source: laddr.opAddr(), Addr: raddr.opAddr(), Err: err}
	}
	return c, nil
}

func ListenIP(network []byte, laddr *IPAddr) (riPConn *IPConn, rerr error) {
	if laddr == nil {
		laddr = &IPAddr{}
	}
	sl := &sysListener{network: network, address: []byte(laddr.String())}
	_ = sl
	c, err := sl.listenIP(context.Background(), laddr)
	_ = c
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: laddr.opAddr(), Err: err}
	}
	return c, nil
}

//mxtogo:generated stringer
func (v IPConn) String() string {
	return string(moxierun.Render(v))
}
