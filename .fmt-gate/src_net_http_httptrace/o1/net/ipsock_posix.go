package net

import (
	"moxieout/context"
	"moxieout/moxierun"
	"moxieout/net/netip"
	"moxieout/runtime"
	"moxieout/syscall"
)

func (p *ipStackCapabilities) probe() {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*ipStackCapabilities).probe called on nil"))
	}
	switch {
	case moxierun.BytesEqual(runtime.GOOS, moxierun.Lit("js")):
		p.ipv4Enabled = true
		p.ipv6Enabled = true
		p.ipv4MappedIPv6Enabled = true
		return
	}
	s2, err4 := sysSocket(syscall.AF_INET, syscall.SOCK_STREAM, syscall.IPPROTO_TCP)
	_ = s2
	_ = err4
	switch err4 {
	case syscall.EAFNOSUPPORT, syscall.EPROTONOSUPPORT:
	case nil:
		syscall.Close(s2)
		p.ipv4Enabled = true
	}
	var probes = []struct {
		laddr TCPAddr
		value int32
	}{{laddr: TCPAddr{IP: ParseIP(moxierun.Lit("::1"))}, value: 1}, {laddr: TCPAddr{IP: IPv4(127, 0, 0, 1)}, value: 0}}
	_ = probes

	for __moxie_i := range probes {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		s1, err3 := sysSocket(syscall.AF_INET6, syscall.SOCK_STREAM, syscall.IPPROTO_TCP)
		_ = s1
		_ = err3
		if err3 != nil {
			continue
		}

		syscall.SetsockoptInt(s1, syscall.IPPROTO_IPV6, syscall.IPV6_V6ONLY, probes[i].value)
		sa, err2 := probes[i].laddr.sockaddr(syscall.AF_INET6)
		_ = sa
		_ = err2
		if err2 != nil {
			syscall.Close(s1)
			continue
		}
		if err1 := syscall.Bind(s1, sa); err1 != nil {
			syscall.Close(s1)
			continue
		}
		if i == 0 {
			p.ipv6Enabled = true
		} else {
			p.ipv4MappedIPv6Enabled = true
		}
		syscall.Close(s1)
	}
}

func favoriteAddrFamily(network []byte, laddr sockaddr, raddr sockaddr, mode []byte) (family int32, ipv6only bool) {
	switch network[int32(len(network))-1] {
	case '4':
		return syscall.AF_INET, false
	case '6':
		return syscall.AF_INET6, true
	}
	if moxierun.BytesEqual(mode, moxierun.Lit("listen")) && (laddr == nil || laddr.isWildcard()) {
		if supportsIPv4map() || !supportsIPv4() {
			return syscall.AF_INET6, false
		}
		if laddr == nil {
			return syscall.AF_INET, false
		}
		return laddr.family(), false
	}
	if (laddr == nil || laddr.family() == syscall.AF_INET) && (raddr == nil || raddr.family() == syscall.AF_INET) {
		return syscall.AF_INET, false
	}
	return syscall.AF_INET6, false
}

func internetSocket(ctx context.Context, net []byte, laddr sockaddr, raddr sockaddr, sotype int32, proto int32, mode []byte, ctrlCtxFn func(context.Context, []byte, []byte, syscall.RawConn) error) (fd *netFD, err error) {
	switch {
	case moxierun.BytesEqual(runtime.GOOS, moxierun.Lit("js")):
		if moxierun.BytesEqual(mode, moxierun.Lit("dial")) && raddr.isWildcard() {
			raddr = raddr.toLocal(net)
		}
	}
	family, ipv6only1 := favoriteAddrFamily(net, laddr, raddr, mode)
	_ = family
	_ = ipv6only1
	return socket(ctx, net, family, sotype, proto, ipv6only1, laddr, raddr, ctrlCtxFn)
}

func ipToSockaddrInet4(ip IP, port int32) (rsockaddrInet4 syscall.SockaddrInet4, rerr error) {
	if int32(len(ip)) == 0 {
		ip = IPv4zero()
	}
	ip4 := ip.To4()
	_ = ip4
	if moxierun.BytesEqual(ip4, nil) {
		return moxierun.Clone(syscall.SockaddrInet4{}), &AddrError{Err: moxierun.Lit("non-IPv4 address"), Addr: []byte(ip.String())}
	}
	return moxierun.Clone(syscall.NewSockaddrInet4(port, ip4)), nil
}

func ipToSockaddrInet6(ip IP, port int32, zone []byte) (rsockaddrInet6 syscall.SockaddrInet6, rerr error) {

	if int32(len(ip)) == 0 || ip.Equal(IPv4zero()) {
		ip = IPv6zero()
	}

	ip6 := ip.To16()
	_ = ip6
	if moxierun.BytesEqual(ip6, nil) {
		return moxierun.Clone(syscall.SockaddrInet6{}), &AddrError{Err: moxierun.Lit("non-IPv6 address"), Addr: []byte(ip.String())}
	}
	return moxierun.Clone(syscall.NewSockaddrInet6(port, uint32(func() int32 {
		__moxie_recv := _zoneCache()
		_ = __moxie_recv
		return __moxie_recv.index(zone)
	}()), ip6)), nil
}

func ipToSockaddr(family int32, ip IP, port int32, zone []byte) (rsockaddr syscall.Sockaddr, rerr error) {
	switch family {
	case syscall.AF_INET:
		sa, err := ipToSockaddrInet4(ip, port)
		if err != nil {
			return nil, err
		}
		return &sa, nil
	case syscall.AF_INET6:
		sa, err := ipToSockaddrInet6(ip, port, zone)
		if err != nil {
			return nil, err
		}
		return &sa, nil
	}
	return nil, &AddrError{Err: moxierun.Lit("invalid address family"), Addr: []byte(ip.String())}
}

func addrPortToSockaddrInet4(ap netip.AddrPort) (rsockaddrInet4 syscall.SockaddrInet4, rerr error) {

	addr := ap.Addr()
	_ = addr
	if !addr.Is4() && !addr.Is4In6() {
		return moxierun.Clone(syscall.SockaddrInet4{}), &AddrError{Err: moxierun.Lit("non-IPv4 address"), Addr: []byte(addr.String())}
	}
	sa := syscall.NewSockaddrInet4(int32(ap.Port()), addr.As4())
	_ = sa
	return moxierun.Clone(sa), nil
}

func addrPortToSockaddrInet6(ap netip.AddrPort) (rsockaddrInet6 syscall.SockaddrInet6, rerr error) {

	addr := ap.Addr()
	_ = addr
	if !addr.IsValid() {
		return moxierun.Clone(syscall.SockaddrInet6{}), &AddrError{Err: moxierun.Lit("non-IPv6 address"), Addr: []byte(addr.String())}
	}
	sa := syscall.NewSockaddrInet6(int32(ap.Port()), uint32(func() int32 {
		__moxie_recv := _zoneCache()
		_ = __moxie_recv
		return __moxie_recv.index(addr.Zone())
	}()), addr.As16())
	_ = sa
	return moxierun.Clone(sa), nil
}
