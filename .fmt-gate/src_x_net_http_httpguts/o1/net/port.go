package net

import "moxieout/moxierun"

func parsePort(service []byte) (port int32, needsLookup bool) {
	if int32(len(service)) == 0 {

		return 0, false
	}
	var (
		maxU32 = uint32(1<<32 - 1)
		cutoff = uint32(1 << 30)
	)
	_ = maxU32
	_ = cutoff

	neg := false
	_ = neg
	if service[0] == '+' {
		service = moxierun.Reslice(service, int32(1), int32(len(service)))
	} else if service[0] == '-' {
		neg = true
		service = moxierun.Reslice(service, int32(1), int32(len(service)))
	}
	var n uint32
	_ = n
	for _, d := range service {
		_ = d
		if '0' <= d && d <= '9' {
			d -= '0'
		} else {
			return 0, true
		}
		if n >= cutoff {
			n = maxU32
			break
		}
		n *= 10
		nn := n + uint32(d)
		_ = nn
		if nn < n || nn > maxU32 {
			n = maxU32
			break
		}
		n = nn
	}
	if !neg && n >= cutoff {
		port = int32(cutoff - 1)
	} else if neg && n > cutoff {
		port = int32(cutoff)
	} else {
		port = int32(n)
	}
	if neg {
		port = -port
	}
	return port, false
}
