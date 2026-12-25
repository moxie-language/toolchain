package poll

import (
	"moxieout/internal/itoa"
	"moxieout/internal/syscall/unix"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/syscall"
)

type FD struct {
	fdmu  fdMutex
	Sysfd int32
	SysFile
	pd            pollDesc
	csema         uint32
	isBlocking    uint32
	IsStream      bool
	ZeroReadIsEOF bool
	isFile        bool
}

func (fd *FD) Init(net []byte, pollable bool) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Init called on nil"))
	}
	fd.SysFile.init()

	if moxierun.BytesEqual(net, moxierun.Lit("file")) {
		fd.isFile = true
	}
	if !pollable {
		fd.isBlocking = 1
		return nil
	}
	err := fd.pd.init(fd)
	_ = err
	if err != nil {

		fd.isBlocking = 1
	}
	return err
}

func (fd *FD) destroy() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).destroy called on nil"))
	}

	fd.pd.close()
	err := fd.SysFile.destroy(fd.Sysfd)
	_ = err
	fd.Sysfd = -1
	runtime_Semrelease(&fd.csema)
	return err
}

func (fd *FD) Close() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Close called on nil"))
	}
	if !fd.fdmu.increfAndClose() {
		return errClosing(fd.isFile)
	}

	fd.pd.evict()

	err := fd.decref()
	_ = err

	if fd.isBlocking == 0 {
		runtime_Semacquire(&fd.csema)
	}
	return err
}

func (fd *FD) SetBlocking() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).SetBlocking called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()

	fd.isBlocking = 1
	return syscall.SetNonblock(fd.Sysfd, false)
}

var maxRW int32 = 1 << 30

func (fd *FD) Read(p []byte) (rn int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Read called on nil"))
	}
	if err := fd.readLock(); err != nil {
		return 0, err
	}
	defer fd.readUnlock()
	if int32(len(p)) == 0 {

		return 0, nil
	}
	if err := fd.pd.prepareRead(fd.isFile); err != nil {
		return 0, err
	}
	if fd.IsStream && int32(len(p)) > maxRW {
		p = moxierun.Resize(p, maxRW)
	}
	for {
		n, err := ignoringEINTRIO(syscall.Read, fd.Sysfd, p)
		_ = n
		_ = err
		if err != nil {
			n = 0
			if err == syscall.EAGAIN && fd.pd.pollable() {
				if err = fd.pd.waitRead(fd.isFile); err == nil {
					continue
				}
			}
		}
		err = fd.eofError(n, err)
		return n, err
	}
	panic("moxie: unreachable")
}

func (fd *FD) Pread(p []byte, off int64) (rn int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Pread called on nil"))
	}

	if ierr := fd.incref(); ierr != nil {
		return 0, ierr
	}
	if fd.IsStream && int32(len(p)) > maxRW {
		p = moxierun.Resize(p, maxRW)
	}
	for {
		rn, rerr = syscall.Pread(fd.Sysfd, p, off)
		if rerr != syscall.EINTR {
			break
		}
	}
	if rerr != nil {
		rn = 0
	}
	fd.decref()
	rerr = fd.eofError(rn, rerr)
	return rn, rerr
}

func (fd *FD) ReadFrom(p []byte) (rn int32, rsaddr syscall.Sockaddr, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).ReadFrom called on nil"))
	}
	if err := fd.readLock(); err != nil {
		return 0, nil, err
	}
	defer fd.readUnlock()
	if err := fd.pd.prepareRead(fd.isFile); err != nil {
		return 0, nil, err
	}
	for {
		n, sa, err := syscall.Recvfrom(fd.Sysfd, p, 0)
		_ = n
		_ = sa
		_ = err
		if err != nil {
			if err == syscall.EINTR {
				continue
			}
			n = 0
			if err == syscall.EAGAIN && fd.pd.pollable() {
				if err = fd.pd.waitRead(fd.isFile); err == nil {
					continue
				}
			}
		}
		err = fd.eofError(n, err)
		return n, moxierun.Clone(sa), err
	}
	panic("moxie: unreachable")
}

