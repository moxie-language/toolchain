package net

import (
	"moxieout/context"
	"moxieout/errors"
	"moxieout/internal/bytealg"
	"moxieout/internal/itoa"
	"moxieout/internal/stringslite"
	"moxieout/io"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/time"

	"moxieout/x/net/dns/dnsmessage"
)

var useTCPOnly = true

var useUDPOrTCP = false

var maxDNSPacketSize int32 = 1232

func errServerTemporarilyMisbehaving() (rerr error) {
	return &temporaryError{moxierun.Lit("server misbehaving")}
}

func newRequest(q dnsmessage.Question, ad bool) (id uint16, udpReq []byte, tcpReq []byte, err error) {
	id = uint16(randInt())
	b := dnsmessage.NewBuilder(make([]byte, 2, 514), dnsmessage.Header{ID: id, RecursionDesired: true, AuthenticData: ad})
	_ = b
	if err5 := b.StartQuestions(); err5 != nil {
		return 0, nil, nil, err5
	}
	if err4 := b.Question(q); err4 != nil {
		return 0, nil, nil, err4
	}

	if err3 := b.StartAdditionals(); err3 != nil {
		return 0, nil, nil, err3
	}
	var rh dnsmessage.ResourceHeader
	_ = rh
	if err2 := rh.SetEDNS0(maxDNSPacketSize, dnsmessage.RCodeSuccess, false); err2 != nil {
		return 0, nil, nil, err2
	}
	if err1 := b.OPTResource(rh, dnsmessage.OPTResource{}); err1 != nil {
		return 0, nil, nil, err1
	}
	tcpReq, err = b.Finish()
	if err != nil {
		return 0, nil, nil, err
	}
	udpReq = moxierun.Reslice(tcpReq, int32(2), int32(len(tcpReq)))
	var l int32 = int32(len(tcpReq)) - 2
	_ = l
	tcpReq[0] = byte(l >> 8)
	tcpReq[1] = byte(l)
	return id, []byte(udpReq), []byte(tcpReq), nil
}

func checkResponse(reqID uint16, reqQues dnsmessage.Question, respHdr dnsmessage.Header, respQues dnsmessage.Question) (rok bool) {
	if !respHdr.Response {
		return false
	}
	if reqID != respHdr.ID {
		return false
	}
	if reqQues.Type != respQues.Type || reqQues.Class != respQues.Class || !equalASCIIName(reqQues.Name, respQues.Name) {
		return false
	}
	return true
}

func dnsPacketRoundTrip(c Conn, id uint16, query dnsmessage.Question, b []byte) (rparser dnsmessage.Parser, rheader dnsmessage.Header, rerr error) {
	if _, err := c.Write(b); err != nil {
		return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, err
	}
	b = make([]byte, maxDNSPacketSize)
	for {
		n, err := c.Read(b)
		_ = n
		_ = err
		if err != nil {
			return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, err
		}
		var p dnsmessage.Parser
		_ = p

		h, err := p.Start(moxierun.Reslice(b, int32(0), int32(n)))
		_ = h
		_ = err
		if err != nil {
			continue
		}
		q, err := p.Question()
		_ = q
		_ = err
		if err != nil || !checkResponse(id, query, h, q) {
			continue
		}
		return moxierun.Clone(p), h, nil
	}
	panic("moxie: unreachable")
}

