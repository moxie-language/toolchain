package netip

import (
	"moxieout/cmp"
	"moxieout/errors"
	"moxieout/internal/bytealg"
	"moxieout/internal/byteorder"
	"moxieout/internal/itoa"
	"moxieout/math"
	"moxieout/moxierun"
	"moxieout/strconv"
)

type Addr struct {
	addr uint128
	z    *addrDetail
}

type addrDetail struct {
	isV6   bool
	zoneV6 []byte
}

var z0 *addrDetail

var z4 *addrDetail

var z6noz *addrDetail

func init() {

	z4 = &addrDetail{}
	z6noz = &addrDetail{isV6: true}
}

func IPv6LinkLocalAllNodes() (raddr Addr) {
	return AddrFrom16([]byte{0: 0xff, 1: 0x02, 15: 0x01})
}

func IPv6LinkLocalAllRouters() (raddr Addr) {
	return AddrFrom16([]byte{0: 0xff, 1: 0x02, 15: 0x02})
}

func IPv6Loopback() (raddr Addr) { return AddrFrom16([]byte{15: 0x01}) }

func IPv6Unspecified() (raddr Addr) { return Addr{z: z6noz} }

func IPv4Unspecified() (raddr Addr) { return AddrFrom4([]byte{}) }

func AddrFrom4(addr []byte) (raddr Addr) {
	return Addr{addr: uint128{0, 0xffff00000000 | uint64(addr[0])<<24 | uint64(addr[1])<<16 | uint64(addr[2])<<8 | uint64(addr[3])}, z: z4}
}

func AddrFrom16(addr []byte) (raddr Addr) {
	return Addr{addr: uint128{byteorder.BEUint64At(addr, 0), byteorder.BEUint64At(addr, 8)}, z: z6noz}
}

func ParseAddr(s []byte) (raddr Addr, rerr error) {
	for i := int32(0); i < int32(len(s)); i++ {
		switch s[i] {
		case '.':
			return parseIPv4([]byte(s))
		case ':':
			return parseIPv6([]byte(s))
		case '%':

			return Addr{}, &parseAddrError{in: []byte(s), msg: moxierun.Lit("missing IPv6 address")}
		}
	}
	return Addr{}, &parseAddrError{in: []byte(s), msg: moxierun.Lit("unable to parse IP")}
}

func MustParseAddr(s []byte) (raddr Addr) {
	ip, err := ParseAddr([]byte(s))
	_ = ip
	_ = err
	if err != nil {
		moxierun.Fatal(err.Error())
	}
	return ip
}

type parseAddrError struct {
	in  []byte
	msg []byte
	at  []byte
}

func (err parseAddrError) Error() (rs string) {
	if int32(len(err.at)) != 0 {
		return string(moxierun.ConcatN([][]byte{moxierun.Lit("ParseAddr("), []byte(strconv.Quote([]byte(err.in))), moxierun.Lit("): "), []byte(err.msg), moxierun.Lit(" (at "), []byte(strconv.Quote([]byte(err.at))), moxierun.Lit(")")}))
	}
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("ParseAddr("), []byte(strconv.Quote([]byte(err.in))), moxierun.Lit("): "), []byte(err.msg)}))
}

func (err parseAddrError) String() (rs string) { return string(err.Error()) }

func parseIPv4Fields(in []byte, off int32, end int32, fields []uint8) (rerr error) {
	return parseIPv4FieldsAt([]byte(in), off, end, fields, 0)
}

func parseIPv4FieldsAt(in []byte, off int32, end int32, fields []uint8, foff int32) (rerr error) {
	var val, pos int32
	_ = val
	_ = pos
	var digLen int32
	_ = digLen
	for i := off; i < end; i++ {
		if in[i] >= '0' && in[i] <= '9' {
			if digLen == 1 && val == 0 {
				return &parseAddrError{in: []byte(in), msg: moxierun.Lit("IPv4 field has octet with leading zero")}
			}
			val = val*10 + int32(in[i]) - '0'
			digLen++
			if val > 255 {
				return &parseAddrError{in: []byte(in), msg: moxierun.Lit("IPv4 field has value >255")}
			}
		} else if in[i] == '.' {

			if i == off || i == end-1 || in[i-1] == '.' {
				return &parseAddrError{in: []byte(in), msg: moxierun.Lit("IPv4 field must have at least one digit"), at: []byte(in[i:])}
			}

			if pos == 3 {
				return &parseAddrError{in: []byte(in), msg: moxierun.Lit("IPv4 address too long")}
			}
			fields[foff+pos] = uint8(val)
			pos++
			val = 0
			digLen = 0
		} else {
			return &parseAddrError{in: []byte(in), msg: moxierun.Lit("unexpected character"), at: []byte(in[i:])}
		}
	}
	if pos < 3 {
		return &parseAddrError{in: []byte(in), msg: moxierun.Lit("IPv4 address too short")}
	}
	fields[foff+3] = uint8(val)
	return nil
}

func parseIPv4(s []byte) (ip Addr, err error) {
	fields := make([]byte, 4)
	_ = fields
	err = parseIPv4Fields([]byte(s), 0, int32(len(s)), fields)
	if err != nil {
		return Addr{}, err
	}
	return AddrFrom4(fields), nil
}

