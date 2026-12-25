package net

import (
	"moxieout/context"
	"moxieout/internal/poll"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/runtime"
	"moxieout/syscall"
	"unsafe"
)

var readSyscallName = moxierun.Lit("read")

var readFromSyscallName = moxierun.Lit("recvfrom")

var readMsgSyscallName = moxierun.Lit("recvmsg")

var writeSyscallName = moxierun.Lit("write")

var writeToSyscallName = moxierun.Lit("sendto")

var writeMsgSyscallName = moxierun.Lit("sendmsg")

func newFD(sysfd int32, family int32, sotype int32, net []byte) (rnetFD *netFD, rerr error) {
	ret := &netFD{pfd: poll.FD{Sysfd: sysfd, IsStream: sotype == syscall.SOCK_STREAM, ZeroReadIsEOF: sotype != syscall.SOCK_DGRAM && sotype != syscall.SOCK_RAW}, family: family, sotype: sotype, net: []byte(net)}
	_ = ret
	return ret, nil
}

func (fd *netFD) init() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).init called on nil"))
	}
	return fd.pfd.Init(fd.net, true)
}

func (fd *netFD) connect(ctx context.Context, la syscall.Sockaddr, ra syscall.Sockaddr) (rsa syscall.Sockaddr, ret error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).connect called on nil"))
	}

	switch err7 := syscall.Connect(fd.pfd.Sysfd, ra); err7 {
	case syscall.EINPROGRESS, syscall.EALREADY, syscall.EINTR:
	case nil, syscall.EISCONN:
		{
			__moxie_fired := false
			_ = __moxie_fired
			{
				select {
				case <-ctx.Done():
					return nil, mapErr(ctx.Err())
					__moxie_fired = true
				default:
				}
				if !__moxie_fired {
					{
					}
				}
			}
		}

		if err5 := fd.pfd.Init(fd.net, true); err5 != nil {
			return nil, err5
		}
		runtime.KeepAlive(unsafe.Pointer(fd))
		return nil, nil
	case syscall.EINVAL:
		return nil, os.NewSyscallError(moxierun.Lit("connect"), err7)
	default:
		return nil, os.NewSyscallError(moxierun.Lit("connect"), err7)
	}
	if err6 := fd.pfd.Init(fd.net, true); err6 != nil {
		return nil, err6
	}
	if deadline, hasDeadline := ctx.Deadline(); hasDeadline {
		fd.pfd.SetWriteDeadline(deadline)
		defer fd.pfd.SetWriteDeadline(noDeadline())
	}

	if ctx.Err() != nil {
		return nil, mapErr(ctx.Err())
	}
	for {

		if err4 := fd.pfd.WaitWrite(); err4 != nil {
			{
				__moxie_fired := false
				_ = __moxie_fired
				{
					select {
					case <-ctx.Done():
						return nil, mapErr(ctx.Err())
						__moxie_fired = true
					default:
					}
					if !__moxie_fired {
						{
						}
					}
				}
			}

			return nil, err4
		}
		nerr, err3 := syscall.GetsockoptInt(fd.pfd.Sysfd, syscall.SOL_SOCKET, syscall.SO_ERROR)
		_ = nerr
		_ = err3
		if err3 != nil {
			return nil, os.NewSyscallError(moxierun.Lit("getsockopt"), err3)
		}
		switch err2 := syscall.Errno(nerr); err2 {
		case syscall.EINPROGRESS, syscall.EALREADY, syscall.EINTR:
		case syscall.EISCONN:
			return nil, nil
		case syscall.Errno(0):

			if rsa1, err1 := syscall.Getpeername(fd.pfd.Sysfd); err1 == nil {
				return moxierun.Clone(rsa1), nil
			}
		default:
			return nil, os.NewSyscallError(moxierun.Lit("connect"), err2)
		}
		runtime.KeepAlive(unsafe.Pointer(fd))
	}
	panic("moxie: unreachable")
}

func (fd *netFD) accept() (netfd *netFD, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).accept called on nil"))
	}
	d, rsa, errcall, err := fd.pfd.Accept()
	_ = d
	_ = rsa
	_ = errcall
	_ = err
	if err != nil {
		if int32(len(errcall)) != 0 {
			err = wrapSyscallError(errcall, err)
		}
		return nil, err
	}
	if netfd, err = newFD(d, fd.family, fd.sotype, fd.net); err != nil {
		syscall.Close(d)
		return nil, err
	}
	if err = netfd.init(); err != nil {
		netfd.Close()
		return nil, err
	}
	lsa, _ := syscall.Getsockname(netfd.pfd.Sysfd)
	_ = lsa
	netfd.setAddr(netfd.addrFunc()(lsa), netfd.addrFunc()(rsa))
	return netfd, nil
}

func newUnixFile(fd int32, name []byte) (rfile *os.File) {
	moxierun.Fatal(moxierun.Lit("mxtogo: linkname newUnixFile is not implemented"))
	panic("moxie: unreachable")
}

func (fd *netFD) dup() (f *os.File, err error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*netFD).dup called on nil"))
	}
	ns, call, err := fd.pfd.Dup()
	_ = ns
	_ = call
	_ = err
	if err != nil {
		if int32(len(call)) != 0 {
			err = os.NewSyscallError(call, err)
		}
		return nil, err
	}
	return newUnixFile(ns, fd.name()), nil
}