func (fd *FD) ReadFromInet4(p []byte, from *syscall.SockaddrInet4) (rn int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).ReadFromInet4 called on nil"))
	}
	if err := fd.readLock(); err != nil {
		return 0, err
	}
	defer fd.readUnlock()
	if err := fd.pd.prepareRead(fd.isFile); err != nil {
		return 0, err
	}
	for {
		n, err := unix.RecvfromInet4(fd.Sysfd, p, 0, from)
		_ = n
		_ = err
		if err != nil {
			if err == syscall.EINTR {
				continue
			}
			n = 0
			if err == syscall.EAGAIN && fd.pd.pollable() {
				if err = fd.pd.waitRead(fd.isFile); err == nil {
					continue
				}
			}
		}
		err = fd.eofError(n, err)
		return n, err
	}
	panic("moxie: unreachable")
}

func (fd *FD) ReadFromInet6(p []byte, from *syscall.SockaddrInet6) (rn int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).ReadFromInet6 called on nil"))
	}
	if err := fd.readLock(); err != nil {
		return 0, err
	}
	defer fd.readUnlock()
	if err := fd.pd.prepareRead(fd.isFile); err != nil {
		return 0, err
	}
	for {
		n, err := unix.RecvfromInet6(fd.Sysfd, p, 0, from)
		_ = n
		_ = err
		if err != nil {
			if err == syscall.EINTR {
				continue
			}
			n = 0
			if err == syscall.EAGAIN && fd.pd.pollable() {
				if err = fd.pd.waitRead(fd.isFile); err == nil {
					continue
				}
			}
		}
		err = fd.eofError(n, err)
		return n, err
	}
	panic("moxie: unreachable")
}

func (fd *FD) ReadMsg(p []byte, oob []byte, flags int32) (rn int32, roob int32, rflags int32, rsaddr syscall.Sockaddr, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).ReadMsg called on nil"))
	}
	if err := fd.readLock(); err != nil {
		return 0, 0, 0, nil, err
	}
	defer fd.readUnlock()
	if err := fd.pd.prepareRead(fd.isFile); err != nil {
		return 0, 0, 0, nil, err
	}
	for {
		n, oobn, sysflags, sa, err := syscall.Recvmsg(fd.Sysfd, p, oob, flags)
		_ = n
		_ = oobn
		_ = sysflags
		_ = sa
		_ = err
		if err != nil {
			if err == syscall.EINTR {
				continue
			}

			if err == syscall.EAGAIN && fd.pd.pollable() {
				if err = fd.pd.waitRead(fd.isFile); err == nil {
					continue
				}
			}
		}
		err = fd.eofError(n, err)
		return n, oobn, sysflags, moxierun.Clone(sa), err
	}
	panic("moxie: unreachable")
}

func (fd *FD) ReadMsgInet4(p []byte, oob []byte, flags int32, sa4 *syscall.SockaddrInet4) (rn int32, roob int32, rflags int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).ReadMsgInet4 called on nil"))
	}
	if err := fd.readLock(); err != nil {
		return 0, 0, 0, err
	}
	defer fd.readUnlock()
	if err := fd.pd.prepareRead(fd.isFile); err != nil {
		return 0, 0, 0, err
	}
	for {
		n, oobn, sysflags, err := unix.RecvmsgInet4(fd.Sysfd, p, oob, flags, sa4)
		_ = n
		_ = oobn
		_ = sysflags
		_ = err
		if err != nil {
			if err == syscall.EINTR {
				continue
			}

			if err == syscall.EAGAIN && fd.pd.pollable() {
				if err = fd.pd.waitRead(fd.isFile); err == nil {
					continue
				}
			}
		}
		err = fd.eofError(n, err)
		return n, oobn, sysflags, err
	}
	panic("moxie: unreachable")
}

func (fd *FD) ReadMsgInet6(p []byte, oob []byte, flags int32, sa6 *syscall.SockaddrInet6) (rn int32, roob int32, rflags int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).ReadMsgInet6 called on nil"))
	}
	if err := fd.readLock(); err != nil {
		return 0, 0, 0, err
	}
	defer fd.readUnlock()
	if err := fd.pd.prepareRead(fd.isFile); err != nil {
		return 0, 0, 0, err
	}
	for {
		n, oobn, sysflags, err := unix.RecvmsgInet6(fd.Sysfd, p, oob, flags, sa6)
		_ = n
		_ = oobn
		_ = sysflags
		_ = err
		if err != nil {
			if err == syscall.EINTR {
				continue
			}

			if err == syscall.EAGAIN && fd.pd.pollable() {
				if err = fd.pd.waitRead(fd.isFile); err == nil {
					continue
				}
			}
		}
		err = fd.eofError(n, err)
		return n, oobn, sysflags, err
	}
	panic("moxie: unreachable")
}

