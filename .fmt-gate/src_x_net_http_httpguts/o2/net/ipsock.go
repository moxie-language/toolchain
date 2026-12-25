package net

import (
	"moxieout/context"
	"moxieout/internal/bytealg"
	"moxieout/moxierun"
)

type ipStackCapabilities struct {
	done                  bool
	ipv4Enabled           bool
	ipv6Enabled           bool
	ipv4MappedIPv6Enabled bool
}

var ipStackCaps = &ipStackCapabilities{}

func supportsIPv4() (rok bool) {
	if !ipStackCaps.done {
		ipStackCaps.done = true
		ipStackCaps.probe()
	}
	return ipStackCaps.ipv4Enabled
}

func supportsIPv6() (rok bool) {
	if !ipStackCaps.done {
		ipStackCaps.done = true
		ipStackCaps.probe()
	}
	return ipStackCaps.ipv6Enabled
}

func supportsIPv4map() (rok bool) {

	if !ipStackCaps.done {
		ipStackCaps.done = true
		ipStackCaps.probe()
	}
	return ipStackCaps.ipv4MappedIPv6Enabled
}

func isIPv4(addr Addr) (rok bool) {
	switch addrV := addr.(type) {
	case *TCPAddr:
		return !moxierun.BytesEqual(addrV.IP.To4(), nil)
	case *UDPAddr:
		return !moxierun.BytesEqual(addrV.IP.To4(), nil)
	case *IPAddr:
		return !moxierun.BytesEqual(addrV.IP.To4(), nil)
	}
	return false
}

func isNotIPv4(addr Addr) (rok bool) { return !isIPv4(addr) }

func addrListForResolve(addrs []Addr, network []byte, addr []byte) (raddr Addr) {
	var want6 bool
	_ = want6
	switch {
	case moxierun.BytesEqual(network, moxierun.Lit("ip")):

		want6 = bytealg.CountString(addr, ':') > 0
	case moxierun.BytesEqual(network, moxierun.Lit("tcp")), moxierun.BytesEqual(network, moxierun.Lit("udp")):

		want6 = bytealg.CountString(addr, '[') > 0
	}
	if want6 {
		return addrListFirst(addrs, isNotIPv4)
	}
	return addrListFirst(addrs, isIPv4)
}

func addrListFirst(addrs []Addr, strategy func(Addr) bool) (raddr Addr) {
	for _, addr := range addrs {
		_ = addr
		if strategy(addr) {
			return addr
		}
	}
	return addrs[0]
}

func addrListPartition(addrs []Addr, strategy func(Addr) bool) (primaries []Addr, fallbacks []Addr) {
	var primaryLabel bool
	_ = primaryLabel
	for __moxie_i, addr := range addrs {
		_ = __moxie_i
		_ = addr
		var i int32 = int32(__moxie_i)
		_ = i
		label := strategy(addr)
		_ = label
		if i == 0 || label == primaryLabel {
			primaryLabel = label
			primaries = moxierun.Push(primaries, addr)
		} else {
			fallbacks = moxierun.Push(fallbacks, addr)
		}
	}
	return primaries, fallbacks
}

type inetAddrMaker interface {
	makeAddr(ip IPAddr) Addr
}

type inetAddrFor struct {
	network []byte
	portnum int32
}

func (m *inetAddrFor) makeAddr(ip IPAddr) (ra Addr) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*inetAddrFor).makeAddr called on nil"))
	}
	switch {
	case moxierun.BytesEqual(m.network, moxierun.Lit("tcp")), moxierun.BytesEqual(m.network, moxierun.Lit("tcp4")), moxierun.BytesEqual(m.network, moxierun.Lit("tcp6")):
		return &TCPAddr{IP: ip.IP, Port: m.portnum, Zone: ip.Zone}
	case moxierun.BytesEqual(m.network, moxierun.Lit("udp")), moxierun.BytesEqual(m.network, moxierun.Lit("udp4")), moxierun.BytesEqual(m.network, moxierun.Lit("udp6")):
		return &UDPAddr{IP: ip.IP, Port: m.portnum, Zone: ip.Zone}
	case moxierun.BytesEqual(m.network, moxierun.Lit("ip")), moxierun.BytesEqual(m.network, moxierun.Lit("ip4")), moxierun.BytesEqual(m.network, moxierun.Lit("ip6")):
		return &IPAddr{IP: ip.IP, Zone: ip.Zone}
	default:
		moxierun.Fatal(moxierun.Concat(moxierun.Lit("unexpected network: "), []byte(m.network)))
	}
	panic("moxie: unreachable")
}

func filterAddrList(filter func(IPAddr) bool, ips []IPAddr, inetaddr inetAddrMaker, originalAddr []byte) (raddrList []Addr, rerr error) {
	var addrs []Addr
	_ = addrs
	for _, ip := range ips {
		_ = ip
		if filter == nil || filter(ip) {
			addrs = moxierun.Push(addrs, inetaddr.makeAddr(ip))
		}
	}
	if int32(len(addrs)) == 0 {
		return nil, &AddrError{Err: []byte(errNoSuitableAddress.Error()), Addr: originalAddr}
	}
	return moxierun.Clone(addrs), nil
}

func ipv4only(addr IPAddr) (rok bool) { return !moxierun.BytesEqual(addr.IP.To4(), nil) }

func ipv6OnlyAddr(addr IPAddr) (rok bool) {
	return int32(len(addr.IP)) == IPv6len && moxierun.BytesEqual(addr.IP.To4(), nil)
}