func dnsStreamRoundTrip(c Conn, id uint16, query dnsmessage.Question, b []byte) (rparser dnsmessage.Parser, rheader dnsmessage.Header, rerr error) {
	if _, err5 := c.Write(b); err5 != nil {
		return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, err5
	}
	b = make([]byte, 1280)
	if _, err4 := io.ReadFullIntoN(c, b, 0, 2); err4 != nil {
		return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, err4
	}
	l := int32(b[0])<<8 | int32(b[1])
	_ = l
	if l > int32(len(b)) {
		b = make([]byte, l)
	}
	n, err3 := io.ReadFullIntoN(c, b, 0, l)
	_ = n
	_ = err3
	if err3 != nil {
		return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, err3
	}
	var p dnsmessage.Parser
	_ = p
	h, err2 := p.Start(moxierun.Reslice(b, int32(0), int32(n)))
	_ = h
	_ = err2
	if err2 != nil {
		return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, errCannotUnmarshalDNSMessage
	}
	q, err1 := p.Question()
	_ = q
	_ = err1
	if err1 != nil {
		return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, errCannotUnmarshalDNSMessage
	}
	if !checkResponse(id, query, h, q) {
		return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, errInvalidDNSResponse
	}
	return moxierun.Clone(p), h, nil
}

func (r *Resolver) exchange(ctx context.Context, server []byte, q dnsmessage.Question, timeout time.Duration, useTCP bool, ad bool) (rparser dnsmessage.Parser, rheader dnsmessage.Header, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).exchange called on nil"))
	}
	q.Class = dnsmessage.ClassINET
	id, udpReq, tcpReq, err3 := newRequest(q, ad)
	_ = id
	_ = udpReq
	_ = tcpReq
	_ = err3
	if err3 != nil {
		return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, errCannotMarshalDNSMessage
	}
	var networks [][]byte
	_ = networks
	if useTCP {
		networks = [][]byte{moxierun.Lit("tcp")}
	} else {
		networks = [][]byte{moxierun.Lit("udp"), moxierun.Lit("tcp")}
	}
	for _, network := range networks {
		_ = network
		p1, h1, retry, err4 := r.exchangeOne(ctx, server, q, id, udpReq, tcpReq, timeout, network)
		_ = p1
		_ = h1
		_ = retry
		_ = err4
		if err4 != nil {
			return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, err4
		}
		if retry {
			continue
		}
		return moxierun.Clone(p1), h1, nil
	}
	return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, errNoAnswerFromDNSServer
}

func (r *Resolver) exchangeOne(ctx context.Context, server []byte, q dnsmessage.Question, id uint16, udpReq []byte, tcpReq []byte, timeout time.Duration, network []byte) (p dnsmessage.Parser, h dnsmessage.Header, retry bool, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).exchangeOne called on nil"))
	}
	ctx1, cancel := context.WithDeadline(ctx, func() time.Time {
		__moxie_recv := time.Now()
		_ = __moxie_recv
		return __moxie_recv.Add(timeout)
	}())
	_ = ctx1
	_ = cancel
	defer cancel.Cancel()
	c, err2 := r.dial(ctx1, network, server)
	_ = c
	_ = err2
	if err2 != nil {
		return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, false, err2
	}
	if d, ok := ctx1.Deadline(); ok && !d.IsZero() {
		c.SetDeadline(d)
	}
	if _, ok := c.(PacketConn); ok {
		p, h, err2 = dnsPacketRoundTrip(c, id, q, udpReq)
	} else {
		p, h, err2 = dnsStreamRoundTrip(c, id, q, tcpReq)
	}
	c.Close()
	if err2 != nil {
		return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, false, mapErr(err2)
	}
	if err1 := p.SkipQuestion(); err1 != dnsmessage.ErrSectionDone {
		return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, false, errInvalidDNSResponse
	}

	if h.Truncated && moxierun.BytesEqual([]byte(network), moxierun.Lit("udp")) {
		return moxierun.Clone(dnsmessage.Parser{}), dnsmessage.Header{}, true, nil
	}
	return moxierun.Clone(p), h, false, nil
}

