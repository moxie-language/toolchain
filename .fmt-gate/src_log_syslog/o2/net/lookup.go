package net

import (
	"moxieout/context"
	"moxieout/errors"
	"moxieout/internal/stringslite"
	"moxieout/moxierun"
	"moxieout/net/netip"

	"moxieout/x/net/dns/dnsmessage"
)

var protocols map[string]int32

type protocolsDoneState struct {
	done bool
}

var protocolsDone = &protocolsDoneState{}

func initProtocols() {
	protocols = map[string]int32{"icmp": 1, "igmp": 2, "tcp": 6, "udp": 17, "ipv6-icmp": 58}
}

func _protocols() (rm map[string]int32) {
	if !protocolsDone.done {
		protocolsDone.done = true
		initProtocols()
	}
	return protocols
}

var services map[string]map[string]int32

type servicesDoneState struct {
	done bool
}

var servicesDone = &servicesDoneState{}

func initServices() {
	services = map[string]map[string]int32{"udp": {"domain": 53}, "tcp": {"ftp": 21, "ftps": 990, "gopher": 70, "http": 80, "https": 443, "imap2": 143, "imap3": 220, "imaps": 993, "pop3": 110, "pop3s": 995, "smtp": 25, "submissions": 465, "ssh": 22, "telnet": 23}}
}

func _services() (rm map[string]map[string]int32) {
	if !servicesDone.done {
		servicesDone.done = true
		initServices()
	}
	return services
}

var maxProtoLength int32 = int32(len(moxierun.Lit("RSVP-E2E-IGNORE"))) + 10

func lookupProtocolMap(name []byte) (rn int32, rerr error) {
	lowerProtocol := make([]byte, maxProtoLength)
	_ = lowerProtocol
	var n int32 = int32(copy(lowerProtocol, name))
	_ = n
	lowerASCIIBytes(moxierun.Reslice(lowerProtocol, int32(0), int32(n)))
	proto, found := _protocols()[string(moxierun.Reslice(lowerProtocol, int32(0), int32(n)))]
	_ = proto
	_ = found
	if !found || n != int32(len(name)) {
		return 0, &AddrError{Err: moxierun.Lit("unknown IP protocol specified"), Addr: []byte(name)}
	}
	return proto, nil
}

var maxPortBufSize int32 = int32(len(moxierun.Lit("mobility-header"))) + 10

func lookupPortMap(network []byte, service []byte) (port int32, err error) {
	switch {
	case moxierun.BytesEqual([]byte(network), moxierun.Lit("ip")):
		if p, err1 := lookupPortMapWithNetwork(moxierun.Lit("tcp"), moxierun.Lit("ip"), service); err1 == nil {
			return p, nil
		}
		return lookupPortMapWithNetwork(moxierun.Lit("udp"), moxierun.Lit("ip"), service)
	case moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp")), moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp4")), moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp6")):
		return lookupPortMapWithNetwork(moxierun.Lit("tcp"), moxierun.Lit("tcp"), service)
	case moxierun.BytesEqual([]byte(network), moxierun.Lit("udp")), moxierun.BytesEqual([]byte(network), moxierun.Lit("udp4")), moxierun.BytesEqual([]byte(network), moxierun.Lit("udp6")):
		return lookupPortMapWithNetwork(moxierun.Lit("udp"), moxierun.Lit("udp"), service)
	}
	return 0, &DNSError{Err: moxierun.Lit("unknown network"), Name: moxierun.ConcatN([][]byte{[]byte(network), moxierun.Lit("/"), []byte(service)})}
}

func lookupPortMapWithNetwork(network []byte, errNetwork []byte, service []byte) (port int32, err error) {
	if m, ok2 := _services()[string(network)]; ok2 {
		lowerService := make([]byte, maxPortBufSize)
		_ = lowerService
		var n int32 = int32(copy(lowerService, service))
		_ = n
		lowerASCIIBytes(moxierun.Reslice(lowerService, int32(0), int32(n)))
		if port1, ok1 := m[string(moxierun.Reslice(lowerService, int32(0), int32(n)))]; ok1 && n == int32(len(service)) {
			return port1, nil
		}
		return 0, newDNSError(errUnknownPort(), moxierun.ConcatN([][]byte{[]byte(errNetwork), moxierun.Lit("/"), []byte(service)}), moxierun.Lit(""))
	}
	return 0, &DNSError{Err: moxierun.Lit("unknown network"), Name: moxierun.ConcatN([][]byte{[]byte(errNetwork), moxierun.Lit("/"), []byte(service)})}
}

