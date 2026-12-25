package net

import (
	"moxieout/internal/bytealg"
	"moxieout/internal/itoa"
	"moxieout/internal/stringslite"
	"moxieout/moxierun"
	"moxieout/net/netip"
)

var IPv4len int32 = 4

var IPv6len int32 = 16

type IP []byte

type IPMask []byte

type IPNet struct {
	IP   IP
	Mask IPMask
}

func IPv4(a byte, b byte, c byte, d byte) (riP IP) {
	p := make(IP, IPv6len)
	_ = p
	pfx := _v4InV6Prefix()
	_ = pfx
	copy(p, pfx)
	p[12] = a
	p[13] = b
	p[14] = c
	p[15] = d
	return p
}

var v4InV6Prefix []byte

func _v4InV6Prefix() (rbyte []byte) { return []byte(v4InV6Prefix) }

func IPv4Mask(a byte, b byte, c byte, d byte) (riPMask IPMask) {
	p := make([]byte, IPv4len)
	_ = p
	p[0] = a
	p[1] = b
	p[2] = c
	p[3] = d
	return p
}

func CIDRMask(ones int32, bits int32) (riPMask IPMask) {
	if bits != 8*IPv4len && bits != 8*IPv6len {
		return nil
	}
	if ones < 0 || ones > bits {
		return nil
	}
	l := bits / 8
	_ = l
	m := make([]byte, l)
	_ = m
	n := uint32(ones)
	_ = n
	for i := int32(0); i < l; i++ {
		if n >= 8 {
			m[i] = 0xff
			n -= 8
			continue
		}
		m[i] = ^byte(0xff >> n)
		n = 0
	}
	return m
}

func IPv4bcast() (riP IP) { return IPv4(255, 255, 255, 255) }

func IPv4allsys() (riP IP) { return IPv4(224, 0, 0, 1) }

func IPv4allrouter() (riP IP) { return IPv4(224, 0, 0, 2) }

func IPv4zero() (riP IP) { return IPv4(0, 0, 0, 0) }

func IPv6zero() (riP IP) {
	return IP{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
}

func IPv6unspecified() (riP IP) {
	return IP{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
}

func IPv6loopback() (riP IP) {
	return IP{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1}
}

func IPv6interfacelocalallnodes() (riP IP) {
	return IP{0xff, 0x01, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x01}
}

func IPv6linklocalallnodes() (riP IP) {
	return IP{0xff, 0x02, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x01}
}

func IPv6linklocalallrouters() (riP IP) {
	return IP{0xff, 0x02, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x02}
}

func (ip *IP) IsUnspecified() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).IsUnspecified called on nil"))
	}
	return (*ip).Equal(IPv4zero()) || (*ip).Equal(IPv6unspecified())
}

func (ip *IP) IsLoopback() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).IsLoopback called on nil"))
	}
	if ip4 := (*ip).To4(); !moxierun.BytesEqual(ip4, nil) {
		return ip4[0] == 127
	}
	return (*ip).Equal(IPv6loopback())
}

func (ip *IP) IsPrivate() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).IsPrivate called on nil"))
	}
	if ip4 := (*ip).To4(); !moxierun.BytesEqual(ip4, nil) {

		return ip4[0] == 10 || (ip4[0] == 172 && ip4[1]&0xf0 == 16) || (ip4[0] == 192 && ip4[1] == 168)
	}

	return int32(len((*ip))) == IPv6len && (*ip)[0]&0xfe == 0xfc
}

func (ip *IP) IsMulticast() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).IsMulticast called on nil"))
	}
	if ip4 := (*ip).To4(); !moxierun.BytesEqual(ip4, nil) {
		return ip4[0]&0xf0 == 0xe0
	}
	return int32(len((*ip))) == IPv6len && (*ip)[0] == 0xff
}

func (ip *IP) IsInterfaceLocalMulticast() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).IsInterfaceLocalMulticast called on nil"))
	}
	return int32(len((*ip))) == IPv6len && (*ip)[0] == 0xff && (*ip)[1]&0x0f == 0x01
}

func (ip *IP) IsLinkLocalMulticast() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).IsLinkLocalMulticast called on nil"))
	}
	if ip4 := (*ip).To4(); !moxierun.BytesEqual(ip4, nil) {
		return ip4[0] == 224 && ip4[1] == 0 && ip4[2] == 0
	}
	return int32(len((*ip))) == IPv6len && (*ip)[0] == 0xff && (*ip)[1]&0x0f == 0x02
}

