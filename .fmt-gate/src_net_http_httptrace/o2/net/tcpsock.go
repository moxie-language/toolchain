package net

import (
	"moxieout/context"
	"moxieout/internal/itoa"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/net/netip"
	"moxieout/os"
	"moxieout/syscall"
	"moxieout/time"
)

type TCPAddr struct {
	IP   IP
	Port int32
	Zone []byte
}

func (a *TCPAddr) AddrPort() (raddrPort netip.AddrPort) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPAddr).AddrPort called on nil"))
	}
	if a == nil {
		return netip.AddrPort{}
	}
	na, _ := netip.AddrFromSlice(a.IP)
	_ = na
	na = na.WithZone(a.Zone)
	return netip.AddrPortFrom(na, uint16(a.Port))
}

func (a *TCPAddr) Network() (rb []byte) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPAddr).Network called on nil"))
	}
	return moxierun.Lit("tcp")
}

func (a *TCPAddr) String() (rs string) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPAddr).String called on nil"))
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

func (a *TCPAddr) isWildcard() (rok bool) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPAddr).isWildcard called on nil"))
	}
	if a == nil || moxierun.BytesEqual(a.IP, nil) {
		return true
	}
	return a.IP.IsUnspecified()
}

func (a *TCPAddr) opAddr() (raddr2 Addr) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPAddr).opAddr called on nil"))
	}
	if a == nil {
		return nil
	}
	return a
}

func ResolveTCPAddr(network []byte, address []byte) (rtCPAddr *TCPAddr, rerr error) {
	switch {
	case moxierun.BytesEqual(network, moxierun.Lit("tcp")), moxierun.BytesEqual(network, moxierun.Lit("tcp4")), moxierun.BytesEqual(network, moxierun.Lit("tcp6")):
	case moxierun.BytesEqual(network, moxierun.Lit("")):
		network = moxierun.Lit("tcp")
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
	return addrListForResolve(addrs, network, address).(*TCPAddr), nil
}

func TCPAddrFromAddrPort(addr netip.AddrPort) (rtCPAddr *TCPAddr) {
	return &TCPAddr{IP: func() []byte {
		__moxie_recv := addr.Addr()
		_ = __moxie_recv
		return __moxie_recv.AsSlice()
	}(), Zone: []byte(func() []byte {
		__moxie_recv := addr.Addr()
		_ = __moxie_recv
		return __moxie_recv.Zone()
	}()), Port: int32(addr.Port())}
}

type TCPConn struct {
	conn
}

type KeepAliveConfig struct {
	Enable   bool
	Idle     time.Duration
	Interval time.Duration
	Count    int32
}

func (c *TCPConn) SyscallConn() (rrawConn syscall.RawConn, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).SyscallConn called on nil"))
	}
	if !c.ok() {
		return nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	return newRawConn(c.fd), nil
}

func (c *TCPConn) ReadFrom(r io.Reader) (rn int64, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).ReadFrom called on nil"))
	}
	if !c.ok() {
		return 0, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, err := c.readFrom(r)
	_ = n
	_ = err
	if err != nil && err != io.EOF {
		err = &OpError{Op: moxierun.Lit("readfrom"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return n, err
}

func (c *TCPConn) WriteTo(w io.Writer) (rn int64, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).WriteTo called on nil"))
	}
	if !c.ok() {
		return 0, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, err1 := c.writeTo(w)
	_ = n
	_ = err1
	if err1 != nil && err1 != io.EOF {
		err1 = &OpError{Op: moxierun.Lit("writeto"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err1}
	}
	return n, err1
}

func (c *TCPConn) CloseRead() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).CloseRead called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := c.fd.closeRead(); err != nil {
		return &OpError{Op: moxierun.Lit("close"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return nil
}

func (c *TCPConn) CloseWrite() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).CloseWrite called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := c.fd.closeWrite(); err != nil {
		return &OpError{Op: moxierun.Lit("close"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return nil
}

func (c *TCPConn) SetLinger(sec int32) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).SetLinger called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := setLinger(c.fd, sec); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return nil
}

func (c *TCPConn) SetKeepAlive(keepalive bool) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).SetKeepAlive called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := setKeepAlive(c.fd, keepalive); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return nil
}

func (c *TCPConn) SetKeepAlivePeriod(d time.Duration) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).SetKeepAlivePeriod called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := setKeepAliveIdle(c.fd, d); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return nil
}

func (c *TCPConn) SetNoDelay(noDelay bool) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).SetNoDelay called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := setNoDelay(c.fd, noDelay); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return nil
}

func (c *TCPConn) MultipathTCP() (rok bool, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).MultipathTCP called on nil"))
	}
	if !c.ok() {
		return false, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	return isUsingMultipathTCP(c.fd), nil
}