func checkHeader(p *dnsmessage.Parser, h dnsmessage.Header) (rerr error) {
	rcode, hasAdd := extractExtendedRCode(*p, h)
	_ = rcode
	_ = hasAdd
	if rcode == dnsmessage.RCodeNameError {
		return errNoSuchHost()
	}
	_, err := p.AnswerHeader()
	_ = err
	if err != nil && err != dnsmessage.ErrSectionDone {
		return errCannotUnmarshalDNSMessage
	}

	if rcode == dnsmessage.RCodeSuccess && !h.Authoritative && !h.RecursionAvailable && err == dnsmessage.ErrSectionDone && !hasAdd {
		return errLameReferral
	}
	if rcode != dnsmessage.RCodeSuccess && rcode != dnsmessage.RCodeNameError {

		if rcode == dnsmessage.RCodeServerFailure {
			return errServerTemporarilyMisbehaving()
		}
		return errServerMisbehaving
	}
	return nil
}

func skipToAnswer(p *dnsmessage.Parser, qtype dnsmessage.Type) (rerr error) {
	for {
		h, err2 := p.AnswerHeader()
		_ = h
		_ = err2
		if err2 == dnsmessage.ErrSectionDone {
			return errNoSuchHost()
		}
		if err2 != nil {
			return errCannotUnmarshalDNSMessage
		}
		if h.Type == qtype {
			return nil
		}
		if err1 := p.SkipAnswer(); err1 != nil {
			return errCannotUnmarshalDNSMessage
		}
	}
	panic("moxie: unreachable")
}

func extractExtendedRCode(p dnsmessage.Parser, hdr dnsmessage.Header) (rrCode dnsmessage.RCode, rok bool) {
	p.SkipAllAnswers()
	p.SkipAllAuthorities()
	hasAdd := false
	_ = hasAdd
	for {
		ahdr, err2 := p.AdditionalHeader()
		_ = ahdr
		_ = err2
		if err2 != nil {
			return hdr.RCode, hasAdd
		}
		hasAdd = true
		if ahdr.Type == dnsmessage.TypeOPT {
			return ahdr.ExtendedRCode(hdr.RCode), hasAdd
		}
		if err1 := p.SkipAdditional(); err1 != nil {
			return hdr.RCode, hasAdd
		}
	}
	panic("moxie: unreachable")
}

func (r *Resolver) tryOneName(ctx context.Context, cfg *dnsConfig, name []byte, qtype dnsmessage.Type) (rparser dnsmessage.Parser, rs []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).tryOneName called on nil"))
	}
	var lastErr error
	_ = lastErr
	serverOffset := cfg.serverOffset()
	_ = serverOffset
	sLen := uint32(int32(len(cfg.servers)))
	_ = sLen
	n, err4 := dnsmessage.NewName([]byte(name))
	_ = n
	_ = err4
	if err4 != nil {
		return moxierun.Clone(dnsmessage.Parser{}), moxierun.Lit(""), &DNSError{Err: []byte(errCannotMarshalDNSMessage.Error()), Name: []byte(name)}
	}
	q := dnsmessage.Question{Name: n, Type: qtype, Class: dnsmessage.ClassINET}
	_ = q
	for i := int32(0); i < cfg.attempts; i++ {
		for j := uint32(0); j < sLen; j++ {
			server := cfg.servers[(serverOffset+j)%sLen]
			_ = server
			p, h, err3 := r.exchange(ctx, server, q, cfg.timeout, cfg.useTCP, cfg.trustAD)
			_ = p
			_ = h
			_ = err3
			if err3 != nil {
				dnsErr := newDNSError(err3, name, server)
				_ = dnsErr

				if _, ok := err3.(*OpError); ok {
					dnsErr.IsTemporary = true
				}
				lastErr = dnsErr
				continue
			}
			if err2 := checkHeader(&p, h); err2 != nil {
				if moxierun.BytesEqual([]byte(err2.Error()), moxierun.Lit("no such host")) {

					return moxierun.Clone(p), []byte(server), newDNSError(errNoSuchHost(), name, server)
				}
				lastErr = newDNSError(err2, name, server)
				continue
			}
			if err1 := skipToAnswer(&p, qtype); err1 != nil {
				if moxierun.BytesEqual([]byte(err1.Error()), moxierun.Lit("no such host")) {

					return moxierun.Clone(p), []byte(server), newDNSError(errNoSuchHost(), name, server)
				}
				lastErr = newDNSError(err1, name, server)
				continue
			}
			return moxierun.Clone(p), []byte(server), nil
		}
	}
	return moxierun.Clone(dnsmessage.Parser{}), moxierun.Lit(""), lastErr
}

