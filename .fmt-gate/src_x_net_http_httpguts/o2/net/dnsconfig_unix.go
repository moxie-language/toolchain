package net

import (
	"moxieout/internal/bytealg"
	"moxieout/internal/stringslite"
	"moxieout/moxierun"
	"moxieout/net/netip"
	"moxieout/os"
	"moxieout/time"
)

func dnsReadConfig(filename []byte) (rdnsConfig *dnsConfig) {
	conf1 := &dnsConfig{ndots: 1, timeout: 5 * time.Second, attempts: 2}
	_ = conf1
	file1, err3 := open(filename)
	_ = file1
	_ = err3
	if err3 != nil {
		dns := _defaultNS()
		_ = dns
		conf1.servers = dns
		conf1.search = dnsDefaultSearch()
		conf1.err = err3
		return conf1
	}
	defer file1.close()
	if fi, err2 := file1.file.Stat(); err2 == nil {
		conf1.mtime = fi.ModTime()
	} else {
		dns := _defaultNS()
		_ = dns
		conf1.servers = dns
		conf1.search = dnsDefaultSearch()
		conf1.err = err2
		return conf1
	}
	for line, ok := file1.readLine(); ok; line, ok = file1.readLine() {
		if int32(len(line)) > 0 && (line[0] == ';' || line[0] == '#') {

			continue
		}
		f := getFields(line)
		_ = f
		if int32(len(f)) < 1 {
			continue
		}
		switch {
		case moxierun.BytesEqual(f[0], moxierun.Lit("nameserver")):
			if int32(len(f)) > 1 && int32(len(conf1.servers)) < 3 {

				if _, err1 := netip.ParseAddr(f[1]); err1 == nil {
					conf1.servers = moxierun.Push(conf1.servers, JoinHostPort(f[1], moxierun.Lit("53")))
				}
			}
		case moxierun.BytesEqual(f[0], moxierun.Lit("domain")):
			if int32(len(f)) > 1 {
				conf1.search = [][]byte{[]byte(ensureRooted(f[1]))}
			}
		case moxierun.BytesEqual(f[0], moxierun.Lit("search")):
			conf1.search = make([][]byte, 0, int32(len(f))-1)
			for i := int32(1); i < int32(len(f)); i++ {
				name := []byte(ensureRooted(f[i]))
				_ = name
				if moxierun.BytesEqual([]byte(name), moxierun.Lit(".")) {
					continue
				}
				conf1.search = moxierun.Push(conf1.search, []byte(name))
			}
		case moxierun.BytesEqual(f[0], moxierun.Lit("options")):
			for _, s := range moxierun.Reslice(f, int32(1), int32(len(f))) {
				_ = s
				switch {
				case stringslite.HasPrefix(s, moxierun.Lit("ndots:")):
					n, _, _ := dtoi(moxierun.Reslice(s, int32(6), int32(len(s))))
					if n < 0 {
						n = 0
					} else if n > 15 {
						n = 15
					}
					conf1.ndots = n
				case stringslite.HasPrefix(s, moxierun.Lit("timeout:")):
					n, _, _ := dtoi(moxierun.Reslice(s, int32(8), int32(len(s))))
					if n < 1 {
						n = 1
					}
					conf1.timeout = time.Duration(n) * time.Second
				case stringslite.HasPrefix(s, moxierun.Lit("attempts:")):
					n, _, _ := dtoi(moxierun.Reslice(s, int32(9), int32(len(s))))
					if n < 1 {
						n = 1
					}
					conf1.attempts = n
				case moxierun.BytesEqual(s, moxierun.Lit("rotate")):
					conf1.rotate = true
				case moxierun.BytesEqual(s, moxierun.Lit("single-request")) || moxierun.BytesEqual(s, moxierun.Lit("single-request-reopen")):

					conf1.singleRequest = true
				case moxierun.BytesEqual(s, moxierun.Lit("use-vc")) || moxierun.BytesEqual(s, moxierun.Lit("usevc")) || moxierun.BytesEqual(s, moxierun.Lit("tcp")):

					conf1.useTCP = true
				case moxierun.BytesEqual(s, moxierun.Lit("trust-ad")):
					conf1.trustAD = true
				case moxierun.BytesEqual(s, moxierun.Lit("edns0")):

				case moxierun.BytesEqual(s, moxierun.Lit("no-reload")):
					conf1.noReload = true
				default:
					conf1.unknownOpt = true
				}
			}
		case moxierun.BytesEqual(f[0], moxierun.Lit("lookup")):

			conf1.lookup = moxierun.Reslice(f, int32(1), int32(len(f)))
		default:
			conf1.unknownOpt = true
		}
	}
	if int32(len(conf1.servers)) == 0 {
		dns := _defaultNS()
		_ = dns
		conf1.servers = dns
	}
	if int32(len(conf1.search)) == 0 {
		conf1.search = dnsDefaultSearch()
	}
	return conf1
}

func dnsDefaultSearch() (rbyte [][]byte) {
	hn, err := os.Hostname()
	_ = hn
	_ = err
	if err != nil {

		return nil
	}
	if i := bytealg.IndexByteString([]byte(hn), '.'); i >= 0 && i < int32(len(hn))-1 {
		return [][]byte{[]byte(ensureRooted(hn[i+1:]))}
	}
	return nil
}

func ensureRooted(s []byte) (rs []byte) {
	if int32(len(s)) > 0 && s[int32(len(s))-1] == '.' {
		return []byte(s)
	}
	return []byte(moxierun.Concat([]byte(s), moxierun.Lit(".")))
}