func (ip *IP) IsLinkLocalUnicast() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).IsLinkLocalUnicast called on nil"))
	}
	if ip4 := (*ip).To4(); !moxierun.BytesEqual(ip4, nil) {
		return ip4[0] == 169 && ip4[1] == 254
	}
	return int32(len((*ip))) == IPv6len && (*ip)[0] == 0xfe && (*ip)[1]&0xc0 == 0x80
}

func (ip *IP) IsGlobalUnicast() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).IsGlobalUnicast called on nil"))
	}
	return (int32(len((*ip))) == IPv4len || int32(len((*ip))) == IPv6len) && !(*ip).Equal(IPv4bcast()) && !(*ip).IsUnspecified() && !(*ip).IsLoopback() && !(*ip).IsMulticast() && !(*ip).IsLinkLocalUnicast()
}

func isZeros(p IP) (rok bool) {
	for i := int32(0); i < int32(len(p)); i++ {
		if p[i] != 0 {
			return false
		}
	}
	return true
}

func (ip *IP) To4() (riP IP) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).To4 called on nil"))
	}
	if int32(len((*ip))) == IPv4len {
		return (*ip)
	}
	if int32(len((*ip))) == IPv6len && isZeros(moxierun.Reslice((*ip), int32(0), int32(10))) && (*ip)[10] == 0xff && (*ip)[11] == 0xff {
		return moxierun.Reslice((*ip), int32(12), int32(16))
	}
	return nil
}

func (ip *IP) To16() (riP IP) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).To16 called on nil"))
	}
	if int32(len((*ip))) == IPv4len {
		return IPv4((*ip)[0], (*ip)[1], (*ip)[2], (*ip)[3])
	}
	if int32(len((*ip))) == IPv6len {
		return (*ip)
	}
	return nil
}

func _classAMask() (riPMask IPMask) { return IPv4Mask(0xff, 0, 0, 0) }

func _classBMask() (riPMask IPMask) { return IPv4Mask(0xff, 0xff, 0, 0) }

func _classCMask() (riPMask IPMask) { return IPv4Mask(0xff, 0xff, 0xff, 0) }

func (ip *IP) DefaultMask() (riPMask IPMask) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).DefaultMask called on nil"))
	}
	if (*ip) = (*ip).To4(); (*ip) == nil {
		return nil
	}
	switch {
	case (*ip)[0] < 0x80:
		return _classAMask()
	case (*ip)[0] < 0xC0:
		return _classBMask()
	default:
		return _classCMask()
	}
	panic("moxie: unreachable")
}

func allFF(b []byte) (rok bool) {
	for _, c := range b {
		_ = c
		if c != 0xff {
			return false
		}
	}
	return true
}

func (ip *IP) ApplyMask(mask IPMask) (riP IP) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).ApplyMask called on nil"))
	}
	if int32(len(mask)) == IPv6len && int32(len((*ip))) == IPv4len && allFF(moxierun.Reslice(mask, int32(0), int32(12))) {
		mask = moxierun.Reslice(mask, int32(12), int32(len(mask)))
	}
	pfx := _v4InV6Prefix()
	_ = pfx
	if int32(len(mask)) == IPv4len && int32(len((*ip))) == IPv6len && bytealg.Equal(moxierun.Reslice((*ip), int32(0), int32(12)), pfx) {
		(*ip) = moxierun.Reslice((*ip), int32(12), int32(len((*ip))))
	}
	var n int32 = int32(len((*ip)))
	_ = n
	if n != int32(len(mask)) {
		return nil
	}
	out := make(IP, n)
	_ = out
	for i := int32(0); i < n; i++ {
		out[i] = (*ip)[i] & mask[i]
	}
	return out
}

func (ip IP) String() (rs string) {
	if int32(len((ip))) == 0 {
		return string(moxierun.Lit("<nil>"))
	}
	if int32(len((ip))) != IPv4len && int32(len((ip))) != IPv6len {
		return string(moxierun.Concat(moxierun.Lit("?"), []byte(hexString((ip)))))
	}
	var buf []byte
	_ = buf
	switch int32(len((ip))) {
	case IPv4len:
		var maxCap int32 = int32(len(moxierun.Lit("255.255.255.255")))
		buf = make([]byte, 0, maxCap)
	case IPv6len:
		var maxCap int32 = int32(len(moxierun.Lit("ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff")))
		buf = make([]byte, 0, maxCap)
	}
	buf = ipAppendTo((ip), buf)
	return string(buf)
}