type resolverConfig struct {
	initDone bool
	ch       chan struct {
	}
	lastChecked time.Time
	dnsConfig   *dnsConfig
}

var resolvConf resolverConfig

func getSystemDNSConfig() (rdnsConfig *dnsConfig) {
	resolvConf.tryUpdate(moxierun.Lit("/etc/resolv.conf"))
	return resolvConf.dnsConfig
}

func (conf *resolverConfig) init() {
	if conf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*resolverConfig).init called on nil"))
	}

	conf.dnsConfig = dnsReadConfig(moxierun.Lit("/etc/resolv.conf"))
	conf.lastChecked = time.Now()

	conf.ch = make(chan struct {
	}, 1)
}

func (conf *resolverConfig) tryUpdate(name []byte) {
	if conf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*resolverConfig).tryUpdate called on nil"))
	}
	if !conf.initDone {
		conf.initDone = true
		conf.init()
	}
	if conf.dnsConfig.noReload {
		return
	}

	if !conf.tryAcquireSema() {
		return
	}
	defer conf.releaseSema()
	now := time.Now()
	_ = now
	if conf.lastChecked.After(now.Add(-5 * time.Second)) {
		return
	}
	conf.lastChecked = now
	var mtime time.Time
	_ = mtime
	if fi, err := os.Stat(name); err == nil {
		mtime = fi.ModTime()
	}
	if mtime.Equal(conf.dnsConfig.mtime) {
		return
	}
	dnsConf := dnsReadConfig(name)
	_ = dnsConf
	conf.dnsConfig = dnsConf
}

func (conf *resolverConfig) tryAcquireSema() (rok bool) {
	if conf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*resolverConfig).tryAcquireSema called on nil"))
	}
	{
		__moxie_fired := false
		_ = __moxie_fired
		{
			select {
			case conf.ch <- struct {
			}{}:
				return true
				__moxie_fired = true
			default:
			}
			if !__moxie_fired {
				{

					return false
				}
			}
		}
	}
	panic("moxie: unreachable")

}

func (conf *resolverConfig) releaseSema() {
	if conf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*resolverConfig).releaseSema called on nil"))
	}
	<-conf.ch
}

func (r *Resolver) lookup(ctx context.Context, name []byte, qtype dnsmessage.Type, conf *dnsConfig) (rparser dnsmessage.Parser, rs []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).lookup called on nil"))
	}
	if !isDomainName(name) {

		return moxierun.Clone(dnsmessage.Parser{}), moxierun.Lit(""), newDNSError(errNoSuchHost(), name, moxierun.Lit(""))
	}
	if conf == nil {
		conf = getSystemDNSConfig()
	}
	var (
		p      dnsmessage.Parser
		server []byte
		err    error
	)
	_ = p
	_ = server
	_ = err

	for _, fqdn := range conf.nameList(name) {
		_ = fqdn
		p, server, err = r.tryOneName(ctx, conf, fqdn, qtype)
		if err == nil {
			break
		}
		if nerr, ok := err.(Error); ok && nerr.Temporary() && r.strictErrors() {

			break
		}
	}
	if err == nil {
		return moxierun.Clone(p), []byte(server), nil
	}
	if err1, ok := err.(*DNSError); ok {

		err1.Name = []byte(name)
	}
	return moxierun.Clone(dnsmessage.Parser{}), moxierun.Lit(""), err
}

func avoidDNS(name []byte) (rok bool) {
	if int32(len(name)) == 0 {
		return true
	}
	name = stringslite.TrimSuffix([]byte(name), moxierun.Lit("."))
	return stringsHasSuffixFold(name, moxierun.Lit(".onion"))
}