func ipVersion(network []byte) (rn byte) {
	if int32(len(network)) == 0 {
		return 0
	}
	n := network[int32(len(network))-1]
	_ = n
	if n != '4' && n != '6' {
		n = 0
	}
	return n
}

var _defaultResolver Resolver

func DefaultResolver() (rresolver *Resolver) { return &_defaultResolver }

type Resolver struct {
	PreferGo     bool
	StrictErrors bool
	Dial         func(ctx context.Context, network []byte, address []byte) (Conn, error)
}

func (r *Resolver) preferGo() (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).preferGo called on nil"))
	}
	return r != nil && r.PreferGo
}

func (r *Resolver) strictErrors() (rok bool) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).strictErrors called on nil"))
	}
	return r != nil && r.StrictErrors
}

func LookupHost(host []byte) (addrs [][]byte, err error) {
	return func() ([][]byte, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.LookupHost(context.Background(), host)
	}()
}

func (r *Resolver) LookupHost(ctx context.Context, host []byte) (addrs [][]byte, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).LookupHost called on nil"))
	}

	if int32(len(host)) == 0 {
		return nil, newDNSError(errNoSuchHost(), host, moxierun.Lit(""))
	}
	if _, err1 := netip.ParseAddr([]byte(host)); err1 == nil {
		return moxierun.Clone([][]byte{[]byte(host)}), nil
	}
	return r.lookupHost(ctx, host)
}

func LookupIP(host []byte) (riP []IP, rerr error) {
	addrs, err := func() ([]IPAddr, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.LookupIPAddr(context.Background(), host)
	}()
	_ = addrs
	_ = err
	if err != nil {
		return nil, err
	}
	ips := make([]IP, int32(len(addrs)))
	_ = ips
	for __moxie_i, ia := range addrs {
		_ = __moxie_i
		_ = ia
		var i int32 = int32(__moxie_i)
		_ = i
		ips[i] = ia.IP
	}
	return moxierun.Clone(ips), nil
}

func (r *Resolver) LookupIPAddr(ctx context.Context, host []byte) (riPAddr []IPAddr, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).LookupIPAddr called on nil"))
	}
	return r.lookupIPAddr(ctx, moxierun.Lit("ip"), host)
}

func (r *Resolver) LookupIP(ctx context.Context, network []byte, host []byte) (riP []IP, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).LookupIP called on nil"))
	}
	afnet, _, err := parseNetwork(ctx, network, false)
	_ = afnet
	_ = err
	if err != nil {
		return nil, err
	}
	switch {
	case moxierun.BytesEqual([]byte(afnet), moxierun.Lit("ip")), moxierun.BytesEqual([]byte(afnet), moxierun.Lit("ip4")), moxierun.BytesEqual([]byte(afnet), moxierun.Lit("ip6")):
	default:
		return nil, func() error {
			__moxie_iface := UnknownNetworkError(network)
			return &__moxie_iface
		}()
	}
	if int32(len(host)) == 0 {
		return nil, newDNSError(errNoSuchHost(), host, moxierun.Lit(""))
	}
	addrs, err := r.internetAddrList(ctx, afnet, host)
	_ = addrs
	_ = err
	if err != nil {
		return nil, err
	}
	ips := make([]IP, 0, int32(len(addrs)))
	_ = ips
	for _, addr := range addrs {
		_ = addr
		ips = moxierun.Push(ips, addr.(*IPAddr).IP)
	}
	return moxierun.Clone(ips), nil
}

