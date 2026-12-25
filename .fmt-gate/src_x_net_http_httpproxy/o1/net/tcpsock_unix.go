package net

import (
	"moxieout/moxierun"
	"moxieout/syscall"
)

func (c *TCPConn) SetKeepAliveConfig(config KeepAliveConfig) (rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*TCPConn).SetKeepAliveConfig called on nil"))
	}
	if !c.ok() {
		return func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	if err := setKeepAlive(c.fd, config.Enable); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	if err := setKeepAliveIdle(c.fd, config.Idle); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	if err := setKeepAliveInterval(c.fd, config.Interval); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	if err := setKeepAliveCount(c.fd, config.Count); err != nil {
		return &OpError{Op: moxierun.Lit("set"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return nil
}
