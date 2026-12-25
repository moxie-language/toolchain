package syscall

import "moxieout/moxierun"

var AF_INET int32 = 0x2

var AF_INET6 int32 = 0xa

var AF_NETLINK int32 = 0x10

var AF_PACKET int32 = 0x11

var AF_UNIX int32 = 0x1

var AF_UNSPEC int32 = 0x0

var DT_BLK int32 = 0x6

var DT_CHR int32 = 0x2

var DT_DIR int32 = 0x4

var DT_FIFO int32 = 0x1

var DT_LNK int32 = 0xa

var DT_REG int32 = 0x8

var DT_SOCK int32 = 0xc

var EPOLLERR int32 = 0x8

var EPOLLHUP int32 = 0x10

var EPOLLIN int32 = 0x1

var EPOLLOUT int32 = 0x4

var EPOLL_CLOEXEC int32 = 0x80000

var EPOLL_CTL_ADD int32 = 0x1

var EPOLL_CTL_DEL int32 = 0x2

var EPOLL_CTL_MOD int32 = 0x3

var FD_CLOEXEC int32 = 0x1

var F_DUPFD int32 = 0x0

var F_DUPFD_CLOEXEC int32 = 0x406

var F_GETFD int32 = 0x1

var F_GETFL int32 = 0x3

var F_GETLK int32 = 0x5

var F_GETOWN int32 = 0x9

var F_RDLCK int32 = 0x0

var F_SETFD int32 = 0x2

var F_SETFL int32 = 0x4

var F_SETLK int32 = 0x6

var F_SETLKW int32 = 0x7

var F_SETOWN int32 = 0x8

var F_SETPIPE_SZ int32 = 0x407

var F_UNLCK int32 = 0x2

var F_WRLCK int32 = 0x1

var IFF_BROADCAST int32 = 0x2

var IFF_LOOPBACK int32 = 0x8

var IFF_MULTICAST int32 = 0x1000

var IFF_POINTOPOINT int32 = 0x10

var IFF_PROMISC int32 = 0x100

var IFF_RUNNING int32 = 0x40

var IFF_UP int32 = 0x1

var IFNAMSIZ int32 = 0x10

var IPPROTO_IP int32 = 0x0

var IPPROTO_IPV6 int32 = 0x29

var IPPROTO_TCP int32 = 0x6

var IPPROTO_UDP int32 = 0x11

var IPV6_JOIN_GROUP int32 = 0x14

var IPV6_MULTICAST_IF int32 = 0x11

var IPV6_MULTICAST_LOOP int32 = 0x13

var IPV6_V6ONLY int32 = 0x1a

var IP_ADD_MEMBERSHIP int32 = 0x23

var IP_MULTICAST_IF int32 = 0x20

var IP_MULTICAST_LOOP int32 = 0x22

var LINUX_REBOOT_MAGIC1 uint32 = 0xfee1dead

var LINUX_REBOOT_MAGIC2 uint32 = 0x28121969

var MAP_ANON int32 = 0x20

var MAP_ANONYMOUS int32 = 0x20

var MAP_FILE int32 = 0x0

var MAP_PRIVATE int32 = 0x2

var MAP_SHARED int32 = 0x1

var MSG_CMSG_CLOEXEC int32 = 0x40000000

var MSG_DONTWAIT int32 = 0x40

var MS_PRIVATE int32 = 0x40000

var MS_REC int32 = 0x4000

var NETLINK_ROUTE int32 = 0x0

var NLMSG_ALIGNTO int32 = 0x4

var NLMSG_DONE uint16 = 0x3

var NLMSG_ERROR uint16 = 0x2

var NLMSG_HDRLEN int32 = 0x10

var NLM_F_DUMP uint16 = 0x300

var NLM_F_REQUEST uint16 = 0x1

var O_APPEND int32 = 0x400

var O_CLOEXEC int32 = 0x80000

var O_CREAT int32 = 0x40

var O_DIRECTORY int32 = 0x10000

var O_EXCL int32 = 0x80

var O_LARGEFILE int32 = 0x0

var O_NONBLOCK int32 = 0x800

var O_RDONLY int32 = 0x0

var O_RDWR int32 = 0x2

var O_SYNC int32 = 0x101000

var O_TRUNC int32 = 0x200

var O_WRONLY int32 = 0x1

var PROT_EXEC int32 = 0x4

var PROT_NONE int32 = 0x0

var PROT_READ int32 = 0x1

var PROT_WRITE int32 = 0x2

var PR_SET_KEEPCAPS int32 = 0x8

var PR_SET_PDEATHSIG int32 = 0x1

