package net

import (
	"moxieout/cmp"
	"moxieout/internal/bytealg"
	"moxieout/internal/itoa"
	"moxieout/moxierun"
	"moxieout/slices"

	"moxieout/x/net/dns/dnsmessage"
)

func runtime_rand() (rn uint64) {
	__moxie_rand_state ^= __moxie_rand_state << 13
	__moxie_rand_state ^= __moxie_rand_state >> 7
	__moxie_rand_state ^= __moxie_rand_state << 17
	return __moxie_rand_state
}

func randInt() (rn int32) {
	return int32(uint32(runtime_rand()) >> 1)
}

func randIntn(n int32) (rn int32) { return randInt() % n }

func reverseaddr(addr []byte) (arpa []byte, err error) {
	ip := ParseIP(addr)
	_ = ip
	if moxierun.BytesEqual(ip, nil) {
		return moxierun.Lit(""), &DNSError{Err: moxierun.Lit("unrecognized address"), Name: []byte(addr)}
	}
	if !moxierun.BytesEqual(ip.To4(), nil) {
		return []byte(moxierun.ConcatN([][]byte{[]byte(itoa.Uitoa(uint32(ip[15]))), moxierun.Lit("."), []byte(itoa.Uitoa(uint32(ip[14]))), moxierun.Lit("."), []byte(itoa.Uitoa(uint32(ip[13]))), moxierun.Lit("."), []byte(itoa.Uitoa(uint32(ip[12]))), moxierun.Lit(".in-addr.arpa.")})), nil
	}

	buf := make([]byte, 0, int32(len(ip))*4+int32(len(moxierun.Lit("ip6.arpa."))))
	_ = buf

	for i := int32(int32(len(ip)) - 1); i >= 0; i-- {
		v := ip[i]
		_ = v
		buf = moxierun.Push(buf, hexDigit[v&0xF], '.', hexDigit[v>>4], '.')
	}

	buf = moxierun.Push(buf, moxierun.Lit("ip6.arpa.")...)
	return []byte(buf), nil
}

func equalASCIIName(x dnsmessage.Name, y dnsmessage.Name) (rok bool) {
	if x.Length != y.Length {
		return false
	}
	for i := int32(0); i < int32(x.Length); i++ {
		a := x.Data[i]
		_ = a
		b := y.Data[i]
		_ = b
		if 'A' <= a && a <= 'Z' {
			a += 0x20
		}
		if 'A' <= b && b <= 'Z' {
			b += 0x20
		}
		if a != b {
			return false
		}
	}
	return true
}

func isDomainName(s []byte) (rok bool) {

	if moxierun.BytesEqual([]byte(s), moxierun.Lit(".")) {
		return true
	}
	var l int32 = int32(len(s))
	_ = l
	if l == 0 || l > 254 || l == 254 && s[l-1] != '.' {
		return false
	}
	last := byte('.')
	_ = last
	nonNumeric := false
	_ = nonNumeric
	var partlen int32 = 0
	_ = partlen
	for i := int32(0); i < int32(len(s)); i++ {
		c := s[i]
		_ = c
		switch {
		default:
			return false
		case 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c == '_':
			nonNumeric = true
			partlen++
		case '0' <= c && c <= '9':

			partlen++
		case c == '-':

			if last == '.' {
				return false
			}
			partlen++
			nonNumeric = true
		case c == '.':

			if last == '.' || last == '-' {
				return false
			}
			if partlen > 63 || partlen == 0 {
				return false
			}
			partlen = 0
		}
		last = c
	}
	if last == '-' || partlen > 63 {
		return false
	}
	return nonNumeric
}

func absDomainName(s []byte) (rs []byte) {
	if bytealg.IndexByteString([]byte(s), '.') != -1 && s[int32(len(s))-1] != '.' {
		s = moxierun.Concat([]byte(s), moxierun.Lit("."))
	}
	return []byte(s)
}

type SRV struct {
	Target   []byte
	Port     uint16
	Priority uint16
	Weight   uint16
}

func byPriorityWeightShuffleByWeight(addrs []*SRV, start int32, end int32) {
	var sum int32 = 0
	_ = sum
	for i := start; i < end; i++ {
		sum += int32(addrs[i].Weight)
	}
	for sum > 0 && end-start > 1 {
		var s int32 = 0
		_ = s
		n := randIntn(sum)
		_ = n
		for i := start; i < end; i++ {
			s += int32(addrs[i].Weight)
			if s > n {
				if i > start {
					addrs[start], addrs[i] = addrs[i], addrs[start]
				}
				break
			}
		}
		sum -= int32(addrs[start].Weight)
		start++
	}
}

func byPriorityWeightSort(addrs []*SRV) {
	slices.SortFunc(addrs, func(a *SRV, b *SRV) int32 {
		if r := cmp.Compare(a.Priority, b.Priority); r != 0 {
			return r
		}
		return cmp.Compare(a.Weight, b.Weight)
	})
	i := int32(0)
	_ = i
	for j := int32(1); j < int32(len(addrs)); j++ {
		if addrs[i].Priority != addrs[j].Priority {
			byPriorityWeightShuffleByWeight(addrs, i, j)
			i = j
		}
	}
	byPriorityWeightShuffleByWeight(addrs, i, int32(int32(len(addrs))))
}

type MX struct {
	Host []byte
	Pref uint16
}

func byPrefSort(s []*MX) {
	for __moxie_i := range s {
		_ = __moxie_i
		var i int32 = int32(__moxie_i)
		_ = i
		j := randIntn(i + 1)
		_ = j
		s[i], s[j] = s[j], s[i]
	}
	slices.SortFunc(s, func(a *MX, b *MX) int32 {
		return cmp.Compare(a.Pref, b.Pref)
	})
}

type NS struct {
	Host []byte
}

var __moxie_rand_state uint64 = 88172645463325252

//mxtogo:generated stringer
func (v SRV) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v MX) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v NS) String() string {
	return string(moxierun.Render(v))
}
