package syscall

import (
	errorspkg "moxieout/errors"
	"moxieout/internal/asan"
	"moxieout/internal/bytealg"
	"moxieout/internal/itoa"
	"moxieout/internal/msan"
	"moxieout/internal/oserror"
	"moxieout/internal/race"
	"moxieout/moxierun"
	"unsafe"
)

var Stdin int32 = 0

var Stdout int32 = 1

var Stderr int32 = 2

func ErrEAGAIN() (rerr error) {
	return func() error {
		__moxie_iface := EAGAIN
		return &__moxie_iface
	}()
}

func ErrEINVAL() (rerr error) {
	return func() error {
		__moxie_iface := EINVAL
		return &__moxie_iface
	}()
}

func ErrENOENT() (rerr error) {
	return func() error {
		__moxie_iface := ENOENT
		return &__moxie_iface
	}()
}

func clen(n []byte) (rn int32) {
	if i := bytealg.IndexByte(n, 0); i != -1 {
		return i
	}
	return int32(len(n))
}

type mmapper struct {
	active map[*byte][]byte
	mmap   func(addr uintptr, length uintptr, prot int32, flags int32, fd int32, offset int64) (uintptr, error)
	munmap func(addr uintptr, length uintptr) error
}

func (m *mmapper) Mmap(fd int32, offset int64, length int32, prot int32, flags int32) (data []byte, err error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*mmapper).Mmap called on nil"))
	}
	if length <= 0 {
		return nil, func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}

	addr, errno := m.mmap(0, uintptr(length), prot, flags, fd, offset)
	_ = addr
	_ = errno
	if errno != nil {
		return nil, errno
	}

	b := unsafe.Slice((*byte)(unsafe.Pointer(addr)), length)
	_ = b

	p := &b[int32(cap(b))-1]
	_ = p
	m.active[p] = b
	return []byte(b), nil
}

func (m *mmapper) Munmap(data []byte) (err error) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*mmapper).Munmap called on nil"))
	}
	if int32(len(data)) == 0 || int32(len(data)) != int32(cap(data)) {
		return func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}

	p := &data[int32(cap(data))-1]
	_ = p
	b := m.active[p]
	_ = b
	if moxierun.BytesEqual(b, nil) || &b[0] != &data[0] {
		return func() error {
			__moxie_iface := EINVAL
			return &__moxie_iface
		}()
	}

	if errno := m.munmap(uintptr(unsafe.Pointer(&b[0])), uintptr(int32(len(b)))); errno != nil {
		return errno
	}
	delete(m.active, p)
	return nil
}

type Errno uintptr

func (e Errno) Error() (rs string) {
	if 0 <= int32(e) && int32(e) < int32(len(errnoText)) {
		s := []byte(errnoText[e])
		_ = s
		if int32(len(s)) != 0 {
			return string(s)
		}
	}
	return string(moxierun.Concat(moxierun.Lit("errno "), []byte(itoa.Itoa(int32(e)))))
}

func (e Errno) String() (rs string) { return string(e.Error()) }

func (e Errno) Is(target error) (rok bool) {
	switch target {
	case oserror.ErrPermission:
		return e == EACCES || e == EPERM
	case oserror.ErrExist:
		return e == EEXIST || e == ENOTEMPTY
	case oserror.ErrNotExist:
		return e == ENOENT
	case errorspkg.ErrUnsupported:
		return e == ENOSYS || e == ENOTSUP || e == EOPNOTSUPP
	}
	return false
}

func (e Errno) Temporary() (rok bool) {
	return e == EINTR || e == EMFILE || e == ENFILE || e.Timeout()
}

func (e Errno) Timeout() (rok bool) {
	return e == EAGAIN || e == EWOULDBLOCK || e == ETIMEDOUT
}

func errnoErr(e Errno) (rerr error) {
	switch e {
	case 0:
		return nil
	case EAGAIN:
		return ErrEAGAIN()
	case EINVAL:
		return ErrEINVAL()
	case ENOENT:
		return ErrENOENT()
	}
	return func() error {
		__moxie_iface := e
		return &__moxie_iface
	}()
}

type Signal int32

func (s Signal) Signal() {
}

func (s Signal) String() (rs string) {
	if 0 <= s && int32(s) < int32(len(signalText)) {
		str := []byte(signalText[s])
		_ = str
		if int32(len(str)) != 0 {
			return string(str)
		}
	}
	return string(moxierun.Concat(moxierun.Lit("signal "), []byte(itoa.Itoa(int32(s)))))
}