var PTRACE_ATTACH int32 = 0x10

var PTRACE_CONT int32 = 0x7

var PTRACE_DETACH int32 = 0x11

var PTRACE_GETEVENTMSG int32 = 0x4201

var PTRACE_GETREGSET int32 = 0x4204

var PTRACE_PEEKDATA int32 = 0x2

var PTRACE_PEEKTEXT int32 = 0x1

var PTRACE_POKEDATA int32 = 0x5

var PTRACE_POKETEXT int32 = 0x4

var PTRACE_SETOPTIONS int32 = 0x4200

var PTRACE_SETREGSET int32 = 0x4205

var PTRACE_SINGLESTEP int32 = 0x9

var PTRACE_SYSCALL int32 = 0x18

var PTRACE_TRACEME int32 = 0x0

var RLIMIT_NOFILE int32 = 0x7

var RTA_ALIGNTO int32 = 0x4

var RTM_DELADDR int32 = 0x15

var RTM_DELLINK int32 = 0x11

var RTM_DELROUTE int32 = 0x19

var RTM_GETADDR int32 = 0x16

var RTM_GETLINK int32 = 0x12

var RTM_NEWADDR int32 = 0x14

var RTM_NEWLINK int32 = 0x10

var RTM_NEWROUTE int32 = 0x18

var SCM_CREDENTIALS int32 = 0x2

var SCM_RIGHTS int32 = 0x1

var SHUT_RD int32 = 0x0

var SHUT_WR int32 = 0x1

var SIOCGIFFLAGS int32 = 0x8913

var SIOCSIFFLAGS int32 = 0x8914

var SOCK_CLOEXEC int32 = 0x80000

var SOCK_DGRAM int32 = 0x2

var SOCK_NONBLOCK int32 = 0x800

var SOCK_RAW int32 = 0x3

var SOCK_SEQPACKET int32 = 0x5

var SOCK_STREAM int32 = 0x1

var SOL_SOCKET int32 = 0x1

var SOMAXCONN int32 = 0x80

var SO_ATTACH_FILTER int32 = 0x1a

var SO_BINDTODEVICE int32 = 0x19

var SO_BROADCAST int32 = 0x6

var SO_DETACH_FILTER int32 = 0x1b

var SO_ERROR int32 = 0x4

var SO_KEEPALIVE int32 = 0x9

var SO_LINGER int32 = 0xd

var SO_PASSCRED int32 = 0x10

var SO_PROTOCOL int32 = 0x26

var SO_RCVBUF int32 = 0x8

var SO_RCVTIMEO int32 = 0x14

var SO_REUSEADDR int32 = 0x2

var SO_SNDBUF int32 = 0x7

var SO_TYPE int32 = 0x3

var S_IEXEC int32 = 0x40

var S_IFBLK int32 = 0x6000

var S_IFCHR int32 = 0x2000

var S_IFDIR int32 = 0x4000

var S_IFIFO uint32 = 0x1000

var S_IFLNK int32 = 0xa000

var S_IFMT uint32 = 0xf000

var S_IFREG int32 = 0x8000

var S_IFSOCK int32 = 0xc000

var S_IREAD int32 = 0x100

var S_IRGRP int32 = 0x20

var S_IROTH int32 = 0x4

var S_IRUSR int32 = 0x100

var S_IRWXG int32 = 0x38

var S_IRWXO int32 = 0x7

var S_IRWXU int32 = 0x1c0

var S_ISGID uint32 = 0x400

var S_ISUID uint32 = 0x800

var S_ISVTX uint32 = 0x200

var S_IWGRP int32 = 0x10

var S_IWOTH int32 = 0x2

var S_IWRITE int32 = 0x80

var S_IWUSR int32 = 0x80

var S_IXGRP int32 = 0x8

var S_IXOTH int32 = 0x1

var S_IXUSR int32 = 0x40

var TCP_KEEPCNT int32 = 0x6

var TCP_KEEPIDLE int32 = 0x4

var TCP_KEEPINTVL int32 = 0x5

var TCP_NODELAY int32 = 0x1

var TIOCNOTTY int32 = 0x5422

var TIOCSCTTY int32 = 0x540e

var TIOCSPGRP int32 = 0x5410

var WCLONE uint32 = 0x80000000

var WEXITED int32 = 0x4

var E2BIG = Errno(0x7)

var EACCES = Errno(0xd)

var EADDRINUSE = Errno(0x62)

var EADDRNOTAVAIL = Errno(0x63)

var EADV = Errno(0x44)

var EAFNOSUPPORT = Errno(0x61)