func (conf *dnsConfig) nameList(name []byte) (rbyte [][]byte) {
	if conf == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*dnsConfig).nameList called on nil"))
	}
	var l int32 = int32(len(name))
	_ = l
	rooted := l > 0 && name[l-1] == '.'
	_ = rooted
	if l > 254 || l == 254 && !rooted {
		return nil
	}

	if rooted {
		if avoidDNS(name) {
			return nil
		}
		return [][]byte{[]byte(name)}
	}
	hasNdots := bytealg.CountString([]byte(name), '.') >= conf.ndots
	_ = hasNdots
	name = moxierun.Concat([]byte(name), moxierun.Lit("."))
	l++

	names := make([][]byte, 0, 1+int32(len(conf.search)))
	_ = names

	if hasNdots && !avoidDNS(name) {
		names = moxierun.Push(names, []byte(name))
	}

	for _, suffix := range conf.search {
		_ = suffix
		fqdn := moxierun.Concat([]byte(name), []byte(suffix))
		_ = fqdn
		if !avoidDNS(fqdn) && int32(len(fqdn)) <= 254 {
			names = moxierun.Push(names, fqdn)
		}
	}

	if !hasNdots && !avoidDNS(name) {
		names = moxierun.Push(names, []byte(name))
	}
	return names
}

type hostLookupOrder int32

const (
	hostLookupCgo      hostLookupOrder = 0
	hostLookupFilesDNS                 = hostLookupOrder(1)
	hostLookupDNSFiles                 = hostLookupOrder(2)
	hostLookupFiles                    = hostLookupOrder(3)
	hostLookupDNS                      = hostLookupOrder(4)
)

func _lookupOrderName() (rm map[hostLookupOrder][]byte) {
	return map[hostLookupOrder][]byte{0: moxierun.Lit("cgo"), hostLookupOrder(1): moxierun.Lit("files,dns"), hostLookupOrder(2): moxierun.Lit("dns,files"), hostLookupOrder(3): moxierun.Lit("files"), hostLookupOrder(4): moxierun.Lit("dns")}
}

func (o hostLookupOrder) String() (rs string) {
	m := _lookupOrderName()
	_ = m
	if s, ok := m[o]; ok {
		return string(s)
	}
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("hostLookupOrder="), []byte(itoa.Itoa(int32(o))), moxierun.Lit("??")}))
}

func (r *Resolver) goLookupHostOrder(ctx context.Context, name []byte, order hostLookupOrder, conf *dnsConfig) (addrs [][]byte, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).goLookupHostOrder called on nil"))
	}
	if order == hostLookupFilesDNS || order == hostLookupFiles {

		addrs, _ = lookupStaticHost(name)
		if int32(len(addrs)) > 0 {
			return addrs, err
		}
		if order == hostLookupFiles {
			return nil, newDNSError(errNoSuchHost(), name, moxierun.Lit(""))
		}
	}
	ips, _, err := r.goLookupIPCNAMEOrder(ctx, moxierun.Lit("ip"), name, order, conf)
	_ = ips
	_ = err
	if err != nil {

		if raw := rawLookupHost(name); int32(len(raw)) > 0 {
			return moxierun.Clone(raw), nil
		}
		return addrs, err
	}
	addrs = make([][]byte, 0, int32(len(ips)))
	for _, ip := range ips {
		_ = ip
		addrs = moxierun.Push(addrs, []byte(ip.String()))
	}
	return addrs, err
}

func goLookupIPFiles(name []byte) (addrs []IPAddr, canonical []byte) {
	addr2, canonical := lookupStaticHost(name)
	_ = addr2
	_ = canonical
	for _, haddr2 := range addr2 {
		_ = haddr2
		haddr1, zone := splitHostZone(haddr2)
		_ = haddr1
		_ = zone
		if ip := ParseIP(haddr1); !moxierun.BytesEqual(ip, nil) {
			addr1 := IPAddr{IP: ip, Zone: zone}
			_ = addr1
			addrs = moxierun.Push(addrs, addr1)
		}
	}
	sortByRFC6724(addrs)
	return moxierun.Clone(addrs), []byte(canonical)
}

