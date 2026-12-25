package net

import (
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/syscall"
	"unsafe"
)

func (c *conn) writeBuffers(v *Buffers) (rn int64, rerr error) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*conn).writeBuffers called on nil"))
	}
	if !c.ok() {
		return 0, func() error {
			__moxie_iface := syscall.EINVAL
			return &__moxie_iface
		}()
	}
	n, err := c.fd.writeBuffers(v)
	_ = n
	_ = err
	if err != nil {
		return n, &OpError{Op: moxierun.Lit("writev"), Net: c.fd.net, Source: c.fd.laddr, Addr: c.fd.raddr, Err: err}
	}
	return n, nil
}

func (fd *netFD) writeBuffers(v *Buffers) (n int64, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).writeBuffers called on nil"))
	}
	n, err = fd.pfd.Writev((*[][]byte)(v))
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, wrapSyscallError(moxierun.Lit("writev"), err)
}
