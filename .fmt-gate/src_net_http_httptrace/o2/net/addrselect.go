package net

import (
	"moxieout/moxierun"
	"moxieout/net/netip"
	"moxieout/slices"
)

func sortByRFC6724(addrs []IPAddr) {
	if int32(len(addrs)) < 2 {
		return
	}
	sortByRFC6724withSrcs(addrs, srcAddrs(addrs))
}

func sortByRFC6724withSrcs(addrs []IPAddr, srcs []netip.Addr) {
	if int32(len(addrs)) != int32(len(srcs)) {
		moxierun.Fatal(moxierun.Lit("internal error"))
	}
	addrInfos := make([]byRFC6724Info, int32(len(addrs)))
	_ = addrInfos
	for __moxie_i, v := range addrs {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		addrAttrIP, _ := netip.AddrFromSlice(v.IP)
		_ = addrAttrIP
		addrInfos[i] = byRFC6724Info{addr: addrs[i], addrAttr: ipAttrOf(addrAttrIP), src: srcs[i], srcAttr: ipAttrOf(srcs[i])}
	}
	slices.SortStableFunc(addrInfos, compareByRFC6724)
	for __moxie_i := range addrInfos {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		addrs[i] = addrInfos[i].addr
	}
}

func srcAddrs(addrs []IPAddr) (raddr []netip.Addr) {
	srcs := make([]netip.Addr, int32(len(addrs)))
	_ = srcs
	dst := UDPAddr{Port: 53}
	_ = dst
	for __moxie_i := range addrs {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		dst.IP = addrs[i].IP
		dst.Zone = addrs[i].Zone
		c, err := DialUDP(moxierun.Lit("udp"), nil, &dst)
		_ = c
		_ = err
		if err == nil {
			if src, ok := c.LocalAddr().(*UDPAddr); ok {
				srcs[i], _ = netip.AddrFromSlice(src.IP)
			}
			c.Close()
		}
	}
	return srcs
}

type ipAttr struct {
	Scope      scope
	Precedence uint8
	Label      uint8
}

func ipAttrOf(ip netip.Addr) (ripAttr ipAttr) {
	if !ip.IsValid() {
		return ipAttr{}
	}
	pt := _rfc6724policyTable()
	_ = pt
	match := policyTableClassify(pt, ip)
	_ = match
	return ipAttr{Scope: classifyScope(ip), Precedence: match.Precedence, Label: match.Label}
}

type byRFC6724Info struct {
	addr     IPAddr
	addrAttr ipAttr
	src      netip.Addr
	srcAttr  ipAttr
}

func compareByRFC6724(a byRFC6724Info, b byRFC6724Info) (rn int32) {
	DA := a.addr.IP
	_ = DA
	DB := b.addr.IP
	_ = DB
	SourceDA := a.src
	_ = SourceDA
	SourceDB := b.src
	_ = SourceDB
	attrDA := &a.addrAttr
	_ = attrDA
	attrDB := &b.addrAttr
	_ = attrDB
	attrSourceDA := &a.srcAttr
	_ = attrSourceDA
	attrSourceDB := &b.srcAttr
	_ = attrSourceDB
	var preferDA int32 = -1
	_ = preferDA
	var preferDB int32 = 1
	_ = preferDB

	if !SourceDA.IsValid() && !SourceDB.IsValid() {
		return 0
	}
	if !SourceDB.IsValid() {
		return preferDA
	}
	if !SourceDA.IsValid() {
		return preferDB
	}

	if attrDA.Scope == attrSourceDA.Scope && attrDB.Scope != attrSourceDB.Scope {
		return preferDA
	}
	if attrDA.Scope != attrSourceDA.Scope && attrDB.Scope == attrSourceDB.Scope {
		return preferDB
	}

	if attrSourceDA.Label == attrDA.Label && attrSourceDB.Label != attrDB.Label {
		return preferDA
	}
	if attrSourceDA.Label != attrDA.Label && attrSourceDB.Label == attrDB.Label {
		return preferDB
	}

	if attrDA.Precedence > attrDB.Precedence {
		return preferDA
	}
	if attrDA.Precedence < attrDB.Precedence {
		return preferDB
	}

	if attrDA.Scope < attrDB.Scope {
		return preferDA
	}
	if attrDA.Scope > attrDB.Scope {
		return preferDB
	}

	if moxierun.BytesEqual(DA.To4(), nil) && moxierun.BytesEqual(DB.To4(), nil) {
		commonA := commonPrefixLen(SourceDA, DA)
		_ = commonA
		commonB := commonPrefixLen(SourceDB, DB)
		_ = commonB
		if commonA > commonB {
			return preferDA
		}
		if commonA < commonB {
			return preferDB
		}
	}

	return 0
}