func SplitHostPort(hostport []byte) (host []byte, port []byte, err error) {
	var (
		missingPort   = moxierun.Lit("missing port in address")
		tooManyColons = moxierun.Lit("too many colons in address")
	)
	_ = missingPort
	_ = tooManyColons

	addrErr := func(addr []byte, why []byte) (host []byte, port []byte, err error) {
		return moxierun.Lit(""), moxierun.Lit(""), &AddrError{Err: why, Addr: addr}
	}
	_ = addrErr
	var (
		j int32 = int32(0)
		k int32 = int32(0)
	)
	_ = j
	_ = k

	i := bytealg.LastIndexByteString(hostport, ':')
	_ = i
	if i < 0 {
		return addrErr(hostport, missingPort)
	}
	if hostport[0] == '[' {

		end := bytealg.IndexByteString(hostport, ']')
		_ = end
		if end < 0 {
			return addrErr(hostport, moxierun.Lit("missing ']' in address"))
		}
		switch end + 1 {
		case int32(len(hostport)):

			return addrErr(hostport, missingPort)
		case i:

		default:

			if hostport[end+1] == ':' {
				return addrErr(hostport, tooManyColons)
			}
			return addrErr(hostport, missingPort)
		}
		host = moxierun.Reslice(hostport, int32(1), int32(end))
		j, k = 1, end+1
	} else {
		host = moxierun.Reslice(hostport, int32(0), int32(i))
		if bytealg.IndexByteString(host, ':') >= 0 {
			return addrErr(hostport, tooManyColons)
		}
	}
	if bytealg.IndexByteString(moxierun.Reslice(hostport, int32(j), int32(len(hostport))), '[') >= 0 {
		return addrErr(hostport, moxierun.Lit("unexpected '[' in address"))
	}
	if bytealg.IndexByteString(moxierun.Reslice(hostport, int32(k), int32(len(hostport))), ']') >= 0 {
		return addrErr(hostport, moxierun.Lit("unexpected ']' in address"))
	}
	port = moxierun.Reslice(hostport, int32(i+1), int32(len(hostport)))
	return []byte(host), []byte(port), nil
}

func splitHostZone(s []byte) (host []byte, zone []byte) {

	if i := bytealg.LastIndexByteString(s, '%'); i > 0 {
		host, zone = moxierun.Reslice(s, int32(0), int32(i)), moxierun.Reslice(s, int32(i+1), int32(len(s)))
	} else {
		host = s
	}
	return host, zone
}

func JoinHostPort(host []byte, port []byte) (rb []byte) {

	if bytealg.IndexByteString(host, ':') >= 0 {
		return []byte(moxierun.ConcatN([][]byte{moxierun.Lit("["), []byte(host), moxierun.Lit("]:"), []byte(port)}))
	}
	return []byte(moxierun.ConcatN([][]byte{[]byte(host), moxierun.Lit(":"), []byte(port)}))
}

func (r *Resolver) internetAddrList(ctx context.Context, net []byte, addr []byte) (raddrList []Addr, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).internetAddrList called on nil"))
	}
	var (
		err        error
		host, port []byte
		portnum    int32
	)
	_ = err
	_ = host
	_ = port
	_ = portnum

	switch {
	case moxierun.BytesEqual(net, moxierun.Lit("tcp")), moxierun.BytesEqual(net, moxierun.Lit("tcp4")), moxierun.BytesEqual(net, moxierun.Lit("tcp6")), moxierun.BytesEqual(net, moxierun.Lit("udp")), moxierun.BytesEqual(net, moxierun.Lit("udp4")), moxierun.BytesEqual(net, moxierun.Lit("udp6")):
		if int32(len(addr)) != 0 {
			if host, port, err = SplitHostPort(addr); err != nil {
				return nil, err
			}
			if portnum, err = r.LookupPort(ctx, net, port); err != nil {
				return nil, err
			}
		}
	case moxierun.BytesEqual(net, moxierun.Lit("ip")), moxierun.BytesEqual(net, moxierun.Lit("ip4")), moxierun.BytesEqual(net, moxierun.Lit("ip6")):
		if int32(len(addr)) != 0 {
			host = addr
		}
	default:
		return nil, func() error {
			__moxie_iface := UnknownNetworkError(net)
			return &__moxie_iface
		}()
	}
	inetaddr := inetAddrFor{network: net, portnum: portnum}
	_ = inetaddr
	if int32(len(host)) == 0 {
		return moxierun.Clone([]Addr{inetaddr.makeAddr(IPAddr{})}), nil
	}

	ips, err := r.lookupIPAddr(ctx, net, host)
	_ = ips
	_ = err
	if err != nil {
		return nil, err
	}

	if int32(len(ips)) == 1 && ips[0].IP.Equal(IPv6unspecified()) {
		ips = moxierun.Push(ips, IPAddr{IP: IPv4zero()})
	}
	var filter func(IPAddr) bool
	_ = filter
	if int32(len(net)) != 0 && net[int32(len(net))-1] == '4' {
		filter = ipv4only
	}
	if int32(len(net)) != 0 && net[int32(len(net))-1] == '6' {
		filter = ipv6OnlyAddr
	}
	return filterAddrList(filter, ips, &inetaddr, host)
}

func loopbackIP(net []byte) (riP IP) {
	if int32(len(net)) != 0 && net[int32(len(net))-1] == '6' {
		return IPv6loopback()
	}
	return IP{127, 0, 0, 1}
}

//mxtogo:generated stringer
func (v ipStackCapabilities) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v inetAddrFor) String() string {
	return string(moxierun.Render(v))
}