func (fd *FD) Write(p []byte) (rn int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Write called on nil"))
	}
	if err := fd.writeLock(); err != nil {
		return 0, err
	}
	defer fd.writeUnlock()
	if err := fd.pd.prepareWrite(fd.isFile); err != nil {
		return 0, err
	}
	var nn int32
	_ = nn
	for {
		var limit int32 = int32(len(p))
		_ = limit
		if fd.IsStream && limit-nn > maxRW {
			limit = nn + maxRW
		}
		n, err := ignoringEINTRIO(syscall.Write, fd.Sysfd, moxierun.Reslice(p, int32(nn), int32(limit)))
		_ = n
		_ = err
		if n > 0 {
			if n > limit-nn {
				moxierun.Fatal(moxierun.ConcatN([][]byte{moxierun.Lit("invalid return from write: got "), []byte(itoa.Itoa(n)), moxierun.Lit(" from a write of "), []byte(itoa.Itoa(limit - nn))}))
			}
			nn += n
		}
		if nn == int32(len(p)) {
			return nn, err
		}
		if err == syscall.EAGAIN && fd.pd.pollable() {
			if err = fd.pd.waitWrite(fd.isFile); err == nil {
				continue
			}
		}
		if err != nil {
			return nn, err
		}
		if n == 0 {
			return nn, io.ErrUnexpectedEOF
		}
	}
	panic("moxie: unreachable")
}

func (fd *FD) Pwrite(p []byte, off int64) (rn int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Pwrite called on nil"))
	}

	if err := fd.incref(); err != nil {
		return 0, err
	}
	defer fd.decref()
	var nn int32
	_ = nn
	for {
		var limit int32 = int32(len(p))
		_ = limit
		if fd.IsStream && limit-nn > maxRW {
			limit = nn + maxRW
		}
		n, err := syscall.Pwrite(fd.Sysfd, moxierun.Reslice(p, int32(nn), int32(limit)), off+int64(nn))
		_ = n
		_ = err
		if err == syscall.EINTR {
			continue
		}
		if n > 0 {
			nn += n
		}
		if nn == int32(len(p)) {
			return nn, err
		}
		if err != nil {
			return nn, err
		}
		if n == 0 {
			return nn, io.ErrUnexpectedEOF
		}
	}
	panic("moxie: unreachable")
}

func (fd *FD) WriteToInet4(p []byte, sa *syscall.SockaddrInet4) (rn int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).WriteToInet4 called on nil"))
	}
	if err := fd.writeLock(); err != nil {
		return 0, err
	}
	defer fd.writeUnlock()
	if err := fd.pd.prepareWrite(fd.isFile); err != nil {
		return 0, err
	}
	for {
		err := unix.SendtoInet4(fd.Sysfd, p, 0, sa)
		_ = err
		if err == syscall.EINTR {
			continue
		}
		if err == syscall.EAGAIN && fd.pd.pollable() {
			if err = fd.pd.waitWrite(fd.isFile); err == nil {
				continue
			}
		}
		if err != nil {
			return 0, err
		}
		return int32(len(p)), nil
	}
	panic("moxie: unreachable")
}

func (fd *FD) WriteToInet6(p []byte, sa *syscall.SockaddrInet6) (rn int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).WriteToInet6 called on nil"))
	}
	if err := fd.writeLock(); err != nil {
		return 0, err
	}
	defer fd.writeUnlock()
	if err := fd.pd.prepareWrite(fd.isFile); err != nil {
		return 0, err
	}
	for {
		err := unix.SendtoInet6(fd.Sysfd, p, 0, sa)
		_ = err
		if err == syscall.EINTR {
			continue
		}
		if err == syscall.EAGAIN && fd.pd.pollable() {
			if err = fd.pd.waitWrite(fd.isFile); err == nil {
				continue
			}
		}
		if err != nil {
			return 0, err
		}
		return int32(len(p)), nil
	}
	panic("moxie: unreachable")
}

