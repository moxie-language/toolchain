package syscall

import "moxieout/moxierun"

var sizeofPtr uintptr = 0x8

var sizeofShort int32 = 0x2

var sizeofInt int32 = 0x4

var sizeofLong int32 = 0x8

var sizeofLongLong int32 = 0x8

var PathMax int32 = 0x1000

type (
	_C_short     int16
	_C_int       int32
	_C_long      int64
	_C_long_long int64
)

type Timespec struct {
	Sec  int64
	Nsec int64
}

type Timeval struct {
	Sec  int64
	Usec int64
}

type Time_t int64

type Tms struct {
	Utime  int64
	Stime  int64
	Cutime int64
	Cstime int64
}

type Utimbuf struct {
	Actime  int64
	Modtime int64
}

type Rusage struct {
	Utime    Timeval
	Stime    Timeval
	Maxrss   int64
	Ixrss    int64
	Idrss    int64
	Isrss    int64
	Minflt   int64
	Majflt   int64
	Nswap    int64
	Inblock  int64
	Oublock  int64
	Msgsnd   int64
	Msgrcv   int64
	Nsignals int64
	Nvcsw    int64
	Nivcsw   int64
}

type Rlimit struct {
	Cur uint64
	Max uint64
}

type _Gid_t uint32

type Stat_t struct {
	Dev     uint64
	Ino     uint64
	Nlink   uint64
	Mode    uint32
	Uid     uint32
	Gid     uint32
	X__pad0 int32
	Rdev    uint64
	Size    int64
	Blksize int64
	Blocks  int64
	Atim    Timespec
	Mtim    Timespec
	Ctim    Timespec
	Pad0    int64
	Pad1    int64
	Pad2    int64
}

type _Socklen uint32

type Linger struct {
	Onoff  int32
	Linger int32
}

type Iovec struct {
	Base *byte
	Len  uint64
}

type IPMreqn struct {
	Multiaddr abiAddr4
	Address   abiAddr4
	Ifindex   int32
}

type IPv6Mreq struct {
	Multiaddr abiAddr16
	Interface uint32
}

type Msghdr struct {
	Name       *byte
	Namelen    uint32
	Iov        *Iovec
	Iovlen     uint64
	Control    *byte
	Controllen uint64
	Flags      int32
}

type Cmsghdr struct {
	Len   uint64
	Level int32
	Type  int32
}

type IPv6MTUInfo struct {
	raw []byte
}

func (m *IPv6MTUInfo) addr() (w []byte) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*IPv6MTUInfo).addr called on nil"))
	}
	return []byte(abiWindow(m.raw, 0, sockIn6Len))
}

func (m *IPv6MTUInfo) mtu() (v uint32) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: syscall.(*IPv6MTUInfo).mtu called on nil"))
	}
	return abiGet32(m.raw, sockIn6Len)
}

type Ucred struct {
	Pid int32
	Uid uint32
	Gid uint32
}

var SizeofSockaddrInet4 int32 = 0x10

var SizeofSockaddrInet6 int32 = 0x1c

var SizeofSockaddrAny int32 = 0x70

var SizeofSockaddrUnix int32 = 0x6e

var SizeofSockaddrLinklayer int32 = 0x14

var SizeofSockaddrNetlink int32 = 0xc

var SizeofLinger uintptr = 0x8

var SizeofIPMreqn int32 = 0xc

var SizeofIPv6Mreq uintptr = 0x14

var SizeofMsghdr int32 = 0x38

var SizeofCmsghdr int32 = 0x10

var SizeofIPv6MTUInfo int32 = 0x20

var SizeofUcred int32 = 0xc

var IFA_UNSPEC int32 = 0x0

var IFA_ADDRESS int32 = 0x1

var IFA_LOCAL int32 = 0x2

var IFA_LABEL int32 = 0x3

var IFA_BROADCAST int32 = 0x4

var IFA_ANYCAST int32 = 0x5

var IFA_CACHEINFO int32 = 0x6

var IFA_MULTICAST int32 = 0x7

var IFLA_UNSPEC int32 = 0x0

var IFLA_ADDRESS int32 = 0x1

var IFLA_BROADCAST int32 = 0x2

var IFLA_IFNAME int32 = 0x3

var IFLA_MTU int32 = 0x4

var IFLA_LINK int32 = 0x5

var IFLA_QDISC int32 = 0x6

var IFLA_STATS int32 = 0x7

var IFLA_COST int32 = 0x8

var IFLA_PRIORITY int32 = 0x9

var IFLA_MASTER int32 = 0xa

var IFLA_WIRELESS int32 = 0xb

var IFLA_PROTINFO int32 = 0xc

var IFLA_TXQLEN int32 = 0xd

var IFLA_MAP int32 = 0xe

var IFLA_WEIGHT int32 = 0xf

var IFLA_OPERSTATE int32 = 0x10

var IFLA_LINKMODE int32 = 0x11

var IFLA_LINKINFO int32 = 0x12

var IFLA_NET_NS_PID int32 = 0x13

var IFLA_IFALIAS int32 = 0x14

var IFLA_MAX int32 = 0x1d

var RT_SCOPE_UNIVERSE int32 = 0x0

var RT_SCOPE_SITE int32 = 0xc8

var RT_SCOPE_LINK int32 = 0xfd

var RT_SCOPE_HOST int32 = 0xfe

var RT_SCOPE_NOWHERE int32 = 0xff

var RT_TABLE_UNSPEC int32 = 0x0