func parseIPv6(in []byte) (raddr Addr, rerr error) {
	s := []byte(in)
	_ = s

	zone := moxierun.Lit("")
	_ = zone
	i := bytealg.IndexByteString([]byte(s), '%')
	_ = i
	if i != -1 {
		s, zone = s[:i], s[i+1:]
		if int32(len(zone)) == 0 {

			return Addr{}, &parseAddrError{in: []byte(in), msg: moxierun.Lit("zone must be a non-empty string")}
		}
	}
	ip := make([]byte, 16)
	_ = ip
	var ellipsis int32 = -1
	_ = ellipsis

	if int32(len(s)) >= 2 && s[0] == ':' && s[1] == ':' {
		ellipsis = 0
		s = []byte(s[2:])

		if int32(len(s)) == 0 {
			return func() Addr {
				__moxie_recv := IPv6Unspecified()
				_ = __moxie_recv
				return __moxie_recv.WithZone(zone)
			}(), nil
		}
	}

	i = 0
	sp := int32(0)
	_ = sp
	for i < 16 {
		var off int32 = 0
		_ = off
		acc := uint32(0)
		_ = acc
		for ; sp+off < int32(len(s)); off++ {
			c := s[sp+off]
			_ = c
			if c >= '0' && c <= '9' {
				acc = (acc << 4) + uint32(c-'0')
			} else if c >= 'a' && c <= 'f' {
				acc = (acc << 4) + uint32(c-'a'+10)
			} else if c >= 'A' && c <= 'F' {
				acc = (acc << 4) + uint32(c-'A'+10)
			} else {
				break
			}
			if off > 3 {

				return Addr{}, &parseAddrError{in: []byte(in), msg: moxierun.Lit("each group must have 4 or less digits"), at: []byte(s)}
			}
			if acc > uint32(math.MaxUint16) {

				return Addr{}, &parseAddrError{in: []byte(in), msg: moxierun.Lit("IPv6 field has value >=2^16"), at: []byte(s)}
			}
		}
		if off == 0 {

			return Addr{}, &parseAddrError{in: []byte(in), msg: moxierun.Lit("each colon-separated field must have at least one digit"), at: []byte(s)}
		}

		if sp+off < int32(len(s)) && s[sp+off] == '.' {
			if ellipsis < 0 && i != 12 {

				return Addr{}, &parseAddrError{in: []byte(in), msg: moxierun.Lit("embedded IPv4 address must replace the final 2 fields of the address"), at: []byte(s)}
			}
			if i+4 > 16 {

				return Addr{}, &parseAddrError{in: []byte(in), msg: moxierun.Lit("too many hex fields to fit an embedded IPv4 at the end of the address"), at: []byte(s)}
			}
			var end int32 = int32(len(in))
			_ = end
			if int32(len(zone)) > 0 {
				end -= int32(len(zone)) + 1
			}
			err := parseIPv4FieldsAt([]byte(in), end-(int32(len(s))-sp), end, ip, i)
			_ = err
			if err != nil {
				return Addr{}, err
			}
			sp = int32(len(s))
			i += 4
			break
		}

		ip[i] = byte(acc >> 8)
		ip[i+1] = byte(acc)
		i += 2

		sp += off
		if sp == int32(len(s)) {
			break
		}

		if s[sp] != ':' {
			return Addr{}, &parseAddrError{in: []byte(in), msg: moxierun.Lit("unexpected character, want colon"), at: []byte(s[sp:])}
		} else if int32(len(s))-sp == 1 {
			return Addr{}, &parseAddrError{in: []byte(in), msg: moxierun.Lit("colon must be followed by more characters"), at: []byte(s[sp:])}
		}
		sp++

		if s[sp] == ':' {
			if ellipsis >= 0 {

				return Addr{}, &parseAddrError{in: []byte(in), msg: moxierun.Lit("multiple :: in address"), at: []byte(s[sp:])}
			}
			ellipsis = i
			sp++
			if sp == int32(len(s)) {

				break
			}
		}
	}

	if sp != int32(len(s)) {
		return Addr{}, &parseAddrError{in: []byte(in), msg: moxierun.Lit("trailing garbage after address"), at: []byte(s[sp:])}
	}

	if i < 16 {
		if ellipsis < 0 {
			return Addr{}, &parseAddrError{in: []byte(in), msg: moxierun.Lit("address string too short")}
		}
		n := 16 - i
		_ = n
		for j := i - 1; j >= ellipsis; j-- {
			ip[j+n] = ip[j]
		}
		for j := int32(ellipsis); j < ellipsis+n; j++ {
			ip[j] = 0
		}
	} else if ellipsis >= 0 {

		return Addr{}, &parseAddrError{in: []byte(in), msg: moxierun.Lit("the :: must expand to at least one field of zeros")}
	}
	return func() Addr {
		__moxie_recv := AddrFrom16(ip)
		_ = __moxie_recv
		return __moxie_recv.WithZone(zone)
	}(), nil
}

func AddrFromSlice(slice []byte) (ip Addr, ok bool) {
	switch int32(len(slice)) {
	case 4:
		return AddrFrom4(slice), true
	case 16:
		return AddrFrom16(slice), true
	}
	return Addr{}, false
}

func (ip *Addr) v4(i uint8) (rn uint8) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).v4 called on nil"))
	}
	return uint8(ip.addr.lo >> ((3 - i) * 8))
}

func (ip *Addr) v6(i uint8) (rn uint8) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).v6 called on nil"))
	}
	return uint8(*(ip.addr.halves()[(i/8)%2]) >> ((7 - i%8) * 8))
}

func (ip *Addr) v6u16(i uint8) (rn uint16) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).v6u16 called on nil"))
	}
	return uint16(*(ip.addr.halves()[(i/4)%2]) >> ((3 - i%4) * 16))
}

func (ip *Addr) isZero() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).isZero called on nil"))
	}

	return ip.z == z0
}

func (ip *Addr) IsValid() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).IsValid called on nil"))
	}
	return ip.z != z0
}

func (ip *Addr) BitLen() (rn int32) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).BitLen called on nil"))
	}
	switch ip.z {
	case z0:
		return 0
	case z4:
		return 32
	}
	return 128
}

func (ip *Addr) Zone() (rs []byte) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).Zone called on nil"))
	}
	if ip.z == z0 {
		return moxierun.Lit("")
	}
	return []byte(ip.z.zoneV6)
}