func (r *Resolver) goLookupIP(ctx context.Context, network []byte, host []byte, order hostLookupOrder, conf *dnsConfig) (addrs []IPAddr, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).goLookupIP called on nil"))
	}
	addrs, _, err = r.goLookupIPCNAMEOrder(ctx, network, host, order, conf)
	return addrs, err
}

func (r *Resolver) goLookupIPCNAMEOrder(ctx context.Context, network []byte, name []byte, order hostLookupOrder, conf *dnsConfig) (addrs []IPAddr, cname dnsmessage.Name, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).goLookupIPCNAMEOrder called on nil"))
	}
	if order == hostLookupFilesDNS || order == hostLookupFiles {
		var canonical []byte
		_ = canonical
		addrs, canonical = goLookupIPFiles(name)
		if int32(len(addrs)) > 0 {
			var err7 error
			_ = err7
			cname, err7 = dnsmessage.NewName([]byte(canonical))
			if err7 != nil {
				return nil, moxierun.Clone(dnsmessage.Name{}), err7
			}
			return moxierun.Clone(addrs), moxierun.Clone(cname), nil
		}
		if order == hostLookupFiles {
			return nil, moxierun.Clone(dnsmessage.Name{}), newDNSError(errNoSuchHost(), name, moxierun.Lit(""))
		}
	}
	if !isDomainName(name) {

		return nil, moxierun.Clone(dnsmessage.Name{}), newDNSError(errNoSuchHost(), name, moxierun.Lit(""))
	}
	type result struct {
		p      dnsmessage.Parser
		server []byte
		error
	}

	if conf == nil {
		conf = getSystemDNSConfig()
	}
	qtypes := []dnsmessage.Type{dnsmessage.TypeA, dnsmessage.TypeAAAA}
	_ = qtypes
	if moxierun.BytesEqual([]byte(network), moxierun.Lit("CNAME")) {
		qtypes = moxierun.Push(qtypes, dnsmessage.TypeCNAME)
	}
	switch ipVersion(network) {
	case '4':
		qtypes = []dnsmessage.Type{dnsmessage.TypeA}
	case '6':
		qtypes = []dnsmessage.Type{dnsmessage.TypeAAAA}
	}

	var lastErr2 error
	_ = lastErr2
	for _, fqdn := range conf.nameList(name) {
		_ = fqdn
		hitStrictError := false
		_ = hitStrictError
		for _, qtype := range qtypes {
			_ = qtype
			p, server, rerr := r.tryOneName(ctx, conf, fqdn, qtype)
			_ = p
			_ = server
			_ = rerr
			res := result{p, []byte(server), rerr}
			_ = res
			if res.error != nil {
				if nerr, ok := res.error.(Error); ok && nerr.Temporary() && r.strictErrors() {

					hitStrictError = true
					lastErr2 = res.error
				} else if lastErr2 == nil || moxierun.BytesEqual(fqdn, moxierun.Concat([]byte(name), moxierun.Lit("."))) {

					lastErr2 = res.error
				}
				continue
			}

		loop:
			for {
				h, err6 := res.p.AnswerHeader()
				_ = h
				_ = err6
				if err6 != nil && err6 != dnsmessage.ErrSectionDone {
					lastErr2 = &DNSError{Err: []byte(errCannotUnmarshalDNSMessage.Error()), Name: []byte(name), Server: []byte(res.server)}
				}
				if err6 != nil {
					break
				}
				switch h.Type {
				case dnsmessage.TypeA:
					a, err4 := res.p.AResource()
					if err4 != nil {
						lastErr2 = &DNSError{Err: []byte(errCannotUnmarshalDNSMessage.Error()), Name: []byte(name), Server: []byte(res.server)}
						break loop
					}
					addrs = moxierun.Push(addrs, IPAddr{IP: IP(a.A)})
					if cname.Length == 0 && h.Name.Length != 0 {
						cname = h.Name
					}
				case dnsmessage.TypeAAAA:
					aaaa, err3 := res.p.AAAAResource()
					if err3 != nil {
						lastErr2 = &DNSError{Err: []byte(errCannotUnmarshalDNSMessage.Error()), Name: []byte(name), Server: []byte(res.server)}
						break loop
					}
					addrs = moxierun.Push(addrs, IPAddr{IP: IP(aaaa.AAAA)})
					if cname.Length == 0 && h.Name.Length != 0 {
						cname = h.Name
					}
				case dnsmessage.TypeCNAME:
					c, err2 := res.p.CNAMEResource()
					if err2 != nil {
						lastErr2 = &DNSError{Err: []byte(errCannotUnmarshalDNSMessage.Error()), Name: []byte(name), Server: []byte(res.server)}
						break loop
					}
					if cname.Length == 0 && c.CNAME.Length > 0 {
						cname = c.CNAME
					}
				default:
					if err1 := res.p.SkipAnswer(); err1 != nil {
						lastErr2 = &DNSError{Err: []byte(errCannotUnmarshalDNSMessage.Error()), Name: []byte(name), Server: []byte(res.server)}
						break loop
					}
					continue
				}
			}
		}
		if hitStrictError {

			addrs = nil
			break
		}
		if int32(len(addrs)) > 0 || moxierun.BytesEqual([]byte(network), moxierun.Lit("CNAME")) && cname.Length > 0 {
			break
		}
	}
	if lastErr1, ok := lastErr2.(*DNSError); ok {

		lastErr1.Name = []byte(name)
	}
	sortByRFC6724(addrs)
	if int32(len(addrs)) == 0 && !(moxierun.BytesEqual([]byte(network), moxierun.Lit("CNAME")) && cname.Length > 0) {
		if order == hostLookupDNSFiles {
			var canonical []byte
			_ = canonical
			addrs, canonical = goLookupIPFiles(name)
			if int32(len(addrs)) > 0 {
				var err5 error
				_ = err5
				cname, err5 = dnsmessage.NewName([]byte(canonical))
				if err5 != nil {
					return nil, moxierun.Clone(dnsmessage.Name{}), err5
				}
				return moxierun.Clone(addrs), moxierun.Clone(cname), nil
			}
		}
		if lastErr2 != nil {
			return nil, moxierun.Clone(dnsmessage.Name{}), lastErr2
		}
	}
	return moxierun.Clone(addrs), moxierun.Clone(cname), nil
}

