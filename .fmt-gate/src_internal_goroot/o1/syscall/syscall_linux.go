package syscall

import (
	"moxieout/internal/itoa"
	runtimesyscall "moxieout/internal/runtime/syscall"
	"moxieout/moxielang.dev/pkg/mxutil"
	"moxieout/moxierun"
	"unsafe"
)

func runtime_entersyscall() {}

func runtime_exitsyscall() {}

func RawSyscall(trap uintptr, a1 uintptr, a2 uintptr, a3 uintptr) (r1 uintptr, r2 uintptr, err Errno) {
	return RawSyscall6(trap, a1, a2, a3, 0, 0, 0)
}

func RawSyscall6(trap uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, a6 uintptr) (r1 uintptr, r2 uintptr, err Errno) {
	var errno uintptr
	_ = errno
	r1, r2, errno = runtimesyscall.Syscall6(trap, a1, a2, a3, a4, a5, a6)
	err = Errno(errno)
	return r1, r2, err
}

func Syscall(trap uintptr, a1 uintptr, a2 uintptr, a3 uintptr) (r1 uintptr, r2 uintptr, err Errno) {
	runtime_entersyscall()

	r1, r2, err = RawSyscall6(trap, a1, a2, a3, 0, 0, 0)
	runtime_exitsyscall()
	return r1, r2, err
}

func Syscall6(trap uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, a6 uintptr) (r1 uintptr, r2 uintptr, err Errno) {
	runtime_entersyscall()
	r1, r2, err = RawSyscall6(trap, a1, a2, a3, a4, a5, a6)
	runtime_exitsyscall()
	return r1, r2, err
}

func rawSyscallNoError(trap uintptr, a1 uintptr, a2 uintptr, a3 uintptr) (r1 uintptr, r2 uintptr) {
	r1, r2, _ = RawSyscall6(trap, a1, a2, a3, 0, 0, 0)
	return r1, r2
}

func rawVforkSyscall(trap uintptr, a1 uintptr, a2 uintptr, a3 uintptr) (r1 uintptr, err Errno) {
	r1, _, err = RawSyscall6(trap, a1, a2, a3, 0, 0, 0)
	return r1, err
}

func Access(path []byte, mode uint32) (err error) {
	return Faccessat(_AT_FDCWD, []byte(path), mode, 0)
}

func Chmod(path []byte, mode uint32) (err error) {
	return Fchmodat(_AT_FDCWD, []byte(path), mode, 0)
}

func Chown(path []byte, uid int32, gid int32) (err error) {
	return Fchownat(_AT_FDCWD, []byte(path), uid, gid, 0)
}

func Creat(path []byte, mode uint32) (fd int32, err error) {
	return Open([]byte(path), O_CREAT|O_WRONLY|O_TRUNC, mode)
}