func (ip *Addr) Compare(ip2 Addr) (rn int32) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).Compare called on nil"))
	}
	f1, f2 := ip.BitLen(), ip2.BitLen()
	_ = f1
	_ = f2
	if f1 < f2 {
		return -1
	}
	if f1 > f2 {
		return 1
	}
	hi1, hi2 := ip.addr.hi, ip2.addr.hi
	_ = hi1
	_ = hi2
	if hi1 < hi2 {
		return -1
	}
	if hi1 > hi2 {
		return 1
	}
	lo1, lo2 := ip.addr.lo, ip2.addr.lo
	_ = lo1
	_ = lo2
	if lo1 < lo2 {
		return -1
	}
	if lo1 > lo2 {
		return 1
	}
	if ip.Is6() {
		za, zb := ip.Zone(), ip2.Zone()
		_ = za
		_ = zb
		if moxierun.BytesLess([]byte(za), []byte(zb)) {
			return -1
		}
		if moxierun.BytesLess([]byte(zb), []byte(za)) {
			return 1
		}
	}
	return 0
}

func (ip *Addr) Less(ip2 Addr) (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).Less called on nil"))
	}
	return ip.Compare(ip2) == -1
}

func (ip *Addr) Is4() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).Is4 called on nil"))
	}
	return ip.z == z4
}

func (ip *Addr) Is4In6() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).Is4In6 called on nil"))
	}
	return ip.Is6() && ip.addr.hi == 0 && ip.addr.lo>>32 == 0xffff
}

func (ip *Addr) Is6() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).Is6 called on nil"))
	}
	return ip.z != z0 && ip.z != z4
}

func (ip *Addr) Unmap() (raddr Addr) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).Unmap called on nil"))
	}
	out := *ip
	_ = out
	if out.Is4In6() {
		out.z = z4
	}
	return out
}

func (ip *Addr) WithZone(zone []byte) (raddr Addr) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).WithZone called on nil"))
	}
	out := *ip
	_ = out
	if !out.Is6() {
		return out
	}
	if int32(len(zone)) == 0 {
		out.z = z6noz
		return out
	}
	out.z = &addrDetail{isV6: true, zoneV6: []byte(zone)}
	return out
}

func (ip *Addr) withoutZone() (raddr Addr) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).withoutZone called on nil"))
	}
	out := *ip
	_ = out
	if !out.Is6() {
		return out
	}
	out.z = z6noz
	return out
}

func (ip *Addr) hasZone() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).hasZone called on nil"))
	}
	return ip.z != z0 && ip.z != z4 && ip.z != z6noz
}

func (ip *Addr) IsLinkLocalUnicast() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).IsLinkLocalUnicast called on nil"))
	}
	ipv := ip.Unmap()
	_ = ipv

	if ipv.Is4() {
		return ipv.v4(0) == 169 && ipv.v4(1) == 254
	}

	if ipv.Is6() {
		return ipv.v6u16(0)&0xffc0 == 0xfe80
	}
	return false
}

func (ip *Addr) IsLoopback() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).IsLoopback called on nil"))
	}
	ipv := ip.Unmap()
	_ = ipv

	if ipv.Is4() {
		return ipv.v4(0) == 127
	}

	if ipv.Is6() {
		return ipv.addr.hi == 0 && ipv.addr.lo == 1
	}
	return false
}

func (ip *Addr) IsMulticast() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).IsMulticast called on nil"))
	}
	ipv := ip.Unmap()
	_ = ipv

	if ipv.Is4() {
		return ipv.v4(0)&0xf0 == 0xe0
	}

	if ipv.Is6() {
		return ipv.addr.hi>>(64-8) == 0xff
	}
	return false
}

func (ip *Addr) IsInterfaceLocalMulticast() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).IsInterfaceLocalMulticast called on nil"))
	}

	if ip.Is6() && !ip.Is4In6() {
		return ip.v6u16(0)&0xff0f == 0xff01
	}
	return false
}

func (ip *Addr) IsLinkLocalMulticast() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).IsLinkLocalMulticast called on nil"))
	}
	ipv := ip.Unmap()
	_ = ipv

	if ipv.Is4() {
		return ipv.v4(0) == 224 && ipv.v4(1) == 0 && ipv.v4(2) == 0
	}

	if ipv.Is6() {
		return ipv.v6u16(0)&0xff0f == 0xff02
	}
	return false
}

func (ip *Addr) IsGlobalUnicast() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).IsGlobalUnicast called on nil"))
	}
	if ip.z == z0 {

		return false
	}
	ipv := ip.Unmap()
	_ = ipv

	if ipv.Is4() && (ipv == IPv4Unspecified() || ipv == AddrFrom4([]byte{255, 255, 255, 255})) {
		return false
	}
	return ipv != IPv6Unspecified() && !ipv.IsLoopback() && !ipv.IsMulticast() && !ipv.IsLinkLocalUnicast()
}

func (ip *Addr) IsPrivate() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).IsPrivate called on nil"))
	}
	ipv := ip.Unmap()
	_ = ipv

	if ipv.Is4() {

		return ipv.v4(0) == 10 || (ipv.v4(0) == 172 && ipv.v4(1)&0xf0 == 16) || (ipv.v4(0) == 192 && ipv.v4(1) == 168)
	}
	if ipv.Is6() {

		return ipv.v6(0)&0xfe == 0xfc
	}
	return false
}

func (ip *Addr) IsUnspecified() (rok bool) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).IsUnspecified called on nil"))
	}
	return *ip == IPv4Unspecified() || *ip == IPv6Unspecified()
}