func hexString(b []byte) (rs []byte) {
	s := make([]byte, int32(len(b))*2)
	_ = s
	for __moxie_i, tn := range b {
		_ = __moxie_i
		_ = tn
		var i int32 = int32(__moxie_i)
		_ = i
		s[i*2], s[i*2+1] = hexDigit[tn>>4], hexDigit[tn&0xf]
	}
	return []byte(s)
}

func ipEmptyString(ip IP) (rs []byte) {
	if int32(len(ip)) == 0 {
		return moxierun.Lit("")
	}
	return []byte(ip.String())
}

func ipAppendTo(ip IP, b []byte) (rb []byte) {

	if p4 := ip.To4(); int32(len(p4)) == IPv4len {
		ip = p4
	}
	addr, _ := netip.AddrFromSlice(ip)
	_ = addr
	return []byte(addr.AppendTo(b))
}

func (ip *IP) AppendText(b []byte) (rb []byte, rerr error) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).AppendText called on nil"))
	}
	if int32(len((*ip))) == 0 {
		return []byte(b), nil
	}
	if int32(len((*ip))) != IPv4len && int32(len((*ip))) != IPv6len {
		return []byte(b), &AddrError{Err: moxierun.Lit("invalid IP address"), Addr: []byte(hexString((*ip)))}
	}
	return []byte(ipAppendTo((*ip), b)), nil
}

func (ip *IP) MarshalText() (rb []byte, rerr error) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).MarshalText called on nil"))
	}

	b, err := (*ip).AppendText(make([]byte, 0, 24))
	_ = b
	_ = err
	if err != nil {
		return nil, err
	}
	return []byte(b), nil
}

func (ip *IP) UnmarshalText(text []byte) (rerr error) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IP).UnmarshalText called on nil"))
	}
	if int32(len(text)) == 0 {
		*ip = nil
		return nil
	}
	s := text
	_ = s
	x := ParseIP(s)
	_ = x
	if moxierun.BytesEqual(x, nil) {
		return &ParseError{Type: moxierun.Lit("IP address"), Text: []byte(s)}
	}
	*ip = x
	return nil
}

func (ip IP) Equal(x IP) (rok bool) {
	if int32(len((ip))) == int32(len(x)) {
		return bytealg.Equal((ip), x)
	}
	pfx := _v4InV6Prefix()
	_ = pfx
	if int32(len((ip))) == IPv4len && int32(len(x)) == IPv6len {
		return bytealg.Equal(moxierun.Reslice(x, int32(0), int32(12)), pfx) && bytealg.Equal((ip), moxierun.Reslice(x, int32(12), int32(len(x))))
	}
	if int32(len((ip))) == IPv6len && int32(len(x)) == IPv4len {
		return bytealg.Equal(moxierun.Reslice((ip), int32(0), int32(12)), pfx) && bytealg.Equal(moxierun.Reslice((ip), int32(12), int32(len((ip)))), x)
	}
	return false
}

func ipMatchAddrFamily(ip IP, x IP) (rok bool) {
	return !moxierun.BytesEqual(ip.To4(), nil) && !moxierun.BytesEqual(x.To4(), nil) || !moxierun.BytesEqual(ip.To16(), nil) && moxierun.BytesEqual(ip.To4(), nil) && !moxierun.BytesEqual(x.To16(), nil) && moxierun.BytesEqual(x.To4(), nil)
}

func simpleMaskLength(mask IPMask) (rn int32) {
	var n int32
	_ = n
	for __moxie_i, v := range mask {
		_ = __moxie_i
		_ = v
		var i int32 = int32(__moxie_i)
		_ = i
		if v == 0xff {
			n += 8
			continue
		}

		for v&0x80 != 0 {
			n++
			v <<= 1
		}

		if v != 0 {
			return -1
		}
		for i++; i < int32(len(mask)); i++ {
			if mask[i] != 0 {
				return -1
			}
		}
		break
	}
	return n
}

func (m *IPMask) Size() (ones int32, bits int32) {
	if m == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPMask).Size called on nil"))
	}
	ones, bits = simpleMaskLength((*m)), int32(len((*m)))*8
	if ones == -1 {
		return 0, 0
	}
	return ones, bits
}