func newTCPConn(fd *netFD, keepAliveIdle time.Duration, keepAliveCfg KeepAliveConfig) (rtCPConn *TCPConn) {
	setNoDelay(fd, true)
	if !keepAliveCfg.Enable && keepAliveIdle >= 0 {
		keepAliveCfg = KeepAliveConfig{Enable: true, Idle: keepAliveIdle}
	}
	c := &TCPConn{conn{fd}}
	_ = c
	if keepAliveCfg.Enable {
		c.SetKeepAliveConfig(keepAliveCfg)
	}
	return c
}

func DialTCP(network []byte, laddr *TCPAddr, raddr *TCPAddr) (rtCPConn *TCPConn, rerr error) {
	switch {
	case moxierun.BytesEqual(network, moxierun.Lit("tcp")), moxierun.BytesEqual(network, moxierun.Lit("tcp4")), moxierun.BytesEqual(network, moxierun.Lit("tcp6")):
	default:
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: network, Source: laddr.opAddr(), Addr: raddr.opAddr(), Err: UnknownNetworkError(network)}
	}
	if raddr == nil {
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: network, Source: laddr.opAddr(), Addr: nil, Err: errMissingAddress}
	}
	sd := &sysDialer{network: network, address: []byte(raddr.String())}
	_ = sd
	var (
		c   *TCPConn
		err error
	)
	_ = c
	_ = err

	if sd.MultipathTCP() {
		c, err = sd.dialMPTCP(context.Background(), laddr, raddr)
	} else {
		c, err = sd.dialTCP(context.Background(), laddr, raddr)
	}
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: network, Source: laddr.opAddr(), Addr: raddr.opAddr(), Err: err}
	}
	return c, nil
}

type TCPListener struct {
	fd *netFD
	lc ListenConfig
}

func (l *TCPListener) SyscallConn() (rrawConn syscall.RawConn, rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPListener).SyscallConn called on nil"))
	}
	if !l.ok() {
		return nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	return newRawListener(l.fd), nil
}

func (l *TCPListener) AcceptTCP() (rtCPConn *TCPConn, rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPListener).AcceptTCP called on nil"))
	}
	if !l.ok() {
		return nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	c, err := l.accept()
	_ = c
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("accept"), Net: l.fd.net, Source: nil, Addr: l.fd.laddr, Err: err}
	}
	return c, nil
}

func (l *TCPListener) Accept() (rconn Conn, rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPListener).Accept called on nil"))
	}
	if !l.ok() {
		return nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	c, err := l.accept()
	_ = c
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("accept"), Net: l.fd.net, Source: nil, Addr: l.fd.laddr, Err: err}
	}
	return c, nil
}

func (l *TCPListener) Close() (rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPListener).Close called on nil"))
	}
	if !l.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := l.close(); err != nil {
		return &OpError{Op: moxierun.Lit("close"), Net: l.fd.net, Source: nil, Addr: l.fd.laddr, Err: err}
	}
	return nil
}

func (l *TCPListener) Addr() (raddr Addr) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPListener).Addr called on nil"))
	}
	return l.fd.laddr
}

func (l *TCPListener) SetDeadline(t time.Time) (rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPListener).SetDeadline called on nil"))
	}
	if !l.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	return l.fd.SetDeadline(t)
}

func (l *TCPListener) File() (f *os.File, err error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPListener).File called on nil"))
	}
	if !l.ok() {
		return nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	f, err = l.file()
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("file"), Net: l.fd.net, Source: nil, Addr: l.fd.laddr, Err: err}
	}
	return f, err
}

func ListenTCP(network []byte, laddr *TCPAddr) (rtCPListener *TCPListener, rerr error) {
	switch {
	case moxierun.BytesEqual(network, moxierun.Lit("tcp")), moxierun.BytesEqual(network, moxierun.Lit("tcp4")), moxierun.BytesEqual(network, moxierun.Lit("tcp6")):
	default:
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: laddr.opAddr(), Err: UnknownNetworkError(network)}
	}
	if laddr == nil {
		laddr = &TCPAddr{}
	}
	sl := &sysListener{network: network, address: []byte(laddr.String())}
	_ = sl
	var (
		ln  *TCPListener
		err error
	)
	_ = ln
	_ = err

	if sl.MultipathTCP() {
		ln, err = sl.listenMPTCP(context.Background(), laddr)
	} else {
		ln, err = sl.listenTCP(context.Background(), laddr)
	}
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: laddr.opAddr(), Err: err}
	}
	return ln, nil
}

func roundDurationUp(d time.Duration, to time.Duration) (rduration time.Duration) {
	return (d + to - 1) / to
}

//mxtogo:generated stringer
func (v TCPConn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v KeepAliveConfig) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v TCPListener) String() string {
	return string(moxierun.Render(v))
}
