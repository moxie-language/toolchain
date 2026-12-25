package net

import "moxieout/moxierun"

var hexDigit = moxierun.Lit("0123456789abcdef")

type HardwareAddr []byte

func (a HardwareAddr) String() (rs string) {
	if int32(len((a))) == 0 {
		return string(moxierun.Lit(""))
	}
	buf := make([]byte, 0, int32(len((a)))*3-1)
	_ = buf
	for __moxie_i, b := range a {
		_ = __moxie_i
		_ = b
		var i int32 = int32(__moxie_i)
		_ = i
		if i > 0 {
			buf = moxierun.Push(buf, ':')
		}
		buf = moxierun.Push(buf, hexDigit[b>>4])
		buf = moxierun.Push(buf, hexDigit[b&0xF])
	}
	return string(buf)
}

func ParseMAC(s []byte) (hw HardwareAddr, err error) {
	if int32(len(s)) < 14 {
		goto error
	}
	if s[2] == ':' || s[2] == '-' {
		if (int32(len(s))+1)%3 != 0 {
			goto error
		}
		var n int32 = (int32(len(s)) + 1) / 3
		_ = n
		if n != 6 && n != 8 && n != 20 {
			goto error
		}
		hw = make([]byte, n)
		for x, i := int32(0), int32(0); i < n; i++ {
			var ok bool
			_ = ok
			if hw[i], ok = xtoi2(s[x:], s[2]); !ok {
				goto error
			}
			x += 3
		}
	} else if s[4] == '.' {
		if (int32(len(s))+1)%5 != 0 {
			goto error
		}
		var n int32 = 2 * (int32(len(s)) + 1) / 5
		_ = n
		if n != 6 && n != 8 && n != 20 {
			goto error
		}
		hw = make([]byte, n)
		for x, i := int32(0), int32(0); i < n; i += 2 {
			var ok bool
			_ = ok
			if hw[i], ok = xtoi2(s[x:x+2], 0); !ok {
				goto error
			}
			if hw[i+1], ok = xtoi2(s[x+2:], s[4]); !ok {
				goto error
			}
			x += 5
		}
	} else {
		goto error
	}
	return moxierun.Clone(hw), nil
error:
	return nil, &AddrError{Err: moxierun.Lit("invalid MAC address"), Addr: []byte(s)}
	panic("moxie: unreachable")
}