func (r *Resolver) LookupNetIP(ctx context.Context, network []byte, host []byte) (raddr []netip.Addr, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).LookupNetIP called on nil"))
	}

	ips, err := r.LookupIP(ctx, network, host)
	_ = ips
	_ = err
	if err != nil {
		return nil, err
	}
	ret := make([]netip.Addr, 0, int32(len(ips)))
	_ = ret
	for _, ip := range ips {
		_ = ip
		if a, ok := netip.AddrFromSlice(ip); ok {
			ret = moxierun.Push(ret, a)
		}
	}
	return moxierun.Clone(ret), nil
}

func (r *Resolver) lookupIPAddr(ctx context.Context, network []byte, host []byte) (riPAddr []IPAddr, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).lookupIPAddr called on nil"))
	}

	if int32(len(host)) == 0 {
		return nil, newDNSError(errNoSuchHost(), host, moxierun.Lit(""))
	}
	if ip, err := netip.ParseAddr([]byte(host)); err == nil {
		return moxierun.Clone([]IPAddr{{IP: func() IP {
			__moxie_recv := IP(ip.AsSlice())
			_ = __moxie_recv
			return __moxie_recv.To16()
		}(), Zone: []byte(ip.Zone())}}), nil
	}
	addrs, lerr := r.lookupIP(ctx, network, host)
	_ = addrs
	_ = lerr
	if lerr != nil {
		if _, ok := lerr.(*DNSError); !ok {
			return nil, newDNSError(mapErr(lerr), host, moxierun.Lit(""))
		}
		return nil, lerr
	}
	return moxierun.Clone(addrs), nil
}

func LookupPort(network []byte, service []byte) (port int32, err error) {
	return func() (int32, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.LookupPort(context.Background(), network, service)
	}()
}

func (r *Resolver) LookupPort(ctx context.Context, network []byte, service []byte) (port int32, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).LookupPort called on nil"))
	}
	port, needsLookup := parsePort(service)
	_ = port
	_ = needsLookup
	if needsLookup {
		switch {
		case moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp")), moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp4")), moxierun.BytesEqual([]byte(network), moxierun.Lit("tcp6")), moxierun.BytesEqual([]byte(network), moxierun.Lit("udp")), moxierun.BytesEqual([]byte(network), moxierun.Lit("udp4")), moxierun.BytesEqual([]byte(network), moxierun.Lit("udp6")), moxierun.BytesEqual([]byte(network), moxierun.Lit("ip")):
		case moxierun.BytesEqual([]byte(network), moxierun.Lit("")):
			network = moxierun.Lit("ip")
		default:
			return 0, &AddrError{Err: moxierun.Lit("unknown network"), Addr: []byte(network)}
		}
		port, err = r.lookupPort(ctx, network, service)
		if err != nil {
			return 0, err
		}
	}
	if 0 > port || port > 65535 {
		return 0, &AddrError{Err: moxierun.Lit("invalid port"), Addr: []byte(service)}
	}
	return port, nil
}

func LookupCNAME(host []byte) (cname []byte, err error) {
	return func() ([]byte, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.LookupCNAME(context.Background(), host)
	}()
}

func (r *Resolver) LookupCNAME(ctx context.Context, host []byte) (rs []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).LookupCNAME called on nil"))
	}
	cname, err := r.lookupCNAME(ctx, host)
	_ = cname
	_ = err
	if err != nil {
		return moxierun.Lit(""), err
	}
	if !isDomainName(cname) {
		return moxierun.Lit(""), &DNSError{Err: errMalformedDNSRecordsDetail, Name: []byte(host)}
	}
	return []byte(cname), nil
}

func LookupSRV(service []byte, proto []byte, name []byte) (cname []byte, addrs []*SRV, err error) {
	return func() ([]byte, []*SRV, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.LookupSRV(context.Background(), service, proto, name)
	}()
}

