package socktest

import (
	"moxieout/fmt"
	"moxieout/moxierun"
	"moxieout/syscall"
)

func familyString(family int32) (rb []byte) {
	switch family {
	case syscall.AF_INET:
		return moxierun.Lit("inet4")
	case syscall.AF_INET6:
		return moxierun.Lit("inet6")
	case syscall.AF_UNIX:
		return moxierun.Lit("local")
	default:
		return []byte(fmt.Sprintf(moxierun.Lit("%d"), family))
	}
	panic("moxie: unreachable")
}

func typeString(sotype int32) (rb []byte) {
	var s []byte
	_ = s
	switch sotype & 0xff {
	case syscall.SOCK_STREAM:
		s = moxierun.Lit("stream")
	case syscall.SOCK_DGRAM:
		s = moxierun.Lit("datagram")
	case syscall.SOCK_RAW:
		s = moxierun.Lit("raw")
	case syscall.SOCK_SEQPACKET:
		s = moxierun.Lit("seqpacket")
	default:
		s = fmt.Sprintf(moxierun.Lit("%d"), sotype&0xff)
	}
	if flags := uint32(sotype) & ^uint32(0xff); flags != 0 {
		s = moxierun.Concat([]byte(s), []byte(fmt.Sprintf(moxierun.Lit("|%#x"), flags)))
	}
	return []byte(s)
}

func protocolString(proto int32) (rb []byte) {
	switch proto {
	case 0:
		return moxierun.Lit("default")
	case syscall.IPPROTO_TCP:
		return moxierun.Lit("tcp")
	case syscall.IPPROTO_UDP:
		return moxierun.Lit("udp")
	default:
		return []byte(fmt.Sprintf(moxierun.Lit("%d"), proto))
	}
	panic("moxie: unreachable")
}