var RT_TABLE_COMPAT int32 = 0xfc

var RT_TABLE_DEFAULT int32 = 0xfd

var RT_TABLE_MAIN int32 = 0xfe

var RT_TABLE_LOCAL int32 = 0xff

var RT_TABLE_MAX uint32 = 0xffffffff

var RTA_UNSPEC int32 = 0x0

var RTA_DST int32 = 0x1

var RTA_SRC int32 = 0x2

var RTA_IIF int32 = 0x3

var RTA_OIF int32 = 0x4

var RTA_GATEWAY int32 = 0x5

var RTA_PRIORITY int32 = 0x6

var RTA_PREFSRC int32 = 0x7

var RTA_METRICS int32 = 0x8

var RTA_MULTIPATH int32 = 0x9

var RTA_FLOW int32 = 0xb

var RTA_CACHEINFO int32 = 0xc

var RTA_TABLE int32 = 0xf

var RTN_UNSPEC int32 = 0x0

var RTN_UNICAST int32 = 0x1

var RTN_LOCAL int32 = 0x2

var RTN_BROADCAST int32 = 0x3

var RTN_ANYCAST int32 = 0x4

var RTN_MULTICAST int32 = 0x5

var RTN_BLACKHOLE int32 = 0x6

var RTN_UNREACHABLE int32 = 0x7

var RTN_PROHIBIT int32 = 0x8

var RTN_THROW int32 = 0x9

var RTN_NAT int32 = 0xa

var RTN_XRESOLVE int32 = 0xb

var RTNLGRP_NONE int32 = 0x0

var RTNLGRP_LINK int32 = 0x1

var RTNLGRP_NOTIFY int32 = 0x2

var RTNLGRP_NEIGH int32 = 0x3

var RTNLGRP_TC int32 = 0x4

var RTNLGRP_IPV4_IFADDR int32 = 0x5

var RTNLGRP_IPV4_MROUTE int32 = 0x6

var RTNLGRP_IPV4_ROUTE int32 = 0x7

var RTNLGRP_IPV4_RULE int32 = 0x8

var RTNLGRP_IPV6_IFADDR int32 = 0x9

var RTNLGRP_IPV6_MROUTE int32 = 0xa

var RTNLGRP_IPV6_ROUTE int32 = 0xb

var RTNLGRP_IPV6_IFINFO int32 = 0xc

var RTNLGRP_IPV6_PREFIX int32 = 0x12

var RTNLGRP_IPV6_RULE int32 = 0x13

var RTNLGRP_ND_USEROPT int32 = 0x14

var SizeofNlMsghdr int32 = 0x10

var SizeofNlMsgerr int32 = 0x14

var SizeofRtGenmsg int32 = 0x1

var SizeofNlAttr int32 = 0x4

var SizeofRtAttr int32 = 0x4

var SizeofIfInfomsg int32 = 0x10

var SizeofIfAddrmsg int32 = 0x8

var SizeofRtMsg int32 = 0xc

var SizeofRtNexthop int32 = 0x8

type NlMsghdr struct {
	Len   uint32
	Type  uint16
	Flags uint16
	Seq   uint32
	Pid   uint32
}

type NlMsgerr struct {
	Error int32
	Msg   NlMsghdr
}

type RtGenmsg struct {
	Family uint8
}

type NlAttr struct {
	Len  uint16
	Type uint16
}

type RtAttr struct {
	Len  uint16
	Type uint16
}

type IfInfomsg struct {
	Family     uint8
	X__ifi_pad uint8
	Type       uint16
	Index      int32
	Flags      uint32
	Change     uint32
}

type IfAddrmsg struct {
	Family    uint8
	Prefixlen uint8
	Flags     uint8
	Scope     uint8
	Index     uint32
}

type RtMsg struct {
	Family   uint8
	Dst_len  uint8
	Src_len  uint8
	Tos      uint8
	Table    uint8
	Protocol uint8
	Scope    uint8
	Type     uint8
	Flags    uint32
}

type RtNexthop struct {
	Len     uint16
	Flags   uint8
	Hops    uint8
	Ifindex int32
}

type EpollEvent struct {
	Events uint32
	Fd     int32
	Pad    int32
}

var _AT_FDCWD int32 = -0x64

var _AT_REMOVEDIR int32 = 0x200

var _AT_SYMLINK_NOFOLLOW int32 = 0x100

var _AT_EACCESS int32 = 0x200

var _AT_EMPTY_PATH int32 = 0x1000

type pollFd struct {
	Fd      int32
	Events  int16
	Revents int16
}

var IUCLC int32 = 0x200

var OLCUC int32 = 0x2

var XCASE int32 = 0x4

var TCGETS int32 = 0x5401

var TCSETS int32 = 0x5402
//mxtogo:generated stringer
func (v Timespec) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Timeval) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Tms) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Utimbuf) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Rusage) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Rlimit) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Stat_t) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Linger) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Iovec) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v IPMreqn) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v IPv6Mreq) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Msghdr) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Cmsghdr) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v IPv6MTUInfo) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v Ucred) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v NlMsghdr) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v NlMsgerr) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v RtGenmsg) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v NlAttr) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v RtAttr) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v IfInfomsg) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v IfAddrmsg) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v RtMsg) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v RtNexthop) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v EpollEvent) String() string {
	return string(moxierun.Render(v))
}
//mxtogo:generated stringer
func (v pollFd) String() string {
	return string(moxierun.Render(v))
}
