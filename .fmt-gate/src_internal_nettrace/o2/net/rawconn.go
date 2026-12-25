package net

import (
	"moxieout/internal/poll"
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/syscall"
	"unsafe"
)

type rawConn struct {
	fd *netFD
}

func (c *rawConn) ok() (rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*rawConn).ok called on nil"))
	}
	return c != nil && c.fd != nil
}

func (c *rawConn) Control(f syscall.RawConnControlAction) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*rawConn).Control called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	err := c.fd.pfd.RawControl(f)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(c.fd))
	if err != nil {
		err = &OpError{Op: moxierun.Lit("raw-control"), Net: c.fd.net, Source: nil, Addr: c.fd.laddr, Err: err}
	}
	return err
}

func (c *rawConn) Read(f syscall.RawConnAction) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*rawConn).Read called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	err := c.fd.pfd.RawRead(f)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(c.fd))
	if err != nil {
		err = &OpError{Op: moxierun.Lit("raw-read"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return err
}

func (c *rawConn) Write(f syscall.RawConnAction) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*rawConn).Write called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	err := c.fd.pfd.RawWrite(f)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(c.fd))
	if err != nil {
		err = &OpError{Op: moxierun.Lit("raw-write"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return err
}

func (c *rawConn) PollFD() (rfD *poll.FD) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*rawConn).PollFD called on nil"))
	}
	if !c.ok() {
		return nil
	}
	return &c.fd.pfd
}

func newRawConn(fd *netFD) (rrawConn *rawConn) { return &rawConn{fd: fd} }

func (c *rawConn) Network() (rstring []byte) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*rawConn).Network called on nil"))
	}
	return []byte(c.fd.net)
}

type rawListener struct {
	rawConn
}

func (l *rawListener) Read(f syscall.RawConnAction) (rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*rawListener).Read called on nil"))
	}
	return func() error {
		__moxie_iface := syscall.EINVAL
		return &__moxie_iface
	}()
}

func (l *rawListener) Write(f syscall.RawConnAction) (rerr error) {
	if l == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*rawListener).Write called on nil"))
	}
	return func() error {
		__moxie_iface := syscall.EINVAL
		return &__moxie_iface
	}()
}

func newRawListener(fd *netFD) (rrawListener *rawListener) {
	return &rawListener{rawConn{fd: fd}}
}

//mxtogo:generated stringer
func (v rawConn) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v rawListener) String() string {
	return string(moxierun.Render(v))
}