func (m IPMask) String() (rs string) {
	if int32(len((m))) == 0 {
		return string(moxierun.Lit("<nil>"))
	}
	return string(hexString((m)))
}

func networkNumberAndMask(n *IPNet) (ip IP, m IPMask) {
	if ip = n.IP.To4(); moxierun.BytesEqual(ip, nil) {
		ip = n.IP
		if int32(len(ip)) != IPv6len {
			return nil, nil
		}
	}
	m = n.Mask
	switch int32(len(m)) {
	case IPv4len:
		if int32(len(ip)) != IPv4len {
			return nil, nil
		}
	case IPv6len:
		if int32(len(ip)) == IPv4len {
			m = moxierun.Reslice(m, int32(12), int32(len(m)))
		}
	default:
		return nil, nil
	}
	return ip, m
}

func (n *IPNet) Contains(ip IP) (rok bool) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPNet).Contains called on nil"))
	}
	nn, m := networkNumberAndMask(n)
	_ = nn
	_ = m
	if x := ip.To4(); !moxierun.BytesEqual(x, nil) {
		ip = x
	}
	var l int32 = int32(len(ip))
	_ = l
	if l != int32(len(nn)) {
		return false
	}
	for i := int32(0); i < l; i++ {
		if nn[i]&m[i] != ip[i]&m[i] {
			return false
		}
	}
	return true
}

func (n *IPNet) Network() (rb []byte) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPNet).Network called on nil"))
	}
	return moxierun.Lit("ip+net")
}

func (n *IPNet) String() (rs string) {
	if n == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: net.(*IPNet).String called on nil"))
	}
	if n == nil {
		return string(moxierun.Lit("<nil>"))
	}
	nn, m := networkNumberAndMask(n)
	_ = nn
	_ = m
	if moxierun.BytesEqual(nn, nil) || moxierun.BytesEqual(m, nil) {
		return string(moxierun.Lit("<nil>"))
	}
	l := simpleMaskLength(m)
	_ = l
	if l == -1 {
		return string(moxierun.ConcatN([][]byte{[]byte(nn.String()), moxierun.Lit("/"), []byte(m.String())}))
	}
	return string(moxierun.ConcatN([][]byte{[]byte(nn.String()), moxierun.Lit("/"), []byte(itoa.Uitoa(uint32(l)))}))
}

func ParseIP(s []byte) (riP IP) {
	if addr, valid := parseIP(s); valid {
		return IP(addr)
	}
	return nil
}

func parseIP(s []byte) (rbyte []byte, rok bool) {
	ip, err := netip.ParseAddr([]byte(s))
	_ = ip
	_ = err
	if err != nil || int32(len(ip.Zone())) != 0 {
		return nil, false
	}
	return []byte(ip.As16()), true
}

func ParseCIDR(s []byte) (riP IP, riPNet *IPNet, rerr error) {
	addr, mask, found := stringslite.Cut([]byte(s), moxierun.Lit("/"))
	_ = addr
	_ = mask
	_ = found
	if !found {
		return nil, nil, &ParseError{Type: moxierun.Lit("CIDR address"), Text: []byte(s)}
	}
	ipAddr, err := netip.ParseAddr(addr)
	_ = ipAddr
	_ = err
	if err != nil || int32(len(ipAddr.Zone())) != 0 {
		return nil, nil, &ParseError{Type: moxierun.Lit("CIDR address"), Text: []byte(s)}
	}
	n, i, ok := dtoi(mask)
	_ = n
	_ = i
	_ = ok
	if !ok || i != int32(len(mask)) || n < 0 || n > ipAddr.BitLen() {
		return nil, nil, &ParseError{Type: moxierun.Lit("CIDR address"), Text: []byte(s)}
	}
	m := CIDRMask(n, ipAddr.BitLen())
	_ = m
	addr16 := ipAddr.As16()
	_ = addr16
	return moxierun.Clone(IP(addr16)), &IPNet{IP: func() IP {
		__moxie_recv := IP(addr16)
		_ = __moxie_recv
		return __moxie_recv.ApplyMask(m)
	}(), Mask: m}, nil
}

func copyIP(x IP) (riP IP) {
	y := make(IP, int32(len(x)))
	_ = y
	copy(y, x)
	return y
}