func (fd *FD) WriteTo(p []byte, sa syscall.Sockaddr) (rn int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).WriteTo called on nil"))
	}
	if err := fd.writeLock(); err != nil {
		return 0, err
	}
	defer fd.writeUnlock()
	if err := fd.pd.prepareWrite(fd.isFile); err != nil {
		return 0, err
	}
	for {
		err := syscall.Sendto(fd.Sysfd, p, 0, sa)
		_ = err
		if err == syscall.EINTR {
			continue
		}
		if err == syscall.EAGAIN && fd.pd.pollable() {
			if err = fd.pd.waitWrite(fd.isFile); err == nil {
				continue
			}
		}
		if err != nil {
			return 0, err
		}
		return int32(len(p)), nil
	}
	panic("moxie: unreachable")
}

func (fd *FD) WriteMsg(p []byte, oob []byte, sa syscall.Sockaddr) (rn int32, roob int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).WriteMsg called on nil"))
	}
	if err := fd.writeLock(); err != nil {
		return 0, 0, err
	}
	defer fd.writeUnlock()
	if err := fd.pd.prepareWrite(fd.isFile); err != nil {
		return 0, 0, err
	}
	for {
		n, err := syscall.SendmsgN(fd.Sysfd, p, oob, sa, 0)
		_ = n
		_ = err
		if err == syscall.EINTR {
			continue
		}
		if err == syscall.EAGAIN && fd.pd.pollable() {
			if err = fd.pd.waitWrite(fd.isFile); err == nil {
				continue
			}
		}
		if err != nil {
			return n, 0, err
		}
		return n, int32(len(oob)), err
	}
	panic("moxie: unreachable")
}

func (fd *FD) WriteMsgInet4(p []byte, oob []byte, sa *syscall.SockaddrInet4) (rn int32, roob int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).WriteMsgInet4 called on nil"))
	}
	if err := fd.writeLock(); err != nil {
		return 0, 0, err
	}
	defer fd.writeUnlock()
	if err := fd.pd.prepareWrite(fd.isFile); err != nil {
		return 0, 0, err
	}
	for {
		n, err := unix.SendmsgNInet4(fd.Sysfd, p, oob, sa, 0)
		_ = n
		_ = err
		if err == syscall.EINTR {
			continue
		}
		if err == syscall.EAGAIN && fd.pd.pollable() {
			if err = fd.pd.waitWrite(fd.isFile); err == nil {
				continue
			}
		}
		if err != nil {
			return n, 0, err
		}
		return n, int32(len(oob)), err
	}
	panic("moxie: unreachable")
}

func (fd *FD) WriteMsgInet6(p []byte, oob []byte, sa *syscall.SockaddrInet6) (rn int32, roob int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).WriteMsgInet6 called on nil"))
	}
	if err := fd.writeLock(); err != nil {
		return 0, 0, err
	}
	defer fd.writeUnlock()
	if err := fd.pd.prepareWrite(fd.isFile); err != nil {
		return 0, 0, err
	}
	for {
		n, err := unix.SendmsgNInet6(fd.Sysfd, p, oob, sa, 0)
		_ = n
		_ = err
		if err == syscall.EINTR {
			continue
		}
		if err == syscall.EAGAIN && fd.pd.pollable() {
			if err = fd.pd.waitWrite(fd.isFile); err == nil {
				continue
			}
		}
		if err != nil {
			return n, 0, err
		}
		return n, int32(len(oob)), err
	}
	panic("moxie: unreachable")
}