var EAGAIN = Errno(0xb)

var EALREADY = Errno(0x72)

var EBADE = Errno(0x34)

var EBADF = Errno(0x9)

var EBADFD = Errno(0x4d)

var EBADMSG = Errno(0x4a)

var EBADR = Errno(0x35)

var EBADRQC = Errno(0x38)

var EBADSLT = Errno(0x39)

var EBFONT = Errno(0x3b)

var EBUSY = Errno(0x10)

var ECANCELED = Errno(0x7d)

var ECHILD = Errno(0xa)

var ECHRNG = Errno(0x2c)

var ECOMM = Errno(0x46)

var ECONNABORTED = Errno(0x67)

var ECONNREFUSED = Errno(0x6f)

var ECONNRESET = Errno(0x68)

var EDEADLK = Errno(0x23)

var EDEADLOCK = Errno(0x23)

var EDESTADDRREQ = Errno(0x59)

var EDOM = Errno(0x21)

var EDOTDOT = Errno(0x49)

var EDQUOT = Errno(0x7a)

var EEXIST = Errno(0x11)

var EFAULT = Errno(0xe)

var EFBIG = Errno(0x1b)

var EHOSTDOWN = Errno(0x70)

var EHOSTUNREACH = Errno(0x71)

var EIDRM = Errno(0x2b)

var EILSEQ = Errno(0x54)

var EINPROGRESS = Errno(0x73)

var EINTR = Errno(0x4)

var EINVAL = Errno(0x16)

var EIO = Errno(0x5)

var EISCONN = Errno(0x6a)

var EISDIR = Errno(0x15)

var EL2HLT = Errno(0x33)

var EL2NSYNC = Errno(0x2d)

var EL3HLT = Errno(0x2e)

var EL3RST = Errno(0x2f)

var ELIBACC = Errno(0x4f)

var ELIBBAD = Errno(0x50)

var ELIBEXEC = Errno(0x53)

var ELIBMAX = Errno(0x52)

var ELIBSCN = Errno(0x51)

var ELNRNG = Errno(0x30)

var ELOOP = Errno(0x28)

var EMFILE = Errno(0x18)

var EMLINK = Errno(0x1f)

var EMSGSIZE = Errno(0x5a)

var EMULTIHOP = Errno(0x48)

var ENAMETOOLONG = Errno(0x24)

var ENETDOWN = Errno(0x64)

var ENETRESET = Errno(0x66)

var ENETUNREACH = Errno(0x65)

var ENFILE = Errno(0x17)

var ENOANO = Errno(0x37)

var ENOBUFS = Errno(0x69)

var ENOCSI = Errno(0x32)

var ENODATA = Errno(0x3d)

var ENODEV = Errno(0x13)

var ENOENT = Errno(0x2)

var ENOEXEC = Errno(0x8)

var ENOLCK = Errno(0x25)

var ENOLINK = Errno(0x43)

var ENOMEDIUM = Errno(0x7b)

var ENOMEM = Errno(0xc)

var ENOMSG = Errno(0x2a)

var ENONET = Errno(0x40)

var ENOPKG = Errno(0x41)

var ENOPROTOOPT = Errno(0x5c)

var ENOSPC = Errno(0x1c)

var ENOSR = Errno(0x3f)

var ENOSTR = Errno(0x3c)

var ENOSYS = Errno(0x26)

var ENOTCONN = Errno(0x6b)

var ENOTDIR = Errno(0x14)

var ENOTEMPTY = Errno(0x27)

var ENOTSOCK = Errno(0x58)

var ENOTSUP = Errno(0x5f)

var ENOTTY = Errno(0x19)

var ENOTUNIQ = Errno(0x4c)

var ENXIO = Errno(0x6)

var EOPNOTSUPP = Errno(0x5f)

var EOVERFLOW = Errno(0x4b)

var EPERM = Errno(0x1)

var EPFNOSUPPORT = Errno(0x60)

var EPIPE = Errno(0x20)

var EPROTO = Errno(0x47)

var EPROTONOSUPPORT = Errno(0x5d)

var EPROTOTYPE = Errno(0x5b)

var ERANGE = Errno(0x22)

var EREMCHG = Errno(0x4e)

var EREMOTE = Errno(0x42)

var EROFS = Errno(0x1e)

var ESHUTDOWN = Errno(0x6c)

var ESOCKTNOSUPPORT = Errno(0x5e)

var ESPIPE = Errno(0x1d)

var ESRCH = Errno(0x3)

var ESRMNT = Errno(0x45)

var ESTALE = Errno(0x74)

var ETIME = Errno(0x3e)