func (r *Resolver) LookupSRV(ctx context.Context, service []byte, proto []byte, name []byte) (rs []byte, rsRV []*SRV, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).LookupSRV called on nil"))
	}
	cname, addrs, err := r.lookupSRV(ctx, service, proto, name)
	_ = cname
	_ = addrs
	_ = err
	if err != nil {
		return moxierun.Lit(""), nil, err
	}
	if int32(len(cname)) != 0 && !isDomainName(cname) {
		return moxierun.Lit(""), nil, &DNSError{Err: moxierun.Lit("SRV header name is invalid"), Name: []byte(name)}
	}
	filteredAddrs := make([]*SRV, 0, int32(len(addrs)))
	_ = filteredAddrs
	for _, addr := range addrs {
		_ = addr
		if addr == nil {
			continue
		}
		if !isDomainName(addr.Target) {
			continue
		}
		filteredAddrs = moxierun.Push(filteredAddrs, addr)
	}
	if int32(len(addrs)) != int32(len(filteredAddrs)) {
		return []byte(cname), moxierun.Clone(filteredAddrs), &DNSError{Err: errMalformedDNSRecordsDetail, Name: []byte(name)}
	}
	return []byte(cname), moxierun.Clone(filteredAddrs), nil
}

func LookupMX(name []byte) (rmX []*MX, rerr error) {
	return func() ([]*MX, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.LookupMX(context.Background(), name)
	}()
}

func (r *Resolver) LookupMX(ctx context.Context, name []byte) (rmX []*MX, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).LookupMX called on nil"))
	}
	records, err2 := r.lookupMX(ctx, name)
	_ = records
	_ = err2
	if err2 != nil {
		return nil, err2
	}
	filteredMX := make([]*MX, 0, int32(len(records)))
	_ = filteredMX
	for _, mx := range records {
		_ = mx
		if mx == nil {
			continue
		}
		if !isDomainName(mx.Host) {

			ip, err1 := netip.ParseAddr(stringslite.TrimSuffix([]byte(mx.Host), moxierun.Lit(".")))
			_ = ip
			_ = err1
			if err1 != nil || int32(len(ip.Zone())) != 0 {
				continue
			}
		}
		filteredMX = moxierun.Push(filteredMX, mx)
	}
	if int32(len(records)) != int32(len(filteredMX)) {
		return moxierun.Clone(filteredMX), &DNSError{Err: errMalformedDNSRecordsDetail, Name: []byte(name)}
	}
	return moxierun.Clone(filteredMX), nil
}

func LookupNS(name []byte) (rnS []*NS, rerr error) {
	return func() ([]*NS, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.LookupNS(context.Background(), name)
	}()
}

func (r *Resolver) LookupNS(ctx context.Context, name []byte) (rnS []*NS, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).LookupNS called on nil"))
	}
	records, err := r.lookupNS(ctx, name)
	_ = records
	_ = err
	if err != nil {
		return nil, err
	}
	filteredNS := make([]*NS, 0, int32(len(records)))
	_ = filteredNS
	for _, ns := range records {
		_ = ns
		if ns == nil {
			continue
		}
		if !isDomainName(ns.Host) {
			continue
		}
		filteredNS = moxierun.Push(filteredNS, ns)
	}
	if int32(len(records)) != int32(len(filteredNS)) {
		return moxierun.Clone(filteredNS), &DNSError{Err: errMalformedDNSRecordsDetail, Name: []byte(name)}
	}
	return moxierun.Clone(filteredNS), nil
}

func LookupTXT(name []byte) (rbyte [][]byte, rerr error) {
	return func() ([][]byte, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.lookupTXT(context.Background(), name)
	}()
}

func (r *Resolver) LookupTXT(ctx context.Context, name []byte) (rbyte [][]byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).LookupTXT called on nil"))
	}
	return r.lookupTXT(ctx, name)
}

func LookupAddr(addr []byte) (names [][]byte, err error) {
	return func() ([][]byte, error) {
		__moxie_recv := DefaultResolver()
		_ = __moxie_recv
		return __moxie_recv.LookupAddr(context.Background(), addr)
	}()
}

func (r *Resolver) LookupAddr(ctx context.Context, addr []byte) (rbyte [][]byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).LookupAddr called on nil"))
	}
	names, err := r.lookupAddr(ctx, addr)
	_ = names
	_ = err
	if err != nil {
		return nil, err
	}
	filteredNames := make([][]byte, 0, int32(len(names)))
	_ = filteredNames
	for _, name := range names {
		_ = name
		if isDomainName(name) {
			filteredNames = moxierun.Push(filteredNames, name)
		}
	}
	if int32(len(names)) != int32(len(filteredNames)) {
		return moxierun.Clone(filteredNames), &DNSError{Err: errMalformedDNSRecordsDetail, Name: []byte(addr)}
	}
	return moxierun.Clone(filteredNames), nil
}