func Read(fd int32, p []byte) (n int32, err error) {
	n, err = read(fd, p)
	if race.Enabled {
		if n > 0 {
			race.WriteRange(unsafe.Pointer(&p[0]), n)
		}
		if err == nil {
			race.Acquire(unsafe.Pointer(&ioSync))
		}
	}
	if msan.Enabled && n > 0 {
		msan.Write(unsafe.Pointer(&p[0]), uintptr(n))
	}
	if asan.Enabled && n > 0 {
		asan.Write(unsafe.Pointer(&p[0]), uintptr(n))
	}
	return n, err
}

func Write(fd int32, p []byte) (n int32, err error) {
	if race.Enabled {
		race.ReleaseMerge(unsafe.Pointer(&ioSync))
	}
	if faketime && (fd == 1 || fd == 2) {
		n = faketimeWrite(fd, p)
		if n < 0 {
			n, err = 0, errnoErr(Errno(-n))
		}
	} else {
		n, err = write(fd, p)
	}
	if race.Enabled && n > 0 {
		race.ReadRange(unsafe.Pointer(&p[0]), n)
	}
	if msan.Enabled && n > 0 {
		msan.Read(unsafe.Pointer(&p[0]), uintptr(n))
	}
	if asan.Enabled && n > 0 {
		asan.Read(unsafe.Pointer(&p[0]), uintptr(n))
	}
	return n, err
}

func Pread(fd int32, p []byte, offset int64) (n int32, err error) {
	n, err = pread(fd, p, offset)
	if race.Enabled {
		if n > 0 {
			race.WriteRange(unsafe.Pointer(&p[0]), n)
		}
		if err == nil {
			race.Acquire(unsafe.Pointer(&ioSync))
		}
	}
	if msan.Enabled && n > 0 {
		msan.Write(unsafe.Pointer(&p[0]), uintptr(n))
	}
	if asan.Enabled && n > 0 {
		asan.Write(unsafe.Pointer(&p[0]), uintptr(n))
	}
	return n, err
}

func Pwrite(fd int32, p []byte, offset int64) (n int32, err error) {
	if race.Enabled {
		race.ReleaseMerge(unsafe.Pointer(&ioSync))
	}
	n, err = pwrite(fd, p, offset)
	if race.Enabled && n > 0 {
		race.ReadRange(unsafe.Pointer(&p[0]), n)
	}
	if msan.Enabled && n > 0 {
		msan.Read(unsafe.Pointer(&p[0]), uintptr(n))
	}
	if asan.Enabled && n > 0 {
		asan.Read(unsafe.Pointer(&p[0]), uintptr(n))
	}
	return n, err
}

var SocketDisableIPv6 bool

type Sockaddr interface {
	sockaddr(buf []byte) (slen _Socklen, err error)
}

var inet4AddrLen int32 = 4

var inet6AddrLen int32 = 16

var linkAddrLen int32 = 8

type SockaddrInet4 struct {
	Port int32
	Addr []byte
}

type SockaddrInet6 struct {
	Port   int32
	ZoneId uint32
	Addr   []byte
}

func newSockaddrInet4() (sa SockaddrInet4) {
	sa.Addr = make([]byte, inet4AddrLen)
	return sa
}

func newSockaddrInet6() (sa SockaddrInet6) {
	sa.Addr = make([]byte, inet6AddrLen)
	return sa
}

func NewSockaddrInet4(port int32, addr []byte) (sa SockaddrInet4) {
	sa = newSockaddrInet4()
	sa.Port = port
	copy(sa.Addr, addr)
	return sa
}

func NewSockaddrInet6(port int32, zoneId uint32, addr []byte) (sa SockaddrInet6) {
	sa = newSockaddrInet6()
	sa.Port = port
	sa.ZoneId = zoneId
	copy(sa.Addr, addr)
	return sa
}

type SockaddrUnix struct {
	Name []byte
}

func sockaddrBuf() (b []byte) { return make([]byte, SizeofSockaddrAny) }

func Bind(fd int32, sa Sockaddr) (err error) {
	buf := sockaddrBuf()
	_ = buf
	n, err := sa.sockaddr(buf)
	_ = n
	_ = err
	if err != nil {
		return err
	}
	return bind(fd, abiBufferOf(buf), n)
}

func Connect(fd int32, sa Sockaddr) (err error) {
	buf := sockaddrBuf()
	_ = buf
	n, err := sa.sockaddr(buf)
	_ = n
	_ = err
	if err != nil {
		return err
	}
	return connect(fd, abiBufferOf(buf), n)
}

