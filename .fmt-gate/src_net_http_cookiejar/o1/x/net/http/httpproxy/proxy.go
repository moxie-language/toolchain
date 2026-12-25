package httpproxy

import (
	"moxieout/bytes"
	"moxieout/errors"
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/net"
	"moxieout/net/netip"
	"moxieout/net/url"
	"moxieout/os"
	"moxieout/unicode/utf8"

	"moxieout/x/net/idna"
)

type Config struct {
	HTTPProxy  []byte
	HTTPSProxy []byte
	NoProxy    []byte
	CGI        bool
}

type config struct {
	Config
	httpsProxy     *url.URL
	httpProxy      *url.URL
	ipMatchers     []matcher
	domainMatchers []matcher
}

func FromEnvironment() (out *Config) {
	return &Config{HTTPProxy: getEnvAny(moxierun.Lit("HTTP_PROXY"), moxierun.Lit("http_proxy")), HTTPSProxy: getEnvAny(moxierun.Lit("HTTPS_PROXY"), moxierun.Lit("https_proxy")), NoProxy: getEnvAny(moxierun.Lit("NO_PROXY"), moxierun.Lit("no_proxy")), CGI: int32(len(os.Getenv(moxierun.Lit("REQUEST_METHOD")))) != 0}
}

func getEnvAny(names ...[]byte) (out []byte) {
	for _, n := range names {
		_ = n
		if val := []byte(os.Getenv(n)); int32(len(val)) != 0 {
			return []byte(val)
		}
	}
	return moxierun.Lit("")
}

type ProxyFuncValue interface {
	ProxyForURL(reqURL *url.URL) (*url.URL, error)
}

func (cfg *Config) ProxyFunc() (rf ProxyFuncValue) {
	if cfg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: httpproxy.(*Config).ProxyFunc called on nil"))
	}

	cfg1 := &config{Config: *cfg}
	_ = cfg1
	cfg1.init()
	return cfg1
}

func (cfg *config) ProxyForURL(reqURL *url.URL) (out *url.URL, res error) {
	if cfg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: httpproxy.(*config).ProxyForURL called on nil"))
	}
	var proxy *url.URL
	_ = proxy
	if moxierun.BytesEqual([]byte(reqURL.Scheme), moxierun.Lit("https")) {
		proxy = cfg.httpsProxy
	} else if moxierun.BytesEqual([]byte(reqURL.Scheme), moxierun.Lit("http")) {
		proxy = cfg.httpProxy
		if proxy != nil && cfg.CGI {
			return nil, errors.New(moxierun.Lit("refusing to use HTTP_PROXY value in CGI environment; see golang.org/s/cgihttpproxy"))
		}
	}
	if proxy == nil {
		return nil, nil
	}
	if !cfg.useProxy(canonicalAddr(reqURL)) {
		return nil, nil
	}
	return proxy, nil
}

func parseProxy(proxy []byte) (out *url.URL, res error) {
	if int32(len(proxy)) == 0 {
		return nil, nil
	}
	proxyURL, err := url.Parse(proxy)
	_ = proxyURL
	_ = err
	if err != nil || int32(len(proxyURL.Scheme)) == 0 || int32(len(proxyURL.Host)) == 0 {

		if retryURL, retryErr := url.Parse(moxierun.Concat(moxierun.Lit("http://"), []byte(proxy))); retryErr == nil {
			return retryURL, nil
		}
	}
	if err != nil {
		return nil, fmt.Errorf(moxierun.Lit("invalid proxy address %q: %v"), proxy, err)
	}
	return proxyURL, nil
}

func (cfg *config) useProxy(addr []byte) (out bool) {
	if cfg == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: httpproxy.(*config).useProxy called on nil"))
	}
	if int32(len(addr)) == 0 {
		return true
	}
	host, port, err := net.SplitHostPort(addr)
	_ = host
	_ = port
	_ = err
	if err != nil {
		return false
	}
	if moxierun.BytesEqual(host, moxierun.Lit("localhost")) {
		return false
	}
	nip, err := netip.ParseAddr(host)
	_ = nip
	_ = err
	var ip net.IP
	_ = ip
	if err == nil {
		ip = net.IP(nip.AsSlice())
		if ip.IsLoopback() {
			return false
		}
	}
	addr = bytes.ToLower(bytes.TrimSpace(host))
	if !moxierun.BytesEqual(ip, nil) {
		for _, m := range cfg.ipMatchers {
			_ = m
			if m.match(addr, port, ip) {
				return false
			}
		}
	}
	for _, m := range cfg.domainMatchers {
		_ = m
		if m.match(addr, port, ip) {
			return false
		}
	}
	return true
}