var errMalformedDNSRecordsDetail = moxierun.Lit("DNS response contained records which contain invalid names")

func (r *Resolver) dial(ctx context.Context, network []byte, server []byte) (rconn Conn, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).dial called on nil"))
	}

	var c Conn
	_ = c
	var err1 error
	_ = err1
	if r != nil && r.Dial != nil {
		c, err1 = r.Dial(ctx, []byte(network), []byte(server))
	} else {
		var d Dialer
		_ = d
		c, err1 = d.DialContext(ctx, network, server)
	}
	if err1 != nil {
		return nil, mapErr(err1)
	}
	return moxierun.Clone(c), nil
}

func (r *Resolver) goLookupSRV(ctx context.Context, service []byte, proto []byte, name []byte) (target []byte, srvs []*SRV, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).goLookupSRV called on nil"))
	}
	if int32(len(service)) == 0 && int32(len(proto)) == 0 {
		target = []byte(name)
	} else {
		target = moxierun.ConcatN([][]byte{moxierun.Lit("_"), []byte(service), moxierun.Lit("._"), []byte(proto), moxierun.Lit("."), []byte(name)})
	}
	p, server, err4 := r.lookup(ctx, target, dnsmessage.TypeSRV, nil)
	_ = p
	_ = server
	_ = err4
	if err4 != nil {
		return moxierun.Lit(""), nil, err4
	}
	var cname dnsmessage.Name
	_ = cname
	for {
		h, err3 := p.AnswerHeader()
		_ = h
		_ = err3
		if err3 == dnsmessage.ErrSectionDone {
			break
		}
		if err3 != nil {
			return moxierun.Lit(""), nil, &DNSError{Err: moxierun.Lit("cannot unmarshal DNS message"), Name: []byte(name), Server: []byte(server)}
		}
		if h.Type != dnsmessage.TypeSRV {
			if err1 := p.SkipAnswer(); err1 != nil {
				return moxierun.Lit(""), nil, &DNSError{Err: moxierun.Lit("cannot unmarshal DNS message"), Name: []byte(name), Server: []byte(server)}
			}
			continue
		}
		if cname.Length == 0 && h.Name.Length != 0 {
			cname = h.Name
		}
		srv, err2 := p.SRVResource()
		_ = srv
		_ = err2
		if err2 != nil {
			return moxierun.Lit(""), nil, &DNSError{Err: moxierun.Lit("cannot unmarshal DNS message"), Name: []byte(name), Server: []byte(server)}
		}
		srvs = moxierun.Push(srvs, &SRV{Target: []byte(srv.Target.String()), Port: srv.Port, Priority: srv.Priority, Weight: srv.Weight})
	}
	byPriorityWeightSort(srvs)
	return []byte(cname.String()), moxierun.Clone(srvs), nil
}

func (r *Resolver) goLookupMX(ctx context.Context, name []byte) (rmX []*MX, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).goLookupMX called on nil"))
	}
	p, server, err4 := r.lookup(ctx, name, dnsmessage.TypeMX, nil)
	_ = p
	_ = server
	_ = err4
	if err4 != nil {
		return nil, err4
	}
	var mxs []*MX
	_ = mxs
	for {
		h, err3 := p.AnswerHeader()
		_ = h
		_ = err3
		if err3 == dnsmessage.ErrSectionDone {
			break
		}
		if err3 != nil {
			return nil, &DNSError{Err: moxierun.Lit("cannot unmarshal DNS message"), Name: []byte(name), Server: []byte(server)}
		}
		if h.Type != dnsmessage.TypeMX {
			if err1 := p.SkipAnswer(); err1 != nil {
				return nil, &DNSError{Err: moxierun.Lit("cannot unmarshal DNS message"), Name: []byte(name), Server: []byte(server)}
			}
			continue
		}
		mx, err2 := p.MXResource()
		_ = mx
		_ = err2
		if err2 != nil {
			return nil, &DNSError{Err: moxierun.Lit("cannot unmarshal DNS message"), Name: []byte(name), Server: []byte(server)}
		}
		mxs = moxierun.Push(mxs, &MX{Host: []byte(mx.MX.String()), Pref: mx.Pref})
	}
	byPrefSort(mxs)
	return moxierun.Clone(mxs), nil
}

