package net

import (
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/os"
	"moxieout/syscall"
)

type rawDNSState struct {
	addr []byte
}

var rawDNSAddr = &rawDNSState{}

type rawDNSInitedState struct {
	done bool
}

var rawDNSInited = &rawDNSInitedState{}

func ensureRawDNS() {
	if rawDNSInited.done {
		return
	}
	rawDNSInited.done = true
	rawDNSAddr.addr = []byte{127, 0, 0, 1}
	data, err := os.ReadFile(moxierun.Lit("/etc/resolv.conf"))
	_ = data
	_ = err
	if err != nil {
		return
	}
	var i int32 = 0
	_ = i
	for i < int32(len(data)) {
		var start int32 = i
		_ = start
		for i < int32(len(data)) && data[i] != '\n' {
			i++
		}
		line := moxierun.Reslice(data, int32(start), int32(i))
		_ = line
		if i < int32(len(data)) {
			i++
		}
		if int32(len(line)) > 11 && moxierun.BytesEqual(moxierun.Reslice(line, int32(0), int32(11)), moxierun.Lit("nameserver ")) {
			ns := moxierun.Reslice(line, int32(11), int32(len(line)))
			_ = ns
			for int32(len(ns)) > 0 && (ns[int32(len(ns))-1] == ' ' || ns[int32(len(ns))-1] == '\t' || ns[int32(len(ns))-1] == '\r') {
				ns = moxierun.Resize(ns, int32(len(ns))-1)
			}
			if ip := rawParseIPv4(ns); !moxierun.BytesEqual(ip, nil) {
				rawDNSAddr.addr = []byte{ip[0], ip[1], ip[2], ip[3]}
				return
			}
		}
	}
}

func rawParseIPv4(s []byte) (rb []byte) {
	parts := make([]byte, 4)
	_ = parts
	var p int32 = 0
	_ = p
	var v int32 = 0
	_ = v
	for i := int32(0); i <= int32(len(s)); i++ {
		if i == int32(len(s)) || s[i] == '.' {
			if v > 255 || p > 3 {
				return nil
			}
			parts[p] = byte(v)
			p++
			v = 0
		} else if s[i] >= '0' && s[i] <= '9' {
			v = v*10 + int32(s[i]-'0')
		} else {
			return nil
		}
	}
	if p != 4 {
		return nil
	}
	return []byte(parts)
}

func rawLookupHost(host []byte) (rbyte [][]byte) {
	ensureRawDNS()
	fd, err4 := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	_ = fd
	_ = err4
	if err4 != nil {
		return nil
	}
	defer syscall.Close(fd)
	tv := syscall.Timeval{Sec: 5}
	_ = tv
	syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &tv)
	sa := &syscall.SockaddrInet4{Port: 53, Addr: rawDNSAddr.addr}
	_ = sa
	if err3 := syscall.Connect(fd, sa); err3 != nil {
		return nil
	}

	var pkt []byte
	_ = pkt
	pkt = moxierun.Push(pkt, 0xAB, 0xCD)
	pkt = moxierun.Push(pkt, 0x01, 0x00)
	pkt = moxierun.Push(pkt, 0x00, 0x01)
	pkt = moxierun.Push(pkt, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00)
	var j int32 = 0
	_ = j
	for j < int32(len(host)) {
		var dot int32 = j
		_ = dot
		for dot < int32(len(host)) && host[dot] != '.' {
			dot++
		}
		pkt = moxierun.Push(pkt, byte(dot-j))
		pkt = moxierun.Push(pkt, []byte(host[j:dot])...)
		j = dot + 1
	}
	pkt = moxierun.Push(pkt, 0x00)
	pkt = moxierun.Push(pkt, 0x00, 0x01)
	pkt = moxierun.Push(pkt, 0x00, 0x01)
	if err2 := syscall.Sendto(fd, pkt, 0, sa); err2 != nil {
		return nil
	}
	buf := make([]byte, 512)
	_ = buf
	n, _, err1 := syscall.Recvfrom(fd, buf, 0)
	_ = n
	_ = err1
	if err1 != nil || n < 12 {
		return nil
	}
	anCount := int32(buf[6])<<8 | int32(buf[7])
	_ = anCount
	if anCount == 0 {
		return nil
	}
	var pos int32 = 12
	_ = pos
	for pos < n {
		if buf[pos] == 0 {
			pos++
			break
		}
		if buf[pos]&0xC0 == 0xC0 {
			pos += 2
			break
		}
		pos += int32(buf[pos]) + 1
	}
	pos += 4

	var addrs [][]byte
	_ = addrs
	for a := int32(0); a < anCount && pos+10 < n; a++ {
		if buf[pos]&0xC0 == 0xC0 {
			pos += 2
		} else {
			for pos < n && buf[pos] != 0 {
				pos += int32(buf[pos]) + 1
			}
			pos++
		}
		if pos+10 > n {
			break
		}
		rtype := int32(buf[pos])<<8 | int32(buf[pos+1])
		_ = rtype
		rdlen := int32(buf[pos+8])<<8 | int32(buf[pos+9])
		_ = rdlen
		pos += 10
		if rtype == 1 && rdlen == 4 && pos+4 <= n {
			s := fmt.Sprintf(moxierun.Lit("%d.%d.%d.%d"), buf[pos], buf[pos+1], buf[pos+2], buf[pos+3])
			_ = s
			addr := make([]byte, int32(len(s)))
			_ = addr
			copy(addr, s)
			addrs = moxierun.Push(addrs, addr)
		}
		pos += rdlen
	}
	return addrs
}

//mxtogo:generated stringer
func (v rawDNSState) String() string {
	return string(moxierun.Render(v))
}

//mxtogo:generated stringer
func (v rawDNSInitedState) String() string {
	return string(moxierun.Render(v))
}
