package net

import (
	"moxieout/errors"
	"moxieout/internal/bytealg"
	"moxieout/internal/stringslite"
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/runtime"
)

type resolverConf struct {
	netGo         bool
	netCgo        bool
	dnsDebugLevel int32
	preferCgo     bool
	goos          []byte
	mdnsTest      mdnsTest
}

type mdnsTest int32

const (
	mdnsFromSystem         mdnsTest = 0
	mdnsAssumeExists                = mdnsTest(1)
	mdnsAssumeDoesNotExist          = mdnsTest(2)
)

type confDoneState struct {
	done bool
}

var confDone = &confDoneState{}

var confVal *resolverConf

func systemConf() (rresolverConf *resolverConf) {
	if !confDone.done {
		confDone.done = true
		initConf()
	}
	return confVal
}

func initConf() {
	confVal = &resolverConf{goos: runtime.GOOS}
	initConfVal()
}

func debugLookupOrder(what []byte, name []byte, ret *hostLookupOrder) {
	r := *ret
	_ = r
	moxierun.Print(moxierun.Lit("go package net: "), what, moxierun.Lit("("), name, moxierun.Lit(") = "), r.String(), moxierun.Lit("\n"))
}

func debugConfValInit(dnsMode []byte) {
	if confVal.dnsDebugLevel > 1 {
		moxierun.Println(moxierun.Lit("go package net: confVal.netCgo ="), confVal.netCgo, moxierun.Lit(" netGo ="), confVal.netGo)
	}
	if !moxierun.BytesEqual([]byte(dnsMode), moxierun.Lit("go")) && !moxierun.BytesEqual([]byte(dnsMode), moxierun.Lit("cgo")) && int32(len(dnsMode)) != 0 {
		moxierun.Println(moxierun.Lit("go package net: GODEBUG=netdns contains an invalid dns mode, ignoring it"))
	}
	switch {
	case netGoBuildTag || !cgoAvailable:
		if moxierun.BytesEqual([]byte(dnsMode), moxierun.Lit("cgo")) {
			moxierun.Println(moxierun.Lit("go package net: ignoring GODEBUG=netdns=cgo as the binary was compiled without support for the cgo resolver"))
		} else {
			moxierun.Println(moxierun.Lit("go package net: using the Go DNS resolver"))
		}
	case netCgoBuildTag:
		if moxierun.BytesEqual([]byte(dnsMode), moxierun.Lit("go")) {
			moxierun.Println(moxierun.Lit("go package net: GODEBUG setting forcing use of the Go resolver"))
		} else {
			moxierun.Println(moxierun.Lit("go package net: using the cgo DNS resolver"))
		}
	default:
		if moxierun.BytesEqual([]byte(dnsMode), moxierun.Lit("go")) {
			moxierun.Println(moxierun.Lit("go package net: GODEBUG setting forcing use of the Go resolver"))
		} else if moxierun.BytesEqual([]byte(dnsMode), moxierun.Lit("cgo")) {
			moxierun.Println(moxierun.Lit("go package net: GODEBUG setting forcing use of the cgo resolver"))
		} else {
			moxierun.Println(moxierun.Lit("go package net: dynamic selection of DNS resolver"))
		}
	}
}

func initConfVal() {
	dnsMode, debugLevel := goDebugNetDNS()
	_ = dnsMode
	_ = debugLevel
	confVal.netGo = netGoBuildTag || moxierun.BytesEqual(dnsMode, moxierun.Lit("go"))
	confVal.netCgo = netCgoBuildTag || moxierun.BytesEqual(dnsMode, moxierun.Lit("cgo"))
	confVal.dnsDebugLevel = debugLevel
	if confVal.dnsDebugLevel > 0 {
		defer debugConfValInit(dnsMode)
	}

	confVal.preferCgo = false

	if !cgoAvailable {
		return
	}

	if goosPrefersCgo() {
		confVal.preferCgo = true
		return
	}

	switch {
	case moxierun.BytesEqual(runtime.GOOS, moxierun.Lit("js")):
		return
	}

	_, localDomainDefined := os.LookupEnv(moxierun.Lit("LOCALDOMAIN"))
	_ = localDomainDefined
	if localDomainDefined || int32(len(os.Getenv(moxierun.Lit("RES_OPTIONS")))) != 0 || int32(len(os.Getenv(moxierun.Lit("HOSTALIASES")))) != 0 {
		confVal.preferCgo = true
		return
	}
}

func goosPrefersCgo() (rok bool) { return false }

func (c *resolverConf) mustUseGoResolver(r *Resolver) (rok bool) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*resolverConf).mustUseGoResolver called on nil"))
	}
	if !cgoAvailable {
		return true
	}
	return c.netGo || r.preferGo()
}

func (c *resolverConf) addrLookupOrder(r *Resolver, addr []byte) (ret hostLookupOrder, dnsConf *dnsConfig) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*resolverConf).addrLookupOrder called on nil"))
	}
	if c.dnsDebugLevel > 1 {
		defer debugLookupOrder(moxierun.Lit("addrLookupOrder"), addr, &ret)
	}
	return c.lookupOrder(r, moxierun.Lit(""))
}

func (c *resolverConf) hostLookupOrder(r *Resolver, hostname []byte) (ret hostLookupOrder, dnsConf *dnsConfig) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*resolverConf).hostLookupOrder called on nil"))
	}
	if c.dnsDebugLevel > 1 {
		defer debugLookupOrder(moxierun.Lit("hostLookupOrder"), hostname, &ret)
	}
	return c.lookupOrder(r, hostname)
}

