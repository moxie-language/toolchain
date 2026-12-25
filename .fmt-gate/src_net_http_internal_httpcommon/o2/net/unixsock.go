package net

import (
	"moxieout/context"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
	"moxieout/time"
)

type UnixAddr struct {
	Name []byte
	Net  []byte
}

func (a *UnixAddr) Network() (rb []byte) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixAddr).Network called on nil"))
	}
	return []byte(a.Net)
}

func (a *UnixAddr) String() (rs string) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixAddr).String called on nil"))
	}
	if a == nil {
		return string(moxierun.Lit("<nil>"))
	}
	return string(a.Name)
}

func (a *UnixAddr) isWildcard() (rok bool) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixAddr).isWildcard called on nil"))
	}
	return a == nil || int32(len(a.Name)) == 0
}

func (a *UnixAddr) opAddr() (raddr2 Addr) {
	if a == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixAddr).opAddr called on nil"))
	}
	if a == nil {
		return nil
	}
	return a
}

func ResolveUnixAddr(network []byte, address []byte) (runixAddr *UnixAddr, rerr error) {
	switch {
	case moxierun.BytesEqual(network, moxierun.Lit("unix")), moxierun.BytesEqual(network, moxierun.Lit("unixgram")), moxierun.BytesEqual(network, moxierun.Lit("unixpacket")):
		return &UnixAddr{Name: address, Net: network}, nil
	default:
		return nil, func() error {
			__moxie_iface := UnknownNetworkError(network)
			return &__moxie_iface
		}()
	}
	panic("moxie: unreachable")
}

type UnixConn struct {
	conn
}

func (c *UnixConn) SyscallConn() (rrawConn syscall.RawConn, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).SyscallConn called on nil"))
	}
	if !c.ok() {
		return nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	return newRawConn(c.fd), nil
}

func (c *UnixConn) CloseRead() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).CloseRead called on nil"))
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

func (c *UnixConn) CloseWrite() (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).CloseWrite called on nil"))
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

func (c *UnixConn) ReadFromUnix(b []byte) (rn int32, runixAddr *UnixAddr, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).ReadFromUnix called on nil"))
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

func (c *UnixConn) ReadFrom(b []byte) (rn int32, raddr2 Addr, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).ReadFrom called on nil"))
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

func (c *UnixConn) ReadMsgUnix(b []byte, oob []byte) (n int32, oobn int32, flags int32, addr *UnixAddr, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).ReadMsgUnix called on nil"))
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

func (c *UnixConn) WriteToUnix(b []byte, addr *UnixAddr) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).WriteToUnix called on nil"))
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

func (c *UnixConn) WriteTo(b []byte, addr Addr) (rn int32, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).WriteTo called on nil"))
	}
	if !c.ok() {
		return 0, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	a, ok := addr.(*UnixAddr)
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

func (c *UnixConn) WriteMsgUnix(b []byte, oob []byte, addr *UnixAddr) (n int32, oobn int32, err error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixConn).WriteMsgUnix called on nil"))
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

func newUnixConn(fd *netFD) (runixConn *UnixConn) { return &UnixConn{conn{fd}} }

func DialUnix(network []byte, laddr *UnixAddr, raddr *UnixAddr) (runixConn *UnixConn, rerr error) {
	switch {
	case moxierun.BytesEqual(network, moxierun.Lit("unix")), moxierun.BytesEqual(network, moxierun.Lit("unixgram")), moxierun.BytesEqual(network, moxierun.Lit("unixpacket")):
	default:
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: network, Source: laddr.opAddr(), Addr: raddr.opAddr(), Err: UnknownNetworkError(network)}
	}
	sd := &sysDialer{network: network, address: []byte(raddr.String())}
	_ = sd
	c, err := sd.dialUnix(context.Background(), laddr, raddr)
	_ = c
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("dial"), Net: network, Source: laddr.opAddr(), Addr: raddr.opAddr(), Err: err}
	}
	return c, nil
}

type UnixListener struct {
	fd         *netFD
	path       []byte
	unlink     bool
	unlinkDone bool
}

func (ln *UnixListener) ok() (rok bool) {
	if ln == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixListener).ok called on nil"))
	}
	return ln != nil && ln.fd != nil
}

func (l *UnixListener) SyscallConn() (rrawConn syscall.RawConn, rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixListener).SyscallConn called on nil"))
	}
	if !l.ok() {
		return nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	return newRawListener(l.fd), nil
}

func (l *UnixListener) AcceptUnix() (runixConn *UnixConn, rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixListener).AcceptUnix called on nil"))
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

func (l *UnixListener) Accept() (rconn Conn, rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixListener).Accept called on nil"))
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

func (l *UnixListener) Close() (rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixListener).Close called on nil"))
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

func (l *UnixListener) Addr() (raddr Addr) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixListener).Addr called on nil"))
	}
	return l.fd.laddr
}

func (l *UnixListener) SetDeadline(t time.Time) (rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixListener).SetDeadline called on nil"))
	}
	if !l.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	return l.fd.SetDeadline(t)
}

func (l *UnixListener) File() (f *os.File, err error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*UnixListener).File called on nil"))
	}
	if !l.ok() {
		return nil, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	f, err = l.file()
	if err != nil {
		err = &OpError{Op: moxierun.Lit("file"), Net: l.fd.net, Source: nil, Addr: l.fd.laddr, Err: err}
	}
	return f, err
}

func ListenUnix(network []byte, laddr *UnixAddr) (runixListener *UnixListener, rerr error) {
	switch {
	case moxierun.BytesEqual(network, moxierun.Lit("unix")), moxierun.BytesEqual(network, moxierun.Lit("unixpacket")):
	default:
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: laddr.opAddr(), Err: UnknownNetworkError(network)}
	}
	if laddr == nil {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: laddr.opAddr(), Err: errMissingAddress}
	}
	sl := &sysListener{network: network, address: []byte(laddr.String())}
	_ = sl
	ln, err := sl.listenUnix(context.Background(), laddr)
	_ = ln
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: laddr.opAddr(), Err: err}
	}
	return ln, nil
}

func ListenUnixgram(network []byte, laddr *UnixAddr) (runixConn *UnixConn, rerr error) {
	switch {
	case moxierun.BytesEqual(network, moxierun.Lit("unixgram")):
	default:
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: laddr.opAddr(), Err: UnknownNetworkError(network)}
	}
	if laddr == nil {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: nil, Err: errMissingAddress}
	}
	sl := &sysListener{network: network, address: []byte(laddr.String())}
	_ = sl
	c, err := sl.listenUnixgram(context.Background(), laddr)
	_ = c
	_ = err
	if err != nil {
		return nil, &OpError{Op: moxierun.Lit("listen"), Net: network, Source: nil, Addr: laddr.opAddr(), Err: err}
	}
	return c, nil
}

//mxtogo:generated stringer
func (v UnixConn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v UnixListener) String() string {
	return string(moxierun.Render(v))
}