func (c *config) init() {
	if c == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: httpproxy.(*config).init called on nil"))
	}
	if parsed, errP := parseProxy(c.HTTPProxy); errP == nil {
		c.httpProxy = parsed
	}
	if parsed, errP := parseProxy(c.HTTPSProxy); errP == nil {
		c.httpsProxy = parsed
	}

	var pnet *net.IPNet
	_ = pnet
	var err error
	_ = err
	var phost []byte
	_ = phost
	var pport []byte
	_ = pport
	var v []byte
	_ = v
	var pip net.IP
	_ = pip
	matchHost := false
	_ = matchHost
	for _, p := range bytes.Split(c.NoProxy, moxierun.Lit(",")) {
		_ = p
		p = bytes.ToLower(bytes.TrimSpace(p))
		if int32(len(p)) == 0 {
			continue
		}
		if moxierun.BytesEqual(p, moxierun.Lit("*")) {
			c.ipMatchers = []matcher{&allMatch{}}
			c.domainMatchers = []matcher{&allMatch{}}
			return
		}

		_, pnet, err = net.ParseCIDR(p)
		if err == nil {
			c.ipMatchers = moxierun.Push(c.ipMatchers, matcher(&cidrMatch{cidr: pnet}))
			continue
		}

		phost, pport, err = net.SplitHostPort(p)
		if err == nil {
			if int32(len(phost)) == 0 {

				continue
			}
			if phost[0] == '[' && phost[int32(len(phost))-1] == ']' {
				phost = moxierun.Reslice(phost, int32(1), int32(int32(len(phost))-1))
			}
		} else {
			phost = p
		}

		pip = net.ParseIP(phost)
		if !moxierun.BytesEqual(pip, nil) {
			c.ipMatchers = moxierun.Push(c.ipMatchers, matcher(&ipMatch{ip: pip, port: pport}))
			continue
		}
		if int32(len(phost)) == 0 {

			continue
		}

		if bytes.HasPrefix(phost, moxierun.Lit("*.")) {
			phost = moxierun.Reslice(phost, int32(1), int32(len(phost)))
		}
		matchHost = false
		if phost[0] != '.' {
			matchHost = true
			phost = moxierun.Concat(moxierun.Lit("."), []byte(phost))
		}
		v, err = idnaASCII(phost)
		if err == nil {
			phost = v
		}
		c.domainMatchers = moxierun.Push(c.domainMatchers, matcher(&domainMatch{host: phost, port: pport, matchHost: matchHost}))
	}
}

func _portMap() map[string][]byte {
	return map[string][]byte{"http": moxierun.Lit("80"), "https": moxierun.Lit("443"), "socks5": moxierun.Lit("1080")}
}

func canonicalAddr(u *url.URL) (out []byte) {
	addr := []byte(u.Hostname())
	_ = addr
	if v, err := idnaASCII([]byte(addr)); err == nil {
		addr = v
	}
	port := []byte(u.Port())
	_ = port
	if int32(len(port)) == 0 {
		port = _portMap()[string(u.Scheme)]
	}
	return []byte(net.JoinHostPort([]byte(addr), []byte(port)))
}

func hasPort(s []byte) (out bool) {
	return bytes.LastIndex(s, moxierun.Lit(":")) > bytes.LastIndex(s, moxierun.Lit("]"))
}

func idnaASCII(v []byte) (out []byte, res error) {

	if isASCII(v) {
		return []byte(v), nil
	}
	return func() ([]byte, error) {
		__moxie_recv := idna.Lookup()
		_ = __moxie_recv
		return __moxie_recv.ToASCII(v)
	}()
}

func isASCII(s []byte) (out bool) {
	for i := int32(0); i < int32(len(s)); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

type matcher interface {
	match(host []byte, port []byte, ip net.IP) bool
}

type allMatch struct {
}

func (a allMatch) match(host []byte, port []byte, ip net.IP) (out bool) {
	return true
}

type cidrMatch struct {
	cidr *net.IPNet
}

func (m *cidrMatch) match(host []byte, port []byte, ip net.IP) (out bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: httpproxy.(*cidrMatch).match called on nil"))
	}
	return m.cidr.Contains(ip)
}

type ipMatch struct {
	ip   net.IP
	port []byte
}

func (m *ipMatch) match(host []byte, port []byte, ip net.IP) (out bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: httpproxy.(*ipMatch).match called on nil"))
	}
	if m.ip.Equal(ip) {
		return int32(len(m.port)) == 0 || moxierun.BytesEqual(m.port, port)
	}
	return false
}

type domainMatch struct {
	host      []byte
	port      []byte
	matchHost bool
}

func (m *domainMatch) match(host []byte, port []byte, ip net.IP) (out bool) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: httpproxy.(*domainMatch).match called on nil"))
	}
	if !moxierun.BytesEqual(ip, nil) {
		return false
	}
	if bytes.HasSuffix(host, m.host) || (m.matchHost && moxierun.BytesEqual(host, moxierun.Reslice(m.host, int32(1), int32(len(m.host))))) {
		return int32(len(m.port)) == 0 || moxierun.BytesEqual(m.port, port)
	}
	return false
}

//mxtogo:generated stringer
func (v Config) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v config) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v allMatch) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v cidrMatch) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v ipMatch) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v domainMatch) String() string {
	return string(moxierun.Render(v))
}