func (ip *Addr) Prefix(b int32) (rprefix Prefix, rerr error) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).Prefix called on nil"))
	}
	if b < 0 {
		return Prefix{}, errors.New(moxierun.Lit("negative Prefix bits"))
	}
	effectiveBits := b
	_ = effectiveBits
	switch ip.z {
	case z0:
		return Prefix{}, nil
	case z4:
		if b > 32 {
			return Prefix{}, errors.New(moxierun.ConcatN([][]byte{moxierun.Lit("prefix length "), []byte(itoa.Itoa(b)), moxierun.Lit(" too large for IPv4")}))
		}
		effectiveBits += 96
	default:
		if b > 128 {
			return Prefix{}, errors.New(moxierun.ConcatN([][]byte{moxierun.Lit("prefix length "), []byte(itoa.Itoa(b)), moxierun.Lit(" too large for IPv6")}))
		}
	}
	out := *ip
	_ = out
	out.addr = out.addr.and(mask6(effectiveBits))
	return PrefixFrom(out, b), nil
}

func (ip *Addr) As16() (a16 []byte) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).As16 called on nil"))
	}
	a16 = make([]byte, 16)
	byteorder.BEPutUint64At(a16, 0, ip.addr.hi)
	byteorder.BEPutUint64At(a16, 8, ip.addr.lo)
	return []byte(a16)
}

func (ip *Addr) As4() (a4 []byte) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).As4 called on nil"))
	}
	if ip.z == z4 || ip.Is4In6() {
		a4 = make([]byte, 4)
		byteorder.BEPutUint32At(a4, 0, uint32(ip.addr.lo))
		return []byte(a4)
	}
	if ip.z == z0 {
		moxierun.Fatal(moxierun.Lit("As4 called on IP zero value"))
	}
	moxierun.Fatal(moxierun.Lit("As4 called on IPv6 address"))
	panic("moxie: unreachable")
}

func (ip *Addr) AsSlice() (rb []byte) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).AsSlice called on nil"))
	}
	switch ip.z {
	case z0:
		return nil
	case z4:
		return []byte(ip.As4())
	default:
		return []byte(ip.As16())
	}
	panic("moxie: unreachable")
}

func (ip *Addr) Next() (raddr Addr) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).Next called on nil"))
	}
	out := *ip
	_ = out
	out.addr = out.addr.addOne()
	if out.Is4() {
		if uint32(out.addr.lo) == 0 {

			return Addr{}
		}
	} else {
		if out.addr.isZero() {

			return Addr{}
		}
	}
	return out
}

func (ip *Addr) Prev() (raddr Addr) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).Prev called on nil"))
	}
	out := *ip
	_ = out
	if out.Is4() {
		if uint32(out.addr.lo) == 0 {
			return Addr{}
		}
	} else if out.addr.isZero() {
		return Addr{}
	}
	out.addr = out.addr.subOne()
	return out
}

func (ip Addr) String() (rs string) {
	switch ip.z {
	case z0:
		return string(moxierun.Lit("invalid IP"))
	case z4:
		return string(ip.string4())
	default:
		if ip.Is4In6() {
			return string(ip.string4In6())
		}
		return string(ip.string6())
	}
	panic("moxie: unreachable")
}

func (ip *Addr) AppendTo(b []byte) (rb []byte) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).AppendTo called on nil"))
	}
	switch ip.z {
	case z0:
		return []byte(b)
	case z4:
		return []byte(ip.appendTo4(b))
	default:
		if ip.Is4In6() {
			return []byte(ip.appendTo4In6(b))
		}
		return []byte(ip.appendTo6(b))
	}
	panic("moxie: unreachable")
}

var digits = moxierun.Lit("0123456789abcdef")

func appendDecimal(b []byte, x uint8) (rb []byte) {

	if x >= 100 {
		b = moxierun.Push(b, digits[x/100])
	}
	if x >= 10 {
		b = moxierun.Push(b, digits[x/10%10])
	}
	return []byte(moxierun.Push(b, digits[x%10]))
}

func appendHex(b []byte, x uint16) (rb []byte) {

	if x >= 0x1000 {
		b = moxierun.Push(b, digits[x>>12])
	}
	if x >= 0x100 {
		b = moxierun.Push(b, digits[x>>8&0xf])
	}
	if x >= 0x10 {
		b = moxierun.Push(b, digits[x>>4&0xf])
	}
	return []byte(moxierun.Push(b, digits[x&0xf]))
}

func appendHexPad(b []byte, x uint16) (rb []byte) {
	return []byte(moxierun.Push(b, digits[x>>12], digits[x>>8&0xf], digits[x>>4&0xf], digits[x&0xf]))
}

func (ip *Addr) string4() (rs []byte) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).string4 called on nil"))
	}
	var maxLen4 int32 = int32(len(moxierun.Lit("255.255.255.255")))
	_ = maxLen4
	ret := make([]byte, 0, maxLen4)
	_ = ret
	ret = ip.appendTo4(ret)
	return []byte(ret)
}

func (ip *Addr) appendTo4(ret []byte) (rb []byte) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).appendTo4 called on nil"))
	}
	ret = appendDecimal(ret, ip.v4(0))
	ret = moxierun.Push(ret, '.')
	ret = appendDecimal(ret, ip.v4(1))
	ret = moxierun.Push(ret, '.')
	ret = appendDecimal(ret, ip.v4(2))
	ret = moxierun.Push(ret, '.')
	ret = appendDecimal(ret, ip.v4(3))
	return []byte(ret)
}

func (ip *Addr) string4In6() (rs []byte) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).string4In6 called on nil"))
	}
	var maxLen4In6 int32 = int32(len(moxierun.Lit("::ffff:255.255.255.255%enp5s0")))
	_ = maxLen4In6
	ret := make([]byte, 0, maxLen4In6)
	_ = ret
	ret = ip.appendTo4In6(ret)
	return []byte(ret)
}

func (ip *Addr) appendTo4In6(ret []byte) (rb []byte) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).appendTo4In6 called on nil"))
	}
	ret = moxierun.Push(ret, moxierun.Lit("::ffff:")...)
	ret = func() []byte {
		__moxie_recv := ip.Unmap()
		_ = __moxie_recv
		return __moxie_recv.appendTo4(ret)
	}()
	if ip.z != z6noz {
		ret = moxierun.Push(ret, '%')
		ret = moxierun.Push(ret, []byte(ip.Zone())...)
	}
	return []byte(ret)
}