var ETIMEDOUT = Errno(0x6e)

var ETOOMANYREFS = Errno(0x6d)

var EUNATCH = Errno(0x31)

var EUSERS = Errno(0x57)

var EWOULDBLOCK = Errno(0xb)

var EXDEV = Errno(0x12)

var EXFULL = Errno(0x36)

var SIGABRT = Signal(0x6)

var SIGBUS = Signal(0x7)

var SIGCHLD = Signal(0x11)

var SIGFPE = Signal(0x8)

var SIGILL = Signal(0x4)

var SIGINT = Signal(0x2)

var SIGKILL = Signal(0x9)

var SIGPIPE = Signal(0xd)

var SIGQUIT = Signal(0x3)

var SIGSEGV = Signal(0xb)

var SIGTERM = Signal(0xf)

var SIGTRAP = Signal(0x5)

var SIGTTOU = Signal(0x16)

var errnoText [][]byte

var signalText [][]byte

func _errors() (rstring [][]byte) {
	return [][]byte{1: moxierun.Lit("operation not permitted"), 2: moxierun.Lit("no such file or directory"), 3: moxierun.Lit("no such process"), 4: moxierun.Lit("interrupted system call"), 5: moxierun.Lit("input/output error"), 6: moxierun.Lit("no such device or address"), 7: moxierun.Lit("argument list too long"), 8: moxierun.Lit("exec format error"), 9: moxierun.Lit("bad file descriptor"), 10: moxierun.Lit("no child processes"), 11: moxierun.Lit("resource temporarily unavailable"), 12: moxierun.Lit("cannot allocate memory"), 13: moxierun.Lit("permission denied"), 14: moxierun.Lit("bad address"), 15: moxierun.Lit("block device required"), 16: moxierun.Lit("device or resource busy"), 17: moxierun.Lit("file exists"), 18: moxierun.Lit("invalid cross-device link"), 19: moxierun.Lit("no such device"), 20: moxierun.Lit("not a directory"), 21: moxierun.Lit("is a directory"), 22: moxierun.Lit("invalid argument"), 23: moxierun.Lit("too many open files in system"), 24: moxierun.Lit("too many open files"), 25: moxierun.Lit("inappropriate ioctl for device"), 26: moxierun.Lit("text file busy"), 27: moxierun.Lit("file too large"), 28: moxierun.Lit("no space left on device"), 29: moxierun.Lit("illegal seek"), 30: moxierun.Lit("read-only file system"), 31: moxierun.Lit("too many links"), 32: moxierun.Lit("broken pipe"), 33: moxierun.Lit("numerical argument out of domain"), 34: moxierun.Lit("numerical result out of range"), 35: moxierun.Lit("resource deadlock avoided"), 36: moxierun.Lit("file name too long"), 37: moxierun.Lit("no locks available"), 38: moxierun.Lit("function not implemented"), 39: moxierun.Lit("directory not empty"), 40: moxierun.Lit("too many levels of symbolic links"), 42: moxierun.Lit("no message of desired type"), 43: moxierun.Lit("identifier removed"), 44: moxierun.Lit("channel number out of range"), 45: moxierun.Lit("level 2 not synchronized"), 46: moxierun.Lit("level 3 halted"), 47: moxierun.Lit("level 3 reset"), 48: moxierun.Lit("link number out of range"), 49: moxierun.Lit("protocol driver not attached"), 50: moxierun.Lit("no CSI structure available"), 51: moxierun.Lit("level 2 halted"), 52: moxierun.Lit("invalid exchange"), 53: moxierun.Lit("invalid request descriptor"), 54: moxierun.Lit("exchange full"), 55: moxierun.Lit("no anode"), 56: moxierun.Lit("invalid request code"), 57: moxierun.Lit("invalid slot"), 59: moxierun.Lit("bad font file format"), 60: moxierun.Lit("device not a stream"), 61: moxierun.Lit("no data available"), 62: moxierun.Lit("timer expired"), 63: moxierun.Lit("out of streams resources"), 64: moxierun.Lit("machine is not on the network"), 65: moxierun.Lit("package not installed"), 66: moxierun.Lit("object is remote"), 67: moxierun.Lit("link has been severed"), 68: moxierun.Lit("advertise error"), 69: moxierun.Lit("srmount error"), 70: moxierun.Lit("communication error on send"), 71: moxierun.Lit("protocol error"), 72: moxierun.Lit("multihop attempted"), 73: moxierun.Lit("RFS specific error"), 74: moxierun.Lit("bad message"), 75: moxierun.Lit("value too large for defined data type"), 76: moxierun.Lit("name not unique on network"), 77: moxierun.Lit("file descriptor in bad state"), 78: moxierun.Lit("remote address changed"), 79: moxierun.Lit("can not access a needed shared library"), 80: moxierun.Lit("accessing a corrupted shared library"), 81: moxierun.Lit(".lib section in a.out corrupted"), 82: moxierun.Lit("attempting to link in too many shared libraries"), 83: moxierun.Lit("cannot exec a shared library directly"), 84: moxierun.Lit("invalid or incomplete multibyte or wide character"), 85: moxierun.Lit("interrupted system call should be restarted"), 86: moxierun.Lit("streams pipe error"), 87: moxierun.Lit("too many users"), 88: moxierun.Lit("socket operation on non-socket"), 89: moxierun.Lit("destination address required"), 90: moxierun.Lit("message too long"), 91: moxierun.Lit("protocol wrong type for socket"), 92: moxierun.Lit("protocol not available"), 93: moxierun.Lit("protocol not supported"), 94: moxierun.Lit("socket type not supported"), 95: moxierun.Lit("operation not supported"), 96: moxierun.Lit("protocol family not supported"), 97: moxierun.Lit("address family not supported by protocol"), 98: moxierun.Lit("address already in use"), 99: moxierun.Lit("cannot assign requested address"), 100: moxierun.Lit("network is down"), 101: moxierun.Lit("network is unreachable"), 102: moxierun.Lit("network dropped connection on reset"), 103: moxierun.Lit("software caused connection abort"), 104: moxierun.Lit("connection reset by peer"), 105: moxierun.Lit("no buffer space available"), 106: moxierun.Lit("transport endpoint is already connected"), 107: moxierun.Lit("transport endpoint is not connected"), 108: moxierun.Lit("cannot send after transport endpoint shutdown"), 109: moxierun.Lit("too many references: cannot splice"), 110: moxierun.Lit("connection timed out"), 111: moxierun.Lit("connection refused"), 112: moxierun.Lit("host is down"), 113: moxierun.Lit("no route to host"), 114: moxierun.Lit("operation already in progress"), 115: moxierun.Lit("operation now in progress"), 116: moxierun.Lit("stale file handle"), 117: moxierun.Lit("structure needs cleaning"), 118: moxierun.Lit("not a XENIX named type file"), 119: moxierun.Lit("no XENIX semaphores available"), 120: moxierun.Lit("is a named type file"), 121: moxierun.Lit("remote I/O error"), 122: moxierun.Lit("disk quota exceeded"), 123: moxierun.Lit("no medium found"), 124: moxierun.Lit("wrong medium type"), 125: moxierun.Lit("operation canceled"), 126: moxierun.Lit("required key not available"), 127: moxierun.Lit("key has expired"), 128: moxierun.Lit("key has been revoked"), 129: moxierun.Lit("key was rejected by service"), 130: moxierun.Lit("owner died"), 131: moxierun.Lit("state not recoverable"), 132: moxierun.Lit("operation not possible due to RF-kill")}
}

