package net

import (
	"moxieout/internal/poll"
	"moxieout/moxierun"
	"moxieout/runtime"
	"moxieout/syscall"
	"moxieout/time"
	"unsafe"
)

type netFD struct {
	pfd         poll.FD
	family      int32
	sotype      int32
	isConnected bool
	net         []byte
	laddr       Addr
	raddr       Addr
}

func (fd *netFD) name() (rb []byte) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).name called on nil"))
	}
	var ls, rs []byte
	_ = ls
	_ = rs
	if fd.laddr != nil {
		ls = []byte(fd.laddr.String())
	}
	if fd.raddr != nil {
		rs = []byte(fd.raddr.String())
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(fd.net), moxierun.Lit(":"), []byte(ls), moxierun.Lit("->"), []byte(rs)}))
}

func (fd *netFD) setAddr(laddr Addr, raddr Addr) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).setAddr called on nil"))
	}
	fd.laddr = laddr
	fd.raddr = raddr
}

func (fd *netFD) Close() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).Close called on nil"))
	}
	return fd.pfd.Close()
}

func (fd *netFD) shutdown(how int32) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).shutdown called on nil"))
	}
	err := fd.pfd.Shutdown(how)
	_ = err
	runtime.KeepAlive(unsafe.Pointer(fd))
	return wrapSyscallError(moxierun.Lit("shutdown"), err)
}

func (fd *netFD) closeRead() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).closeRead called on nil"))
	}
	return fd.shutdown(syscall.SHUT_RD)
}

func (fd *netFD) closeWrite() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).closeWrite called on nil"))
	}
	return fd.shutdown(syscall.SHUT_WR)
}

func (fd *netFD) Read(p []byte) (n int32, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).Read called on nil"))
	}
	n, err = fd.pfd.Read(p)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, wrapSyscallError(readSyscallName, err)
}

func (fd *netFD) readFrom(p []byte) (n int32, sa syscall.Sockaddr, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).readFrom called on nil"))
	}
	n, sa, err = fd.pfd.ReadFrom(p)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, moxierun.Clone(sa), wrapSyscallError(readFromSyscallName, err)
}

func (fd *netFD) readFromInet4(p []byte, from *syscall.SockaddrInet4) (n int32, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).readFromInet4 called on nil"))
	}
	n, err = fd.pfd.ReadFromInet4(p, from)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, wrapSyscallError(readFromSyscallName, err)
}

func (fd *netFD) readFromInet6(p []byte, from *syscall.SockaddrInet6) (n int32, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).readFromInet6 called on nil"))
	}
	n, err = fd.pfd.ReadFromInet6(p, from)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, wrapSyscallError(readFromSyscallName, err)
}

func (fd *netFD) readMsg(p []byte, oob []byte, flags int32) (n int32, oobn int32, retflags int32, sa syscall.Sockaddr, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).readMsg called on nil"))
	}
	n, oobn, retflags, sa, err = fd.pfd.ReadMsg(p, oob, flags)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, oobn, retflags, moxierun.Clone(sa), wrapSyscallError(readMsgSyscallName, err)
}

func (fd *netFD) readMsgInet4(p []byte, oob []byte, flags int32, sa *syscall.SockaddrInet4) (n int32, oobn int32, retflags int32, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).readMsgInet4 called on nil"))
	}
	n, oobn, retflags, err = fd.pfd.ReadMsgInet4(p, oob, flags, sa)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, oobn, retflags, wrapSyscallError(readMsgSyscallName, err)
}

func (fd *netFD) readMsgInet6(p []byte, oob []byte, flags int32, sa *syscall.SockaddrInet6) (n int32, oobn int32, retflags int32, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).readMsgInet6 called on nil"))
	}
	n, oobn, retflags, err = fd.pfd.ReadMsgInet6(p, oob, flags, sa)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, oobn, retflags, wrapSyscallError(readMsgSyscallName, err)
}

func (fd *netFD) Write(p []byte) (nn int32, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).Write called on nil"))
	}
	nn, err = fd.pfd.Write(p)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return nn, wrapSyscallError(writeSyscallName, err)
}

func (fd *netFD) writeTo(p []byte, sa syscall.Sockaddr) (n int32, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).writeTo called on nil"))
	}
	n, err = fd.pfd.WriteTo(p, sa)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, wrapSyscallError(writeToSyscallName, err)
}

func (fd *netFD) writeToInet4(p []byte, sa *syscall.SockaddrInet4) (n int32, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).writeToInet4 called on nil"))
	}
	n, err = fd.pfd.WriteToInet4(p, sa)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, wrapSyscallError(writeToSyscallName, err)
}

func (fd *netFD) writeToInet6(p []byte, sa *syscall.SockaddrInet6) (n int32, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).writeToInet6 called on nil"))
	}
	n, err = fd.pfd.WriteToInet6(p, sa)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, wrapSyscallError(writeToSyscallName, err)
}

func (fd *netFD) writeMsg(p []byte, oob []byte, sa syscall.Sockaddr) (n int32, oobn int32, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).writeMsg called on nil"))
	}
	n, oobn, err = fd.pfd.WriteMsg(p, oob, sa)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, oobn, wrapSyscallError(writeMsgSyscallName, err)
}

func (fd *netFD) writeMsgInet4(p []byte, oob []byte, sa *syscall.SockaddrInet4) (n int32, oobn int32, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).writeMsgInet4 called on nil"))
	}
	n, oobn, err = fd.pfd.WriteMsgInet4(p, oob, sa)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, oobn, wrapSyscallError(writeMsgSyscallName, err)
}

func (fd *netFD) writeMsgInet6(p []byte, oob []byte, sa *syscall.SockaddrInet6) (n int32, oobn int32, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).writeMsgInet6 called on nil"))
	}
	n, oobn, err = fd.pfd.WriteMsgInet6(p, oob, sa)
	runtime.KeepAlive(unsafe.Pointer(fd))
	return n, oobn, wrapSyscallError(writeMsgSyscallName, err)
}

func (fd *netFD) SetDeadline(t time.Time) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).SetDeadline called on nil"))
	}
	return fd.pfd.SetDeadline(t)
}

func (fd *netFD) SetReadDeadline(t time.Time) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).SetReadDeadline called on nil"))
	}
	return fd.pfd.SetReadDeadline(t)
}

func (fd *netFD) SetWriteDeadline(t time.Time) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).SetWriteDeadline called on nil"))
	}
	return fd.pfd.SetWriteDeadline(t)
}

//mxtogo:generated stringer
func (v netFD) String() string {
	return string(moxierun.Render(v))
}
