package net

import (
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
	"unsafe"
)

func interfaceTable(ifindex int32) (rinterface []Interface, rerr error) {
	tab, err3 := syscall.NetlinkRIB(syscall.RTM_GETLINK, syscall.AF_UNSPEC)
	_ = tab
	_ = err3
	if err3 != nil {
		return nil, os.NewSyscallError(moxierun.Lit("netlinkrib"), err3)
	}
	msgs, err2 := syscall.ParseNetlinkMessage(tab)
	_ = msgs
	_ = err2
	if err2 != nil {
		return nil, os.NewSyscallError(moxierun.Lit("parsenetlinkmessage"), err2)
	}
	var ift []Interface
	_ = ift
loop:
	for _, m := range msgs {
		switch m.Header.Type {
		case syscall.NLMSG_DONE:
			break loop
		case uint16(syscall.RTM_NEWLINK):
			ifim := (*syscall.IfInfomsg)(unsafe.Pointer(&m.Data[0]))
			if ifindex == 0 || ifindex == int32(ifim.Index) {
				attrs, err1 := syscall.ParseNetlinkRouteAttr(&m)
				_ = attrs
				_ = err1
				if err1 != nil {
					return nil, os.NewSyscallError(moxierun.Lit("parsenetlinkrouteattr"), err1)
				}
				ift = moxierun.Push(ift, *newLink(ifim, attrs))
				if ifindex == int32(ifim.Index) {
					break loop
				}
			}
		}
	}
	return moxierun.Clone(ift), nil
}

var sysARPHardwareIPv4IPv4 int32 = 768

var sysARPHardwareIPv6IPv6 int32 = 769

var sysARPHardwareIPv6IPv4 int32 = 776

var sysARPHardwareGREIPv4 int32 = 778

var sysARPHardwareGREIPv6 int32 = 823

func newLink(ifim *syscall.IfInfomsg, attrs []syscall.NetlinkRouteAttr) (rinterface *Interface) {
	ifi := &Interface{Index: int32(ifim.Index), Flags: linkFlags(ifim.Flags)}
	_ = ifi
	for _, a := range attrs {
		_ = a
		switch a.Attr.Type {
		case uint16(syscall.IFLA_ADDRESS):

			switch int32(len(a.Value)) {
			case IPv4len:
				switch ifim.Type {
				case uint16(sysARPHardwareIPv4IPv4), uint16(sysARPHardwareGREIPv4), uint16(sysARPHardwareIPv6IPv4):
					continue
				}
			case IPv6len:
				switch ifim.Type {
				case uint16(sysARPHardwareIPv6IPv6), uint16(sysARPHardwareGREIPv6):
					continue
				}
			}
			var nonzero bool
			for _, b := range a.Value {
				_ = b
				if b != 0 {
					nonzero = true
					break
				}
			}
			if nonzero {
				ifi.HardwareAddr = moxierun.Reslice(a.Value, int32(0), int32(len(a.Value)))
			}
		case uint16(syscall.IFLA_IFNAME):
			ifi.Name = moxierun.Reslice(a.Value, int32(0), int32(int32(len(a.Value))-1))
		case uint16(syscall.IFLA_MTU):
			ifi.MTU = int32(*(*uint32)(unsafe.Pointer(&moxierun.Reslice(a.Value, int32(0), int32(4))[0])))
		}
	}
	return ifi
}

func linkFlags(rawFlags uint32) (rflags Flags) {
	var f Flags
	_ = f
	if rawFlags&uint32(syscall.IFF_UP) != 0 {
		f |= FlagUp
	}
	if rawFlags&uint32(syscall.IFF_RUNNING) != 0 {
		f |= FlagRunning
	}
	if rawFlags&uint32(syscall.IFF_BROADCAST) != 0 {
		f |= FlagBroadcast
	}
	if rawFlags&uint32(syscall.IFF_LOOPBACK) != 0 {
		f |= FlagLoopback
	}
	if rawFlags&uint32(syscall.IFF_POINTOPOINT) != 0 {
		f |= FlagPointToPoint
	}
	if rawFlags&uint32(syscall.IFF_MULTICAST) != 0 {
		f |= FlagMulticast
	}
	return f
}

func interfaceAddrTable(ifi *Interface) (raddr []Addr, rerr error) {
	tab, err := syscall.NetlinkRIB(syscall.RTM_GETADDR, syscall.AF_UNSPEC)
	_ = tab
	_ = err
	if err != nil {
		return nil, os.NewSyscallError(moxierun.Lit("netlinkrib"), err)
	}
	msgs, err := syscall.ParseNetlinkMessage(tab)
	_ = msgs
	_ = err
	if err != nil {
		return nil, os.NewSyscallError(moxierun.Lit("parsenetlinkmessage"), err)
	}
	ifat, err := addrTable(ifi, msgs)
	_ = ifat
	_ = err
	if err != nil {
		return nil, err
	}
	return moxierun.Clone(ifat), nil
}