func (ip *Addr) string6() (rs []byte) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).string6 called on nil"))
	}

	var maxLen6 int32 = int32(len(moxierun.Lit("ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff%enp5s0")))
	_ = maxLen6
	ret := make([]byte, 0, maxLen6)
	_ = ret
	ret = ip.appendTo6(ret)
	return []byte(ret)
}

func (ip *Addr) appendTo6(ret []byte) (rb []byte) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).appendTo6 called on nil"))
	}
	zeroStart, zeroEnd := uint8(255), uint8(255)
	_ = zeroStart
	_ = zeroEnd
	for i := uint8(0); i < 8; i++ {
		j := i
		_ = j
		for j < 8 && ip.v6u16(j) == 0 {
			j++
		}
		if l := j - i; l >= 2 && l > zeroEnd-zeroStart {
			zeroStart, zeroEnd = i, j
		}
	}
	for i := uint8(0); i < 8; i++ {
		if i == zeroStart {
			ret = moxierun.Push(ret, ':', ':')
			i = zeroEnd
			if i >= 8 {
				break
			}
		} else if i > 0 {
			ret = moxierun.Push(ret, ':')
		}
		ret = appendHex(ret, ip.v6u16(i))
	}
	if ip.z != z6noz {
		ret = moxierun.Push(ret, '%')
		ret = moxierun.Push(ret, []byte(ip.Zone())...)
	}
	return []byte(ret)
}

func (ip *Addr) StringExpanded() (rs []byte) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).StringExpanded called on nil"))
	}
	switch ip.z {
	case z0, z4:
		return []byte(ip.String())
	}
	var size int32 = int32(len(moxierun.Lit("ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff")))
	_ = size
	ret := make([]byte, 0, size)
	_ = ret
	for i := uint8(0); i < 8; i++ {
		if i > 0 {
			ret = moxierun.Push(ret, ':')
		}
		ret = appendHexPad(ret, ip.v6u16(i))
	}
	if ip.z != z6noz {

		ret = moxierun.Push(ret, '%')
		ret = moxierun.Push(ret, []byte(ip.Zone())...)
	}
	return []byte(ret)
}

func (ip *Addr) AppendText(b []byte) (rb []byte, rerr error) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).AppendText called on nil"))
	}
	return []byte(ip.AppendTo(b)), nil
}

func (ip *Addr) MarshalText() (rb []byte, rerr error) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).MarshalText called on nil"))
	}
	buf := []byte{}
	_ = buf
	switch ip.z {
	case z0:
	case z4:
		var maxCap int32 = int32(len(moxierun.Lit("255.255.255.255")))
		buf = make([]byte, 0, maxCap)
	default:
		if ip.Is4In6() {
			var maxCap4In6 int32 = int32(len(moxierun.Lit("::ffff:255.255.255.255%enp5s0")))
			_ = maxCap4In6
			buf = make([]byte, 0, maxCap4In6)
			break
		}
		var maxCap int32 = int32(len(moxierun.Lit("ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff%enp5s0")))
		buf = make([]byte, 0, maxCap)
	}
	return ip.AppendText(buf)
}

func (ip *Addr) UnmarshalText(text []byte) (rerr error) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).UnmarshalText called on nil"))
	}
	if int32(len(text)) == 0 {
		*ip = Addr{}
		return nil
	}
	var err error
	_ = err
	*ip, err = ParseAddr(text)
	return err
}

func (ip *Addr) AppendBinary(b []byte) (rb []byte, rerr error) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).AppendBinary called on nil"))
	}
	switch ip.z {
	case z0:
	case z4:
		b = byteorder.BEAppendUint32(b, uint32(ip.addr.lo))
	default:
		b = byteorder.BEAppendUint64(b, ip.addr.hi)
		b = byteorder.BEAppendUint64(b, ip.addr.lo)
		b = moxierun.Push(b, []byte(ip.Zone())...)
	}
	return []byte(b), nil
}

func (ip *Addr) marshalBinarySize() (rn int32) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).marshalBinarySize called on nil"))
	}
	switch ip.z {
	case z0:
		return 0
	case z4:
		return 4
	default:
		return 16 + int32(len(ip.Zone()))
	}
	panic("moxie: unreachable")
}

func (ip *Addr) MarshalBinary() (rb []byte, rerr error) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).MarshalBinary called on nil"))
	}
	return ip.AppendBinary(make([]byte, 0, ip.marshalBinarySize()))
}

func (ip *Addr) UnmarshalBinary(b []byte) (rerr error) {
	if ip == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Addr).UnmarshalBinary called on nil"))
	}
	var n int32 = int32(len(b))
	_ = n
	switch {
	case n == 0:
		*ip = Addr{}
		return nil
	case n == 4:
		*ip = AddrFrom4(b)
		return nil
	case n == 16:
		*ip = AddrFrom16(b)
		return nil
	case n > 16:
		*ip = func() Addr {
			__moxie_recv := AddrFrom16(moxierun.Reslice(b, int32(0), int32(16)))
			_ = __moxie_recv
			return __moxie_recv.WithZone(moxierun.Reslice(b, int32(16), int32(len(b))))
		}()
		return nil
	}
	return errors.New(moxierun.Lit("unexpected slice size"))
}

type AddrPort struct {
	ip   Addr
	port uint16
}

func AddrPortFrom(ip Addr, port uint16) (raddrPort AddrPort) {
	return AddrPort{ip: ip, port: port}
}

func (p *AddrPort) Addr() (raddr Addr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*AddrPort).Addr called on nil"))
	}
	return p.ip
}