func EpollCreate(size int32) (fd int32, err error) {
	if size <= 0 {
		return -1, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	return EpollCreate1(0)
}

func isGroupMember(gid int32) (rok bool) {
	groups, err := Getgroups()
	_ = groups
	_ = err
	if err != nil {
		return false
	}
	for _, g := range groups {
		_ = g
		if g == gid {
			return true
		}
	}
	return false
}

type SysProcAttr struct {
}

var _LINUX_CAPABILITY_VERSION_3 uint32 = 0x20080522

type capHeader struct {
	version uint32
	pid     int32
}

var capDataSize int32 = 12

var capDataEffective int32 = 0

func capToMask(capv uintptr) (rn uint32) { return 1 << uint32(capv&31) }

func isCapDacOverrideSet() (rok bool) {
	var _CAP_DAC_OVERRIDE uintptr = 1
	_ = _CAP_DAC_OVERRIDE
	var hdr capHeader
	_ = hdr
	hdr.version = _LINUX_CAPABILITY_VERSION_3
	data := make([]byte, 2*capDataSize)
	_ = data
	_, _, err := RawSyscall(SYS_CAPGET, uintptr(unsafe.Pointer(&hdr)), uintptr(abiBufferOf(data)), 0)
	_ = err
	return err == 0 && abiGet32(data, capDataEffective)&capToMask(_CAP_DAC_OVERRIDE) != 0
}

func Faccessat(dirfd int32, path []byte, mode uint32, flags int32) (err error) {
	if flags == 0 {
		return faccessat(dirfd, []byte(path), mode)
	}

	if aerr := faccessat2(dirfd, []byte(path), mode, flags); aerr != ENOSYS && aerr != EPERM {
		return aerr
	}

	if flags & ^(_AT_SYMLINK_NOFOLLOW|_AT_EACCESS) != 0 {
		return func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	var st Stat_t
	_ = st
	if ferr := fstatat(dirfd, []byte(path), &st, flags&_AT_SYMLINK_NOFOLLOW); ferr != nil {
		return ferr
	}
	mode &= 7
	if mode == 0 {
		return nil
	}

	var uid int32
	_ = uid
	if flags&_AT_EACCESS != 0 {
		uid = Geteuid()
		if uid != 0 && isCapDacOverrideSet() {

			uid = 0
		}
	} else {
		uid = Getuid()
	}
	if uid == 0 {
		if mode&1 == 0 {

			return nil
		}
		if st.Mode&0111 != 0 {

			return nil
		}
		return func() error {
			__moxie_iface := EACCES
			return &__moxie_iface
		}()
	}
	var fmode uint32
	_ = fmode
	if uint32(uid) == st.Uid {
		fmode = (st.Mode >> 6) & 7
	} else {
		var gid int32
		_ = gid
		if flags&_AT_EACCESS != 0 {
			gid = Getegid()
		} else {
			gid = Getgid()
		}
		if uint32(gid) == st.Gid || isGroupMember(int32(st.Gid)) {
			fmode = (st.Mode >> 3) & 7
		} else {
			fmode = st.Mode & 7
		}
	}
	if fmode&mode == mode {
		return nil
	}
	return func() error {
		__moxie_iface := EACCES
		return &__moxie_iface
	}()
}

func Fchmodat(dirfd int32, path []byte, mode uint32, flags int32) (rerr error) {

	if flags != 0 {
		err := fchmodat2(dirfd, []byte(path), mode, flags)
		_ = err
		if err == ENOSYS {

			if flags&^(_AT_SYMLINK_NOFOLLOW|_AT_EMPTY_PATH) != 0 {
				return func() error {
					__moxie_iface := EINVAL
					return &__moxie_iface
				}()
			} else if flags&(_AT_SYMLINK_NOFOLLOW|_AT_EMPTY_PATH) != 0 {
				return func() error {
					__moxie_iface := EOPNOTSUPP
					return &__moxie_iface
				}()
			}
		}
		return err
	}
	return fchmodat(dirfd, []byte(path), mode)
}

func Link(oldpath []byte, newpath []byte) (err error) {
	return linkat(_AT_FDCWD, []byte(oldpath), _AT_FDCWD, []byte(newpath), 0)
}

func Mkdir(path []byte, mode uint32) (err error) {
	return Mkdirat(_AT_FDCWD, []byte(path), mode)
}

func Mknod(path []byte, mode uint32, dev int32) (err error) {
	return Mknodat(_AT_FDCWD, []byte(path), mode, dev)
}

func Open(path []byte, mode int32, perm uint32) (fd int32, err error) {
	return openat(_AT_FDCWD, []byte(path), mode|O_LARGEFILE, perm)
}

func Openat(dirfd int32, path []byte, flags int32, mode uint32) (fd int32, err error) {
	return openat(dirfd, []byte(path), flags|O_LARGEFILE, mode)
}

func Pipe(p []int32) (rerr error) { return Pipe2(p, 0) }

func Pipe2(p []int32, flags int32) (rerr error) {
	if int32(len(p)) != 2 {
		return func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	pp := make([]int32, 2)
	_ = pp
	err := pipe2(&pp[0], flags)
	_ = err
	if err == nil {
		p[0] = pp[0]
		p[1] = pp[1]
	}
	return err
}

func Readlink(path []byte, buf []byte) (n int32, err error) {
	return readlinkat(_AT_FDCWD, []byte(path), buf)
}

func Rename(oldpath []byte, newpath []byte) (err error) {
	return Renameat(_AT_FDCWD, []byte(oldpath), _AT_FDCWD, []byte(newpath))
}

func Rmdir(path []byte) (rerr error) {
	return unlinkat(_AT_FDCWD, []byte(path), _AT_REMOVEDIR)
}

func Symlink(oldpath []byte, newpath []byte) (err error) {
	return symlinkat([]byte(oldpath), _AT_FDCWD, []byte(newpath))
}

func Unlink(path []byte) (rerr error) { return unlinkat(_AT_FDCWD, []byte(path), 0) }

func Unlinkat(dirfd int32, path []byte) (rerr error) {
	return unlinkat(dirfd, []byte(path), 0)
}

func Utimes(path []byte, tv []Timeval) (err error) {
	if int32(len(tv)) != 2 {
		return func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	return utimes([]byte(path), &tv[0])
}

func UtimesNano(path []byte, ts []Timespec) (err error) {
	if int32(len(ts)) != 2 {
		return func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	return utimensat(_AT_FDCWD, []byte(path), &ts[0], 0)
}

func Futimesat(dirfd int32, path []byte, tv []Timeval) (err error) {
	if int32(len(tv)) != 2 {
		return func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	return futimesat(dirfd, []byte(path), &tv[0])
}

func Futimes(fd int32, tv []Timeval) (err error) {

	return Utimes(moxierun.Concat(moxierun.Lit("/proc/self/fd/"), []byte(itoa.Itoa(fd))), tv)
}

var ImplementsGetwd = true

func Getwd() (wd []byte, err error) {
	buf := make([]byte, 0x1000)
	_ = buf
	n, err := Getcwd(buf)
	_ = n
	_ = err
	if err != nil {
		return moxierun.Lit(""), err
	}

	if n < 1 || n > int32(len(buf)) || buf[n-1] != 0 {
		return moxierun.Lit(""), func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}

	if buf[0] != '/' {
		return moxierun.Lit(""), func() error {
			__moxie_iface := ENOENT
			return &__moxie_iface
		}()
	}
	return []byte(moxierun.Push([]byte{}, moxierun.Reslice(buf, int32(0), int32(n-1))...)), nil
}

func Getgroups() (gids []int32, err error) {
	n, err := getgroups(0, nil)
	_ = n
	_ = err
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}

	if n < 0 || n > 1<<20 {
		return nil, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	a := make([]_Gid_t, n)
	_ = a
	n, err = getgroups(n, &a[0])
	if err != nil {
		return nil, err
	}
	gids = make([]int32, n)
	for __moxie_i, v := range moxierun.Reslice(a, int32(0), int32(n)) {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		gids[i] = int32(v)
	}
	return gids, err
}

func Setgroups(gids []int32) (err error) {
	n := uintptr(int32(len(gids)))
	_ = n
	if n == 0 {
		if _, _, e1 := AllThreadsSyscall(SYS_SETGROUPS, 0, 0, 0); e1 != 0 {
			err = errnoErr(e1)
		}
		return
	}
	a := make([]_Gid_t, int32(len(gids)))
	_ = a
	for __moxie_i, v := range gids {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		a[i] = _Gid_t(v)
	}
	if _, _, e1 := AllThreadsSyscall(SYS_SETGROUPS, n, uintptr(unsafe.Pointer(&a[0])), 0); e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

type WaitStatus uint32

var mask WaitStatus = 0x7F

var core WaitStatus = 0x80

var exited WaitStatus = 0x00

var stopped WaitStatus = 0x7F

var shift int32 = 8

func (w WaitStatus) Exited() (rok bool) { return w&mask == exited }

func (w WaitStatus) Signaled() (rok bool) {
	return w&mask != stopped && w&mask != exited
}

func (w WaitStatus) Stopped() (rok bool) { return w&0xFF == stopped }

func (w WaitStatus) Continued() (rok bool) { return w == 0xFFFF }

func (w WaitStatus) CoreDump() (rok bool) {
	return w.Signaled() && w&core != 0
}

func (w WaitStatus) ExitStatus() (rn int32) {
	if !w.Exited() {
		return -1
	}
	return int32(w>>shift) & 0xFF
}

func (w WaitStatus) Signal() (rsignal Signal) {
	if !w.Signaled() {
		return -1
	}
	return Signal(w & mask)
}

func (w WaitStatus) StopSignal() (rsignal Signal) {
	if !w.Stopped() {
		return -1
	}
	return Signal(w>>shift) & 0xFF
}

func (w WaitStatus) TrapCause() (rn int32) {
	if w.StopSignal() != SIGTRAP {
		return -1
	}
	return int32(w>>shift) >> 8
}

func Wait4(pid int32, wstatus *WaitStatus, options int32, rusage *Rusage) (wpid int32, err error) {
	var status _C_int
	_ = status
	wpid, err = wait4(pid, &status, options, rusage)
	if wstatus != nil {
		*wstatus = WaitStatus(status)
	}
	return wpid, err
}

func Mkfifo(path []byte, mode uint32) (err error) {
	return Mknod([]byte(path), mode|S_IFIFO, 0)
}

func (sa *SockaddrInet4) sockaddr(buf []byte) (r_Socklen _Socklen, rerr error) {
	if sa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*SockaddrInet4).sockaddr called on nil"))
	}
	if int32(len(buf)) < SizeofSockaddrInet4 {
		return 0, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	if !sockSetPort(buf, sa.Port) {
		return 0, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	sockSetFamily(buf, uint16(AF_INET))
	copy(sockIPv4Addr(buf), sa.Addr)
	return _Socklen(SizeofSockaddrInet4), nil
}

func (sa *SockaddrInet6) sockaddr(buf []byte) (r_Socklen _Socklen, rerr error) {
	if sa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*SockaddrInet6).sockaddr called on nil"))
	}
	if int32(len(buf)) < SizeofSockaddrInet6 {
		return 0, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	if !sockSetPort(buf, sa.Port) {
		return 0, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	sockSetFamily(buf, uint16(AF_INET6))
	abiPut32(buf, sockIn6OffScope, sa.ZoneId)
	copy(sockIPv6Addr(buf), sa.Addr)
	return _Socklen(SizeofSockaddrInet6), nil
}

func (sa *SockaddrUnix) sockaddr(buf []byte) (r_Socklen _Socklen, rerr error) {
	if sa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*SockaddrUnix).sockaddr called on nil"))
	}
	if int32(len(buf)) < sockUnOffPath+sockUnPathLen {
		return 0, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	name := []byte(sa.Name)
	_ = name
	var n int32 = int32(len(name))
	_ = n
	if n > sockUnPathLen {
		return 0, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}

	isAbstract := n > 0 && (name[0] == '@' || name[0] == '\x00')
	_ = isAbstract

	if n == sockUnPathLen && !isAbstract {
		return 0, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	sockSetFamily(buf, uint16(AF_UNIX))
	path := sockUnixPath(buf)
	_ = path
	for i := int32(0); i < n; i++ {
		path[i] = name[i]
	}

	sl := _Socklen(2 + n)
	_ = sl
	if isAbstract {

		path[0] = 0
	} else if n > 0 {

		sl++
	}
	return sl, nil
}

type SockaddrLinklayer struct {
	Protocol uint16
	Ifindex  int32
	Hatype   uint16
	Pkttype  uint8
	Halen    uint8
	Addr     []byte
}

func newSockaddrLinklayer() (sa SockaddrLinklayer) {
	sa.Addr = make([]byte, linkAddrLen)
	return sa
}

func NewSockaddrLinklayer(ifindex int32, halen uint8, addr []byte) (sa SockaddrLinklayer) {
	sa = newSockaddrLinklayer()
	sa.Ifindex = ifindex
	sa.Halen = halen
	copy(sa.Addr, addr)
	return sa
}

func (sa *SockaddrLinklayer) sockaddr(buf []byte) (r_Socklen _Socklen, rerr error) {
	if sa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*SockaddrLinklayer).sockaddr called on nil"))
	}
	if int32(len(buf)) < SizeofSockaddrLinklayer {
		return 0, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	if sa.Ifindex < 0 || sa.Ifindex > 0x7fffffff {
		return 0, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	sockSetFamily(buf, uint16(AF_PACKET))
	abiPut16(buf, sockLlOffProtocol, sa.Protocol)
	abiPut32(buf, sockLlOffIfindex, uint32(sa.Ifindex))
	abiPut16(buf, sockLlOffHatype, sa.Hatype)
	abiPut8(buf, sockLlOffPkttype, sa.Pkttype)
	abiPut8(buf, sockLlOffHalen, sa.Halen)
	copy(abiWindow(buf, sockLlOffAddr, sockLlAddrLen), sa.Addr)
	return _Socklen(SizeofSockaddrLinklayer), nil
}

type SockaddrNetlink struct {
	Family uint16
	Pad    uint16
	Pid    uint32
	Groups uint32
}

func (sa *SockaddrNetlink) sockaddr(buf []byte) (r_Socklen _Socklen, rerr error) {
	if sa == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*SockaddrNetlink).sockaddr called on nil"))
	}
	if int32(len(buf)) < SizeofSockaddrNetlink {
		return 0, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}
	sockSetFamily(buf, uint16(AF_NETLINK))
	abiPut16(buf, sockNlOffPad, sa.Pad)
	abiPut32(buf, sockNlOffPid, sa.Pid)
	abiPut32(buf, sockNlOffGroups, sa.Groups)
	return _Socklen(SizeofSockaddrNetlink), nil
}

func anyToSockaddr(rsa []byte) (rsockaddr Sockaddr, rerr error) {
	switch sockFamily(rsa) {
	case 0x10:
		sa := &SockaddrNetlink{}
		sa.Family = sockFamily(rsa)
		sa.Pad = abiGet16(rsa, sockNlOffPad)
		sa.Pid = abiGet32(rsa, sockNlOffPid)
		sa.Groups = abiGet32(rsa, sockNlOffGroups)
		return sa, nil
	case 0x11:
		sa := &SockaddrLinklayer{}
		*sa = newSockaddrLinklayer()
		sa.Protocol = abiGet16(rsa, sockLlOffProtocol)
		sa.Ifindex = int32(abiGet32(rsa, sockLlOffIfindex))
		sa.Hatype = abiGet16(rsa, sockLlOffHatype)
		sa.Pkttype = abiGet8(rsa, sockLlOffPkttype)
		sa.Halen = abiGet8(rsa, sockLlOffHalen)
		copy(sa.Addr, abiWindow(rsa, sockLlOffAddr, sockLlAddrLen))
		return sa, nil
	case 0x1:
		sa := &SockaddrUnix{}
		path := sockUnixPath(rsa)
		if moxierun.BytesEqual(path, nil) {
			return nil, func() error {
				__moxie_iface := EINVAL
				return &__moxie_iface
			}()
		}
		if path[0] == 0 {

			path[0] = '@'
		}
		var n int32 = 0
		for n < int32(int32(len(path))) && path[n] != 0 {
			n++
		}
		sa.Name = moxierun.Reslice(path, int32(0), int32(n))
		return sa, nil
	case 0x2:
		sa := &SockaddrInet4{}
		*sa = newSockaddrInet4()
		sa.Port = sockPort(rsa)
		copy(sa.Addr, sockIPv4Addr(rsa))
		return sa, nil
	case 0xa:
		sa := &SockaddrInet6{}
		*sa = newSockaddrInet6()
		sa.Port = sockPort(rsa)
		sa.ZoneId = abiGet32(rsa, sockIn6OffScope)
		copy(sa.Addr, sockIPv6Addr(rsa))
		return sa, nil
	}
	return nil, func() error {
		__moxie_iface := EAFNOSUPPORT
		return &__moxie_iface
	}()
}

func Accept(fd int32) (nfd int32, sa Sockaddr, err error) {
	return Accept4(fd, 0)
}

func Accept4(fd int32, flags int32) (nfd int32, sa Sockaddr, err error) {
	rsa := sockaddrBuf()
	_ = rsa
	slen := _Socklen(SizeofSockaddrAny)
	_ = slen
	nfd, err = accept4(fd, rsa, &slen, flags)
	if err != nil {
		return nfd, sa, err
	}
	if int32(slen) > SizeofSockaddrAny {
		moxierun.Fatal(moxierun.Lit("sockaddr buffer too small"))
	}
	sa, err = anyToSockaddr(rsa)
	if err != nil {
		Close(nfd)
		nfd = 0
	}
	return nfd, sa, err
}

func Getsockname(fd int32) (sa Sockaddr, err error) {
	rsa := sockaddrBuf()
	_ = rsa
	slen := _Socklen(SizeofSockaddrAny)
	_ = slen
	if err = getsockname(fd, rsa, &slen); err != nil {
		return sa, err
	}
	return anyToSockaddr(rsa)
}

func GetsockoptIPv6MTUInfo(fd int32, level int32, opt int32) (riPv6MTUInfo *IPv6MTUInfo, rerr error) {
	var value IPv6MTUInfo
	_ = value
	vallen := _Socklen(SizeofIPv6MTUInfo)
	_ = vallen
	err := getsockopt(fd, level, opt, unsafe.Pointer(&value), &vallen)
	_ = err
	return &value, err
}

func GetsockoptUcred(fd int32, level int32, opt int32) (rucred *Ucred, rerr error) {
	var value Ucred
	_ = value
	vallen := _Socklen(SizeofUcred)
	_ = vallen
	err := getsockopt(fd, level, opt, unsafe.Pointer(&value), &vallen)
	_ = err
	return &value, err
}

func SetsockoptIPMreqn(fd int32, level int32, opt int32, mreq *IPMreqn) (err error) {
	return setsockopt(fd, level, opt, unsafe.Pointer(mreq), unsafe.Sizeof(*mreq))
}

func recvmsgRaw(fd int32, p []byte, oob []byte, flags int32, rsa []byte) (n int32, oobn int32, recvflags int32, err error) {
	var msg Msghdr
	_ = msg
	msg.Name = (*byte)(abiBufferOf(rsa))
	msg.Namelen = uint32(SizeofSockaddrAny)
	var iov Iovec
	_ = iov
	if int32(len(p)) > 0 {
		iov.Base = &p[0]
		iov.SetLen(int32(len(p)))
	}
	var dummy byte
	_ = dummy
	if int32(len(oob)) > 0 {
		if int32(len(p)) == 0 {
			var sockType int32
			_ = sockType
			sockType, err = GetsockoptInt(fd, SOL_SOCKET, SO_TYPE)
			if err != nil {
				return n, oobn, recvflags, err
			}

			if sockType != SOCK_DGRAM {
				iov.Base = &dummy
				iov.SetLen(1)
			}
		}
		msg.Control = &oob[0]
		msg.SetControllen(int32(len(oob)))
	}
	msg.Iov = &iov
	msg.Iovlen = 1
	if n, err = recvmsg(fd, &msg, flags); err != nil {
		return n, oobn, recvflags, err
	}
	oobn = int32(msg.Controllen)
	recvflags = int32(msg.Flags)
	return n, oobn, recvflags, err
}

func sendmsgN(fd int32, p []byte, oob []byte, ptr unsafe.Pointer, salen _Socklen, flags int32) (n int32, err error) {
	var msg Msghdr
	_ = msg
	msg.Name = (*byte)(ptr)
	msg.Namelen = uint32(salen)
	var iov Iovec
	_ = iov
	if int32(len(p)) > 0 {
		iov.Base = &p[0]
		iov.SetLen(int32(len(p)))
	}
	var dummy byte
	_ = dummy
	if int32(len(oob)) > 0 {
		if int32(len(p)) == 0 {
			var sockType int32
			_ = sockType
			sockType, err = GetsockoptInt(fd, SOL_SOCKET, SO_TYPE)
			if err != nil {
				return 0, err
			}

			if sockType != SOCK_DGRAM {
				iov.Base = &dummy
				iov.SetLen(1)
			}
		}
		msg.Control = &oob[0]
		msg.SetControllen(int32(len(oob)))
	}
	msg.Iov = &iov
	msg.Iovlen = 1
	if n, err = sendmsg(fd, &msg, flags); err != nil {
		return 0, err
	}
	if int32(len(oob)) > 0 && int32(len(p)) == 0 {
		n = 0
	}
	return n, nil
}

func BindToDevice(fd int32, device []byte) (err error) {
	return SetsockoptString(fd, SOL_SOCKET, SO_BINDTODEVICE, []byte(device))
}

func ptracePeek(req int32, pid int32, addr uintptr, out []byte) (count int32, err error) {

	buf := make([]byte, 8)
	_ = buf
	var n int32 = 0
	_ = n
	pos := int32(0)
	_ = pos
	if addr%uintptr(sizeofPtr) != 0 {
		err = ptracePtr(req, pid, addr-addr%uintptr(sizeofPtr), unsafe.Pointer(&buf[0]))
		if err != nil {
			return 0, err
		}
		n += mxutil.CopyFrom(out, moxierun.Reslice(buf, int32(0), int32(len(buf))), int32(addr%uintptr(sizeofPtr)))
		pos = n
	}

	for int32(len(out))-pos > 0 {

		err = ptracePtr(req, pid, addr+uintptr(n), unsafe.Pointer(&buf[0]))
		if err != nil {
			return n, err
		}
		copied := mxutil.CopyAt(out, pos, moxierun.Reslice(buf, int32(0), int32(len(buf))))
		_ = copied
		n += copied
		pos += copied
	}
	return n, nil
}

func PtracePeekText(pid int32, addr uintptr, out []byte) (count int32, err error) {
	return ptracePeek(PTRACE_PEEKTEXT, pid, addr, out)
}

func PtracePeekData(pid int32, addr uintptr, out []byte) (count int32, err error) {
	return ptracePeek(PTRACE_PEEKDATA, pid, addr, out)
}

func ptracePoke(pokeReq int32, peekReq int32, pid int32, addr uintptr, data []byte) (count int32, err error) {
	var n int32 = 0
	_ = n
	if addr%uintptr(sizeofPtr) != 0 {
		buf := make([]byte, 8)
		_ = buf
		err = ptracePtr(peekReq, pid, addr-addr%uintptr(sizeofPtr), unsafe.Pointer(&buf[0]))
		if err != nil {
			return 0, err
		}
		n += mxutil.CopyAt(buf, int32(addr%uintptr(sizeofPtr)), data)
		word := *((*uintptr)(unsafe.Pointer(&buf[0])))
		_ = word
		err = ptrace(pokeReq, pid, addr-addr%uintptr(sizeofPtr), word)
		if err != nil {
			return 0, err
		}
		data = moxierun.Reslice(data, int32(n), int32(len(data)))
	}
	var pos int32 = 0
	_ = pos
	for int32(len(data))-pos > int32(sizeofPtr) {
		word := *((*uintptr)(unsafe.Pointer(&data[pos])))
		_ = word
		err = ptrace(pokeReq, pid, addr+uintptr(n), word)
		if err != nil {
			return n, err
		}
		n += int32(sizeofPtr)
		pos += int32(sizeofPtr)
	}

	if int32(len(data))-pos > 0 {
		buf := make([]byte, 8)
		_ = buf
		err = ptracePtr(peekReq, pid, addr+uintptr(n), unsafe.Pointer(&buf[0]))
		if err != nil {
			return n, err
		}
		mxutil.CopyAt(buf, 0, data)
		word := *((*uintptr)(unsafe.Pointer(&buf[0])))
		_ = word
		err = ptrace(pokeReq, pid, addr+uintptr(n), word)
		if err != nil {
			return n, err
		}
		n += int32(len(data))
	}
	return n, nil
}

func PtracePokeText(pid int32, addr uintptr, data []byte) (count int32, err error) {
	return ptracePoke(PTRACE_POKETEXT, PTRACE_PEEKTEXT, pid, addr, data)
}

func PtracePokeData(pid int32, addr uintptr, data []byte) (count int32, err error) {
	return ptracePoke(PTRACE_POKEDATA, PTRACE_PEEKDATA, pid, addr, data)
}

var _NT_PRSTATUS int32 = 1

func PtraceSetOptions(pid int32, options int32) (err error) {
	return ptrace(PTRACE_SETOPTIONS, pid, 0, uintptr(options))
}

func PtraceGetEventMsg(pid int32) (msg uint32, err error) {
	var data _C_long
	_ = data
	err = ptracePtr(PTRACE_GETEVENTMSG, pid, 0, unsafe.Pointer(&data))
	msg = uint32(data)
	return msg, err
}

func PtraceCont(pid int32, signal int32) (err error) {
	return ptrace(PTRACE_CONT, pid, 0, uintptr(signal))
}

func PtraceSyscall(pid int32, signal int32) (err error) {
	return ptrace(PTRACE_SYSCALL, pid, 0, uintptr(signal))
}

func PtraceSingleStep(pid int32) (err error) {
	return ptrace(PTRACE_SINGLESTEP, pid, 0, 0)
}

func PtraceAttach(pid int32) (err error) {
	return ptrace(PTRACE_ATTACH, pid, 0, 0)
}

func PtraceDetach(pid int32) (err error) {
	return ptrace(PTRACE_DETACH, pid, 0, 0)
}

func Reboot(cmd int32) (err error) {
	return reboot(LINUX_REBOOT_MAGIC1, LINUX_REBOOT_MAGIC2, cmd, moxierun.Lit(""))
}

func ReadDirent(fd int32, buf []byte) (n int32, err error) {
	return Getdents(fd, buf)
}

func direntIno(buf []byte) (rn uint64, rok bool) {
	return readInt(buf, DirentInoOff, 8)
}

func direntReclen(buf []byte) (rn uint64, rok bool) {
	return readInt(buf, DirentReclenOff, 2)
}

func direntNamlen(buf []byte) (rn uint64, rok bool) {
	reclen, ok := direntReclen(buf)
	_ = reclen
	_ = ok
	if !ok {
		return 0, false
	}
	return reclen - uint64(DirentNameOff), true
}

func Mount(source []byte, target []byte, fstype []byte, flags uintptr, data []byte) (err error) {

	if int32(len(data)) == 0 {
		return mount([]byte(source), []byte(target), []byte(fstype), flags, nil)
	}
	datapb, err := ByteSliceFromString([]byte(data))
	_ = datapb
	_ = err
	if err != nil {
		return err
	}
	return mount([]byte(source), []byte(target), []byte(fstype), flags, unsafe.SliceData(datapb))
}

func Getpgrp() (pid int32) {
	pid, _ = Getpgid(0)
	return
}

func runtime_doAllThreadsSyscall(trap uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, a6 uintptr) (r1 uintptr, r2 uintptr, err uintptr) {
	r1, r2, errno := RawSyscall6(trap, a1, a2, a3, a4, a5, a6)
	_ = r1
	_ = r2
	_ = errno
	err = uintptr(errno)
	return r1, r2, err
}

func AllThreadsSyscall(trap uintptr, a1 uintptr, a2 uintptr, a3 uintptr) (r1 uintptr, r2 uintptr, err Errno) {
	r1, r2, errno := runtime_doAllThreadsSyscall(trap, a1, a2, a3, 0, 0, 0)
	_ = r1
	_ = r2
	_ = errno
	return r1, r2, Errno(errno)
}

func AllThreadsSyscall6(trap uintptr, a1 uintptr, a2 uintptr, a3 uintptr, a4 uintptr, a5 uintptr, a6 uintptr) (r1 uintptr, r2 uintptr, err Errno) {
	r1, r2, errno := runtime_doAllThreadsSyscall(trap, a1, a2, a3, a4, a5, a6)
	_ = r1
	_ = r2
	_ = errno
	return r1, r2, Errno(errno)
}

var minus1 = ^uintptr(0)

func Setegid(egid int32) (err error) {
	if _, _, e1 := AllThreadsSyscall(SYS_SETRESGID, minus1, uintptr(egid), minus1); e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Seteuid(euid int32) (err error) {
	if _, _, e1 := AllThreadsSyscall(SYS_SETRESUID, minus1, uintptr(euid), minus1); e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Setgid(gid int32) (err error) {
	if _, _, e1 := AllThreadsSyscall(SYS_SETGID, uintptr(gid), 0, 0); e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Setregid(rgid int32, egid int32) (err error) {
	if _, _, e1 := AllThreadsSyscall(SYS_SETREGID, uintptr(rgid), uintptr(egid), 0); e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Setresgid(rgid int32, egid int32, sgid int32) (err error) {
	if _, _, e1 := AllThreadsSyscall(SYS_SETRESGID, uintptr(rgid), uintptr(egid), uintptr(sgid)); e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Setresuid(ruid int32, euid int32, suid int32) (err error) {
	if _, _, e1 := AllThreadsSyscall(SYS_SETRESUID, uintptr(ruid), uintptr(euid), uintptr(suid)); e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Setreuid(ruid int32, euid int32) (err error) {
	if _, _, e1 := AllThreadsSyscall(SYS_SETREUID, uintptr(ruid), uintptr(euid), 0); e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

func Setuid(uid int32) (err error) {
	if _, _, e1 := AllThreadsSyscall(SYS_SETUID, uintptr(uid), 0, 0); e1 != 0 {
		err = errnoErr(e1)
	}
	return
}

type mapperState struct {
	mapper mmapper
	done   bool
}

var mapperHolder *mapperState

func init() {
	errnoText = _errors()
	signalText = _signals()
	envsHolder = &envStore{}
	rlimitHolder = &rlimitState{}
	mapperHolder = &mapperState{}
}

func (ms *mapperState) get() (rmapper *mmapper) {
	if ms == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*mapperState).get called on nil"))
	}
	if !ms.done {
		ms.done = true
		ms.mapper = mmapper{active: map[*byte][]byte{}, mmap: mmap, munmap: munmap}
	}
	return &ms.mapper
}

func _getMapper() (rmmapper *mmapper) { return mapperHolder.get() }

func Mmap(fd int32, offset int64, length int32, prot int32, flags int32) (data []byte, err error) {
	return func() ([]byte, error) {
		__moxie_recv := _getMapper()
		_ = __moxie_recv
		return __moxie_recv.Mmap(fd, offset, length, prot, flags)
	}()
}

func Munmap(b []byte) (err error) {
	return func() error {
		__moxie_recv := _getMapper()
		_ = __moxie_recv
		return __moxie_recv.Munmap(b)
	}()
}

func Getrlimit(resource int32, rlim *Rlimit) (err error) {

	return prlimit1(0, resource, nil, rlim)
}

func setrlimit(resource int32, rlim *Rlimit) (err error) {
	return prlimit1(0, resource, rlim, nil)
}

func prlimit(pid int32, resource int32, newlimit *Rlimit, old *Rlimit) (err error) {
	err = prlimit1(pid, resource, newlimit, old)
	if err == nil && newlimit != nil && resource == RLIMIT_NOFILE && (pid == 0 || pid == Getpid()) {
		rlimitHolder.clear()
	}
	return err
}

func CloseOnExec(fd int32) { fcntl(fd, F_SETFD, FD_CLOEXEC) }

func SetNonblock(fd int32, nonblocking bool) (err error) {
	flag, err := fcntl(fd, F_GETFL, 0)
	_ = flag
	_ = err
	if err != nil {
		return err
	}
	if (flag&O_NONBLOCK != 0) == nonblocking {
		return nil
	}
	if nonblocking {
		flag |= O_NONBLOCK
	} else {
		flag &^= O_NONBLOCK
	}
	_, err = fcntl(fd, F_SETFL, flag)
	return err
}

//mxtogo:generated stringer
func (v SysProcAttr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v capHeader) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SockaddrLinklayer) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SockaddrNetlink) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v mapperState) String() string {
	return string(moxierun.Render(v))
}