func (r *Resolver) goLookupCNAME(ctx context.Context, host []byte, order hostLookupOrder, conf *dnsConfig) (rs []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).goLookupCNAME called on nil"))
	}
	_, cname, err := r.goLookupIPCNAMEOrder(ctx, moxierun.Lit("CNAME"), host, order, conf)
	_ = cname
	_ = err
	return []byte(cname.String()), err
}

func (r *Resolver) goLookupPTR(ctx context.Context, addr []byte, order hostLookupOrder, conf *dnsConfig) (rbyte [][]byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).goLookupPTR called on nil"))
	}
	if order == hostLookupFiles || order == hostLookupFilesDNS {
		names := lookupStaticAddr(addr)
		_ = names
		if int32(len(names)) > 0 {
			return moxierun.Clone(names), nil
		}
		if order == hostLookupFiles {
			return nil, newDNSError(errNoSuchHost(), addr, moxierun.Lit(""))
		}
	}
	arpa, err5 := reverseaddr(addr)
	_ = arpa
	_ = err5
	if err5 != nil {
		return nil, err5
	}
	p, server, err4 := r.lookup(ctx, arpa, dnsmessage.TypePTR, conf)
	_ = p
	_ = server
	_ = err4
	if err4 != nil {
		if dnsErr, ok := err4.(*DNSError); ok && dnsErr.IsNotFound {
			if order == hostLookupDNSFiles {
				names := lookupStaticAddr(addr)
				_ = names
				if int32(len(names)) > 0 {
					return moxierun.Clone(names), nil
				}
			}
		}
		return nil, err4
	}
	var ptrs [][]byte
	_ = ptrs
	for {
		h, err3 := p.AnswerHeader()
		_ = h
		_ = err3
		if err3 == dnsmessage.ErrSectionDone {
			break
		}
		if err3 != nil {
			return nil, &DNSError{Err: []byte(errCannotUnmarshalDNSMessage.Error()), Name: []byte(addr), Server: []byte(server)}
		}
		if h.Type != dnsmessage.TypePTR {
			err1 := p.SkipAnswer()
			_ = err1
			if err1 != nil {
				return nil, &DNSError{Err: []byte(errCannotUnmarshalDNSMessage.Error()), Name: []byte(addr), Server: []byte(server)}
			}
			continue
		}
		ptr, err2 := p.PTRResource()
		_ = ptr
		_ = err2
		if err2 != nil {
			return nil, &DNSError{Err: []byte(errCannotUnmarshalDNSMessage.Error()), Name: []byte(addr), Server: []byte(server)}
		}
		ptrs = moxierun.Push(ptrs, []byte(ptr.PTR.String()))
	}
	return moxierun.Clone(ptrs), nil
}