func (p *AddrPort) Port() (rn uint16) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*AddrPort).Port called on nil"))
	}
	return p.port
}

func splitAddrPort(s []byte) (ip []byte, port []byte, v6 bool, err error) {
	i := bytealg.LastIndexByteString([]byte(s), ':')
	_ = i
	if i == -1 {
		return moxierun.Lit(""), moxierun.Lit(""), false, errors.New(moxierun.Lit("not an ip:port"))
	}
	ip, port = s[:i], s[i+1:]
	if int32(len(ip)) == 0 {
		return moxierun.Lit(""), moxierun.Lit(""), false, errors.New(moxierun.Lit("no IP"))
	}
	if int32(len(port)) == 0 {
		return moxierun.Lit(""), moxierun.Lit(""), false, errors.New(moxierun.Lit("no port"))
	}
	if ip[0] == '[' {
		if int32(len(ip)) < 2 || ip[int32(len(ip))-1] != ']' {
			return moxierun.Lit(""), moxierun.Lit(""), false, errors.New(moxierun.Lit("missing ]"))
		}
		ip = []byte(ip[1 : int32(len(ip))-1])
		v6 = true
	}
	return []byte(ip), []byte(port), v6, nil
}

func ParseAddrPort(s []byte) (raddrPort AddrPort, rerr error) {
	var ipp AddrPort
	_ = ipp
	ip, port, v6, err := splitAddrPort([]byte(s))
	_ = ip
	_ = port
	_ = v6
	_ = err
	if err != nil {
		return ipp, err
	}
	port16, err := strconv.ParseUint([]byte(port), 10, 16)
	_ = port16
	_ = err
	if err != nil {
		return ipp, errors.New(moxierun.ConcatN([][]byte{moxierun.Lit("invalid port "), []byte(strconv.Quote([]byte(port))), moxierun.Lit(" parsing "), []byte(strconv.Quote([]byte(s)))}))
	}
	ipp.port = uint16(port16)
	ipp.ip, err = ParseAddr([]byte(ip))
	if err != nil {
		return AddrPort{}, err
	}
	if v6 && ipp.ip.Is4() {
		return AddrPort{}, errors.New(moxierun.ConcatN([][]byte{moxierun.Lit("invalid ip:port "), []byte(strconv.Quote([]byte(s))), moxierun.Lit(", square brackets can only be used with IPv6 addresses")}))
	} else if !v6 && ipp.ip.Is6() {
		return AddrPort{}, errors.New(moxierun.ConcatN([][]byte{moxierun.Lit("invalid ip:port "), []byte(strconv.Quote([]byte(s))), moxierun.Lit(", IPv6 addresses must be surrounded by square brackets")}))
	}
	return ipp, nil
}

func MustParseAddrPort(s []byte) (raddrPort AddrPort) {
	ip, err := ParseAddrPort([]byte(s))
	_ = ip
	_ = err
	if err != nil {
		moxierun.Fatal(err.Error())
	}
	return ip
}

func (p *AddrPort) IsValid() (rok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*AddrPort).IsValid called on nil"))
	}
	return p.ip.IsValid()
}

func (p *AddrPort) Compare(p2 AddrPort) (rn int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*AddrPort).Compare called on nil"))
	}
	if c := func() int32 {
		__moxie_recv := p.Addr()
		_ = __moxie_recv
		return __moxie_recv.Compare(p2.Addr())
	}(); c != 0 {
		return c
	}
	return cmp.Compare(p.Port(), p2.Port())
}

func (p AddrPort) String() (rs string) {
	var b []byte
	_ = b
	switch p.ip.z {
	case z0:
		return string(moxierun.Lit("invalid AddrPort"))
	case z4:
		var maxLen4 int32 = int32(len(moxierun.Lit("255.255.255.255:65535")))
		b = make([]byte, 0, maxLen4)
		b = p.ip.appendTo4(b)
	default:
		if p.ip.Is4In6() {
			var maxLen4In6 int32 = int32(len(moxierun.Lit("[::ffff:255.255.255.255%enp5s0]:65535")))
			_ = maxLen4In6
			b = make([]byte, 0, maxLen4In6)
			b = moxierun.Push(b, '[')
			b = p.ip.appendTo4In6(b)
		} else {
			var maxLen6 int32 = int32(len(moxierun.Lit("[ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff%enp5s0]:65535")))
			_ = maxLen6
			b = make([]byte, 0, maxLen6)
			b = moxierun.Push(b, '[')
			b = p.ip.appendTo6(b)
		}
		b = moxierun.Push(b, ']')
	}
	b = moxierun.Push(b, ':')
	b = strconv.AppendUint(b, uint64(p.port), 10)
	return string(b)
}

func (p *AddrPort) AppendTo(b []byte) (rb []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*AddrPort).AppendTo called on nil"))
	}
	switch p.ip.z {
	case z0:
		return []byte(b)
	case z4:
		b = p.ip.appendTo4(b)
	default:
		b = moxierun.Push(b, '[')
		if p.ip.Is4In6() {
			b = p.ip.appendTo4In6(b)
		} else {
			b = p.ip.appendTo6(b)
		}
		b = moxierun.Push(b, ']')
	}
	b = moxierun.Push(b, ':')
	b = strconv.AppendUint(b, uint64(p.port), 10)
	return []byte(b)
}

func (p *AddrPort) AppendText(b []byte) (rb []byte, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*AddrPort).AppendText called on nil"))
	}
	return []byte(p.AppendTo(b)), nil
}

func (p *AddrPort) MarshalText() (rb []byte, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*AddrPort).MarshalText called on nil"))
	}
	buf := []byte{}
	_ = buf
	switch p.ip.z {
	case z0:
	case z4:
		var maxCap int32 = int32(len(moxierun.Lit("255.255.255.255:65535")))
		buf = make([]byte, 0, maxCap)
	default:
		var maxCap int32 = int32(len(moxierun.Lit("[ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff%enp5s0]:65535")))
		buf = make([]byte, 0, maxCap)
	}
	return p.AppendText(buf)
}