func (r *Resolver) goLookupNS(ctx context.Context, name []byte) (rnS []*NS, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).goLookupNS called on nil"))
	}
	p, server, err4 := r.lookup(ctx, name, dnsmessage.TypeNS, nil)
	_ = p
	_ = server
	_ = err4
	if err4 != nil {
		return nil, err4
	}
	var nss []*NS
	_ = nss
	for {
		h, err3 := p.AnswerHeader()
		_ = h
		_ = err3
		if err3 == dnsmessage.ErrSectionDone {
			break
		}
		if err3 != nil {
			return nil, &DNSError{Err: moxierun.Lit("cannot unmarshal DNS message"), Name: []byte(name), Server: []byte(server)}
		}
		if h.Type != dnsmessage.TypeNS {
			if err1 := p.SkipAnswer(); err1 != nil {
				return nil, &DNSError{Err: moxierun.Lit("cannot unmarshal DNS message"), Name: []byte(name), Server: []byte(server)}
			}
			continue
		}
		ns, err2 := p.NSResource()
		_ = ns
		_ = err2
		if err2 != nil {
			return nil, &DNSError{Err: moxierun.Lit("cannot unmarshal DNS message"), Name: []byte(name), Server: []byte(server)}
		}
		nss = moxierun.Push(nss, &NS{Host: []byte(ns.NS.String())})
	}
	return moxierun.Clone(nss), nil
}

func (r *Resolver) goLookupTXT(ctx context.Context, name []byte) (rbyte [][]byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).goLookupTXT called on nil"))
	}
	p, server, err4 := r.lookup(ctx, name, dnsmessage.TypeTXT, nil)
	_ = p
	_ = server
	_ = err4
	if err4 != nil {
		return nil, err4
	}
	var txts [][]byte
	_ = txts
	for {
		h, err3 := p.AnswerHeader()
		_ = h
		_ = err3
		if err3 == dnsmessage.ErrSectionDone {
			break
		}
		if err3 != nil {
			return nil, &DNSError{Err: moxierun.Lit("cannot unmarshal DNS message"), Name: []byte(name), Server: []byte(server)}
		}
		if h.Type != dnsmessage.TypeTXT {
			if err1 := p.SkipAnswer(); err1 != nil {
				return nil, &DNSError{Err: moxierun.Lit("cannot unmarshal DNS message"), Name: []byte(name), Server: []byte(server)}
			}
			continue
		}
		txt, err2 := p.TXTResource()
		_ = txt
		_ = err2
		if err2 != nil {
			return nil, &DNSError{Err: moxierun.Lit("cannot unmarshal DNS message"), Name: []byte(name), Server: []byte(server)}
		}
		var n int32 = 0
		_ = n
		for _, s := range txt.TXT {
			_ = s
			n += int32(len(s))
		}
		txtJoin := make([]byte, 0, n)
		_ = txtJoin
		for _, s := range txt.TXT {
			_ = s
			txtJoin = moxierun.Push(txtJoin, s...)
		}
		if int32(len(txts)) == 0 {
			txts = make([][]byte, 0, 1)
		}
		txts = moxierun.Push(txts, txtJoin)
	}
	return moxierun.Clone(txts), nil
}

func parseCNAMEFromResources(resources []dnsmessage.Resource) (rs []byte, rerr error) {
	if int32(len(resources)) == 0 {
		return moxierun.Lit(""), errors.New(moxierun.Lit("no CNAME record received"))
	}
	c, ok := resources[0].Body.(*dnsmessage.CNAMEResource)
	_ = c
	_ = ok
	if !ok {
		return moxierun.Lit(""), errors.New(moxierun.Lit("could not parse CNAME record"))
	}
	return []byte(c.CNAME.String()), nil
}

//mxtogo:generated stringer
func (v protocolsDoneState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v servicesDoneState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v Resolver) String() string {
	return string(moxierun.Render(v))
}
