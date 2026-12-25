package net

import (
	"moxieout/errors"
	"moxieout/internal/bytealg"
	"moxieout/io/fs"
	"moxieout/moxierun"
	"moxieout/net/netip"
	"moxieout/time"
)

var cacheMaxAge = 5 * time.Second

func parseLiteralIP(addr []byte) (rs []byte) {
	ip, err := netip.ParseAddr([]byte(addr))
	_ = ip
	_ = err
	if err != nil {
		return moxierun.Lit("")
	}
	return []byte(ip.String())
}

type byName struct {
	addrs         [][]byte
	canonicalName []byte
}

type hostsCache struct {
	byName map[string]byName
	byAddr map[string][][]byte
	expire time.Time
	path   []byte
	mtime  time.Time
	size   int64
}

var hosts *hostsCache = &hostsCache{}

func readHosts() {
	now := time.Now()
	_ = now
	hp := []byte(hostsFilePath())
	_ = hp
	if now.Before(hosts.expire) && moxierun.BytesEqual([]byte(hosts.path), []byte(hp)) && int32(len(hosts.byName)) > 0 {
		return
	}
	mtime, size, err := stat(hp)
	_ = mtime
	_ = size
	_ = err
	if err == nil && moxierun.BytesEqual([]byte(hosts.path), []byte(hp)) && hosts.mtime.Equal(mtime) && hosts.size == size {
		hosts.expire = now.Add(cacheMaxAge)
		return
	}
	hs := map[string]byName{}
	_ = hs
	is := map[string][][]byte{}
	_ = is
	file1, err := open(hp)
	_ = file1
	_ = err
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, fs.ErrPermission) {
			return
		}
	}
	if file1 != nil {
		defer file1.close()
		for line, ok2 := file1.readLine(); ok2; line, ok2 = file1.readLine() {
			if i := bytealg.IndexByteString([]byte(line), '#'); i >= 0 {

				line = []byte(line[0:i])
			}
			f := getFields(line)
			_ = f
			if int32(len(f)) < 2 {
				continue
			}
			addr := []byte(parseLiteralIP(f[0]))
			_ = addr
			if int32(len(addr)) == 0 {
				continue
			}
			var canonical []byte
			_ = canonical
			for i := int32(1); i < int32(len(f)); i++ {
				name := []byte(absDomainName(f[i]))
				_ = name
				h := []byte(f[i])
				_ = h
				lowerASCIIBytes(h)
				key := []byte(absDomainName(h))
				_ = key
				if i == 1 {
					canonical = []byte(key)
				}
				is[string(addr)] = moxierun.Push(is[string(addr)], []byte(name))
				if v, ok1 := hs[string(key)]; ok1 {
					hs[string(key)] = byName{addrs: moxierun.Push(v.addrs, []byte(addr)), canonicalName: []byte(v.canonicalName)}
					continue
				}
				hs[string(key)] = byName{addrs: [][]byte{[]byte(addr)}, canonicalName: []byte(canonical)}
			}
		}
	}

	hosts.expire = now.Add(cacheMaxAge)
	hosts.path = []byte(hp)
	hosts.byName = hs
	hosts.byAddr = is
	hosts.mtime = mtime
	hosts.size = size
}

func lookupStaticHost(host []byte) (rbyte [][]byte, rs []byte) {
	readHosts()
	if int32(len(hosts.byName)) != 0 {
		if hasUpperCase(host) {
			lowerHost := []byte(host)
			_ = lowerHost
			lowerASCIIBytes(lowerHost)
			host = lowerHost
		}
		if byName1, ok := hosts.byName[string(absDomainName(host))]; ok {
			ipsCp := make([][]byte, int32(len(byName1.addrs)))
			_ = ipsCp
			copy(ipsCp, byName1.addrs)
			return moxierun.Clone(ipsCp), []byte(byName1.canonicalName)
		}
	}
	return nil, moxierun.Lit("")
}

func lookupStaticAddr(addr []byte) (rbyte [][]byte) {
	readHosts()
	addr = []byte(parseLiteralIP(addr))
	if int32(len(addr)) == 0 {
		return nil
	}
	if int32(len(hosts.byAddr)) != 0 {
		if hosts1, ok := hosts.byAddr[string(addr)]; ok {
			hostsCp := make([][]byte, int32(len(hosts1)))
			_ = hostsCp
			copy(hostsCp, hosts1)
			return hostsCp
		}
	}
	return nil
}

//mxtogo:generated stringer
func (v byName) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v hostsCache) String() string {
	return string(moxierun.Render(v))
}