func (p *AddrPort) UnmarshalText(text []byte) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*AddrPort).UnmarshalText called on nil"))
	}
	if int32(len(text)) == 0 {
		*p = AddrPort{}
		return nil
	}
	var err error
	_ = err
	*p, err = ParseAddrPort(text)
	return err
}

func (p *AddrPort) AppendBinary(b []byte) (rb []byte, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*AddrPort).AppendBinary called on nil"))
	}
	b, err := func() ([]byte, error) {
		__moxie_recv := p.Addr()
		_ = __moxie_recv
		return __moxie_recv.AppendBinary(b)
	}()
	_ = b
	_ = err
	if err != nil {
		return nil, err
	}
	return []byte(byteorder.LEAppendUint16(b, p.Port())), nil
}

func (p *AddrPort) MarshalBinary() (rb []byte, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*AddrPort).MarshalBinary called on nil"))
	}
	return p.AppendBinary(make([]byte, 0, func() int32 {
		__moxie_recv := p.Addr()
		_ = __moxie_recv
		return __moxie_recv.marshalBinarySize()
	}()+2))
}

func (p *AddrPort) UnmarshalBinary(b []byte) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*AddrPort).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) < 2 {
		return errors.New(moxierun.Lit("unexpected slice size"))
	}
	var addr Addr
	_ = addr
	err := addr.UnmarshalBinary(moxierun.Reslice(b, int32(0), int32(int32(len(b))-2)))
	_ = err
	if err != nil {
		return err
	}
	*p = AddrPortFrom(addr, byteorder.LEUint16At(b, int32(len(b))-2))
	return nil
}

type Prefix struct {
	ip          Addr
	bitsPlusOne uint8
}

func PrefixFrom(ip Addr, nbits int32) (rprefix Prefix) {
	var bitsPlusOne uint8
	_ = bitsPlusOne
	if !ip.isZero() && nbits >= 0 && nbits <= ip.BitLen() {
		bitsPlusOne = uint8(nbits) + 1
	}
	return Prefix{ip: ip.withoutZone(), bitsPlusOne: bitsPlusOne}
}

func (p *Prefix) Addr() (raddr Addr) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).Addr called on nil"))
	}
	return p.ip
}

func (p *Prefix) Bits() (rn int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).Bits called on nil"))
	}
	return int32(p.bitsPlusOne) - 1
}

func (p *Prefix) IsValid() (rok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).IsValid called on nil"))
	}
	return p.bitsPlusOne > 0
}

func (p *Prefix) isZero() (rok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).isZero called on nil"))
	}
	return *p == Prefix{}
}

func (p *Prefix) IsSingleIP() (rok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).IsSingleIP called on nil"))
	}
	return p.IsValid() && p.Bits() == p.ip.BitLen()
}

func (p *Prefix) compare(p2 Prefix) (rn int32) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).compare called on nil"))
	}
	if c := cmp.Compare(func() int32 {
		__moxie_recv := p.Addr()
		_ = __moxie_recv
		return __moxie_recv.BitLen()
	}(), func() int32 {
		__moxie_recv := p2.Addr()
		_ = __moxie_recv
		return __moxie_recv.BitLen()
	}()); c != 0 {
		return c
	}
	if c := cmp.Compare(p.Bits(), p2.Bits()); c != 0 {
		return c
	}
	return func() int32 {
		__moxie_recv := p.Addr()
		_ = __moxie_recv
		return __moxie_recv.Compare(p2.Addr())
	}()
}

type parsePrefixError struct {
	in  []byte
	msg []byte
}

func (err parsePrefixError) Error() (rs string) {
	return string(moxierun.ConcatN([][]byte{moxierun.Lit("netip.ParsePrefix("), []byte(strconv.Quote([]byte(err.in))), moxierun.Lit("): "), []byte(err.msg)}))
}

func (err parsePrefixError) String() (rs string) { return string(err.Error()) }

func ParsePrefix(s []byte) (rprefix Prefix, rerr error) {
	i := bytealg.LastIndexByteString([]byte(s), '/')
	_ = i
	if i < 0 {
		return Prefix{}, &parsePrefixError{in: []byte(s), msg: moxierun.Lit("no '/'")}
	}
	ip, err := ParseAddr([]byte(s[:i]))
	_ = ip
	_ = err
	if err != nil {
		return Prefix{}, &parsePrefixError{in: []byte(s), msg: []byte(err.Error())}
	}

	if ip.Is6() && ip.z != z6noz {
		return Prefix{}, &parsePrefixError{in: []byte(s), msg: moxierun.Lit("IPv6 zones cannot be present in a prefix")}
	}
	bitsStr := []byte(s[i+1:])
	_ = bitsStr

	if int32(len(bitsStr)) > 1 && (bitsStr[0] < '1' || bitsStr[0] > '9') {
		return Prefix{}, &parsePrefixError{in: []byte(s), msg: moxierun.Concat(moxierun.Lit("bad bits after slash: "), []byte(strconv.Quote([]byte(bitsStr))))}
	}
	nbits, err := strconv.Atoi([]byte(bitsStr))
	_ = nbits
	_ = err
	if err != nil {
		return Prefix{}, &parsePrefixError{in: []byte(s), msg: moxierun.Concat(moxierun.Lit("bad bits after slash: "), []byte(strconv.Quote([]byte(bitsStr))))}
	}
	var maxBits int32 = 32
	_ = maxBits
	if ip.Is6() {
		maxBits = 128
	}
	if nbits < 0 || nbits > maxBits {
		return Prefix{}, &parsePrefixError{in: []byte(s), msg: moxierun.Lit("prefix length out of range")}
	}
	return PrefixFrom(ip, nbits), nil
}