func addrTable(ifi *Interface, msgs []syscall.NetlinkMessage) (raddr []Addr, rerr error) {
	var ifat []Addr
	_ = ifat
loop:
	for _, m := range msgs {
		switch m.Header.Type {
		case syscall.NLMSG_DONE:
			break loop
		case uint16(syscall.RTM_NEWADDR):
			ifam := (*syscall.IfAddrmsg)(unsafe.Pointer(&m.Data[0]))
			if ifi == nil || ifi.Index == int32(ifam.Index) {
				attrs, err := syscall.ParseNetlinkRouteAttr(&m)
				_ = attrs
				_ = err
				if err != nil {
					return nil, os.NewSyscallError(moxierun.Lit("parsenetlinkrouteattr"), err)
				}
				ifa := newAddr(ifam, attrs)
				_ = ifa
				if ifa != nil {
					ifat = moxierun.Push(ifat, ifa)
				}
			}
		}
	}
	return moxierun.Clone(ifat), nil
}

func newAddr(ifam *syscall.IfAddrmsg, attrs []syscall.NetlinkRouteAttr) (raddr Addr) {
	var ipPointToPoint bool
	_ = ipPointToPoint

	for _, a := range attrs {
		_ = a
		if a.Attr.Type == uint16(syscall.IFA_LOCAL) {
			ipPointToPoint = true
			break
		}
	}
	for _, a := range attrs {
		_ = a
		if ipPointToPoint && a.Attr.Type == uint16(syscall.IFA_ADDRESS) {
			continue
		}
		switch ifam.Family {
		case uint8(syscall.AF_INET):
			return &IPNet{IP: IPv4(a.Value[0], a.Value[1], a.Value[2], a.Value[3]), Mask: CIDRMask(int32(ifam.Prefixlen), 8*IPv4len)}
		case uint8(syscall.AF_INET6):
			ifa := &IPNet{IP: make(IP, IPv6len), Mask: CIDRMask(int32(ifam.Prefixlen), 8*IPv6len)}
			copy(ifa.IP, moxierun.Reslice(a.Value, int32(0), int32(len(a.Value))))
			return ifa
		}
	}
	return nil
}

func interfaceMulticastAddrTable(ifi *Interface) (raddr []Addr, rerr error) {
	ifmat4 := parseProcNetIGMP(moxierun.Lit("/proc/net/igmp"), ifi)
	_ = ifmat4
	ifmat6 := parseProcNetIGMP6(moxierun.Lit("/proc/net/igmp6"), ifi)
	_ = ifmat6
	return moxierun.Clone(moxierun.Push(ifmat4, ifmat6...)), nil
}

func parseProcNetIGMP(path []byte, ifi *Interface) (raddr []Addr) {
	fd, err := open(path)
	_ = fd
	_ = err
	if err != nil {
		return nil
	}
	defer fd.close()
	var (
		ifmat []Addr
		name  []byte
	)
	_ = ifmat
	_ = name

	fd.readLine()
	b := make([]byte, IPv4len)
	_ = b
	for l, ok := fd.readLine(); ok; l, ok = fd.readLine() {
		f := splitAtBytes(l, moxierun.Lit(" :\r\t\n"))
		_ = f
		if int32(len(f)) < 4 {
			continue
		}
		switch {
		case l[0] != ' ' && l[0] != '\t':
			name = f[1]
		case int32(len(f[0])) == 8:
			if ifi == nil || moxierun.BytesEqual([]byte(name), ifi.Name) {

				for i2 := int32(0); i2+1 < int32(len(f[0])); i2 += 2 {
					b[i2/2], _ = xtoi2(moxierun.Reslice(f[0], int32(i2), int32(i2+2)), 0)
				}
				i1 := *(*uint32)(unsafe.Pointer(&moxierun.Reslice(b, int32(0), int32(4))[0]))
				_ = i1
				ifma := &IPAddr{IP: IPv4(byte(i1>>24), byte(i1>>16), byte(i1>>8), byte(i1))}
				_ = ifma
				ifmat = moxierun.Push(ifmat, Addr(ifma))
			}
		}
	}
	return ifmat
}

func parseProcNetIGMP6(path []byte, ifi *Interface) (raddr []Addr) {
	fd, err := open(path)
	_ = fd
	_ = err
	if err != nil {
		return nil
	}
	defer fd.close()
	var ifmat []Addr
	_ = ifmat
	b := make([]byte, IPv6len)
	_ = b
	for l, ok := fd.readLine(); ok; l, ok = fd.readLine() {
		f := splitAtBytes(l, moxierun.Lit(" \r\t\n"))
		_ = f
		if int32(len(f)) < 6 {
			continue
		}
		if ifi == nil || moxierun.BytesEqual(f[1], ifi.Name) {
			for i := int32(0); i+1 < int32(len(f[2])); i += 2 {
				b[i/2], _ = xtoi2(moxierun.Reslice(f[2], int32(i), int32(i+2)), 0)
			}
			ifma := &IPAddr{IP: IP{b[0], b[1], b[2], b[3], b[4], b[5], b[6], b[7], b[8], b[9], b[10], b[11], b[12], b[13], b[14], b[15]}}
			_ = ifma
			ifmat = moxierun.Push(ifmat, Addr(ifma))
		}
	}
	return ifmat
}