func (c *resolverConf) lookupOrder(r *Resolver, hostname []byte) (ret hostLookupOrder, dnsConf *dnsConfig) {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*resolverConf).lookupOrder called on nil"))
	}

	var fallbackOrder hostLookupOrder
	_ = fallbackOrder
	var canUseCgo bool
	_ = canUseCgo
	if c.mustUseGoResolver(r) {

		fallbackOrder = hostLookupFilesDNS
		canUseCgo = false
	} else if c.netCgo {

		return hostLookupCgo, nil
	} else if c.preferCgo {

		return hostLookupCgo, nil
	} else {

		if bytealg.IndexByteString(hostname, '\\') != -1 || bytealg.IndexByteString(hostname, '%') != -1 {

			return hostLookupCgo, nil
		}

		fallbackOrder = hostLookupCgo
		canUseCgo = true
	}

	dnsConf = getSystemDNSConfig()
	if canUseCgo && dnsConf.err != nil && !errors.Is(dnsConf.err, fs.ErrNotExist) && !errors.Is(dnsConf.err, fs.ErrPermission) {

		return hostLookupCgo, dnsConf
	}
	if canUseCgo && dnsConf.unknownOpt {

		return hostLookupCgo, dnsConf
	}

	hostname = stringslite.TrimSuffix(hostname, moxierun.Lit("."))
	nss := getSystemNSS()
	_ = nss
	srcs := nss.sources[string("hosts")]
	_ = srcs

	if errors.Is(nss.err, fs.ErrNotExist) || (nss.err == nil && int32(len(srcs)) == 0) {
		return hostLookupFilesDNS, dnsConf
	}
	if nss.err != nil {

		return fallbackOrder, dnsConf
	}
	var hasDNSSource bool
	_ = hasDNSSource
	var hasDNSSourceChecked bool
	_ = hasDNSSourceChecked
	var filesSource, dnsSource bool
	_ = filesSource
	_ = dnsSource
	var first []byte
	_ = first
	for __moxie_i, src := range srcs {
		_ = __moxie_i
		_ = src
		var i int32 = int32(__moxie_i)
		_ = i
		if moxierun.BytesEqual([]byte(src.source), moxierun.Lit("files")) || moxierun.BytesEqual([]byte(src.source), moxierun.Lit("dns")) {
			if canUseCgo && !src.standardCriteria() {

				return hostLookupCgo, dnsConf
			}
			if moxierun.BytesEqual([]byte(src.source), moxierun.Lit("files")) {
				filesSource = true
			} else {
				hasDNSSource = true
				hasDNSSourceChecked = true
				dnsSource = true
			}
			if int32(len(first)) == 0 {
				first = []byte(src.source)
			}
			continue
		}
		if canUseCgo {
			switch {
			case int32(len(hostname)) != 0 && moxierun.BytesEqual([]byte(src.source), moxierun.Lit("myhostname")):

				if isLocalhost(hostname) || isGateway(hostname) || isOutbound(hostname) {
					return hostLookupCgo, dnsConf
				}
				hn, err := os.Hostname()
				if err != nil || stringsEqualFold(hostname, hn) {
					return hostLookupCgo, dnsConf
				}
				continue
			case int32(len(hostname)) != 0 && stringslite.HasPrefix([]byte(src.source), moxierun.Lit("mdns")):
				if stringsHasSuffixFold(hostname, moxierun.Lit(".local")) {

					return hostLookupCgo, dnsConf
				}

				var haveMDNSAllow bool
				switch c.mdnsTest {
				case mdnsFromSystem:
					_, err := os.Stat(moxierun.Lit("/etc/mdns.allow"))
					if err != nil && !errors.Is(err, fs.ErrNotExist) {

						return hostLookupCgo, dnsConf
					}
					haveMDNSAllow = err == nil
				case mdnsAssumeExists:
					haveMDNSAllow = true
				case mdnsAssumeDoesNotExist:
					haveMDNSAllow = false
				}
				if haveMDNSAllow {
					return hostLookupCgo, dnsConf
				}
				continue
			default:

				return hostLookupCgo, dnsConf
			}
		}
		if !hasDNSSourceChecked {
			hasDNSSourceChecked = true
			for _, v := range moxierun.Reslice(srcs, int32(i+1), int32(len(srcs))) {
				_ = v
				if moxierun.BytesEqual([]byte(v.source), moxierun.Lit("dns")) {
					hasDNSSource = true
					break
				}
			}
		}

		if !hasDNSSource {
			dnsSource = true
			if int32(len(first)) == 0 {
				first = moxierun.Lit("dns")
			}
		}
	}

	switch {
	case filesSource && dnsSource:
		if moxierun.BytesEqual(first, moxierun.Lit("files")) {
			return hostLookupFilesDNS, dnsConf
		} else {
			return hostLookupDNSFiles, dnsConf
		}
	case filesSource:
		return hostLookupFiles, dnsConf
	case dnsSource:
		return hostLookupDNS, dnsConf
	}

	return fallbackOrder, dnsConf
}

func goDebugNetDNS() (dnsMode []byte, debugLevel int32) { return moxierun.Lit(""), 0 }

func isLocalhost(h []byte) (rok bool) {
	return stringsEqualFold(h, moxierun.Lit("localhost")) || stringsEqualFold(h, moxierun.Lit("localhost.localdomain")) || stringsHasSuffixFold(h, moxierun.Lit(".localhost")) || stringsHasSuffixFold(h, moxierun.Lit(".localhost.localdomain"))
}

func isGateway(h []byte) (rok bool) { return stringsEqualFold(h, moxierun.Lit("_gateway")) }

func isOutbound(h []byte) (rok bool) { return stringsEqualFold(h, moxierun.Lit("_outbound")) }

//mxtogo:generated stringer
func (v resolverConf) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v confDoneState) String() string {
	return string(moxierun.Render(v))
}