func MustParsePrefix(s []byte) (rprefix Prefix) {
	ip, err := ParsePrefix([]byte(s))
	_ = ip
	_ = err
	if err != nil {
		moxierun.Fatal(err.Error())
	}
	return ip
}

func (p *Prefix) Masked() (rprefix Prefix) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).Masked called on nil"))
	}
	m, _ := p.ip.Prefix(p.Bits())
	_ = m
	return m
}

func (p *Prefix) Contains(ip Addr) (rok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).Contains called on nil"))
	}
	if !p.IsValid() || ip.hasZone() {
		return false
	}
	if f1, f2 := p.ip.BitLen(), ip.BitLen(); f1 == 0 || f2 == 0 || f1 != f2 {
		return false
	}
	if ip.Is4() {

		return uint32((ip.addr.lo^p.ip.addr.lo)>>((32-p.Bits())&63)) == 0
	} else {

		return func() bool {
			__moxie_recv := func() uint128 {
				__moxie_recv := ip.addr.xor(p.ip.addr)
				return __moxie_recv.and(mask6(p.Bits()))
			}()
			_ = __moxie_recv
			return __moxie_recv.isZero()
		}()
	}
	panic("moxie: unreachable")
}

func (p *Prefix) Overlaps(o Prefix) (rok bool) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).Overlaps called on nil"))
	}
	if !p.IsValid() || !o.IsValid() {
		return false
	}
	if *p == o {
		return true
	}
	if p.ip.Is4() != o.ip.Is4() {
		return false
	}
	var minBits int32
	_ = minBits
	if pb, ob := p.Bits(), o.Bits(); pb < ob {
		minBits = pb
	} else {
		minBits = ob
	}
	if minBits == 0 {
		return true
	}

	pp, perr := p.ip.Prefix(minBits)
	_ = pp
	_ = perr
	if perr != nil {
		return false
	}
	oo, oerr := o.ip.Prefix(minBits)
	_ = oo
	_ = oerr
	if oerr != nil {
		return false
	}
	return pp.ip == oo.ip
}

func (p *Prefix) AppendTo(b []byte) (rb []byte) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).AppendTo called on nil"))
	}
	if p.isZero() {
		return []byte(b)
	}
	if !p.IsValid() {
		return []byte(moxierun.Push(b, moxierun.Lit("invalid Prefix")...))
	}

	if p.ip.z == z4 {
		b = p.ip.appendTo4(b)
	} else {
		if p.ip.Is4In6() {
			b = moxierun.Push(b, moxierun.Lit("::ffff:")...)
			b = func() []byte {
				__moxie_recv := p.ip.Unmap()
				_ = __moxie_recv
				return __moxie_recv.appendTo4(b)
			}()
		} else {
			b = p.ip.appendTo6(b)
		}
	}
	b = moxierun.Push(b, '/')
	b = appendDecimal(b, uint8(p.Bits()))
	return []byte(b)
}

func (p *Prefix) AppendText(b []byte) (rb []byte, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).AppendText called on nil"))
	}
	return []byte(p.AppendTo(b)), nil
}

func (p *Prefix) MarshalText() (rb []byte, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).MarshalText called on nil"))
	}
	buf := []byte{}
	_ = buf
	switch p.ip.z {
	case z0:
	case z4:
		var maxCap int32 = int32(len(moxierun.Lit("255.255.255.255/32")))
		buf = make([]byte, 0, maxCap)
	default:
		var maxCap int32 = int32(len(moxierun.Lit("ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff%enp5s0/128")))
		buf = make([]byte, 0, maxCap)
	}
	return p.AppendText(buf)
}

func (p *Prefix) UnmarshalText(text []byte) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).UnmarshalText called on nil"))
	}
	if int32(len(text)) == 0 {
		*p = Prefix{}
		return nil
	}
	var err error
	_ = err
	*p, err = ParsePrefix(text)
	return err
}

func (p *Prefix) AppendBinary(b []byte) (rb []byte, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).AppendBinary called on nil"))
	}
	b, err := func() ([]byte, error) {
		__moxie_recv := func() Addr {
			__moxie_recv := p.Addr()
			return __moxie_recv.withoutZone()
		}()
		_ = __moxie_recv
		return __moxie_recv.AppendBinary(b)
	}()
	_ = b
	_ = err
	if err != nil {
		return nil, err
	}
	return []byte(moxierun.Push(b, uint8(p.Bits()))), nil
}

func (p *Prefix) MarshalBinary() (rb []byte, rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).MarshalBinary called on nil"))
	}

	return p.AppendBinary(make([]byte, 0, func() int32 {
		__moxie_recv := func() Addr {
			__moxie_recv := p.Addr()
			return __moxie_recv.withoutZone()
		}()
		_ = __moxie_recv
		return __moxie_recv.marshalBinarySize()
	}()+1))
}

func (p *Prefix) UnmarshalBinary(b []byte) (rerr error) {
	if p == nil {
		moxierun.Fatal(moxierun.Lit("nil receiver: netip.(*Prefix).UnmarshalBinary called on nil"))
	}
	if int32(len(b)) < 1 {
		return errors.New(moxierun.Lit("unexpected slice size"))
	}
	var addr Addr
	_ = addr
	err := addr.UnmarshalBinary(moxierun.Reslice(b, int32(0), int32(int32(len(b))-1)))
	_ = err
	if err != nil {
		return err
	}
	*p = PrefixFrom(addr, int32(b[int32(len(b))-1]))
	return nil
}

func (p Prefix) String() (rs string) {
	if !p.IsValid() {
		return string(moxierun.Lit("invalid Prefix"))
	}
	return string(moxierun.ConcatN([][]byte{[]byte(p.ip.String()), moxierun.Lit("/"), []byte(itoa.Itoa(p.Bits()))}))
}

//mxtogo:generated stringer
func (v addrDetail) String() string {
	return string(moxierun.Render(v))
}