type policyTableEntry struct {
	Prefix     netip.Prefix
	Precedence uint8
	Label      uint8
}

var _rfc6724policyTableTable = []policyTableEntry{{Prefix: netip.PrefixFrom(netip.AddrFrom16([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x01}), 128), Precedence: 50, Label: 0}, {Prefix: netip.PrefixFrom(netip.AddrFrom16([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 0, 0, 0, 0}), 96), Precedence: 35, Label: 4}, {Prefix: netip.PrefixFrom(netip.AddrFrom16([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}), 96), Precedence: 1, Label: 3}, {Prefix: netip.PrefixFrom(netip.AddrFrom16([]byte{0x20, 0x01, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}), 32), Precedence: 5, Label: 5}, {Prefix: netip.PrefixFrom(netip.AddrFrom16([]byte{0x20, 0x02, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}), 16), Precedence: 30, Label: 2}, {Prefix: netip.PrefixFrom(netip.AddrFrom16([]byte{0x3f, 0xfe, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}), 16), Precedence: 1, Label: 12}, {Prefix: netip.PrefixFrom(netip.AddrFrom16([]byte{0xfe, 0xc0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}), 10), Precedence: 1, Label: 11}, {Prefix: netip.PrefixFrom(netip.AddrFrom16([]byte{0xfc, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}), 7), Precedence: 3, Label: 13}, {Prefix: netip.PrefixFrom(netip.AddrFrom16([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}), 0), Precedence: 40, Label: 1}}

func _rfc6724policyTable() (rpolicyTable []policyTableEntry) {
	return _rfc6724policyTableTable
}

func policyTableClassify(t []policyTableEntry, ip netip.Addr) (rpolicyTableEntry policyTableEntry) {

	if ip.Is4() {
		a := ip.As16()
		_ = a
		ip = netip.AddrFrom16(a)
	}
	for _, ent := range t {
		_ = ent
		if ent.Prefix.Contains(ip) {
			return ent
		}
	}
	return policyTableEntry{}
}

type scope uint8

var scopeInterfaceLocal scope = 0x1

var scopeLinkLocal scope = 0x2

var scopeAdminLocal scope = 0x4

var scopeSiteLocal scope = 0x5

var scopeOrgLocal scope = 0x8

var scopeGlobal scope = 0xe

func classifyScope(ip netip.Addr) (rscope scope) {
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return scopeLinkLocal
	}
	ipv6 := ip.Is6() && !ip.Is4In6()
	_ = ipv6
	ipv6AsBytes := ip.As16()
	_ = ipv6AsBytes
	if ipv6 && ip.IsMulticast() {
		return scope(ipv6AsBytes[1] & 0xf)
	}

	if ipv6 && ipv6AsBytes[0] == 0xfe && ipv6AsBytes[1]&0xc0 == 0xc0 {
		return scopeSiteLocal
	}
	return scopeGlobal
}

func commonPrefixLen(a netip.Addr, b IP) (cpl int32) {
	if b4 := b.To4(); !moxierun.BytesEqual(b4, nil) {
		b = b4
	}
	aAsSlice := a.AsSlice()
	_ = aAsSlice
	if int32(len(aAsSlice)) != int32(len(b)) {
		return 0
	}

	if int32(len(aAsSlice)) > 8 {
		aAsSlice = moxierun.Resize(aAsSlice, 8)
		b = moxierun.Resize(b, 8)
	}
	for int32(len(aAsSlice)) > 0 {
		if aAsSlice[0] == b[0] {
			cpl += 8
			aAsSlice = moxierun.Reslice(aAsSlice, int32(1), int32(len(aAsSlice)))
			b = moxierun.Reslice(b, int32(1), int32(len(b)))
			continue
		}
		var bits int32 = 8
		_ = bits
		ab, bb := aAsSlice[0], b[0]
		_ = ab
		_ = bb
		for {
			ab >>= 1
			bb >>= 1
			bits--
			if ab == bb {
				cpl += bits
				return
			}
		}
	}
	return
}

//mxtogo:generated stringer
func (v ipAttr) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v byRFC6724Info) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v policyTableEntry) String() string {
	return string(moxierun.Render(v))
}