var ErrWriteToConnected error

var errCannotMarshalDNSMessage error

var errCannotUnmarshalDNSMessage error

var errInvalidDNSResponse error

var errInvalidInterface error

var errInvalidInterfaceIndex error

var errInvalidInterfaceName error

var errLameReferral error

var errMissingAddress error

var errNoAnswerFromDNSServer error

var errNoSuchInterface error

var errNoSuchMulticastInterface error

var errNoSuitableAddress error

var errServerMisbehaving error

func init() {
	flagNamesTbl = [][]byte{moxierun.Lit("up"), moxierun.Lit("broadcast"), moxierun.Lit("loopback"), moxierun.Lit("pointtopoint"), moxierun.Lit("multicast"), moxierun.Lit("running")}
	defaultNSTbl = [][]byte{moxierun.Lit("127.0.0.1:53"), moxierun.Lit("[::1]:53")}
	v4InV6Prefix = []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff}
	errInvalidInterface = errors.New(moxierun.Lit("invalid network interface"))
	errInvalidInterfaceIndex = errors.New(moxierun.Lit("invalid network interface index"))
	errInvalidInterfaceName = errors.New(moxierun.Lit("invalid network interface name"))
	errNoSuchInterface = errors.New(moxierun.Lit("no such network interface"))
	errNoSuchMulticastInterface = errors.New(moxierun.Lit("no such multicast network interface"))
	errLameReferral = errors.New(moxierun.Lit("lame referral"))
	errCannotUnmarshalDNSMessage = errors.New(moxierun.Lit("cannot unmarshal DNS message"))
	errCannotMarshalDNSMessage = errors.New(moxierun.Lit("cannot marshal DNS message"))
	errServerMisbehaving = errors.New(moxierun.Lit("server misbehaving"))
	errInvalidDNSResponse = errors.New(moxierun.Lit("invalid DNS response"))
	errNoAnswerFromDNSServer = errors.New(moxierun.Lit("no answer from DNS server"))
	errNoSuitableAddress = errors.New(moxierun.Lit("no suitable address found"))
	errMissingAddress = errors.New(moxierun.Lit("missing address"))
	ErrWriteToConnected = errors.New(moxierun.Lit("use of WriteTo with pre-connected connection"))
}

//mxtogo:generated stringer
func (v resolverConfig) String() string {
	return string(moxierun.Render(v))
}
