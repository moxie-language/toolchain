package net

import (
	"moxieout/context"
	"moxieout/internal/bytealg"
	"moxieout/moxierun"
)

var readProtocolsDone bool

func initReadProtocols() {
	if readProtocolsDone {
		return
	}
	readProtocolsDone = true
	file1, err := open(moxierun.Lit("/etc/protocols"))
	_ = file1
	_ = err
	if err != nil {
		return
	}
	defer file1.close()
	for line, ok4 := file1.readLine(); ok4; line, ok4 = file1.readLine() {

		if i := bytealg.IndexByteString([]byte(line), '#'); i >= 0 {
			line = []byte(line[0:i])
		}
		f := getFields(line)
		_ = f
		if int32(len(f)) < 2 {
			continue
		}
		if proto, _, ok3 := dtoi(f[1]); ok3 {
			p := _protocols()
			_ = p
			if _, ok2 := p[string(f[0])]; !ok2 {
				p[string(f[0])] = proto
			}
			for _, alias := range moxierun.Reslice(f, int32(2), int32(len(f))) {
				_ = alias
				if _, ok1 := p[string(alias)]; !ok1 {
					p[string(alias)] = proto
				}
			}
		}
	}
}

func lookupProtocol(_ context.Context, name []byte) (rn int32, rerr error) {
	initReadProtocols()
	return lookupProtocolMap(name)
}

func (r *Resolver) lookupHost(ctx context.Context, host []byte) (addrs [][]byte, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).lookupHost called on nil"))
	}
	order, conf1 := func() (hostLookupOrder, *dnsConfig) {
		__moxie_recv := systemConf()
		_ = __moxie_recv
		return __moxie_recv.hostLookupOrder(r, host)
	}()
	_ = order
	_ = conf1
	if order == hostLookupCgo {
		addrs, err = cgoLookupHost(ctx, host)
	} else {
		addrs, err = r.goLookupHostOrder(ctx, host, order, conf1)
	}

	if int32(len(addrs)) == 0 {
		if raw := rawLookupHost(host); int32(len(raw)) > 0 {
			return moxierun.Clone(raw), nil
		}
	}
	return addrs, err
}

func (r *Resolver) lookupIP(ctx context.Context, network []byte, host []byte) (addrs []IPAddr, err error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).lookupIP called on nil"))
	}
	order, conf1 := func() (hostLookupOrder, *dnsConfig) {
		__moxie_recv := systemConf()
		_ = __moxie_recv
		return __moxie_recv.hostLookupOrder(r, host)
	}()
	_ = order
	_ = conf1
	if order == hostLookupCgo {
		return cgoLookupIP(ctx, network, host)
	}
	ips, _, err := r.goLookupIPCNAMEOrder(ctx, network, host, order, conf1)
	_ = ips
	_ = err
	return moxierun.Clone(ips), err
}

func (r *Resolver) lookupPort(ctx context.Context, network []byte, service []byte) (rn int32, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).lookupPort called on nil"))
	}

	if !func() bool {
		__moxie_recv := systemConf()
		_ = __moxie_recv
		return __moxie_recv.mustUseGoResolver(r)
	}() {
		port2, err2 := cgoLookupPort(ctx, network, service)
		_ = port2
		_ = err2
		if err2 != nil {

			if port1, err1 := goLookupPort(network, service); err1 == nil {
				return port1, nil
			}
		}
		return port2, err2
	}
	return goLookupPort(network, service)
}

func (r *Resolver) lookupCNAME(ctx context.Context, name []byte) (rb []byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).lookupCNAME called on nil"))
	}
	order, conf1 := func() (hostLookupOrder, *dnsConfig) {
		__moxie_recv := systemConf()
		_ = __moxie_recv
		return __moxie_recv.hostLookupOrder(r, name)
	}()
	_ = order
	_ = conf1
	if order == hostLookupCgo {
		if cname, err, ok := cgoLookupCNAME(ctx, name); ok {
			return []byte(cname), err
		}
	}
	return r.goLookupCNAME(ctx, name, order, conf1)
}

func (r *Resolver) lookupSRV(ctx context.Context, service []byte, proto []byte, name []byte) (rb []byte, rsRV []*SRV, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).lookupSRV called on nil"))
	}
	return r.goLookupSRV(ctx, service, proto, name)
}

func (r *Resolver) lookupMX(ctx context.Context, name []byte) (rmX []*MX, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).lookupMX called on nil"))
	}
	return r.goLookupMX(ctx, name)
}

func (r *Resolver) lookupNS(ctx context.Context, name []byte) (rnS []*NS, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).lookupNS called on nil"))
	}
	return r.goLookupNS(ctx, name)
}

func (r *Resolver) lookupTXT(ctx context.Context, name []byte) (rbyte [][]byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).lookupTXT called on nil"))
	}
	return r.goLookupTXT(ctx, name)
}

func (r *Resolver) lookupAddr(ctx context.Context, addr []byte) (rbyte [][]byte, rerr error) {
	if r == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*Resolver).lookupAddr called on nil"))
	}
	order, conf1 := func() (hostLookupOrder, *dnsConfig) {
		__moxie_recv := systemConf()
		_ = __moxie_recv
		return __moxie_recv.addrLookupOrder(r, addr)
	}()
	_ = order
	_ = conf1
	if order == hostLookupCgo {
		return cgoLookupPTR(ctx, addr)
	}
	return r.goLookupPTR(ctx, addr, order, conf1)
}