func Getpeername(fd int32) (sa Sockaddr, err error) {
	rsa := sockaddrBuf()
	_ = rsa
	slen := _Socklen(SizeofSockaddrAny)
	_ = slen
	if err = getpeername(fd, rsa, &slen); err != nil {
		return sa, err
	}
	return anyToSockaddr(rsa)
}

func GetsockoptInt(fd int32, level int32, opt int32) (value int32, err error) {
	var n int32
	_ = n
	vallen := _Socklen(4)
	_ = vallen
	err = getsockopt(fd, level, opt, unsafe.Pointer(&n), &vallen)
	return int32(n), err
}

func Recvfrom(fd int32, p []byte, flags int32) (n int32, from Sockaddr, err error) {
	rsa := sockaddrBuf()
	_ = rsa
	slen := _Socklen(SizeofSockaddrAny)
	_ = slen
	if n, err = recvfrom(fd, p, flags, rsa, &slen); err != nil {
		return n, from, err
	}
	if int32(sockFamily(rsa)) != AF_UNSPEC {
		from, err = anyToSockaddr(rsa)
	}
	return n, from, err
}

func recvfromInet4(fd int32, p []byte, flags int32, from *SockaddrInet4) (n int32, err error) {
	rsa := sockaddrBuf()
	_ = rsa
	socklen := _Socklen(SizeofSockaddrAny)
	_ = socklen
	if n, err = recvfrom(fd, p, flags, rsa, &socklen); err != nil {
		return n, err
	}
	from.Port = sockPort(rsa)
	copy(from.Addr, sockIPv4Addr(rsa))
	return n, err
}

func recvfromInet6(fd int32, p []byte, flags int32, from *SockaddrInet6) (n int32, err error) {
	rsa := sockaddrBuf()
	_ = rsa
	socklen := _Socklen(SizeofSockaddrAny)
	_ = socklen
	if n, err = recvfrom(fd, p, flags, rsa, &socklen); err != nil {
		return n, err
	}
	from.Port = sockPort(rsa)
	from.ZoneId = abiGet32(rsa, sockIn6OffScope)
	copy(from.Addr, sockIPv6Addr(rsa))
	return n, err
}

func recvmsgInet4(fd int32, p []byte, oob []byte, flags int32, from *SockaddrInet4) (n int32, oobn int32, recvflags int32, err error) {
	rsa := sockaddrBuf()
	_ = rsa
	n, oobn, recvflags, err = recvmsgRaw(fd, p, oob, flags, rsa)
	if err != nil {
		return n, oobn, recvflags, err
	}
	from.Port = sockPort(rsa)
	copy(from.Addr, sockIPv4Addr(rsa))
	return n, oobn, recvflags, err
}

func recvmsgInet6(fd int32, p []byte, oob []byte, flags int32, from *SockaddrInet6) (n int32, oobn int32, recvflags int32, err error) {
	rsa := sockaddrBuf()
	_ = rsa
	n, oobn, recvflags, err = recvmsgRaw(fd, p, oob, flags, rsa)
	if err != nil {
		return n, oobn, recvflags, err
	}
	from.Port = sockPort(rsa)
	from.ZoneId = abiGet32(rsa, sockIn6OffScope)
	copy(from.Addr, sockIPv6Addr(rsa))
	return n, oobn, recvflags, err
}

func Recvmsg(fd int32, p []byte, oob []byte, flags int32) (n int32, oobn int32, recvflags int32, from Sockaddr, err error) {
	rsa := sockaddrBuf()
	_ = rsa
	n, oobn, recvflags, err = recvmsgRaw(fd, p, oob, flags, rsa)

	if int32(sockFamily(rsa)) != AF_UNSPEC {
		from, err = anyToSockaddr(rsa)
	}
	return n, oobn, recvflags, from, err
}

func Sendmsg(fd int32, p []byte, oob []byte, to Sockaddr, flags int32) (err error) {
	_, err = SendmsgN(fd, p, oob, to, flags)
	return
}

func SendmsgN(fd int32, p []byte, oob []byte, to Sockaddr, flags int32) (n int32, err error) {
	var buf []byte
	_ = buf
	var salen _Socklen
	_ = salen
	if to != nil {
		buf = sockaddrBuf()
		salen, err = to.sockaddr(buf)
		if err != nil {
			return 0, err
		}
	}
	return sendmsgN(fd, p, oob, abiBufferOf(buf), salen, flags)
}