func (fd *FD) Accept() (rfd int32, rsaddr syscall.Sockaddr, rname []byte, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Accept called on nil"))
	}
	if err := fd.readLock(); err != nil {
		return -1, nil, moxierun.Lit(""), err
	}
	defer fd.readUnlock()
	if err := fd.pd.prepareRead(fd.isFile); err != nil {
		return -1, nil, moxierun.Lit(""), err
	}
	for {
		s, rsa, errcall, err := accept(fd.Sysfd)
		_ = s
		_ = rsa
		_ = errcall
		_ = err
		if err == nil {
			return s, moxierun.Clone(rsa), moxierun.Lit(""), err
		}
		switch err {
		case syscall.EINTR:
			continue
		case syscall.EAGAIN:
			if fd.pd.pollable() {
				if err = fd.pd.waitRead(fd.isFile); err == nil {
					continue
				}
			}
		case syscall.ECONNABORTED:

			continue
		}
		return -1, nil, []byte(errcall), err
	}
	panic("moxie: unreachable")
}

func (fd *FD) Fchmod(mode uint32) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Fchmod called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	for {
		rerr = syscall.Fchmod(fd.Sysfd, mode)
		if rerr != syscall.EINTR {
			return rerr
		}
	}
	panic("moxie: unreachable")
}

func (fd *FD) Fstat(s *syscall.Stat_t) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Fstat called on nil"))
	}
	if err := fd.incref(); err != nil {
		return err
	}
	defer fd.decref()
	for {
		rerr = syscall.Fstat(fd.Sysfd, s)
		if rerr != syscall.EINTR {
			return rerr
		}
	}
	panic("moxie: unreachable")
}

var dupCloexecUnsupported bool

func initDupCloexecUnsupported() { dupCloexecUnsupported = true }

func DupCloseOnExec(fd int32) (rfd int32, rname []byte, rerr error) {
	if syscall.F_DUPFD_CLOEXEC != 0 && !dupCloexecUnsupported {
		r0, err := unix.Fcntl(fd, syscall.F_DUPFD_CLOEXEC, 0)
		_ = r0
		_ = err
		if err == nil {
			return r0, moxierun.Lit(""), nil
		}
		switch err {
		case syscall.EINVAL, syscall.ENOSYS:

			initDupCloexecUnsupported()
		default:
			return -1, moxierun.Lit("fcntl"), err
		}
	}
	return dupCloseOnExecOld(fd)
}

func (fd *FD) Dup() (rfd int32, rname []byte, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).Dup called on nil"))
	}
	if err := fd.incref(); err != nil {
		return -1, moxierun.Lit(""), err
	}
	defer fd.decref()
	return DupCloseOnExec(fd.Sysfd)
}

func (fd *FD) WaitWrite() (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).WaitWrite called on nil"))
	}
	return fd.pd.waitWrite(fd.isFile)
}

func (fd *FD) WriteOnce(p []byte) (rn int32, rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).WriteOnce called on nil"))
	}
	if err := fd.writeLock(); err != nil {
		return 0, err
	}
	defer fd.writeUnlock()
	return ignoringEINTRIO(syscall.Write, fd.Sysfd, p)
}

func (fd *FD) RawRead(f syscall.RawConnAction) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).RawRead called on nil"))
	}
	if err := fd.readLock(); err != nil {
		return err
	}
	defer fd.readUnlock()
	if err := fd.pd.prepareRead(fd.isFile); err != nil {
		return err
	}
	for {
		if f.RawAction(uintptr(fd.Sysfd)) {
			return nil
		}
		if err := fd.pd.waitRead(fd.isFile); err != nil {
			return err
		}
	}
	panic("moxie: unreachable")
}

func (fd *FD) RawWrite(f syscall.RawConnAction) (rerr error) {
	if fd == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: poll.(*FD).RawWrite called on nil"))
	}
	if err := fd.writeLock(); err != nil {
		return err
	}
	defer fd.writeUnlock()
	if err := fd.pd.prepareWrite(fd.isFile); err != nil {
		return err
	}
	for {
		if f.RawAction(uintptr(fd.Sysfd)) {
			return nil
		}
		if err := fd.pd.waitWrite(fd.isFile); err != nil {
			return err
		}
	}
	panic("moxie: unreachable")
}

func ignoringEINTRIO(fn func(f int32, b []byte) (int32, error), fd int32, p []byte) (rn int32, rerr error) {
	for {
		n, err := fn(fd, p)
		_ = n
		_ = err
		if err != syscall.EINTR {
			return n, err
		}
	}
	panic("moxie: unreachable")
}

//mxtogo:generated stringer
func (v FD) String() string {
	return string(moxierun.Render(v))
}