func _signals() (rstring [][]byte) {
	return [][]byte{1: moxierun.Lit("hangup"), 2: moxierun.Lit("interrupt"), 3: moxierun.Lit("quit"), 4: moxierun.Lit("illegal instruction"), 5: moxierun.Lit("trace/breakpoint trap"), 6: moxierun.Lit("aborted"), 7: moxierun.Lit("bus error"), 8: moxierun.Lit("floating point exception"), 9: moxierun.Lit("killed"), 10: moxierun.Lit("user defined signal 1"), 11: moxierun.Lit("segmentation fault"), 12: moxierun.Lit("user defined signal 2"), 13: moxierun.Lit("broken pipe"), 14: moxierun.Lit("alarm clock"), 15: moxierun.Lit("terminated"), 16: moxierun.Lit("stack fault"), 17: moxierun.Lit("child exited"), 18: moxierun.Lit("continued"), 19: moxierun.Lit("stopped (signal)"), 20: moxierun.Lit("stopped"), 21: moxierun.Lit("stopped (tty input)"), 22: moxierun.Lit("stopped (tty output)"), 23: moxierun.Lit("urgent I/O condition"), 24: moxierun.Lit("CPU time limit exceeded"), 25: moxierun.Lit("file size limit exceeded"), 26: moxierun.Lit("virtual timer expired"), 27: moxierun.Lit("profiling timer expired"), 28: moxierun.Lit("window changed"), 29: moxierun.Lit("I/O possible"), 30: moxierun.Lit("power failure"), 31: moxierun.Lit("bad system call")}
}