func sendmsgNInet4(fd int32, p []byte, oob []byte, to *SockaddrInet4, flags int32) (n int32, err error) {
	buf := sockaddrBuf()
	_ = buf
	salen, err := to.sockaddr(buf)
	_ = salen
	_ = err
	if err != nil {
		return 0, err
	}
	return sendmsgN(fd, p, oob, abiBufferOf(buf), salen, flags)
}

func sendmsgNInet6(fd int32, p []byte, oob []byte, to *SockaddrInet6, flags int32) (n int32, err error) {
	buf := sockaddrBuf()
	_ = buf
	salen, err := to.sockaddr(buf)
	_ = salen
	_ = err
	if err != nil {
		return 0, err
	}
	return sendmsgN(fd, p, oob, abiBufferOf(buf), salen, flags)
}

func sendtoInet4(fd int32, p []byte, flags int32, to *SockaddrInet4) (err error) {
	buf := sockaddrBuf()
	_ = buf
	n, err := to.sockaddr(buf)
	_ = n
	_ = err
	if err != nil {
		return err
	}
	return sendto(fd, p, flags, abiBufferOf(buf), n)
}

func sendtoInet6(fd int32, p []byte, flags int32, to *SockaddrInet6) (err error) {
	buf := sockaddrBuf()
	_ = buf
	n, err := to.sockaddr(buf)
	_ = n
	_ = err
	if err != nil {
		return err
	}
	return sendto(fd, p, flags, abiBufferOf(buf), n)
}

func Sendto(fd int32, p []byte, flags int32, to Sockaddr) (err error) {
	var buf []byte
	_ = buf
	var salen _Socklen
	_ = salen
	if to != nil {
		buf = sockaddrBuf()
		salen, err = to.sockaddr(buf)
		if err != nil {
			return err
		}
	}
	return sendto(fd, p, flags, abiBufferOf(buf), salen)
}

func SetsockoptByte(fd int32, level int32, opt int32, value byte) (err error) {
	return setsockopt(fd, level, opt, unsafe.Pointer(&value), 1)
}

func SetsockoptInt(fd int32, level int32, opt int32, value int32) (err error) {
	var n = int32(value)
	_ = n
	return setsockopt(fd, level, opt, unsafe.Pointer(&n), 4)
}

func SetsockoptInet4Addr(fd int32, level int32, opt int32, value []byte) (err error) {
	return setsockopt(fd, level, opt, unsafe.Pointer(&value[0]), 4)
}

func SetsockoptIPv6Mreq(fd int32, level int32, opt int32, mreq *IPv6Mreq) (err error) {
	return setsockopt(fd, level, opt, unsafe.Pointer(mreq), SizeofIPv6Mreq)
}

func SetsockoptLinger(fd int32, level int32, opt int32, l *Linger) (err error) {
	return setsockopt(fd, level, opt, unsafe.Pointer(l), SizeofLinger)
}

func SetsockoptString(fd int32, level int32, opt int32, s []byte) (err error) {
	var p unsafe.Pointer
	_ = p
	if int32(len(s)) > 0 {
		p = unsafe.Pointer(&[]byte(s)[0])
	}
	return setsockopt(fd, level, opt, p, uintptr(int32(len(s))))
}

func SetsockoptTimeval(fd int32, level int32, opt int32, tv *Timeval) (err error) {
	return setsockopt(fd, level, opt, unsafe.Pointer(tv), unsafe.Sizeof(*tv))
}

func Socket(domain int32, typ int32, proto int32) (fd int32, err error) {
	if domain == AF_INET6 && SocketDisableIPv6 {
		return -1, func() error {
			__moxie_iface := EAFNOSUPPORT
			return &__moxie_iface
		}()
	}
	fd, err = socket(domain, typ, proto)
	return fd, err
}

func Socketpair(domain int32, typ int32, proto int32) (fd []int32, err error) {
	fd = make([]int32, 2)
	err = socketpair(domain, typ, proto, &fd[0])
	return fd, err
}

func Sendfile(outfd int32, infd int32, offset *int64, count int32) (written int32, err error) {
	if race.Enabled {
		race.ReleaseMerge(unsafe.Pointer(&ioSync))
	}
	return sendfile(outfd, infd, offset, count)
}

var ioSync int64

//mxtogo:generated stringer
func (v mmapper) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SockaddrInet4) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SockaddrInet6) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v SockaddrUnix) String() string {
	return string(moxierun.Render(v))
}
